#!/usr/bin/env python3
"""Probe 82's expectation as data (p82-helper-hits.md), written for vibugen before any run and corrected after it where the page says so, and
its comparison with a trace of the headless build.

    p82-check.py <p82, p82x, p82k or p82g> <headless trace>

T is a case's first tick, and every tick below counts from it. In p82 player 1, whose helpers these are, is the IKEMEN GO character at
localcoord 320; in p82x the WinMUGEN one at 640. It prints what differs, then a count.
"""
import re
import sys

LENGTHS = [60, 70, 100, 90, 80, 90, 60, 60, 60, 60, 70, 70, 100, 150, 130, 60, 70, 90, 70, 60, 60, 60, 50, 50, 100, 100, 70, 50, 100, 100, 80, 70]
T0 = {}
_t = 204
for _i, _n in enumerate(LENGTHS):
    T0[chr(65 + _i) if _i < 26 else 'A' + chr(39 + _i)] = _t
    _t += _n
ME, HE = 56, 57  # the players' ids; the first helper's is 58, and each one made is one more
# what state +1 keeps
NAMES = ('numtarget', 'target', 'movecontact', 'movehit', 'moveguarded', 'movereversed', 'hitcount', 'uniqhitcount', 'hitshakeover', 'hitover', 'hitfall', 'canrecover', 'inguarddist', 'alive', 'power', 'damage',
         'ghitcount', 'fallcount', 'shaketime', 'hittime', 'slidetime', 'ctrltime', 'chainid', 'animtype', 'groundtype', 'airtype', 'fall', 'guarded', 'isbound', 'numhelper', 'numhelper7')
VAR = {n: 10 + i for i, n in enumerate(NAMES)}
VAR.update({'a': 3, 'height there': 55})
VAR.update({n: 45 + i for i, n in enumerate(('helper7', 'projcontact', 'height', 'front', 'back', 'airfront', 'airback', 'near', 'neartargets', 'bodydist'))})


