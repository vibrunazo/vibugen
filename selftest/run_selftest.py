#!/usr/bin/env python3
"""Self-test for godot-agent-kit. Run it after any change to the kit:

    python selftest/run_selftest.py             # lint rules + every command on a sample project
    python selftest/run_selftest.py --capture   # also capture (needs a display, a GPU and ffmpeg; Forward+
                                                #   and Compatibility for the several-shots check)
    python selftest/run_selftest.py --keep      # keep the temp project for inspection

The lint rules are checked in-process against small generated projects: every
rule must fire on its positive case and stay silent on the negative one, and
so is the remembered `godot --version` (with a stand-in engine), and so are
the process listing (a listing that fails is never "none") and reaping (a
kill spares a pid that no longer names the process listed). Then
sample_project/ is copied to a temp folder, the kit is vendored into it at
addons/godot_kit/, and every command runs against it as an agent would run it:
init, lint, test (suites, fps_matrix, and cases that must fail), scratch,
check-runners (twice at once, as two sessions would) and an engine pin
mismatch. Last, this repository's kit.py runs
`scratch` and `leftovers` on a bare project that does not vendor the kit (no
godot_kit.toml, never scanned by the editor), `export` on never-scanned
projects, and `run-export` on a desktop export of one (a Web or desktop
export is skipped, loudly, when Godot has no templates for it). With
--capture, every kind of capture (screenshot, contact sheet, scene video,
suite recording) must also run with V-Sync off. Needs Godot (GODOT_BIN or
`godot` on PATH); takes about three minutes.
"""

from __future__ import annotations

import argparse
import contextlib
import dataclasses
import io
import os
import platform
import shutil
import struct
import subprocess
import sys
import tempfile
import time
import uuid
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
        self.skips: list[str] = []
        self.notes: list[str] = []

    def skip(self, message: str) -> None:
        print(f"  SKIP {message}", flush=True)
        self.skips.append(message)

    def note(self, message: str) -> None:
        print(f"  NOTE {message}", flush=True)
        self.notes.append(message)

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


def _listing_times_out(command, **kwargs):
    raise subprocess.TimeoutExpired(command, kwargs.get("timeout", 30))


def _listing_fails(command, **kwargs):
    empty = "" if kwargs.get("text") else b""
    return subprocess.CompletedProcess(command, 1, stdout=empty, stderr="query failed" if kwargs.get("text") else b"query failed")


