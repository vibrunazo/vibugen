#!/usr/bin/env bash
# Screenshots of the arena's demo run (arena.gd, the "demo" argument: keys scripted, overlay on) through the owner's
# kit, at the frames given (default: the intro, the light punch, the walk, the throw held, its strong punch, the fall, a crouch, a jump and its punch), into
# the folder given. The kit's capture runs only from addons/godot_kit inside the project, so a copy of it is put there,
# as the golden-image test does (git-ignored, never changed). Needs a display, a GPU and GODOT_BIN (Godot 4.8).
# With "display" after the folder, the on-screen display's run instead (smoke/display_shots.gd): the round's word, both
# life bars part empty, the KO, and round 2. With "sparks", smoke/spark_shots.gd: a hit from each side.
# With "guard", smoke/guard_shots.gd: an attack guarded standing and one guarded crouching. With "moves", smoke/move_shots.gd: Bola's
# moves with a projectile or a helper, on ticks of a probe's fight (79a, 79b, 81a, 81b or 83a) in place of frames.
#   smoke/capture.sh <out folder> [display|sparks|guard|moves [fight]] [frame or tick ...]
set -euo pipefail
cd "$(dirname "$0")/.."
OUT="$1"; shift
SCENE=arena/arena.tscn RUN=demo FRAMES="200 326 378 436 470 500 593 658 695" TICKS=
if [ "${1:-}" = display ]; then
    shift
    SCENE=smoke/display_shots.tscn RUN=display FRAMES="240 460 540 1710"
elif [ "${1:-}" = sparks ]; then
    shift
    SCENE=smoke/spark_shots.tscn RUN=sparks FRAMES="331 446"
elif [ "${1:-}" = guard ]; then
    shift
    SCENE=smoke/guard_shots.tscn RUN=guard FRAMES="331 446"
elif [ "${1:-}" = moves ]; then
    shift
    case "${1:-}" in *[a-z]) FIGHT=$1; shift ;; *) FIGHT=79a ;; esac
    SCENE=smoke/move_shots.tscn RUN=$FIGHT TICKS="${*:-370 389 639 862}"
    set --
fi
[ $# -gt 0 ] && FRAMES="$*"
if [ -n "$TICKS" ]; then # each tick of the fight is held for ten frames, from the 30th on
    FRAMES=
    for T in $TICKS; do FRAMES="$FRAMES $((10 * $(wc -w <<< "$FRAMES") + 36))"; done
fi
rm -rf addons/godot_kit && mkdir -p addons && cp -r ../../runtimes/godot/addons/godot_kit addons/godot_kit
KIT=addons/godot_kit/kit.py
for i in $(seq 120); do
    python "$KIT" leftovers --needle=--path >/dev/null && break
    [ "$i" = 120 ] && { python "$KIT" leftovers --needle=--path; exit 1; }
    sleep 1
done
args=()
for F in $FRAMES; do
    args+=(--at "$(python -c "print(($F - 0.5) / 60)")" --output "$OUT/arena_$F.png")
done
python "$KIT" capture scene "$SCENE" --scene-camera --project . --config godot_kit.toml --full-res "${args[@]}" -- "$RUN" $TICKS
