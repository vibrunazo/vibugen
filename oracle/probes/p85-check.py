#!/usr/bin/env python3
"""Probe 85's expectation as data (p85-one-of-two.md), written for vibugen before any run, and its comparison with a trace of the headless build.

    p85-check.py <headless trace>
"""
import re
import sys

ints, floats, life, n = {}, {}, {}, None
for l in open(sys.argv[1], encoding='utf-8', errors='replace'):
    f = l.split()
    if f and f[0] == 'T':
        n = int(f[1])
    elif f and f[0] == 'E':
        life[n, int(f[3])] = int(f[16])
    elif f and f[0] == 'W':
        ints[n, int(f[1])] = {int(k): int(x) for k, x in re.findall(r'(\d+)=(-?\d+)', l[l.index(' vars {'):l.index(' fvars {')])}
        floats[n, int(f[1])] = {int(k): float(x) for k, x in re.findall(r'(\d+)=(-?[\d.e+-]+)', l[l.index(' fvars {'):l.index('} sysvars')])}

done = bad = 0


def say(t, id, what, want, got):
    global done, bad
    done += 1
    if want != got:
        bad += 1
        print(f'tick {t}, {id}: {what} is {got}, expected {want}')


for id in (56, 57):
    a = b = c = 0
    x = y = 0.0
    for t in range(204, 224):
        odd = t % 2
        a += 7 if odd else 100
        b += a if odd else 3
        c += min(10 + (t - 174) * 5, 200)
        x += .5 if odd else 100.25
        y += x if odd else .25
        for v, want in ((1, a), (2, b), (3, c)):
            say(t, id, f'var({v})', want, ints[t, id].get(v, 0))
        for v, want in ((1, x), (2, y)):
            say(t, id, f'fvar({v})', want, floats[t, id].get(v, 0.))
    for t in range(235, 245):
        k = t - 234
        say(t, id, 'var(5), by its helper', 7 * ((k + 1) // 2) + 100 * (k // 2), ints[t, id].get(5, 0))
        say(t, id, 'fvar(5), by its helper', .5 * ((k + 1) // 2) + 100.25 * (k // 2), floats[t, id].get(5, 0.))
# the first attack ends short of player 2, the second reaches him: once 10
for t, want in ((262, 1000), (290, 1000), (318, 1000), (325, 990), (350, 990)):
    say(t, 57, 'life', want, life[t, 57])
    say(t, 56, 'life', 1000, life[t, 56])
print(f'{done} checks, {bad} differ')
