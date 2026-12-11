#!/usr/bin/env bash
# Copies vibugen_runtime into a new folder beside a bare project.godot, a project the editor has never scanned, and
# loads every script of the runtime there (harness/load_all.gd). A global class name used as a type anywhere in the
# runtime fails here: Godot learns those names only from the editor's scan.
#
#   runtimes/godot/harness/unscanned.sh <work folder>
#
# Needs Python and GODOT_BIN, the Godot 4.7.2 engine; Godot runs through the owner's kit (addons/godot_kit), never
# importing, so the project stays unscanned.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
WORK="$(mkdir -p "$1" && cd "$1" && pwd)/unscanned"
win() { if command -v cygpath > /dev/null; then cygpath -w "$1"; else echo "$1"; fi; }
rm -rf "$WORK"
mkdir -p "$WORK/harness"
cp -r "$(dirname "$HERE")/vibugen_runtime" "$WORK/"
cp "$HERE/load_all.gd" "$WORK/harness/"
printf 'config_version=5\n\n[application]\n\nconfig/name="unscanned"\n' > "$WORK/project.godot"
python "$(win "$(dirname "$HERE")/addons/godot_kit/kit.py")" scratch harness/load_all.gd --project "$(win "$WORK")" \
  --config "$(win "$(dirname "$HERE")/godot_kit.toml")" --no-import --strict --follow-parent --timeout 60 \
  -- "vg-work=$(win "$WORK")" < /dev/null 2>&1 | grep -v "^Godot Engine\|^$"
