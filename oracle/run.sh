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
# VG_STCOMMON, when set, names a common-states file of this repository (vibugen's own, under common/): it is copied
# into each character folder of the run under the name the character's .def gives as stcommon, and IKEMEN GO, which
# looks for that file beside the character first, loads it in place of its own common states. The pin hash then
# includes its SHA-256. Nothing is added to the repository's character folders: the copy is the run's.
# VG_ENGINE, when set, is another IKEMEN GO executable to run in the release's place (spike S2's headless build); the
# pin hash then includes its SHA-256.
# VG_STATES, when set (even to nothing), replaces the pinned [Common] States list for this run (probes 6 and 9);
# the pin hash then includes it.
# VG_SHOT, when set to ticks (i,j,...), adds the screenshot hook (driver/shot.lua) to this run's copy of the
# configuration: IKEMEN GO saves the frame after each of those ticks, copied to the out folder as
# <name>-shot-<tick>.png, and the run fails if any is lost. On a busy machine a picture can be of a tick well before its own (probe 72). The pin hash then includes VG_SHOT and the hook's SHA-256. The hook reads nothing of the
# match and calls only screenshot() (oracle/probes/p31-calibration.md checks that the trace's lines are the same).
# VG_CMDS, when set to a file of command names (one per line), adds the command overlay (driver/cmds.lua) to this
# run's copy of the configuration: each tick it writes which of those names read true for each player through Lua's
# command(), the same Char.command the trigger asks, to <name>.cmds in the out folder. The pin hash then includes the
# names file's and the overlay's SHA-256. The overlay only reads (oracle/probes/p34-bola-commands.md checks that the
# trace's lines are the same).
# VG_SPR, when set, adds the drawing-order overlay (driver/spr.lua) in the same way: each tick it writes each character's sprPriority()
# to <name>.spr in the out folder. The pin hash then includes the overlay's SHA-256.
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
if [ -n "${VG_STCOMMON:-}" ]; then
  [ -f "$REPO/$VG_STCOMMON" ] || { echo "VG_STCOMMON: no file $VG_STCOMMON in the repository" >&2; exit 1; }
  for def in "$RUN"/chars/*/*.def; do
    name="$(grep -i -m1 '^[[:space:]]*stcommon[[:space:]]*=' "$def" | tr -d '\r' |
      sed 's/^[^=]*=[[:space:]]*//; s/[[:space:]]*;.*$//; s/[[:space:]]*$//')" || true
    [ -n "$name" ] && cp "$REPO/$VG_STCOMMON" "$(dirname "$def")/$name"
  done
