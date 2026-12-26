#!/usr/bin/env bash
# Probe 77 (oracle/probes/p77-common-set.md): every run that holds vibugen's common states against IKEMEN GO's own, each on
# the headless build with IKEMEN GO's own common states and with common/vibugen-common.cns, and every line of the two
# compared. Written for vibugen.
#
#   oracle/probes/p77-run.sh <release> <headless.exe> <work folder> [<run> ...]
#
# Prints for each run the lines of each kind that differ, and whether the run with vibugen's file is still the stored
# trace. Exit 1 when any line differs. Four runs at a time (VG_JOBS).
set -euo pipefail
cd "$(dirname "$0")/../.."
rel="$(cd "$1" && pwd)"; exe="$(cd "$(dirname "$2")" && pwd)/$(basename "$2")"; work="$(mkdir -p "$3" && cd "$3" && pwd)"; shift 3
runs() { # <run> <the character folder> <P1> <P2> [<flags>]
  echo "p42 vgcommon vgcommon vgcommon"
  echo "p42-640 vgcommon vgcommon640 vgcommon640"
  echo "p57a vggh vggh vggh"
  echo "p57b vggh vggh vggh51"
  for r in a b c d e f g h; do echo "p58$r vgfall vgfall vgfall"; done
  for r in e f h; do echo "p58${r}09 vgfall vgfall09 vgfall09"; done
  for r in a b r r2 c d e f g o h i j k l m n p; do echo "p58i$r vgfalli vgfalli vgfalli"; done
  echo "p58ib09 vgfalli vgfalli09 vgfalli09"
  echo "p58imik vgfalli vgfalliik vgfalliik"
  echo "p58iq vgfalli vgfallq vgfallq"
  for r in p62 p62c p62k p62l p62g; do echo "$r vgguard vgguard vgguard -s chars/vgguard/stage.def"; done
  echo "p62o vgguard vgguard09 vgguard09 -s chars/vgguard/stage.def"
  echo "p62w vgguard vgguard vgguard640 -s chars/vgguard/stage.def"
}
one() { # <run> <folder> <P1> <P2> [<flags>]
  local run="$1" folder="$2" p1="$3" p2="$4" input arm common; shift 4
  input="oracle/probes/${run%-640}.input"
  for arm in own ours; do
    common=""; [ $arm = own ] || common=common/vibugen-common.cns
    VG_ENGINE="$exe" VG_CHARS="tests/synthetic-fixtures/$folder" VG_STCOMMON="$common" bash oracle/run.sh "$rel" \
      "$work/run/$run-$arm" "$input" "$work/$arm/$run" -p1 "$folder/$p1.def" -p2 "$folder/$p2.def" "$@" \
      > "$work/$run-$arm.log" 2>&1 < /dev/null || { echo "$run $arm: IKEMEN GO's run failed, see $work/$run-$arm.log"; return 1; }
    rm -rf "${work:?}/run/$run-$arm"
  done
  python oracle/probes/p77-compare.py "$run" "$work"
}
export -f one; export rel exe work
if [ $# -gt 0 ]; then
  list="$(runs | awk -v want=" $* " 'index(want, " " $1 " ")')"
else
  list="$(runs)"
fi
failed=0
xargs -P "${VG_JOBS:-4}" -I{} bash -c 'one $1' _ {} <<< "$list" | tee "$work/p77.txt" || failed=1
echo "$(wc -l <<< "$list") runs, $(grep -c ': 0 of [0-9]* lines differ' "$work/p77.txt" || true) with no line different"
exit $failed