def check_process_reaping(results: Results) -> None:
    """Process listing and reaping on this machine, in-process: a listing that
    fails or never answers is an error (leftovers exits 3), never "none"; a
    kill spares a pid that no longer names the process listed (another start
    time: what a pid reused since the listing looks like) and kills the one
    that does."""
    print("process listing and reaping", flush=True)
    from cli import leftovers
    real_run = subprocess.run
    for label, fake in (("never answers", _listing_times_out), ("fails", _listing_fails)):
        subprocess.run = fake  # godot_env.subprocess is this module
        stderr = io.StringIO()
        try:
            try:
                godot_env.headless_godot_processes("kit-selftest")
                raised = False
            except godot_env.ProcessListError:
                raised = True
            with contextlib.redirect_stderr(stderr), contextlib.redirect_stdout(io.StringIO()):
                code = leftovers.run(argparse.Namespace(needle="kit-selftest", exe=[], reap=False), None)
        finally:
            subprocess.run = real_run
        results.expect(raised and code == 3 and "unknown" in stderr.getvalue(),
                       f"a listing that {label} is an error, not 'none' (leftovers exits {code})")
    with tempfile.TemporaryDirectory(prefix="kit_nopath_") as empty:
        result = subprocess.run([sys.executable, str(KIT / "kit.py"), "leftovers", "--needle", "kit-selftest"],
                                env=dict(os.environ, PATH=empty), cwd=empty, capture_output=True, text=True, timeout=60)
    results.expect(result.returncode == 3, f"leftovers exits 3 when it cannot list at all (no PowerShell or ps on PATH; exit {result.returncode})"
                   + ("" if result.returncode == 3 else "\n" + result.stdout + result.stderr))

    tag = f"kit-reap-{uuid.uuid4().hex[:8]}"
    bystander = subprocess.Popen([sys.executable, "-c", "import time; time.sleep(60)", "--headless", tag])
    try:
        mine: list[godot_env.GodotProcess] = []
        deadline = time.time() + 15
        while not mine and time.time() < deadline:
            listed = godot_env.headless_godot_processes(tag, (godot_env.executable_name(sys.executable),))
            mine = [p for p in listed if p.pid == bystander.pid]
        if not results.expect(len(mine) == 1 and mine[0].started != "", "the listing finds a tagged process, with its start time"):
            return
        stamp = mine[0].started
        reused = dataclasses.replace(mine[0], started=str(int(stamp) - 10_000_000) if stamp.isdigit() else stamp + " earlier")
        killed = godot_env.kill_godot_processes([reused])
        time.sleep(0.5)
        results.expect(killed == [] and bystander.poll() is None, "a pid that now names another process (another start time) is not killed")
        killed = godot_env.kill_godot_processes(mine)
        try:
            code = bystander.wait(timeout=10)
        except subprocess.TimeoutExpired:
            code = None
        expected = godot_env.REAPED_EXIT_CODE if os.name == "nt" else -9
        results.expect(killed == [bystander.pid] and code == expected, f"the process listed is killed (exit {code}, expected {expected})")
    finally:
        if bystander.poll() is None:
            bystander.kill()
            bystander.wait(timeout=10)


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
    results.expect(code == 2 and "only `scratch`, `run-export` and `capture scene`" in output, "`capture test` refuses arguments after --")
    frames = "cases/capture_frames.tscn"
    code, output = kit(project, "capture", "scene", frames, "--at", "0.3", "--at", "0.5", "--output", "movies/one.png")
    results.expect(code == 2 and "1 --output for 2 --at" in output, "a repeated --at needs one --output each (exit 2)")
    code, output = kit(project, "capture", "scene", frames, "--at", "0.3", "--output", "movies/a.png", "--at", "0.5", "--output", "movies/./a.png")
    results.expect(code == 2 and "same file" in output, "two --at may not write the same file (exit 2)")
    code, output = kit(project, "capture", "scene", frames, "--sheet", "2", "--at", "0.3", "--output", "movies/a.png", "--at", "0.5", "--output", "movies/b.png")
    results.expect(code == 2 and "screenshots only" in output, "a repeated --at refuses --sheet (exit 2)")

    # Two at once start the same fixtures with the same command lines but for
    # their tags: each must count, wait on and reap only its own runs.
    print("kit.py check-runners, twice at once", flush=True)
    command = [sys.executable, str(project / "addons" / "godot_kit" / "kit.py"), "check-runners"]
    runs = [subprocess.Popen(command, cwd=project, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                             text=True, encoding="utf-8", errors="replace") for _ in range(2)]
    outcomes: list[tuple[int, str]] = []
    for run in runs:
        try:
            output, _ = run.communicate(timeout=600)
        except subprocess.TimeoutExpired:
            run.kill()
            output = run.communicate()[0] + "\ncheck-runners hung"
        outcomes.append((run.returncode, output))
    failed = [output[-3000:] for code, output in outcomes if code != 0]
    results.expect(not failed, "check-runners passes, twice at once (each touches only its own runs)" + "".join("\n" + output for output in failed))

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

