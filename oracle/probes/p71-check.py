#!/usr/bin/env python3
"""Probe 71's expectation as data (p71-reversaldef.md), written for vibugen before any run, and its comparison with a trace of the
headless build.

    p71-check.py <p71, p71x or p71k> <headless trace>

A case is a reversal (`rev`), a blow that lands (`hit`), or nothing at all (`none`), each on a tick after the case's first. It prints what
differs, then a count.
"""
import re
import sys

T0, STEP = 204, 40
NAMES = 'A B C D E F G H I J K L M N O P Q R S T U V W X Y Z AA AB AC'.split()
T = {c: T0 + STEP * i for i, c in enumerate(NAMES)}
TO, STRIKE, PULL, SLOT, OWN, HOLD, THROWN = 570, 571, 572, 573, 574, 575, 1100
REVERSED, TARGETS, HIT, CONTACT, COUNT, PREV, ATTR, BOUND, FALL = range(10, 19)  # what state +1 keeps


class Trace:
    def __init__(self, path):
        self.at = {}
        key = None
        for l in open(path, encoding='utf-8', errors='replace'):
            f = l.split()
            if not f:
                continue
            if f[0] == 'T':
                key = (int(f[4]), int(f[1]))
                self.at[key] = {}
            elif key is None:
                continue
            elif f[0] == 'E':
                self.at[key][int(f[4])] = dict(id=int(f[3]), owner=int(f[6]), state=int(f[7]), type=f[8], move=f[9], life=int(f[16]), power=int(f[17]),
                                               ctrl=int(f[18]), facing=int(f[19]), stop=int(f[20]), targets=int(f[23]), var={})
            elif f[0] == 'W':
                e = next(e for e in self.at[key].values() if e['id'] == int(f[1]))
                e['x'], e['y'] = float(f[3]), float(f[5])
                e['var'] = {int(k): int(v) for k, v in re.findall(r'(\d+)=(-?\d+)', l[l.index(' vars {'):l.index(' fvars {')])}
            elif f[0] == 'L':
                e = next(e for e in self.at[key].values() if e['id'] == int(f[1]))
                e['flash'] = (f[3] == 'true', int(f[5]))


bad = done = 0


def say(name, n, what, want, got):
    global bad, done
    done += 1
    if want != got:
        bad += 1
        if bad <= 60:
            print(f'{name}: T + {n}, {what}: expected {want}, got {got}')


class Case:
    def __init__(self, tr, name, t0, rnd=1):
        self.tr, self.name, self.t0, self.rnd = tr, name, t0, rnd
        self.i = NAMES.index(name.split()[0])

    def at(self, n, p):
        return self.tr.at[(self.rnd, self.t0 + n)][p]

    def var(self, n, p, *keys):
        return [self.at(n, p)['var'].get(k, 0) for k in keys]

    def say(self, n, what, want, got):
        say(self.name, n, what, want, got)

    def own(self, p):
        return 400 + 100 * (p - 1) + self.i

    # A reversal on T + c by player w: the state each comes to, how long each is held, the hits it counts so far, and the last tick on which
    # both still have all their life
    def rev(self, c, w=2, to=None, stops=(8, 12), loser=None, thrown=False, slot=False, hits=2, move='A', whole=4):
        l = 3 - w
        now, other = self.at(c, w), self.at(c, l)
        self.say(c, 'the states of the reverser and the reversed', [to or self.own(w), loser or self.own(l)], [now['state'], other['state']])
        self.say(c, "whose states the reversed is in", (now if thrown else other)['id'], other['owner'])
        self.say(c, "the reversed one's move type", 'H' if thrown else move, other['move'])
        self.say(c, 'their hit pauses', list(stops), [now['stop'], other['stop']])
        self.say(c, 'their targets', [0 if slot else 1, 0], [now['targets'], other['targets']])
        self.say(c, "the reversed one's palette effect, on from the next tick", (False, 0 if slot else 4), other['flash'])
        for n in range(c, c + whole + 1):
            self.say(n, 'their lives', [1000, 1000], [self.at(n, w)['life'], self.at(n, l)['life']])
        self.say(c + 1, 'their power gained', [30, 0], [self.at(c + 1, w)['power'] - now['power'], self.at(c + 1, l)['power'] - other['power']])
        self.say(c + 1, "the reversed one's MoveReversed, MoveHit and MoveContact", [1, 0, 0], self.var(c + 1, l, REVERSED, HIT, CONTACT))
        if stops[0] or not to:  # a new state has forgotten them
            self.say(c + 1, "the reverser's MoveReversed, MoveHit, MoveContact, HitCount and NumTarget", [0, 1, 1, hits, 0 if slot else 1],
                     self.var(c + 1, w, REVERSED, HIT, CONTACT, COUNT, TARGETS))

    # A blow of player w's lands on T + c and the other goes to its own 5000
    def hit(self, c, w=1):
        l = 3 - w
        self.say(c - 1, 'the state of the one struck, before', False, self.at(c - 1, l)['state'] == 5000)
        self.say(c, 'the state of the one struck, whose and its move type', [5000, self.at(c, l)['id'], 'H'], [self.at(c, l)[k] for k in ('state', 'owner', 'move')])
        self.say(c, "the striker's targets", 1, self.at(c, w)['targets'])
        self.say(c + 1, 'the life of the one struck', 900, self.at(c + 1, l)['life'])
        self.say(c + 1, "the striker's MoveReversed", 0, self.var(c + 1, w, REVERSED)[0])

    # Nothing from T + a to T + b: both stay where they are
    def none(self, a=1, b=30, states=None):
        for n in range(a, b + 1):
            self.say(n, 'their states', states or [self.own(1), self.own(2)], [self.at(n, 1)['state'], self.at(n, 2)['state']])
            self.say(n, 'their lives', [1000, 1000], [self.at(n, 1)['life'], self.at(n, 2)['life']])
            self.say(n, 'their MoveReversed', [0, 0], self.var(n, 1, REVERSED) + self.var(n, 2, REVERSED))

    # Player 2's blow of no type lands on T + 4, and its target is let go on the next tick
    def untyped(self):
        self.say(4, "player 2's targets", 1, self.at(4, 2)['targets'])
        self.say(5, "player 2's targets and MoveHit", [0, 1], [self.at(5, 2)['targets']] + self.var(5, 2, HIT))


