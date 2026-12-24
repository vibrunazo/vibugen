#!/usr/bin/env python3
"""Probe 64's expectation as data (p64-thrown.md), written for vibugen before any run, and its comparison with a trace of
the headless build.

    p64-check.py <p64, p64s or p64k> <headless trace>

The states are "state:first tick after T", with "/t" after the state while it is one of the other character's. It prints what
differs, then a count.
"""
import sys

T = dict(a=204, b=304, c=404, d=504, e=604)
# case: the attacker, its states, the other's. c and its (c, 22), (c, 23) were first written a tick later, 0:22: a hit by an
# IKEMEN GO character lasts a tick less than a MUGEN character's (char.go 11180-11182), which the page had missed
STATES = dict(a=('A', '310:0 1010:2 0:47', '1020/t:2 0:33'), b=('B', '310:0 1010:2 0:46', '1020/t:2 0:33'),
              c=('A', '330:0 0:44', '5000:2 5001:9 0:21'), d=('B', '330:0 0:43', '5000:2 5001:9 0:22'), e=('A', '360:0 0:40', '1090/t:2 0:18'))
# (case, tick after T): variables of the one attacked: 4 to 13 its own state -2's, 20 to 24 the thrower's state's. var(13), the
# hit's id, was first written 55, 55, -1 and -1: outside a get-hit state it is back at 0 (char.go 12116), and the release
# at the tick's start, which would make it -1, does not come (ATTACKER's e)
THROWN = {
    ('a', 6): {4: 0, 5: 1, 6: 0, 11: 1, 20: 30, 21: 0, 22: 0, 23: 0, 24: 1},
    ('a', 11): {4: 0, 5: 0, 6: 1000, 8: 405, 10: 1, 13: 77, 21: 0, 22: 1, 23: 1025},
    ('a', 16): {4: 1, 5: 0, 21: 1, 22: 0}, ('a', 21): {4: 0, 5: 0, 21: 0, 22: 0},
    ('b', 6): {4: 0, 5: 1, 6: 0, 11: 2, 20: 70, 21: 0, 22: 0, 23: 0, 24: 2},
    ('b', 11): {4: 0, 5: 0, 6: 1025, 8: 600, 10: 0, 13: 77, 21: 0, 22: 1, 23: 1000},
    ('b', 16): {4: 0, 5: 0, 21: 0, 22: 0}, ('b', 21): {4: 1, 5: 0, 21: 1, 22: 0},
    ('c', 23): {13: 0}, ('e', 2): {13: 0}, ('e', 3): {13: 77}, ('e', 20): {13: 0},
}
# (case, tick after T): variables of the attacker: 7 its targets, 30 to 34 what it reads of its target. e at T + 3 was first
# written 0: a target whose change of state is still to run is kept (char.go 10096)
ATTACKER = {
    ('a', 8): {7: 11, 30: 1020, 31: 0, 32: 0, 33: 0}, ('a', 11): {32: 0, 33: 1, 34: 1000}, ('a', 16): {32: 1, 33: 0},
    ('a', 21): {32: 0, 33: 0}, ('a', 31): {7: 11}, ('a', 32): {7: 0},
    ('b', 8): {7: 11, 30: 1020, 31: 0, 32: 0, 33: 0}, ('b', 11): {32: 0, 33: 1, 34: 1025}, ('b', 16): {32: 0, 33: 0},
    ('b', 21): {32: 1, 33: 0}, ('b', 30): {7: 11}, ('b', 31): {7: 0},
    ('c', 8): {7: 101}, ('c', 21): {7: 101}, ('c', 22): {7: 0}, ('d', 8): {7: 101}, ('d', 22): {7: 101}, ('d', 23): {7: 0},
    ('e', 2): {7: 0}, ('e', 3): {7: 11}, ('e', 4): {7: 0},
}
LIFE = dict(a={2: 1000, 3: 990, 14: 990, 15: 940, 16: 940, 17: 955, 21: 979, 26: 979, 27: 819},
            b={2: 1000, 3: 990, 14: 990, 15: 790, 16: 790, 17: 820, 21: 868, 26: 868, 27: 858}, c={2: 819, 3: 809}, d={2: 858, 3: 848},
            e={2: 809, 3: 809, 20: 809})
DRAWS = dict(a=[29], b=[28])
# the ticks a character's own -3 and -1 have missed, at a tick of p64
MISSED = {203: (0, 0), 244: (0, 31), 303: (0, 31), 344: (31, 31), 569: (31, 31), 649: (31, 47)}  # vgowna, vgownb


