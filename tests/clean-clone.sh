#!/usr/bin/env bash
# The checks a clean clone of this repository can run by itself: without the IKEMEN GO release, its source, or any
# character but the committed ones (Bola and the synthetic fixtures). What a build server runs; tests/full-run.sh is
# the whole, and holds what is left out here.
#
#   tests/clean-clone.sh <scratch folder> [<jobs>]
#
# Needs Go on PATH, Python, bash and GODOT_BIN, the Godot 4.8 engine (tests/get-godot.sh), which runs only through the
# owner's kit (runtimes/godot/addons/godot_kit). No display and no GPU. <jobs> tests run at a time: as many as the
# machine has processors, at most six. It runs:
#   the compiler's tests, but for the two that read an IKEMEN GO run folder;
#   the Godot backend's (runtimes/godot/harness/backend_tests.py): the stored traces of IKEMEN GO, Bola's and the
#   fixtures', each against the three forms of the generated character, tick for tick;
#   the differential harness's eleven kinds of cases: IKEMEN GO's own functions, built here, against the runtime's, and
#   Go's math package against Godot's (math), where another machine's sin or cos would show;
#   the harness's tools' own tests, the runtime in a project the editor never scanned, and the kit's lint.
# Everything is under VG_REQUIRE=1: a check that cannot run fails. What this set does not run is left out by name, in
# LEFT_OUT below, and printed with its reason; a name no test has fails the run. Exit 0 only when every other check
# passes. It runs on Linux too, by hand: no result from there is part of any gate.
set -euo pipefail
export CGO_ENABLED=0 GOEXPERIMENT=arenas VG_REQUIRE=1
REPO="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mkdir -p "$1" && cd "$1" && pwd)"
cores="$(python -c 'import os; print(min(6, os.cpu_count() or 1))')"
JOBS="${2:-$cores}"
: "${GODOT_BIN:?GODOT_BIN must name the Godot 4.8 engine}"
win() { if command -v cygpath > /dev/null; then cygpath -w "$1"; else echo "$1"; fi; }
mkdir -p "$WORK/tmp"
export TMP="$(win "$WORK/tmp")" TEMP="$(win "$WORK/tmp")" TMPDIR="$WORK/tmp"
KIT=runtimes/godot/addons/godot_kit/kit.py
cd "$REPO"
step() { printf '\n== %s\n' "$*"; }

# <package> <test> <why>
LEFT_OUT=(
  "cns TestConstantsAgainstOracle reads probe 27's run folder, which IKEMEN GO makes"
  "cns TestDriverLayeringAgainstOracle reads an IKEMEN GO run folder"
  "backend-godot TestExprsFourWay needs the expression driver, built from IKEMEN GO's source"
  "backend-godot TestHitDefStorage needs the expression driver, built from IKEMEN GO's source"
  "backend-godot TestOpsStoredTrace needs a fresh run of IKEMEN GO"
  "backend-godot TestBakeBenchmarkChars reads characters that are not in this repository"
  "backend-godot TestGoldenImage draws: it needs a display and a GPU"
  "backend-godot TestTurnedImage draws: it needs a display and a GPU"
  "backend-godot TestHalt exports a game: it needs Godot's export templates"
)
step "left out by name, held by tests/full-run.sh"
printf '%s\n' "${LEFT_OUT[@]}"
without() { printf '%s\n' "${LEFT_OUT[@]}" | awk -v p="$1" '$1 == p { print $2 }' | paste -sd "$2" -; }

step "the compiler's tests"
( cd compiler
  listed="$(go test -vet=off -list . ./cns)"
  for t in $(without cns ' '); do
    grep -qx "$t" <<< "$listed" || { echo "no such test to leave out: $t" >&2; exit 1; }
  done
  go test -vet=off -count=1 -timeout 60m -skip "^($(without cns '|'))\$" \
    $(go list ./... | grep -v '/backend-godot$') )
python -B runtimes/godot/harness/backend_tests.py "$WORK/backend" --jobs "$JOBS" --without "$(without backend-godot ,)"

step "the sweep's, the swap check's and the runner's own tests"
( cd runtimes/godot/harness && python -B -m unittest test_mutations )

step "the harness's cases"
cases() { for kind in "$@"; do bash runtimes/godot/harness/run.sh "$WORK/harness-$1" "$kind" || return 1; done; }
groups=(ops "char cmd" own turns drawn shots "blend palfx math" cam) failed=
for ((i = 0; i < ${#groups[@]}; i += JOBS)); do # as many groups at once as tests
  pids=()
  for g in "${groups[@]:i:JOBS}"; do cases $g > "$WORK/cases-${g%% *}.txt" 2>&1 & pids+=($!); done
  for j in "${!pids[@]}"; do wait "${pids[$j]}" || failed="$failed ${groups[i + j]%% *}"; done
done
for g in "${groups[@]}"; do cat "$WORK/cases-${g%% *}.txt"; done
[ -z "$failed" ] || { echo "the cases failed in the group of:$failed" >&2; exit 1; }

step "the runtime in a project the editor never scanned"
bash runtimes/godot/harness/unscanned.sh "$WORK/unscanned"

step "the kit's lint of the runtime"
python "$KIT" lint --project runtimes/godot

step "Godot processes left"
python "$KIT" leftovers --needle="$(win "$WORK")"

step "done: every check of the clean clone's set ran, under VG_REQUIRE=1; ${#LEFT_OUT[@]} left out by name, above"
