#!/usr/bin/env python3
"""Probe 67's expectation as data (p67-pauses.md), written for vibugen before any run, and its comparison with a trace of the
headless build.

    p67-check.py <p67, p67s, p67t, p67u or p67v> <headless trace>

vgpausea is an IKEMEN GO character at localcoord 320 with defence 80, vgpauseb a MUGEN 1.0 one at 640 with defence 125; in p67
and p67t vgpausea is P1, in p67s P2. Every tick below counts from its case's tick T. It prints what differs, then a count.
"""
import math
import sys

T = dict(a=204, b=264, c=324, d=374, e=424, f=474, g=524, h=564, i=604, j=654, k=704, l=754, m=804, n=854, o=904, p=954, q=1004,
         r=1064, s=1124, t=1234, u=1344, v=1464, w=1574, x=1704, y=1784, z=1874, A=1954, B=2034, C=2114, D=2194, G=2274, H=2324,
         I=2374, J=2424, K=2474, L=2524, M=2584, N=2664, O=2754, P=2814, Q=2864, R=2914, S=3014, T=3094, E=3184, F=3314)
END = 3444
STARTS = sorted(T.values()) + [END]


class Trace:
    def __init__(self, path):
        self.at, self.state, self.x, self.z = {}, {}, {}, {}
        key = None
        for l in open(path, encoding='utf-8', errors='replace'):
            f = l.split()
            if not f:
                continue
            if f[0] == 'T':
                key = (int(f[4]), int(f[1]))
                self.at[key], self.state[key], self.x[key], self.z[key] = {}, int(f[3]), [], []
            elif key is None:
                continue
            elif f[0] == 'E':
                self.at[key][int(f[4])] = dict(id=f[3], owner=int(f[6]) - 55, state=int(f[7]), life=int(f[16]), power=int(f[17]),
                                               facing=int(f[19]), hitpause=int(f[20]), pausetime=int(f[21]), shake=int(f[22]))
            elif f[0] == 'W':
                s = ' '.join(f)
                e = next(e for e in self.at[key].values() if e['id'] == f[1])
                e['x'] = float(f[3])
                e['var'] = dict(tuple(map(int, v.split('='))) for v in s[s.index(' vars {') + 7:].split('}')[0].replace(',', ' ').split())
            elif f[0] == 'X':
                self.x[key].append((int(f[1]), int(f[2]), int(f[5])))
            elif f[0] == 'Z' and f[1] == 'snd':
                self.z[key].append((int(f[2]) - 55, f[3]))


class Check:
    def __init__(self, tr, a):
        self.tr, self.a = tr, a  # a: the player vgpausea is
        self.bad, self.done, self.round, self.name, self.t0 = 0, 0, 1, '', 0

    def case(self, name):
        self.name, self.t0 = name, T[name]
        self.last = STARTS[STARTS.index(self.t0) + 1] - self.t0 - 15  # before both are put back

    def units(self, p):
        """How many of the player's units are one of the world's."""
        return 1 if p == self.a else 2

    def hurt(self, p, damage, mul=1):
        """What a damage takes from p's life."""
        return math.floor(damage / ((.8 if p == self.a else 1.25) * mul) + .5)

    def get(self, p, n, what):
        e = self.tr.at[(self.round, self.t0 + n)][p]
        if what == 'x':
            return e['x'] / self.units(e['owner'])
        return e['var'].get(what, 0) if isinstance(what, int) else e[what]

    def say(self, p, n, what, want, got):
        self.done += 1
        if (abs(got - want) > 0.002) if isinstance(want, float) else got != want:
            self.bad += 1
            if self.bad <= 80:
                print(f'{self.name}: T + {n} (tick {self.t0 + n}), P{p}\'s {what}: expected {want}, got {got}')

    def eq(self, p, n, what, want):
        self.say(p, n, what if isinstance(what, str) else f'var({what})', want, self.get(p, n, what))

    def turn(self, p, n):
        """1 when p had its turn on the tick, 0 when it was held: var(50) counts its turns, hit pauses included."""
        return self.get(p, n, 50) - self.get(p, n - 1, 50)

    def held(self, p, *spans):
        """p is held on these ticks (the first and the last of each span) and on no other of the case."""
        for n in range(1, self.last + 1):
            self.say(p, n, 'turn', int(not any(a <= n <= b for a, b in spans)), self.turn(p, n))

    def column(self, p, *runs):
        """p's PauseTime: from tick n on, k values that count down from v; 0 on every other tick."""
        want = {n + i: v - i for n, v, k in runs for i in range(k)}
        for n in range(0, self.last + 1):
            self.eq(p, n, 'pausetime', want.get(n, 0))

    def walks(self, p, v, first=1, last=None):
        """p moves v of the world on each tick it is not held, and not at all when it is."""
        for n in range(first, (last or self.last) + 1):
            self.say(p, n, 'step', float(v * self.turn(p, n)), self.get(p, n, 'x') - self.get(p, n - 1, 'x'))

    def from_to(self, p, what, *steps):
        """what holds the value of the last (tick, value) up to each tick; the last step may be (tick, None): not checked on."""
        for (a, v), (b, _) in zip(steps, steps[1:] + ((self.last + 1, None),)):
            for n in range(a, b if v is not None else a):
                self.eq(p, n, what, v)


