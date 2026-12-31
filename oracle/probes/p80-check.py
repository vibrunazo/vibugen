#!/usr/bin/env python3
"""Probe 80's expectation as data (p80-helper.md), written for vibugen before any run and corrected after it where the page says so, and its
comparison with a trace of the headless build.

    p80-check.py <p80, p80x or p80k> <headless trace>

T is a case's first tick, and every tick below counts from it. In p80 player 1, who makes the helpers, is the IKEMEN GO character at
localcoord 320; in p80x the WinMUGEN one at 640: `u`, 2 there, turns the lengths below into its own. It prints what differs, then a count.
"""
import math
import re
import sys

T0, STEP = 204, 50
NAMES = 'ABCDEFGHIJKLMNOPQR'
ME, HE = 56, 57  # the players' ids
FIRST = 58  # the first helper's: the next after the players'
# what state +1 keeps
(NUM, NUM7, NUM8, IS, IS7, IS8, PARENT, ROOT, ANY, H7, H8, HIS_NUM, P2, ID, XSCALE, YSCALE, HEIGHT, HEADX, HEADY, MIDX, MIDY, FRONT, SHADOW, DOSCALE, EXPLODS, EXPLODS3, PARENT3, ROOT3, LIFEMAX, POWER) = range(10, 40)


class Trace:
    def __init__(self, path):
        self.at, self.cam, self.rounds, self.pal, self.explods = {}, {}, {}, {}, {}
        n = None
        for l in open(path, encoding='utf-8', errors='replace'):
            f = l.split()
            if not f:
                continue
            if f[0] == 'T':
                n = len(self.at) and self.first + len(self.at) or int(f[1])  # the ticks count on from round to round
                if not self.at:
                    self.first = n
                self.at[n], self.cam[n], self.rounds[n], self.pal[n], self.explods[n] = {}, float(f[6]), int(f[4]), {}, []
            elif n is None:
                continue
            elif f[0] == 'E':
                self.at[n][int(f[3])] = dict(player=int(f[4]), helper=int(f[5]), owner=int(f[6]), state=int(f[7]), type=f[8], move=f[9], life=int(f[16]), power=int(f[17]), ctrl=int(f[18]),
                                             facing=int(float(f[19])), var={}, fvar={})
            elif f[0] == 'W':
                e = self.at[n].get(int(f[1]))
                if e is not None:
                    e['x'], e['y'] = float(f[3]), float(f[5])
                    e['var'] = {int(k): int(v) for k, v in re.findall(r'(\d+)=(-?\d+)', l[l.index(' vars {'):l.index(' fvars {')])}
                    e['fvar'] = {int(k): float(v) for k, v in re.findall(r'(\d+)=([-\d.e]+)', l[l.index(' fvars {'):l.index(' sysvars {')])}
            elif f[0] == 'L':
                self.pal[n][int(f[1])] = ' '.join(f[2:])
            elif f[0] == 'X':
                self.explods[n].append((int(f[2]), int(f[3])))


bad = done = 0


def say(name, n, what, want, got):
    global bad, done
    done += 1
    if want != got and not (isinstance(want, float) and isinstance(got, float) and abs(want - got) < 0.01):
        bad += 1
        if bad <= 40:
            print(f'{name}: T + {n}, {what}: expected {want}, got {got}')


class Case:
    def __init__(self, tr, name, t0, u):
        self.tr, self.name, self.t0, self.u = tr, name, t0, u

    def at(self, n, who):
        return self.tr.at[self.t0 + n].get(who)

    def say(self, n, what, want, got):
        say(self.name, n, what, want, got)

    def var(self, n, who, **want):
        """The variables of one at the end of a tick, by the names above or as v40"""
        e = self.at(n, who)
        for k, v in want.items():
            i = int(k[1:]) if k[0] == 'v' else globals()[k]
            self.say(n, f'{who} {k}', v, None if e is None else e['var'].get(i, 0))

    def there(self, first, last, **ids):
        """Which helpers there are, by id, over the case: each from its first tick to its last, both named"""
        got = {}
        for n in range(first, last + 1):
            for i, e in self.tr.at[self.t0 + n].items():
                if e['helper']:
                    got.setdefault(i, []).append(n)
        self.say(first, 'the helpers and their ticks', {int(k[1:]): list(range(a, b + 1)) for k, (a, b) in ids.items()}, got)

    def place(self, n, who, x, y, facing=None):
        """x and y in the units of a 320 screen; the helpers and player 1 have one scale"""
        e = self.at(n, who)
        self.say(n, f'{who} at', (round(x, 2), round(y, 2)), None if e is None else (round(e['x'] / self.u, 2), round(e['y'] / self.u, 2)))
        if facing is not None:
            self.say(n, f'{who} faces', facing, None if e is None else e['facing'])

    def x1(self, n):
        return self.at(n, ME)['x'] / self.u

    def y1(self, n):
        return self.at(n, ME)['y'] / self.u

    def f1(self, n):
        return self.at(n, ME)['facing']


