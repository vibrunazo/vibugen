#!/usr/bin/env bash
# The level under random keys (random.gd), eighteen runs, some at a time: check/random.sh <folder for the logs> <ticks> [poor]
# As the app is, with full power, or poor: with what power his attacks bring him.
set -uo pipefail
mkdir -p "$1"
out=$(cd "$1" && (pwd -W 2>/dev/null || pwd))
cd "$(dirname "$0")/.."
printf '%s\n' "2" "3" "4" "5" "6 alone" "7" "8" "9 alone" "10 edges" "11 edges" "12 bodies" "13 bodies" "14 bodies" "15 bodies" "16 bodies dying" "17 bodies dying" "18 bodies dying" "19 bodies dying" | OUT=$out TICKS=$2 POOR=${3:-} xargs -P 6 -I{} bash -c '
	set -- $1
	python ../../runtimes/godot/addons/godot_kit/kit.py scratch check/random.gd --project . --config ../../examples/godot-fighting-arena/godot_kit.toml --strict \
		--timeout 110 -- "$1" "$TICKS" "${@:2}" $POOR > "$OUT/$1.log" 2>&1' _ {}
for f in "$out"/*.log; do
	echo "== seed $(basename "$f" .log): stops by name $(grep -c '^level: STOPPED' "$f"); $(grep -o '[0-9]* gone, .*' "$f" || echo 'DID NOT END')"
	grep '^tick' "$f" | cut -c1-240 | head -4
done
# It fails on a run that did not reach its end, on a broken rule and on a script error; a stop by name is what the level says it does.
bad=$(grep -L 'gone, .*breaks {  }' "$out"/*.log; grep -l 'SCRIPT ERROR' "$out"/*.log)
[ -z "$bad" ] || { echo "random keys: not as expected:" $bad; exit 1; }
echo "random keys: $(ls "$out"/*.log | wc -l) runs, no rule broken"
