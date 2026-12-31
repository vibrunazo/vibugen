#!/usr/bin/env bash
# Runs places.gd, the places a state takes from another's: check/places.sh <log>. build.sh and the kit's import come first.
set -uo pipefail
mkdir -p "$(dirname "$1")"
log=$(cd "$(dirname "$1")" && (pwd -W 2>/dev/null || pwd))/$(basename "$1")
cd "$(dirname "$0")/.."
python ../../runtimes/godot/addons/godot_kit/kit.py scratch check/places.gd --project . --config ../../examples/godot-fighting-arena/godot_kit.toml --strict --timeout 60 > "$log" 2>&1
code=$?
grep '^PLACE .*: WRONG\|^SCRIPT ERROR' "$log"
grep 'places as expected' "$log" || { echo "PLACE: the run failed"; code=1; }
exit $code
