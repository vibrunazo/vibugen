#!/usr/bin/env bash
# Probe 73's matches on IKEMEN GO's headless build (oracle/probes/p73-kfm.md), written for vibugen: kfm against kfm and against kfm720, each on
# either side, with vibugen's common states, through the scenarios p73-gen.py writes and the generated fights of fight-gen.py. Nothing it writes may be committed.
#
#   oracle/probes/p73-run.sh <release> <headless.exe> <the folder that holds kfm and kfm720> <work folder> [<run> ...]
#
# It leaves <work>/<pair>/<run>.trace and .replay, and <work>/p73.runs, for TestKfmMatches (VG_KFM, VG_KFM_RUNS), and says which cases did not go
# through the states they should have.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"; repo="$(cd "$here/../.." && pwd)"
rel="$(cd "$1" && pwd)"; exe="$(cd "$(dirname "$2")" && pwd)/$(basename "$2")"; chars="$(cd "$3" && pwd)"; work="$(mkdir -p "$4" && cd "$4" && pwd)"; shift 4
cd "$repo"
python oracle/probes/p73-gen.py "$work"
for f in "$work"/p73?.input; do cmp "$f" "oracle/probes/$(basename "$f")"; done
power="-p1.power 3000 -p2.power 3000" life="-p1.life 300 -p2.life 300" # the generated fights, by seed; the start life holds for the first round
printf '%s\n' "p73s1|||" "p73s2|$power|power=3000,3000|" "p73s3|$life|life=300,300|" "p73s4|$power $life|power=3000,3000 life=300,300|" >> "$work/p73.runs"
up="$(realpath --relative-to="$repo" "$chars")"
pair() { # <pair> <P1> <P2>
  local name flags
  while IFS='|' read -r name flags _; do
    [ $# -le 3 ] || [[ " ${*:4} " == *" $name "* ]] || continue
    mkdir -p "$work/$1"
    case "$name" in
      p73s*) python oracle/probes/fight-gen.py "$chars/$2/$2.cmd" "$chars/$3/$3.cmd" "${name#p73s}" 4000 "$work/$1/$name.input" 200 > /dev/null; in="$work/$1/$name.input" ;;
      *) in="$work/$name.input" ;;
    esac
    VG_ENGINE="$exe" VG_STCOMMON=common/vibugen-common.cns VG_CHARS="$up/kfm $up/kfm720" bash oracle/run.sh "$rel" "$work/run-$1" "$in" "$work/$1" -p1 "$2" -p2 "$3" $flags \
      > "$work/$1/$name.log" 2>&1 < /dev/null || { echo "$1 $name: IKEMEN GO's run failed, see $work/$1/$name.log" >&2; exit 1; }
    if [ -f "$work/$name.cases" ]; then
      python oracle/probes/p73-check.py "$work/$name.cases" "$work/$1/$name.trace" | sed "s/^/$1 $name: /" || true
    fi
  done < "$work/p73.runs"
}
pair kk kfm kfm "$@" & pair k7 kfm kfm720 "$@" & pair 7k kfm720 kfm "$@" &
wait
