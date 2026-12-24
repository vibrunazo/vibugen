#!/usr/bin/env python3
"""Probe 66's expectation as data (p66-binds.md), written for vibugen before any run, and its comparison with a trace of the
headless build.

    p66-check.py <p66, p66s, p66k, p66t or p66e> <headless trace>

vgbinda is an IKEMEN GO character at localcoord 320, vgbindb a MUGEN 1.0 one at 640; in p66 vgbinda is P1, in p66s P2. Places
are the world's: a trace's are in the units of the state's owner. A case starts on its tick T with the attack, which hits on
T; "n" is the holder's state time, which runs on T + 1 + n. It prints what differs, then a count.
"""
import math
import struct
import sys

T = dict(a=204, b=294, c=384, d=474, e=564, f=654, g=744, h=834, i=924, j=1014, k=1104, l=1194, m=1374, n=1464, o=1554, p=1644,
         q=1734, r=1914, s=2004, t=2094, u=2184)
f32 = lambda x: struct.unpack('f', struct.pack('f', x))[0]


class Trace:
    def __init__(self, path):
        self.at, self.o = {}, {}
        key = None
        for l in open(path, encoding='utf-8', errors='replace'):
            f = l.split()
            if not f:
                continue
            if f[0] == 'T':
                key = (int(f[4]), int(f[1]))
                self.at[key] = {'cam': float(f[6])}
            elif key is None:
                continue
            elif f[0] == 'E':
                self.at[key][int(f[4])] = dict(id=f[3], owner=int(f[6]) - 55, state=int(f[7]), type=f[9], vx=float(f[12]), vy=float(f[13]),
                                               life=int(f[16]), power=int(f[17]), facing=int(f[19]), pause=int(f[20]), targets=int(f[23]))
            elif f[0] == 'W':
                s = ' '.join(f)
                e = next(e for k, e in self.at[key].items() if k != 'cam' and e['id'] == f[1])
                e['x'], e['y'] = float(f[3]), float(f[5])
                e['var'] = dict(tuple(map(int, v.split('='))) for v in s[s.index(' vars {') + 7:].split('}')[0].replace(',', ' ').split())
            elif f[0] == 'O':
                self.o[key] = f


class Check:
    def __init__(self, tr, a):
        self.tr, self.a = tr, a  # a: the player vgbinda is
        self.bad, self.done, self.round = 0, 0, 1

    def units(self, p):
        """How many of the player's units are one of the world's."""
        return 1 if p == self.a else 2

    def get(self, p, t, what):
        e = self.tr.at[(self.round, t)][p]
        if what in ('x', 'y'):
            return e[what] / self.units(e['owner'])
        if isinstance(what, int):
            return e['var'].get(what, 0)
        return e[what]

    def eq(self, name, p, t, what, want):
        got = self.get(p, t, what)
        self.done += 1
        if (abs(got - want) > 0.002) if isinstance(want, float) else got != want:
            self.bad += 1
            if self.bad <= 60:
                print(f'{name}: tick {t}, P{p}\'s {what if isinstance(what, str) else f"var({what})"}: expected {want}, got {got}')

    def place(self, name, p, t, x, y=None):
        self.eq(name, p, t, 'x', float(x))
        if y is not None:
            self.eq(name, p, t, 'y', float(y))


