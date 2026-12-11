"""`kit.py export`: exports the project with one of its presets, under the watchdog.

    kit.py export Web build/web/index.html
    kit.py export "Windows Desktop" build/win/game.exe --mode debug
    kit.py export Web build/game.pck --mode pack

The preset is any name in the project's export_presets.cfg. --mode release
(the default), debug, or pack (the .pck/.zip alone: needs no export
templates). A relative output path is relative to the project root, like a
scratch script's; its folder is created when missing. Export outside the
project, or into a folder holding a .gdignore: an export left inside it is
scanned, imported and packed into the next one.

An export runs the editor, which scans and imports the project first (new
assets, the class cache): that is its nature, so there is no --no-import.
Export from a copy when a project must stay unscanned.

Godot can exit 0 from an export that failed or is broken: a script error
while exporting (a broken autoload, an editor plugin that errs) still writes
the output. So the export fails when Godot exits non-zero, prints an export
error or a script error, or leaves the output missing, empty, or not written
by this run (an older file from an earlier export never passes). A parse
error in a script nothing loads while exporting goes unseen: the export does
not compile every script. Godot 4.7 crashes (0xC0000005) as an editor run
ends, after writing the output, when the editor run before it on the machine
was another engine version (4.7.1 after 4.7.2, or back): that fails too
("Godot crashed"); export again. Game runs (test, scratch) never crash so.

--follow-parent: as for scratch, ends the run and the kit as soon as the
process that started the kit is gone.

Exit codes: 0 exported; 1 the export failed (the reasons are printed);
2 it never ran (no export_presets.cfg, no such preset, no engine, a bad
configuration, an output folder that cannot be made); 124 the watchdog
killed it at --timeout.
"""

from __future__ import annotations

import argparse
import os
import re
import sys
from pathlib import Path
from typing import Optional

from .godot_env import find_script_errors, follow_parent, run_godot
from .project import Project

EXPORTED = 0
FAILED = 1
NOT_RUN = 2
TIMED_OUT = 124
MODES = ("release", "debug", "pack")
PRESETS_FILE = "export_presets.cfg"
# Lines Godot prints when an export fails. A bare "ERROR:" is no sign: a good
# export prints some (a preset without an options section, for one).
_EXPORT_FAILED = re.compile(r'Project export for preset ".*" failed|Cannot export project with preset|No export template found')
# Lines that mean the export never started: Godot's own preset checks.
_NEVER_STARTED = ("Invalid export preset name:", f"doesn't have an `{PRESETS_FILE}` file")
_ANSI = re.compile(r"\x1b\[[0-9;]*m")
_PRESET_SECTION = re.compile(r"^\[preset\.\d+\]$")
_PRESET_NAME = re.compile(r'^name\s*=\s*"((?:[^"\\]|\\.)*)"$')


