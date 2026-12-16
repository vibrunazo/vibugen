#!/usr/bin/env bash
# Builds the expression driver (vg_exprs.go) as a second program over the headless cut: a copy of spikes/s2/headless/
# with the driver added behind the vgexprs build tag. The trace binary, spikes/s2/headless/headless.exe, is read and
# hashed, never rebuilt: its hash is in every pin.
#   build.sh <scratch dir>        (writes <scratch dir>/exprs.exe)
set -euo pipefail
export CGO_ENABLED=0 GOEXPERIMENT=arenas GOFLAGS=-mod=mod
command -v go >/dev/null || { echo "go is not on PATH" >&2; exit 1; }
HERE="$(cd "$(dirname "$0")" && pwd)"
CUT="$HERE/../../spikes/s2/headless"
[ -f "$CUT/headless.exe" ] || { echo "no headless cut: run spikes/s2/build.sh first" >&2; exit 1; }
WORK="$(mkdir -p "$1" && cd "$1" && pwd)"
before="$(sha256sum "$CUT/headless.exe" | cut -c1-16)"
rm -rf "$WORK/cut" && mkdir -p "$WORK/cut"
# the cut's sources and what they embed; headless.exe stays where it is
( cd "$CUT" && cp -r ./*.go go.mod go.sum resources "$WORK/cut/" )
# the cut's go.mod points its SDL stand-in at ../fake/go-sdl2 (a path Go reads: pwd -W where Git Bash has it)
FAKE="$(cd "$HERE/../../spikes/s2/fake/go-sdl2" && (pwd -W 2>/dev/null || pwd))"
sed -i "s#=> ../fake/go-sdl2#=> $FAKE#" "$WORK/cut/go.mod"
cp "$HERE/vg_exprs.go" "$HERE/vg_hitdef.go" "$WORK/cut/"
( cd "$WORK/cut" && go build -tags vgexprs -trimpath -buildvcs=false -o "$WORK/exprs.exe" . )
after="$(sha256sum "$CUT/headless.exe" | cut -c1-16)"
echo "headless.exe $before before, $after after; built $WORK/exprs.exe"
[ "$before" = "$after" ] || { echo "headless.exe changed" >&2; exit 1; }
