#!/usr/bin/env bash
# Plays the scenes of moves.gd (Bola's moves with a projectile and those that need power, by touch) through the kit's scratch runner, some at a time, each in windows of three
# shapes, whose traces must have the same bytes. build.sh and the kit's import come first. GODOT_BIN names Godot.
#
#   check/moves.sh <folder for the logs and traces>     each scene writes over its own
set -uo pipefail
mkdir -p "$1"
out=$(cd "$1" && (pwd -W 2>/dev/null || pwd))
cd "$(dirname "$0")/.."
scenes=$(sed -n 's/^\t"\([a-z_]*\)": {"at".*/\1/p' check/moves.gd)
windows=${WINDOWS:-1280x720 2400x1080 960x720}
for s in $scenes; do for w in $windows; do echo "$s $w"; done; done | xargs -P 6 -L 1 sh -c 'python ../../runtimes/godot/addons/godot_kit/kit.py scratch check/moves.gd --project . --config ../../examples/godot-fighting-arena/godot_kit.toml --strict --timeout 60 -- --touch "$2" "$3" "$1/$2.$3.trace" > "$1/$2.$3.log" 2>&1' sh "$out"
bad=0
for s in $scenes; do
	good=1
	known='still in use at exit'
	case $s in stop_*) known="$known\|^ERROR: vibugen: not ported yet: hit detection: a hit by a helper" ;; esac # what such a scene is for
	for w in $windows; do
		if ! grep -q "^MOVES $s: as expected" "$out/$s.$w.log" || grep '^SCRIPT ERROR\|^ERROR' "$out/$s.$w.log" | grep -qv "$known"; then
			good=0
			echo "$w $(grep '^MOVES\|^SCRIPT ERROR\|^ERROR\|Error' "$out/$s.$w.log" | head -4 | grep . || echo "$s: the run failed, see its log")"
		fi
		cmp "$out/$s.1280x720.trace" "$out/$s.$w.trace" || good=0
	done
	bad=$((bad + 1 - good))
done
echo "$(($(wc -w <<< "$scenes") - bad)) of $(wc -w <<< "$scenes") scenes by touch as expected, in windows of three shapes"
exit $((bad > 0))
