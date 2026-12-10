#!/usr/bin/env bash
# Cuts IKEMEN GO's character compiler and asset readers out of the engine into compiler/cns.
#
#   cut.sh <ikemen-go-src at the pinned tag> <scratch dir>
#
# Needs Go on PATH and Python 3. The scratch dir is deleted and rebuilt. What it does:
#   1. copies IKEMEN GO's src/ and drops the files that only exist for a window, GPU, audio device or other OS;
#   2. writes compiler/cns/vg_optable.go from IKEMEN GO's interpreter and compiler (gen/);
#   3. applies patch.py;
#   4. renames IKEMEN GO's package main to package cns, adds vibugen's own files (compiler/cns/vg_*.go) and cuts the
#      package down to what their exported functions reach: the package's API (shake/);
#   5. replaces IKEMEN GO's files in compiler/cns with the cut ones, and builds the program (compiler/cmd/vibugen).
# vibugen's vg_*.go files are the source of truth and are never overwritten; step 4 only reads them.
set -euo pipefail
export CGO_ENABLED=0 GOEXPERIMENT=arenas GOFLAGS=-mod=mod
command -v go >/dev/null || { echo "go is not on PATH" >&2; exit 1; }
HERE="$(cd "$(dirname "$0")" && pwd)"
CNS="$(cd "$HERE/.." && pwd)"
SRC="$(cd "$1" && pwd)"; WORK="$2"
# Function bodies cut to their signature: the engine's controller and interpreter code, which the
# compiler declares but never calls.
STUB='\.Run$|\.run$|\.run_[A-Za-z0-9]+$'
# Structs that keep every field even when nothing in the cut reads it: the decoder must see all of a
# compiled state, and a command keeps its compile-time settings.
KEEP='^(StateBlock|StateBytecode|Command|CommandStep|CommandStepKey|CommandList|AnimFrame|vg[A-Za-z]*)$'

rm -rf "$WORK" && mkdir -p "$WORK/out"
cp "$SRC/go.mod" "$SRC/go.sum" "$WORK/"
cp -r "$SRC/src" "$WORK/src"
( cd "$WORK/src" && rm -f main.go render_gl33.go render_gles32.go render_vk.go font_gl33.go font_gles32.go font_vk.go \
    audio_sdl.go input_sdl.go system_sdl.go video_ffmpeg.go sound_xm.go util_android.go util_darwin.go util_linux.go util_raw.go )

( cd "$HERE/gen" && go run . -src "$SRC/src" -optable "$CNS/vg_optable.go" | head -1 )
gofmt -w "$CNS/vg_optable.go"
python "$HERE/patch.py" "$WORK/src"
# compiler/cns is a library: IKEMEN GO's files join vibugen's package
sed -i 's/^package main$/package cns/' "$WORK"/src/*.go
for f in "$CNS"/vg_*.go; do
  case "$f" in *_test.go) ;; *) cp "$f" "$WORK/src/" ;; esac
done

( cd "$HERE/shake" && go build -o "$WORK/shake.exe" . )
# -ext: methods kept on every reachable type because they are called through an interface (sort, io, json).
"$WORK/shake.exe" -dir "$WORK/src" -out "$WORK/out" -exported '^vg_.*\.go$' -stub "$STUB" -keepfields "$KEEP" \
  -ext Error,String,Read,Write,Close,Seek,Len,Less,Swap,MarshalJSON,UnmarshalJSON > "$WORK/shake.log"
tail -3 "$WORK/shake.log"

# vibugen's own files must come out of the cut unchanged: a difference means dead code in them
for f in "$WORK"/out/vg_*.go; do
  cmp -s "$f" "$CNS/$(basename "$f")" || echo "note: the cut changed $(basename "$f"): vibugen code the package's API does not reach" >&2
done

# replace the previous cut: every .go file in compiler/cns that is not vibugen's own
find "$CNS" -maxdepth 1 -name '*.go' ! -name 'vg_*' -delete
for f in "$WORK"/out/*.go; do
  case "$(basename "$f")" in vg_*) ;; *) cp "$f" "$CNS/" ;; esac
done
# IKEMEN GO ships its licence with CRLF; the repository keeps text under compiler/ as LF
tr -d '\r' < "$SRC/LICENCE.txt" > "$CNS/LICENCE-IKEMEN-GO.txt"
# IKEMEN GO's built-in configuration, which the driver layers a configuration over as the engine does (vg_driver.go)
tr -d '\r' < "$SRC/src/resources/defaultConfig.ini" > "$CNS/defaultConfig.ini"

# shake leaves imports that the cut no longer uses. On Windows another program (a file scanner or a sync client) can
# hold a file the cut has just written, and goimports cannot rewrite it; the step is idempotent, so it is tried again.
for try in 1 2 3 4 5; do
  ( cd "$HERE/shake" && find "$CNS" -maxdepth 1 -name '*.go' ! -name 'vg_*' -exec go run golang.org/x/tools/cmd/goimports -w {} + ) && break
  [ "$try" = 5 ] && { echo "goimports failed 5 times" >&2; exit 1; }
  echo "goimports could not write a file (held by another program?): trying again ($try of 5 failed)"
  sleep 3
done
cd "$CNS/.."
go mod tidy 2>&1 | grep -v '^go: \(finding\|found\|downloading\)' || true
go build -o "$WORK/vibugen.exe" ./cmd/vibugen && echo "built $WORK/vibugen.exe"
