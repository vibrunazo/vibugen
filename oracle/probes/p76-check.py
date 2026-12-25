"""Probe 76's check (p76-nearest.md), written for vibugen: what each read thrown away left for the read after the turn.

    python oracle/probes/p76-check.py <out>/p76.trace

P1's height shows each case on any trace; its variables, on a trace that writes them (the headless build's W lines), are compared too.
"""
import re
import sys

FIRST = 140  # the tick of the clock's 1
# var(10) and up: P2Life after the turn, 900 for P2 and 1000 for P4, and in the last case the id EnemyNear gives
READ = [900, 1000, 1000, 1000, 1000, 1000, 1000, 900, 900, 57]
THROWN = [0, 0, 0, 1, 1, 0, 0, 0, 0, 57]  # var(30) and up

heights, variables = {}, {}
for line in open(sys.argv[1], encoding="utf-8"):
    f = line.split()
    if f[0] == "E" and f[2] == "0":
        heights[int(f[1])] = (int(f[7]), float(f[11]))
        tick = int(f[1])
    elif f[0] == "W" and f[1] == "56":
        variables[tick] = {int(k): int(v) for k, v in re.findall(r"(\d+)[:=](-?\d+)", re.search(r" vars \{(.*?)\}", line)[1])}
bad = seen = 0
for case, want in enumerate(READ):
    tick = FIRST + 10 + 10 * case
    pairs = [("state", heights[tick][0], 1100), ("height", heights[tick][1], -(want - 900) / 10 if case < 9 else -10.0 * (want - 57))]
    if variables:
        pairs += [("var(%d)" % (10 + case), variables[tick].get(10 + case, 0), want), ("var(%d)" % (30 + case), variables[tick].get(30 + case, 0), THROWN[case])]
    for name, got, expected in pairs:
        seen += 1
        if got != expected:
            bad += 1
            print(f"case {case}, tick {tick}: {name} is {got}, expected {expected}")
print(f"{seen} values, {bad} not as expected")
sys.exit(bad != 0)
