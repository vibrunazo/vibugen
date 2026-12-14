"""`kit.py check-runners`: self-tests for the Godot runners. They must never
hang and never lie.

Run after changing anything under cli/ (under a minute; needs Godot, not
a display). Each check drives a fixture from runner_checks/ through a real
runner:
- a scene that never quits must time out, return within its budget and leave
  no Godot process behind (the shared watchdog, and `kit.py test`),
- a -s script stuck before its first frame (where --quit-after cannot help)
  must do the same through `kit.py scratch`,
- a scene that hits a script error but exits 0 must still fail `kit.py test`,
- a `kit.py scratch` killed from outside while its engine runs (long before
  its own watchdog) must take the engine with it within seconds,
- a `kit.py scratch --follow-parent` whose caller alone is killed must end
  its engine and itself within seconds,
- the class-cache staleness check must flag added, re-based and deleted classes.
Capture is not launched here (it needs a display and a GPU); it uses the same
run_godot() as the first check.

Only processes holding this invocation's own tag (an argument after `--`)
are counted, waited on or reaped: other sessions on the machine may run
check-runners, or the same fixtures, at the same time. The script-error check
goes through `kit.py test`, which cannot tag its run; it neither hangs nor is
counted.
"""

from __future__ import annotations

import argparse
import contextlib
import dataclasses
import io
import os
import signal
import subprocess
import sys
import tempfile
import time
import uuid
from pathlib import Path
from typing import Optional

from .godot_env import (GodotProcess, ProcessListError, count_headless_godot, headless_godot_processes, process_alive,
                        reap_stale_headless_godot, run_godot, stale_class_cache)
from .project import KIT_DIR, KIT_PREFIX, Project
from .tests import run_one

FIXTURES = f"{KIT_PREFIX}/runner_checks"
# This invocation's tag: on the command line of every Godot it starts.
TAG = f"kit-check-runners={os.getpid()}-{uuid.uuid4().hex[:8]}"
TIMEOUT = 3
# The killed kit's own watchdog: far beyond DIE_WAIT, so only the kill can end Godot in time.
KILLED_KIT_TIMEOUT = 120
# Seconds for Godot to appear under the kit, and to die once the kit is killed.
START_WAIT = 20.0
DIE_WAIT = 5.0
# Allowed overshoot past the timeout: engine start-up, the kill, and the
# reader grace period (godot_env._READER_GRACE).
SLACK = 12.0

_CACHE_ENTRY = """{
"base": &"%s",
"class": &"%s",
"icon": "",
"is_abstract": false,
"is_tool": false,
"language": &"GDScript",
"path": "res://%s"
}"""


class Checks:
    def __init__(self) -> None:
        self.failures: list[str] = []

    def expect(self, condition: bool, message: str) -> None:
        print(f"  {'ok  ' if condition else 'FAIL'} {message}", flush=True)
        if not condition:
            self.failures.append(message)


def add_parser(subparsers: argparse._SubParsersAction, parents: list[argparse.ArgumentParser]) -> None:
    subparsers.add_parser("check-runners", parents=parents, help="Prove the runners time out, clean up and catch script errors",
                          description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)


def run(args: argparse.Namespace, project: Project) -> int:
    project.require_vendored("check-runners")
    checks = Checks()
    _check_class_cache_detection(checks)
    try:
        _check_watchdog(checks, project)
        _check_cli_runs(checks, project)
        _check_kit_killed(checks, project)
        _check_caller_killed(checks, project)
    except ProcessListError as error:
        # What is left behind is unknown: never a pass.
        checks.expect(False, f"the running processes could be listed ({error})")
    print(f"\n[check-runners] {'all checks passed' if not checks.failures else f'{len(checks.failures)} check(s) failed'}", flush=True)
    return 1 if checks.failures else 0


def _run_kit(project: Project, arguments: list[str]) -> tuple[int, str, float]:
    """Runs a kit command in a child process with an outer safety timeout."""
    started = time.time()
    command = [sys.executable, str(KIT_DIR / "kit.py"), *arguments[:1], "--project", str(project.root), *arguments[1:]]
    try:
        result = subprocess.run(command, cwd=project.root, shell=False, capture_output=True, text=True,
                                encoding="utf-8", errors="replace", timeout=TIMEOUT + SLACK * 3)
        return result.returncode, result.stdout + result.stderr, time.time() - started
    except subprocess.TimeoutExpired:
        return -1, "the runner itself hung", time.time() - started