def p71(tr, unit):
    c = {name: Case(tr, name, T[name]) for name in NAMES}
    c['A'].untyped()
    c['A'].hit(12, w=2)
    c['B'].rev(4, to=TO)
    c['B'].say(5, "player 1's HitDefAttr = S, NA", [1], c['B'].var(5, 1, ATTR))
    c['B'].say(18, "player 1 turned, and player 2's targets", [-1, 0], [c['B'].at(18, 1)['facing'], c['B'].at(18, 2)['targets']])
    c['C'].untyped()
    c['C'].none()
    for name in 'DEGM':
        c[name].hit(4)
    c['F'].rev(4, to=TO)
    c['F'].say(5, "player 1's HitDefAttr = S, NA, on the contact's tick and the next", [0, 1], c['F'].var(4, 1, ATTR) + c['F'].var(5, 1, ATTR))
    for name in ('H', 'I', 'U', 'Y', 'AC'):
        c[name].none()
    c['J'].rev(4, to=TO, loser=THROWN, thrown=True)
    c['J'].say(5, "player 1's PrevStateNo and GetHitVar(fall)", [c['J'].own(1), 1], c['J'].var(5, 1, PREV, FALL))
    c['K'].rev(4, stops=(0, 0))
    c['K'].say(15, "player 2's NumTarget", [1], c['K'].var(15, 2, TARGETS))
    c['K'].hit(16)
    c['L'].rev(4, stops=(0, 0))
    c['L'].rev(16, stops=(0, 0), hits=4)
    c['N'].rev(4, to=STRIKE, stops=(4, 12))
    c['N'].hit(9, w=2)
    c['O'].rev(4, to=STRIKE, stops=(0, 0), whole=1)
    c['O'].hit(5, w=2)
    c['P'].rev(4, stops=(4, 0))
    c['P'].hit(9)
    c['Q'].rev(4, stops=(4, 0), whole=1)
    c['Q'].hit(5)
    c['R'].none(5, states=[c['R'].own(1), SLOT])
    c['S'].rev(0, move='I')
    c['T'].rev(0, w=1, move='I')
    c['V'].rev(4, to=TO)
    c['W'].rev(4, stops=(0, 12))
    c['X'].rev(4, loser=OWN, slot=True)
    c['Z'].rev(4)
    c['Z'].say(18, 'nobody turned', [1, -1], [c['Z'].at(18, p)['facing'] for p in (1, 2)])
    a = c['AA']
    a.rev(4, to=PULL, stops=(0, 0))
    x = lambda n, p: a.at(n, p)['x'] * (unit if p == 2 else 3 - unit)  # both in units of localcoord 640
    a.say(5, "player 1's place from player 2's", -90, x(5, 1) - x(5, 2))
    a.say(5, "player 2's targets, on this tick and the next", [1, 0], [a.at(5, 2)['targets'], a.at(6, 2)['targets']])
    speed = {1: 6 * 2, 2: 3}[unit]  # the binder's speed as a number of its own units, taken as one of player 1's
    for n in range(6, 31):  # held where it was put while the bind's time runs, then off at that speed
        if n <= 17:  # before the two meet
            a.say(n, "player 1's way since the bind", speed * max(0, n - 9), x(n, 1) - x(5, 1))
            a.say(n, "player 2's way since the bind", 6 * (n - 5), x(n, 2) - x(5, 2))
        a.say(n, "player 1's GetHitVar(isbound) and state", [1, a.own(1)], a.var(n, 1, BOUND) + [a.at(n, 1)['state']])
    b = c['AB']
    b.rev(4, to=HOLD, stops=(0, 0))
    b.hit(12)
    b.say(12, "player 1's state, whose, and its life", [5050, b.at(12, 1)['id'], 1000], [b.at(12, 1)[k] for k in ('state', 'owner', 'life')])


def p71k(tr, unit):
    b = Case(tr, 'B in run k', 204)
    b.rev(4, to=TO)
    second = sorted(k[1] for k in tr.at if k[0] == 2)
    say('k', 0, 'a second round', True, bool(second))
    a = Case(tr, 'C in the second round', next(t for t in second if tr.at[(2, t)][1]['var'].get(4, 0) == 10), rnd=2)
    a.untyped()
    a.none()


run, path = sys.argv[1:3]
{'p71': lambda t: p71(t, 1), 'p71x': lambda t: p71(t, 2), 'p71k': lambda t: p71k(t, 1)}[run](Trace(path))
print(f'{run}: {done} checks, {bad} differ')
sys.exit(bad != 0)
