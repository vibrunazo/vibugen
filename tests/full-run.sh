#!/usr/bin/env bash
# The full local run, for each report's final run (Milestone 1a step 4 on): every test with every input it can be
# given, under VG_REQUIRE=1, so a check that cannot run fails instead of skipping. Written for vibugen.
#
#   tests/full-run.sh <IKEMEN GO v1.0.0 release folder> <IKEMEN GO source at v1.0.0> <scratch folder>
#
# Needs Go on PATH, Python, Git Bash's tools, and GODOT_BIN, the Godot 4.8 engine, which runs only through the
# owner's kit (runtimes/godot/addons/godot_kit). The tests' temporary folders go in the scratch folder, so every Godot
# run names it, and the run fails if kit.py leftovers finds one still running at the end. In the scratch folder it
# makes:
#   the expression driver (oracle/exprs/build.sh), for TestExprsFourWay;
#   a fresh headless run of probe 12 (VG_P12_TRACE), for TestOpsStoredTrace;
#   probe 27's four stock runs (VG_ORACLE_RUN, VG_CONST_TRACES), for the cns package's oracle tests;
#   oracle/run.sh's screenshot pairing, with a stand-in engine (tests/run-sh-shots.sh);
#   fresh headless runs of probes 15 and 30, whose slices must equal the stored ones (and probe 30's read the expected
#   commands);
#   probe 34's two predictions, made again from IKEMEN GO's own matcher, which must equal the committed ones, and its
#   stored run checked against them;
# then runs the compiler's tests (the Godot backend's each in a process of its own, four at a time:
# runtimes/godot/harness/backend_tests.py; probes 32 and 33's golden images among them, which need a display and a GPU
# renderer), the harness's oracle tests (VG_IKEMEN_SRC), the harness's eight kinds of cases in three groups at once, the
# load of every runtime script in a project the editor never scanned, the kit's lint of the runtime, the example arena
# built from the tree and its smoke test (examples/godot-fighting-arena/smoke/smoke.sh), and the cut's
# reproduction, and checks that the trace binary is still the one every pin names. It may run on a tree with
# uncommitted changes in compiler/cns or tests/synthetic-fixtures, so as to run before the commit: the cut and the
# fixtures' writers must then leave those changes as they found them, and the last line says the tree held some.
set -euo pipefail
export CGO_ENABLED=0 GOEXPERIMENT=arenas VG_REQUIRE=1
REPO="$(cd "$(dirname "$0")/.." && pwd)"
REL="$(cd "$1" && pwd)"; SRC="$(cd "$2" && pwd)"; WORK="$(mkdir -p "$3" && cd "$3" && pwd)"
: "${GODOT_BIN:?GODOT_BIN must name the Godot 4.8 engine}"
win() { if command -v cygpath > /dev/null; then cygpath -w "$1"; else echo "$1"; fi; }
mkdir -p "$WORK/tmp"
export TMP="$(win "$WORK/tmp")" TEMP="$(win "$WORK/tmp")" TMPDIR="$WORK/tmp"
KIT=runtimes/godot/addons/godot_kit/kit.py
cd "$REPO"
step() { printf '\n== %s\n' "$*"; }
# what is uncommitted where the cut and the fixtures' writers write, each file with its contents' hash
uncommitted() {
  git status --porcelain --untracked-files=all compiler/cns tests/synthetic-fixtures | while read -r st path; do
    if [ -f "$path" ]; then echo "$st $path $(sha256sum < "$path" | cut -c1-16)"; else echo "$st $path"; fi
  done
}
before="$(uncommitted)"

step "the trace binary"
hash="$(sha256sum spikes/s2/headless/headless.exe | cut -c1-16)"
echo "spikes/s2/headless/headless.exe $hash"
[ "$hash" = a3ad19dfc11bc867 ] || { echo "not the binary the pins name (a3ad19dfc11bc867)" >&2; exit 1; }

step "the expression driver"
bash oracle/exprs/build.sh "$WORK/exprs"
export VG_EXPRS_DRIVER="$WORK/exprs/exprs.exe"

step "probe 12, headless"
rm -rf "$WORK/run12" "$WORK/out12"
VG_CHARS=tests/synthetic-fixtures/ops VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh "$REL" "$WORK/run12" oracle/probes/p12.input "$WORK/out12" \
  -p1 ops/ops.def -p2 ops/ops.def -vgvars "$(python tests/synthetic-fixtures/ops/rows.py vars)"
export VG_P12_TRACE="$WORK/out12/p12.trace"

step "probe 27, stock"
rm -rf "$WORK/run27" "$WORK/out27"
vars="$(tr -d '\n' < tests/synthetic-fixtures/vgconst/vgconst.vars)"
for r in "a vgconst/vgconst.def vgconst/vgconst-empty.def" "b vgconst/vgconst-empty640.def vgconst/vgconst-old.def" \
         "c vgconst/vgconst-bola.def vgconst/vgconst-empty.def" "d vgconst/vgconst-lang.def vgconst/vgconst-empty.def"; do
  set -- $r
  VG_CHARS=tests/synthetic-fixtures/vgconst bash oracle/run.sh "$REL" "$WORK/run27" "oracle/probes/p27$1.input" \
    "$WORK/out27" -p1 "$2" -p2 "$3" -vgvars "$vars"
done
export VG_ORACLE_RUN="$WORK/run27" VG_CONST_TRACES="$WORK/out27"

