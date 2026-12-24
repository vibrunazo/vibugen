#!/usr/bin/env python3
"""Probe 63's expectation as data (p63-custom-states.md), written for vibugen before any run, and its comparison with a
trace of the headless build.

    p63-check.py <p63 or p63s> <headless trace>

A case has the tick T the attack starts on. The states of both characters are "state:first tick after T", with "/t" after
the state while it is one of the other character's (the E line's state owner). It prints what differs, then a count.
"""
import sys

# T by case, for each attacker
TICKS = {'A': dict(a=204, c=404, d=484, e=584, f=684, g=764, n=844), 'B': dict(a=304, c=924, d=1004, e=1104, f=1204, g=1284, n=1364)}
# (attacker, case): the attacker's states, then the other's. vgcusa is older than MUGEN 1.0: its hit pause is a tick shorter
STATES = {
    ('A', 'a'): ('310:0 1010:2 0:46', '1020/t:2 1024/t:25 0:33'),
    ('B', 'a'): ('310:0 1010:2 0:47', '1020/t:2 1024/t:25 0:33'),
    ('A', 'c'): ('320:0 0:43', '1030:2 0:23'),
    ('B', 'c'): ('320:0 0:44', '1030:2 0:23'),
    ('A', 'd'): ('330:0 0:43', '5000/t:2 5001/t:9 0/t:22 0:60'),
    ('B', 'd'): ('330:0 0:44', '5000/t:2 5001/t:9 0/t:22 0:60'),
    ('A', 'e'): ('340:0 1040:2 0:49', '1050/t:2 5000:16 5001:23 0:36'),
    ('B', 'e'): ('340:0 1040:2 0:47', '1050/t:2 0:63'),
    ('A', 'f'): ('350:0 1010:2 0:46', '5000:2 5001:9 0:22'),
    ('B', 'f'): ('350:0 1010:2 0:47', '5000:2 5001:9 0:22'),
    ('A', 'g'): ('360:0 0:43', '20:-5 120:1 150:2 ...'),
    ('B', 'g'): ('360:0 0:44', '20:-5 120:1 150:2 ...'),
    ('A', 'n'): ('370:0 1070:2 1082:9 0:25', '1080/t:2 1081/t:9 0:29'),
    ('B', 'n'): ('370:0 1070:2 1082:9 0:25', '1080/t:2 1081/t:9 0:28'),
}
# (attacker, case, tick after T): the thrown character's variables. 10 to 19 are its own state -2's, 20 to 29 the state's
READS = {
    ('A', 'a', 6): {9: 1010, 10: 1, 11: 12025, 12: 320, 13: 100, 14: 64, 15: 9325, 16: 9, 17: 1, 18: 250, 19: 0,
                    20: 1, 21: 12000, 22: 320, 23: 100, 24: 32, 25: 9300, 26: 9, 27: 1, 28: 250, 29: 0},
    ('B', 'a', 6): {9: 1010, 10: 0, 11: 24000, 12: 640, 13: 200, 14: 32, 15: 18600, 16: 6, 17: 2, 18: 500, 19: 0,
                    20: 0, 21: 24050, 22: 640, 23: 200, 24: 64, 25: 18650, 26: 6, 27: 2, 28: 500, 29: 0},
    ('A', 'a', 11): {10: 0, 20: 0, 19: -200, 29: -200}, ('B', 'a', 11): {10: 1, 20: 1, 19: -200, 29: -200},
    ('A', 'a', 15): {16: 12, 26: 12}, ('B', 'a', 15): {16: 3, 26: 3},  # an action of its own
    ('A', 'a', 19): {16: 9, 26: 9}, ('B', 'a', 19): {16: 3, 26: 3},  # 1022, which only vgcusa has
    ('A', 'a', 23): {16: 9, 26: 9}, ('B', 'a', 23): {16: 6, 26: 6},  # 1023, which only vgcusb has
    ('A', 'a', 27): {16: 12, 26: 12}, ('B', 'a', 27): {16: 3, 26: 3},  # the Statedef's anim: its own
    ('A', 'a', 36): {12: 640, 13: 200, 14: 64, 16: 12, 18: 500}, ('B', 'a', 36): {12: 320, 13: 100, 14: 32, 16: 3, 18: 250},
    ('A', 'c', 6): {21: 24050, 22: 640, 23: 200, 24: 64, 25: 17850, 26: 12, 27: 1, 28: 500, 11: 24050, 12: 640},
    ('B', 'c', 6): {21: 12000, 22: 320, 23: 100, 24: 32, 25: 8900, 26: 3, 27: 2, 28: 250, 11: 12000, 12: 320},
    ('A', 'd', 30): {12: 320, 13: 100, 14: 64, 16: 12}, ('B', 'd', 30): {12: 640, 13: 200, 14: 32, 16: 3},
    # a key pressed in the thrown character's own pause (added after the first runs): a tick longer, two for vgcusa
    ('A', 'n', 13): {10: 0, 20: 0}, ('A', 'n', 14): {10: 1, 20: 1}, ('A', 'n', 15): {10: 0, 20: 0},
    ('B', 'n', 12): {10: 0, 20: 0}, ('B', 'n', 13): {10: 1, 20: 1}, ('B', 'n', 14): {10: 1, 20: 1}, ('B', 'n', 15): {10: 0, 20: 0},
    ('A', 'e', 6): {16: 9, 26: 9}, ('A', 'e', 19): {12: 640, 13: 200, 16: 12}, ('B', 'e', 30): {12: 640, 16: 6, 26: 6},
}
# (attacker, case, tick after T): the attacker's variables 30 to 35, what it reads of its target
TARGET = {
    ('A', 'a', 6): {30: 1, 31: 1020, 32: 11, 33: 12025, 34: 320, 35: 100},
    ('B', 'a', 7): {30: 0, 31: 1020, 32: 11, 33: 24000, 34: 640, 35: 200},
    ('A', 'a', 11): {30: 0}, ('B', 'a', 11): {30: 1},
    ('A', 'a', 28): {31: 1024, 32: 11}, ('B', 'a', 28): {31: 1024, 32: 11},  # kept by the first TargetDrop
    ('A', 'a', 33): {32: 0}, ('B', 'a', 34): {32: 0},  # let go by the second
    ('A', 'f', 7): {30: 0, 34: 640, 35: 200}, ('B', 'f', 8): {30: 0, 34: 320, 35: 100},
    ('A', 'f', 11): {30: 0}, ('B', 'f', 11): {30: 0},
    ('A', 'f', 16): {30: 1}, ('B', 'f', 16): {30: 1},  # the key c, though neither calls it "swap"
}
# (attacker, tick after T of case a): the thrown character's place in the world, for the side it stands on. A W line has it
# in the character's units of that tick, the thrower's here (UNIT): the first run showed it, the checker had read the
# world's
PLACES = {('A', 24): (92.125, -28), ('A', 32): (92.125, 0), ('B', 24): (76.125, -14), ('B', 32): (76.125, 0)}
UNIT = {'A': 1.0, 'B': 0.5}
# 10 more than first written: the throw of n takes nothing. A hit's damage is taken on the next tick, and only in move type H
# (char.go 12056-12058); the thrown character is in an attack by then. The page had missed the rule
LIFE = {'A': 925, 'B': 905}
IDS = {'1': '56', '2': '57'}


