"""Launching Godot for every kit command.

Godot does not exit on script errors, bad preloads or missing autoloads: it
prints the error and idles forever. A run is only safe with a hard watchdog,
and a watchdog only works if the kill really reaches the engine:

- The binary must be the engine itself, not a launcher shim. Killing a Windows
  .cmd/.bat shim (or a *_console.exe wrapper) leaves the engine it started
  running, still holding the output pipes, so a runner reading them blocks
  forever. resolve_godot() unwraps shims and prefers the plain executable.
- run_watched() kills the whole process tree on timeout and never waits on the
  pipes indefinitely, so a surviving descendant cannot hang the runner either.
- The engine dies with the kit: a kit killed from outside before its watchdog
  fires (a caller's timeout) takes the engine with it on Windows and Linux
  (see "Binding a run to the kit process" below for what is not covered).

A project can pin an engine version (godot_kit.toml [engine] version). When
the resolved binary reports another version, a sibling binary of the pinned
version (Godot_v<version>-stable_*) is used if one is installed next to it;
otherwise the command stops instead of running, or importing, the project
with the wrong engine. What a binary's `--version` printed is remembered per
binary (its path, size and modification time) in a per-user cache folder, so
a sweep of many runs launches the engine for the check once.

Prove the runners after changing this module: kit.py check-runners.
"""

from __future__ import annotations

import ctypes
import errno
import hashlib
import os
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import threading
import time
from dataclasses import dataclass
from pathlib import Path
from typing import Callable, Optional

from .project import ConfigError, Project

# Output lines that mean a Godot run is broken even when it exits 0.
SCRIPT_ERROR_MARKERS = ("SCRIPT ERROR:", "Parse Error:", "Compile Error:")
# How long to wait for output readers after the process ended (or was killed).
_READER_GRACE = 5.0
# Seconds of output a run stopped by stop_when still gets before the kill: the
# lines after a script error (its "at:" location and backtrace) come at once.
STOP_GRACE = 0.5
# Seconds allowed for the headless editor import (new assets, class cache).
EDITOR_IMPORT_TIMEOUT = 300.0
# Files Godot imports: each gets a <file>.import beside it, and a game run (not
# the editor) cannot load one that has none yet.
IMPORTED_SUFFIXES = (
    ".png", ".jpg", ".jpeg", ".webp", ".svg", ".bmp", ".tga", ".exr", ".hdr",
    ".wav", ".ogg", ".mp3",
    ".glb", ".gltf", ".fbx", ".obj", ".dae", ".blend",
    ".ttf", ".otf", ".woff", ".woff2",
)
# Seconds allowed for `godot --version`.
_VERSION_TIMEOUT = 30.0
# Seconds allowed for listing processes (PowerShell's start-up is most of it).
_LIST_TIMEOUT = 30.0
# Exit code a Windows process reaped by the kit is left with (128 + SIGKILL,
# as a reaped process shows on Linux): it tells a reaped run from a crash.
REAPED_EXIT_CODE = 137

_resolved: dict[str, str] = {}


class EngineError(ConfigError):
    """The engine cannot be found, or is not the version the project pins."""


class ProcessListError(RuntimeError):
    """The running processes could not be listed: what is running is unknown,
    which is never the same as nothing running."""


@dataclass
class RunResult:
    """Outcome of a watched run. returncode is None when the run was killed:
    by the watchdog (timed_out), or because a line matched stop_when (stopped)."""

    cmd: list[str]
    returncode: Optional[int]
    stdout: str
    stderr: str
    elapsed: float
    stopped: bool = False

    @property
    def timed_out(self) -> bool:
        return self.returncode is None and not self.stopped

    @property
    def output(self) -> str:
        return self.stdout + self.stderr


def resolve_godot(project: Project) -> str:
    """The Godot executable for this project: GODOT_BIN, else `godot` on PATH
    (shims unwrapped), checked against the project's pinned version."""
    pinned = str(project.config["engine"]["version"]).strip()
    cache_key = f"{project.root}|{pinned}"
    if cache_key in _resolved:
        return _resolved[cache_key]
    binary = _base_binary()
    if pinned:
        binary = _pinned_binary(binary, pinned)
    _resolved[cache_key] = binary
    return binary


def engine_version(binary: str) -> str:
    """What `binary --version` prints, e.g. "4.7.2.stable.official.abc123" ("" if it fails).

    The answer is remembered for this binary as it is now (path, size and
    modification time), so the engine is launched for it once, not once per
    run. Only an answer that holds a version number is remembered: a failed or
    timed-out launch is asked again next time."""
    entry = _version_entry(binary)
    remembered = _read_version(entry)
    if remembered:
        return remembered
    result = run_watched([binary, "--version"], _VERSION_TIMEOUT, Path.cwd())
    lines = [line.strip() for line in result.stdout.splitlines() if line.strip()]
    reported = lines[-1] if lines else ""
    if _numeric_parts(reported):
        _write_version(entry, reported)
    return reported


def version_matches(reported: str, pinned: str) -> bool:
    """True when a reported version ("4.7.2.stable...") is the pinned one ("4.7.2" or "4.7")."""
    reported_parts = _numeric_parts(reported)
    pinned_parts = _numeric_parts(pinned)
    if not reported_parts or not pinned_parts:
        return False
    while len(reported_parts) < len(pinned_parts):
        reported_parts.append(0)  # "4.7.stable" is 4.7.0
    return reported_parts[: len(pinned_parts)] == pinned_parts


