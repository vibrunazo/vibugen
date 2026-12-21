#!/usr/bin/env bash
# Screenshots of the arena's demo run (arena.gd, the "demo" argument: keys scripted, overlay on) through the owner's
# kit, at the frames given (default: the intro, the fight's start, a walk, the light punch, a crouch, a jump), into
# the folder given. The kit's capture runs only from addons/godot_kit inside the project, so a copy of it is put there,
# as the golden-image test does (git-ignored, never changed). Needs a display, a GPU and GODOT_BIN (Godot 4.7.2).
#   smoke/capture.sh <out folder> [frame ...]
set -euo pipefail
cd "$(dirname "$0")/.."
OUT="$1"; shift
FRAMES=("${@:-200 330 362 378 384 430 470 485}")
rm -rf addons/godot_kit && mkdir -p addons && cp -r ../../runtimes/godot/addons/godot_kit addons/godot_kit
KIT=addons/godot_kit/kit.py
for i in $(seq 120); do
    python "$KIT" leftovers >/dev/null && break
    [ "$i" = 120 ] && { python "$KIT" leftovers; exit 1; }
    sleep 1
done
args=()
for F in ${FRAMES[@]}; do
    args+=(--at "$(python -c "print(($F - 0.5) / 60)")" --output "$OUT/arena_$F.png")
done
python "$KIT" capture scene arena/arena.tscn --scene-camera --project . --config godot_kit.toml --full-res "${args[@]}" -- demo