def main():
    run, path = sys.argv[1:3]
    who = {'A': '1', 'B': '2'} if run == 'p63' else {'A': '2', 'B': '1'}
    e, w, tick = {}, {}, None
    for l in open(path, encoding='utf-8', errors='replace'):
        f = l.split()
        if f and f[0] == 'T':
            tick = int(f[1])
        elif f and f[0] == 'E' and f[4] in '12' and f[5] == '0':
            e.setdefault(tick, {})[f[4]] = (f[7] + ('' if f[6] == f[3] else '/t'), int(f[16]))
        elif f and f[0] == 'W':
            text = l[l.index(' vars {') + 7:].split('}')[0].replace(',', ' ')
            w.setdefault(tick, {})[f[1]] = (float(f[3]), float(f[5]), dict(tuple(map(int, x.split('='))) for x in text.split()))
    bad = checks = 0

    def check(name, want, got):
        nonlocal bad, checks
        checks += 1
        if want != got:
            bad += 1
            print(f'{name}: expected {want}, got {got}')
    for (at, case), both in STATES.items():
        t0 = TICKS[at][case]
        for p, want in ((at, both[0]), ('BA'['AB'.index(at)], both[1])):
            out, prev = [], None
            for t in range(t0 - 6, t0 + 66):
                s = e[t][who[p]][0]
                if s != prev and t > t0 - 6:
                    out.append(f'{s}:{t - t0}')
                prev = s
            if want.endswith(' ...'):
                want = want[:-4]
                out = out[:len(want.split())]
            check(f'{at} {case}, vgcus{p.lower()}', want, ' '.join(out))
    for table, thrown in ((READS, True), (TARGET, False)):
        for (at, case, dt), vs in table.items():
            p = 'BA'['AB'.index(at)] if thrown else at
            got = w[TICKS[at][case] + dt][IDS[who[p]]][2]
            for n, v in vs.items():
                check(f'{at} {case} T+{dt}, vgcus{p.lower()} var({n})', v, got.get(n, 0))
    # state -4 (added after the first runs): its Const240p equals the one state -2 reads, on every line of both
    lines = [(t, i, v[2]) for t, by in w.items() for i, v in by.items() if t is not None]
    apart = [(t, i) for t, i, v in lines if v.get(50, 0) != v.get(13, 0)]
    check('var(50) and var(13), W lines apart', [], apart[:5])
    check('var(50), its values', [100, 200], sorted({v[50] for t, i, v in lines if 50 in v}))
    for (at, dt), (x, y) in PLACES.items():
        p = 'BA'['AB'.index(at)]
        got = w[TICKS[at]['a'] + dt][IDS[who[p]]]
        check(f'{at} a T+{dt}, vgcus{p.lower()} place', (x if who[p] == '2' else -x, y), (round(got[0] * UNIT[at], 3), round(got[1] * UNIT[at], 3)))
    for p, v in LIFE.items():
        check(f'vgcus{p.lower()} life', v, e[max(e)][who[p]][1])
    print(f'{run}: {checks} checks, {bad} differ')
    return bad > 0


if __name__ == '__main__':
    sys.exit(main())
