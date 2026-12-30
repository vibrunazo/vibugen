#!/usr/bin/env bash
# The differential harness: IKEMEN GO's own functions write the cases and their results, the runtime's port runs the
# same cases in headless Godot, and the oracle compares the two bit for bit.
#
#   runtimes/godot/harness/run.sh <work folder> [ops|char|cmd|blend|palfx|cam|own|turns|drawn|math]
#
# ops, the default: IKEMEN GO's operators against core/value.gd. char: its Char.posUpdate with physics, Char.enemy,
# Char.isEnemyOf, CharList.updateRunOrder, CharList.enemyNear with Char.p2, shouldFaceP2, distX and rdDistX, the
# body distances (distY, rdDistY, bodyDistX, p2BodyDistX, p2BodyDistY) and power (powerAdd, powerSet, getPower)
# against the runtime's. cmd: its input buffer and command matcher, on random
# command definitions and input streams, against input/; the whole matcher state is compared after every tick. blend:
# its Animation.alphaToBlend and renderWithBlending on random draw transparencies, against rendering/blend.gd. palfx:
# its PalFX.getFinalPalFx, getSynFx and synthesize on random palette effects, against rendering/palfx.gd. cam: its
# Camera (Reset, Init, action, Update) run tick after tick as System.action runs it, with the x limits, and
# Char.xScreenBound, track and update's interpolation, on random stages and players, against core/camera.gd, world.gd
# and entity.gd; its hit detection and what a hit writes; and the KO. own: a character in another's states: the change of state
# with its units, by a throw's hit (p1stateno, p2stateno), alone, and on the tick after a hit; and the targets let go.
# turns: the binds, what a character does to its targets, and the pauses, step after step. drawn: the explods and the drawn effects.
# shots: the projectiles.
# math: Godot's math functions against Go's math
# package, on 11 million arguments; a float32 difference on the ten million ordinary ones fails. Needs Go (cgo off),
# Python, and GODOT_BIN, the Godot 4.8 engine; Godot runs through the owner's kit (addons/godot_kit), which ends a
# run at a script error (exit 3) or its timeout (124). Exits non-zero when a result differs.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
PROJECT="$(dirname "$HERE")"
WORK="$(mkdir -p "$1" && cd "$1" && pwd)"; KIND="${2:-ops}"
win() { if command -v cygpath > /dev/null; then cygpath -w "$1"; else echo "$1"; fi; }
# godot <script> <timeout> <args>: the script in this project, through the kit, tagged with the work folder so that
# kit.py leftovers --needle <work folder> finds the run
godot() {
  local script="$1" timeout="$2"; shift 2
  python "$(win "$PROJECT/addons/godot_kit/kit.py")" scratch "$script" --project "$(win "$PROJECT")" --no-import \
    --strict --follow-parent --timeout "$timeout" -- "$@" "vg-work=$(win "$WORK")" < /dev/null
}
( cd "$HERE/oracle" && CGO_ENABLED=0 go build -o "$WORK/oracle" . )
case "$KIND" in
  ops)
    "$WORK/oracle" -gen "$(win "$WORK")"
    godot harness/runner.gd 120 res://harness/value_adapter.gd ops "$(win "$WORK/ops.cases")" \
      "$(win "$WORK/ops.results")" 2> "$WORK/ops.log" | grep "cases in"
    "$WORK/oracle" -compare "$(win "$WORK/ops.expected")" "$(win "$WORK/ops.results")" ;;
  char)
    "$WORK/oracle" -gen "$(win "$WORK")"
    godot harness/runner.gd 120 res://harness/char_adapter.gd char "$(win "$WORK/char.cases")" \
      "$(win "$WORK/char.results")" 2> "$WORK/char.log" | grep "cases in"
    "$WORK/oracle" -compare "$(win "$WORK/char.expected")" "$(win "$WORK/char.results")" ;;
  cmd)
    "$WORK/oracle" -gen "$(win "$WORK")"
    godot harness/runner.gd 300 res://harness/cmd_adapter.gd cmd "$(win "$WORK/cmd.cases")" \
      "$(win "$WORK/cmd.results")" 2> "$WORK/cmd.log" | grep "cases in"
    "$WORK/oracle" -compare "$(win "$WORK/cmd.expected")" "$(win "$WORK/cmd.results")" ;;
  blend)
    "$WORK/oracle" -gen "$(win "$WORK")"
    godot harness/runner.gd 120 res://harness/blend_adapter.gd blend "$(win "$WORK/blend.cases")" \
      "$(win "$WORK/blend.results")" 2> "$WORK/blend.log" | grep "cases in"
    "$WORK/oracle" -compare "$(win "$WORK/blend.expected")" "$(win "$WORK/blend.results")" ;;
  palfx)
    "$WORK/oracle" -gen "$(win "$WORK")"
    godot harness/runner.gd 120 res://harness/palfx_adapter.gd palfx "$(win "$WORK/palfx.cases")" \
      "$(win "$WORK/palfx.results")" 2> "$WORK/palfx.log" | grep "cases in"
    "$WORK/oracle" -compare "$(win "$WORK/palfx.expected")" "$(win "$WORK/palfx.results")" ;;
  cam)
    "$WORK/oracle" -cam "$(win "$WORK")"
    godot harness/runner.gd 600 res://harness/camera_adapter.gd cam "$(win "$WORK/cam.cases")" \
      "$(win "$WORK/cam.results")" 2> "$WORK/cam.log" | grep "cases in"
    "$WORK/oracle" -compare "$(win "$WORK/cam.expected")" "$(win "$WORK/cam.results")" ;;
  own | turns | drawn | shots)
    "$WORK/oracle" -own "$(win "$WORK")"
    godot harness/runner.gd 300 res://harness/camera_adapter.gd "$KIND" "$(win "$WORK/$KIND.cases")" \
      "$(win "$WORK/$KIND.results")" 2> "$WORK/$KIND.log" | grep "cases in"
    "$WORK/oracle" -compare "$(win "$WORK/$KIND.expected")" "$(win "$WORK/$KIND.results")" ;;
  math)
    "$WORK/oracle" -math "$(win "$WORK")"
    godot harness/mathcheck.gd 600 "$(win "$WORK")" 2> "$WORK/math.log" ;;
  *)
    echo "kind: ops, char, cmd, blend, palfx, cam, own, turns, drawn, shots or math" >&2
    exit 2 ;;
esac
