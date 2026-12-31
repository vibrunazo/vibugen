#!/usr/bin/env python3
"""Probe 84's expectation as data (p84-helper-shots.md), written for vibugen before any run, and its comparison with a trace of the headless
build.

    p84-check.py <p84, p84x or p84k> <headless trace>

T is a case's first tick, and every tick below counts from it. In p84 player 1, whose helpers these are, is the IKEMEN GO character at
localcoord 320; in p84x the WinMUGEN one at 640. It prints what differs, then a count.
"""
import re
import sys

LENGTHS = [70, 60, 40, 90, 60, 100, 70, 70, 60, 70, 60, 60, 60, 60, 90, 60, 110, 80, 130]
T0, _t = {}, 204
for _i, _n in enumerate(LENGTHS):
    T0[chr(65 + _i)] = _t
    _t += _n
ME, HE = 56, 57  # the players' ids; the first helper's is 58, and each one made is one more
# what state +1 keeps, from var(10) and fvar(10) on
NAMES = ('numtarget', 'target', 'movecontact', 'movehit', 'moveguarded', 'movereversed', 'hitcount', 'uniqhitcount', 'hitfall', 'inguarddist', 'alive', 'power', 'damage', 'ghitcount', 'fallcount', 'shaketime', 'hittime',
         'ctrltime', 'animtype', 'fall', 'guarded', 'isbound', 'numhelper', 'numhelper7', 'numproj', 'numproj5', 'projhit5', 'projguarded5', 'projcontact5', 'projcancel5', 'projcontact', 'recovertime', 'helper exists', 'he exists',
         '-1 exists', 'home', 'near', 'p2', 'near home', 'near recovertime')
FNAMES = ('xvel', 'yvel', 'hitvel x', 'hitvel y', 'near hitvel x', 'vel x', 'p2dist')


class Trace:
    def __init__(self, path):
        self.at, self.round, self.win, self.shots = {}, {}, {}, {}
        n = None
        for l in open(path, encoding='utf-8', errors='replace'):
            f = l.split()
            if not f:
                continue
            if f[0] == 'T':
                n = len(self.at) and self.first + len(self.at) or int(f[1])
                if not self.at:
                    self.first = n
                self.at[n], self.shots[n], self.round[n] = {}, {}, int(f[4])
            elif n is None:
                continue
            elif f[0] == 'E':
                self.at[n][int(f[3])] = dict(player=int(f[4]), owner=int(f[6]), state=int(f[7]), type=f[8], move=f[9], life=int(f[16]), power=int(f[17]), ctrl=int(f[18]), targets=int(f[23]))
            elif f[0] == 'W' and int(f[1]) in self.at[n]:
                e = self.at[n][int(f[1])]
                e['x'], e['y'] = float(f[3]), float(f[5])
                v = {int(k): int(x) for k, x in re.findall(r'(\d+)=(-?\d+)', l[l.index(' vars {'):l.index(' fvars {')])}
                fv = {int(k): float(x) for k, x in re.findall(r'(\d+)=(-?[\d.e+-]+)', l[l.index(' fvars {'):l.index('} sysvars')])}
                e.update({'v.' + name: v.get(10 + i, 0) for i, name in enumerate(NAMES)})
                e.update({'f.' + name: fv.get(10 + i, 0.) for i, name in enumerate(FNAMES)})
            elif f[0] == 'J':  # J <player's index> <projid> <owner> status <s> hitpause <n> x <f> y <f>
                self.shots[n].setdefault(int(f[2]), []).append((int(f[3]), f[5], int(f[7]), float(f[9]), float(f[11])))
            elif f[0] == 'O':
                self.win[n] = (int(f[f.index('winteam') + 1]), int(f[f.index('wintype') + 1]), int(f[f.index('wintype') + 2]))


bad = done = 0


def say(name, n, what, want, got):
    global bad, done
    done += 1
    if want != got and not (isinstance(want, float) and isinstance(got, (int, float)) and abs(want - got) < 0.02):
        bad += 1
        if bad <= 60:
            print(f'{name} T+{n}: {what}: expected {want}, got {got}')


