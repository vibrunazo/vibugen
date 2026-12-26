#!/usr/bin/env bash
# Flies flights.gd in its four modes at once and checks them (flights.py): check/flights.sh <folder for the traces>
set -uo pipefail
mkdir -p "$1"
out=$(cd "$1" && (pwd -W 2>/dev/null || pwd))
cd "$(dirname "$0")/.."
rm -f "$out"/{below,held,twin,control}.trace
for m in below held twin control; do
	(python ../../runtimes/godot/addons/godot_kit/kit.py scratch check/flights.gd --project . --config ../../examples/godot-fighting-arena/godot_kit.toml --strict --timeout 90 \
		-- $m "$out/$m.trace" > "$out/$m.log" 2>&1 || { echo "$m: the run failed"; grep -m1 -A3 'ERROR' "$out/$m.log"; }) &
done
wait
PYTHONDONTWRITEBYTECODE=1 python check/flights.py check "$out"