def run_watched(
    cmd: list[str],
    timeout: float,
    cwd: Path,
    on_stdout: Optional[Callable[[str], None]] = None,
    on_stderr: Optional[Callable[[str], None]] = None,
    stop_when: Optional[Callable[[str], bool]] = None,
) -> RunResult:
    """Runs a command under a hard watchdog and returns everything it printed.

    Output is read line by line on background threads (so a chatty process
    never blocks on a full pipe) and passed to the optional callbacks as it
    arrives. On timeout the whole process tree is killed; the readers then get
    a short grace period and are abandoned if a descendant still holds the
    pipes, so this function always returns shortly after the timeout.

    stop_when, when given, sees every output line: once it returns True the
    run gets STOP_GRACE seconds more (to print what follows, such as an
    error's location) and is then killed as on a timeout (RunResult.stopped).
    """
    start = time.time()
    proc, job = _start_bound(cmd, cwd)
    with _active_lock:
        _active_runs[proc.pid] = (proc, job)
    try:
        stdout_lines: list[str] = []
        stderr_lines: list[str] = []
        stop_seen = threading.Event() if stop_when is not None else None
        readers = [
            threading.Thread(target=_read_lines, args=(pipe, sink, callback, stop_when, stop_seen), daemon=True)
            for pipe, sink, callback in ((proc.stdout, stdout_lines, on_stdout), (proc.stderr, stderr_lines, on_stderr))
        ]
        for reader in readers:
            reader.start()
        returncode, stopped = _wait(proc, timeout, stop_seen)
        for reader in readers:
            reader.join(timeout=_READER_GRACE)
    finally:
        # Closing the job kills whatever the run left in it (a descendant still
        # holding the pipes, say): the run never outlives this call.
        with _active_lock:
            owned = _active_runs.pop(proc.pid, None) is not None
        if owned:
            _close_job(job)
    return RunResult(cmd, returncode, "".join(stdout_lines), "".join(stderr_lines), time.time() - start, stopped)


def _wait(proc: subprocess.Popen, timeout: float, stop_seen: Optional[threading.Event]) -> tuple[Optional[int], bool]:
    """(exit code, False) when proc ends; (None, True) when it was killed after
    stop_seen was set; (None, False) when it was killed at the timeout."""
    deadline = time.time() + timeout
    while True:
        step = deadline - time.time() if stop_seen is None else min(0.05, deadline - time.time())
        try:
            return proc.wait(timeout=max(0.0, step)), False
        except subprocess.TimeoutExpired:
            pass
        if stop_seen is not None and stop_seen.is_set():
            try:
                return proc.wait(timeout=STOP_GRACE), False
            except subprocess.TimeoutExpired:
                _kill_tree(proc)
                return None, True
        if time.time() >= deadline:
            _kill_tree(proc)
            return None, False


def run_godot(
    project: Project,
    engine_args: list[str],
    timeout: float,
    on_stdout: Optional[Callable[[str], None]] = None,
    on_stderr: Optional[Callable[[str], None]] = None,
    stop_when: Optional[Callable[[str], bool]] = None,
) -> RunResult:
    """Runs the project's Godot engine with engine_args from the project root, watched."""
    return run_watched([resolve_godot(project), *engine_args], timeout, project.root, on_stdout, on_stderr, stop_when)


def tree_kill_reaches_engine(project: Project) -> bool:
    """False when the watchdog's kill cannot reach the engine: a Windows
    engine run from WSL lives outside Linux's process tree."""
    return not (os.name == "posix" and resolve_godot(project).lower().endswith(".exe"))


def is_script_error(line: str) -> bool:
    """True for an output line that marks a script error (SCRIPT_ERROR_MARKERS)."""
    return any(marker in line for marker in SCRIPT_ERROR_MARKERS)


def find_script_errors(output: str) -> list[str]:
    """Output lines that mark a script error, each followed by its location line."""
    lines = output.splitlines()
    found: list[str] = []
    for index, line in enumerate(lines):
        if is_script_error(line):
            found.append(line.strip())
            if index + 1 < len(lines) and lines[index + 1].strip().startswith("at:"):
                found.append("  " + lines[index + 1].strip())
    return found


# --- Editor import: new assets and the class cache ---------------------------

_CLASS_NAME = re.compile(r"^class_name\s+(\w+)", re.M)
_EXTENDS = re.compile(r"^extends\s+(\w+)\s*$", re.M)
_CACHE_ENTRY = re.compile(r'"base": &"(\w*)",\s*"class": &"(\w+)",.*?"path": "res://([^"]+)"', re.S)


def project_files(root: Path, suffixes: tuple[str, ...]) -> list[Path]:
    """Every file with one of suffixes that Godot sees: skips .godot, .git,
    .worktrees and any folder holding a .gdignore."""
    found: list[Path] = []
    for directory, subdirs, files in os.walk(root):
        here = Path(directory)
        if (here / ".gdignore").exists():
            subdirs[:] = []
            continue
        subdirs[:] = [d for d in subdirs if d not in (".godot", ".worktrees", ".git")]
        found.extend(here / f for f in files if f.lower().endswith(suffixes))
    return found


def imported_scripts(root: Path) -> list[Path]:
    """Every .gd file Godot imports."""
    return project_files(root, (".gd",))


