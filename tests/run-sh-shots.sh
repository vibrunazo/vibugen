#!/usr/bin/env bash
# A test of oracle/run.sh's screenshot pairing, written for vibugen: with a stand-in engine (oracle/driver/fakeengine)
# that saves every shot asked for, the run copies each as <name>-shot-<tick>.png; with one lost, the run fails and
# copies none, since the files pair with the ticks only in order (tick-spec.md section 7). And its VG_STCOMMON: the
# file named lands beside the character under the name the character's stcommon gives, and only when it is set.
#
#   tests/run-sh-shots.sh <IKEMEN GO v1.0.0 release folder> <scratch folder>
set -euo pipefail
REPO="$(cd "$(dirname "$0")/.." && pwd)"
REL="$(cd "$1" && pwd)"; WORK="$(mkdir -p "$2" && cd "$2" && pwd)"
( cd "$REPO/oracle/driver" && CGO_ENABLED=0 go build -o "$WORK/fake.exe" ./fakeengine )
run() { VG_ENGINE="$WORK/fake.exe" VG_SHOT=3,7,11 bash "$REPO/oracle/run.sh" "$REL" "$WORK/run" "$REPO/oracle/probes/p31a.input" "$1"; }
rm -rf "$WORK/all" "$WORK/lost"
run "$WORK/all" > /dev/null
for t in 3 7 11; do [ -f "$WORK/all/p31a-shot-$t.png" ] || { echo "FAIL: no shot for tick $t" >&2; exit 1; }; done
if VG_FAKE_LOSE=1 run "$WORK/lost" > /dev/null 2>&1; then echo "FAIL: a run that lost a shot passed" >&2; exit 1; fi
if ls "$WORK/lost"/*-shot-*.png > /dev/null 2>&1; then echo "FAIL: a run that lost a shot copied shots" >&2; exit 1; fi
echo "run.sh's shots: all three copied by tick; with one lost, the run fails and copies none"
# VG_STCOMMON: a file of the repository (any will do for the copy) beside Bola as its stcommon, common1.cns
VG_ENGINE="$WORK/fake.exe" VG_STCOMMON=tests/run-sh-shots.sh bash "$REPO/oracle/run.sh" "$REL" "$WORK/run" \
  "$REPO/oracle/probes/p31a.input" "$WORK/stc" > /dev/null
cmp -s "$WORK/run/chars/bola-v1.1/common1.cns" "$REPO/tests/run-sh-shots.sh" ||
  { echo "FAIL: VG_STCOMMON's file is not beside Bola as common1.cns" >&2; exit 1; }
VG_ENGINE="$WORK/fake.exe" bash "$REPO/oracle/run.sh" "$REL" "$WORK/run" "$REPO/oracle/probes/p31a.input" "$WORK/nostc" > /dev/null
[ ! -e "$WORK/run/chars/bola-v1.1/common1.cns" ] || { echo "FAIL: a run without VG_STCOMMON has a common1.cns" >&2; exit 1; }
echo "run.sh's VG_STCOMMON: the file beside Bola as common1.cns, and none without it"