def main_run(c):
    v1, v2 = 1.5 / c.units(1), 1 / c.units(2)  # their speeds: P1 walks forward, P2 away
    def both(name, h1, h2, c1, c2, w1=v1, w2=v2):
        c.case(name)
        for p, x in ((1, -60.0), (2, 60.0)):
            c.eq(p, -1, 'x', x)
        c.held(1, *h1)
        c.held(2, *h2)
        c.column(1, *c1)
        c.column(2, *c2)
        if w1 is not None:
            c.walks(1, w1)
        if w2 is not None:
            c.walks(2, w2)
    both('a', [(9, 23)], [(4, 23)], [(9, 15, 15)], [(4, 20, 20)])
    both('b', [], [(4, 23)], [], [(4, 20, 20)])
    both('c', [(4, 15)], [(4, 15)], [(4, 12, 12)], [(4, 12, 12)])
    both('d', [(11, 16)], [(4, 16)], [(11, 6, 6)], [(4, 30, 5), (9, 8, 8)])
    both('e', [], [(4, 9)], [], [(4, 10, 3), (7, 20, 3)])
    both('f', [(7, 23)], [(4, 23)], [(7, 17, 17)], [(4, 20, 20)])
    both('g', [(6, 9)], [(4, 9)], [(6, 4, 4)], [(4, 6, 6)])
    both('h', [], [], [], [])
    for name in 'ijkl':  # the longer one wins in either order of their turns, and each keeps its own move time
        one = [(8, 19)], [(8, 12, 12)]
        two = [(6, 19)], [(6, 14, 14)]
        (h1, c1), (h2, c2) = (one, two) if name in 'ik' else (two, one)
        both(name, h1, h2, c1, c2)
    both('m', [(15, 18)], [(11, 18)], [(15, 4, 4)], [(11, 8, 8)])
    both('n', [(5, 10)], [(5, 10)], [(5, 6, 6)], [(5, 6, 6)], None, None)
    c.walks(1, v1, 1)
    c.walks(2, -1 / c.units(1), 1)  # 1120 is P1's: its velocity is in P1's units
    c.from_to(2, 'state', (0, 1120))
    both('o', [(4, 23)], [(4, 23)], [(4, 20, 20)], [(4, 20, 20)])
    both('p', [(4, 13)], [(4, 13)], [(4, 10, 10)], [(4, 10, 10)])
    level = [(4 + i, 12, 1) for i in range(8)]  # the pause waits for the super pause's 8 ticks
    both('q', [(7, 23)], [(4, 23)], level + [(12, 12, 12)], level + [(12, 12, 12)])
    both('r', [(4, 11), (15, 23)], [(4, 23)], [(4, 8, 8), (15, 9, 9)], level + [(12, 12, 12)])
    # s: hit in a pause, shaken for 10
    both('s', [(33, 43)], [(4, 8), (19, 43)], [(33, 11, 11)], [(4, 40, 5), (19, 25, 25)], 0, None)
    c.from_to(1, 'hitpause', (7, 0), (8, 4), (9, 3), (10, 2), (11, 1), (12, 0))
    c.from_to(2, 'shake', (8, 10), (9, 9), (10, 8), (11, 7), (12, 6), (13, 5), (14, 4), (15, 3), (16, 2), (17, 1), (18, 0), (44, None))
    c.from_to(2, 'state', (0, 500), (8, 5000), (44, 5001), (50, None))
    c.from_to(2, 'life', (0, 1000), (9, 1000 - c.hurt(2, 40)))
    c.eq(2, 9, 24, 500)
    # t: hit twice, not shaken
    both('t', [(29, 43)], [(4, 43)], [(29, 15, 15)], [(4, 40, 40)], 0, None)
    c.from_to(1, 'hitpause', (0, 0))
    c.from_to(2, 'state', (0, 500), (8, 5000), (44, 5001), (50, None))
    c.from_to(2, 'life', (0, 1000), (44, 1000 - c.hurt(2, 40) - c.hurt(2, 60)))
    c.eq(2, 44, 24, 5000)  # hit again before its first turn in 5000: PrevStateNo is 5000, and not 500
    # u: a super pause inside a pause
    both('u', [(13, 24), (46, 55)], [(4, 8), (19, 24), (29, 55)], [(13, 12, 12), (46, 10, 10)], [(4, 40, 5), (19, 6, 6), (29, 27, 27)], 0, None)
    c.walks(2, -1 / c.units(1), 9)
    c.from_to(2, 'state', (0, 500), (8, 1121))
    # v, w: p2defmul
    both('v', [(6, 7), (17, 17)], [(6, 7), (17, 17)], [(6, 2, 2), (17, 1, 1)], [(6, 2, 2), (17, 1, 1)], 0, None)
    a = c.hurt(2, 60)
    b = a + c.hurt(2, 60, 1.5)
    c.from_to(2, 'life', (0, 1000), (1, 1000 - a), (13, 1000 - b), (24, 1000 - b - c.hurt(2, 60, 3.75)))
    both('w', [(1, 2), (13, 13)], [(1, 2), (13, 13)], [(1, 2, 2), (13, 1, 1)], [(1, 2, 2), (13, 1, 1)], 0, None)
    b = 2 * a + c.hurt(2, 60, 1.5)
    c.from_to(2, 'life', (0, 1000), (3, 1000 - a), (9, 1000 - 2 * a), (18, 1000 - b), (94, 1000 - b - a))
    # x, y, z: the caller walks into the attack of the one that is held
    both('x', [], [(4, 23)], [], [(4, 20, 20)], None, 0)
    c.from_to(1, 'state', (0, 450), (24, 5000), (25, None))
    for n in range(24):
        c.eq(1, n, 'x', float(-100 + 5 * max(0, min(n, 9) - 3)))
    c.from_to(1, 'life', (0, 1000), (25, 1000 - c.hurt(1, 40)))
    c.from_to(2, 'hitpause', (23, 0), (24, 2), (25, 1), (26, 0))
    both('y', [], [(4, 23)], [], [(4, 20, 20)], None, None)
    h = 6 if c.a == 1 else 5  # the attacker of p67s walks twice as fast in the world, and reaches it a tick sooner
    c.from_to(1, 'state', (0, 451), (h, 5000), (h + 1, None))
    c.from_to(1, 'life', (0, 1000), (h + 1, 1000 - c.hurt(1, 40)))
    c.from_to(2, 'hitpause', (h - 1, 0), (h, 3), (24, 2), (25, 1), (26, 0))
    c.from_to(1, 25, (0, 0), (h + 1, 1), (32, 0))
    for n in range(46):
        c.eq(2, n, 'x', 60.0 - v2 * (min(n, 3) + 1 + max(0, n - 26)))
        if n > h:
            c.eq(1, n, 'x', -v2 * (4 + max(0, min(n, 31) - 26)))
        else:
            c.eq(1, n, 'x', float(-100 + 5 * max(0, n - 3)))
    both('z', [], [(4, 8)], [], [(4, 20, 5)], None, 0)
    c.from_to(1, 'state', (0, 452), (8, 5000), (9, None))
    c.from_to(1, 'life', (0, 1000), (9, 1000 - c.hurt(1, 40)))
    c.from_to(2, 'hitpause', (7, 0), (8, 3), (9, 2), (10, 1), (11, 0))
    # A, B: the one held guards, or not
    for name, state, life in (('A', 150, 1000), ('B', 5000, 1000 - c.hurt(2, 40))):
        both(name, [(28, 33)], [(4, 6), (13, 33)], [(28, 6, 6)], [(4, 30, 3), (13, 21, 21)], 0, None)
        c.from_to(1, 'state', (0, 453), (6, 454))
        c.from_to(1, 'hitpause', (5, 0), (6, 4), (7, 3), (8, 2), (9, 1), (10, 0))
        c.from_to(2, 'state', (6, state), (34, None))
        c.say(2, 34, 'state changed', True, c.get(2, 34, 'state') != state)
        c.from_to(2, 'life', (0, 1000), (7, life))
    for name, state, life in (('C', 5000, 1000 - c.hurt(1, 40)), ('D', 150, 1000)):
        both(name, [], [(4, 23)], [], [(4, 20, 20)], None, 0)
        c.eq(1, 7, 'life', 1000)
        c.from_to(1, 'state', (8, state), (9, None))
        c.from_to(1, 'life', (0, 1000), (9, life))
        c.from_to(2, 'hitpause', (7, 0), (8, 3), (24, 2), (25, 1), (26, 0))
    # G to K: a button pressed in the pause
    for name, kept in (('G', True), ('H', False), ('I', True), ('J', False), ('K', True)):
        both(name, [(4, 23)], [(4, 23)], [(4, 20, 20)], [(4, 20, 20)], 0, 0)
        c.from_to(2, 20, (0, 0), (24, int(kept)), (25, 0))
    both('L', [(14, 23)], [(4, 23)], [(14, 10, 10)], [(4, 20, 20)], None, 0)
    c.from_to(2, 'facing', (0, -1), (24, 1))
    c.from_to(1, 'facing', (0, 1))
    c.from_to(1, 'x', (0, -60.0), (6, 120.0))
    # M, N: a pause in a hit pause
    both('M', [(5, 10)], [(5, 10)], [(5, 6, 6)], [(5, 6, 6)], 0, None)
    c.from_to(1, 'hitpause', (0, 8), (1, 7), (2, 6), (3, 5), (4, 4), (11, 3), (12, 2), (13, 1), (14, 0))
    c.from_to(2, 'shake', (0, 12), (1, 11), (2, 10), (3, 9), (4, 8), (11, 7), (12, 6), (13, 5), (14, 4), (15, 3), (16, 2), (17, 1), (18, 0), (19, None))
    c.from_to(2, 'state', (0, 5000), (19, 5001), (25, None))
    both('N', [(12, 16)], [(5, 16)], [(12, 5, 5)], [(5, 12, 12)], 0, None)
    c.from_to(1, 'hitpause', (0, 8), (1, 7), (2, 6), (3, 5), (4, 4), (5, 3), (6, 2), (7, 1), (8, 0))
    c.from_to(2, 'shake', (4, 8), (17, 7), (18, 6), (19, 5), (20, 4), (21, 3), (22, 2), (23, 1), (24, 0), (25, None))
    c.from_to(2, 'state', (0, 5000), (25, 5001), (31, None))
    # O: the one held is pushed off its holder in a pause: by the whole overlap, 21 with vgpausea as the holder, else 22
    both('O', [(10, 21)], [(10, 21)], [(10, 12, 12)], [(10, 12, 12)], None, None)
    d = 21 if c.a == 1 else 22
    for n in range(3, 31):
        k = max(0, min(n, 9) - 6) + max(0, min(n, 24) - 21)
        c.eq(1, n, 'x', -60.0 - d / 2 * k)
        c.eq(2, n, 'x', -60.0 - d / 2 * k + 5 + (d if 7 <= n <= 24 else 0))
    even = [(n, n) for n in range(4, 21, 2)], [(n, 1, 1) for n in range(4, 21, 2)]
    both('P', even[0], even[0], even[1], even[1])
    both('Q', [(n, n) for n in (5, 8, 11, 14)], [(n, n + 1) for n in (4, 7, 10, 13)], [(n, 1, 1) for n in (5, 8, 11, 14)],
         [(m, 1, 1) for n in (4, 7, 10, 13) for m in (n, n + 1)])
    # R: HitAdd
    both('R', [], [], [], [], 0, None)
    for var in (21, 22):
        c.from_to(1, var, (1, 1), (4, 4), (6, 3), (71, 7))
    # S: the spark, the sound, the power
    both('S', [(4, 33), (35, 38)], [(4, 33), (35, 38)], [(4, 30, 30), (35, 4, 4)], [(4, 30, 30), (35, 4, 4)], 0)
    c.from_to(1, 'power', (0, 0), (3, 250), (34, 200))
    c.from_to(1, 23, (0, 0))
    for n in range(c.last + 1):
        key = (1, c.t0 + n)
        c.say(1, n, 'explods', [(0, -1, 100)] if 3 <= n <= 32 else [(0, -1, 5)] if 34 <= n <= 38 else [], c.tr.x[key])
        c.say(1, n, 'sounds', [(1, 's1,1')] if n == 3 else [(1, 'f20,0')] if n == 34 else [], c.tr.z[key])
    # T: NotHitBy's time waits
    both('T', [(32, 33)], [(4, 33)], [(32, 2, 2)], [(4, 30, 30)], 0, None)
    c.from_to(2, 'state', (0, 555), (42, 5000), (43, None))
    # E, F: the corner
    f = .85 if c.a == 1 else .7
    for name in 'EF':
        c.case(name)
        c.held(1)
        c.held(2, (65, 74))
        c.column(1)
        c.column(2, (65, 10, 10))
        push = 6.0
        for n in range(61, c.last + 1):
            step = 0.0
            if n >= 63 and not (name == 'E' and 65 <= n <= 74):
                step, push = push, push * f
                if push < c.units(1):
                    push = 0.0
            c.say(1, n, 'step', -step / c.units(1), c.get(1, n, 'x') - c.get(1, n - 1, 'x'))


