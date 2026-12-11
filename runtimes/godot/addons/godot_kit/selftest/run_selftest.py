#!/usr/bin/env python3
"""Self-test for godot-agent-kit. Run it after any change to the kit:

    python selftest/run_selftest.py             # lint rules + every command on a sample project
    python selftest/run_selftest.py --capture   # also capture (needs a display, a GPU and ffmpeg)
    python selftest/run_selftest.py --keep      # keep the temp project for inspection

The lint rules are checked in-process against small generated projects: every
rule must fire on its positive case and stay silent on the negative one, and
so is the remembered `godot --version` (with a stand-in engine). Then
sample_project/ is copied to a temp folder, the kit is vendored into it at
addons/godot_kit/, and every command runs against it as an agent would run it:
init, lint, test (suites, fps_matrix, and cases that must fail), scratch,
check-runners and an engine pin mismatch. Last, this repository's kit.py runs
`scratch` and `leftovers` on a bare project that does not vendor the kit (no
godot_kit.toml, never scanned by the editor). Needs Godot (GODOT_BIN or
`godot` on PATH); takes about two minutes.
"""

from __future__ import annotations

import argparse
import os
import shutil
import struct
import subprocess
import sys
import tempfile
import time
import zlib
from pathlib import Path

HERE = Path(__file__).resolve().parent
KIT = HERE.parent
sys.path.insert(0, str(KIT))
sys.dont_write_bytecode = True

from cli import godot_env, lint  # noqa: E402
from cli.project import ConfigError, load_project  # noqa: E402

# Files every generated lint project starts with.
BASE_FILES = {
    "project.godot": 'config_version=5\n\n[autoload]\n\nGameClock="*res://game/clock.gd"\n',
    "game/clock.gd": "## Clock autoload.\nextends Node\n",
}
BASE_CONFIG = """
[lint]
production_dirs = ["game/"]
physics_clock_dirs = ["game/"]
enable = ["print-in-production"]

[[lint.forbidden_references]]
dirs = ["game/ability/"]
names = ["Ship"]
"""
LONG_BODY = "".join(f"\tvar v{i}: int = {i}\n" for i in range(45))

POSITIVE_FILES = {
    "game/a.tscn": '[gd_scene format=3 uid="uid://b123"]\n',
    "game/b.tscn": '[gd_scene format=3 uid="uid://b123"]\n',
    "game/c.tscn": '[gd_scene format=3 uid="uid://zz9"]\n',
    "game/d.tscn": '[gd_scene format=3 uid="uid://c456"]\n\n[ext_resource type="PackedScene" uid="uid://b123" path="res://game/c.tscn" id="1"]\n',
    "game/loads.gd": '## Loads.\nextends Node\n\nvar s: PackedScene = preload("res://game/a.tscn")\n',
    "game/compat.gd": "## Kept for backwards compatibility.\nextends Node\n",
    "game/long.gd": "## Long.\nextends Node\n\n\nfunc long_one() -> void:\n" + LONG_BODY,
    "game/late.gd": "## Late.\nextends Node\n\n\nfunc f() -> void:\n\tpass\n\nconst LATE: int = 1\n",
    "game/undocumented.gd": "## Undocumented export.\nextends Node\n\n@export var x: int = 1\n",
    "game/null_check.gd": "## Null check.\nextends Node\n\n\nfunc f() -> void:\n\tif GameClock:\n\t\tpass\n",
    "game/ability/uses_ship.gd": "## Uses Ship.\nextends Node\n\nvar ship: Ship\n",
    "game/timers.gd": "## Timers.\nextends Node\n\n\nfunc f() -> void:\n\tvar t: Timer = Timer.new()\n\tawait get_tree().create_timer(1.0).timeout\n",
    "game/timer_node.tscn": '[gd_scene format=3]\n\n[node name="T" type="Timer"]\nwait_time = 2.0\n',
    "game/prints.gd": '## Prints.\nextends Node\n\n\nfunc f() -> void:\n\tprint("x")\n',
    "README.md": "See `docs/missing.md`. Built in " + "D:" + "\\docs\\x.\n",
    "test/helper.gd": "extends Node\n",
    "test/test_bad.gd": '## Bad suite.\nextends Node\n\n\nfunc test_x() -> void:\n\tvar k: int = KEY_SPACE\n\tcheck_eq(1.5, 0.2, "tuned")\n',
}

