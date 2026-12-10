#!/usr/bin/env bash
# Runs one match on stock IKEMEN GO v1.0.0 under the pinned configuration, driven by a replay vibugen writes.
#
#   oracle/run.sh <IKEMEN GO release folder> <run folder> <script.input> <out folder> [IKEMEN GO flags...]
#
# The release folder is only read. It must match oracle/config/release.sha256, file for file. The run folder gets:
#   a copy of it, without its save/ and chars/;
#   IKEMEN GO's own files from oracle/config/data/, over its data/;
#   Bola, from this repository;
#   oracle/config/ and the tracer, in vibugen/;
#   vibugen's stage, as stages/vibugen-oracle.def.
# A hash of all of that (the pin) goes into the trace's header, as '# pin <hash>'. The match is a command-line quick match, Bola
# against Bola on vibugen's stage by default, both human slots. Extra flags go to IKEMEN GO and can replace -p1,
# -p2 or -s. Writes <name>.replay, <name>.trace and <name>.stderr to the out folder.
# IKEMEN GO rewrites the config file it is given with every setting, so it is always given the run folder's copy.
# VG_STATES, when set (even to nothing), replaces the [Common] States list for this run (probe 6); the pin hash
# then includes it.
set -euo pipefail
command -v go >/dev/null || { echo "go is not on PATH" >&2; exit 1; }
HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$(cd "$HERE/.." && pwd)"
REL="$(cd "$1" && pwd)"; RUN="$2"; INPUT="$(cd "$(dirname "$3")" && pwd)/$(basename "$3")"; OUT="$4"; shift 4
NAME="$(basename "$INPUT" .input)"
mkdir -p "$RUN" "$OUT"
RUN="$(cd "$RUN" && pwd)"; OUT="$(cd "$OUT" && pwd)"

( cd "$REL" && sed -E 's/^([0-9a-f]{64})  (repo|release)  /\1  /' "$HERE/config/release.sha256" | sha256sum --quiet -c - ) \
  || { echo "the release folder does not match oracle/config/release.sha256" >&2; exit 1; }

# the engine, its data and its stages, refreshed on every run; save/ starts empty
for f in "$REL"/*; do
  case "$(basename "$f")" in save|chars|*.txt) ;; *) rm -rf "$RUN/$(basename "$f")"; cp -r "$f" "$RUN/" ;; esac
done
rm -rf "$RUN/save" "$RUN/chars" "$RUN/vibugen"
mkdir -p "$RUN/save" "$RUN/chars" "$RUN/vibugen"
cp "$HERE"/config/data/*.* "$RUN/data/"
rm "$RUN/data/LICENCE-IKEMEN-GO.txt"
cp -r "$REPO/chars/bola-v1.1" "$RUN/chars/"
cp "$HERE"/config/*.* "$HERE/driver/trace.lua" "$RUN/vibugen/"
cp "$HERE/config/stage/oracle.def" "$RUN/stages/vibugen-oracle.def"
if [ -n "${VG_STATES+set}" ]; then
  sed -i "s#^\[Common\]\$#[Common]\nStates = $VG_STATES#" "$RUN/vibugen/config.ini"
fi
PIN="$( { echo "states ${VG_STATES-stock}"; cat "$HERE/config/release.sha256"; cd "$HERE" && find config driver/trace.lua -type f -print0 | sort -z | xargs -0 sha256sum; \
  cd "$REPO" && find chars/bola-v1.1 -type f -print0 | sort -z | xargs -0 sha256sum; } | sha256sum | cut -c1-16 )"

( cd "$HERE/driver" && go run ./replay -out "$OUT/$NAME.replay" "$INPUT" )
cp "$OUT/$NAME.replay" "$RUN/vibugen/"

cd "$RUN"
set +e
timeout 120 ./Ikemen_GO.exe -config vibugen/config.ini -windowed -nosound -nojoy \
  -p1 bola-v1.1/bola.def -p2 bola-v1.1/bola.def -s stages/vibugen-oracle.def \
  -vgreplay "vibugen/$NAME.replay" -vgtrace "vibugen/$NAME.trace" -vgpin "$PIN" "$@" > "$OUT/$NAME.stdout" 2> "$OUT/$NAME.stderr"
code=$?
[ "$code" = 124 ] && echo "IKEMEN GO did not exit within 120 s and was stopped" >&2
set -e
cp "vibugen/$NAME.trace" "$OUT/" 2>/dev/null || echo "no trace written" >&2
echo "IKEMEN GO exited with $code; $(grep -vc '^#' "$OUT/$NAME.trace" 2>/dev/null || echo 0) trace lines in $OUT/$NAME.trace"
