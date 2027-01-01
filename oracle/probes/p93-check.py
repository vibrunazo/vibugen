#!/usr/bin/env python3
"""Probe 93's and 94's expectation as data (p93-pictures.md, p94-modifyexplod.md), written for vibugen before any run, and its comparison with a
trace of the headless build.

    p93-check.py <headless trace> <player 1's version><player 2's>     m MUGEN 1.1, o from before 1.0, i IKEMEN GO on 640 units
"""
import sys

WHO = dict(enumerate(sys.argv[2], 1))
NONE, ADD, SUB, DEFAULT = 0, 1, 2, 4
at, n = {}, None


def fields(words):
    out, name = {}, None
    for w in words:
        if w[0].isalpha():
            name = w
            out[name] = []
        else:
            out[name].append(float(w))
    return out


for l in open(sys.argv[1], encoding='utf-8', errors='replace'):
    f = l.split()
    if not f:
        continue
    if f[0] == 'T':
        n = int(f[1])
        at[n] = dict(who={}, drawn={}, explods={}, env=None, seed=0)
    elif f[0] == 'E':
        at[n]['who'][int(f[3])] = (int(f[4]), int(f[5]), int(f[7]))
    elif f[0] == 'G':
        at[n]['seed'] = int(f[1])
    elif f[0] == 'D':
        at[n]['drawn'][int(f[1])] = fields(f[2:])
    elif f[0] == 'Q':
        at[n]['explods'].setdefault(int(f[3]), []).append((int(f[2]), fields(f[4:])))
    elif f[0] == 'N':
        at[n]['env'] = [int(f[i]) for i in (1, 2, 3, 5, 7)]
done = bad = 0


def say(what, want, got, near=1e-3):
    global done, bad
    done += 1
    want, got = list(want or []), list(got or [])
    if len(want) != len(got) or any(abs(a - b) > near for a, b in zip(want, got)):
        bad += 1
        if bad < 60:
            print(f'{what} is {got}, expected {want}')


def whose(t, player, helper=0):
    return next((i for i, w in at[t]['who'].items() if w[0] == player and (w[1] == 0) == (helper == 0)), None)


def drawn(t, player, helper=0):
    d = at[t]['drawn'].get(whose(t, player, helper))
    return d and [d['angle'][0], d['angle'][1], *d['scale'], *d['trans']]


plain = [DEFAULT, 255, 0]
# 400: on each tick, whether AngleDraw draws it turned, by how much, how big, and how blended; an angle stays until another is set, the rest is for the one tick
S400 = {1: None, 2: [0, 30, 1, 1, *plain], 3: [0, 30, 1, 1, *plain], 4: [1, 30, 1, 1, *plain], 5: [0, 30, 1, 1, *plain], 6: [1, 45.5, 2, .5, *plain], 7: [1, 45.5, 1.5, 1, *plain], 8: [1, 45.5, 1, 1.5, *plain],
        9: [0, 45.5, 1, 1, *plain], 10: [0, 70, 1, 1, *plain], 12: None, 13: None, 14: [0, -400, 1, 1, *plain], 16: [1, 0, 1, 1, *plain], 17: None, 18: [1, 0, -1, 0, *plain], 19: None,
        20: [0, 0, 1, 1, ADD, 255, 255], 21: [0, 0, 1, 1, ADD, 100, 156], 22: [0, 0, 1, 1, ADD, 255, 0], 24: [0, 0, 1, 1, NONE, 255, 0], 25: None, 26: [0, 0, 1, 1, ADD, 255, 128], 27: [0, 0, 1, 1, ADD, 255, 0],
        28: [0, 0, 1, 1, ADD, 10, 255], 29: [0, 0, 1, 1, NONE, 255, 0], 30: None, 33: None, 40: [0, 15, 1, 1, *plain], 42: [0, 15, 1, 1, *plain], 44: [1, 15, 1, 1, *plain], 45: [0, 15, 1, 1, *plain], 46: None}
for p, v in WHO.items():
    for k, want in S400.items():
        say(f'400 at {k}, player {p}', want, drawn(150 + k, p))
    say(f'400 at 23, player {p}: a MUGEN character cannot give sub an alpha', [0, 0, 1, 1, SUB, *([5, 7] if v == 'i' else [255, 255])], drawn(173, p))
    made = next(t for t in range(178, 186) if whose(t, p, 3))
    for k, want in {1: [0, 77, 1, 1, *plain], 2: [1, 77, .5, .25, SUB, 255, 255], 3: [0, 77, 1, 1, *plain]}.items():
        say(f"player {p}'s helper at {k}", want, drawn(made + k, p, 3))