NEGATIVE_FILES = {
    "game/clean.gd": (
        "## Clean code.\nextends Node\n\n## A documented export.\n@export var speed: float = 1.0\n\n\n"
        "func f() -> void:\n"
        "\tif GameClock.get_child_count() > 0:  # GameClock, not a null check\n"
        "\t\tpass\n"
        "\tvar t: Timer = Timer.new()\n"
        "\tt.process_callback = Timer.TIMER_PROCESS_PHYSICS\n"
        "\tawait get_tree().create_timer(1.0, true, true).timeout\n"
        '\tprint_verbose("dev log")\n'
        '\t# print("commented out")\n'
    ),
    "game/ability/clean_ability.gd": "## Never names [Ship] in code.\nextends Node\n\n# Ship is only in comments.\nvar target: Node3D\n",
    "game/physics_timer.tscn": '[gd_scene format=3]\n\n[node name="T" type="Timer"]\nprocess_callback = 0\n',
    "test/.gdignore": "",
    "test/lib/project_suite.gd": 'extends "res://addons/godot_kit/harness/test_suite.gd"\n',
    "test/test_good.gd": (
        '## Good suite.\nextends "res://test/lib/project_suite.gd"\n\nconst TEST_VALUE: float = 0.5\n\n\n'
        'func test_x() -> void:\n\tcheck_eq(TEST_VALUE, TEST_VALUE, "set by the test")\n\tcheck_approx(1.0, 1.0, "one")\n'
    ),
    "test/test_good.tscn": "[gd_scene format=3]\n",
    "README.md": "See `game/clean.gd` and `.scratch/probe.gd`.\n",
}


class Results:
    def __init__(self) -> None:
        self.failures: list[str] = []

    def expect(self, condition: bool, message: str) -> bool:
        print(f"  {'ok  ' if condition else 'FAIL'} {message}", flush=True)
        if not condition:
            self.failures.append(message)
        return condition


def write_tree(root: Path, files: dict[str, str]) -> None:
    for relative, content in files.items():
        path = root / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8", newline="\n")


def lint_rules_found(files: dict[str, str], config: str) -> list[lint.Violation]:
    with tempfile.TemporaryDirectory(prefix="kit_lint_") as tmp:
        root = Path(tmp)
        write_tree(root, {**BASE_FILES, **files, "godot_kit.toml": config})
        violations, _ = lint.lint_project(load_project(str(root), None))
        return violations


def check_lint_rules(results: Results) -> None:
    print("lint rules on generated projects", flush=True)
    found = lint_rules_found(POSITIVE_FILES, BASE_CONFIG)
    fired = {v.rule for v in found}
    for rule in lint.RULES:
        results.expect(rule in fired, f"{rule} fires on its positive case")
    timers = [v for v in found if v.rule == "render-clock-timer"]
    results.expect(len(timers) == 3, f"render-clock-timer flags Timer.new(), create_timer() and a Timer node ({len(timers)} found)")
    quiet = lint_rules_found(NEGATIVE_FILES, BASE_CONFIG)
    results.expect(not quiet, "no rule fires on the negative case" + "".join(f"\n      {v.file}:{v.line} [{v.rule}] {v.detail}" for v in quiet))
    default_off = lint_rules_found({"game/prints.gd": POSITIVE_FILES["game/prints.gd"]}, '[lint]\nproduction_dirs = ["game/"]\n')
    results.expect(not default_off, "print-in-production is off unless lint.enable lists it")
    for label, config in (("an unknown key", "[lint]\nproduction_dir = []\n"),
                          ("a wrongly typed value", "[test]\ntimeout = \"ten\"\n"),
                          ("an unknown rule", "[lint]\nenable = [\"no-such-rule\"]\n"),
                          ("a folder without a trailing slash", "[lint]\nproduction_dirs = [\"game\"]\n")):
        try:
            lint_rules_found({}, config)
            results.expect(False, f"{label} in godot_kit.toml is an error")
        except ConfigError:
            results.expect(True, f"{label} in godot_kit.toml is an error")