def unimported_assets(root: Path) -> list[str]:
    """Assets Godot has not imported yet (no <file>.import beside them), as
    project-relative paths: a model, texture or sound added outside the editor.
    A game run cannot load them until an editor import (editor_import())."""
    return sorted(asset.relative_to(root).as_posix() for asset in project_files(root, IMPORTED_SUFFIXES)
                  if not asset.with_name(asset.name + ".import").exists())


def stale_class_cache(root: Path) -> list[str]:
    """Global classes where Godot's class cache disagrees with the scripts: a
    class_name that is missing, moved, has another base, or no longer exists.

    A stale cache makes every script using the class fail to parse ("Could not
    find type ..."), and only an editor import rebuilds it (editor_import()).
    """
    cache = root / ".godot" / "global_script_class_cache.cfg"
    text = cache.read_text(encoding="utf8") if cache.exists() else ""
    cached = {cls: (path, base) for base, cls, path in _CACHE_ENTRY.findall(text)}
    declared: dict[str, tuple[str, str]] = {}
    for script in imported_scripts(root):
        source = script.read_text(encoding="utf8", errors="replace")
        name = _CLASS_NAME.search(source)
        if name is None:
            continue
        base = _EXTENDS.search(source)
        declared[name.group(1)] = (script.relative_to(root).as_posix(), base.group(1) if base else "")
    stale = [cls for cls in cached if cls not in declared]
    for cls, (path, base) in declared.items():
        if cls not in cached or cached[cls][0] != path or (base and cached[cls][1] != base):
            stale.append(cls)
    return sorted(stale)


def editor_import(project: Project, timeout: float = EDITOR_IMPORT_TIMEOUT) -> RunResult:
    """Runs a headless editor import: imports new assets, refreshes Godot's file
    and UID caches (resources moved outside the editor) and rebuilds the class
    cache."""
    return run_godot(project, ["--headless", "--path", ".", "--editor", "--quit"], timeout)


def _shown(names: list[str]) -> str:
    return ", ".join(names[:8]) + (", ..." if len(names) > 8 else "")


def import_problems(project: Project) -> list[str]:
    """What an editor import would fix: stale classes and unimported assets."""
    problems: list[str] = []
    stale = stale_class_cache(project.root)
    if stale:
        problems.append(f"class cache out of date for {_shown(stale)}")
    assets = unimported_assets(project.root)
    if assets:
        problems.append(f"not imported yet: {_shown(assets)}")
    return problems


def ensure_imported(project: Project, allowed: bool = True) -> bool:
    """Runs an editor import when the class cache is stale (a class_name added,
    renamed or re-based) or an asset has not been imported yet (added outside
    the editor). Returns False, with the reason printed, when the import fails
    or leaves either problem behind.

    Does nothing when not allowed (--no-import) or when godot_kit.toml sets
    [engine] auto_import = false: the run then uses the project as it is, and
    a project the editor never scanned stays unscanned (no .godot folder)."""
    if not allowed or not project.config["engine"]["auto_import"]:
        return True
    problems = import_problems(project)
    if not problems:
        return True
    print(f"[import] {'; '.join(problems)}: running a headless editor import ...", flush=True)
    result = editor_import(project)
    remaining = import_problems(project)
    if result.timed_out or remaining:
        reason = "timed out" if result.timed_out else "; ".join(remaining)
        print(f"[import] failed ({reason}).", flush=True)
        return False
    print(f"[import] done in {result.elapsed:.1f}s.", flush=True)
    return True


# --- Leftover processes ------------------------------------------------------

@dataclass
class GodotProcess:
    """A running headless Godot process, or an exported game's."""

    pid: int
    parent_pid: int
    command_line: str
    # A Windows process, native or seen from WSL through interop.
    windows: bool
    # When it started, as the platform tells it (Windows: a FILETIME to the
    # microsecond; Linux: clock ticks since boot; macOS: ps lstart). A kill
    # checks it, so a pid freed since the listing and given to another process
    # is never hit; "" when unknown, and such a process is never killed.
    started: str


def headless_godot_processes(needle: str = "", executables: tuple[str, ...] = ()) -> list[GodotProcess]:
    """Running Godot processes whose command line holds --headless (an open
    editor has none) and needle, when given. The needle is plain text, matched
    with / and \\ alike and, for Windows processes, ignoring case. Raises
    ProcessListError when the processes cannot be listed (never an empty list).

    A process is Godot when its executable's name starts with "godot" (any
    case), or is one of executables: file names like "game.exe" (exported
    games, which run-export starts and which are not named Godot).

    The kit runs Godot with `--path .`, so a project's path is not on its
    command line: a needle matches the script or scene path, or an argument
    forwarded after `--` (tag runs that way to find them again)."""
    names = tuple(executable_name(name) for name in executables)
    found = _posix_godot_processes(names) + _windows_godot_processes(names)
    return [p for p in found if "--headless" in p.command_line and _holds(p, needle)]


def executable_name(name: str) -> str:
    """The file name a process list shows for an executable path or name.
    Raises ValueError for one that cannot be matched safely (a quote)."""
    base = re.split(r"[\\/]", name.strip())[-1]
    if not base or any(char in base for char in "'\"`"):
        raise ValueError(f"not an executable name: {name!r}")
    return base