def one(c, i, first=0):
    """Case A, in either round, with the id its helper has"""
    c.there(first, 40, **{f'h{i}': (0, 19)})
    for n in range(20):
        c.place(n, i, -60 + 30 + 1.5 * (n + 1), -10, 1)
        c.var(n, i, v40=n, v44=0, NUM=1, NUM7=1, NUM8=0, IS=1, IS7=1, IS8=0, PARENT=ME, ROOT=ME, ANY=i, H7=i, H8=0, HIS_NUM=0, P2=HE, ID=i, LIFEMAX=1000, POWER=1000 if c.name == 'A' else c.at(n, ME)['power'])
        c.var(n, HE, NUM=0, IS=0, PARENT=0, ROOT=0, ANY=0, HIS_NUM=1, P2=ME)
    c.var(0, ME, v41=1, v42=1, v43=1500)
    for n in range(24):
        c.var(n, ME, NUM=int(n <= 20), NUM7=int(n <= 20), NUM8=0, IS=0, IS7=0, PARENT=0, ROOT=0, ANY=i if n <= 20 else 0, H7=i if n <= 20 else 0, P2=HE)
    c.say(3, 'it has control and is idle', (1, 'S', 'I', ME), (lambda e: (e['ctrl'], e['type'], e['move'], e['owner']))(c.at(3, i)))


def everywhere(c, i):
    ids = {}
    for t0, f in ((0, 1), (6, -1), (14, 1), (20, -1)):
        mine = 1 if t0 < 12 else -1
        left, right = c.tr.cam[c.t0 + t0 - 1] - 160, c.tr.cam[c.t0 + t0 - 1] + 160  # the camera as the tick before left it
        for k, (x, y, facing) in enumerate(((-60 + 10 * mine, -20, f * mine), (60 - 11, -21, -f), ((right if mine > 0 else left) + 12 * mine, -22, f * mine), ((left if mine > 0 else right) + 13 * mine, -23, f * mine),
                                            (left + 14, -24, f), (right + 15, -25, f))):
            c.place(t0, i, x, y, facing)
            c.place(t0 + 2, i, x, y, facing)
            ids[f'h{i}'] = (t0, t0 + 2)
            i += 1
    c.there(0, 40, **ids)


def sizes(c, i):
    own = c.at(0, ME)['var']
    c.there(0, 40, **{f'h{i}': (0, 7), f'h{i + 1}': (0, 2), f'h{i + 2}': (2, 4)})
    mine = dict(XSCALE=500, YSCALE=750, HEIGHT=25, HEADX=-3, HEADY=-44, MIDX=-4, MIDY=-33, FRONT=22, SHADOW=2, DOSCALE=1)
    c.var(3, i, **mine)
    c.var(3, i + 2, **{**mine, 'HEIGHT': 26})
    c.var(2, i + 1, XSCALE=1000, YSCALE=1000, HEIGHT=60 * c.u, HEADX=-6, HEADY=-90 * c.u, MIDX=-7, MIDY=-60 * c.u, FRONT=own[FRONT], SHADOW=0, DOSCALE=0)
    c.var(3, ME, XSCALE=1000, YSCALE=1000, HEIGHT=60 * c.u, HEADX=-5 * c.u, HEADY=-90 * c.u, MIDX=-5 * c.u, MIDY=-60 * c.u, SHADOW=0, DOSCALE=0)
    c.place(3, i + 2, -60 + 30 + 10, 0, 1)


def family(c, i):
    a, b, d, e = i, i + 1, i + 2, i + 3
    c.there(0, 40, **{f'h{a}': (0, 4), f'h{b}': (1, 12), f'h{d}': (3, 5), f'h{e}': (8, 10)})
    for n, who, parent, theirs in ((2, a, ME, 102), (2, b, a, 202), (4, b, a, 204), (4, d, a, 204), (5, d, a, 205), (6, b, 0, 0), (12, b, 0, 0), (8, e, b, 307), (10, e, b, 309)):
        c.var(n, who, PARENT=parent, ROOT=ME, PARENT3=theirs, ROOT3=100 + n)
    for n, num, num8, any_, first8 in ((0, 1, 0, a, 0), (2, 2, 1, a, b), (4, 3, 2, a, b), (5, 3, 2, a, b), (6, 2, 2, b, b), (7, 1, 1, b, b), (9, 2, 1, b, b), (14, 0, 0, 0, 0)):
        c.var(n, ME, NUM=num, NUM8=num8, ANY=any_, H8=first8)
    c.place(4, b, -60 + 30 + 10, 0, 1)
    c.place(4, d, -60 + 30 - 10, 0, 1)
    c.place(9, e, -60 + 30 + 10 + 20, 0, 1)