def check_version_cache(results: Results) -> None:
    """engine_version() with launches counted and the cache in a temp folder."""
    print("remembered engine versions", flush=True)
    launches: list[list[str]] = []
    answer = {"stdout": "4.7.2.stable.official.abc\n"}

    def fake_run(cmd: list[str], *args: object, **kwargs: object) -> godot_env.RunResult:
        launches.append(cmd)
        return godot_env.RunResult(cmd, 0, answer["stdout"], "", 0.0)

    real_run, real_dir = godot_env.run_watched, godot_env._version_cache_dir
    with tempfile.TemporaryDirectory(prefix="kit_versions_") as tmp:
        root = Path(tmp)
        engine = root / "Godot_stand_in.exe"
        engine.write_bytes(b"engine")
        godot_env.run_watched, godot_env._version_cache_dir = fake_run, lambda: root / "cache"
        try:
            first, second = godot_env.engine_version(str(engine)), godot_env.engine_version(str(engine))
            results.expect(first == second == "4.7.2.stable.official.abc" and len(launches) == 1,
                           f"the second check launches nothing ({len(launches)} launches)")
            stat = engine.stat()
            os.utime(engine, ns=(stat.st_atime_ns, stat.st_mtime_ns + 2_000_000_000))
            godot_env.engine_version(str(engine))
            results.expect(len(launches) == 2, "a new modification time launches again")
            engine.write_bytes(b"engine, rebuilt")
            os.utime(engine, ns=(stat.st_atime_ns, stat.st_mtime_ns + 2_000_000_000))
            godot_env.engine_version(str(engine))
            results.expect(len(launches) == 3, "so does a new size")
            entry = godot_env._version_entry(str(engine))
            assert entry is not None
            entry.write_text("not a version", encoding="utf-8")
            results.expect(godot_env.engine_version(str(engine)).startswith("4.7.2") and len(launches) == 4,
                           "an entry that is not a version is asked again")
            failing = root / "Godot_failing.exe"
            failing.write_bytes(b"broken")
            answer["stdout"] = ""
            results.expect(godot_env.engine_version(str(failing)) == "" and godot_env.engine_version(str(failing)) == ""
                           and len(launches) == 6, "a failed check is never remembered")
        finally:
            godot_env.run_watched, godot_env._version_cache_dir = real_run, real_dir


def build_sample(tmp: Path) -> Path:
    project = tmp / "project"
    shutil.copytree(HERE / "sample_project", project)
    shutil.copytree(KIT, project / "addons" / "godot_kit",
                    ignore=shutil.ignore_patterns(".git", "__pycache__", "selftest"))
    shutil.copytree(HERE / "cases", project / "cases")
    return project


def kit(project: Path, *args: str, timeout: float = 300) -> tuple[int, str]:
    command = [sys.executable, str(project / "addons" / "godot_kit" / "kit.py"), *args]
    try:
        result = subprocess.run(command, cwd=project, capture_output=True, text=True,
                                encoding="utf-8", errors="replace", timeout=timeout)
        return result.returncode, result.stdout + result.stderr
    except subprocess.TimeoutExpired:
        return -1, f"kit.py {' '.join(args)} hung"


def check_init(results: Results, project: Path) -> None:
    print("kit.py init", flush=True)
    code, output = kit(project, "init", "--dry-run")
    results.expect(code == 0 and "create  AGENTS.md" in output and not (project / "AGENTS.md").exists(), "--dry-run lists files without writing")
    code, output = kit(project, "init")
    expected = ["AGENTS.md", "CLAUDE.md", "GEMINI.md", ".claude/skills/write-test/SKILL.md", ".claude/settings.json",
                "test/.gdignore", "test/lib/project_suite.gd", "test/test_smoke.gd", ".scratch/.gdignore", ".gitignore"]
    missing = [name for name in expected if not (project / name).exists()]
    results.expect(code == 0 and not missing, f"init creates the scaffold (missing: {missing or 'none'})")
    results.expect("keep    godot_kit.toml" in output, "init keeps an existing godot_kit.toml")
    agents = (project / "AGENTS.md").read_text(encoding="utf-8")
    results.expect("{{" not in agents and "Godot Kit Sample" in agents, "init fills the AGENTS.md placeholders")
    code, output = kit(project, "init")
    results.expect(code == 0 and "[init] 0 created" in output, "a second init creates nothing")
    results.expect(output.isascii(), "init prints plain ASCII (any Windows console shows it)")
    for suite in (HERE / "sample_suites").iterdir():
        shutil.copy(suite, project / "test" / suite.name)