fi
cp "$HERE"/config/*.* "$HERE/driver/trace.lua" "$RUN/vibugen/"
cp "$HERE/config/stage/oracle.def" "$RUN/stages/vibugen-oracle.def"
if [ -n "${VG_STATES+set}" ]; then
  sed -i "s#^States = .*#States = $VG_STATES#" "$RUN/vibugen/config.ini"
fi
SHOT=""
SHOTFLAGS=()
rm -f "$RUN"/*[0-9][0-9][0-9].png
if [ -n "${VG_SHOT:-}" ]; then
  cp "$HERE/driver/shot.lua" "$RUN/vibugen/"
  sed -i "s#^dofile('vibugen/trace.lua')#dofile('vibugen/trace.lua')\ndofile('vibugen/shot.lua')#" "$RUN/vibugen/entry.lua"
  sed -i "s#^Lua1 = vgTrace()#Lua1 = vgTrace()\nLua2 = vgShot()#" "$RUN/vibugen/config.ini"
  grep -q "^dofile('vibugen/shot.lua')" "$RUN/vibugen/entry.lua" && grep -q '^Lua2 = vgShot()' "$RUN/vibugen/config.ini" \
    || { echo "the screenshot hook could not be added" >&2; exit 1; }
  SHOT="shot $VG_SHOT $(sha256sum "$HERE/driver/shot.lua" | cut -c1-64)"
  SHOTFLAGS=(-vgshot "$VG_SHOT")
fi
CMDS=""
CMDSFLAGS=()
SPR=""
if [ -n "${VG_CMDS:-}" ]; then
  cp "$HERE/driver/cmds.lua" "$RUN/vibugen/"
  cp "$VG_CMDS" "$RUN/vibugen/cmdnames.txt"
  sed -i "s#^dofile('vibugen/trace.lua')#dofile('vibugen/trace.lua')\ndofile('vibugen/cmds.lua')#" "$RUN/vibugen/entry.lua"
  sed -i "s#^Lua1 = vgTrace()#Lua1 = vgTrace()\nLua3 = vgCmds()#" "$RUN/vibugen/config.ini"
  grep -q "^dofile('vibugen/cmds.lua')" "$RUN/vibugen/entry.lua" && grep -q '^Lua3 = vgCmds()' "$RUN/vibugen/config.ini" \
    || { echo "the command overlay could not be added" >&2; exit 1; }
  CMDS="cmds $(sha256sum "$VG_CMDS" | cut -c1-64) $(sha256sum "$HERE/driver/cmds.lua" | cut -c1-64)"
  CMDSFLAGS=(-vgcmds vibugen/cmdnames.txt)
fi
ENGINE=./Ikemen_GO.exe
if [ -n "${VG_ENGINE:-}" ]; then
  cp "$VG_ENGINE" "$RUN/vg-engine.exe"
  ENGINE=./vg-engine.exe
fi
if [ -n "${VG_SPR:-}" ]; then
  cp "$HERE/driver/spr.lua" "$RUN/vibugen/"
  sed -i "s#^dofile('vibugen/trace.lua')#dofile('vibugen/trace.lua')\ndofile('vibugen/spr.lua')#" "$RUN/vibugen/entry.lua"
  sed -i "s#^Lua1 = vgTrace()#Lua1 = vgTrace()\nLua4 = vgSpr()#" "$RUN/vibugen/config.ini"
  grep -q "^dofile('vibugen/spr.lua')" "$RUN/vibugen/entry.lua" && grep -q '^Lua4 = vgSpr()' "$RUN/vibugen/config.ini" \
    || { echo "the drawing-order overlay could not be added" >&2; exit 1; }
  SPR="spr $(sha256sum "$HERE/driver/spr.lua" | cut -c1-64)"
fi
PIN="$( { echo "states ${VG_STATES-stock}"; [ -z "${VG_STCOMMON:-}" ] || echo "stcommon $(sha256sum "$REPO/$VG_STCOMMON" | cut -c1-64)"; [ -z "$SHOT" ] || echo "$SHOT"; [ -z "$CMDS" ] || echo "$CMDS"; [ -z "$SPR" ] || echo "$SPR"; echo "engine $(sha256sum "$RUN/$ENGINE" | cut -c1-64)"; cat "$HERE/config/release.sha256"; cd "$HERE" && find config driver/trace.lua -type f -print0 | sort -z | xargs -0 sha256sum; \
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
  -vgreplay "vibugen/$NAME.replay" -vgtrace "vibugen/$NAME.trace" -vgpin "$PIN" -vgseed "$SEED" "${SHOTFLAGS[@]}" "${CMDSFLAGS[@]}" "$@" \
  > "$OUT/$NAME.stdout" 2> "$OUT/$NAME.stderr"
code=$?
[ "$code" = 124 ] && echo "IKEMEN GO did not exit within 120 s and was stopped" >&2
set -e
cp "vibugen/$NAME.trace" "$OUT/" 2>/dev/null || echo "no trace written" >&2
if [ -n "$SPR" ]; then
  cp "vibugen/$NAME.trace.spr" "$OUT/$NAME.spr" 2>/dev/null || { echo "the drawing-order overlay wrote nothing" >&2; exit 1; }
fi
if [ -n "$CMDS" ]; then
  cp "vibugen/$NAME.trace.cmds" "$OUT/$NAME.cmds" 2>/dev/null || { echo "the command overlay wrote nothing" >&2; exit 1; }
fi
if [ -n "$SHOT" ]; then
  shots=( $(ls ./*[0-9][0-9][0-9].png 2>/dev/null | sort) )
  ticks=( $(echo "$VG_SHOT" | tr ',' '\n' | sort -n) )
  # the files are numbered in the order taken, so they pair with the sorted ticks only if none was lost: IKEMEN GO
  # can lose a shot asked for on the frame after another (probe 31), so ticks are best a few apart
  if [ "${#shots[@]}" != "${#ticks[@]}" ]; then
    echo "screenshots: ${#shots[@]} for ${#ticks[@]} ticks, so which shows which is not known; none copied" >&2
    exit 1
  fi
  for k in "${!shots[@]}"; do cp "${shots[$k]}" "$OUT/$NAME-shot-${ticks[$k]}.png"; done
fi
echo "IKEMEN GO exited with $code; $(grep -vc '^#' "$OUT/$NAME.trace" 2>/dev/null || echo 0) trace lines in $OUT/$NAME.trace"
