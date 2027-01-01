#!/usr/bin/env python3
"""Probe 86's expectation as data (p86-one-of-two-again.md), written for vibugen before any run, and its comparison with a trace of the headless build.

    p86-check.py <headless trace>
"""
import re
import sys

ints, floats, n = {}, {}, None
for l in open(sys.argv[1], encoding='utf-8', errors='replace'):
    f = l.split()
    if f and f[0] == 'T':
        n = int(f[1])
    elif f and f[0] == 'W':
        ints[n, int(f[1])] = {int(k): int(x) for k, x in re.findall(r'(\d+)=(-?\d+)', l[l.index(' vars {'):l.index(' fvars {')])}
        floats[n, int(f[1])] = {int(k): float(x) for k, x in re.findall(r'(\d+)=(-?[\d.e+-]+)', l[l.index(' fvars {'):l.index('} sysvars')])}

# what each tick of the state adds to (2, -3) or multiplies it with: on an odd tick, on an even one
add = {1: (.5, -1.5), 2: (.25, .75), 3: (1, -4), 4: (5, 3), 5: (6, 1.25), 6: (-7, -2.5)}
mul = {7: (.5, 1.5), 8: (.25, .75), 9: (3, -2), 10: (5, 4)}
want_f = {t: 2 + x for t, (x, y) in add.items()} | {t: 2 * x for t, (x, y) in mul.items()}
want_f |= {20 + t: -3 + y for t, (x, y) in add.items()} | {20 + t: -3 * y for t, (x, y) in mul.items()}
want_i = {}
for t in range(4):
    c1, c2 = t % 2 == 1, t & 2 > 0
    want_i[10 + t] = want_i[22 + t] = (10 if c1 else 20) if c2 else 30
    want_i[14 + t] = 30 if c2 else (10 if c1 else 20)
    want_i[18 + t] = 7 if (c2 if c1 else t == 0) else 8
    want_i[26 + t] = (6 if c1 else -7) if c2 else 40
    want_i[30 + t] = 7 if c1 else -14
    want_i[34 + t] = 50 - (1 if c1 else 2) * 3 + (100 if c2 else 200)
    want_f[11 + t] = (.5 if c1 else .25) if c2 else 2.5

done = bad = 0
for id in (56, 57):
    for name, want, got in (('var', want_i, ints[n, id]), ('fvar', want_f, floats[n, id])):
        for v, x in sorted(want.items()):
            done += 1
            if got.get(v, 0) != x:
                bad += 1
                print(f'{id}: {name}({v}) is {got.get(v, 0)}, expected {x}')
print(f'{done} checks, {bad} differ')