def check_godot_commands(results: Results, project: Path) -> None:
    print("kit.py lint and test on the sample project", flush=True)
    code, output = kit(project, "lint")
    results.expect(code == 0, "the sample project lints clean" + ("" if code == 0 else "\n" + output))
    code, output = kit(project, "test")
    results.expect(code == 0 and "ALL 4 RUNS PASSED" in output, "the smoke suite and the fps_matrix suite (3 runs) pass" + ("" if code == 0 else "\n" + output[-3000:]))
    results.expect("test_mover.tscn @ 12 fps" in output, "fps_matrix runs the suite at 12 fps")
    cases = {"cases/test_fails_check.tscn": "exit code 1", "cases/test_script_error.tscn": "script error",
             "cases/test_leaks_orphan.tscn": "orphan node"}
    for case, marker in cases.items():
        code, output = kit(project, "test", "--no-lint", case)
        results.expect(code == 1 and marker in output, f"{Path(case).stem} fails the run ({marker})")
    code, output = kit(project, "test", "--no-lint", "cases/test_fails_check.tscn")
    results.expect("PASS test_later_test_still_runs" in output, "a failing test does not stop later tests")

    print("kit.py scratch", flush=True)
    code, output = kit(project, "scratch", "cases/scratch_ok.gd", "--timeout", "20", "--", "--level=x")
    results.expect(code == 0 and "SCRATCH_OK speed=5" in output and "clock=true" in output and "--level=x" in output,
                   "a scratch script runs with autoloads and forwarded arguments" + ("" if code == 0 else "\n" + output[-2000:]))
    code, output = kit(project, "scratch", "cases/scratch_extends_node.gd")
    results.expect(code == 2 and "MUST inherit" in output, "a script that cannot run with -s is refused (exit 2: it never ran)")
    code, output = kit(project, "capture", "test", "test/test_mover.tscn", "--", "--x")
    results.expect(code == 2 and "only `scratch` and `capture scene`" in output, "`capture test` refuses arguments after --")

    print("kit.py check-runners", flush=True)
    code, output = kit(project, "check-runners", timeout=600)
    results.expect(code == 0, "check-runners passes" + ("" if code == 0 else "\n" + output[-3000:]))

    print("engine pin", flush=True)
    pinned = project / ".scratch" / "pinned.toml"
    pinned.write_text('[engine]\nversion = "0.0.1"\n', encoding="utf-8")
    code, output = kit(project, "test", "--no-lint", "--config", str(pinned))
    results.expect(code == 2 and "pins Godot 0.0.1" in output, "a pinned version that is not installed stops the run")
    code, output = kit(project, "test", "--no-lint", "--config", str(pinned))
    results.expect(code == 2 and "pins Godot 0.0.1" in output, "and still does when the engine's version is remembered")