def main():
    run, path = sys.argv[1:3]
    who = {'A': '2', 'B': '1'} if run == 'p64s' else {'A': '1', 'B': '2'}
    e, w, g, o, rnd, tick = {}, {}, {}, {}, 0, None
    for l in open(path, encoding='utf-8', errors='replace'):
        f = l.split()
        if not f:
            continue
        if f[0] == 'T':
            if tick is None or int(f[1]) < tick:
                rnd += 1
            tick = int(f[1])
        at = (rnd, tick)
        if f[0] == 'E' and f[4] in '12' and f[5] == '0':
            e.setdefault(at, {})[f[4]] = (f[7] + ('' if f[6] == f[3] else '/t'), int(f[16]))
        elif f[0] == 'G':
            g[at] = f[1]
        elif f[0] == 'O':
            o[at] = {'wintype': tuple(f[f.index('wintype') + 1:][:2]), 'wins': tuple(f[f.index('wins') + 1:][:2])}
        elif f[0] == 'W':
            text = l[l.index(' vars {') + 7:].split('}')[0].replace(',', ' ')
            w.setdefault(at, {})[{'56': '1', '57': '2'}.get(f[1], f[1])] = dict(tuple(map(int, x.split('='))) for x in text.split())
    bad = checks = 0

    def check(name, want, got):
        nonlocal bad, checks
        checks += 1
        if want != got:
            bad += 1
            print(f'{name}: expected {want}, got {got}')

    def states(r, t0, p, first, last):
        out, prev = [], None
        for t in range(first, last):
            if (r, t) not in e:
                break
            s = e[r, t][who[p]][0]
            if s != prev and t > first:
                out.append(f'{s}:{t - t0}')
            prev = s
        return ' '.join(out)
    if run != 'p64k':
        for case, (at, mine, theirs) in STATES.items():
            other = 'BA'['AB'.index(at)]
            check(f'{case}, the attacker', mine, states(1, T[case], at, T[case] - 6, T[case] + 60))
            check(f'{case}, the other', theirs, states(1, T[case], other, T[case] - 6, T[case] + 60))
            for dt, v in LIFE[case].items():
                check(f'{case} T+{dt}, life', v, e[1, T[case] + dt][who[other]][1])
            for t in range(T[case] + 8, T[case] + 45) if case in DRAWS else ():
                check(f'{case} T+{t - T[case]}, a draw', t - T[case] in DRAWS[case], g[1, t] != g[1, t - 1])
        for table, thrown in ((THROWN, True), (ATTACKER, False)):
            for (case, dt), vs in table.items():
                p = STATES[case][0]
                got = w[1, T[case] + dt][who['BA'['AB'.index(p)] if thrown else p]]
                if not thrown and 30 in vs:  # target(0), added after the first runs: read, and no target
                    check(f'{case} T+{dt}, the attacker, var(35)', 0, got.get(35))
                for n, v in vs.items():
                    check(f'{case} T+{dt}, {"the one attacked" if thrown else "the attacker"}, var({n})', v, got.get(n, 0))
        for t, both in MISSED.items():
            for p, v in zip('AB', both):
                got = w[1, t][who[p]]
                check(f'tick {t}, vgown{p.lower()}: missed by -3 and -1', (v, v), (got.get(1, 0) - got.get(2, 0), got.get(1, 0) - got.get(3, 0)))
    else:
        end = [max(t for r, t in e if r == n) for n in range(1, rnd + 1)]
        check('rounds', 3, rnd)
        check('round 1, vgowna', '340:0 1010:2 0:47', states(1, 204, 'A', 198, 264))
        check('round 1, vgownb', '1060/t:2 5150/t:23', states(1, 204, 'B', 198, end[0] + 1))
        for dt, v in ((2, 1000), (3, 0)):
            check(f'round 1 T+{dt}, vgownb life', v, e[1, 204 + dt]['2'][1])
        check('round 1 T+2, win types', ('0', '0'), o[1, 206]['wintype'])
        check('round 1 T+3, win types', ('5', '0'), o[1, 207]['wintype'])
        check('round 1 at its end', dict(wintype=('16', '0'), wins=('1', '0')), o[1, end[0]])
        for p in '12':
            first = min(t for r, t in e if r == 2)
            s, life = e[2, first][p]
            check(f"round 2's first tick, player {p}: in a state of its own, life", (True, 1000), (not s.endswith('/t'), life))
            got = w[2, first + 5][p]
            check(f"round 2's sixth tick, player {p}: missed by -3 and -1", (0, 0), (got.get(1, 0) - got.get(2, 0), got.get(1, 0) - got.get(3, 0)))
        t2 = min((t for (r, t), s in e.items() if r == 2 and s['2'][0] == '350'), default=None)
        check('round 2: vgownb attacks', True, t2 is not None)
        if t2 is not None:
            check('round 2, vgownb', '350:0 1010:2', ' '.join(states(2, t2, 'B', t2 - 6, t2 + 30).split()[:2]))
            check('round 2, vgowna', '1070/t:2 5030:8', ' '.join(states(2, t2, 'A', t2 - 6, t2 + 30).split()[:2]))
            for dt, v in ((7, 1000), (8, 0)):
                check(f'round 2 T+{dt}, vgowna life', v, e[2, t2 + dt]['1'][1])
            check('round 2 T+8, win types', ('0', '0'), o[2, t2 + 8]['wintype'])
            check('round 2 at its end', dict(wintype=('0', '11'), wins=('1', '1')), o[2, end[1]])
            check('round 2, vgowna at its end', '5150', e[2, end[1]]['1'][0])
    print(f'{run}: {checks} checks, {bad} differ')
    return bad > 0


if __name__ == '__main__':
    sys.exit(main())