# Export presets: "Pack" has no options section (Godot then prints harmless
# ERROR lines), "Missing template" names custom templates that do not exist.
EXPORT_PRESETS = """[preset.0]

name="Web"
platform="Web"
runnable=true
export_filter="all_resources"
include_filter=""
exclude_filter=""
export_path=""

[preset.0.options]

variant/thread_support=false

[preset.1]

name="Pack"
platform="Web"
runnable=false
export_filter="all_resources"
include_filter=""
exclude_filter=""
export_path=""

[preset.2]

name="Missing template"
platform="Web"
runnable=false
export_filter="all_resources"
include_filter=""
exclude_filter=""
export_path=""

[preset.2.options]

custom_template/debug="res://no_such_template.zip"
custom_template/release="res://no_such_template.zip"
"""
# A never-scanned game: a new asset and a class_name the export must import
# and register itself. Run from its pack, it prints the texture's width.
EXPORT_GAME_FILES = {
    "project.godot": 'config_version=5\n\n[application]\n\nrun/main_scene="res://main.tscn"\n',
    "thing.gd": "## A sprite with a global class.\nclass_name KitExportThing\nextends Sprite2D\n",
    "main.gd": (
        "## Proves the export holds the class and the imported texture. Then, for\n"
        "## run-export: prints its arguments, errs with --error, never quits with\n"
        "## --hang, else quits with --code=N (default 0).\nextends Node\n\n\n"
        "func _ready() -> void:\n\tvar thing: KitExportThing = KitExportThing.new()\n"
        '\tthing.texture = preload("res://dot.png")\n\tadd_child(thing)\n'
        '\tprint("EXPORT_RAN width=%d" % thing.texture.get_width())\n'
        "\tvar args: PackedStringArray = OS.get_cmdline_user_args()\n"
        '\tfor arg: String in args:\n\t\tprint("ARG[%s]" % arg)\n'
        '\tprinterr("TO_STDERR")\n'
        '\tif "--hang" in args:\n\t\treturn\n'
        '\tif "--error" in args:\n\t\tvar empty: Array = []\n\t\tprint(empty[3])\n'
        "\tvar code: int = 0\n"
        '\tfor arg: String in args:\n\t\tif arg.begins_with("--code="):\n\t\t\tcode = int(arg.substr(7))\n'
        "\tget_tree().quit(code)\n"
    ),
    "main.tscn": '[gd_scene format=3]\n\n[ext_resource type="Script" path="res://main.gd" id="1"]\n\n[node name="Main" type="Node"]\nscript = ExtResource("1")\n',
    "export_presets.cfg": EXPORT_PRESETS,
}
# The host's desktop preset and binary name: (platform, file) by sys.platform.
DESKTOP_TARGETS = {"win32": ("Windows Desktop", "game.exe"), "linux": ("Linux", "game.x86_64")}
DESKTOP_PRESET = """
[preset.3]

name="Desktop"
platform="{platform}"
runnable=true
export_filter="all_resources"
include_filter=""
exclude_filter=""
export_path=""

[preset.3.options]

binary_format/embed_pck=false
"""


def desktop_target() -> tuple[str, str] | None:
    """(preset platform, binary name) for this machine, or None where the
    selftest has no desktop export (macOS, not x86_64)."""
    if platform.machine().lower() not in ("x86_64", "amd64"):
        return None
    return DESKTOP_TARGETS.get(sys.platform)


def export_game_files() -> dict[str, str]:
    target = desktop_target()
    desktop = DESKTOP_PRESET.format(platform=target[0]) if target else ""
    return {**EXPORT_GAME_FILES, "export_presets.cfg": EXPORT_PRESETS + desktop}


# Godot exits 0 from this export (and writes it): the autoload does not parse.
EXPORT_BROKEN_FILES = {
    "project.godot": 'config_version=5\n\n[autoload]\n\nBroken="*res://broken.gd"\n',
    "broken.gd": "## Does not parse.\nextends Node\n\n\nfunc _ready() -> void:\n\tvar x: int = \n",
    "export_presets.cfg": EXPORT_PRESETS,
}
# An editor plugin that never returns: the export hangs until the watchdog.
EXPORT_HANG_FILES = {
    "project.godot": 'config_version=5\n\n[editor_plugins]\n\nenabled=PackedStringArray("res://addons/hang/plugin.cfg")\n',
    "addons/hang/plugin.cfg": '[plugin]\n\nname="hang"\ndescription=""\nauthor=""\nversion="1"\nscript="plugin.gd"\n',
    "addons/hang/plugin.gd": "@tool\nextends EditorPlugin\n\n\nfunc _enter_tree() -> void:\n\twhile true:\n\t\tpass\n",
    "export_presets.cfg": EXPORT_PRESETS,
}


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