class Trace:
    def __init__(self, path):
        self.at, self.round, self.win = {}, {}, {}
        n = None
        for l in open(path, encoding='utf-8', errors='replace'):
            f = l.split()
            if not f:
                continue
            if f[0] == 'T':
                n = len(self.at) and self.first + len(self.at) or int(f[1])
                if not self.at:
                    self.first = n
                self.at[n], self.round[n] = {}, int(f[4])
            elif n is None:
                continue
            elif f[0] == 'E':
                self.at[n][int(f[3])] = dict(player=int(f[4]), owner=int(f[6]), state=int(f[7]), type=f[8], move=f[9], life=int(f[16]), power=int(f[17]), ctrl=int(f[18]), facing=int(float(f[19])), hitpause=int(f[20]),
                                             targets=int(f[23]))
            elif f[0] == 'W' and int(f[1]) in self.at[n]:
                e = self.at[n][int(f[1])]
                e['x'], e['y'] = float(f[3]), float(f[5])
                v = {int(k): int(x) for k, x in re.findall(r'(\d+)=(-?\d+)', l[l.index(' vars {'):l.index(' fvars {')])}
                for name, i in VAR.items():
                    e['v.' + name] = v.get(i, 0)
                e['var'] = v
                fall = re.search(r'\b14=(-?[\d.e+-]+)', l[l.index(' fvars {'):l.index('} sysvars')])
                e['fall.yvel'] = float(fall.group(1)) if fall else 0.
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
    x = run == 'p82x'
    mine, his = (.5, 1.) if x else (1., .5)  # a unit of each player's, in the world
    pause = 7 if x else 8  # a hit pause of 8, one tick shorter for a WinMUGEN attacker

    def of(case, id, key, want, *ticks):
        for k in ticks:
            e = tr.at.get(T0[case] + k, {}).get(id)
            say(case, k, f'{id} {key}', want, e.get(key, 0) if e else 'nobody')

    def there(case, id, first, last):
        for k in range(max(first - 2, 0), last + 3):
            say(case, k, f'{id} there', first <= k <= last, id in tr.at.get(T0[case] + k, {}))

    def world(id, e):
        return e['x'] * (tr_scale(e))

    def tr_scale(e):
        return mine if e['owner'] == ME else his

    if run == 'p82k':
        T0['K1'] = 204
        k = 'K1'
        of(k, HE, 'life', 1000, 5)
        of(k, HE, 'life', 0, 6, 7, 60)
        of(k, HE, 'state', 5000, 5)
        of(k, ME, 'life', 1000, *range(0, 100, 5))
        of(k, ME, 'targets', 0, *range(0, 90, 5))
        of(k, 58, 'targets', 1, 5, 10)
        of(k, 59, 'targets', 0, 40)
        of(k, 59, 'targets', 1, 41)
        say(k, 0, 'the ticks he is in a fall of his own', [], [t for t in tr.at if tr.at[t][ME]['state'] == 5050])
        for t in (7, 20, 60):
            say(k, t, 'who wins, and how', (0, 13), tr.win.get(204 + t, (None, None))[:2])
        last = max(tr.at)
        say(k, last - 204, 'a second round', 2, tr.round[last])
        say(k, last - 204, 'nobody but the players in it', [ME, HE], sorted(tr.at[last]))
        print(f'{run}: {done} checks, {bad} differ')
        return

    if run == 'p82g':
        for i, (life, left, state) in enumerate(((25, 5, 150), (15, 1, 150), (15, 0, 5000))):
            k = f'G{i + 1}'
            T0[k] = 204 + 70 * i
            of(k, HE, 'life', life, 2, 5)
            of(k, HE, 'life', left, 6, 7, 30)
            of(k, HE, 'state', state, 5, 6, 10)
            of(k, HE, 'v.damage', life - left if left else 20, 6)
            of(k, HE, 'v.guarded', 1, 6, 10)
            of(k, HE, 'power', 1020, 6)
            of(k, ME, 'power', 1040, 6)
            of(k, ME, 'targets', 1, 6)
            of(k, 58 + i, 'targets', 1, 6)
        of(k, HE, 'life', 0, 100, 200, 260)
        of(k, HE, 'state', 5150, 87, 200, 260)
        say(k, 7, 'who wins', 0, tr.win.get(T0[k] + 7, (None,))[0])
        print(f'{run}: {done} checks, {bad} differ')
        return

    # A: whose the hit is
    of('A', HE, 'life', 1000, 0, 1, 2)
    of('A', HE, 'life', 970, 3, 4, 30, 49)
    of('A', HE, 'power', 1025, 3, 30)
    of('A', ME, 'power', 1000, 0, 2)
    of('A', ME, 'power', 1040, 3, 30)
    of('A', HE, 'state', 5000, 2, 3)
    of('A', 58, 'v.numtarget', 1, 3, 20)
    of('A', 58, 'v.target', HE, 3, 20)
    of('A', 58, 'v.movecontact', 1, 3, 4)
    of('A', 58, 'v.movehit', 1, 3)
    of('A', ME, 'v.numtarget', 0, *range(0, 50, 7))
    of('A', ME, 'v.movecontact', 0, *range(0, 50, 7))
    of('A', ME, 'hitpause', 0, *range(0, 12))
    of('A', HE, 'v.damage', 30, 3)
    of('A', HE, 'v.ghitcount', 1, 3, 9)
    say('A', 2, 'ticks its hit pause shows', pause, sum(1 for k in range(2, 20) if tr.at[T0['A'] + k].get(58, {}).get('hitpause', 0) > 0))
    there('A', 58, 0, 29 + pause)
    # B: its own attack
    of('B', HE, 'life', 960, 4, 20)
    of('B', HE, 'life', 880, 1 + 24 + pause + 1, 59)
    of('B', HE, 'life', 960, 1 + 24 + pause)
    # C: juggle points
    of('C', HE, 'life', 970, 3, 25, 35)
    for k in range(3, 35):
        of('C', 60, 'targets', 1, k)
    of('C', HE, 'state', 5000, 2)
    of('C', 61, 'targets', 0, 34)
    of('C', 61, 'targets', 1, 35)
    of('C', 62, 'targets', 0, 50)
    of('C', 62, 'targets', 1, 51)
    # D: a helper's target
    of('D', HE, 'life', 970, 3, 15)
    d = pause - 8
    of('D', HE, 'life', 950, 25 + d, 26 + d)
    of('D', HE, 'power', 1055, 25 + d, 40)
    of('D', HE, 'state', 820, 27 + d, 30, 35 + d)
    of('D', HE, 'owner', ME, 27 + d, 30, 35 + d)
    of('D', HE, 'facing', 1, 27 + d, 30)
    of('D', HE, 'v.isbound', 1, 30, 34)
    of('D', HE, 'v.isbound', 0, 38, 50)
    of('D', HE, 'state', 820, 37 + d, 50)  # its end puts him into no state
    of('D', HE, 'owner', ME, 37 + d, 50)
    of('D', HE, 'state', 5050, 57 + d)
    of('D', HE, 'owner', HE, 57 + d)
    of('D', ME, 'v.numtarget', 0, *range(0, 80, 9))
    for k in (28, 30, 34):
        e = tr.at[T0['D'] + k]
        if 63 in e:
            say('D', k, 'where he is held, x and y from its axis', (20., -20.), (round(world(HE, e[HE]) - world(63, e[63]), 2), round((e[HE]['y'] * tr_scale(e[HE])), 2)))
    # E: thrown, and a helper of his made in the other's states
    of('E', HE, 'state', 821, 2, 3, 20, 32)
    of('E', HE, 'owner', ME, 2, 20, 32)
    of('E', 64, 'state', 1608, 2, 3)
    of('E', HE, 'life', 970, 3, 16)
    of('E', HE, 'life', 965, 17, 32)
    of('E', HE, 'state', 5050, 33, 34)
    say('E', 25, 'she who threw him has gone', False, 64 in tr.at[T0['E'] + 25])
    there('E', 65, 15, 15 + 23)
    there('E', 66, 19, 19 + 23)
    for id, first, unit in ((65, 15, mine), (66, 19, his)):
        of('E', id, 'player', 2, first)
        of('E', id, 'state', 1609, first)
        of('E', id, 'owner', HE, first)
        for name, want in (('height', 40), ('front', 9), ('back', 8)):
            of('E', id, 'v.' + name, want, first)
        e = tr.at[T0['E'] + first]
        if id in e:
            say('E', first, f'{id} how far from him', round(30 * unit * e[HE]['facing'], 2), round(world(id, e[id]) - world(HE, e[HE]), 2))
    # F: the stage's edge
    of('F', HE, 'life', 970, 43)
    e = [tr.at[T0['F'] + k] for k in range(0, 81)]
    say('F', 42, 'where it began, from him', -22., round(world(67, e[41][67]) - world(HE, e[39][HE]), 2))
    say('F', 78, 'pushed back', True, world(67, e[78][67]) < world(67, e[42][67]) - 10)
    say('F', 80, 'its player where he was', 1, len({round(world(ME, r[ME]), 2) for r in e[38:]}))
    # G to J: two on one tick
    for case, life, state, first, second in (('G', 950, 5000, ME, 68), ('H', 950, 822, ME, 69), ('I', 920, 822, 70, 71), ('J', 920, 822, 72, 73)):
        of(case, HE, 'life', 1000, 3)
        of(case, HE, 'life', life, 4, 5, 20)
        of(case, HE, 'state', state, 3, 4)
        of(case, first, 'targets', 1, 3, 4)
        of(case, second, 'targets', 1, 3, 4)
        of(case, HE, 'v.damage', 1000 - life, 4)
        of(case, ME, 'power', 1080, 4)
        of(case, HE, 'power', 1050, 4)
    # K, L: they meet
    of('K', HE, 'life', 970, 3, 10)
    of('K', 74, 'life', 965, 3, 10)
    of('K', HE, 'power', 1065, 3)
    of('K', ME, 'power', 1040, 3)
    of('K', HE, 'state', 5000, 2, 3)
    of('K', 74, 'state', 5000, 2, 3)
    of('K', ME, 'life', 1000, 10)
    of('L', HE, 'life', 1000, 3, 10, 50)
    of('L', 75, 'life', 965, 3, 10)
    of('L', HE, 'power', 1040, 3)
    of('L', ME, 'power', 1000, 3, 10)
    of('L', 75, 'targets', 0, 2, 10)
    of('L', HE, 'targets', 1, 2, 10)
    # M: a helper is hit
    of('M', 76, 'life', 1000, 44)
    of('M', 76, 'life', 970, 45, 69)
    of('M', 76, 'state', 5000, 44, 45)
    of('M', 76, 'owner', ME, 44, 45)
    of('M', HE, 'power', 1040, 45, 69)
    of('M', ME, 'power', 1000, 45, 69)
    of('M', ME, 'life', 1000, 45, 69)
    of('M', HE, 'targets', 1, 44, 60, 69)
    of('M', HE, 'v.target', 76, 45, 69)
    of('M', HE, 'v.numtarget', 0, 71, 75)
    say('M', 70, 'he is not pushed', 1, len({round(world(HE, tr.at[T0['M'] + k][HE]), 2) for k in range(42, 71)}))
    # N, O: one falls, one dies
    def states(case, id, last):
        q = [tr.at[T0[case] + k][id]['state'] for k in range(0, last) if id in tr.at[T0[case] + k]]
        return [s for i, s in enumerate(q) if i == 0 or q[i - 1] != s]

    say('N', 139, 'its states', [1613, 5000, 5030, 5050, 5100, 5101, 5110, 5120, 0], states('N', 77, 139))
    say('O', 119, 'its states', [1614, 5000, 5030, 5050, 5100, 5101, 5110, 5150], states('O', 78, 119))
    of('O', 78, 'life', 0, 5, 50, 110)
    of('O', 78, 'v.alive', 0, 30, 110)
    of('O', ME, 'v.alive', 1, 30, 110)
    of('O', ME, 'v.numhelper', 1, 30, 110)
    of('O', HE, 'power', 1040, 5)
    # P: held and hit
    of('P', 79, 'life', 970, 5, 40)
    of('P', 79, 'state', 5000, 4, 5)
    for k in range(2, 49):
        e = tr.at[T0['P'] + k]
        if 79 in e:
            say('P', k, 'how far from its player', 90., round(world(79, e[79]) - world(ME, e[ME]), 2))
    # Q: guarding
    for id in (80, 81):
        of('Q', id, 'life', 990, 7, 30)
        of('Q', id, 'state', 150, 6, 7)
        of('Q', id, 'v.guarded', 1, 7)
    of('Q', HE, 'power', 1040, 7)
    of('Q', ME, 'power', 1000, 7)
    of('Q', HE, 'v.moveguarded', 1, 7)
    # R: a helper thrown
    of('R', 82, 'state', 821, 4, 5, 34)
    of('R', 82, 'owner', HE, 4, 5, 34)
    of('R', 82, 'state', 5050, 35, 36)
    of('R', 82, 'life', 970, 5)
    of('R', 82, 'life', 905, 34)
    of('R', HE, 'state', 823, 4, 30)
    there('R', 83, 17, 17 + 23)
    of('R', 83, 'player', 1, 17)
    of('R', 83, 'owner', ME, 17)
    of('R', ME, 'v.numhelper', 2, 20)
    # what his states read of it: the key a by vghblowb's list, four ticks, in all four: vghblowa is an IKEMEN character, whose states read the list of
    # whoever is in them (bytecode.go 2206); and the size it was made with, in their units
    of('E', HE, 'v.a', 4, 25)
    of('R', 82, 'v.a', 4, 30)
    of('R', 82, 'v.height there', 20 if run == 'p82x' else 80, 30)
    if run == 'p82':
        of('R', 83, 'v.bodydist', -14, 22)  # 10 away, its own front of 9 and the other's 15; with its character's 16 it is -21
    # S: a projectile
    of('S', 84, 'life', 970, 8)
    of('S', 84, 'v.numtarget', 0, 8)
    of('S', HE, 'v.projcontact', -1, 2)
    say('S', 8, 'his ProjContactTime', True, tr.at[T0['S'] + 8][HE]['v.projcontact'] >= 0)
    of('S', HE, 'v.target', 84, 8)
    of('S', ME, 'power', 1000, 8, 50)
    # T, U: reversals
    of('T', HE, 'life', 1000, 7, 40)
    of('T', 86, 'life', 1000, 7, 40)
    of('T', HE, 'v.movereversed', 1, 7)
    of('T', 86, 'v.movehit', 1, 7)
    of('T', ME, 'power', 1030, 7)
    of('T', HE, 'power', 1000, 7)
    of('U', 87, 'v.movereversed', 1, 3)
    of('U', 87, 'life', 1000, 3, 20)
    of('U', HE, 'life', 1000, 3, 20)
    of('U', HE, 'power', 1030, 3)
    of('U', ME, 'power', 1000, 3)
    # V: a HitOverride
    of('V', 88, 'state', 1618, 4, 5, 10)
    of('V', HE, 'v.target', 0, 5, 20)
    of('V', HE, 'v.numtarget', 1, 0, 5, 20)  # the one he reversed in U, which has ended
    # W: ends
    of('W', ME, 'state', 422, 2, 39)
    say('W', 3, 'he went on after DestroySelf', 1, tr.at[T0['W'] + 3][ME]['var'].get(41, 0))
    there('W', 89, 0, 5)
    there('W', 90, 0, 13)
    for k, want in ((5, 6), (6, 6), (12, 6)):
        say('W', k, 'ticks 90 found 89', want, tr.at[T0['W'] + k].get(90, {'var': {}})['var'].get(43, 0))
    for k, want in ((5, 89), (6, 90), (12, 90)):
        of('W', 90, 'v.helper7', want, k)
    # X: held in a pause
    for k in list(range(1, 5)) + list(range(17, 24)):
        e = tr.at[T0['X'] + k]
        if 91 in e:
            say('X', k, 'how far from its player', -20., round(world(91, e[91]) - world(ME, e[ME]), 2))
    for k in range(5, 17):
        e = tr.at[T0['X'] + k]
        if 91 in e:
            say('X', k, 'it stays', round(world(91, tr.at[T0['X'] + 4][91]), 2), round(world(91, e[91]), 2))
    say('X', 16, 'and he goes on', True, world(ME, tr.at[T0['X'] + 16][ME]) > world(ME, tr.at[T0['X'] + 5][ME]) + 15)
    # AA, AB: two that each have a state for him, and one that takes its own life
    of('AA', HE, 'life', 920, 4)
    of('AA', HE, 'state', 822, 3, 4)  # the first's: one hit into a state on this tick takes no second (char.go 10903)
    of('AA', HE, 'owner', ME, 3, 4)
    of('AA', 94, 'targets', 1, 3)
    of('AA', 95, 'targets', 1, 3)
    of('AB', 96, 'life', 1000, 9)
    of('AB', 96, 'life', 0, 10, 28)
    of('AB', 96, 'v.alive', 0, 12, 28)
    of('AB', 96, 'state', 1626, 9, 10, 11, 28)
    of('AB', 96, 'ctrl', 1, 9)
    of('AB', 96, 'ctrl', 0, 11, 28)
    of('AB', ME, 'life', 1000, 28)
    # AC, AD: he sets his own fall after the helper that hit him has ended, with nobody else on his list and with player 1 on it
    of('AC', HE, 'life', 970, 3, 40)
    of('AC', HE, 'fall.yvel', -2 / his, 3, 25, 29, 30, 31)
    of('AC', HE, 'v.fall', 0, 3, 29)
    of('AC', HE, 'v.fall', 1, 30, 31)
    there('AC', 97, 0, 19 + pause)
    of('AD', HE, 'life', 980, 3, 14)
    of('AD', HE, 'life', 950, 15, 40)
    of('AD', ME, 'targets', 1, 3, 20, 30)
    of('AD', HE, 'fall.yvel', -2 / his, 3, 25, 29)
    of('AD', HE, 'fall.yvel', -3 / his, 30, 31)
    of('AD', HE, 'v.fall', 1, 30, 31)
    # AE: the later of two on one tick ends, and the earlier one's nochainid holds from then on
    of('AE', HE, 'state', 824, 3, 4, 30, 44)
    of('AE', HE, 'life', 950, 4, 34, 35, 40, 47)  # his own hit pause holds his time: the second blow is on T + 34, or 33
    of('AE', HE, 'life', 935, 50, 55)  # and the third on T + 49, or 48
    of('AE', 99, 'targets', 1, 3)
    # AF: two blows on one of player 1's on one tick
    of('AF', 100, 'life', 1000, 4)
    of('AF', 100, 'life', 940, 5, 30)
    of('AF', 100, 'state', 5000, 4, 5)
    of('AF', HE, 'targets', 2, 4, 20)  # and the one he reversed in U
    of('AF', 101, 'targets', 1, 4)
    of('AF', HE, 'targets', 1, 3)
    of('AF', HE, 'power', 1080, 5)
    of('AF', ME, 'power', 1000, 5, 30)
    of('AF', ME, 'life', 1000, 30)
    # Y, Z: one blow, a player on the ground and his helper in the air
    for case, veloff, states_ in (('Y', 6., (5000, 5020)), ('Z', 5., (150, 154))):
        id = 92 + 'YZ'.index(case)
        of(case, ME, 'state', states_[0], 44, 45)
        of(case, id, 'state', states_[1], 44, 45)
        of(case, HE, 'targets', 3, 44, 45)  # both, and the one he reversed in U
        of(case, HE, 'targets', 1, 43)
        xs = [world(HE, tr.at[T0[case] + k][HE]) for k in range(44, 75)]
        step = next((round(b - a, 2) for a, b in zip(xs, xs[1:]) if b != a), None)
        say(case, 45, 'his first step back', veloff, step)
    print(f'{run}: {done} checks, {bad} differ')


main()
