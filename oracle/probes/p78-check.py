#!/usr/bin/env python3
"""Probe 78's expectation as data (p78-projectile.md), written for vibugen before any run, and its comparison with a trace of the
headless build.

    p78-check.py <p78, p78x or p78k> <headless trace>

T is a case's first tick, and every tick below counts from it. In p78 player 1, who fires, is the IKEMEN GO character at localcoord 320; in
p78x the WinMUGEN one at 640: `win` is 1 there, and `u`, 2, turns the lengths below into its own. It prints what differs, then a count.
"""
import re
import sys

T0, STEP = 204, 50
NAMES = 'A B C D E F G H I J K L M N O P Q R S T U V W X Y Z AA AB AC AD AE AF AG'.split()
# what state +1 keeps, from var(10) on
HIT7, HIT8, HIT0, GUARD7, GUARD8, CONTACT7, CONTACT8, CONTACT0, CANCEL7, NUM, NUM7, NUM8, OLDHIT, OLDGUARD, OLDCONTACT, BOLAS = range(10, 26)
MOVEHIT, MOVECONTACT = 30, 31


class Trace:
    def __init__(self, path):
        self.at, self.cam, self.proj, self.hits, self.rounds = {}, {}, {}, {}, {}
        n = None
        for l in open(path, encoding='utf-8', errors='replace'):
            f = l.split()
            if not f:
                continue
            if f[0] == 'T':
                n = len(self.at) and self.first + len(self.at) or int(f[1])  # the ticks count on from round to round
                if not self.at:
                    self.first = n
                self.at[n], self.cam[n], self.proj[n], self.hits[n], self.rounds[n] = {}, float(f[6]), [], [], int(f[4])
            elif n is None:
                continue
            elif f[0] == 'E' and f[5] == '0':  # not a helper's
                self.at[n][int(f[4])] = dict(id=int(f[3]), owner=int(f[6]), state=int(f[7]), type=f[8], move=f[9], life=int(f[16]), power=int(f[17]), stop=int(f[20]),
                                             targets=int(f[23]), var={})
            elif f[0] == 'W':
                e = next((e for e in self.at[n].values() if e['id'] == int(f[1])), None)
                if e is None:
                    continue
                e['x'], e['y'] = float(f[3]), float(f[5])
                e['var'] = {int(k): int(v) for k, v in re.findall(r'(\d+)=(-?\d+)', l[l.index(' vars {'):l.index(' fvars {')])}
            elif f[0] == 'J':
                self.proj[n].append((int(f[1]) + 1, int(f[2]), f[5], int(f[7]), float(f[9]), float(f[11])))
            elif f[0] == 'Z' and f[1] == 'hit':
                self.hits[n].append((int(f[2]), f[4], int(f[5]), int(f[7])))


bad = done = 0


def say(name, n, what, want, got):
    global bad, done
    done += 1
    if want != got:
        bad += 1
        if bad <= 30:
            print(f'{name}: T + {n}, {what}: expected {want}, got {got}')


