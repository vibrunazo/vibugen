#!/usr/bin/env bash
# The arena's smoke test through the owner's kit: build.sh first, then the kit's import (the textures need it) and
# smoke/smoke.gd, smoke/display.gd (the on-screen display), smoke/sounds.gd (what plays, and what cuts what), smoke/effects.gd
# (afterimages, flashes, the shake, the projectiles) and smoke/attacks.gd (every attack a key can reach, against each of player 2's guards) under the scratch runner with
# --strict, so a script error fails each. Needs GODOT_BIN (Godot 4.8).
set -euo pipefail
cd "$(dirname "$0")/.."
KIT=../../runtimes/godot/addons/godot_kit/kit.py
# another session's Godot runs (timing runs) must not overlap this one: wait up to two minutes for none. The kit gives each of its runs --path; a game that somebody
# leaves running, a server say, has none and is not waited for
for i in $(seq 120); do
    python "$KIT" leftovers --needle=--path >/dev/null && break
    [ "$i" = 120 ] && { python "$KIT" leftovers --needle=--path; exit 1; }
    sleep 1
done
python "$KIT" import --project . --config godot_kit.toml
python "$KIT" scratch smoke/smoke.gd --project . --config godot_kit.toml --strict --timeout 60
python "$KIT" scratch smoke/display.gd --project . --config godot_kit.toml --strict --timeout 120
python "$KIT" scratch smoke/sounds.gd --project . --config godot_kit.toml --strict --timeout 60
python "$KIT" scratch smoke/effects.gd --project . --config godot_kit.toml --strict --timeout 60
python "$KIT" scratch smoke/attacks.gd --project . --config godot_kit.toml --strict --timeout 120
