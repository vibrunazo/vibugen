#!/usr/bin/env python3
"""Probe 70's expectation as data (p70-hitoverride.md), written for vibugen before any run, and its comparison with a trace of the
headless build.

    p70-check.py <p70, p70x or p70k> <headless trace>

CASES holds, for each case, the tick of the contact and what is expected on it and after it. `f` below says what follows from each entry.
It prints what differs, then a count.
"""
import re
import sys

T0, STEP = 204, 40
NAMES = 'A B C D E F G H I J K L M N O P Q R S U V W X Y Z AA AB AC'.split()
T = {c: T0 + STEP * i for i, c in enumerate(NAMES)}
I, H, H2, H3, U, FREE = 560, 561, 562, 563, 564, 565  # where the slots lead: move type I; H, three times; H with the type it had; I, no ctrl
# hit=0: a result below 0, which does no damage, gives no power and changes into no get-hit state. slot: the state the slot leads to, or
# None where no slot takes it. prev: the state before that one. kind: the state type on the contact's tick. life: what the hit takes off
# it when the state it comes to is of move type H. shown: GetHitVar(damage) on the next tick, where it is not the same
USUAL = dict(c=4, hit=1, slot=None, prev=5000, kind='S', dmg=100, life=1000, stop=8, target=0, ctrl=0)
CASES = dict(
    A=dict(target=1), B=dict(slot=I), C=dict(slot=H), D=dict(slot=0),
    E=dict(slot=I, life=50), F=dict(slot=H, c=10), G=dict(slot=H, c=10, life=50, dmg=49),
    H=dict(slot=H3), I=dict(slot=H), J=dict(c=10, target=1), K=dict(c=10, target=1, custom=1), L=dict(slot=I), M=dict(target=1),
    N=dict(slot=I, c=6), O=dict(slot=I, c=6), P=dict(slot=U, prev=5020, kind='A'), Q=dict(slot=U, c=10),
    R=dict(slot=U, prev=5020, kind='A'), S=dict(slot=U, hit=0, prev=518, kind='A', stop=0), U=dict(slot=FREE, hit=0, prev=519, stop=0, ctrl=1),
    V=dict(slot=H, prev=5070), W=dict(slot=H, prev=5080, kind='L', y=15), X=dict(slot=H, prev=5010, kind='C'),
    Y=dict(slot=I), Z=dict(slot=H, x=50), AA=dict(slot=H, x=50), AB=dict(target=1), AC=dict(slot=FREE))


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


def f(tr, name, t0, unit, want, rnd=1):
    """One blow: `unit` is player 2's units for one of a 320 wide screen."""
    w = {**USUAL, **want}
    c, slot, hit = w['c'], w['slot'], w['hit']
    at = lambda n, p: tr.at[(rnd, t0 + n)][p]
    now, then, before = at(c, 2), at(c + 1, 2), at(c - 1, 2)
    v, u = then['var'], at(c + 1, 1)['var']
    dest = 1100 if w.get('custom') else slot or w['prev']
    say(name, c - 1, "P1's MoveContact, before", 0, at(c - 1, 1)['var'].get(13, 0))
    say(name, c, "P2's state", dest, now['state'])
    say(name, c, "whose state P2 is in", (at(c, 1) if w.get('custom') else now)['id'], now['owner'])
    say(name, c, "P2's state type", w['kind'], now['type'])
    say(name, c, "P2's move type", 'H' if hit else 'I', now['move'])
    say(name, c, "P2's control", w['ctrl'], now['ctrl'])
    say(name, c, "P1's targets", w['target'], at(c, 1)['targets'])
    say(name, c, "P1's hit pause", w['stop'], at(c, 1)['stop'])
    say(name, c, "P2's hit pause", 0, now['stop'])
    held = slot in (I, FREE)
    say(name, c + 1, "P2's move type", 'I' if held else 'H', then['move'])
    say(name, c + 1, "P2's PrevStateNo", {5000: before['state']}.get(dest, w['prev']) if not w.get('custom') else before['state'], v.get(15, 0))
    say(name, c + 1, "GetHitVar(damage)", w['dmg'] if hit else 0, v.get(10, 0))
    say(name, c + 2, "GetHitVar(damage)", 0, at(c + 2, 2)['var'].get(10, 0))
    say(name, c, "P2's life", w['life'], now['life'])
    say(name, c + 1, "P2's life", max(0, w['life'] - (0 if held or not hit else w['dmg'])), then['life'])
    say(name, c + 12, "P2's life", then['life'], at(c + 12, 2)['life'])
    say(name, c + 1, "P1's power gained", 30 * hit, at(c + 1, 1)['power'] - at(c, 1)['power'])
    say(name, c + 1, "P2's power gained", 10 * hit, then['power'] - now['power'])
    say(name, c + 1, "P1's MoveHit, MoveContact, HitCount and NumTarget", [1, 1, 1, w['target']], [u.get(k, 0) for k in (12, 13, 14, 11)])
    if hit:
        say(name, c + 1, "GetHitVar(hitcount) and (hitshaketime)", [1, 8], [v.get(16, 0), v.get(17, 0)])
        say(name, c + 2, "GetHitVar(hitshaketime)", 0 if held else 7, at(c + 2, 2)['var'].get(17, 0))
    if not w.get('custom'):
        say(name, c + 1, "P2 turned", bool(w['target']), then['facing'] > 0)
    say(name, c, "P2's palette effect, on from the next tick", (False, 4 * w['target']), now['flash'])
    if slot:
        say(name, c + 1, "P2's place", [w.get('x', 20) * unit, w.get('y', 0) * unit], [then['x'], then['y']])


def p70(tr, unit):
    for name, want in CASES.items():
        f(tr, name, T[name], unit, want)
    at = lambda c, n, p: tr.at[(1, T[c] + n)][p]
    for c in 'JK':  # it misses while the slot lasts
        for n in range(4, 10):
            say(c, n, "P2's state, and P1's MoveContact and targets", [500 + NAMES.index(c), 0, 0],
                [at(c, n, 2)['state'], at(c, n, 1)['var'].get(13, 0), at(c, n, 1)['targets']])
    say('J', 10, "P1's state", 470, at('J', 10, 1)['state'])
    say('N', 2, "P1's state, life and P2's hit pause", [471, 1000, 10], [at('N', 2, 1)['state'], at('N', 3, 1)['life'], at('N', 2, 2)['stop']])
    say('N', 5, "P2's state and hit pause", [513, 7], [at('N', 5, 2)['state'], at('N', 5, 2)['stop']])
    say('D', 13, "P2's state", 5001, at('D', 13, 2)['state'])


def p70k(tr, unit):
    f(tr, 'k, round 1', 204, unit, dict(slot=H, life=50))
    second = sorted(k[1] for k in tr.at if k[0] == 2)
    say('k', 0, 'a second round', True, bool(second))
    begins = lambda n: next(t for t in second if tr.at[(2, t)][1]['var'].get(4, 0) == n)
    f(tr, 'k, round 2, no slot', begins(10), unit, dict(target=1), rnd=2)
    f(tr, 'k, round 2, a slot of another attribute', begins(58), unit, dict(target=1, life=50), rnd=2)


run, path = sys.argv[1:3]
{'p70': lambda t: p70(t, 2), 'p70x': lambda t: p70(t, 1), 'p70k': lambda t: p70k(t, 2)}[run](Trace(path))
print(f'{run}: {done} checks, {bad} differ')
sys.exit(bad != 0)
