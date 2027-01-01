#!/usr/bin/env python3
"""Probe 88's expectation as data (p88-teams.md), written for vibugen, and its comparison with a trace of the headless build. Written before any
run, and corrected after the first in the four places the page names.

    p88-check.py <headless trace> teams | turns | ai
"""
import re
import sys

MODE = sys.argv[2]
at, n = {}, None
for l in open(sys.argv[1], encoding='utf-8', errors='replace'):
    f = l.split()
    if f and f[0] == 'T':
        n = int(f[1])
        at[n] = {}
    elif f and f[0] == 'E':
        at[n][int(f[3])] = dict(player=int(f[4]), helper=int(f[5]), state=int(f[7]), facing=float(f[19]))
    elif f and f[0] == 'W':
        e = at[n][int(f[1])]
        e['x'], e['y'] = float(f[3]), float(f[5])
        for name, kind in (('vars', int), ('fvars', float)):
            m = re.search(r' ' + name + r' \{([^}]*)\}', l)
            e[name] = {int(k): kind(v) for k, v in (p.split('=') for p in m.group(1).split(',') if p)}
NAME = {'teams': 'abcd', 'turns': 'ab', 'ai': 'ac'}[MODE]  # by player
OWN = {  # power, liedown.time, velocity.runjump.back.x, velocity.run.fwd.y, movement.airjump.height, units of its screen over 320
    'a': (3000, 10, -2.5, 0.75, 35, 1), 'b': (2500, 20, -5.5, -1.25, 70, 2), 'c': (1000, 30, -2.125, 0.5, 33, 1), 'd': (4000, 40, -6, -2, 77, 2)}
BIT = {'a': 1, 'b': 2, 'c': 4, 'd': 8, None: 0}
SIDE = {c: NAME.index(c) % 2 for c in NAME}
done = bad = 0


def say(what, want, got, near=0):
    global done, bad
    done += 1
    if got is None or abs(want - got) > near:
        bad += 1
        if bad < 40:
            print(f'{what} is {got}, expected {want}')


def of(t, player, state=None):
    for i, e in at[t].items():
        if e['player'] == player and (e['helper'] == 0 if state is None else e['state'] == state):
            return i, e
    return None, None


def near(t, i, to):
    """where who reads this finds another: everybody acts in the order of their ids here, so one that acts before has moved already"""
    return at[t if to < i else t - 1][to]


ids = {c: of(160, NAME.index(c) + 1)[0] for c in NAME}
if MODE == 'ai':  # 2.9 and 5.7: made whole numbers; 0 for a helper of a character of MUGEN 1.0 or later, its player's for one of the time before
    for t in range(170, 200):
        for c, own, other, helper in (('a', 2, 5, 0), ('c', 5, 2, 5)):
            e = at[t][ids[c]]
            say(f'{t} {c} ailevel', own, e['vars'].get(26, 0))
            say(f'{t} {c} enemy, ailevel', other, e['vars'].get(27, 0))
            say(f"{t} {c}'s helper's ailevel", helper, of(t, NAME.index(c) + 1, 600)[1]['vars'].get(26, 0))
    print(f'{done} checks, {bad} differ')
    sys.exit()
