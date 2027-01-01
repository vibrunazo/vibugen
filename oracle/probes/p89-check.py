#!/usr/bin/env python3
"""Probe 89's expectation as data (p89-small.md), written for vibugen before any run, and its comparison with a trace of the headless build.

    p89-check.py <headless trace> [x]     x: the two changed about, p89x
"""
import re
import sys

X = len(sys.argv) > 2
at, seed, events, n = {}, {}, {}, None
for l in open(sys.argv[1], encoding='utf-8', errors='replace'):
    f = l.split()
    if not f:
        continue
    if f[0] == 'T':
        n = int(f[1])
        at[n], events[n] = {}, []
    elif f[0] == 'G':
        seed[n] = int(f[1])
    elif f[0] == 'Z':
        events[n].append(l.strip()[2:])
    elif f[0] == 'E':
        at[n][int(f[3])] = dict(state=int(f[7]), x=float(f[10]), y=float(f[11]), vx=float(f[12]), vy=float(f[13]), facing=float(f[19]))
    elif f[0] == 'W':
        at[n][int(f[1])]['vars'] = {int(k): int(v) for k, v in re.findall(r'(\d+)=(-?\d+)', l[l.index(' vars {'):l.index(' fvars {')])}
done = bad = 0


def say(what, want, got, near=None):
    global done, bad
    done += 1
    if got != want if near is None else abs(got - want) > near:
        bad += 1
        print(f'{what} is {got}, expected {want}')


def var(t, i, v):
    return at[t][i]['vars'].get(v, 0)


def draws(a, b):
    """how many steps of the generator lie between two seeds"""
    for k in range(40):
        if a == b:
            return k
        a = (16807 * (a % 127773) - 2836 * (a // 127773))
        a += 2147483647 if a <= 0 else 0
    return -1


# A: how many explods of id 0, and of any
for k, want in {1: (0, 0), 2: (1, 1), 3: (2, 2), 4: (2, 2), 5: (2, 2), 6: (3, 3), 7: (4, 4), 8: (5, 5), 9: (5, 6), 12: (0, 1), 13: (0, 1), 14: (0, 0), 15: (0, 0)}.items():
    say(f'A {150 + k} the explods', want, (var(150 + k, 56, 10), var(150 + k, 56, 11)))
for k in range(1, 20):
    say(f'A {150 + k} what was drawn', {6: 2, 7: 1}.get(k, 0), draws(seed[149 + k], seed[150 + k]))
# B: what is asked of the sounds
S = 'snd 56 {} ch {} freqmul 1 vol {} low {} loop {} pan {} abs {}'
for k, want in {2: S.format('s5,0', 3, 100, 1, 0, 0, 0), 3: S.format('s5,0', -1, 109 if X else 100, 0, -1, 0, 0), 4: S.format('s5,0', -1, 60, 0, -1, 0, 0),
                5: S.format('s5,1', -1, 81, 0, 0, 0, 0), 6: S.format('f5,2', -1, 100, 0, 0, -40, 0), 7: S.format('s5,3', -1, 100, 0, 0, 25, 1), 8: S.format('s5,4', -1, 100, 0, 0, 0, 0),
                9: S.format('s5,5', -1, 80, 0, 0, 0, 0), 10: S.format('s5,6', 0, 100, 0, -1, 7, 0), 11: 'stop 56 3', 12: 'stop 56 -1', 13: 'stop 56 4', 14: 'pan 56 3 20 abs 0',
                15: 'pan 56 3 -15 abs 1', 16: 'pan 56 7 32 abs 0', 17: 'pan 56 2 0 abs 0', 18: None}.items():
    say(f'B {200 + k}', [want] if want else [], events[200 + k])
# C: whether player 2, 80 away, is in the guard distance
for k in range(1, 46):
    say(f'C {240 + k} in guard distance', int(k <= 6 or 11 <= k <= 14 or 23 <= k <= 30), var(240 + k, 57, 12))
# D: the contact forgotten at 14, what was hit not; the next hit counts again
for t in range(303, 345):
    k = var(t, 56, 17)
    hit, contact, hits, unique = (var(t, 56, v) for v in (13, 14, 15, 18))
    if k != 20:  # the tick of the second hit: before it or after
        say(f'D {t}, {k} the hit, the contact', (k < 14 or k > 20,) * 2, (hit > 0, contact > 0))
        say(f'D {t}, {k} the hits', (1 + int(k > 20),) * 2, (hits, unique))
# E and F: where player 1 is put, in his own units
units, his = (0.5, 1) if X else (1, 0.5)  # of player 1 and player 2
head, mid = ((-5, -90), (-5, -60)) if X else ((-10, -180), (-10, -120))  # player 2's, in player 2's units


def first(case, k):
    return next(t for t in range(case + 2, case + 75) if var(t, 56, 17) == k)


def put(case, k, scale, x, y, part=(0, 0)):
    t = first(case, k)
    p2, p1, was = at[t - 1][57], at[t][56], at[t - 1][56]
    say(f'{case} + {k} x', p2['x'] * scale + (x + part[0] * his / units) * p2['facing'], p1['x'], 1e-3)
    say(f'{case} + {k} y', was['y'] if y is None else p2['y'] * scale + y + part[1] * his / units, p1['y'], 1e-3)


put(360, 8, 1, 10, -5, head)
put(360, 14, 1, -12, 4, mid)
put(360, 20, 1, 15, None)
put(360, 30, 1, 0, 0)
put(360, 36, 1, 36, -36)
put(360, 38, 1, 0, None)
for k, moved in ((21, 2), (27, 0)):  # the target goes along for as long as it is held, 4 ticks
    t = first(360, k)
    say(f'E {k} player 2 goes along', moved, at[t][57]['x'] - at[t - 1][57]['x'], 1e-3)
    say(f'E {k} player 1 moves', 2, at[t][56]['x'] - at[t - 1][56]['x'], 1e-3)
t = first(360, 34)
say('E 34 nobody of that id', (at[t - 1][56]['x'], at[t - 1][56]['y']), (at[t][56]['x'], at[t][56]['y']))
say('F player 2 is in a state of his own', 505, at[first(450, 12)][57]['state'])
ratio = units / his
for k, vx, vy in ((11, 0, 0), (12, 3, 0), (15, 3, 0), (16, 3, -2), (20, 1.5, 0.5), (24, 1.5, 0.5), (28, 1.5, 0.5), (42, 0, 0)):
    p2 = at[first(450, k)][57]
    say(f'F {k} the velocity given', (vx * ratio, vy * ratio), (p2['vx'], p2['vy']))
put(450, 32, his / units, 10, -5, head)
put(450, 38, his / units, 10, -5, mid)
# G: a third value of 0 in a velset changes nothing
say('G the velocity', (1, -0.5), (at[521][56]['vx'], at[521][56]['vy']))
print(f'{done} checks, {bad} differ')
