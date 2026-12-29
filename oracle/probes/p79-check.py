#!/usr/bin/env python3
"""Probe 79's expectation as data (p79-bola-projectiles.md), written for vibugen before any run, and its comparison with a trace of the
headless build.

    p79-check.py <p79a, p79b or p79c> <headless trace>

Every move is counted from the first tick its player is in its state. It prints what differs, then a count.
"""
import importlib.util
import math
import os
import struct
import sys

spec = importlib.util.spec_from_file_location('p78', os.path.join(os.path.dirname(os.path.abspath(__file__)), 'p78-check.py'))
p78 = importlib.util.module_from_spec(spec)
sys.dont_write_bytecode = True
spec.loader.exec_module(p78)
say = p78.say


def f32(v):
    return struct.unpack('f', struct.pack('f', v))[0]


class Run:
    def __init__(self, path):
        self.tr = p78.Trace(path)
        self.first = min(self.tr.at)

    def e(self, n, p):
        return self.tr.at[n][p]

    # The first tick from `after` on at which player p is in the state
    def enters(self, p, state, after):
        return next(n for n in range(after, max(self.tr.at)) if self.e(n, p)['state'] == state)

    def hits(self, p, i, a, b):  # player p's hits with projectiles i, from tick a to b: (tick, result)
        return [(n, h[3]) for n in range(a, b + 1) for h in self.tr.hits[n] if h[0] == self.e(n, p)['id'] and h[1:3] == ('proj', i)]

    def there(self, p, i, a, b):  # (tick, status) of player p's projectiles i
        return [(n, j[2]) for n in range(a, b + 1) for j in self.tr.proj[n] if j[0] == p and j[1] == i]

    # 3000: a beam on each tick of its action's elements 9 to 23, 47 of them, each of which hits once
    def beam(self, p, after, name, damage=4, result=1, air=False):
        t, o = self.enters(p, 3000, after), 3 - p
        say(name, t, "the player's power spent", 2000, self.e(t - 1, p)['power'] - self.e(t, p)['power'])
        a, b = t + 40, t + 86
        say(name, a, 'the ticks on which a beam is there', [(n, 'active') for n in range(a, b + 1)], self.there(p, 7000, t, b + 10))
        got = self.hits(p, 7000, t, b + 10)
        first = got[0][0] if air and got else a
        if air:
            say(name, first, 'the one hit is in the air, before', 'A', self.e(first - 1, o)['type'])
        say(name, a, 'the hits', [(n, result) for n in range(first, b + 1)], got)
        say(name, b + 1, 'the life lost', damage * (b + 1 - first), self.e(a - 1, o)['life'] - self.e(b + 1, o)['life'])
        say(name, b + 1, "the power gained by the one who fires", 0, self.e(b + 1, p)['power'] - self.e(t, p)['power'])

    # 3010: one from the edge behind, on the first tick of element 8; its damage is 0.07 times all the power there was
    def shade(self, p, after, name):
        t, o = self.enters(p, 3010, after), 3 - p
        power = self.e(t - 1, p)['power']
        say(name, t, 'the power left', 0, self.e(t, p)['power'])
        c = t + 35
        say(name, c, 'the ticks on which it is there', [(c, 'hit')], self.there(p, 7010, t, t + 80))
        say(name, c, 'where it is', [(round(self.tr.cam[c - 1] + (160 if p == 2 else -160), 3), 0.0)], [(round(j[4], 3), j[5]) for j in self.tr.proj[c] if j[1] == 7010 and j[0] == p])
        say(name, c, 'its hits', [(c, 1)], self.hits(p, 7010, t, t + 80))
        say(name, c + 1, f'the life lost, of {power} power', math.floor(f32(f32(0.07) * power)), self.e(c, o)['life'] - self.e(c + 1, o)['life'])
        return power

    # 1600: one from the edge behind as he comes down; it hits the other once and not him
    def quake(self, p, after, name):
        t, o = self.enters(p, 1600, after), 3 - p
        c = next(n for n in range(t, t + 60) if self.e(n, p)['y'] == 0)
        say(name, c, 'the ticks on which it is there', [(c, 'hit')], self.there(p, 7016, t, c + 20))
        say(name, c, 'its hits', [(c, 1)], self.hits(p, 7016, t, c + 20))
        say(name, c + 1, 'the life lost', 40, self.e(c, o)['life'] - self.e(c + 1, o)['life'])
        say(name, c + 10, 'the life of the one who fires', self.e(t, p)['life'], self.e(c + 10, p)['life'])
        say(name, c + 1, "whether he is hit", False, self.e(c + 1, p)['move'] == 'H')

    # 1210: one from the edge behind on the first tick of element 4 of action 195; it takes the other into his 12110. Two ticks later the
    # helper comes, for projhit(1211) = 1, =1 asks for any projectile of his; none does when he has been taken away himself
    def flash(self, p, after, name, helper=True):
        t, o = self.enters(p, 1210, after), 3 - p
        c = t + 15
        say(name, c, 'the ticks on which it is there', [(c, 'hit')], self.there(p, 1210, t, t + 40))
        say(name, c, 'its hits', [(c, 1)], self.hits(p, 1210, t, t + 40))
        say(name, c, "the other's state and whose it is", (12110, self.e(c, p)['id']), (self.e(c, o)['state'], self.e(c, o)['owner']))
        say(name, c + 1, 'the life lost', 10, self.e(c, o)['life'] - self.e(c + 1, o)['life'])
        # none for the hit; when both hit, what one gets for being hit: 0.6 of the damage
        say(name, c + 1, 'the power gained by the one who fires', 0 if helper else 6, self.e(c + 1, p)['power'] - self.e(c, p)['power'])
        for n in (c + 1, c + 2):
            say(name, n, "var(13), and how many bodies there are", [360, 3] if helper and n == c + 2 else [0, 2], [self.e(n, p)['var'].get(13, 0), self.tr.bodies[n]])


