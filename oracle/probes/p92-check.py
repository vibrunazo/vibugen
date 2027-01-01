#!/usr/bin/env python3
"""Probe 92's expectation as data (p92-blow-at-a-shot.md), written for vibugen before any run, and its comparison with a trace.

    p92-check.py <headless trace> [x]     x: the two changed about, p92x
"""
import re
import sys

at, n = {}, None
for l in open(sys.argv[1], encoding='utf-8', errors='replace'):
    f = l.split()
    if f and f[0] == 'T':
        n = int(f[1])
        at[n] = {}
    elif f and f[0] == 'E':
        at[n][int(f[3])] = dict(player=int(f[4]), helper=int(f[5]), state=int(f[7]))
    elif f and f[0] == 'W':
        at[n][int(f[1])]['vars'] = {int(k): int(v) for k, v in re.findall(r'(\d+)=(-?\d+)', l[l.index(' vars {'):l.index(' fvars {')])}
done = bad = 0


def say(what, ok, got):
    global done, bad
    done += 1
    if not ok:
        bad += 1
        print(f'{what}: got {got}')


def one(t, player):
    return next(e for e in at[t].values() if e['player'] == player and e['helper'] == 0)


def first(start, test, until=76):
    return next((k for k in range(until) if test(start + k)), None)


# by case: its first tick, the state player 1 is in, the ticks the shot may be cancelled on (None: it never is), those player 1 may be hit on, those player 2 may be hit on
CASES = {'A a blow with P': (150, 400, (16, 18), None, None),
         'B a shot with no box to meet': (230, 400, None, (33, 36), None),
         'C with p1stateno': (310, 401, (16, 18), None, None),
         'D a shot that meets the blow and the body at once': (390, 400, (6, 8), None, None),
         'E a blow without P': (470, 402, None, (33, 36), None),
         'F P for its own side only': (550, 403, None, (33, 36), None),
         'G a shot of three hits, then the other player': (630, 404, (16, 18), None, (29, 33)),
         'H the same with hitonce': (710, 405, (16, 18), None, None),
         "I a helper at his player's own shot": (790, 406, None, None, None),
         'J a blow that is over, its box still out': (870, 407, None, (33, 36), None)}
for name, (start, state, cancel, hit1, hit2) in CASES.items():
    var = lambda t, p, v: one(t, p).get('vars', {}).get(v, 0)
    gone = first(start + 2, lambda t: var(t, 2, 11) in (0, 1))
    gone = gone if gone is None else gone + 2
    say(f'{name}: cancelled', gone is None if cancel is None else gone is not None and cancel[0] <= gone <= cancel[1], gone)
    for p, want in ((1, hit1), (2, hit2)):
        k = first(start, lambda t: 5000 <= one(t, p)['state'] < 5300)
        say(f'{name}: player {p} hit', k is None if want is None else k is not None and want[0] <= k <= want[1], k)
    if cancel:
        say(f'{name}: the shot is gone the tick after', var(start + gone + 1, 2, 10) == 0, var(start + gone + 1, 2, 10))
        say(f'{name}: no contact of the blow yet', var(start + gone + 1, 1, 14) == 0, var(start + gone + 1, 1, 14))
        say(f'{name}: nor of the shot', var(start + gone + 1, 2, 12) == -1, var(start + gone + 1, 2, 12))
    if state == 401:
        k = first(start, lambda t: one(t, 1)['state'] == 420)
        say(f'{name}: player 1 is in 420', k is not None and abs(k - gone) <= 1, k)
        say(f'{name}: and has no control', var(start + k + 1, 1, 16) == 0 and var(start + k - 2, 1, 16) == 1, 0)
    if state == 406:
        k = first(start + 2, lambda t: var(t, 1, 11) in (0, 1))
        say(f"{name}: player 1's shot is cancelled", k is not None and 3 <= k <= 6, k)
print(f'{done} checks, {bad} differ')
