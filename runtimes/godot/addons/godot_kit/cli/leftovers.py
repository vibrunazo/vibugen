"""`kit.py leftovers`: lists headless Godot processes that are still running.

    kit.py leftovers                        every headless Godot on the machine
    kit.py leftovers --needle TEXT          those whose command line holds TEXT
    kit.py leftovers --needle TEXT --reap   ... and kills them
    kit.py leftovers --exe game.exe         Godot and exported games named game.exe

Exit code 0 when none is running, 1 when any is (each printed with its pid,
its parent's pid and its command line), 2 on a usage error, 3 when the
processes could not be listed (PowerShell or ps failed or did not answer):
then what runs is unknown, never "none". Needs no project.

It kills only with --reap, and --reap needs a --needle: several sessions
share one machine, and a kill by name alone would take another session's live
run. A process is killed only if its pid still names the process listed (the
same start time), so a pid freed meanwhile and given to another session's
run is left alone. On Windows a reaped process exits with 137. The kit runs Godot with `--path .`, so a project's path is not on the
command line: the needle matches the script or scene path, or an argument
forwarded after `--`. Tag runs that way (`kit.py scratch probe.gd -- run=<id>`)
to find them again; a needle that starts with a dash goes as --needle=TEXT.
/ and \\ match alike; Windows command lines ignore case.

A process counts as Godot when its executable's name starts with "godot". An
exported game has its own name: --exe NAME (a file name or a path to the
binary; repeatable; on Windows ".exe" is implied and case ignored) lists
processes of that name too. `run-export` always starts one with --headless,
and its arguments after `--` are on its command line, so tag it there.

An editor (no --headless) is never listed. Runs the kit starts die with the
kit on Windows and Linux, so a leftover there means a launcher that bypassed
the kit; on macOS, or through WSL interop, a killed kit can leave one.
"""

from __future__ import annotations

import argparse
import sys
from typing import Optional

from .godot_env import ProcessListError, executable_name, headless_godot_processes, kill_godot_processes
from .project import Project

NONE_RUNNING = 0
SOME_RUNNING = 1
USAGE_ERROR = 2
UNKNOWN = 3


def add_parser(subparsers: argparse._SubParsersAction, parents: list[argparse.ArgumentParser]) -> None:
    parser = subparsers.add_parser("leftovers", parents=parents, help="List headless Godot processes still running (--reap kills them)",
                                   description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--needle", default="", help="Only processes whose command line holds this text")
    parser.add_argument("--exe", action="append", default=[], metavar="NAME",
                        help="Also list processes of this executable (an exported game, e.g. game.exe); repeatable")
    parser.add_argument("--reap", action="store_true", help="Kill the processes found (needs --needle)")


def run(args: argparse.Namespace, project: Optional[Project]) -> int:
    if args.reap and not args.needle:
        print("error: --reap needs --needle: killing every headless Godot would take other sessions' live runs.", file=sys.stderr)
        return USAGE_ERROR
    try:
        executables = tuple(executable_name(name) for name in args.exe)
    except ValueError as error:
        print(f"error: --exe: {error}", file=sys.stderr)
        return USAGE_ERROR
    scope = f" whose command line holds '{args.needle}'" if args.needle else ""
    try:
        found = headless_godot_processes(args.needle, executables)
    except ProcessListError as error:
        print(f"[leftovers] ERROR: {error}: whether any is running is unknown.", file=sys.stderr, flush=True)
        return UNKNOWN
    if not found:
        print(f"[leftovers] no headless Godot process{scope}.", flush=True)
        return NONE_RUNNING
    print(f"[leftovers] {len(found)} headless Godot process(es){scope}:", flush=True)
    for process in found:
        print(f"  pid {process.pid} (parent {process.parent_pid}): {process.command_line}", flush=True)
    if args.reap:
        kill_godot_processes(found)
        try:
            still = {p.pid for p in headless_godot_processes(args.needle, executables)}
        except ProcessListError as error:
            print(f"[leftovers] ERROR: {error}: whether they were reaped is unknown.", file=sys.stderr, flush=True)
            return UNKNOWN
        print(f"[leftovers] reaped {len({p.pid for p in found} - still)} of {len(found)}.", flush=True)
    return SOME_RUNNING