def main_run(c):
    H, D = 1, 2  # the one that holds and the one held, but in o
    vw = 1.5 / c.units(H)  # the holder's velocity in the world
    u = c.units(H)
    X = lambda n: -60 + vw * (n + 1)  # the holder's x at the end of its turn on time n: it moves, then places the one it holds
    S = lambda name, n: T[name] + 1 + n
    # a
    for n in range(2, 12):
        c.place('a', D, S('a', n), X(n) + 30.25, -20.5)
    for n, v in ((1, 0), (2, 1), (3, 0)):
        c.eq('a', D, S('a', n), 20, v)
        c.eq('a', D, S('a', n), 30, v)
    c.place('a', D, S('a', 1), 60, 0)
    c.eq('a', D, S('a', 5), 'vx', -1.5)  # copied as a number, whatever the units
    for t in (S('a', -1), S('a', 0)):  # the throw, on the hit's own tick and after
        c.eq('a', D, t, 'state', 1100)
        c.eq('a', H, t, 'state', 1010)
        c.eq('a', D, t, 'owner', H)
    # b
    for n in range(2, 10):
        c.place('b', D, S('b', n), X(n) + (1 if n < 6 else -1) * (30.25 + n), -20.5 - (8 if n >= 4 else 0))
        c.eq('b', D, S('b', n), 20, 1)
    c.eq('b', D, S('b', 10), 20, 0)
    c.place('b', D, S('b', 12), X(9) - 39.25 + 3 * vw, -28.5)
    # c
    for n in range(2, 12):
        c.place('c', D, S('c', n), X(n) + (30.25 if n < 5 else -30.25), -20.5)
        c.eq('c', D, S('c', n), 'state', 1100 if n < 8 else 1101)
        c.eq('c', D, S('c', n), 20, 1)
        c.eq('c', H, S('c', n), 23, 1)
    for n in range(12, 17):  # let go, it keeps the velocity it was given while the holder stands
        c.place('c', D, S('c', n), X(11) - 30.25 + vw * (n - 11), -20.5)
        c.place('c', H, S('c', n), X(11))
        c.eq('c', D, S('c', n), 20, 0)
    c.eq('c', H, S('c', 13), 23, 0)
    # d
    for n in range(2, 6):
        c.place('d', D, S('d', n), X(n) + 30.25, -20.5)
        c.eq('d', D, S('d', n), 20, 1)
    for n in range(6, 14):
        c.place('d', D, S('d', n), X(5) + 30.25 + vw * (n - 5), -20.5)
        c.eq('d', D, S('d', n), 20, 0)
    # e
    for n in range(2, 6):
        c.place('e', D, S('e', n), X(n) + 30.25, -20.5)
        c.eq('e', D, S('e', n), 20, 1)
    for n in range(6, 14):
        c.place('e', D, S('e', n), X(5) + 30.25 + vw * (n - 5), -20.5)
        c.eq('e', D, S('e', n), 20, 0)
    # f: its own state 5001 slows the velocity it was given, by .85, and stops it below 1 in 320's units (own units)
    own = c.units(D)
    for n in range(2, 8):
        c.place('f', D, S('f', n), X(n) + 30.25, -20.5)
        c.eq('f', D, S('f', n), 'state', 5001)
        c.eq('f', D, S('f', n), 'owner', D)
        c.eq('f', D, S('f', n), 20, 1)
    c.eq('f', D, S('f', 8), 20, 0)
    v, x = -1.5 * .85, X(7) + 30.25
    c.eq('f', D, S('f', 7), 'vx', 0.0 if own == 2 else v)
    if own == 1:
        c.place('f', D, S('f', 8), x + 1.275)
        c.place('f', D, S('f', 12), x + 1.275 + 1.08375, -20.5)
    else:
        c.place('f', D, S('f', 12), x, -20.5)
    # g
    for n in range(2, 14):
        c.place('g', D, S('g', n), X(n) + (30.25 if n < 7 else -30.25), -20.5)
        c.eq('g', D, S('g', n), 'state', 5001 if n < 5 else 1102 if n < 9 else 1103)
        c.eq('g', D, S('g', n), 'owner', H if 5 <= n < 9 else D)
        c.eq('g', D, S('g', n), 20, 1)
    for n in range(14, 20):  # the velocity is the holder's number, in its own units
        c.place('g', D, S('g', n), X(13) - 30.25 + 1.5 / own * (n - 13), -20.5)
    # h: T + 1 to T + 5, the holder's hit pause among them
    c.place('h', D, T['h'], 60, 0)
    for k in range(1, 7):
        c.eq('h', D, T['h'] + k, 20, int(k < 6))
        c.place('h', D, T['h'] + k, -20, -15)
    c.eq('h', H, T['h'] + 2, 'pause', 1)
    # i: on x alone
    for k in range(1, 9):
        c.eq('i', D, T['i'] + k, 20, int(k < 7))
        c.place('i', D, T['i'] + k, -60 + vw * k + 40, -2 * max(0, k - 1))
    for k in (11, 12):
        c.place('i', D, T['i'] + k, -60 + vw * 10 + 40, -18)  # still from its own time 10
    # j and k: hit again on n = 5
    for name in 'jk':
        s = S(name, 5)
        for n in range(2, 6):
            c.place(name, D, S(name, n), X(n) + 30.25, -20.5)
            c.eq(name, D, S(name, n), 20, 1)
        c.eq(name, D, s, 'state', 5020)
        c.eq(name, H, s, 'pause', 6)
        for k in range(1, 6):
            c.place(name, H, s + k, X(5))
            c.eq(name, D, s + k, 20, int(name == 'k'))
            c.place(name, D, s + k, *((X(5) + 20.25, -10.5) if name == 'k' else (X(5) + 30.25, -20.5)))
        r = s + 6 + 2  # the pause is six ticks; the state's time 6 runs after it, and its time 7 binds again
        for k in range(4):
            c.place(name, D, r + k, X(7 + k) + 35.5, -25)
            c.eq(name, D, r + k, 20, 1)
        c.eq(name, D, r + 4, 20, 0)
    # l and m: the one held hits on n = 4
    for name in 'lm':
        t = S(name, 4)
        for n in range(2, 5):
            c.place(name, D, S(name, n), X(n) + 30.25, -20.5)
        c.eq(name, H, t, 'state', 5000)
        c.eq(name, D, t, 'state', 5050 if name == 'l' else 1105)
        c.eq(name, D, t + 1, 24, 1105 if name == 'l' else 5000)  # 5000: a throw's own rule, probe 63
        c.eq(name, D, t + 1, 20, int(name == 'm'))
    c.eq('l', D, S('l', 4), 'owner', D)
    c.eq('l', D, S('l', 158), 'state', 0)
    for n in range(5, 40):  # still held, through the holder's own get-hit states
        c.place('m', D, S('m', n), c.get(H, S('m', n), 'x') + 30.25, -20.5)
        c.eq('m', D, S('m', n), 20, 1)
    c.eq('m', D, S('m', 40), 'state', 0)
    c.eq('m', D, S('m', 41), 20, 0)
    # n: what the one held does itself lasts to the end of the tick; a MUGEN character's P2Dist has it added to the place
    mugen = c.a != H
    for n in range(2, 40):
        at = {4: (X(n) + 23.25, -23.5), 6: (10, -30)}.get(n, (X(n) + 30.25, -20.5))
        c.place('n', D, S('n', n), *at)
        c.eq('n', D, S('n', n), 21, int(3025 * u))
        c.eq('n', D, S('n', n), 22, int(2050 * u))
    c.eq('n', D, S('n', 4), 31, int((37.25 if mugen else 23.25) * 100 * u))
    c.eq('n', D, S('n', 4), 32, int(2350 * u))
    c.eq('n', D, S('n', 6), 31, int((40.25 if mugen else 10 - X(6)) * 100 * u))
    c.eq('n', D, S('n', 6), 32, int((50.5 if mugen else 30) * 100 * u))
    # o: P2 holds and runs after P1, whose own turn's end forgets what its PosAdd and PosSet added: the place never has it
    H2, D2 = 2, 1
    mugen, vw, u = c.a != H2, 1.5 / c.units(H2), c.units(H2)
    Y = lambda n: 60 - vw * (n + 1)
    for n in range(2, 40):
        c.place('o', D2, S('o', n), Y(n) - 30.25, -20.5)
        c.eq('o', D2, S('o', n), 20, int(n == 3 or n > 5))
        if n > 2:
            c.eq('o', D2, S('o', n), 21, int(3025 * u))
    c.eq('o', D2, S('o', 8), 31, int((37.25 if mugen else 23.25) * 100 * u))
    c.eq('o', D2, S('o', 10), 31, int((40.25 if mugen else Y(9) - 10) * 100 * u))
    c.eq('o', D2, S('o', 8), 32, int(2350 * u))
    c.eq('o', D2, S('o', 10), 32, int((50.5 if mugen else 30) * 100 * u))
    # p: each binds the other; the later one's holds
    t = T['p']
    for p in (1, 2):
        c.eq('p', p, t, 'state', 5000)
        c.eq('p', p, t + 5, 23, 1)
    c.eq('p', 1, t + 5, 20, 0)
    c.eq('p', 2, t + 5, 20, 1)
    for k in range(5, 25):
        c.place('p', 1, t + k, -60, -41)
        c.place('p', 2, t + k, -29.75, -20.5)
        if k > 5:
            c.eq('p', 1, t + k, 20, 1)
            c.eq('p', 2, t + k, 20, 0)
    # q: the attacker hit on the tick its snap binds: the other goes to its own 5050, not to 5000
    t = T['q']
    c.eq('q', 1, t, 'state', 5000)
    c.eq('q', 2, t, 'state', 5050)
    c.eq('q', 2, t, 'owner', 2)
    c.eq('q', 2, t + 1, 24, 5000)
    c.eq('q', 2, t + 1, 20, 0)
    c.eq('q', 2, t + 1, 'x', -20.0)
    c.eq('q', 2, t + 165, 'state', 0)
    # r
    t = T['r']
    c.eq('r', 1, t, 'state', 5000)
    c.eq('r', 2, t, 'state', 1108)
    for k, state, owner in ((4, 5001, 1), (5, 1109, 1), (9, 1109, 1), (10, 1110, 2), (29, 1110, 2), (32, 0, 1)):
        c.eq('r', 1, t + k, 'state', state)
        c.eq('r', 1, t + k, 'owner', owner)
        c.eq('r', 2, t + k, 'state', 1108)
        c.eq('r', 2, t + k, 'owner', 1)
    # s
    hurt = 1000
    d = f32(.8) if D == c.a else 1.25  # the defence of the one held
    r = lambda x: int(math.copysign(math.floor(abs(x) + .5), x))
    life = {}
    hurt -= r(10 / d)
    life[7] = hurt
    hurt -= r(78 / d)
    life[8] = hurt
    hurt += r(30 / d)
    life[9] = hurt
    life[10] = hurt - 78
    life[11] = life[12] = 1
    life[13] = life[20] = 1 + r(500 / d)
    for n, v in life.items():
        c.eq('s', D, S('s', n), 'life', v)
    before = c.get(D, S('s', 5), 'power')
    for n, v in ((5, 0), (6, 123), (7, 100), (20, 100)):
        c.eq('s', D, S('s', n), 'power', before + v)
    for n, v in ((1, -1), (2, 1), (3, 1), (4, -1), (5, -1), (20, -1)):
        c.eq('s', D, S('s', n), 'facing', v)
    c.eq('s', D, S('s', 20), 'state', 1100)
    c.place('s', D, S('s', 20), 60, 0)
    # t: its own turn ends with the clamp to the screen's edge, 15 from the border, which moves with the camera. PosSet's x is
    # from the camera. The first clamp leaves it 9.5 from the holder: the two push each other, twice in the tick, for
    # the clamp puts the one held back in between: 8.75, then half of what is left
    u = c.units(H)
    at = c.tr.at[(1, S('t', 0))]['cam'] + 140
    c.place('t', H, S('t', 1), at)
    pushed = at - 8.75 - 4.375
    for n in range(2, 15):
        edge = c.tr.at[(1, S('t', n - 1))]['cam'] + 145
        c.place('t', H, S('t', n), pushed)
        c.place('t', D, S('t', n), min((at if n == 2 else pushed) + 40, edge), -20.5)
        c.eq('t', D, S('t', n), 21, 4000 * u)
        if n > 2:
            c.eq('t', H, S('t', n), 21, int((c.get(D, S('t', n - 1), 'x') - pushed) * 100 * u))
    # u: pushed apart by half of what overlaps; the holder yields each time, for the one held is put back
    lap = 21 if c.a == H else 22
    at = c.tr.at[(1, T['u'] - 15)]['cam'] - 60
    for n in range(2, 6):
        c.place('u', H, S('u', n), at)
        c.place('u', D, S('u', n), at + 5, 0)
    for n in range(6, 10):
        c.place('u', H, S('u', n), at - lap / 2 * (n - 5))
        c.place('u', D, S('u', n), at - lap / 2 * (n - 6) + 5 + lap / 2, 0)


