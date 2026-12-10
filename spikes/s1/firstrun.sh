#!/usr/bin/env bash
# Spike S1: both ports on the hand port's first-run footing (spikes/s1/README.md, "First runs").
#
#   spikes/s1/firstrun.sh <work folder>
#
# Runs godot/hand-first (the hand port as it first ran, with the support file it ran with), then the machine port in a
# copy of the project where support.gd's i32_of takes the low 32 bits again and the translator's output calls Godot's
# own sin, cos, asin, acos and NAN instead of the support file's Go versions: the boundary as day 1 first had it.
# Prints both counts and whether the two ports' results are the same bytes. Needs Go and Godot 4.7 (`godot`, or GODOT).
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
WORK="$(mkdir -p "$1" && cd "$1" && pwd)"
GODOT="${GODOT:-godot}"
win() { if command -v cygpath > /dev/null; then cygpath -w "$1"; else echo "$1"; fi; }
( cd "$HERE/oracle" && CGO_ENABLED=0 go build -o "$WORK/oracle" . )
"$WORK/oracle" -gen "$(win "$WORK")"
rm -rf "$WORK/project" && cp -r "$HERE/godot" "$WORK/project"
sed -i 's/S\.go_sin(/sin(/g; s/S\.go_cos(/cos(/g; s/S\.go_asin(/asin(/g; s/S\.go_acos(/acos(/g; s/S\.GO_NAN/NAN/g' \
  "$WORK/project/machine/ikemen.gd"
python - "$WORK/project/support.gd" <<'PY'
import io, sys
p = sys.argv[1]
s = io.open(p, encoding='utf-8').read()
a = """	if is_nan(f) or f >= 2147483648.0 or f <= -2147483649.0:
		return I32_MIN
	return int(f)"""
assert s.count(a) == 1
io.open(p, 'w', encoding='utf-8', newline='\n').write(s.replace(a, "	return i32(int(f))"))
PY
for port in hand-first machine; do
  for kind in ops family; do
    "$GODOT" --headless --path "$WORK/project" -s runner.gd -- "res://$port/adapter.gd" "$kind" \
      "$(win "$WORK/$kind.cases")" "$(win "$WORK/$kind.$port")" < /dev/null 2> /dev/null | grep "cases in"
    "$WORK/oracle" -compare "$(win "$WORK/$kind.expected")" "$(win "$WORK/$kind.$port")" | tail -1 || true
  done
done
for kind in ops family; do
  cmp -s "$WORK/$kind.hand-first" "$WORK/$kind.machine" && echo "$kind: the two ports' results are the same bytes" \
    || echo "$kind: the two ports' results differ"
done
