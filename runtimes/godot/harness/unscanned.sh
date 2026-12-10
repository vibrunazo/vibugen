#!/usr/bin/env bash
# Copies vibugen_runtime into a new folder beside a bare project.godot, a project the editor has never scanned, and
# loads every script of the runtime there (harness/load_all.gd). A global class name used as a type anywhere in the
# runtime fails here: Godot learns those names only from the editor's scan.
#
#   runtimes/godot/harness/unscanned.sh <work folder>
#
# Needs Godot 4.7 as `godot` on PATH or in GODOT.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
WORK="$(mkdir -p "$1" && cd "$1" && pwd)/unscanned"
GODOT="${GODOT:-godot}"
win() { if command -v cygpath > /dev/null; then cygpath -w "$1"; else echo "$1"; fi; }
rm -rf "$WORK"
mkdir -p "$WORK/harness"
cp -r "$(dirname "$HERE")/vibugen_runtime" "$WORK/"
cp "$HERE/load_all.gd" "$WORK/harness/"
printf 'config_version=5\n\n[application]\n\nconfig/name="unscanned"\n' > "$WORK/project.godot"
"$GODOT" --headless --path "$(win "$WORK")" -s harness/load_all.gd < /dev/null 2>&1 | grep -v "^Godot Engine\|^$"