def at_once(c, i):
    c.there(0, 40, **{f'h{i + 2}': (2, 4)})
    for n, num7, num in ((0, 1, 1), (1, 1, 1), (2, 0, 1), (4, 1, 2), (5, 0, 1), (6, 0, 0)):
        c.var(n, ME, NUM7=num7, NUM=num)
    for n, v in ((0, 1), (1, 2), (3, 2), (4, 3), (6, 3)):
        c.var(n, ME, v45=v, v46=0)


def held(c, i):
    a, b, d, e = i, i + 1, i + 2, i + 3
    c.there(0, 40, **{f'h{k}': (0, 17) for k in (a, b, d, e)})
    for n in range(18):
        x, y, f = c.x1(n), c.y1(n), c.f1(n)
        c.place(n, a, x + 20 * f, y - 30, f)
        m = min(n, 9)
        c.place(n, b, c.x1(m) - 20 * c.f1(m), c.y1(m), -c.f1(m))
        m = min(n, 13)
        c.place(n, d, c.x1(m) + 8 * c.f1(m), c.y1(m) - 8, 1)
        m = min(n, 5)
        c.place(n, e, c.x1(m) + 12 * c.f1(m), c.y1(m), 1)
    c.say(17, 'player 1 has moved, and turned', (-1, True), (c.f1(17), c.x1(7) - c.x1(1) > 15))


def held_twice(c, i):
    a, b, d = i, i + 1, i + 2
    c.there(0, 40, **{f'h{a}': (0, 8), f'h{b}': (1, 16), f'h{d}': (1, 18)})
    for n in range(1, 17):
        m = min(n, 12)
        c.place(n, b, c.x1(m) + 6, -50, -1)
    for n in range(1, 19):
        m = min(n, 8)
        c.place(n, d, -30 + 8, -8 - 2 * max(0, m - 1), 1)
    c.var(8, d, PARENT=a)
    c.var(10, d, PARENT=0, ROOT=ME)


def pushed(c, i):
    c.there(0, 9, **{f'h{i}': (0, 9), f'h{i + 1}': (6, 8)})
    for n in range(18):
        c.place(n, i, c.x1(n) + 20 * c.f1(n), c.y1(n) - 30)
    c.say(12, 'player 1 was pushed back', True, c.x1(12) < c.x1(5) - 2)
    for n in range(6, 9):
        c.place(n, i + 1, c.x1(5) + 20, 0)


def theirs(c, i):
    c.there(0, 40, **{f'h{i}': (0, 5), f'h{i + 1}': (1, 8)})
    for n, v, f in ((0, 0, 0.0), (1, 11, 1.5), (2, 15, 1.75), (3, 19, 1.75), (9, 19, 1.75)):
        c.var(n, ME, v47=v, v48=0)
        c.say(n, 'its fvar(5)', f, c.at(n, ME)['fvar'].get(5, 0.0))
    for n in range(1, 6):
        c.var(n, i, v48=n)


def keys(c, i):
    c.there(0, 39, **{f'h{i + k}': (0, 39) for k in range(5)})
    for n in (0, 5, 30):
        for k, (two, three, one_) in enumerate(((0, 0, 0), (0, 0, 1), (1, 0, 0), (0, 1, 0), (1, 1, 1))):
            c.var(n, i + k, v5=two * (n + 1), v6=three * (n + 1), v7=one_ * (n + 1))
    for k in range(5):
        c.var(30, i + k, v49=6 if k in (1, 4) else 0, v50=0)  # with no keyctrl 1 no command is read; with it the walk begins in the tick holdfwd is
        for n in (9, 12, 20, 21):
            e = c.at(n, i + k)
            c.say(n, f'{i + k} is in', 20 if k in (1, 4) and 10 <= n <= 20 else 1514 if k not in (1, 4) or n < 10 else 0, e and e['state'])


def pause(c, i):
    """K and L: held from T + 4 to T + 15"""
    def time(n, made, moves):
        t = n - made
        inside = range(max(4, made), 16)  # the ticks it could be held on
        free = [m for m in inside][:moves]
        return t - len([m for m in inside if m not in free and m <= n])
    for k, made, moves, last in ((0, 0, 0, 25), (1, 0, 5, 20), (2, 6, 1, 28), (3, 6, 3, 26)):
        for n in range(made, last + 1):
            c.var(n, i + k, v40=time(n, made, moves))
    c.there(0, 40, **{f'h{i}': (0, 25), f'h{i + 1}': (0, 20), f'h{i + 2}': (6, 28), f'h{i + 3}': (6, 26)})


