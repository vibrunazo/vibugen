"""One run of probe 77: the trace with IKEMEN GO's own common states against the one with vibugen's, line by line, and
the second against the stored trace, where there is one. Written for vibugen.

    python oracle/probes/p77-compare.py <run> <work folder>
"""
import collections
import glob
import os
import sys

run, work = sys.argv[1:]


def lines(path):
    with open(path, encoding='utf-8') as f:
        return [line.rstrip('\n') for line in f if not line.startswith('#')]


own, ours = (lines(glob.glob(os.path.join(work, arm, run, '*.trace'))[0]) for arm in ('own', 'ours'))
# by position: a line more on one side shows as every line after it, so the two are cut into ticks first
ticks = [collections.defaultdict(list), collections.defaultdict(list)]
for side, trace in zip(ticks, (own, ours)):
    tick = None
    for line in trace:
        if line.startswith('T '):
            tick = int(line.split()[1])
        side[tick, line[:2]].append(line)
kinds, first = collections.Counter(), None
for key in sorted(set(ticks[0]) | set(ticks[1]), key=lambda k: (-1 if k[0] is None else k[0], k[1])):
    a, b = ticks[0][key], ticks[1][key]
    n = sum(x != y for x, y in zip(a, b)) + abs(len(a) - len(b))
    if n:
        kinds[key[1].strip()] += n
        first = first or (key[0], next((x, y) for x, y in zip(a + [''], b + ['']) if x != y))
stored = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'traces', run + '-tev.trace')
note = 'no stored trace'
if os.path.exists(stored):
    # a stored slice may hold fewer kinds of line, or fewer ticks: each of its lines must be the run's, in order. Its V
    # lines, the variables a run was asked to print, are left out: every variable is on the W lines.
    rest = iter(ours)
    same = all(any(line == x for x in rest) for line in lines(stored) if not line.startswith('V '))
    note = 'the stored trace is this run' if same else 'NOT the stored trace'
total = sum(kinds.values())
print(f'{run}: {total} of {len(own)} lines differ{" (" + ", ".join(f"{k} {n}" for k, n in sorted(kinds.items())) + ")" if total else ""}; {note}')
if first:
    print(f'  first on tick {first[0]}:\n    {first[1][0][:180]}\n    {first[1][1][:180]}')
sys.exit(1 if total or note.startswith('NOT') else 0)
