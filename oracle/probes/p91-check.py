#!/usr/bin/env python3
"""Probe 91's expectation as data (p91-who-is-left.md), written for vibugen before any run, and its comparison with a trace of the headless build.

    p91-check.py <headless trace>
"""
import re
import sys

at, n = {}, None
for l in open(sys.argv[1], encoding='utf-8', errors='replace'):
    f = l.split()
    if f and f[0] == 'T':
        n = int(f[1])
        at[n] = {}
    elif f and f[0] == 'E' and f[5] == '0':
        at[n]['abcd'[int(f[4]) - 1]] = dict(id=int(f[3]), state=int(f[7]), life=int(f[16]), power=int(f[17]))
    elif f and f[0] == 'W':
        for e in at[n].values():
            if e['id'] == int(f[1]):
                e['vars'] = {int(k): int(v) for k, v in re.findall(r'(\d+)=(-?\d+)', l[l.index(' vars {'):l.index(' fvars {')])}
done = bad = 0


def say(what, want, got):
    global done, bad
    done += 1
    if got != want:
        bad += 1
        print(f'{what} is {got}, expected {want}')


say("b's power at the start: its side's greatest maximum holds it, not its own 2500", 3500, at[1]['b']['power'])
say("d's life at the start", 1, at[1]['d']['life'])
for t in (165, 169, 175, 200, 250):
    dead = t > 170
    say(f"{t} d's life", 0 if dead else 1, at[t]['d']['life'])
    for c in 'ac':
        say(f'{t} {c} counts the dead enemy too', 2, at[t][c]['vars'].get(10))
    for c, mate in zip('abcd', 'cdab'):
        say(f"{t} {c}'s partner", at[t][mate]['id'], at[t][c]['vars'].get(17))
    say(f'{t} b knows whether its partner lives', 1 if dead else 12, at[t]['b']['vars'].get(33))
    say(f'{t} d knows its own does', 1 + 1 + 10 * 1000, at[t]['d']['vars'].get(33))
print(f'{done} checks, {bad} differ')
