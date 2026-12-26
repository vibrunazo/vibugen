#!/usr/bin/env bash
# Plays the scenes of run.gd through the kit's scratch runner, some at a time, and checks them (check.py). build.sh and the kit's
# import come first. GODOT_BIN names Godot.
#
#   check/check.sh <folder for the traces> [option ...]     the options are run.gd's: rate=30 rule=held ledge=fall
set -uo pipefail
out=$1
shift
mkdir -p "$out"
out=$(cd "$out" && (pwd -W 2>/dev/null || pwd))
cd "$(dirname "$0")/.."
kit=../../runtimes/godot/addons/godot_kit/kit.py
rm -f "$out"/*.trace
sed -n 's/^\t"\([a-z_]*\)": {"at".*/\1/p' check/run.gd | xargs -P 6 -I{} sh -c '
	python "$1" scratch check/run.gd --project . --config ../../examples/godot-fighting-arena/godot_kit.toml --strict --timeout 60 -- "$2" "$3/$2.trace" "${@:4}" \
		> "$3/$2.log" 2>&1 || echo "$2: the run failed, see its log"' sh "$kit" {} "$out" "$@"
python check/check.py "$out"
