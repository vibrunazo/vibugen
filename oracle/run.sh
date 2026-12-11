#!/usr/bin/env bash
# Runs one match on stock IKEMEN GO v1.0.0 under the pinned configuration, driven by a replay vibugen writes.
#
#   oracle/run.sh <IKEMEN GO release folder> <run folder> <script.input> <out folder> [IKEMEN GO flags...]
#
# The release folder is only read. Every file oracle/config/release.sha256 lists must match it; what the list leaves out
# (the roster, the screenpack's own files, the stages, the videos; oracle/README.md) is free to change. The run folder
# gets:
#   a copy of it, without its save/ and chars/ (IKEMEN GO's own data files included, checked by hash like the rest);
#   Bola, from this repository;
#   oracle/config/ and the tracer, in vibugen/;
#   vibugen's stage, as stages/vibugen-oracle.def.
# A hash of all of that (the pin) goes into the trace's header, as '# pin <hash>'. The match is a command-line quick match, Bola
# against Bola on vibugen's stage by default, both human slots, palettes 1 and 2. The palettes are given because
# main.lua assigns them by walking the command-line flags with pairs(), in no fixed order, so the same character on
# both sides could get palette 1 or 2 at random (spike S2). Extra flags go to IKEMEN GO and can replace -p1,
# -p2 or -s. Writes <name>.replay, <name>.trace and <name>.stderr to the out folder.
# IKEMEN GO rewrites the config file it is given with every setting, so it is always given the run folder's copy.
# VG_CHARS, when set, names more character folders of this repository (space-separated, relative to its root) to
# copy into chars/ (the synthetic fixtures); their files go into the pin hash.
# VG_ENGINE, when set, is another IKEMEN GO executable to run in the release's place (spike S2's headless build); the
# pin hash then includes its SHA-256.
# VG_STATES, when set (even to nothing), replaces the pinned [Common] States list for this run (probes 6 and 9);
# the pin hash then includes it.
# VG_SOUND, when set, runs with sound on (no -nosound), for the freqmul audio test (probe 21) with the headless build's
# -vgaudio. Without it IKEMEN GO's -nosound is given: main.lua sets the master volume to 0 and Char.playSound returns
# before a character's sound reaches the mixer (the headless observer still sees each PlaySnd: its hook comes first).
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
cp -r "$REPO/chars/bola-v1.1" "$RUN/chars/"
for c in ${VG_CHARS:-}; do cp -r "$REPO/$c" "$RUN/chars/"; done
cp "$HERE"/config/*.* "$HERE/driver/trace.lua" "$RUN/vibugen/"
cp "$HERE/config/stage/oracle.def" "$RUN/stages/vibugen-oracle.def"
if [ -n "${VG_STATES+set}" ]; then
  sed -i "s#^States = .*#States = $VG_STATES#" "$RUN/vibugen/config.ini"
fi
ENGINE=./Ikemen_GO.exe
if [ -n "${VG_ENGINE:-}" ]; then
  cp "$VG_ENGINE" "$RUN/vg-engine.exe"
  ENGINE=./vg-engine.exe
fi
PIN="$( { echo "states ${VG_STATES-stock}"; echo "engine $(sha256sum "$RUN/$ENGINE" | cut -c1-64)"; cat "$HERE/config/release.sha256"; cd "$HERE" && find config driver/trace.lua -type f -print0 | sort -z | xargs -0 sha256sum; \
  cd "$REPO" && find chars/bola-v1.1 ${VG_CHARS:-} -type f -print0 | sort -z | xargs -0 sha256sum; } | sha256sum | cut -c1-16 )"

# the replay tool reports the seed it wrote: the trace's header carries it (-vgseed)
WROTE="$( cd "$HERE/driver" && go run ./replay -out "$OUT/$NAME.replay" "$INPUT" )"
echo "$WROTE"
SEED="$(echo "$WROTE" | sed -n 's/.*: seed \(-\{0,1\}[0-9][0-9]*\), .*/\1/p')"
[ -n "$SEED" ] || { echo "the replay tool did not report a seed" >&2; exit 1; }
cp "$OUT/$NAME.replay" "$RUN/vibugen/"

cd "$RUN"
set +e
NOSOUND=-nosound
[ -n "${VG_SOUND:-}" ] && NOSOUND=
timeout 120 "$ENGINE" -config vibugen/config.ini -windowed $NOSOUND -nojoy \
  -p1 bola-v1.1/bola.def -p2 bola-v1.1/bola.def -p1.color 1 -p2.color 2 -s stages/vibugen-oracle.def \
  -vgreplay "vibugen/$NAME.replay" -vgtrace "vibugen/$NAME.trace" -vgpin "$PIN" -vgseed "$SEED" "$@" > "$OUT/$NAME.stdout" 2> "$OUT/$NAME.stderr"
code=$?
[ "$code" = 124 ] && echo "IKEMEN GO did not exit within 120 s and was stopped" >&2
set -e
cp "vibugen/$NAME.trace" "$OUT/" 2>/dev/null || echo "no trace written" >&2
echo "IKEMEN GO exited with $code; $(grep -vc '^#' "$OUT/$NAME.trace" 2>/dev/null || echo 0) trace lines in $OUT/$NAME.trace"
