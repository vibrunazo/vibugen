"""`kit.py run-export`: runs an exported game headless, under the watchdog.

    kit.py run-export build/win/game.exe -- --level=3 run=<id>
    kit.py run-export build/linux/game.x86_64 --timeout 120 --strict

The binary is what `kit.py export` (or the editor) wrote with a desktop
preset: it runs on its export template, as a shipped game does, not on the
editor build. A relative path to it is relative to the working directory.
It gets --headless, then the arguments after `--` as user arguments
(OS.get_cmdline_user_args()), and runs in its own folder, where it finds its
.pck (so a relative path among those arguments is relative to that folder).
The first line of output is the kit's own: `[run-export] <binary>`. A debug export's console wrapper (game.console.exe) is
replaced by the game beside it. The same protections as scratch apply: the
watchdog kills its process tree at --timeout, and it dies with the kit on
Windows and Linux (--follow-parent also ends it when the kit's caller goes).
Its output streams through live, as UTF-8. Needs no project.

The game must quit by itself (get_tree().quit(code)); the watchdog backs it
up. --strict ends the run at the first script error, as in scratch, but a
release template does not check GDScript at run time: there an index out of
bounds passes silently and a call on null crashes the process, with no
SCRIPT ERROR for --strict to see. A debug export prints them.

leftovers finds a running one by its executable's name, which is not
Godot's: `kit.py leftovers --exe game.exe --needle run=<id>`, tagged with an
argument after `--`.

Exit codes, as scratch's: the game's own quit() code; 2 when it never ran
(no such binary, one that cannot start); 3 with --strict after a script
error; 124 when the watchdog killed it. A crash passes its code through, and
is named on stderr.
"""

from __future__ import annotations

import argparse
import sys
from pathlib import Path
from typing import Optional

from .godot_env import follow_parent, is_script_error, run_watched
from .project import Project
from .scratch import NOT_RUN, verdict

# Seconds before the run is killed when --timeout is not given.
DEFAULT_TIMEOUT = 60


def add_parser(subparsers: argparse._SubParsersAction, parents: list[argparse.ArgumentParser]) -> None:
    parser = subparsers.add_parser("run-export", parents=parents, help="Run an exported game headless under a watchdog",
                                   description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("executable", help="The exported game's binary (e.g. build/win/game.exe)")
    parser.add_argument("--timeout", type=int, default=DEFAULT_TIMEOUT, help=f"Seconds before the run is killed (default: {DEFAULT_TIMEOUT})")
    parser.add_argument("--strict", action="store_true", help="End the run at the first script error and exit 3 (a debug export prints run-time ones; a release template does not)")
    parser.add_argument("--follow-parent", action="store_true", help="End the run and exit as soon as the process that started the kit is gone")


def run(args: argparse.Namespace, project: Optional[Project]) -> int:
    if args.follow_parent:
        follow_parent()
    binary = Path(args.executable).resolve()
    if binary.is_dir():
        hint = f" (on macOS, the binary inside: {binary / 'Contents' / 'MacOS'}/<name>)" if binary.suffix == ".app" else ""
        print(f"ERROR: {args.executable} is a folder, not an exported game's binary{hint}.", file=sys.stderr)
        return NOT_RUN
    if not binary.is_file():
        print(f"ERROR: no exported game at {args.executable}.", file=sys.stderr)
        return NOT_RUN
    binary = _game_beside_wrapper(binary)
    command = [str(binary), "--headless"] + (["--", *args.forwarded] if args.forwarded else [])
    print(f"[run-export] {binary}", flush=True)
    result = run_watched(
        command, args.timeout, binary.parent,
        on_stdout=lambda line: print(line, end="", flush=True),
        on_stderr=lambda line: print(line, end="", file=sys.stderr, flush=True),
        stop_when=is_script_error if args.strict else None,
    )
    code = verdict(result, args.timeout, args.strict)
    if result.returncode is not None and not 0 <= result.returncode <= 255 and code == result.returncode:
        print(f"ERROR: the game crashed (exit {result.returncode:#x})." if result.returncode > 0
              else f"ERROR: the game died from signal {-result.returncode}.", file=sys.stderr)
    return code


def _game_beside_wrapper(binary: Path) -> Path:
    """The game itself instead of a debug export's console wrapper
    (game.console.exe), when it sits beside it: the wrapper only relays."""
    for marker in (".console", "_console"):
        if binary.stem.lower().endswith(marker):
            game = binary.with_name(binary.stem[: -len(marker)] + binary.suffix)
            if game.is_file():
                return game
    return binary