def second_round(c):
    """The second round of runs k and t: nothing is left of the bind, and d's throw on the fight's tick 30."""
    c.round = 2
    t = next(t for (r, t), e in sorted(c.tr.at.items()) if r == 2 and e[2]['var'].get(50) == 30)
    first = min(t for r, t in c.tr.at if r == 2)
    for k in range(first, t):
        c.eq('the second round', 2, k, 20, 0)
    vw = 1.5 / c.units(1)  # after 5 it is not held, and keeps the holder's velocity
    for n in range(2, 14):
        c.place('the second round', 2, t + 1 + n, -60 + vw * (n + 1) + 30.25, -20.5)
        c.eq('the second round', 2, t + 1 + n, 20, int(n < 6))


def one_hold(c, run):
    start = 30 if run == 'p66k' else 90
    t = next(t for (r, t), e in sorted(c.tr.at.items()) if r == 1 and e[2]['var'].get(50) == start)
    last = max(t for r, t in c.tr.at if r == 1)
    end = last if run == 'p66k' else t + 91
    for k in range(t + 3, end):
        c.place(run, 2, k, -29.75, -20.5)
        c.eq(run, 2, k, 20, 1)
    if run == 'p66k':
        for n, v in ((4, 990 if c.units(2) == 1 else 992), (5, 1), (7, 1), (8, 0), (200, 0)):
            c.eq(run, 2, t + 1 + n, 'life', v)
        c.eq(run, 2, last - 1, 'state', 1111)
        c.eq(run, 1, last - 1, 'state', 180)
    else:
        c.eq(run, 2, t + 91, 'state', 0)
        c.eq(run, 2, t + 92, 20, 0)
        c.eq(run, 2, last - 1, 'state', 170)
        c.eq(run, 1, last - 1, 'state', 180)
    o = c.tr.o[(1, last - 1)]
    want = (16, 0) if run == 'p66k' else (15, 0)  # a throw and the time, each perfect
    got = (int(o[o.index('wintype') + 1]), int(o[o.index('winteam') + 1]))
    if got != want:
        c.bad += 1
        print('the win type and the side:', got, ', expected', want)
    second_round(c)