def check_export(results: Results, tmp: Path) -> None:
    print("kit.py export on never-scanned projects", flush=True)
    game, broken, hang, bare = tmp / "export_game", tmp / "export_broken", tmp / "export_hang", tmp / "export_bare"
    for root, files in ((game, export_game_files()), (broken, EXPORT_BROKEN_FILES), (hang, EXPORT_HANG_FILES),
                        (bare, {"project.godot": "config_version=5\n"})):
        write_tree(root, files)
    write_png(game / "dot.png")
    out = tmp / f"kit-export-{os.getpid()}"
    code, o, e = kit_here(tmp, "export", "--project", str(game), "Nope", str(out / "nope.pck"), "--mode", "pack")
    results.expect(code == 2 and '"Web", "Pack", "Missing template"' in e and not (game / ".godot").exists(),
                   f"an unknown preset exits 2, lists the presets, and Godot never starts (exit {code})")
    code, o, e = kit_here(tmp, "export", "--project", str(bare), "Web", str(out / "bare.pck"), "--mode", "pack")
    results.expect(code == 2 and "export_presets.cfg" in e and not (bare / ".godot").exists(),
                   f"a project without export_presets.cfg exits 2 (exit {code})")

    pack = out / "pack" / "game.pck"
    code, o, e = kit_here(tmp, "export", "--project", str(game), "Pack", str(pack), "--mode", "pack")
    if code == 1 and "Godot crashed" in e:
        crash = next(line.strip() for line in e.splitlines() if "Godot crashed" in line)
        results.note(f"Godot crashed as the export ended ({crash}), as it does on the first editor run after another "
                     "engine version ran one; the export was retried once on a new copy")
        game = tmp / "export_game_retry"
        write_tree(game, export_game_files())
        write_png(game / "dot.png")
        code, o, e = kit_here(tmp, "export", "--project", str(game), "Pack", str(pack), "--mode", "pack")
    results.expect(code == 0 and pack.is_file() and pack.stat().st_size > 0,
                   f"a pack export of a never-scanned project passes, into a folder it creates, despite Godot's harmless ERROR lines (exit {code})"
                   + ("" if code == 0 else "\n" + o[-1500:] + e[-1500:]))
    if code == 0:
        engine = godot_env.resolve_godot(load_project(str(game), None))
        ran = godot_env.run_watched([engine, "--headless", "--main-pack", str(pack)], 30, tmp)
        results.expect(ran.returncode == 0 and "EXPORT_RAN width=1" in ran.stdout,
                       "the pack runs, with the class and the asset the export imported itself" + ("" if ran.returncode == 0 else "\n" + ran.output[-1500:]))
    code, o, e = kit_here(tmp, "export", "--project", str(game), "Pack", str(pack), "--mode", "pack")
    results.expect(code == 0, f"exporting again over the same file passes (exit {code})")

    web = out / "web" / "index.html"
    code, o, e = kit_here(tmp, "export", "--project", str(game), "Web", str(web))
    missing = [line.strip() for line in (o + e).splitlines() if line.strip().endswith((".zip", ".x86_64", ".exe")) and "export_templates" in line]
    if code == 1 and "No export template found" in o + e:
        results.skip(f"the Web release export: this engine has no Web export templates installed (Godot looked for {', '.join(missing) or 'them'})")
    else:
        results.expect(code == 0 and web.is_file() and web.stat().st_size > 0 and (out / "web" / "index.wasm").is_file(),
                       f"a Web release export writes index.html and its files (exit {code})" + ("" if code == 0 else "\n" + o[-1500:] + e[-1500:]))

    stale = out / "stale" / "index.html"
    stale.parent.mkdir(parents=True)
    stale.write_text("from an earlier export\n", encoding="utf-8")
    code, o, e = kit_here(tmp, "export", "--project", str(game), "Missing template", str(stale))
    results.expect(code == 1 and "Cannot export project" in e and "earlier export left" in e,
                   f"a missing template fails the export, and an older output at its path does not pass it (exit {code})")
    broken_pack = out / "broken" / "game.pck"
    code, o, e = kit_here(tmp, "export", "--project", str(broken), "Pack", str(broken_pack), "--mode", "pack")
    results.expect(code == 1 and "script error: SCRIPT ERROR" in e and "Godot exited" not in e and broken_pack.is_file(),
                   f"a script error fails an export Godot itself passed (exit 0, output written) (exit {code})")

    started = time.time()
    code, o, e = kit_here(tmp, "export", "--project", str(hang), "Pack", str(out / "hang" / "game.pck"), "--mode", "pack", "--timeout", "8")
    results.expect(code == 124 and time.time() - started < 40, f"a hung export exits 124 at --timeout (exit {code})")
    _check_run_export(results, tmp, game, out)
    target = desktop_target()
    code, o, e = kit_here(tmp, "leftovers", f"--needle={out.name}", *(["--exe", target[1]] if target else []))
    results.expect(code == 0, "and no export or exported game is left behind" + ("" if code == 0 else "\n" + o))