def round_run(c):
    tr = c.tr
    def start(state, rnd):
        return min(t for (r, t), e in tr.at.items() if r == rnd and e[1]['state'] == state)
    c.name, c.round = 'round 1', 1
    c.t0 = start(495, 1)
    c.last = 13
    c.held(1, (6, 7))
    c.held(2, (6, 7))
    c.from_to(2, 'life', (0, 1000), (1, 1000 - c.hurt(2, 10)), (13, 0))
    over = min(t for (r, t), s in tr.state.items() if r == 1 and s == 3)
    call = next(t for (r, t), e in sorted(tr.at.items()) if r == 1 and e[1]['var'].get(52, 0) == 400)
    last = max(t for r, t in tr.at if r == 1)
    print(f'round 1: over from tick {over}, the pause called on {call}, the last tick {last}')
    c.t0 = call
    c.say(1, 0, 'round held until the pause', True, last > call)
    c.say(1, 0, 'round over soon after', True, last < call + 200)
    c.name, c.round, c.t0 = 'round 2', 2, 0
    first = min(t for r, t in tr.at if r == 2)
    c.t0 = first
    for n in range(1, 100):
        for p in (1, 2):
            c.say(p, n, 'turn', 1, c.turn(p, n))
            c.eq(p, n, 'pausetime', 0)
    c.t0 = start(496, 2)
    c.last = 26
    c.held(1)
    c.held(2, (6, 25))
    c.column(1)
    c.column(2, (6, 20, 20))
    c.from_to(2, 'life', (0, 1000), (1, 1000 - c.hurt(2, 60)), (26, 0))
    for n in range(26):
        c.say(2, n, 'round state', 2, tr.state[(2, c.t0 + n)])