def kill_godot_processes(processes: list[GodotProcess]) -> list[int]:
    """Kills the given processes, each only while its pid still names the
    process listed (the same start time): a pid freed since the listing and
    given to another process, perhaps another session's run, is left alone.
    Returns the pids killed. Failures are swallowed: what survives shows up in
    the next headless_godot_processes()."""
    killed: list[int] = []
    for process in processes:
        if process.windows and os.name == "nt":
            done = _terminate_windows(process)
        elif process.windows:
            continue  # seen from WSL: killed through interop below
        else:
            done = _kill_posix(process)
        if done:
            killed.append(process.pid)
    return killed + _kill_through_interop([p for p in processes if p.windows and os.name != "nt"])


def count_headless_godot(needle: str = "") -> int:
    """Counts running headless Godot processes (optionally whose command line
    contains needle). Raises ProcessListError when they cannot be listed."""
    return len(headless_godot_processes(needle))


def reap_stale_headless_godot(needle: str = "") -> int:
    """Kills headless Godot processes left behind by earlier runs; returns how many.

    Only processes whose command line contains --headless (and needle, when
    given) are touched, so an open editor is left alone. Without a needle it
    would also kill other sessions' live runs: always give one. Failures are
    swallowed (a listing that fails reaps nothing, with a warning): this is
    hygiene, never part of a verdict.
    """
    try:
        processes = headless_godot_processes(needle)
    except ProcessListError as error:
        print(f"[reap] WARNING: {error}; nothing reaped.", file=sys.stderr, flush=True)
        return 0
    return len(kill_godot_processes(processes))


# --- Internals ---------------------------------------------------------------

def _base_binary() -> str:
    """GODOT_BIN (a path or a command on PATH), else `godot` on PATH; either
    way a shim or a *_console.exe wrapper is replaced by the engine it starts."""
    override = os.environ.get("GODOT_BIN", "").strip().strip('"')
    if override:
        binary = override if Path(override).is_file() else (shutil.which(override) or "")
        if not binary:
            raise EngineError(f"GODOT_BIN={override} is neither a file nor a command on PATH.")
    else:
        binary = shutil.which("godot") or ""
        if not binary:
            raise EngineError("Godot not found: put `godot` on PATH or set GODOT_BIN to the engine executable.")
    if Path(binary).suffix.lower() in (".cmd", ".bat"):
        match = re.search(r'"([^"]+\.exe)"', Path(binary).read_text(errors="replace"))
        if not match:
            raise EngineError(f"Cannot unwrap the Godot shim {binary}. Set GODOT_BIN to the engine executable.")
        binary = match.group(1)
    return _plain_executable(binary)


def _plain_executable(binary: str) -> str:
    """The engine itself instead of a Windows *_console.exe wrapper, when it sits next to it."""
    path = Path(binary)
    if path.stem.lower().endswith("_console"):
        plain = path.with_name(path.stem[: -len("_console")] + path.suffix)
        if plain.is_file():
            return str(plain)
    return binary


def _pinned_binary(binary: str, pinned: str) -> str:
    reported = engine_version(binary)
    if version_matches(reported, pinned):
        return binary
    folder = Path(binary).parent
    candidates = [p for p in folder.glob(f"Godot_v{pinned}-stable*") if p.is_file() and p.suffix.lower() not in (".zip", ".txt")]
    # Plain executables first: killing a *_console.exe wrapper orphans the engine.
    for candidate in sorted(candidates, key=lambda p: ("_console" in p.name, p.name)):
        if version_matches(engine_version(str(candidate)), pinned):
            print(f"[engine] {binary} is {reported or 'unknown'}; using {candidate} for pinned {pinned}.", flush=True)
            return str(candidate)
    raise EngineError(
        f"This project pins Godot {pinned} (godot_kit.toml [engine] version) but {binary} is "
        f"{reported or 'an unknown version'}, and no Godot_v{pinned}-stable binary sits next to it. "
        "Set GODOT_BIN to the pinned engine."
    )


def _version_cache_dir() -> Path:
    """Per-user, so no other account can plant an answer: the temp folder on
    Windows, $XDG_CACHE_HOME (else ~/.cache) elsewhere."""
    if os.name == "nt":
        return Path(tempfile.gettempdir()) / "godot-agent-kit" / "versions"
    return Path(os.environ.get("XDG_CACHE_HOME") or Path.home() / ".cache") / "godot-agent-kit" / "versions"


def _version_entry(binary: str) -> Optional[Path]:
    """The cache file for binary as it is now, or None when it cannot be read."""
    try:
        real = os.path.realpath(binary)
        info = os.stat(real)
        key = f"{os.path.normcase(real)}|{info.st_size}|{info.st_mtime_ns}"
        return _version_cache_dir() / hashlib.sha256(key.encode("utf-8")).hexdigest()[:32]
    except (OSError, RuntimeError, ValueError):
        return None


def _read_version(entry: Optional[Path]) -> str:
    """The remembered answer, or "" (a miss) for anything that is not a version."""
    if entry is None:
        return ""
    try:
        text = entry.read_text(encoding="utf-8").strip()
    except (OSError, ValueError):
        return ""
    return text if "\n" not in text and _numeric_parts(text) else ""