step "probe 30, headless: the stored slice and the expected commands"
rm -rf "$WORK/run30" "$WORK/out30"
VG_CHARS=tests/synthetic-fixtures/vgcmd VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh "$REL" "$WORK/run30" oracle/probes/p30.input "$WORK/out30" \
  -p1 vgcmd/vgcmd.def -p2 vgcmd/vgcmd.def -vgvars 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25
python oracle/probes/tev-slice.py "$WORK/out30/p30.trace" "$WORK/out30/p30-tev.trace" 139
cmp "$WORK/out30/p30-tev.trace" oracle/probes/traces/p30-tev.trace
python oracle/probes/p30-check.py "$WORK/out30/p30-tev.trace" | tail -1

step "oracle/run.sh's screenshot pairing (a stand-in engine)"
bash tests/run-sh-shots.sh "$REL" "$WORK/runsh"

step "probe 34: Bola's predictions made again, and its stored run checked"
# both prediction files from IKEMEN GO's own matcher (header lines aside), and the stored overlay against the one made
# with the run's facing; the run itself, with the overlay and without, is stock's and made by hand (p34-bola-commands.md),
# so here the stored trace stands for both and the T, E and V comparison is with itself
( cd runtimes/godot/harness/oracle && go build -o "$WORK/oracle.exe" . )
"$WORK/oracle.exe" -cmdprobe -all -preframes 2 chars/bola-v1.1/PROG/bola.cmd "$REL/data/common.cmd" \
  oracle/probes/p34.input | tail -n +2 | diff - <(tail -n +2 oracle/probes/p34-expected.txt)
"$WORK/oracle.exe" -cmdprobe -all -preframes 2 -facing oracle/probes/p34/p34.trace chars/bola-v1.1/PROG/bola.cmd \
  "$REL/data/common.cmd" oracle/probes/p34.input | tail -n +2 | diff - <(tail -n +2 oracle/probes/p34-expected-facing.txt)
python oracle/probes/p34-check.py oracle/probes/p34/p34.trace oracle/probes/p34/p34.cmds oracle/probes/p34/p34.trace

step "probe 15, headless: the stored slice"
rm -rf "$WORK/run15" "$WORK/out15"
VG_CHARS=tests/synthetic-fixtures/ord VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh "$REL" "$WORK/run15" oracle/probes/p15.input "$WORK/out15" \
  -p1 ord/ord.def -p2 ord/ord.def -vgvars 1,2,3,4,5,7,8,9,11,22,30,40,41,42,43,44,45,46,50,51,52,53,54,55,56,57,f1,f2,f3,f10,f11,f20,f21
python oracle/probes/tev-slice.py "$WORK/out15/p15.trace" "$WORK/out15/p15-tev.trace" 0
cmp "$WORK/out15/p15-tev.trace" oracle/probes/traces/p15-tev.trace

step "the compiler's tests"
others="$(cd compiler && go list ./... | grep -v '/backend-godot$')"
( cd compiler && go test -vet=off -count=1 -timeout 120m $others )
python -B runtimes/godot/harness/backend_tests.py "$WORK/backend" --jobs 4 # each of its tests, four at a time

step "the harness's oracle tests"
( cd runtimes/godot/harness/oracle && VG_IKEMEN_SRC="$SRC/src" go test -count=1 ./... )

step "the sweep's and the swap check's own tests, and every swap applies"
( cd runtimes/godot/harness && python -B -m unittest test_mutations )
python -B runtimes/godot/harness/swaps.py "$WORK/swaps" --list > "$WORK/swaps.txt"
head -1 "$WORK/swaps.txt"

step "the harness's cases"
cases() { for kind in "$@"; do bash runtimes/godot/harness/run.sh "$WORK/harness-$1" "$kind" || return 1; done; }
cases ops char cmd own > "$WORK/cases-ops.txt" 2>&1 & ops=$!
cases blend palfx math > "$WORK/cases-blend.txt" 2>&1 & blend=$!
cases cam > "$WORK/cases-cam.txt" 2>&1 & cam=$!
failed=
wait $ops || failed="$failed ops"
wait $blend || failed="$failed blend"
wait $cam || failed="$failed cam"
cat "$WORK/cases-ops.txt" "$WORK/cases-blend.txt" "$WORK/cases-cam.txt"
[ -z "$failed" ] || { echo "the cases failed in the group of:$failed" >&2; exit 1; }

step "the runtime in a project the editor never scanned"
bash runtimes/godot/harness/unscanned.sh "$WORK/unscanned"

step "the kit's lint of the runtime"
python "$KIT" lint --project runtimes/godot

step "the example arena, built, and its smoke test"
bash examples/godot-fighting-arena/build.sh
bash examples/godot-fighting-arena/smoke/smoke.sh

step "the cut"
bash compiler/cns/cut/cut.sh "$SRC" "$WORK/cut" | tail -3
if [ "$(uncommitted)" != "$before" ]; then
  diff <(echo "$before") <(uncommitted) || true
  echo "the cut or a fixture's writer changed files in the repository" >&2
  exit 1
fi

step "Godot processes left"
python "$KIT" leftovers --needle="$(win "$WORK")"

if [ -n "$before" ]; then
  step "done: every check ran, under VG_REQUIRE=1, on a tree with uncommitted changes in compiler/cns or" \
    "tests/synthetic-fixtures, which the cut and the fixtures' writers left as they were: $(echo "$before" | wc -l) files"
else
  step "done: every check ran, under VG_REQUIRE=1"
fi
