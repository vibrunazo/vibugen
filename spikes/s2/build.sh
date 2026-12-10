#!/usr/bin/env bash
# Spike S2: cuts a headless IKEMEN GO out of its source, built with no C compiler.
#   build.sh <ikemen-go-src at v1.0.0> <scratch dir>
# The result is built in spikes/s2/headless/ (not kept in git): headless.exe runs from a copy of the release folder
# the way the release's Ikemen_GO.exe does, with no window, GPU or audio device.
set -euo pipefail
export CGO_ENABLED=0 GOEXPERIMENT=arenas GOFLAGS=-mod=mod
command -v go >/dev/null || { echo "go is not on PATH" >&2; exit 1; }
HERE="$(cd "$(dirname "$0")" && pwd)"
SRC="$(cd "$1" && pwd)"; WORK="$2"
OUT="$HERE/headless"
# Every function in these files returns zero values: the window, input devices, audio output, video, XM music and
# the desktop dialogs. The renderer is replaced whole by driver/s2_null.go.
NOOPFILES='^(system_sdl|input_sdl|audio_sdl|video_ffmpeg|sound_xm|util_desktop)\.go$'
# And these: 3D model animation, rollback netplay's sessions, and opening a music file (the draw IKEMEN GO makes
# when a stage's music starts is in Music.tryPlay, which stays).
NOOP='^(calculateAnimationData|RollbackSession\.InitP1|RollbackSession\.InitP2|RollbackSession\.InitSyncTest|Bgm\.Open)$'
rm -rf "$WORK" && mkdir -p "$WORK"
cp "$SRC/go.mod" "$SRC/go.sum" "$WORK/"
cp -r "$SRC/src" "$WORK/src"
# GOOS picks the platform (windows by default); the other platforms' util files go
export GOOS="${GOOS:-windows}"
( cd "$WORK/src" && rm -f render_gles32.go font_gles32.go util_android.go util_raw.go && for u in darwin linux windows; do
    [ "$u" = "$GOOS" ] || rm -f "util_$u.go"; done )
python "$HERE/patch.py" "$WORK/src"
cp "$HERE"/driver/*.go "$WORK/src/"
( cd "$HERE/shake" && GOOS= go build -o "$WORK/shake.exe" . )
rm -rf "$OUT" && mkdir -p "$OUT"
# Lua reads and sets the settings of these files by reflection, so their struct fields stay even when Go never reads them.
"$WORK/shake.exe" -dir "$WORK/src" -out "$OUT" -roots main -noopfiles "$NOOPFILES" -noop "$NOOP" \
  -keepfilefields '^(config|motif|storyboard|fightscreen)\.go$' \
  -ext Error,String,Read,Write,Close,Seek,Len,Less,Swap,MarshalJSON,UnmarshalJSON,Stream,Err,Position > "$WORK/shake.log"
tail -3 "$WORK/shake.log"
cp "$SRC/LICENCE.txt" "$OUT/LICENCE-IKEMEN-GO.txt"
cp -r "$SRC/src/resources" "$OUT/" # what the source embeds (go:embed)
cp "$SRC/go.mod" "$SRC/go.sum" "$OUT/"
sed -i 's#^module .*#module vibugen/spikes/s2/headless#' "$OUT/go.mod"
# SDL stays only as a few type and key names (input_sdl.go, system_sdl.go): a stand-in package declares them
printf '\nreplace github.com/veandco/go-sdl2 => ../fake/go-sdl2\n' >> "$OUT/go.mod"
( cd "$HERE/shake" && GOOS= go run golang.org/x/tools/cmd/goimports -w "$OUT" ) 2>&1 | head -5
cd "$OUT"
go mod tidy 2>&1 | grep -v '^go: \(finding\|found\|downloading\)' | head -10 || true
BIN=headless; [ "$GOOS" = windows ] && BIN=headless.exe
go build -trimpath -buildvcs=false -o "$BIN" . 2>&1 | head -${ERRS:-40}
ls -la "$BIN" 2>/dev/null || echo "BUILD FAILED"