def _write_version(entry: Optional[Path], reported: str) -> None:
    """Remembers an answer; best effort (parallel runs may race, and lose nothing)."""
    if entry is None:
        return
    scratch = entry.with_name(f"{entry.name}.{os.getpid()}.{threading.get_ident()}.tmp")
    try:
        entry.parent.mkdir(parents=True, exist_ok=True)
        scratch.write_text(reported, encoding="utf-8")
        os.replace(scratch, entry)
    except OSError:
        try:
            scratch.unlink()
        except OSError:
            pass


def _numeric_parts(version: str) -> list[int]:
    parts: list[int] = []
    for piece in version.strip().split("."):
        if not piece.isdigit():
            break
        parts.append(int(piece))
    return parts


def _read_lines(pipe, sink: list[str], callback: Optional[Callable[[str], None]],
                stop_when: Optional[Callable[[str], bool]], stop_seen: Optional[threading.Event]) -> None:
    try:
        for line in iter(pipe.readline, ""):
            sink.append(line)
            if stop_seen is not None and stop_when is not None and not stop_seen.is_set() and stop_when(line):
                stop_seen.set()
            if callback is not None:
                try:
                    callback(line)
                except (OSError, ValueError):
                    # The caller's stream is gone (a killed caller) or cannot
                    # take the text: stop echoing, never stop draining, or the
                    # engine blocks on a full pipe and the run ends as a timeout.
                    callback = None
    except (OSError, ValueError):
        pass  # pipe closed under us after a kill
    finally:
        try:
            pipe.close()
        except OSError:
            pass


# --- Binding a run to the kit process ----------------------------------------
#
# The watchdog only runs while the kit does. A kit killed from outside (a
# caller's own timeout, a killed test runner) must take the engine with it, or
# the engine idles at full speed for hours. Windows: the child starts
# suspended, joins a job object that kills everything in it when its last
# handle closes (the kit's, closed by Windows however the kit dies), then
# resumes; descendants join the job too. Linux: the child gets SIGKILL when the
# kit dies (PR_SET_PDEATHSIG); that covers the child the kit started, not
# processes it starts in turn. macOS and engines run through WSL interop are
# not covered: there the engine outlives a killed kit.

_CREATE_SUSPENDED = 0x00000004
_JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE = 0x00002000
_JOB_OBJECT_EXTENDED_LIMIT_INFORMATION = 9
_PROCESS_SET_QUOTA = 0x0100
_PROCESS_TERMINATE = 0x0001
_PROCESS_SUSPEND_RESUME = 0x0800
_PR_SET_PDEATHSIG = 1


class _BasicLimits(ctypes.Structure):
    _fields_ = [
        ("PerProcessUserTimeLimit", ctypes.c_int64),
        ("PerJobUserTimeLimit", ctypes.c_int64),
        ("LimitFlags", ctypes.c_uint32),
        ("MinimumWorkingSetSize", ctypes.c_size_t),
        ("MaximumWorkingSetSize", ctypes.c_size_t),
        ("ActiveProcessLimit", ctypes.c_uint32),
        ("Affinity", ctypes.c_size_t),
        ("PriorityClass", ctypes.c_uint32),
        ("SchedulingClass", ctypes.c_uint32),
    ]


class _ExtendedLimits(ctypes.Structure):
    _fields_ = [
        ("BasicLimitInformation", _BasicLimits),
        ("IoInfo", ctypes.c_uint64 * 6),
        ("ProcessMemoryLimit", ctypes.c_size_t),
        ("JobMemoryLimit", ctypes.c_size_t),
        ("PeakProcessMemoryUsed", ctypes.c_size_t),
        ("PeakJobMemoryUsed", ctypes.c_size_t),
    ]


_win_api_cache: list = []


def _win_api():
    """kernel32 and ntdll with the signatures the binding uses (Windows only)."""
    if not _win_api_cache:
        handle, boolean, dword = ctypes.c_void_p, ctypes.c_int, ctypes.c_uint32
        kernel32 = ctypes.WinDLL("kernel32", use_last_error=True)  # type: ignore[attr-defined]
        for name, restype, argtypes in (
            ("OpenProcess", handle, [dword, boolean, dword]),
            ("CreateJobObjectW", handle, [ctypes.c_void_p, ctypes.c_wchar_p]),
            ("SetInformationJobObject", boolean, [handle, ctypes.c_int, ctypes.c_void_p, dword]),
            ("AssignProcessToJobObject", boolean, [handle, handle]),
            ("CloseHandle", boolean, [handle]),
            ("WaitForSingleObject", dword, [handle, dword]),
            ("GetCurrentProcess", handle, []),
            ("GetProcessTimes", boolean, [handle, ctypes.c_void_p, ctypes.c_void_p, ctypes.c_void_p, ctypes.c_void_p]),
            ("TerminateProcess", boolean, [handle, ctypes.c_uint]),
        ):
            function = getattr(kernel32, name)
            function.restype, function.argtypes = restype, argtypes
        ntdll = ctypes.WinDLL("ntdll")  # type: ignore[attr-defined]
        ntdll.NtResumeProcess.restype, ntdll.NtResumeProcess.argtypes = ctypes.c_long, [handle]
        _win_api_cache.extend((kernel32, ntdll))
    return _win_api_cache[0], _win_api_cache[1]