def run_e(c):
    """v: the held one's own PosAdd while a hit shakes it, never seen by the holder. w: the holder is stopped at the screen's
    edge, 15 from the border, before it places the one it holds. x: the same PosAdd in the pause of the held one's own hit, n = 5
    to 12, reaches the place. y: an offset left out, or its y, is 0, whatever the bind before it had."""
    start = {e[1]['var'].get(50): t for (r, t), e in c.tr.at.items() if r == 1}  # P1's count: P2's stands still in x's pause
    t = start[30]
    x = c.tr.at[(1, t - 15)]['cam'] - 60 + 30.25
    for n in range(2, 13):
        c.place('v', 1, t + 1 + n, x - 30.25, 0)
        c.place('v', 2, t + 1 + n, x - 7, -23.5)
        c.eq('v', 2, t + 1 + n, 'state', 1113)
    t = start[120]
    for n in range(1, 10):
        edge = c.tr.at[(1, t + n)]['cam'] + 145
        c.place('w', 1, t + 1 + n, edge)
        if n > 1:
            c.place('w', 2, t + 1 + n, edge - 40, -20.5)
            c.eq('w', 2, t + 1 + n, 20, 1)
    c.eq('w', 2, t + 11, 20, 0)
    t = start[210]
    x = c.tr.at[(1, t - 15)]['cam'] - 60 + 30.25
    for n in range(2, 20):
        kept, own = int(6 <= n <= 13), int(5 <= n <= 12)  # what it added on the tick before, which its own move clears on 13
        c.place('x', 1, t + 1 + n, x - 30.25, 0)
        c.place('x', 2, t + 1 + n, x + 7 * kept - 7 * own, -20.5 - 3 * (kept + own))
        c.eq('x', 2, t + 1 + n, 'state', 1114)
    t = start[300]
    x = c.tr.at[(1, t - 15)]['cam'] - 60
    for n in range(2, 11):
        c.place('y', 1, t + 1 + n, x, 0)
        c.place('y', 2, t + 1 + n, *((x + 30.25, -20.5) if n < 5 else (x, 0) if n < 8 else (x + 20, 0)))


def main():
    run, tr = sys.argv[1], Trace(sys.argv[2])
    c = Check(tr, 2 if run == 'p66s' else 1)
    main_run(c) if run in ('p66', 'p66s') else run_e(c) if run == 'p66e' else one_hold(c, run)
    print(c.done, 'checks,', c.bad, 'differences')
    sys.exit(1 if c.bad else 0)


if __name__ == '__main__':
    main()