def _check_run_export(results: Results, tmp: Path, game: Path, out: Path) -> None:
    print("kit.py run-export on a desktop export", flush=True)
    code, o, e = kit_here(tmp, "run-export", str(out / "no_such_game.exe"))
    results.expect(code == 2, f"a binary that does not exist exits 2 (exit {code})")
    target = desktop_target()
    if target is None:
        results.skip(f"the desktop export and run-export: the selftest has no desktop preset for {sys.platform} on {platform.machine()}")
        return
    name = target[1]
    release = out / "desktop" / name
    code, o, e = kit_here(tmp, "export", "--project", str(game), "Desktop", str(release))
    if code == 1 and "No export template found" in o + e:
        missing = [line.strip() for line in (o + e).splitlines() if "export_templates" in line]
        results.skip(f"the desktop export and run-export: this engine has no {target[0]} export templates installed "
                     f"(Godot looked for {', '.join(missing) or 'them'})")
        return
    results.expect(code == 0 and release.is_file(), f"a desktop release export writes {name} (exit {code})"
                   + ("" if code == 0 else "\n" + o[-1500:] + e[-1500:]))
    if code != 0:
        return
    forwarded = ["--code=7", "two words", "été"]
    code, o, e = kit_here(tmp, "run-export", str(release), "--", *forwarded)
    got = [line[4:-1] for line in o.splitlines() if line.startswith("ARG[")]
    results.expect(code == 7 and "EXPORT_RAN width=1" in o and got == forwarded and "TO_STDERR" in e and "TO_STDERR" not in o,
                   f"run-export runs the release build with the arguments after --, its own exit code, stdout and stderr apart (exit {code}, {got})"
                   + ("" if code == 7 else "\n" + o[-1500:] + e[-1500:]))
    tag = f"kit-run-export={os.getpid()}"
    started = time.time()
    code, o, e = kit_here(tmp, "run-export", str(release), "--timeout", "3", "--", "--hang", tag)
    results.expect(code == 124 and time.time() - started < 20, f"a game that never quits exits 124 (exit {code})")
    _check_exported_game_dies_with_kit(results, tmp, release, tag)

    debug = out / "desktop_debug" / name
    code, o, e = kit_here(tmp, "export", "--project", str(game), "Desktop", str(debug), "--mode", "debug")
    results.expect(code == 0 and debug.is_file(), f"a desktop debug export writes {name} (exit {code})")
    if code != 0:
        return
    wrapper = debug.with_name(f"{debug.stem}.console{debug.suffix}")
    started = time.time()
    code, o, e = kit_here(tmp, "run-export", str(wrapper if wrapper.is_file() else debug), "--strict", "--timeout", "60", "--", "--error")
    elapsed = time.time() - started
    header = next((line for line in o.splitlines() if line.startswith("[run-export]")), "")
    results.expect(code == 3 and "SCRIPT ERROR" in e and elapsed < 15 and header.endswith(name),
                   f"--strict ends a debug build at its script error (exit {code}, {elapsed:.1f}s of a 60 s timeout)"
                   + (", run as the game, not its console wrapper" if wrapper.is_file() else "")
                   + ("" if code == 3 else "\n" + o[-1500:] + e[-1500:]))