def write_png(path: Path) -> None:
    """A valid 1x1 PNG: an asset Godot has to import."""
    def chunk(kind: bytes, data: bytes) -> bytes:
        return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data) & 0xFFFFFFFF)
    header = struct.pack(">IIBBBBB", 1, 1, 8, 2, 0, 0, 0)
    path.write_bytes(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", header) + chunk(b"IDAT", zlib.compress(b"\x00\xff\x00\x00")) + chunk(b"IEND", b""))


def check_import(results: Results, project: Path) -> None:
    print("kit.py import", flush=True)
    write_png(project / "game" / "new_texture.png")
    code, output = kit(project, "import")
    results.expect(code == 0 and "imported game/new_texture.png" in output and (project / "game" / "new_texture.png.import").exists(),
                   "import imports a new asset and names it" + ("" if code == 0 else "\n" + output[-2000:]))
    write_png(project / "game" / "added_later.png")
    code, output = kit(project, "test", "--no-lint", "test/test_smoke.tscn")
    results.expect(code == 0 and "[import]" in output and (project / "game" / "added_later.png.import").exists(),
                   "test imports a new asset before running" + ("" if code == 0 else "\n" + output[-2000:]))


# A project that does not vendor the kit and has no godot_kit.toml, run by a
# kit that lives elsewhere (--project), with a class_name the editor never scanned.
BARE_FILES = {
    "project.godot": "config_version=5\n",
    "lib/typed.gd": "class_name BareKitTyped\nextends RefCounted\n",
    "probe.gd": 'extends SceneTree\n\n\nfunc _initialize() -> void:\n\tprint("BARE_OK")\n\tquit(0)\n',
}
# Scripts outside that project, passed by absolute path.
OUTSIDE_FILES = {
    "echo.gd": (
        "extends SceneTree\n\n\nfunc _initialize() -> void:\n"
        "\tfor arg: String in OS.get_cmdline_user_args():\n\t\tprint(\"ARG[%s]\" % arg)\n"
        '\tprint("UNICODE é → ✓ 日本")\n\tprint("TO_STDOUT")\n\tprinterr("TO_STDERR")\n\tquit(7)\n'
    ),
    "live.gd": ('extends SceneTree\n\n\nfunc _initialize() -> void:\n\tprint("LIVE_EARLY")\n'
                '\tOS.delay_msec(3000)\n\tprint("LIVE_LATE")\n\tquit(0)\n'),
    "broken.gd": ('extends SceneTree\n\n\nfunc _initialize() -> void:\n\t_broken()\n\tprint("AFTER_ERROR")\n\tquit(0)\n\n\n'
                  "func _broken() -> void:\n\tvar missing: Node = null\n\tprint(missing.name)\n"),
    "hang.gd": "extends SceneTree\n\n\nfunc _initialize() -> void:\n\twhile true:\n\t\tOS.delay_msec(100)\n\tquit(0)\n",
    # The error aborts _init() before its quit(): without --strict this idles until the watchdog.
    "abort_init.gd": "extends SceneTree\n\n\nfunc _init() -> void:\n\tvar missing: Node = null\n\tprint(missing.name)\n\tquit(0)\n",
}
FORWARDED = ["--level=x", "two words", '--quote="q"', "été", "--path=elsewhere"]


def kit_here(cwd: Path, *args: str, timeout: float = 120, godot_bin: str | None = None) -> tuple[int, str, str]:
    """Runs this repository's kit.py (not a vendored copy) and returns (code, stdout, stderr)."""
    env = dict(os.environ)
    if godot_bin is not None:
        env["GODOT_BIN"] = godot_bin
    try:
        result = subprocess.run([sys.executable, str(KIT / "kit.py"), *args], cwd=cwd, capture_output=True, text=True,
                                encoding="utf-8", errors="replace", timeout=timeout, env=env)
        return result.returncode, result.stdout, result.stderr
    except subprocess.TimeoutExpired:
        return -1, "", f"kit.py {' '.join(args)} hung"


def check_bare_project(results: Results, tmp: Path) -> None:
    print("kit.py scratch on a bare project that does not vendor the kit", flush=True)
    bare, scanned, outside = tmp / "bare", tmp / "bare_scanned", tmp / "outside"
    for root, files in ((bare, BARE_FILES), (scanned, BARE_FILES), (outside, OUTSIDE_FILES)):
        write_tree(root, files)
    project = ["--project", str(bare)]
    code, out, err = kit_here(tmp, "scratch", *project, "--no-import", "probe.gd")
    results.expect(code == 0 and "BARE_OK" in out and not (bare / ".godot").exists(),
                   "--no-import runs a relative script and leaves no .godot" + ("" if code == 0 else "\n" + out + err))
    no_import = tmp / "no_import.toml"
    no_import.write_text("[engine]\nauto_import = false\n", encoding="utf-8")
    code, out, err = kit_here(tmp, "scratch", *project, "--config", str(no_import), "probe.gd")
    results.expect(code == 0 and not (bare / ".godot").exists(), "[engine] auto_import = false does the same")
    code, out, err = kit_here(tmp, "scratch", "--project", str(scanned), "probe.gd")
    results.expect(code == 0 and "[import]" in out and (scanned / ".godot").is_dir(),
                   "without them the same run imports first (the check can fail)")
    code, out, err = kit_here(tmp, "scratch", *project, "--no-import", str(outside / "echo.gd"), "--", *FORWARDED)
    results.expect(code == 7, f"the script's own exit code comes through (exit {code})" + ("" if code == 7 else "\n" + out + err))
    args = [line[4:-1] for line in out.splitlines() if line.startswith("ARG[")]
    results.expect(args == FORWARDED, f"a script outside the project gets the arguments after -- unchanged ({args})")
    results.expect("UNICODE é → ✓ 日本" in out, "non-ASCII output comes through unchanged as UTF-8")
    results.expect("TO_STDOUT" in out and "TO_STDOUT" not in err and "TO_STDERR" in err and "TO_STDERR" not in out,
                   "stdout and stderr stay apart")
    _check_live_output(results, bare, outside / "live.gd")
    code, out, err = kit_here(tmp, "scratch", *project, "--no-import", str(outside / "broken.gd"))
    results.expect(code == 0 and "AFTER_ERROR" in out, f"without --strict a script error that exits 0 passes (exit {code})")
    code, out, err = kit_here(tmp, "scratch", *project, "--no-import", "--strict", str(outside / "broken.gd"))
    results.expect(code == 3 and "--strict" in err, f"--strict exits 3 on it (exit {code})")
    tag = f"kit-selftest-strict={os.getpid()}"
    started = time.time()
    code, out, err = kit_here(tmp, "scratch", *project, "--no-import", "--strict", "--timeout", "60", str(outside / "abort_init.gd"), "--", tag)
    elapsed = time.time() - started
    results.expect(code == 3 and "SCRIPT ERROR" in err and "at: _init" in err and elapsed < 10,
                   f"--strict ends a run whose _init() errs before quit(), with the error's location (exit {code}, {elapsed:.1f}s of a 60 s timeout)"
                   + ("" if code == 3 else "\n" + out + err))
    code, out, err = kit_here(tmp, "leftovers", f"--needle={tag}")
    results.expect(code == 0, "and leaves no Godot behind")
    code, out, err = kit_here(tmp, "scratch", *project, "--no-import", "--timeout", "3", str(outside / "hang.gd"))
    results.expect(code == 124, f"a hung script exits 124 (exit {code})")
    code, out, err = kit_here(tmp, "scratch", *project, "--no-import", "probe.gd", godot_bin=str(tmp / "no_such_godot.exe"))
    results.expect(code == 2 and "GODOT_BIN=" in err, f"a GODOT_BIN that does not exist exits 2 (exit {code})")
    _check_leftovers_command(results, tmp, bare, outside / "hang.gd")


def _check_live_output(results: Results, bare: Path, script: Path) -> None:
    """The first line must reach the caller while the script still runs (it sleeps 3 s before its last)."""
    command = [sys.executable, str(KIT / "kit.py"), "scratch", "--project", str(bare), "--no-import", str(script)]
    started = time.time()
    early_at = None
    with subprocess.Popen(command, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, encoding="utf-8",
                          errors="replace") as proc:
        assert proc.stdout is not None
        for line in proc.stdout:
            if "LIVE_EARLY" in line and early_at is None:
                early_at = time.time() - started
        proc.wait(timeout=60)
    ended = time.time() - started
    results.expect(proc.returncode == 0 and early_at is not None and ended - early_at > 2.0,
                   f"output streams live (first line at {early_at}s, end at {ended:.1f}s)")


def _check_leftovers_command(results: Results, tmp: Path, bare: Path, hang: Path) -> None:
    print("kit.py leftovers", flush=True)
    tag = f"kit-selftest-run={os.getpid()}-{int(time.time())}"
    code, out, err = kit_here(tmp, "leftovers", "--needle", tag)
    results.expect(code == 0, f"no process holds the tag yet (exit {code}), and no project is needed")
    command = [sys.executable, str(KIT / "kit.py"), "scratch", "--project", str(bare), "--no-import", "--timeout", "90", str(hang), "--", tag]
    run = subprocess.Popen(command, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        deadline = time.time() + 30
        code, out, err = kit_here(tmp, "leftovers", "--needle", tag)
        while code != 1 and time.time() < deadline:
            time.sleep(0.5)
            code, out, err = kit_here(tmp, "leftovers", "--needle", tag)
        results.expect(code == 1 and out.count("pid ") == 1 and tag in out, "a tagged run is listed by its tag (exit 1)")
        time.sleep(1)
        results.expect(run.poll() is None, "listing never kills it")
        code, out, err = kit_here(tmp, "leftovers", "--reap")
        results.expect(code == 2 and run.poll() is None, "--reap without --needle is refused and kills nothing")
        code, out, err = kit_here(tmp, "leftovers", "--needle", tag, "--reap")
        results.expect(code == 1 and "reaped 1 of 1" in out, "--reap kills it" + ("" if code == 1 else "\n" + out + err))
        run.wait(timeout=30)
        code, out, err = kit_here(tmp, "leftovers", "--needle", tag)
        results.expect(code == 0, "nothing holds the tag afterwards")
    finally:
        if run.poll() is None:
            run.kill()
            run.wait(timeout=30)
        kit_here(tmp, "leftovers", "--needle", tag, "--reap")


def check_capture(results: Results, project: Path) -> None:
    print("kit.py capture (display, GPU and ffmpeg)", flush=True)
    code, output = kit(project, "capture", "scene", "game/main.tscn", "--scene-camera", "--at", "1")
    shot = project / "movies" / "main_scene.png"
    results.expect(code == 0 and shot.is_file() and _not_blank(shot), "a screenshot through the scene's camera" + ("" if code == 0 else "\n" + output[-2000:]))
    results.expect((project / "movies" / ".gdignore").exists(), "the capture folder is hidden from Godot's import")
    code, output = kit(project, "capture", "scene", "game/main.tscn", "--sheet", "4", "--duration", "2")
    sheet = project / "movies" / "main_sheet.png"
    results.expect(code == 0 and sheet.is_file() and _not_blank(sheet), "a contact sheet of 4 frames" + ("" if code == 0 else "\n" + output[-2000:]))
    # --at=5 after -- belongs to the scene: the capturer still shoots at its own --at.
    code, output = kit(project, "capture", "scene", "cases/capture_stage.tscn", "--scene-camera", "--verbose", "--output", "movies/staged.png", "--", "--tint=red", "--at=5")
    staged = project / "movies" / "staged.png"
    results.expect(code == 0 and "[StageArgs] --tint=red --at=5" in output and "captured at 0." in output and staged.is_file(),
                   "arguments after -- reach the captured scene, not the capturer" + ("" if code == 0 else "\n" + output[-2000:]))
    code, output = kit(project, "capture", "scene", "cases/capture_stage.tscn", "--scene-camera", "--sheet", "2", "--duration", "1",
                       "--output", "movies/staged_sheet.png", "--", "--tint=blue")
    sheet = project / "movies" / "staged_sheet.png"
    results.expect(code == 0 and sheet.is_file(), "the capturer's own options still apply when arguments are forwarded" + ("" if code == 0 else "\n" + output[-2000:]))
    code, output = kit(project, "capture", "scene", "cases/capture_grid.tscn", "--verbose")
    results.expect(code == 0 and "size (30.0," in output, "the automatic framing covers GridMap cells" + ("" if code == 0 else "\n" + output[-2000:]))
    code, output = kit(project, "capture", "test", "test/test_mover.tscn", "--duration", "1")
    video = project / "movies" / "test_mover.mp4"
    results.expect(code == 0 and video.is_file() and video.stat().st_size > 1000, "a test recording as MP4" + ("" if code == 0 else "\n" + output[-2000:]))


def _not_blank(image_path: Path) -> bool:
    """True when the PNG has more than one color (a capture, not a cleared screen)."""
    try:
        from PIL import Image
    except ImportError:
        return image_path.stat().st_size > 2000
    with Image.open(image_path) as image:
        extrema = image.convert("L").getextrema()
        return extrema[1] - extrema[0] > 10


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--capture", action="store_true", help="Also run captures (needs a display, a GPU and ffmpeg)")
    parser.add_argument("--keep", action="store_true", help="Keep the temp project")
    args = parser.parse_args()
    # Failure messages quote engine output (UTF-8): never crash on a narrow console encoding.
    for stream in (sys.stdout, sys.stderr):
        if hasattr(stream, "reconfigure"):
            stream.reconfigure(encoding="utf-8", errors="replace")
    results = Results()
    check_lint_rules(results)
    check_version_cache(results)
    tmp = Path(tempfile.mkdtemp(prefix="godot_kit_selftest_"))
    try:
        project = build_sample(tmp)
        check_init(results, project)
        check_godot_commands(results, project)
        check_import(results, project)
        check_bare_project(results, tmp)
        if args.capture:
            check_capture(results, project)
    finally:
        if args.keep:
            print(f"\nKept the temp project: {tmp / 'project'}", flush=True)
        else:
            shutil.rmtree(tmp, ignore_errors=True)
    print(f"\n[selftest] {'all checks passed' if not results.failures else f'{len(results.failures)} check(s) failed:'}", flush=True)
    for failure in results.failures:
        print(f"  - {failure.splitlines()[0]}", flush=True)
    return 1 if results.failures else 0


if __name__ == "__main__":
    sys.exit(main())
