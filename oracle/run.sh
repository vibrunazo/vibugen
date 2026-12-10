#!/usr/bin/env bash
# Runs one match on stock IKEMEN GO v1.0.0 under the pinned configuration, driven by a replay vibugen writes.
#
#   oracle/run.sh <IKEMEN GO release folder> <run folder> <script.input> <out folder> [IKEMEN GO flags...]
#
# The release folder is only read: the run folder gets a copy of it (without its save/ and chars/), Bola from
# this repository, and oracle/config/ and the tracer in vibugen/. The match is a command-line quick match, Bola
# against Bola by default, both human slots; extra flags go to IKEMEN GO and can replace -p1, -p2 or -s.
# Writes <name>.replay, <name>.trace and <name>.stderr to the out folder.
# IKEMEN GO rewrites the config file it is given with every setting, so it is always given the run folder's copy.
set -euo pipefail
command -v go >/dev/null || { echo "go is not on PATH" >&2; exit 1; }
HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$(cd "$HERE/.." && pwd)"
REL="$(cd "$1" && pwd)"; RUN="$2"; INPUT="$(cd "$(dirname "$3")" && pwd)/$(basename "$3")"; OUT="$4"; shift 4
NAME="$(basename "$INPUT" .input)"
mkdir -p "$RUN" "$OUT"
RUN="$(cd "$RUN" && pwd)"; OUT="$(cd "$OUT" && pwd)"

# the engine, its data and its stages, refreshed on every run; save/ starts empty
for f in "$REL"/*; do
  case "$(basename "$f")" in save|chars|*.txt) ;; *) rm -rf "$RUN/$(basename "$f")"; cp -r "$f" "$RUN/" ;; esac
done
rm -rf "$RUN/save" "$RUN/chars" "$RUN/vibugen"
mkdir -p "$RUN/save" "$RUN/chars" "$RUN/vibugen"
cp -r "$REPO/chars/bola-v1.1" "$RUN/chars/"
cp "$HERE"/config/* "$HERE/driver/trace.lua" "$RUN/vibugen/"

( cd "$HERE/driver" && go run ./replay -out "$OUT/$NAME.replay" "$INPUT" )
cp "$OUT/$NAME.replay" "$RUN/vibugen/"

cd "$RUN"
set +e
timeout 120 ./Ikemen_GO.exe -config vibugen/config.ini -windowed -nosound -nojoy \
  -p1 bola-v1.1/bola.def -p2 bola-v1.1/bola.def -s stages/kfm.def \
  -vgreplay "vibugen/$NAME.replay" -vgtrace "vibugen/$NAME.trace" "$@" > "$OUT/$NAME.stdout" 2> "$OUT/$NAME.stderr"
code=$?
[ "$code" = 124 ] && echo "IKEMEN GO did not exit within 120 s and was stopped" >&2
set -e
cp "vibugen/$NAME.trace" "$OUT/" 2>/dev/null || echo "no trace written" >&2
echo "IKEMEN GO exited with $code; $(grep -vc '^#' "$OUT/$NAME.trace" 2>/dev/null || echo 0) trace lines in $OUT/$NAME.trace"
