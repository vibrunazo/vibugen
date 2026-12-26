#!/usr/bin/env bash
# Screenshots of the level through the kit's capture, one for each frame named: check/capture.sh <folder> <frame> ...
set -euo pipefail
OUT=$(cd "$1" && (pwd -W 2>/dev/null || pwd))
shift
cd "$(dirname "$0")/.."
rm -rf addons/godot_kit && mkdir -p addons && cp -r ../../runtimes/godot/addons/godot_kit addons/godot_kit
args=()
for F in "$@"; do
	args+=(--at "$(python -c "print(($F - 0.5) / 60)")" --output "$OUT/level_$F.png")
done
python addons/godot_kit/kit.py capture scene check/shots.tscn --scene-camera --project . --config ../../examples/godot-fighting-arena/godot_kit.toml --full-res "${args[@]}"
