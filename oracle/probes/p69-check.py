#!/usr/bin/env python3
"""Probe 69's expectation as data (p69-explods.md), written for vibugen before any run, and its comparison with a trace of the
headless build.

    p69-check.py <p69 or p69r> <headless trace>

vgexploda is P1, vgexplodb P2. EXPLODS holds every explod of run p69: who has it, its id and its action, the tick of its case
it is made on, the one it goes on, and what takes it: `u` the update at that tick's end, so that the tick's own triggers still
count it, or `c` a RemoveExplod, so that those after it do not. On every tick of every case it compares the X lines with the
explods that live past the tick, NumExplod as state -4 (before a tick's states) and state +1 (after them) read it with those
that live then, the number of draws the generator made, and in cases V, W and X what is left of the palette effects (EFFECTS). It
prints what differs, then a count.
"""
import re
import sys

T = dict(A=204, B=244, C=284, E=324, G=364, D=414, P=474, Q=514, R=554, S=594, H=634, L=674, M=724, N=764, K=814,
         V=874, W=924, X=964, Y=1004)
END = 1044
STARTS = sorted(T.values()) + [END]


def left(name):
    """When one that never ends goes: with the RemoveExplod 10 ticks before the next case."""
    return STARTS[STARTS.index(T[name]) + 1] - 10 - T[name]


EXPLODS = dict(
    A=[(1, 0, 30, 0, 10, 'c'), (1, 3, 30, 0, 5, 'c'), (1, 0, 30, 0, 10, 'c'), (1, 4, 31, 9, 10, 'c'), (1, 0, 30, 12, 14, 'c'),
       (1, 6, 30, 12, 14, 'c'), (1, 6, 30, 16, 18, 'c')],
    B=[(1, 1, 31, 0, 0, 'u'), (1, 2, 31, 0, 1, 'u'), (1, 3, 31, 0, 5, 'u'), (1, 4, 31, 0, 20, 'c'), (1, 5, 31, 0, 6, 'u'),
       (1, 6, 31, 0, 6, 'u'), (1, 7, 30, 0, 20, 'c'), (1, 8, 31, 3, 9, 'u')],
    C=[(1, 2, 30, 0, 20, 'c'), (1, 3, 3, 2, 6, 'u'), (1, 4, 77, 2, 6, 'u'), (1, 5, 30, 5, 8, 'u'), (1, 5, 30, 7, 10, 'u'),
       (1, 5, 30, 11, 14, 'u'), (1, 5, 30, 13, 16, 'u')],
    E=[(2, 1, 30, 0, 6, 'u'), (2, 2, 30, 0, left('E'), 'c'), (2, 3, 30, 0, left('E'), 'c')],
    G=[(2, 1, 30, 0, left('G'), 'c'), (2, 2, 30, 0, left('G'), 'c')],
    D=[(2, 3, 30, 3, 33, 'u'), (2, 2, 78, 3, 33, 'u'), (2, 4, 30, 6, 26, 'u'), (2, -1, 120, 3, 30, 'u')],
    P=[(1, i + 1, 30, 0, 12 + held, 'u') for i, held in enumerate((10, 9, 0, 0, 10, 0, 10))],
    Q=[(1, i + 1, 30, 0, 12 + held, 'u') for i, held in enumerate((10, 9, 0, 10, 10))],
    R=[(1, 1, 30, 3, 21, 'u'), (1, 2, 30, 3, 18, 'u'), (1, 3, 30, 5, 22, 'u'), (1, 4, 30, 5, 18, 'u'), (1, 5, 30, 5, 5, 'u'),
       (1, 6, 31, 5, 22, 'u')],
    S=[(1, 1, 30, 3, 21, 'u'), (1, 2, 30, 3, 18, 'u'), (1, 3, 30, 5, 22, 'u'), (1, 4, 30, 5, 18, 'u')],
    H=[(1, 1, 30, 0, 10, 'u'), (1, 2, 30, 0, 18, 'u'), (1, 3, 30, 0, 10, 'u')],
    L=[(1, 9, 30, n, 34, 'c') for n in range(32) for _ in range(16)] + [(1, 1, 30, 34, 36, 'u')],
    M=[(1, -1, 120, n, n + 27, 'u') for n in (0, 3, 6, 12, 20, 24)],
    N=[(2, -1, 120, n, n + 27, 'u') for n in (3, 6, 9, 11, 13, 15, 17, 20, 23, 26, 29, 32)],
    K=[(2, -1, 120, 3, 30, 'u')],
    V=[], W=[],
    X=[(1, -1, 120, 0, 35, 'u'), (1, -1, 120, 17, 44, 'u'), (1, -1, 120, 26, 53, 'u')],
    Y=[(1, -1, 120, n, n + 27, 'u') for n in (0, 14, 23, 32)])
