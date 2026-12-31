#!/usr/bin/env python3
"""Probe 81's expectation as data (p81-bola-levels.md), written for vibugen before any run, and its comparison with a trace of the headless
build.

    p81-check.py <p81a or p81b> <headless trace>

Every move is counted from the first tick its player is in its state. It prints what differs, then a count.
"""
import sys

checks = bad = 0


def say(name, tick, what, want, got):
    global checks, bad
    checks += 1
    if want != got:
        bad += 1
        print(f'{name} tick {tick}: {what}: expected {want}, got {got}')


def ints(s):  # {20=1,21=4} as a dictionary
    return {int(k): int(v) for k, v in (p.split('=') for p in s.strip('{}').split(',') if p)}


class Run:
    def __init__(self, path):
        self.players, self.helpers, self.vars, self.ids = {}, {}, {}, {}
        n = -1
        for l in open(path, encoding='utf-8'):
            f = l.split()
            if not f or f[0] == '#':
                continue
            if f[0] == 'T':
                n = int(f[1])
                self.helpers[n], now = [], {}
            elif f[0] == 'E':
                e = {'id': int(f[3]), 'p': int(f[4]), 'owner': int(f[6]), 'state': int(f[7]), 'move': f[9],
                     'anim': int(f[14]), 'life': int(f[16]), 'power': int(f[17]), 'ctrl': f[18], 'facing': int(f[19])}
                if f[5] == '1':
                    self.helpers[n].append(e)
                else:
                    self.players[n, e['p']] = e
                    self.ids[e['id']] = e['p']
                now[e['id']] = e
            elif f[0] == 'W':
                now[int(f[1])].update(x=float(f[3]), y=float(f[5]))  # in the world: an E line's x is from the camera
                if int(f[1]) in self.ids:
                    self.vars[n, self.ids[int(f[1])]] = ints(f[7])
        self.last = n

    def e(self, n, p):
        return self.players[n, p]

    def var(self, n, p, i):
        return self.vars[n, p].get(i, 0)

    def enters(self, p, state, after):
        return next(n for n in range(after, self.last) if self.e(n, p)['state'] == state and self.e(n - 1, p)['state'] != state)

    def there(self, p, state, a, b):  # the ticks on which player p has helpers in the state, and how many
        out = {}
        for n in range(a, b + 1):
            k = sum(h['p'] == p and h['state'] == state for h in self.helpers[n])
            if k:
                out[n] = k
        return out

    def level_up(self, name, p, after, was, hit=None):
        t = self.enters(p, 3200, after)
        say(name, t, 'the power it takes', 1000 + 1000 * was, self.e(t - 1, p)['power'] - self.e(t, p)['power'])
        end = t + 80 if hit is None else hit(t)
        say(name, t, 'the ticks of 8000', {n: 1 for n in range(t + 1, end + 1)}, self.there(p, 8000, t, t + 120))
        for n in range(t + 1, end + 1):
            h = [h for h in self.helpers[n] if h['p'] == p and h['state'] == 8000]
            if h:
                him = self.e(n, p)
                say(name, n, "8000's action", 8000 + was, h[0]['anim'])
                say(name, n, "8000's place", (him['x'], him['y'] - 40), (h[0]['x'], h[0]['y']))
        if hit is not None:
            say(name, t, 'his level after it', was, self.var(t + 120, p, 20))
            return t
        say(name, t, 'the tick his level rises', (was, was + 1), (self.var(t + 69, p, 20), self.var(t + 70, p, 20)))
        want = {n: was for n in range(t, t + 70) if was}
        want.update({n: was + 1 for n in range(t + 71, t + 121)})
        say(name, t, 'the electrons', want, self.there(p, 7100, t, t + 120))
        say(name, t + 100, 'the state after it', (3200, 0), (self.e(t + 99, p)['state'], self.e(t + 100, p)['state']))
        return t

    def teleport(self, name, p, after, fwd, up, down=0):  # fwd: ticks with forward held less those with back, and so on, among its times 0 to 9
        t = self.enters(p, 1200, after)
        b, a, power = self.e(t + 10, p), self.e(t + 11, p), self.e(t - 1, p)['power'] - self.e(t, p)['power']
        say(name, t, 'the power it takes', 1000, power)
        pushed = self.e(t + 11, 3 - p)['x'] - self.e(t + 10, 3 - p)['x']  # the other's half of a push: his own is as much, the other way
        say(name, t + 11, 'how far along', 20.0 * fwd * a['facing'], round(a['x'] + pushed - b['x'], 3))
        y = b['y'] - 10 * up + 10 * down
        say(name, t + 11, 'how high', round(min(y, 0.0), 3), round(a['y'], 3))
        say(name, t + 16, 'the state after it', (1200, 50 if a['y'] < 0 else 52), (self.e(t + 15, p)['state'], self.e(t + 16, p)['state']))
        return t


run, r = sys.argv[1], Run(sys.argv[2])
if run == 'p81a':
    t = r.level_up('3200, to 1', 1, 330, 0)
    t = r.level_up('3200, to 2', 1, t + 100, 1)

    def hit(t):  # the tick player 2 is hit on
        return next(n for n in range(t, t + 200) if r.e(n, 2)['move'] == 'H')
    t = r.level_up('player 2, hit', 2, t + 100, 0, hit)
    say('player 2, hit', t, 'hit after the pause and before his level', True, t + 61 <= hit(t) < t + 70)
    t = r.level_up('player 2, to 1', 2, t + 150, 0)
    r.teleport('player 2 back', 2, t + 100, -9, 9)
else:
    t, u = r.enters(1, 3200, 330), r.enters(2, 3200, 330)
    say('both', t, 'on one tick', t, u)
    r.level_up('both, player 1', 1, 330, 0)
    r.level_up('both, player 2', 2, 330, 0)
    t = r.teleport('player 1 forward', 1, t + 100, 9, 9)
    t = r.teleport('player 1 from the air', 1, t + 16, -9, 0, 9)
    r.teleport('player 2 forward', 2, t + 16, 9, 0)
print(f'{run}: {checks} checks, {bad} differ')