def add_parser(subparsers: argparse._SubParsersAction, parents: list[argparse.ArgumentParser]) -> None:
    parser = subparsers.add_parser("export", parents=parents, help="Export the project with one of its presets, under a watchdog",
                                   description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("preset", help="Preset name from export_presets.cfg (e.g. Web)")
    parser.add_argument("output", help="Output file (e.g. build/web/index.html); relative to the project root")
    parser.add_argument("--mode", choices=MODES, default="release", help="release (default), debug, or pack (.pck/.zip only, no templates needed)")
    parser.add_argument("--timeout", type=int, help="Seconds before the run is killed (default: export.timeout)")
    parser.add_argument("--follow-parent", action="store_true", help="End the run and exit as soon as the process that started the kit is gone")


def run(args: argparse.Namespace, project: Project) -> int:
    if args.follow_parent:
        follow_parent()
    timeout: int = args.timeout or project.config["export"]["timeout"]
    presets_file = project.root / PRESETS_FILE
    if not presets_file.is_file():
        print(f"ERROR: {presets_file} does not exist: create the preset in the editor (Project > Export) first.", file=sys.stderr)
        return NOT_RUN
    names = preset_names(presets_file.read_text(encoding="utf-8", errors="replace"))
    if args.preset not in names:
        listed = ", ".join(f'"{name}"' for name in names) or "none"
        print(f'ERROR: no export preset named "{args.preset}" in {PRESETS_FILE} (presets: {listed}).', file=sys.stderr)
        return NOT_RUN
    output = Path(args.output)
    output = (output if output.is_absolute() else project.root / output).resolve()
    if output.is_dir():
        print(f"ERROR: the output {output} is a folder; name the file to write (e.g. {output / 'index.html'}).", file=sys.stderr)
        return NOT_RUN
    try:
        output.parent.mkdir(parents=True, exist_ok=True)
    except OSError as error:
        print(f"ERROR: cannot create the output folder {output.parent}: {error}", file=sys.stderr)
        return NOT_RUN
    before = _stamp(output)
    engine_args = ["--headless", "--path", ".", f"--export-{args.mode}", args.preset, str(output)]
    print(f"[export] {args.preset} ({args.mode}) -> {output}", flush=True)
    result = run_godot(
        project, engine_args, timeout,
        on_stdout=lambda line: print(line, end="", flush=True),
        on_stderr=lambda line: print(line, end="", file=sys.stderr, flush=True),
    )
    if result.timed_out:
        print(f"ERROR: the export timed out after {timeout} seconds and was killed.", file=sys.stderr)
        return TIMED_OUT
    lines = [_ANSI.sub("", line).strip() for line in result.output.splitlines()]
    never_started = [line for line in lines if any(marker in line for marker in _NEVER_STARTED)]
    if never_started:
        print("ERROR: Godot refused the preset:\n  " + "\n  ".join(never_started), file=sys.stderr)
        return NOT_RUN
    reasons = []
    if result.returncode != 0:
        reasons.append(_exit_reason(int(result.returncode)))
    reasons += [f"export error: {line}" for line in lines if _EXPORT_FAILED.search(line)]
    reasons += [line if line.startswith(" ") else f"script error: {line}" for line in find_script_errors("\n".join(lines))]
    written = _output_problem(output, before)
    if written:
        reasons.append(written)
    if reasons:
        print("ERROR: the export failed:\n  " + "\n  ".join(reasons), file=sys.stderr)
        return FAILED
    print(f"[export] done in {result.elapsed:.1f}s: {output} ({output.stat().st_size} bytes).", flush=True)
    return EXPORTED


def preset_names(text: str) -> list[str]:
    """The preset names an export_presets.cfg defines, in order."""
    names: list[str] = []
    in_preset = False
    for raw in text.splitlines():
        line = raw.strip()
        if line.startswith("["):
            in_preset = bool(_PRESET_SECTION.match(line))
            continue
        match = _PRESET_NAME.match(line) if in_preset else None
        if match:
            names.append(re.sub(r"\\(.)", r"\1", match.group(1)))
            in_preset = False
    return names


def _exit_reason(code: int) -> str:
    """Godot's exit code in words: a crash is not an export error."""
    if code < 0:
        return f"Godot died from signal {-code}"
    if code > 255:
        return f"Godot crashed (exit {code:#x}): the output cannot be trusted"
    return f"Godot exited {code}"


def _stamp(path: Path) -> Optional[tuple[int, int]]:
    """(modification time, size) of path, or None when it does not exist."""
    try:
        info = os.stat(path)
    except OSError:
        return None
    return info.st_mtime_ns, info.st_size


def _output_problem(output: Path, before: Optional[tuple[int, int]]) -> str:
    """Why the output does not prove the export ran, or "" when it does."""
    after = _stamp(output)
    if after is None:
        return f"the output {output} was not written"
    if after[1] == 0:
        return f"the output {output} is empty"
    if before is not None and after[0] == before[0]:
        return f"the output {output} is the one an earlier export left (this export did not rewrite it)"
    return ""