def main():
    run, tr = sys.argv[1], Trace(sys.argv[2])
    x = run == 'p84x'
    mine, his = (.5, 1.) if x else (1., .5)  # a unit of each player's, in the world
    pause = 7 if x else 8  # a hit pause of 8, one tick shorter for a WinMUGEN attacker, his projectiles too

    def of(case, id, key, want, *ticks):
        for k in ticks:
            e = tr.at.get(T0[case] + k, {}).get(id)
            say(case, k, f'{id} {key}', want, e.get(key, 0) if e else 'nobody')

    def there(case, id, first, last):
        for k in range(max(first - 2, 0), last + 3):
            say(case, k, f'{id} there', first <= k <= last, id in tr.at.get(T0[case] + k, {}))

    def shot(case, no, x_, *ticks, owner=ME, unit=None):  # where a projectile is, in the world, and whose
        for k in ticks:
            all_ = tr.shots.get(T0[case] + k, {}).get(no, [])
            say(case, k, f'projectile {no}: whose', [owner], [s[0] for s in all_])
            say(case, k, f'projectile {no}: where', float(x_(k) if callable(x_) else x_), all_[0][3] * (unit or mine) if all_ else 'none')

    if run == 'p84k':
        T0['K1'] = 204
        k = 'K1'
        of(k, ME, 'life', 1000, 5)
        of(k, ME, 'life', 0, 6, 7, 60)
        of(k, ME, 'state', 5000, 5)
        of(k, HE, 'life', 1000, 5, 50)
        of(k, 58, 'targets', 1, 5, 10)
        for t in (7, 20, 60):
            say(k, t, "who wins, and how: by the other's own doing, unhurt", (1, 17), (tr.win.get(204 + t, (None,) * 3)[0], tr.win.get(204 + t, (None,) * 3)[2]))
        last = max(tr.at)
        say(k, last - 204, 'a second round', 2, tr.round[last])
        print(f'{run}: {done} checks, {bad} differ')
        return

    for case in T0:  # the home side is the first, whoever asks, and there is no player -1
        of(case, ME, 'v.home', 1, 1, 9)
        of(case, HE, 'v.home', 0, 1, 9)
        of(case, ME, 'v.near home', 0, 1)
        of(case, HE, 'v.near home', 1, 1)
        of(case, ME, 'v.he exists', 1, 1, 9)
        of(case, ME, 'v.-1 exists', 0, 1, 9)

    # A: his the contact, the target and the power; the damage by the helper's attack
    shot('A', 5, lambda k: -22 + 8 * (k - 2), 2, 3, 10)
    of('A', HE, 'state', 500, 10)
    of('A', HE, 'state', 5000, 11, 12)
    of('A', HE, 'life', 1000, 11)
    of('A', HE, 'life', 940, 12)
    of('A', ME, 'targets', 0, 10)
    of('A', ME, 'targets', 1, 11, 20)
    of('A', 58, 'targets', 0, 11, 20)
    of('A', ME, 'v.numproj', 0, 2)
    of('A', ME, 'v.numproj', 1, 3, 11)
    of('A', ME, 'v.numproj5', 1, 3, 11)
    of('A', ME, 'v.numproj', 0, 12)
    of('A', 58, 'v.numproj', 0, 3, 11)
    for i in range(3):
        for what in ('hit', 'contact'):
            of('A', ME, f'v.proj{what}5', i, 12 + i)
        of('A', ME, 'v.projcontact', i, 12 + i)
        of('A', 58, 'v.projcontact5', -1, 12 + i)
        of('A', 58, 'v.projcontact', -1, 12 + i)
    of('A', ME, 'v.projguarded5', -1, 12)
    of('A', ME, 'v.movecontact', 0, 12)
    of('A', ME, 'power', 1040, 12)
    of('A', HE, 'power', 1025, 12)
    of('A', ME, 'state', 400, 12, 40)
    of('A', 58, 'state', 1600, 12, 40)
    of('A', HE, 'f.hitvel x', -3 / his, 12, 20)
    of('A', ME, 'f.near hitvel x', -3 / mine, 12, 20)
    of('A', 58, 'v.helper exists', 1, 3)
    # B: pushed the way it flies, which is forward for him
    shot('B', 5, 82, 2)
    of('B', HE, 'state', 5000, 3)
    of('B', HE, 'life', 970, 4)
    of('B', HE, 'f.hitvel x', 3 / his, 4, 12)
    of('B', ME, 'targets', 1, 3)
    say('B', 30, 'he has gone to the left', True, T0['B'] + 30 in tr.at and tr.at[T0['B'] + 30][HE]['x'] * his < 55)
    # C: where one made by a helper that looks to the left begins, and all fly to the left
    for no, at in enumerate((-60, 50, -170, 150, -150, 170, 10), 1):
        shot('C', no, at, 2)
        shot('C', no, at - 1, 3)
    # D: it goes on without the one who fired it
    there('D', 61, 0, 3)
    shot('D', 5, lambda k: -22 + 8 * (k - 2), 3, 4, 10)
    of('D', ME, 'v.helper exists', 1, 2, 4)
    of('D', ME, 'v.helper exists', 0, 5, 9)
    of('D', HE, 'state', 820, 11, 20)
    of('D', HE, 'owner', ME, 11, 20)
    of('D', HE, 'life', 970, 12)
    of('D', ME, 'targets', 1, 11, 20)
    # E: none of a player's hits while he lies, whoever fired it
    of('E', HE, 'state', 504, *range(5, 14))
    of('E', HE, 'state', 5000, 14, 15)
    of('E', HE, 'life', 1000, 14)
    of('E', HE, 'life', 970, 15)
    # F: whoever fired it, then past its player, then the other
    second = 23 + pause
    of('F', 63, 'state', 5000, 2, 3)
    of('F', 63, 'life', 970, 3, 40)
    of('F', ME, 'life', 1000, *range(0, 60, 5))
    of('F', ME, 'v.numtarget', 1, 3, 20)
    of('F', HE, 'state', 505, second - 1)
    of('F', HE, 'state', 5000, second)
    of('F', HE, 'life', 970, second + 1)
    of('F', ME, 'targets', 2, second)
    of('F', ME, 'power', 1040, 3)
    of('F', ME, 'power', 1080, second + 1)
    of('F', HE, 'power', 1025, second + 1)
    # G: past the other, to the helper behind him
    of('G', HE, 'life', 1000, 10, 30)
    of('G', HE, 'state', 506, 10, 16, 30)
    of('G', HE, 'v.inguarddist', 0, *range(3, 17))
    of('G', 65, 'v.inguarddist', 1, 10)
    of('G', 65, 'state', 5000, 16)
    of('G', 65, 'life', 970, 17)
    of('G', ME, 'targets', 1, 16)
    of('G', ME, 'v.target', 65, 17)
    # H: two sides on one tick
    for id in (HE, 66):
        of('H', id, 'state', 5000, 2)
        of('H', id, 'life', 970, 3)
    of('H', ME, 'targets', 2, 2)
    of('H', ME, 'power', 1080, 3)
    of('H', HE, 'power', 1025, 3)
    # I: its own player: hit, pushed, paid twice
    of('I', ME, 'state', 5000, 3, 4)
    of('I', ME, 'life', 970, 4)
    of('I', ME, 'power', 1065, 4)
    of('I', 67, 'targets', 1, 3)
    of('I', 67, 'v.target', ME, 4)
    of('I', ME, 'f.hitvel x', 3 / mine, 4)
    of('I', HE, 'life', 1000, 4, 30)
    of('I', HE, 'v.inguarddist', 0, 2, 3)
    # J: and he may guard
    of('J', ME, 'state', 150, 3)
    of('J', ME, 'life', 990, 4)
    of('J', ME, 'power', 1030, 4)
    of('J', ME, 'v.guarded', 1, 4)
    # K: both sides on one tick, by the helper
    for id in (ME, HE):
        of('K', id, 'state', 5000, 3)
        of('K', id, 'life', 970, 4)
    of('K', 69, 'targets', 2, 3)
    of('K', ME, 'power', 1105, 4)
    of('K', HE, 'power', 1025, 4)
    # L: its ReversalDef is for the other side
    of('L', 70, 'state', 5000, 2)
    of('L', 70, 'life', 970, 3)
    of('L', ME, 'state', 411, 2, 3, 20)
    of('L', ME, 'targets', 1, 2)
    of('L', ME, 'v.movereversed', 0, 3, 5)
    of('L', HE, 'life', 1000, 3, 20)
    # M: of one player's two attacks AP one a tick, whoever fired them
    of('M', HE, 'life', 1000, 8)
    of('M', HE, 'life', 970, 9)
    of('M', HE, 'life', 940, 10, 20)
    of('M', ME, 'targets', 1, 8, 9)
    of('M', ME, 'v.projcontact5', 0, 9)
    of('M', ME, 'v.projcontact5', -1, 10)
    of('M', ME, 'v.projcontact', 0, 9, 10)
    of('M', ME, 'power', 1080, 10)
    # N: the player's, however far down
    shot('N', 5, lambda k: -22 + 8 * (k - 2), 2, 10)
    of('N', HE, 'state', 5000, 11)
    of('N', HE, 'life', 970, 12)
    of('N', ME, 'targets', 1, 11)
    of('N', 72, 'targets', 0, 11)
    of('N', 73, 'targets', 0, 11)
    # O: in a state of his own, held by his own helper
    of('O', ME, 'state', 820, 3, 20)
    of('O', ME, 'owner', ME, 3, 20)
    of('O', ME, 'v.isbound', 1, pause + 6)
    of('O', ME, 'y', -20 / mine, pause + 6)
    of('O', ME, 'x', -65 / mine, pause + 6)
    of('O', 74, 'targets', 1, 3, 20)
    # P: two that meet, each its player's
    shot('P', 5, lambda k: -22 + 8 * (k - 2), 2, 4)
    shot('P', 6, lambda k: 24 - 8 * (k - 2), 2, 4, owner=HE, unit=his)
    for id, what in ((ME, 'v.projcancel5'), (HE, 'v.numproj')):
        of('P', id, what, 0, 6)
    of('P', ME, 'v.projcancel5', -1, 5)
    of('P', ME, 'v.projcancel5', 1, 7)
    of('P', ME, 'v.projcontact', -1, 6)
    of('P', ME, 'v.numproj', 1, 5)
    of('P', ME, 'v.numproj', 0, 6)
    of('P', ME, 'life', 1000, 20)
    of('P', HE, 'life', 1000, 20)
    # Q: more than is left, not counted; all that is left; nothing left
    q2 = 10 + pause
    q3 = q2 + 8 + pause
    q4 = q3 + 8 + pause
    of('Q', HE, 'life', 970, 3, q2)
    of('Q', HE, 'life', 940, q2 + 1, q3)
    of('Q', HE, 'life', 910, q3 + 1, q4, q4 + 1, q4 + 10)
    of('Q', ME, 'state', 1643, q4)
    # R: the count is its player's to leave out, not the helper's
    of('R', HE, 'life', 970, 3, 16, 17, 19, 26)
    of('R', HE, 'life', 940, 27)
    # S: what is left of the time he lies: 10 while he stands, then less by one a tick as he lies in 5110, and by more on the tick a button counts
    of('S', HE, 'v.recovertime', 10, 0, 1)
    of('S', ME, 'v.near recovertime', 10, 1)
    of('S', HE, 'f.hitvel y', -6 / his, 3, 12)
    lying = [t for t in range(T0['S'], T0['S'] + 130) if tr.at[t][HE]['state'] == 5110]
    left = [tr.at[t][HE]['v.recovertime'] for t in lying]
    say('S', 0, 'he lies', True, len(lying) > 2)
    say('S', 0, 'the time only falls while he lies', True, all(b < a for a, b in zip(left, left[1:])))
    say('S', 0, 'and by more than one at least once', True, any(b < a - 1 for a, b in zip(left, left[1:])))
    print(f'{run}: {done} checks, {bad} differ')


main()