def full(c, i):
    for n in range(40):
        made, over = min(4 * (n + 1), 56), 0 if n < 19 else min(4 * (n - 18), 56)
        c.var(n, ME, NUM=made - over)
    c.there(0, 40, **{f'h{i + k}': (k // 4, k // 4 + 17) for k in range(56)})


def palette(c, i):
    for n in range(18):
        pal = c.tr.pal[c.t0 + n]
        c.say(n, "the first's palette effect is its parent's", pal[ME], pal.get(i))
        c.say(n, "player 1's runs", 2 <= n <= 7, pal[ME].startswith('enable true'))
        c.say(n, "the second's runs", 4 <= n <= 11, pal.get(i + 1, '').startswith('enable true'))


def explods(c, i):
    c.there(0, 40, **{f'h{i}': (0, 9)})
    for n in range(35):
        c.say(n, 'the explods', sorted([(3, ME)] * (1 <= n <= 5) + [(3, i)] * (1 <= n <= 25) + [(4, i)] * (2 <= n <= 26)), sorted(c.tr.explods[c.t0 + n]))
    for n in range(10):
        c.var(n, ME, EXPLODS=int(1 <= n <= 5), EXPLODS3=int(1 <= n <= 5))
        c.var(n, i, EXPLODS=int(n >= 1) + int(n >= 2), EXPLODS3=int(n >= 1))


def order(c, i):
    a, b, d, e = i, i + 1, i + 2, i + 3  # idle, attacks, hurt, idle
    for n in range(12):
        for who in (ME, a, b, d, e):
            c.var(n, who, v51=n + 1)
        c.var(n, ME, v52=n + 1 if n else 0)
        c.var(n, a, v52=n + 1, v53=n + 1)
        c.var(n, b, v52=n if n else 1, v53=n if n else 1)
        c.var(n, d, v52=n + 1, v53=n + 1)
        c.var(n, e, v52=n + 1, v53=n + 1)


def life(c, i):
    c.there(0, 40, **{f'h{i}': (0, 9), f'h{i + 1}': (2, 7)})
    for n, p in ((0, 1000), (1, 1150), (2, 1150), (3, 1110), (12, 1110)):
        c.say(n, "player 1's power", p, c.at(n, ME)['power'])
    c.var(4, i + 1, v55=1110, POWER=1110)
    for n, l, alive in ((2, 1000, 1), (3, 700, 1), (5, 0, 1), (6, 0, 0), (9, 0, 0)):
        c.say(n, 'its life', l, c.at(n, i)['life'])
        c.var(n, i, v54=alive)
    c.say(6, 'it stays in its state, with no control', (1525, 0), (lambda e: (e['state'], e['ctrl']))(c.at(6, i)))
    c.say(4, "its helper's life", 1000, c.at(4, i + 1)['life'])


def blow(c, i):
    c.say(2, "the other's life", 1000, c.at(2, HE)['life'])
    c.say(3, "the other's life", 940, c.at(3, HE)['life'])


CASES = dict(A=(one, 1), B=(everywhere, 24), C=(sizes, 3), D=(family, 4), E=(at_once, 4), F=(held, 4), G=(held_twice, 3), H=(pushed, 2), I=(theirs, 2), J=(keys, 5), K=(pause, 4), L=(pause, 4), M=(full, 56), N=(palette, 2),
             O=(explods, 1), P=(order, 4), Q=(life, 2), R=(blow, 1))


def main():
    run, tr = sys.argv[1], Trace(sys.argv[2])
    u = 2 if run == 'p80x' else 1
    if run == 'p80k':
        c = Case(tr, 'k', T0, u)
        c.there(0, 30, h58=(0, 30), h59=(0, 30))
        c.say(6, "the other's life", 0, c.at(6, HE)['life'])
        second = min(n for n, r in tr.rounds.items() if r == 2)
        begins = next(n for n in sorted(tr.at) if n >= second and tr.at[n][ME]['state'] == 400)
        say('k', second, 'no helper and no explod of theirs is left', ([], []), ([(n, i) for n in range(second, begins) for i, e in tr.at[n].items() if e['helper']], [x for n in range(second, begins) for x in tr.explods[n] if x[0] == 3]))
        one(Case(tr, 'k, A again', begins, u), FIRST + 2)  # the ids go on from the first round's
    else:
        i = FIRST
        for k, name in enumerate(NAMES):
            check, made = CASES[name]
            check(Case(tr, name, T0 + STEP * k, u), i)
            i += made
    print(f'{run}: {done - bad} of {done} as expected')
    return bad > 0


sys.exit(main())