def bodies(path, tr):  # how many entities a tick has: an E line each
    tr.bodies, n = {}, min(tr.at) - 1
    for l in open(path, encoding='utf-8', errors='replace'):
        if l.startswith('T '):
            n += 1
            tr.bodies[n] = 0
        elif l.startswith('E '):
            tr.bodies[n] += 1


if __name__ == '__main__':
    run, path = sys.argv[1], sys.argv[2]
    r = Run(path)
    bodies(path, r.tr)
    if run == 'p79a':
        r.beam(1, 320, '3000')
        a = r.shade(1, 590, '3010 with what is left')
        say('3010 with what is left', 0, 'whether that was less than 3,000', True, a < 3000)
        r.quake(1, 810, '1600')
        r.beam(2, 990, '3000 on one in the air', air=True)
        r.flash(1, 1290, '1210')
    elif run == 'p79b':
        say('3010 with all', 0, 'the power it had', 3000, r.shade(1, 320, '3010 with all'))
        r.quake(1, 590, '1600 on one who holds back')
        r.beam(2, 840, '3000, guarded', damage=1, result=2)
        r.flash(1, 1190, '1210 on one who holds back')
    else:
        t = r.enters(1, 3000, 320)
        say('3000 twice', t, 'when player 2 begins', t, r.enters(2, 3000, 320))
        want = [(n, 'cancel') for n in range(t + 40, t + 87)]
        for p in (1, 2):
            say('3000 twice', t + 40, f"player {p}'s beams", want, r.there(p, 7000, t, t + 96))
            say('3000 twice', t + 40, f"player {p}'s hits", [], r.hits(p, 7000, t, t + 96))
        for p in (1, 2):
            r.shade(p, 510, f'3010 twice, player {p}')
            r.flash(p, 790, f'1210 twice, player {p}', helper=False)
    print(f'{run}: {p78.done} checks, {p78.bad} differ')
    sys.exit(bool(p78.bad))
