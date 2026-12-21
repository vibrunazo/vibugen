#!/usr/bin/env bash
# Builds the arena: compiles chars/bola-v1.1 with vibugen's common states into this Godot project (build/main.go),
# with the runtime, the stage's numbers and what the build left out (arena/left_out.txt). Needs Go.
set -euo pipefail
cd "$(dirname "$0")"
export CGO_ENABLED=0 GOEXPERIMENT=arenas GOFLAGS=-mod=mod
go -C build run .
