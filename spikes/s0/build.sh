#!/usr/bin/env bash
# Rebuilds the cut-down program from a pristine copy of IKEMEN GO's source.
#   build.sh <ikemen-go-src> <work dir>
# The work dir is scratch. The result is written to spikes/s0/dump/ and built there.
set -euo pipefail
export PATH="/c/Program Files/Go/bin:$PATH" CGO_ENABLED=0 GOEXPERIMENT=arenas GOFLAGS=-mod=mod
HERE="$(cd "$(dirname "$0")" && pwd)"
SRC="$1"; WORK="$2"
STUB="${STUB:-}"
rm -rf "$WORK" && mkdir -p "$WORK"
cp "$SRC/go.mod" "$SRC/go.sum" "$WORK/"
cp -r "$SRC/src" "$WORK/src"
# files that only exist for a window, a GPU, an audio device or another OS
( cd "$WORK/src" && rm -f main.go render_gl33.go render_gles32.go render_vk.go font_gl33.go font_gles32.go font_vk.go \
    audio_sdl.go input_sdl.go system_sdl.go video_ffmpeg.go sound_xm.go util_android.go util_darwin.go util_linux.go util_raw.go )
( cd "$HERE/gen" && go run . "$SRC/src/bytecode.go" "$HERE/driver/s0_optable.go" "$SRC/src/compiler.go" "$SRC/src/compiler_functions.go" | head -1 )
python "$HERE/patch.py" "$WORK/src"
cp "$HERE"/driver/*.go "$WORK/src/"
( cd "$HERE/shake" && go build -o "$WORK/shake.exe" . )
rm -rf "$HERE/dump" && mkdir -p "$HERE/dump"
"$WORK/shake.exe" -dir "$WORK/src" -out "$HERE/dump" -roots main -stub "$STUB" -keepfields "${KEEP:-}" | tee "$WORK/shake.log" | tail -${TAIL:-12}
cp "$SRC/LICENCE.txt" "$HERE/dump/LICENCE-IKEMEN-GO.txt"
cd "$HERE/dump"
cat > go.mod <<MOD
module vibugen/spikes/s0/dump

go 1.20

// the versions IKEMEN GO v1.0.0 pins
require (
	github.com/gopxl/beep/v2 v2.1.1-0.20240921133731-defe79638e99
	golang.org/x/text v0.20.0
)
MOD
( cd "$HERE/shake" && go run golang.org/x/tools/cmd/goimports -w "$HERE/dump" ) 2>&1 | head -5
go mod tidy 2>&1 | grep -v '^go: \(finding\|found\|downloading\)' | head -10 || true
go build -o s0dump.exe . 2>&1 | head -${ERRS:-40}
ls -la s0dump.exe 2>/dev/null || echo "BUILD FAILED"