# 402 and 502: turned on every tick, the one hits the other: in a hit pause nothing runs, and only a character from before MUGEN 1.0 stays turned, and only when it is his own blow's
for start, a, b in ((210, 1, 2), (280, 2, 1)):
    hit = next(t for t in range(start, start + 20) if at[t + 1]['who'][whose(t + 1, b)][2] // 1000 == 5)
    say(f'{start}: when it hits', [2], [hit - start], 1)
    held = {a: [10, 2, 2], b: [-20, 1, 2]}
    for p, (angle, sx, sy) in held.items():
        for t in (start + 1, hit - 1):
            say(f'{t} player {p} before', [1, angle, sx, sy, ADD, 60, 200], drawn(t, p))
        for t in (hit + 4, hit + 7):
            say(f'{t} player {p} in the pause', [1, angle, sx, sy, ADD, 60, 200] if WHO[p] == 'o' and p == a else [0, angle, 1, 1, *plain], drawn(t, p))
    say(f'{hit + 14} player {a} after it', [1, 10, 2, 2, ADD, 60, 200], drawn(hit + 14, a))
    say(f'{hit + 20} player {b} after it', [0, -20, 1, 1, *plain], drawn(hit + 20, b))
# 403 and 503: a Pause holds both as they are
for k, t in ((9, 9), (10, 10), (14, 10), (18, 10), (20, 12)):
    say(f'403 at {k}', [1, t, 1, 1 + t / 10, *plain], drawn(350 + k, 1))
    say(f'503 at {k}', [1, -t, 1, 1, *plain], drawn(350 + k, 2))
# 404: EnvColor's colour, the ticks left, this one counted, and under; a Pause does not stop it
env = {2: [255, 255, 255, 1, 0], 3: None, 20: None, 21: None, 34: None, 40: None, 41: [255, 255, 255, 6, 0], 42: [255, 255, 255, 5, 0], 43: [9, 9, 9, 2, 1], 44: [9, 9, 9, 1, 1], 45: None}
env |= {k: [10, 20, 300, 9 - k, 1] for k in range(5, 9)} | {9: None} | {k: [1, 2, 3, -1, 0] for k in range(12, 20)} | {k: [200, 100, 50, 34 - k, 0] for k in range(22, 34)}
for k, want in env.items():
    say(f'404 at {k}', want, at[400 + k]['env'])


# 410 and 510: ModifyExplod, every length in the units of a 320 screen
def look(k, p, id, of=0, **want):
    found = [q for i, q in at[450 + k]['explods'].get(whose(450 + k, p, of), []) if i == id]
    if not found:
        say(f'410 at {k}, player {p}: explod {id} there', [1], [0])
    for q in found:
        for name, v in want.items():
            unit = 2 if WHO[p] == 'i' and name in ('rel', 'off', 'vel', 'acc') else 1
            say(f'410 at {k}, player {p}: explod {id}, {name}', v if isinstance(v, (list, tuple)) else [v], [x / unit for x in q[name]], .01)


P1, P2, FRONT, BACK, LEFT, RIGHT, NOWHERE = range(7)
STAGE, SCREEN = 1, 2
for p, v in WHO.items():
    f, i = 1 if p == 1 else -1, v == 'i'
    look(4, p, 1, rel=(10 * f, -20), scale=(1, 1), pri=0, post=P1, space=STAGE)
    look(5, p, 1, scale=(.5, 2), trans=(ADD, 100, 156), pri=5, rel=(99, 99) if i else (10 * f, -20), vel=(9, 9) if i else (0, 0), face=(f, -1 if i else 1, 1))
    look(8, p, 1, scale=(2, 2))
    look(9, p, 1, rel=(-10 * f, -40), vel=(9, 9) if i else (0, 0), face=(f, -1 if i else 1, 1))
    two = [q for id, q in at[455]['explods'][whose(455, p)] if id == 2]
    say(f'410 at 5, player {p}: one random for both', two[0]['rel'], two[1]['rel'])
    say(f'410 at 5, player {p}: and within its range', [30 * f, -30], [two[0]['rel'][0] / (2 if i else 1), two[0]['rel'][1] / (2 if i else 1)], 15)
    look(5, p, 3, post=LEFT, space=SCREEN, rel=(20, 30), off=(-160, 0), vel=(1, 0))
    look(6, p, 3, post=P1, space=SCREEN if i else STAGE, rel=(5 * f, -5), vel=(1, 0) if i else (0, 0))
    look(10, p, 3, post=LEFT if f > 0 else RIGHT, space=SCREEN, rel=(30 * f, 40), face=(f, 1, 1))
    look(14, p, 3, post=LEFT if f > 0 else RIGHT, space=SCREEN, rel=(-30, 50), vel=(-1, .5))
    look(4, p, 4, face=(f, -1, -1), rel=(15 * f, -15))
    look(6, p, 4, post=P2, face=(-f, 1 if i or f < 0 else -1, 1 if i else -1), rel=(-25 * f, -25))
    look(9, p, 4, post=LEFT if f > 0 else RIGHT, face=(f, 1, 1 if i else -1), rel=(30 * f, 60))
    look(4, p, 5, post=P1 if v == 'o' else NOWHERE, rel=(50 * f if v == 'o' else 50, -50), acc=(.25, .125))
    look(7, p, 5, layer=1, top=1, pri=0, shadow=(1, 2, 3), under=1, acc=(1, 1) if i else (.25, .125), rem=25 if i else 20)
    look(10, p, 5, layer=0, top=0, under=1, pri=10)
    look(12, p, 5, post=P2, rel=(50 * f, -50), acc=(.5, 0))
    look(6, p, 6, face=(f, -2 if i or f > 0 else 1, -1), rel=(-20 * f, -70))
    look(9, p, 6, face=(f, 1 if i or f < 0 else -2, 1 if i else -1))
    look(4, p, 7, post=P1, space=SCREEN, rel=(10 * f, -10))
    look(4, p, 8, post=LEFT, space=STAGE, rel=(12, -12))
    look(4, p, 9, space=SCREEN, **(dict(post=P1, rel=(14 * f, 14)) if v == 'o' else dict(post=NOWHERE, rel=(14, 14), off=(-160, 0))))
    look(4, p, 10, post=RIGHT, space=STAGE, rel=(-16, -16))
    look(7, p, 7, post=RIGHT, space=STAGE, rel=(-20, -20))
    look(8, p, 8, post=P1, space=SCREEN, rel=(22 * f, -22))
    look(9, p, 9, space=STAGE if i else SCREEN)
    look(10, p, 10, post=RIGHT, space=STAGE if i else SCREEN, rel=(-24, 24))
    look(6, p, 11, rel=(-40 * f, -10))
    look(12, p, 11, rel=(-40, -10) if i else (0, 0), post=P1)
    look(16, p, 11, hit=1, hold=1, trans=(SUB, 255, 255))
    look(18, p, 11, super=-1, trans=(NONE, 255, 0))
    look(20, p, 11, super=0, rem=-2, trans=(DEFAULT, 255, 0))
    look(24, p, 7, pri=9)
    look(24, p, 2, pri=9)
    two = [q for id, q in at[476]['explods'][whose(476, p)] if id == 2]
    say(f'410 at 26, player {p}: one random for both', two[0]['pri'] + two[0]['scale'], two[1]['pri'] + two[1]['scale'])
    look(27, p, 12, acc=(.5, .25))
    look(28, p, 12, acc=(.5, .25) if i else (0, 0), rel=(-5 * f, -65))
    look(28, p, 13, under=0, trans=(ADD, 255, 0))
    say(f'410 at 28, player {p}: explod 13 is bound no more', [0], [next(q for id, q in at[478]['explods'][whose(478, p)] if id == 13)['bind'][1]])
    look(29, p, 0, layer=1, top=0, pri=-2**31)
    look(30, p, 0, layer=1, top=0, pri=3)
    look(32, p, -1, pri=2**31 - 1)
    look(32, p, 0, pri=11)
    look(35, p, 13, pri=11)
    look(35, p, 13, of=4, pri=6)
    look(37, p, 13, pri=8)
    look(37, p, 13, of=4, pri=6)


# 500 on: an explod made and changed in state -2. The second and the third change find player 2 in a state of player 1's, and go by his own
# version all the same; but const240p goes by the state's owner, whose units may be half or twice as wide. Both look the other way by now
for p, v in WHO.items():
    f, i = -1 if p == 1 else 1, v == 'i'
    w = (2 if WHO[1] == 'i' else 1) / (2 if i else 1)
    say(f'500 at 20: player {p} is in', [412 if p == 1 else 420], [at[520]['who'][whose(520, p)][2]])
    look(52, p, 20, rel=(3 * f, -3), face=(f, 1, 1), rem=-1)
    look(53, p, 20, rel=(7 * w, -7 * w) if i else (3 * f, -3), face=(f, -1 if i else 1, 1), rem=91 if i else 90)
    look(70, p, 20, rel=(9 * w, -9 * w) if i else (3 * f, -3), face=(f, 1, -1 if i else 1), rem=98 if i else 80)
    look(72, p, 20, rel=(11 * f * w, -11 * w), face=(f, -1 if i or f > 0 else 1, 1), pause=25 if i else 5)


def draws(a, b):
    for k in range(12):
        if a == b:
            return k
        a = 16807 * (a % 127773) - 2836 * (a // 127773)
        a += 2147483647 if a <= 0 else 0
    return -1


for k, want in {4: 0, 5: 4, 6: 0, 22: 0, 24: 0, 26: 4}.items():
    say(f'410 at {k}: what was drawn by both', [want], [draws(at[449 + k]['seed'], at[450 + k]['seed'])])
print(f'{done} checks, {bad} differ')