def _start_bound(cmd: list[str], cwd: Path) -> tuple[subprocess.Popen, Optional[int]]:
    """Starts cmd with piped output, bound to the kit process; returns it and,
    on Windows, its job handle (close it with _close_job())."""
    kwargs: dict = {}
    if os.name == "nt":
        kwargs["creationflags"] = _CREATE_SUSPENDED
    elif os.name == "posix":
        kwargs["start_new_session"] = True  # its own group, killed as one
        if sys.platform.startswith("linux"):
            kwargs["preexec_fn"] = _die_with_parent()
    try:
        proc = subprocess.Popen(cmd, cwd=str(cwd), shell=False, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                text=True, encoding="utf-8", errors="replace", **kwargs)
    except OSError as error:
        raise EngineError(f"Cannot start {cmd[0]}: {error}") from error
    return proc, (_join_job_and_resume(proc) if os.name == "nt" else None)


def _join_job_and_resume(proc: subprocess.Popen) -> Optional[int]:
    """Puts the suspended child in a new kill-on-close job, then resumes it.
    Returns the job handle, or None (with a warning) when Windows refused."""
    kernel32, ntdll = _win_api()
    job = _kill_on_close_job(kernel32, proc.pid)
    access = _PROCESS_SUSPEND_RESUME | _PROCESS_TERMINATE
    process = kernel32.OpenProcess(access, False, proc.pid)
    resumed = bool(process) and ntdll.NtResumeProcess(process) == 0
    if process:
        kernel32.CloseHandle(process)
    if not resumed:
        proc.kill()  # never leave a suspended engine behind
        proc.wait(timeout=10)
        _close_job(job)
        raise EngineError(f"Could not resume {proc.args[0]} after starting it suspended (Windows error {ctypes.get_last_error()}).")
    return job


def _kill_on_close_job(kernel32, pid: int) -> Optional[int]:
    job = kernel32.CreateJobObjectW(None, None)  # no security attributes: the handle is never inherited
    process = kernel32.OpenProcess(_PROCESS_SET_QUOTA | _PROCESS_TERMINATE, False, pid)
    limits = _ExtendedLimits()
    limits.BasicLimitInformation.LimitFlags = _JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
    bound = (bool(job) and bool(process)
             and kernel32.SetInformationJobObject(job, _JOB_OBJECT_EXTENDED_LIMIT_INFORMATION,
                                                  ctypes.byref(limits), ctypes.sizeof(limits))
             and kernel32.AssignProcessToJobObject(job, process))
    error = ctypes.get_last_error()
    if process:
        kernel32.CloseHandle(process)
    if bound:
        return job
    if job:
        kernel32.CloseHandle(job)
    print(f"[watchdog] WARNING: could not bind process {pid} to the kit (Windows error {error}): "
          "it would outlive a kit killed from outside.", file=sys.stderr, flush=True)
    return None


def _close_job(job: Optional[int]) -> None:
    if job:
        _win_api()[0].CloseHandle(job)


def _die_with_parent() -> Optional[Callable[[], None]]:
    """A preexec_fn that makes the Linux child die with the kit, or None."""
    try:
        prctl = ctypes.CDLL(None, use_errno=True).prctl  # resolved here, before the fork
        prctl.restype, prctl.argtypes = ctypes.c_int, [ctypes.c_int, ctypes.c_ulong]
    except (OSError, AttributeError):
        return None
    kit_pid = os.getpid()

    def bind() -> None:
        # The signal follows the thread that started the child: run_watched()
        # is called from the kit's main thread.
        prctl(_PR_SET_PDEATHSIG, signal.SIGKILL)
        if os.getppid() != kit_pid:  # the kit died before prctl took effect
            os._exit(1)

    return bind


# --- Following the caller ----------------------------------------------------
#
# The binding above ends the engine when the kit dies. A caller killed while
# the kit lives (a test binary killed at its own timeout) leaves the kit, and
# so the engine, running until the kit's watchdog fires. follow_parent() makes
# the kit end its runs and exit as soon as the process that started it is gone.

_SYNCHRONIZE = 0x00100000
_PROCESS_QUERY_LIMITED_INFORMATION = 0x1000
_WAIT_TIMEOUT = 0x102
_INFINITE = 0xFFFFFFFF
# How often a POSIX kit checks that its parent still exists.
_PARENT_POLL = 0.25
# Exit code of a kit whose parent is gone (nobody is left to read it).
PARENT_GONE = 1

# The runs in progress, by pid: what follow_parent() ends before exiting.
_active_runs: dict[int, tuple[subprocess.Popen, Optional[int]]] = {}
_active_lock = threading.Lock()


def follow_parent() -> None:
    """From now on, when the process that started the kit is gone, kill every
    run in progress and exit (PARENT_GONE). Windows waits on the parent's
    handle; Linux and macOS check the parent pid four times a second. Behind a
    Python launcher (py.exe, a venv's python.exe) the parent is the launcher."""
    parent = os.getppid()
    handle = _open_parent(parent) if os.name == "nt" else None
    if os.name == "nt" and handle is None:
        _abandon_runs(f"the parent process {parent} is already gone")

    def watch() -> None:
        if handle is not None:
            _win_api()[0].WaitForSingleObject(handle, _INFINITE)
        else:
            while os.getppid() == parent:
                time.sleep(_PARENT_POLL)
        _abandon_runs(f"the parent process {parent} is gone")

    threading.Thread(target=watch, daemon=True).start()


