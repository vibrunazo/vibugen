#!/usr/bin/env bash
# Plays the scenes of bodies.gd through the kit's scratch runner, some at a time. build.sh and the kit's import come first. GODOT_BIN names Godot.
#
#   check/bodies.sh <folder for the logs>     each scene writes over its own
set -uo pipefail
mkdir -p "$1"
out=$(cd "$1" && (pwd -W 2>/dev/null || pwd))
cd "$(dirname "$0")/.."
scenes=$(sed -n 's/^\t"\([a-z_0-9]*\)": {"kind".*/\1/p' check/bodies.gd)
xargs -P 6 -I{} sh -c 'python ../../runtimes/godot/addons/godot_kit/kit.py scratch check/bodies.gd --project . --config ../../examples/godot-fighting-arena/godot_kit.toml --strict --timeout 60 -- "$2" > "$1/$2.log" 2>&1' sh "$out" {} <<< "$scenes"
bad=0
for s in $scenes; do
	if grep -q "^BODIES $s: as expected" "$out/$s.log" && ! grep '^SCRIPT ERROR\|^ERROR' "$out/$s.log" | grep -qv 'still in use at exit'; then
		continue
	fi
	bad=$((bad + 1))
	grep "^BODIES\|^SCRIPT ERROR\|^ERROR\|Error" "$out/$s.log" | head -4 | grep . || echo "$s: the run failed, see its log"
done
echo "$(($(wc -w <<< "$scenes") - bad)) of $(wc -w <<< "$scenes") scenes with plain bodies as expected"
exit $((bad > 0))