def picture_run(c):
    c.round, c.last = 1, 40
    for c.name, c.t0, first, apart in (('U', 204, 10, 22), ('V', 264, 11, 10)):
        for p in (1, 2):
            c.held(p, (first, first + 11))
            c.column(p, (first, 12, 12))
        for n in range(c.last + 1):
            x = [c.get(p, n, 'x') for p in (1, 2)]
            c.say(1, n, 'apart', 31.0 if n >= apart else 10.0, x[1] - x[0])



def width_run(c):
    c.round, c.last = 1, 40
    c.name, c.t0 = 'W', 204
    c.held(1)
    c.held(2, (10, 21))
    for n in range(1, c.last + 1):
        x = [c.get(p, n, 'x') for p in (1, 2)]
        c.say(1, n, 'x', -100.0 if n < 14 else -25.5, x[0])
        c.say(2, n, 'x', 5.0 if n < 14 else 25.5, x[1])
        if n > 1:
            c.eq(1, n, 26, 135 if n < 15 else 114)
    both_states(c)
    c.name, c.t0 = 'N', 264
    for p in (1, 2):
        c.held(p, (11, 22))
    both_states(c)


def both_states(c):
    for p in (1, 2):
        for n in range(1, c.last + 1):
            for v in (27, 28):
                c.say(p, n, f'var({v})', c.get(p, n - 1, v) + 1, c.get(p, n, v))


run, path = sys.argv[1:3]
c = Check(Trace(path), 2 if run == 'p67s' else 1)
{'p67t': round_run, 'p67u': picture_run, 'p67v': width_run}.get(run, main_run)(c)
print(f'{run}: {c.done} checks, {c.bad} differ')
sys.exit(c.bad != 0)
