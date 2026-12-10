#!/usr/bin/env bash
# Spike S1: generate the cases, run one port on them in headless Godot, compare with the oracle.
#
#   spikes/s1/run.sh <work folder> <port: hand|machine>
#
# Needs Go (cgo off) and Godot 4.7 as `godot` on PATH or in GODOT.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
WORK="$(mkdir -p "$1" && cd "$1" && pwd)"; PORT="$2"
GODOT="${GODOT:-godot}"
win() { if command -v cygpath > /dev/null; then cygpath -w "$1"; else echo "$1"; fi; }
( cd "$HERE/oracle" && CGO_ENABLED=0 go build -o "$WORK/oracle" . )
"$WORK/oracle" -gen "$(win "$WORK")"
for kind in ops family; do
  "$GODOT" --headless --path "$HERE/godot" -s runner.gd -- "res://$PORT/adapter.gd" "$kind" \
    "$(win "$WORK/$kind.cases")" "$(win "$WORK/$kind.$PORT")" < /dev/null 2> "$WORK/$kind.$PORT.log" | grep "cases in"
  "$WORK/oracle" -compare "$(win "$WORK/$kind.expected")" "$(win "$WORK/$kind.$PORT")" || true
done