def _check_exported_game_dies_with_kit(results: Results, tmp: Path, binary: Path, tag: str) -> None:
    """leftovers finds a running exported game by name and tag, and a killed kit takes it along."""
    name = binary.name
    command = [sys.executable, str(KIT / "kit.py"), "run-export", str(binary), "--timeout", "60", "--", "--hang", tag]
    run = subprocess.Popen(command, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        deadline = time.time() + 20
        code, o, e = kit_here(tmp, "leftovers", "--exe", name, f"--needle={tag}")
        while code != 1 and time.time() < deadline:
            time.sleep(0.5)
            code, o, e = kit_here(tmp, "leftovers", "--exe", name, f"--needle={tag}")
        results.expect(code == 1 and o.count("pid ") == 1, f"leftovers --exe {name} finds the running game by its tag")
        code, o, e = kit_here(tmp, "leftovers", f"--needle={tag}")
        results.expect(code == 0, "without --exe it is not listed: it is not named Godot")
        run.kill()
        run.wait(timeout=30)
        deadline = time.time() + 5
        code, o, e = kit_here(tmp, "leftovers", "--exe", name, f"--needle={tag}")
        while code != 0 and time.time() < deadline:
            time.sleep(0.25)
            code, o, e = kit_here(tmp, "leftovers", "--exe", name, f"--needle={tag}")
        results.expect(code == 0, "a killed kit takes the game with it")
    finally:
        if run.poll() is None:
            run.kill()
            run.wait(timeout=30)
        kit_here(tmp, "leftovers", "--exe", name, f"--needle={tag}", "--reap")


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
    _check_vsync_off(results, project)
    _check_several_shots(results, project)


# What cases/capture_frames.gd prints when its window runs without V-Sync.
VSYNC_OFF = "[CaptureFrames] V-Sync: disabled"


def _check_vsync_off(results: Results, project: Path) -> None:
    """Sheets and videos (scene and suite) run with V-Sync off, like screenshots
    (checked with them): with it on, a sleeping monitor slows Godot to a few
    frames a second and captures time out. This cannot put the display to
    sleep; it checks the mode the window really got."""
    frames = "cases/capture_frames.tscn"
    for what, output_file, args in (("a contact sheet", "vsync_sheet.png", ["scene", frames, "--scene-camera", "--sheet", "2", "--duration", "0.5"]),
                                    ("a scene video", "vsync_scene.mp4", ["scene", frames, "--scene-camera", "--video", "--duration", "0.5"]),
                                    ("a test recording", "vsync_test.mp4", ["test", frames, "--duration", "0.5"])):
        code, output = kit(project, "capture", *args, "--verbose", "--output", f"movies/{output_file}")
        passed = code == 0 and VSYNC_OFF in output
        results.expect(passed, f"{what} runs with V-Sync off" + ("" if passed else "\n" + output[-2000:]))


# Game seconds of the shots compared: two adjacent frames ((F - 0.5) / 60 picks
# frame F exactly), 0.5 s (summed 1/60 steps fall short of it: frame 31) and 0.75 s.
SHOT_TIMES = ["0.325", "0.341667", "0.5", "0.75"]
# What Godot's start-up banner says for each renderer the selftest sets.
RENDERER_BANNERS = {"gl_compatibility": " - Compatibility - ", "forward_plus": " - Forward+ - "}


def _check_several_shots(results: Results, project: Path) -> None:
    """Several --at in one launch save the same bytes as one launch per --at,
    on both renderers; a shot that cannot be written fails the run by name."""
    settings = project / "project.godot"
    original = settings.read_text(encoding="utf-8")
    common = ["capture", "scene", "cases/capture_frames.tscn", "--scene-camera", "--full-res"]
    try:
        for method, banner in RENDERER_BANNERS.items():
            settings.write_text(original.replace('renderer/rendering_method="gl_compatibility"', f'renderer/rendering_method="{method}"'),
                                encoding="utf-8", newline="\n")
            several: list[str] = []
            for at in SHOT_TIMES:
                several += ["--at", at, "--output", f"movies/{method}_several_{at}.png"]
            code, output = kit(project, *common, "--verbose", *several)
            if banner not in output:
                if method == "gl_compatibility":
                    results.expect(False, f"{method}: Godot's banner names the renderer\n{output[-2000:]}")
                else:
                    results.skip(f"{method}: Godot did not start this renderer (no '{banner.strip(' -')}' banner)")
                continue
            if not results.expect(code == 0 and output.count("Screenshot captured at") == len(SHOT_TIMES),
                                  f"{method}: {len(SHOT_TIMES)} screenshots in one launch" + ("" if code == 0 else "\n" + output[-2000:])):
                continue
            results.expect(VSYNC_OFF in output, f"{method}: screenshots run with V-Sync off")
            mismatched: list[str] = []
            for at in SHOT_TIMES:
                code, output = kit(project, *common, "--at", at, "--output", f"movies/{method}_single_{at}.png")
                single = project / "movies" / f"{method}_single_{at}.png"
                several_file = project / "movies" / f"{method}_several_{at}.png"
                if code != 0 or not single.is_file() or single.read_bytes() != several_file.read_bytes():
                    mismatched.append(at)
            results.expect(not mismatched, f"{method}: each matches a single-shot launch byte for byte (differs: {mismatched or 'none'})")
            shots = {(project / "movies" / f"{method}_several_{at}.png").read_bytes() for at in SHOT_TIMES}
            results.expect(len(shots) == len(SHOT_TIMES), f"{method}: the {len(SHOT_TIMES)} frames all differ (adjacent ones too)")
    finally:
        settings.write_text(original, encoding="utf-8", newline="\n")
    blocked = project / "movies" / "blocked.png"
    blocked.mkdir(parents=True, exist_ok=True)
    written = project / "movies" / "beside_blocked.png"
    code, output = kit(project, *common, "--at", "0.3", "--output", "movies/beside_blocked.png", "--at", "0.5", "--output", "movies/blocked.png")
    results.expect(code == 1 and "not written: movies/blocked.png" in output and written.is_file(),
                   "a screenshot that cannot be written fails the run by name; the others are still saved" + ("" if code == 1 else "\n" + output[-2000:]))
    stale = project / "movies" / "stale.png"
    stale.write_bytes(b"left by an earlier capture")
    code, output = kit(project, "capture", "scene", "cases/no_such_scene.tscn", "--at", "0.3", "--output", "movies/fresh.png",
                       "--at", "0.5", "--output", "movies/stale.png")
    results.expect(code == 1 and "2 of 2 screenshot(s) not written" in output and "movies/stale.png" in output,
                   "a file an earlier capture left does not pass for a new screenshot" + ("" if code == 1 else "\n" + output[-2000:]))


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
    check_process_reaping(results)
    tmp = Path(tempfile.mkdtemp(prefix="godot_kit_selftest_"))
    try:
        project = build_sample(tmp)
        check_init(results, project)
        check_godot_commands(results, project)
        check_import(results, project)
        check_bare_project(results, tmp)
        check_export(results, tmp)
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
    for skipped in results.skips:
        print(f"  skipped: {skipped}", flush=True)
    for note in results.notes:
        print(f"  note: {note}", flush=True)
    return 1 if results.failures else 0


if __name__ == "__main__":
    sys.exit(main())