def process_alive(pid: int) -> bool:
    """True while the process pid runs (Windows: on this machine, not through WSL)."""
    if os.name == "nt":
        kernel32 = _win_api()[0]
        handle = kernel32.OpenProcess(_SYNCHRONIZE, False, pid)
        if not handle:
            return False
        try:
            return kernel32.WaitForSingleObject(handle, 0) == _WAIT_TIMEOUT
        finally:
            kernel32.CloseHandle(handle)
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    except PermissionError:
        return True
    return True


def _open_parent(pid: int) -> Optional[int]:
    """A handle to wait on the kit's parent, or None when that process is gone
    (or its pid now names a process started after the kit)."""
    kernel32 = _win_api()[0]
    handle = kernel32.OpenProcess(_SYNCHRONIZE | _PROCESS_QUERY_LIMITED_INFORMATION, False, pid)
    if not handle:
        return None
    if _created_at(kernel32, handle) > _created_at(kernel32, kernel32.GetCurrentProcess()):
        kernel32.CloseHandle(handle)
        return None
    return handle


def _created_at(kernel32, handle: int) -> int:
    """The process's creation time (a FILETIME, 100 ns units; 0 when unknown)."""
    created, exited, kernel, user = (ctypes.c_uint64() for _ in range(4))
    if not kernel32.GetProcessTimes(handle, ctypes.byref(created), ctypes.byref(exited), ctypes.byref(kernel), ctypes.byref(user)):
        return 0
    return created.value


def _terminate_windows(process: GodotProcess) -> bool:
    """Kills a process of this Windows machine if it is still the one listed.
    The handle pins the process: while it is open its pid cannot be reused,
    so the check and the kill are about one process."""
    if not process.started.isdigit():
        return False
    kernel32 = _win_api()[0]
    handle = kernel32.OpenProcess(_PROCESS_TERMINATE | _PROCESS_QUERY_LIMITED_INFORMATION, False, process.pid)
    if not handle:
        return False
    try:
        # The listing (WMI) keeps creation times to the microsecond.
        if _created_at(kernel32, handle) // 10 != int(process.started) // 10:
            return False
        return bool(kernel32.TerminateProcess(handle, REAPED_EXIT_CODE))
    finally:
        kernel32.CloseHandle(handle)


def _kill_posix(process: GodotProcess) -> bool:
    """SIGKILLs a Linux or macOS process if it is still the one listed. On
    Linux a pidfd pins it between the check and the kill."""
    if not process.started:
        return False
    pidfd: Optional[int] = None
    try:
        pidfd = os.pidfd_open(process.pid)  # type: ignore[attr-defined]
    except AttributeError:
        pass  # not Linux, or Python without pidfds
    except OSError as error:
        if error.errno == errno.ESRCH:
            return False  # already gone
    try:
        if _posix_started(process.pid) != process.started:
            return False
        if pidfd is not None:
            signal.pidfd_send_signal(pidfd, signal.SIGKILL)  # type: ignore[attr-defined]
        else:
            os.kill(process.pid, signal.SIGKILL)
        return True
    except OSError:
        return False
    finally:
        if pidfd is not None:
            os.close(pidfd)


def _posix_started(pid: int) -> str:
    """When a Linux or macOS process started ("" when it is gone or unreadable)."""
    try:
        # Field 22, starttime; the name in parentheses may hold spaces.
        return Path(f"/proc/{pid}/stat").read_text().rsplit(")", 1)[1].split()[19]
    except (OSError, IndexError):
        pass
    if sys.platform.startswith("linux"):
        return ""
    try:
        answer = subprocess.run(["ps", "-o", "lstart=", "-p", str(pid)], shell=False, capture_output=True,
                                text=True, errors="replace", timeout=10)
    except (OSError, subprocess.SubprocessError):
        return ""
    return " ".join(answer.stdout.split())


def _kill_through_interop(processes: list[GodotProcess]) -> list[int]:
    """Kills Windows processes seen from WSL, each if it is still the one
    listed, in one PowerShell pass (no handle can pin them from Linux, so
    microseconds pass between the check and the kill)."""
    wanted = [p for p in processes if p.started.isdigit()]
    powershell = _powershell()
    if not wanted or powershell is None:
        return []
    pairs = ";".join(f"{p.pid}:{p.started}" for p in wanted)
    script = (f"foreach ($pair in '{pairs}'.Split(';')) {{ $id, $listed = $pair.Split(':'); $listed = [long]$listed; "
              "try { $p = Get-Process -Id ([int]$id) -ErrorAction Stop; $s = $p.StartTime.ToFileTimeUtc(); "
              "if (($s - $s % 10) -eq ($listed - $listed % 10)) { $p.Kill(); $id } } catch {} }")
    try:
        answer = subprocess.run([powershell, "-NoProfile", "-NonInteractive", "-Command", script],
                                shell=False, capture_output=True, text=True, errors="replace", timeout=_LIST_TIMEOUT)
    except (OSError, subprocess.SubprocessError):
        return []
    return [int(line) for line in answer.stdout.split() if line.isdigit()]


def _abandon_runs(reason: str) -> None:
    """Kills every run in progress and exits the kit at once."""
    with _active_lock:
        runs = list(_active_runs.values())
        _active_runs.clear()
    for proc, job in runs:
        if job:
            _close_job(job)
        else:
            _kill_tree(proc)
    try:
        print(f"[watchdog] {reason}: ended {len(runs)} run(s) and exiting.", file=sys.stderr, flush=True)
    except (OSError, ValueError):
        pass  # the caller's stream went with it
    os._exit(PARENT_GONE)


