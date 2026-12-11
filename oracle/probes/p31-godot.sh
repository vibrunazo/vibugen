#!/usr/bin/env bash
# Probe 31's Godot side (p31-calibration.md), written for vibugen: a project of its own (the Compatibility renderer,
# 1280x720, no stretch), the kit, and harness/calibrate.tscn, captured with kit.py capture scene --full-res. Needs
# GODOT_BIN, a display and a GPU renderer (the kit's capture).
#
#   oracle/probes/p31-godot.sh <work folder>
set -euo pipefail
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
WORK="$(mkdir -p "$1" && cd "$1" && pwd)/project"
win() { if command -v cygpath > /dev/null; then cygpath -w "$1"; else echo "$1"; fi; }
rm -rf "$WORK"; mkdir -p "$WORK/addons" "$WORK/harness"
cp -r "$REPO/runtimes/godot/addons/godot_kit" "$WORK/addons/"
cp "$REPO/runtimes/godot/godot_kit.toml" "$WORK/"
cp "$REPO/runtimes/godot/harness/calibrate.gd" "$REPO/runtimes/godot/harness/calibrate.tscn" "$WORK/harness/"
cat > "$WORK/project.godot" <<'PROJ'
config_version=5

[display]

window/size/viewport_width=1280
window/size/viewport_height=720
window/stretch/mode="disabled"

[rendering]

renderer/rendering_method="gl_compatibility"
renderer/rendering_method.mobile="gl_compatibility"
PROJ
python "$(win "$REPO/runtimes/godot/addons/godot_kit/kit.py")" capture scene harness/calibrate.tscn \
  --project "$(win "$WORK")" --scene-camera --at 0.1 --full-res --output "$(win "$(dirname "$WORK")/godot.png")"
python "$REPO/oracle/probes/p31-check.py" godot "$(dirname "$WORK")/godot.png"
