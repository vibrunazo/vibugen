#!/usr/bin/env bash
# The level under random keys (random.gd), eight runs, some at a time: check/random.sh <folder for the logs> <ticks>
set -uo pipefail
mkdir -p "$1"
out=$(cd "$1" && (pwd -W 2>/dev/null || pwd))
cd "$(dirname "$0")/.."
printf '%s\n' "2" "3 ledge=fall" "4 rule=held" "5 rule=held ledge=fall" "6 alone" "7 ledge=fall" "8" "9 alone rule=held" | OUT=$out TICKS=$2 xargs -P 6 -I{} bash -c '
	set -- $1
	python ../../runtimes/godot/addons/godot_kit/kit.py scratch check/random.gd --project . --config ../../examples/godot-fighting-arena/godot_kit.toml --strict \
		--timeout 110 -- "$1" "$TICKS" "${@:2}" > "$OUT/$1.log" 2>&1' _ {}
for f in "$out"/*.log; do
	echo "== seed $(basename "$f" .log): stops by name $(grep -c '^level: STOPPED' "$f"); $(grep -o 'breaks .*' "$f" || echo 'DID NOT END')"
	grep '^tick' "$f" | cut -c1-240 | head -"${3:-4}"
done