def _kill_tree(proc: subprocess.Popen) -> None:
    """Kills proc and everything it started."""
    if os.name == "nt":
        subprocess.run(["taskkill", "/T", "/F", "/PID", str(proc.pid)], shell=False, capture_output=True, timeout=20)
    else:
        try:
            os.killpg(proc.pid, signal.SIGKILL)
        except (ProcessLookupError, PermissionError):
            pass
    try:
        proc.kill()
        proc.wait(timeout=10)
    except (OSError, subprocess.TimeoutExpired):
        pass


def _holds(process: GodotProcess, needle: str) -> bool:
    if not needle:
        return True
    line, wanted = process.command_line.replace("\\", "/"), needle.replace("\\", "/")
    if process.windows:
        line, wanted = line.casefold(), wanted.casefold()
    return wanted in line


def _posix_godot_processes(names: tuple[str, ...] = ()) -> list[GodotProcess]:
    """Godot processes, and those named in names, of this Linux or macOS
    machine (not Windows ones seen through WSL interop:
    _windows_godot_processes() lists those)."""
    if os.name != "posix":
        return []
    try:
        listing = subprocess.run(["ps", "-eo", "pid=,ppid=,args="], shell=False, capture_output=True,
                                 text=True, errors="replace", timeout=_LIST_TIMEOUT)
    except subprocess.TimeoutExpired as error:
        raise ProcessListError(f"ps did not answer within {_LIST_TIMEOUT:.0f}s") from error
    except OSError as error:
        raise ProcessListError(f"cannot run ps to list processes: {error}") from error
    if listing.returncode != 0:
        raise ProcessListError(f"ps failed (exit {listing.returncode}): {_last_line(listing.stderr)}")
    found: list[GodotProcess] = []
    for row in listing.stdout.splitlines():
        parts = row.split(None, 2)
        if len(parts) < 3 or not parts[0].isdigit() or not parts[1].isdigit():
            continue
        pid, parent, command_line = int(parts[0]), int(parts[1]), parts[2]
        programs = {Path(command_line.split()[0]).name, _proc_exe_name(pid)} - {""}
        if pid != os.getpid() and (any("godot" in name.lower() for name in programs) or programs & set(names)):
            found.append(GodotProcess(pid, parent, command_line, windows=False, started=_posix_started(pid)))
    return found


def _last_line(text: str) -> str:
    lines = text.strip().splitlines()
    return lines[-1].strip() if lines else "no message"


def _proc_exe_name(pid: int) -> str:
    """The file name of the executable a Linux process runs ("" elsewhere, or
    when unreadable). ps prints a command line unquoted, so its first word is
    only part of a path that holds a space."""
    try:
        return Path(os.readlink(f"/proc/{pid}/exe")).name
    except OSError:
        return ""


def _windows_godot_processes(names: tuple[str, ...] = ()) -> list[GodotProcess]:
    """Godot processes, and those named in names (any case, ".exe" implied),
    of Windows, native or through WSL interop."""
    powershell = _powershell()
    if powershell is None:
        if os.name == "nt":
            raise ProcessListError("cannot list processes: PowerShell is not on PATH")
        return []  # Linux or macOS without WSL interop: no Windows processes to see
    wanted = [name if name.lower().endswith(".exe") else name + ".exe" for name in names]
    # A WQL literal goes in '', doubled again inside the PowerShell literal;
    # executable_name() lets no quote through. = ignores case.
    condition = " OR ".join(["Name LIKE ''godot%''"] + [f"Name = ''{name}''" for name in wanted])
    # Any error stops the script, so a failed query exits non-zero instead of
    # printing nothing.
    script = ("$ErrorActionPreference = 'Stop'; [Console]::OutputEncoding = [Text.Encoding]::UTF8; "
              f"Get-CimInstance Win32_Process -Filter '{condition}' | ForEach-Object {{ "
              "$started = if ($_.CreationDate) { $_.CreationDate.ToFileTimeUtc() } else { '' }; "
              "($_.ProcessId, $_.ParentProcessId, $started, $_.CommandLine) -join [char]9 }")
    try:
        listing = subprocess.run([powershell, "-NoProfile", "-NonInteractive", "-Command", script],
                                 shell=False, capture_output=True, timeout=_LIST_TIMEOUT)
    except subprocess.TimeoutExpired as error:
        raise ProcessListError(f"the process listing (PowerShell) did not answer within {_LIST_TIMEOUT:.0f}s") from error
    except OSError as error:
        raise ProcessListError(f"cannot run PowerShell to list processes: {error}") from error
    if listing.returncode != 0:
        detail = _last_line(listing.stderr.decode("utf-8", errors="replace"))
        raise ProcessListError(f"the process listing failed (PowerShell exit {listing.returncode}): {detail}")
    found: list[GodotProcess] = []
    for row in listing.stdout.decode("utf-8", errors="replace").splitlines():
        parts = row.split("\t", 3)
        if len(parts) == 4 and parts[0].isdigit() and parts[1].isdigit():
            found.append(GodotProcess(int(parts[0]), int(parts[1]), parts[3], windows=True, started=parts[2]))
    return found


def _powershell() -> Optional[str]:
    return shutil.which("powershell.exe") or shutil.which("powershell")