def _check_leftovers(checks: Checks, label: str) -> None:
    left = count_headless_godot(TAG)
    checks.expect(left == 0, f"{label}: no Godot process left behind (found {left})")
    if left:
        reap_stale_headless_godot(TAG)


def _check_class_cache_detection(checks: Checks) -> None:
    """stale_class_cache() on a throwaway project tree: it must flag a class
    the cache lacks, a re-based class and a deleted one, and nothing else."""
    print("stale_class_cache() on a throwaway project", flush=True)
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        (root / ".godot").mkdir()
        (root / "ignored").mkdir()
        (root / "ignored" / ".gdignore").write_text("")
        (root / "ignored" / "hidden.gd").write_text("class_name Hidden\nextends Node\n")
        (root / "kept.gd").write_text("class_name Kept\nextends Node\n")
        cache = root / ".godot" / "global_script_class_cache.cfg"

        def write_cache(entries: list[tuple[str, str, str]]) -> None:
            cache.write_text("list=[" + ", ".join(_CACHE_ENTRY % e for e in entries) + "]\n")

        write_cache([("Node", "Kept", "kept.gd")])
        checks.expect(stale_class_cache(root) == [], "a matching cache is not stale (ignored folders are skipped)")
        (root / "added.gd").write_text("class_name Added\nextends Kept\n")
        checks.expect(stale_class_cache(root) == ["Added"], "a class missing from the cache is stale")
        write_cache([("Node", "Kept", "kept.gd"), ("Node", "Added", "added.gd"), ("Node", "Gone", "gone.gd")])
        checks.expect(stale_class_cache(root) == ["Added", "Gone"], "a re-based class and a deleted class are stale")


def _check_watchdog(checks: Checks, project: Project) -> None:
    print("run_godot() on a scene that never quits", flush=True)
    result = run_godot(project, ["--headless", "--path", ".", f"{FIXTURES}/hang_scene.tscn", "--", TAG], TIMEOUT)
    checks.expect(result.timed_out, "the watchdog reports a timeout")
    checks.expect(result.elapsed < TIMEOUT + SLACK, f"it returns within budget ({result.elapsed:.1f}s)")
    _check_leftovers(checks, "run_godot")


def _check_cli_runs(checks: Checks, project: Project) -> None:
    # kit.py test cannot tag its runs (suites get only test.user_args): its
    # suite runner runs here with the tag added to those.
    print("kit.py test's suite runner on a scene that never quits", flush=True)
    test_config = {**project.config["test"], "user_args": [*project.config["test"]["user_args"], TAG]}
    tagged = dataclasses.replace(project, config={**project.config, "test": test_config})
    started = time.time()
    with contextlib.redirect_stdout(io.StringIO()) as report:  # its [FAIL] report is the expected outcome
        failure = run_one(tagged, f"{FIXTURES}/hang_scene.tscn", 60, 60, TIMEOUT, "1/1", False)
    elapsed = time.time() - started
    timed_out = failure is not None and failure[1].startswith("timed out")
    checks.expect(timed_out, f"the run fails as a timeout ({failure and failure[1]})" + ("" if timed_out else "\n" + report.getvalue()[-2000:]))
    checks.expect(elapsed < TIMEOUT + SLACK * 2, f"it returns within budget ({elapsed:.1f}s)")
    _check_leftovers(checks, "kit.py test")

    print("kit.py scratch on a -s script stuck in _init()", flush=True)
    code, output, elapsed = _run_kit(project, ["scratch", f"{FIXTURES}/hang_script.gd", "--timeout", str(TIMEOUT), "--", TAG])
    checks.expect(code == 124, f"the run exits 124 as a timeout (exit {code})")
    checks.expect(elapsed < TIMEOUT + SLACK * 2, f"it returns within budget ({elapsed:.1f}s)")
    _check_leftovers(checks, "kit.py scratch")

    print("kit.py test on a scene with a script error that exits 0", flush=True)
    code, output, elapsed = _run_kit(project, ["test", "--no-lint", "--timeout", "10", f"{FIXTURES}/script_error_scene.tscn"])
    checks.expect(code == 1 and "script error" in output, f"the run fails on the script error (exit {code})")