DRAWS = dict(C={5: 2, 7: 1, 9: 2, 11: 5, 13: 2}, L={**{n: 1 for n in range(32)}, 34: 1})
# the palette effects: what is left of each one's time at a tick's end, from the case's first tick, and whether it is on; the last goes on
timed = lambda *times: [(True, t) for t in times] + [(False, 0)]
FLASH = [(False, 0)] * 6 + [(False, 6)] + timed(5, 4, 3, 2, 1, 0)  # V: the hit's, on the one hit; the second hit, on T + 26, has none
SCREEN = ('all', 'bg')
EFFECTS = dict(
    V={2: FLASH},
    W={1: timed(*range(13, 5, -1), *[6] * 6, *range(5, -1, -1)), 2: timed(*range(13, 9, -1), *[10] * 10, *range(9, -1, -1)),
       **{f: timed(*range(13, -1, -1)) for f in SCREEN}},
    X={1: timed(*range(13, 9, -1), *[10] * 8, *range(9, -1, -1)), **{f: timed(*range(13, -1, -1)) for f in SCREEN}})
COUNTS = (None, 0, -1, 3, 9)  # NumExplod's ids in var(10) to var(14), and in var(20) to var(24)


class Trace:
    def __init__(self, path):
        self.at, self.x, self.g, self.f = {}, {}, {}, {}
        key = None
        for l in open(path, encoding='utf-8', errors='replace'):
            f = l.split()
            if not f:
                continue
            if f[0] == 'T':
                key = (int(f[4]), int(f[1]))
                self.at[key], self.x[key] = {}, []
            elif key is None:
                continue
            elif f[0] == 'E':
                self.at[key][int(f[4])] = dict(id=f[3], state=int(f[7]), life=int(f[16]))
            elif f[0] == 'W':
                s = ' '.join(f)
                e = next(e for e in self.at[key].values() if e['id'] == f[1])
                for m in ('var', 'fvar'):
                    e[m] = dict((int(k), float(v)) for k, v in (
                        p.split('=') for p in s[s.index(f' {m}s {{') + len(m) + 4:].split('}')[0].replace(',', ' ').split()))
            elif f[0] == 'X':
                self.x[key].append((int(f[1]) + 1, int(f[2]), int(f[5])))
            elif f[0] == 'L':
                e = next(e for e in self.at[key].values() if e['id'] == f[1])
                e['palfx'] = (f[3] == 'true', int(f[5]))
                e['colours'] = [[int(v) for v in re.search(rf' {m} \[([^]]*)\]', l)[1].split()] for m in ('add', 'mul')]
            elif f[0] == 'F':
                parts = ' '.join(f[1:]).split(' | ')
                self.f[key] = {p.split()[0]: (p.split()[2] == 'true', int(p.split()[4])) for p in parts}
            elif f[0] == 'G':
                self.g[key] = int(f[1])


def draws(a, b):
    """How many draws take the generator from a to b (common.go's Random), or None when more than 40."""
    for n in range(41):
        if a == b:
            return n
        hi, lo = a // 127773, a % 127773
        a = 16807 * lo - 2836 * hi
        a = a if a > 0 else a + 2147483647


bad = done = 0


def say(name, n, what, want, got):
    global bad, done
    done += 1
    if want != got:
        bad += 1
        if bad <= 60:
            print(f'{name}: T + {n}, {what}: expected {want}, got {got}')


