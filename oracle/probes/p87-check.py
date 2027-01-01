#!/usr/bin/env python3
"""Probe 87's expectation as data (p87-nothing-and-no-cost.md), written for vibugen before any run, and its comparison with a trace of the headless build.

    p87-check.py <headless trace>
"""
import re
import sys

ints, life, state, n = {}, {}, {}, None
for l in open(sys.argv[1], encoding='utf-8', errors='replace'):
    f = l.split()
    if f and f[0] == 'T':
        n = int(f[1])
    elif f and f[0] == 'E':
        life[n, int(f[3])], state[n, int(f[3])] = int(f[16]), int(f[7])
    elif f and f[0] == 'W':
        ints[n, int(f[1])] = {int(k): int(x) for k, x in re.findall(r'(\d+)=(-?\d+)', l[l.index(' vars {'):l.index(' fvars {')])}

done = bad = 0


def say(what, want, got):
    global done, bad
    done += 1
    if want != got:
        bad += 1
        print(f'{what} is {got}, expected {want}')


for id in (56, 57):
    for v, want in {1: 1, 2: 0, 3: 0, 4: 0, 5: 2, 6: 0}.items():
        say(f'{id}: var({v})', want, ints[151, id].get(v, 0))
# each blow that lands: player 1's state then, and what player 2 has left
lands = [(state[t, 56], life[t, 57]) for t in range(200, n + 1) if life[t, 57] != life[t - 1, 57]]
say('what lands', [(600, 970), (601, 939), (601, 907), (602, 874)], lands)
say('the last blow comes to be tried', True, any(state[t, 56] == 603 for t in range(200, n + 1)))
print(f'{done} checks, {bad} differ')
