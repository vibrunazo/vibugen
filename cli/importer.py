"""`kit.py import`: a headless editor import, under the watchdog.

A game run (tests, scratch, capture) loads only what the editor has imported:
a model, texture or sound added outside the editor has no <file>.import yet,
and a resource moved outside the editor still sits at its old path in Godot's
file and UID caches. This imports new assets, refreshes those caches and
rebuilds the class cache, then reports what was imported.

test, scratch and capture already import first when an asset has no .import
or a class_name changed. Run this after moving or renaming resources, or to
check that new assets import cleanly:

    kit.py import

Exit code 0 when everything imported, 1 when the import timed out, logged
script errors or left assets unimported.
"""

from __future__ import annotations

import argparse

from .godot_env import editor_import, find_script_errors, import_problems, unimported_assets
from .project import Project


def add_parser(subparsers: argparse._SubParsersAction, parents: list[argparse.ArgumentParser]) -> None:
    parser = subparsers.add_parser("import", parents=parents, help="Import new assets and refresh Godot's caches (headless editor import)",
                                   description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--verbose", action="store_true", help="Print the editor's full output")


def run(args: argparse.Namespace, project: Project) -> int:
    pending = unimported_assets(project.root)
    print(f"[import] running a headless editor import ({len(pending)} asset(s) not imported yet) ...", flush=True)
    result = editor_import(project)
    if args.verbose:
        print(result.output, flush=True)
    if result.timed_out:
        print(f"[import] FAILED: the editor import timed out after {result.elapsed:.0f}s.", flush=True)
        return 1
    imported = [asset for asset in pending if asset not in unimported_assets(project.root)]
    for asset in imported:
        print(f"  imported {asset}", flush=True)
    errors = find_script_errors(result.output)
    problems = import_problems(project)
    for line in errors:
        print(f"  {line}", flush=True)
    for problem in problems:
        print(f"  {problem}", flush=True)
    if errors or problems:
        print("[import] FAILED" + ("" if args.verbose else " (--verbose prints the editor's output)") + ".", flush=True)
        return 1
    print(f"[import] done in {result.elapsed:.1f}s: {len(imported)} asset(s) imported, caches refreshed.", flush=True)
    return 0