def p69(tr):
    every = [(p, i, a, T[c] + made, T[c] + gone, how) for c, l in EXPLODS.items() for p, i, a, made, gone, how in l]
    count = lambda p, i, alive: sum(e[0] == p and e[1] >= 0 and (i is None or i < 0 or e[1] == i) for e in alive)
    for c, t0 in T.items():
        for t in range(t0, STARTS[STARTS.index(t0) + 1]):
            n = t - t0
            now, was = tr.at[(1, t)], [e for e in every if e[3] < t <= e[4]]
            say(c, n, 'the explods', sorted(e[:3] for e in every if e[3] <= t < e[4]), sorted(tr.x[(1, t)]))
            after = [e for e in every if e[3] <= t and (e[4] > t or e[4] == t and e[5] == 'u')]
            for p in (1, 2):
                v = now[p]['var']
                for k, i in enumerate(COUNTS):
                    say(c, n, f"P{p}'s NumExplod({'' if i is None else i}) before the states", count(p, i, was), v.get(10 + k, 0))
                    say(c, n, f"P{p}'s NumExplod({'' if i is None else i}) after them", count(p, i, after), v.get(20 + k, 0))
                other = {count(3 - p, 1, was), count(3 - p, 1, after)}  # as the other has run its states, or not yet
                for k in (15, 25):
                    say(c, n, f"P{p}'s EnemyNear, NumExplod(1)", True, v.get(k, 0) in other)
                for k in (16, 26):
                    say(c, n, f"P{p}'s NumExplod of no number", 0, v.get(k, 0))
            say(c, n, 'draws', DRAWS.get(c, {}).get(n, 0), draws(tr.g[(1, t - 1)], tr.g[(1, t)]))
            for who, want in EFFECTS.get(c, {}).items():
                got = now[who]['palfx'] if who in (1, 2) else tr.f[(1, t)][who]
                say(c, n, f"the palette effect of {f'P{who}' if who in (1, 2) else who}", want[min(n, len(want) - 1)], got)
            if c == 'V' and n >= 6:
                say(c, n, "P2's colours", [[64, -32, 8], [200, 128, 256]], now[2]['colours'])
    at = lambda c, n, p: tr.at[(1, T[c] + n)][p]
    say('E', 6, "P2's life", [1000, True], [at('E', 5, 2)['life'], at('E', 7, 2)['life'] < 1000])
    say('E', 7, "P2's state", 5001, at('E', 7, 2)['state'])
    say('G', 7, "P2's state", 151, at('G', 7, 2)['state'])
    say('V', 26, "P2's life", True, at('V', 27, 2)['life'] < at('V', 25, 2)['life'] < at('V', 5, 2)['life'])
    say('D', 3, "P2's state", 1100, at('D', 3, 2)['state'])
    for n in range(3, 17):
        e = at('K', n, 2)
        say('K', n, 'the fall\'s shake', [15 if n < 9 else 0, 70, -6, 45], [e['var'].get(5, 0), e['fvar'].get(6, 0), e['var'].get(7, 0), e['fvar'].get(8, 0)])


def p69r(tr):
    own = lambda key: sorted(x for x in tr.x[key] if x[1] >= 0)
    first = [k for k in tr.at if k[0] == 1 and k[1] >= 204]
    entered = {n: min(k[1] for k in first if tr.at[k][2]['state'] == n) for n in (5100, 5110)}
    lands = {(2, 0, 61): entered[5100] + 1, (2, 0, 60): entered[5110]}  # the KO'd one's, on 5100's second tick and 5110's first
    for k in first:
        ground = [x for x, t in lands.items() if t <= k[1] < t + 10]
        say('r', k[1] - 204, 'the explods', sorted([(1, 1, 30), (1, 2, 30)] + ground), own(k))
    second = sorted(k for k in tr.at if k[0] == 2)
    say('r', first[-1][1] - 204, "P2's life", 0, tr.at[first[-1]][2]['life'])
    say('r', 0, 'a second round of 100 ticks', True, len(second) > 100)
    for k in second:
        say('r', k[1], 'the explods of round 2', [], own(k))
        say('r', k[1], "P1's NumExplod in round 2", [0, 0], [tr.at[k][1]['var'].get(10, 0), tr.at[k][1]['var'].get(20, 0)])


run, path = sys.argv[1:3]
{'p69': p69, 'p69r': p69r}[run](Trace(path))
print(f'{run}: {done} checks, {bad} differ')
sys.exit(bad != 0)