for c in NAME:
    foes = [o for o in NAME if SIDE[o] != SIDE[c]]  # in the players' order
    power = {o: max(OWN[p][0] for p in NAME if SIDE[p] == SIDE[o]) for o in NAME}  # a side shares its power, and the greatest maximum
    mate = next((o for o in NAME if o != c and SIDE[o] == SIDE[c]), None)
    second = foes[1] if len(foes) > 1 else None
    mode = {'teams': [2, 2], 'turns': [1, 4]}[MODE]
    mine = OWN[c]
    want = {10: len(foes), 11: BIT[c], 13: BIT[mate], 15: mode[SIDE[c]], 16: mode[1 - SIDE[c]], 17: ids[mate] if mate else 0, 18: 0,
            19: 0 if mate is None else 1 if mate == 'c' else 2, 20: 1 if mate == 'c' else 2, 21: power[c], 22: power[mate] if mate else 0, 23: power[foes[0]], 24: mine[0],
            25: 1000 * OWN[foes[0]][1] + mine[1], 26: 0, 27: 0,
            28: int(mode[SIDE[c]] != 2) + 2 * int(mate != 'c') + 8 * int(c != 'a')}
    fwant = {0: mine[2], 1: mine[3], 2: mine[4], 3: 25.125 * mine[5], 4: OWN[foes[0]][2] * mine[5] / OWN[foes[0]][5], 5: OWN[mate][4] * mine[5] / OWN[mate][5] if mate else 0}
    for t in (160, 180, 215):
        for state in (None, 600, 610):
            i, e = of(t, NAME.index(c) + 1, state)
            if e is None:
                if t != 215:
                    say(f'{t} {c} {state} exists', 1, 0)
                continue
            x = near(t, i, ids[c])['x'] / mine[5] if state is None else at[t - 1][i]['x'] / mine[5]
            far = sorted((abs(near(t, i, ids[o])['x'] / OWN[o][5] - x), o) for o in foes)  # the nearest first
            if len(far) == 1 or far[1][0] - far[0][0] > 3:  # too near each other to say, else
                second = far[1][1] if len(far) > 1 else None
                want |= {12: BIT[far[0][1]], 14: BIT[second]}
                want[28] = want[28] & ~4 | 4 * int(second != 'd')
            for v, x in want.items():
                say(f'{t} {c} {state} var({v})', x, e['vars'].get(v, 0))
            for v, x in fwant.items():
                say(f'{t} {c} {state} fvar({v})', x, e['fvars'].get(v, 0), 1e-4)
# the distances: along the facing, from where the one who asks stood when the last tick ended to where the other is by then; whole numbers, towards 0, for the one of the time before MUGEN 1.0; a held one's
# from where its holder has it
for c in NAME:
    p, whole = NAME.index(c) + 1, c == 'c'
    made = next(t for t in sorted(at) if of(t, p, 610)[0])
    for t in range(152, 240):
        root, player = at[t][ids[c]], at[t][ids[c]]
        say(f'{t} {c} both of a player', 11, player['vars'].get(29))  # undefined is undefined: both are read as 0
        for state in (600, 610):
            (i, e), (_, was) = of(t, p, state), of(t - 1, p, state)
            if e is None or was is None:
                continue
            pi, parent = (ids[c], root) if state == 600 else of(t, p, 600) if of(t, p, 600)[0] else of(t - 1, p, 600)
            if parent and not of(t, p, 600)[0]:  # the tick it goes: it is still found, and has made that tick's step
                before = of(t - 2, p, 600)[1]
                parent = parent | {k: 2 * parent[k] - before[k] for k in 'xy'}
            gone = state == 610 and parent is None
            say(f'{t} {c} {state} both', 11, e['vars'].get(29))
            held = state == 610 and made + 20 <= t < made + 35
            if held and at[t][pi]['facing'] != parent['facing'] or state == 610 and t in (made + 20, made + 35, made + 36):
                continue
            x, y = (parent['x'] + parent['facing'] * 5 * OWN[c][5], parent['y'] - 7 * OWN[c][5]) if held else (was['x'], was['y'])
            for v, (to, axis) in {10: (root, 'x'), 11: (root, 'y'), 12: (parent, 'x'), 13: (parent, 'y')}.items():
                if v > 11 and gone:
                    say(f'{t} {c} {state} fvar({v})', 0, e['fvars'].get(v, 0))
                    continue
                d = e['facing'] * (to['x'] - x) if axis == 'x' else to['y'] - y
                if whole and abs(d - round(d)) < 1e-3 and d != 0:
                    continue  # too near a whole number to say which way it goes
                say(f'{t} {c} {state} fvar({v})', int(d) if whole else d, e['fvars'].get(v, 0), 1e-3)
    # what an enemy reads of the first enemy's helper is in his own units
    foe = next(o for o in NAME if SIDE[o] != SIDE[c])
    for t in range(153, 205):
        (i, e), (_, was) = of(t, NAME.index(foe) + 1, 600), of(t - 1, NAME.index(foe) + 1, 600)
        if e and was and e['facing'] == was['facing'] and at[t - 1][ids[c]]['vars'].get(31):
            root, scale = near(t, ids[c], ids[foe]), OWN[c][5] / OWN[foe][5]
            say(f"{t} {c} reads {foe}'s helper's rootdist x", e['facing'] * (root['x'] - was['x']) * scale, at[t][ids[c]]['fvars'].get(14, 0), 1e-3)
            say(f"{t} {c} reads {foe}'s helper's parentdist y", (root['y'] - was['y']) * scale, at[t][ids[c]]['fvars'].get(15, 0), 1e-3)
print(f'{done} checks, {bad} differ')