class Case:
    def __init__(self, tr, name, t0, win):
        self.tr, self.name, self.t0, self.win, self.u = tr, name, t0, win, 1 + win

    def at(self, n, p):
        return self.tr.at[self.t0 + n][p]

    def var(self, n, p, *keys):
        return [self.at(n, p)['var'].get(k, 0) for k in keys]

    def cam(self, n):
        return self.tr.cam[self.t0 + n]

    def say(self, n, what, want, got):
        say(self.name, n, what, want, got)

    def x(self, n, p):  # a character's x in the units of a 320 screen
        return self.at(n, p)['x'] / (self.u if p == 1 else 3 - self.u)

    # The engine's own hits from T to T + 41, as (tick, projectile id, result), those of blows with id 'blow'; all of player 1's on player 2
    # but the ones listed in `back`
    def hits(self, *want, back=()):
        one, two = self.at(0, 1)['id'], self.at(0, 2)['id']
        got = [(n, h[2] if h[1] == 'proj' else 'blow', h[3], (h[0], ) == (one, )) for n in range(42) for h in self.tr.hits.get(self.t0 + n, [])]
        self.say(0, 'the hits', [(n, i, r, True) for n, i, r in want], [g for g in got if g[3]])
        self.say(0, "player 2's hits", list(back), [g[:3] for g in got if not g[3]])

    # Player p's projectiles with id i: on which ticks each status, and the hit pause after each
    def flight(self, i, first, last, p=1, status=None):
        got = {n: [j for j in self.tr.proj[self.t0 + n] if j[0] == p and j[1] == i] for n in range(42)}
        self.say(first, f'the ticks on which projectile {i} is there', list(range(first, last + 1)), [n for n in got if got[n]])
        for n, s in (status or {}).items():
            self.say(n, f'the status and the hit pause of projectile {i}', s, got[n][0][2:4] if got[n] else None)

    def where(self, n, i, x, y=None, p=1):
        j = next((j for j in self.tr.proj[self.t0 + n] if j[0] == p and j[1] == i), None)
        s = self.u if p == 1 else 3 - self.u
        self.say(n, f'where projectile {i} is', (x,) if y is None else (x, y), j and ((round(j[4] / s, 3),) if y is None else (round(j[4] / s, 3), round(j[5] / s, 3))))

    # One that hits on T + c and is removed by it: its status, its hit pause, and what it does to player 2 and the triggers
    def lands(self, c, first=0, pause=6, damage=40, to=5000, power=30, guarded=False):
        hold = max(0, pause - self.win)
        left = max(0, hold - 1)
        self.flight(7, first, c + left, status={c: ('hit', left)})
        self.say(c, "player 2's state", to, self.at(c, 2)['state'])
        self.say(c, "player 1 is not held", 0, self.at(c, 1)['stop'])
        self.say(c + 1, "player 2's life", 1000 - damage, self.at(c + 1, 2)['life'])
        self.say(c + 1, "player 1's power gained", power, self.at(c + 1, 1)['power'] - self.at(c, 1)['power'])
        yes, no = (GUARD7, HIT7) if guarded else (HIT7, GUARD7)
        self.say(c, 'the contact times on the tick itself, not started again yet', False, 0 in self.var(c, 1, yes, CONTACT0))
        for k in (1, 2, 3):
            self.say(c + k, 'ProjHitTime (or guarded), the other, ProjContactTime of 7, of 8 and of any', [k - 1, -1, k - 1, -1, k - 1],
                     self.var(c + k, 1, yes, no, CONTACT7, CONTACT8, CONTACT0))
            self.say(c + k, 'ProjContact = 1', [int(k == 1)], self.var(c + k, 1, OLDCONTACT))
            self.say(c + k, 'ProjHit(8) = 1, = 1, which is of any projectile', [int(k == 2 and not guarded)], self.var(c + k, 1, BOLAS))
            self.say(c + k, 'MoveHit and MoveContact', [0, 0], self.var(c + k, 1, MOVEHIT, MOVECONTACT))

    # One that reaches nobody and leaves by the screen's edge: gone on the tick after the first on which it is past it by `bound`
    def leaves(self, start, v, bound=40, p=1):
        n = 0
        while abs(start + v * (n + 1) - self.cam(n)) <= 160 + bound:
            n += 1
        self.hits()
        self.flight(7, 0, n, p)
        self.where(n, 7, start + v * (n + 1))
        self.say(n, "player 2's life", 1000, self.at(n, 2)['life'])