def _check_kit_killed(checks: Checks, project: Project) -> None:
    """The kit process killed from outside (a caller's timeout, a killed test
    runner) before its own watchdog fires: Godot must die with it. The kill
    goes to Godot's parent, the process that runs the watchdog, even when a
    Python launcher sits in front of it."""
    print("kit.py scratch killed from outside while Godot runs", flush=True)
    command = [sys.executable, str(KIT_DIR / "kit.py"), "scratch", "--project", str(project.root),
               f"{FIXTURES}/hang_script.gd", "--timeout", str(KILLED_KIT_TIMEOUT), "--", TAG]
    kit = subprocess.Popen(command, cwd=project.root, shell=False, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        engine = _wait_for_engine(START_WAIT)
        checks.expect(engine is not None, "Godot starts under the kit")
        if engine is None:
            return
        killed = _kill_pid(engine.parent_pid)
        checks.expect(killed, f"the kit process (pid {engine.parent_pid}, Popen pid {kit.pid}) is killed")
        deadline = time.time() + DIE_WAIT
        left = count_headless_godot(TAG)
        while left and time.time() < deadline:
            time.sleep(0.5)
            left = count_headless_godot(TAG)
        checks.expect(left == 0, f"Godot dies with the kit within {DIE_WAIT:.0f}s (found {left})")
    finally:
        if kit.poll() is None:
            kit.kill()
        kit.wait(timeout=10)
        reap_stale_headless_godot(TAG)


def _check_caller_killed(checks: Checks, project: Project) -> None:
    """The caller of a `kit.py scratch --follow-parent` killed while the kit
    lives (a test binary killed at its own timeout): the kit must end its
    engine and exit, long before its own watchdog. The caller is a small
    Python process that runs the kit and waits for it."""
    print("kit.py scratch --follow-parent whose caller is killed", flush=True)
    kit = [sys.executable, str(KIT_DIR / "kit.py"), "scratch", "--project", str(project.root), "--follow-parent",
           f"{FIXTURES}/hang_script.gd", "--timeout", str(KILLED_KIT_TIMEOUT), "--", TAG]
    caller = subprocess.Popen([sys.executable, "-c", "import subprocess, sys; subprocess.run(sys.argv[1:])", *kit],
                              cwd=project.root, shell=False, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    kit_pid = 0
    try:
        engine = _wait_for_engine(START_WAIT)
        checks.expect(engine is not None, "Godot starts under the kit")
        if engine is None:
            return
        kit_pid = engine.parent_pid
        caller.kill()
        caller.wait(timeout=10)
        deadline = time.time() + DIE_WAIT
        while (count_headless_godot(TAG) or process_alive(kit_pid)) and time.time() < deadline:
            time.sleep(0.5)
        left, kit_alive = count_headless_godot(TAG), process_alive(kit_pid)
        checks.expect(left == 0 and not kit_alive,
                      f"the kit and Godot end within {DIE_WAIT:.0f}s (Godot left: {left}, kit alive: {kit_alive})")
    finally:
        if caller.poll() is None:
            caller.kill()
            caller.wait(timeout=10)
        if kit_pid and process_alive(kit_pid):
            _kill_pid(kit_pid)
        reap_stale_headless_godot(TAG)


def _wait_for_engine(seconds: float) -> Optional[GodotProcess]:
    deadline = time.time() + seconds
    while time.time() < deadline:
        running = headless_godot_processes(TAG)
        if running:
            return running[0]
        time.sleep(0.5)
    return None


def _kill_pid(pid: int) -> bool:
    """Kills one process the hard way (TerminateProcess on Windows, SIGKILL elsewhere)."""
    try:
        os.kill(pid, signal.SIGTERM if os.name == "nt" else signal.SIGKILL)
        return True
    except OSError:
        return False
