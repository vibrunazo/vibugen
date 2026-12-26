#!/usr/bin/env bash
# Builds the spike's project: the arena's build (../../examples/godot-fighting-arena), which compiles Bola with vibugen's common
# states, and what the level takes from it: Bola, the runtime, the drawing, the sparks and the sounds. Then the stand-in for plain
# bodies (stand_in/). Needs Go.
set -euo pipefail
cd "$(dirname "$0")"
arena=../../examples/godot-fighting-arena
bash "$arena/build.sh"
rm -rf chars vibugen_runtime arena effects
cp -r "$arena/chars" "$arena/vibugen_runtime" "$arena/effects" .
mkdir arena
cp "$arena"/arena/{view,sparks,sounds}.gd "$arena/arena/stage.json" arena/
cp "$arena/default_bus_layout.tres" .
CGO_ENABLED=0 GOEXPERIMENT=arenas GOFLAGS=-mod=mod go -C stand_in/build run .
echo "platformer: open $(pwd -W 2>/dev/null || pwd)/project.godot in Godot 4.8 and press F5"