def p78(tr, win):
    c = {name: Case(tr, name, T0 + STEP * i, win) for i, name in enumerate(NAMES)}
    c['A'].hits((9, 7, 1))
    c['A'].lands(9)
    c['A'].where(8, 7, 42, -30)
    # B: guarded. Player 2 walks back until the projectile's axis is nearer than 90, and guards from the next tick on
    b = c['B']
    near = next(n for n in range(40) if b.x(n, 2) - (-60 + 8 * (n + 1)) < 90)
    meet = next(n for n in range(40) if -60 + 8 * (n + 1) + 6 > b.x(n, 2) - 10)
    b.say(near, "player 2's state on the tick the projectile comes near", 20, b.at(near, 2)['state'])
    b.say(near + 1, "player 2's state on the next", 120, b.at(near + 1, 2)['state'])
    b.hits((meet, 7, 2))
    b.lands(meet, pause=4, damage=10, to=150, power=15, guarded=True)
    # C, D: from the screen's edge behind player 1, wherever the camera is
    for name, side in (('C', -160), ('D', 160)):
        c[name].hits((20, 7, 1))
        c[name].lands(20, first=20)
        c[name].where(20, 7, round(c[name].cam(19) + side, 3), 0)
        c[name].say(19, 'the camera has moved', True, c[name].cam(19) > 0)
    e = c['E']
    e.hits((4, 7, 1))
    e.flight(7, 4, 34 - win, status={4: ('active', 5 - win), 34 - win: ('active', 0)})
    e.say(4, "player 2's state and whose it is", [1100, e.at(4, 1)['id']], [e.at(4, 2)['state'], e.at(4, 2)['owner']])
    e.say(5, "player 2's life, and player 1's power gained", [1, 0], [e.at(5, 2)['life'], e.at(5, 1)['power'] - e.at(4, 1)['power']])
    e.say(35 - win, 'NumProj, and NumProjID of 7 and 8, on the last tick and the next', [1, 1, 0, 0], e.var(35 - win, 1, NUM, NUM7, NUM8) + e.var(36 - win, 1, NUM))
    f, step = c['F'], 7 - win
    f.hits((4, 7, 1), (4 + step, 7, 1), (4 + 2 * step, 7, 1))
    f.say(5 + 2 * step, "player 2's life", 880, f.at(5 + 2 * step, 2)['life'])
    g = c['G']
    g.hits((4, 7, 1), (5, 8, 1))
    g.say(6, "player 2's life", 935, g.at(6, 2)['life'])
    g.say(5, 'ProjHitTime of 7, of 8 and of any', [0, -1, 0], g.var(5, 1, HIT7, HIT8, HIT0))
    g.say(6, 'ProjHitTime of 7, of 8 and of any', [-1, 0, 0], g.var(6, 1, HIT7, HIT8, HIT0))
    h = c['H']
    h.hits((4, 7, 1), (4, 8, 1))
    h.say(5, "player 2's life", 935, h.at(5, 2)['life'])
    h.say(5, 'ProjHitTime of 7, of 8 and of any', [-1, 0, 0], h.var(5, 1, HIT7, HIT8, HIT0))
    # I, J: two projectiles meet on T + 3, at -2 and 2; player 1's is held for 6 whatever its version, and goes on
    for name in 'IJ':
        i = c[name]
        i.hits((16, 7, 1))
        i.flight(7, 0, 3, p=2, status={3: ('cancel', 0)})
        i.flight(7, 0, 16 + 5 - win, status={2: ('active', 0), 3: ('active', 5), 8: ('active', 0), 16: ('hit', 5 - win)})
        i.where(3, 7, -2, -30)
        i.where(9, 7, -2, -30)
        i.where(10, 7, 5, -30)
        i.say(4, "player 2's ProjCancelTime and ProjContactTime of 7", [0, -1], i.var(4, 2, CANCEL7, CONTACT7))
        i.say(4, "player 1's ProjCancelTime of 7", [-1], i.var(4, 1, CANCEL7))
    c['K'].hits((9, 7, 1))
    c['K'].lands(9)
    c['L'].leaves(-30, 8)
    m = c['M']
    m.hits((4, 7, 1))
    m.say(20, "player 1's life", 1000, m.at(20, 1)['life'])
    c['N'].hits()
    c['N'].flight(7, 4, 13)
    c['O'].leaves(-30, 8)
    c['P'].hits((4, 7, 1))
    c['P'].flight(8, 14, 16)
    c['Q'].hits(*[] if win else [(4, 7, 1)])
    c['R'].hits((4, 7, 1))
    c['R'].say(4, "player 2's state", 5080, c['R'].at(4, 2)['state'])
    for name, result, life in (('S', 1, 952), ('T', 2, 988)):
        s = c[name]
        s.hits(*[(n, 7, result) for n in range(4, 16)])
        s.flight(7, 4, 15, status={n: ('active', 0) for n in range(4, 16)})
        s.say(9, 'how many there are', 1, len(tr.proj[s.t0 + 9]))
        s.say(16, "player 2's life", life, s.at(16, 2)['life'])
        s.say(10, 'ProjHitTime and ProjGuardedTime of 7', [0, -1] if result == 1 else [-1, 0], s.var(10, 1, HIT7, GUARD7))
    c['U'].hits((4, 7, 1), back=[(1, 'blow', 1)])
    c['U'].say(4, "both players' states", [5000, 5000], [c['U'].at(4, p)['state'] for p in (1, 2)])
    c['V'].hits((9, 7, 1))
    for name in 'WX':
        w = c[name]
        w.hits((19, 7, 1))
        for n, x in ((4, 10), (5, 10), (14, 10), (15, 18)):
            w.where(n, 7, x)
    for name, y in (('Y', -110), ('Z', 10)):
        c[name].hits()
        c[name].flight(7, 0, 3)
        c[name].where(3, 7, -30, y)
    c['AA'].hits()
    c['AA'].flight(7, 0, 11)
    c['AB'].hits((1, 7, 1))
    for n in range(1, 21):
        c['AB'].say(n, "player 1's x", 90, c['AB'].x(n, 1))
    a = c['AC']
    a.hits()
    for i, x in enumerate((-50, 50, a.cam(3) + 170, a.cam(3) - 150, a.cam(3) - 150, a.cam(3) + 170)):
        a.flight(11 + i, 4, 8)
        a.where(4, 11 + i, round(x, 3), -20)
    c['AD'].leaves(-30, -12, bound=20)
    c['AE'].hits((4, 'blow', 1), (4, 7, 1))
    c['AE'].say(5, "player 2's life", 860, c['AE'].at(5, 2)['life'])
    for name, state, life in (('AF', 575, 1000), ('AG', 5000, 960)):
        o = c[name]
        o.hits((9, 7, 1))
        o.say(9, "player 2's state", state, o.at(9, 2)['state'])
        o.say(10, "player 2's life", life, o.at(10, 2)['life'])
        o.say(9, "player 1's targets", int(state == 5000), o.at(9, 1)['targets'])


