#!/usr/bin/env bash
# Runs come_and_go.gd and looks for the errors it must have printed, the world's own refusals, and for no other. build.sh and the kit's import come first.
#   check/come_and_go.sh <log>
set -uo pipefail
mkdir -p "$(dirname "$1")"
log=$(cd "$(dirname "$1")" && (pwd -W 2>/dev/null || pwd))/$(basename "$1")
cd "$(dirname "$0")/.."
python ../../runtimes/godot/addons/godot_kit/kit.py scratch check/come_and_go.gd --project . --config ../../examples/godot-fighting-arena/godot_kit.toml --timeout 100 > "$log" 2>&1
wanted=$(sed -n 's/^\t*const SCENES := \[\(.*\)\]/\1/p; s/^const SCENES := \[\(.*\)\]/\1/p' check/come_and_go.gd | tr ',' '\n' | wc -l)
good=$(grep -c '^GO .*: as expected' "$log")
grep '^GO .*: WRONG' "$log"
code=0
[ "$good" = "$wanted" ] || code=1
expected='World.join: number 3 is in a world already|World.leave inside a tick|World.join inside a tick|World.leave: .* is not in this world|World.join: there is no side 3|add_player: number . is not one of side .|powerOwner: no player in slot 1'
for e in 'is in a world already' 'World.leave inside a tick' 'World.join inside a tick' 'is not in this world' 'there is no side 3' 'is not one of side' 'powerOwner: no player in slot 1'; do
	grep -q "^ERROR.*$e" "$log" || { echo "not said: $e"; code=1; }
done
grep '^ERROR\|^SCRIPT ERROR' "$log" | grep -Ev "$expected|still in use at exit" | head -5 | grep . && code=1
echo "$good of $wanted scenes of coming and going as expected"
exit $code