def p78k(tr):
    k = Case(tr, 'k', T0, 0)
    k.hits((9, 7, 1))
    k.say(10, "player 2's life", 0, k.at(10, 2)['life'])
    two = min(n for n in tr.rounds if tr.rounds[n] == 2)
    k.say(two - 1 - T0, 'the slow one, on the last tick of the round', [(1, 8, 'active')], [j[:3] for j in tr.proj[two - 1]])
    a = min(n for n in tr.rounds if tr.rounds[n] == 2 and tr.at[n][1]['state'] == 400)
    k.say(two - T0, 'projectiles from the second round\'s first tick to its case A', 0, sum(len(tr.proj[n]) for n in range(two, a)))
    k.say(two - T0, 'ProjHitTime of any, there', [-1], sorted({tr.at[n][1]['var'].get(HIT0, 0) for n in range(two, a) if tr.at[n][1]['var']}))
    r = Case(tr, 'k, the second round', a, 0)
    r.hits((9, 7, 1))
    r.lands(9)


if __name__ == '__main__':
    run, tr = sys.argv[1], Trace(sys.argv[2])
    p78k(tr) if run == 'p78k' else p78(tr, int(run == 'p78x'))
    print(f'{run}: {done} checks, {bad} differ')
    sys.exit(bool(bad))
