#!/usr/bin/env python3
"""Probe 83's expectation as data (p83-bola-demi.md), written for vibugen before any run, and its comparison with a trace of the headless
build.

    p83-check.py <p83a, p83b or p83c> <headless trace>

Every 3020 is counted from the first tick its player is in it. It prints what differs, then a count.
"""
import math
import struct
import sys

checks = bad = 0


def say(tick, what, want, got):
    global checks, bad
    checks += 1
    if want != got:
        bad += 1
        print(f'tick {tick}: {what}: expected {want}, got {got}')


def f32(v):
    return struct.unpack('f', struct.pack('f', v))[0]


players, helpers, last = {}, {}, 0
for l in open(sys.argv[2], encoding='utf-8'):
    f = l.split()
    if not f or f[0] == '#':
        continue
    if f[0] == 'T':
        last = int(f[1])
        helpers[last], now = {}, {}
    elif f[0] == 'E':
        e = {'id': int(f[3]), 'p': int(f[4]) - 1, 'owner': int(f[6]), 'state': int(f[7]), 'anim': int(f[14]), 'life': int(f[16]),
             'power': int(f[17]), 'facing': int(f[19]), 'targets': int(f[23])}
        now[e['id']] = e
        if f[5] == '1':
            helpers[last][e['id']] = e
        else:
            players[last, e['p']] = e
    elif f[0] == 'W':
        now[int(f[1])].update(x=float(f[3]), y=float(f[5]))


def enters(p, after):
    return next(n for n in range(after, last) if players[n, p]['state'] == 3020 and players[n - 1, p]['state'] != 3020)


def demi(p, after, hits, nth=0, step=1, free=True):
    """One 3020: its power, its five helpers with their places, and whom the last one hits; free: nobody touches him in it. Ids go on
    from the highest so far (the balls of the intro have the first ones), nth: how many others are made before his first, step: from one of
    his to the next."""
    o = 1 - p
    t = enters(p, after)
    base = max([57] + [i for n in range(0, t) for i in helpers[n]]) + 1 + nth
    say(t, 'its power', 2000, players[t - 1, p]['power'] - players[t, p]['power'])
    if free:
        say(t + 61, 'he is in it', 3020, players[t + 61, p]['state'])
        say(t + 62, 'and out of it', 0, players[t + 62, p]['state'])
    me = players[t + 42, p]
    way = me['facing']
    x, y, scale = me['x'] + way * 50, me['y'] - 30, f32(0.2)
    made = t + 42
    for i in range(5):
        id = base + i * step
        there = [n for n in range(t, t + 200) if id in helpers[n]]
        say(made, f'the ticks of helper {i + 1}', (made, made + 49), (there[0], there[-1]) if there else None)
        if not there:
            return t
        h = helpers[there[0]][id]
        say(made, f'where helper {i + 1} is', (round(x, 3), round(y, 3)), (round(h['x'], 3), round(h['y'], 3)))
        say(made, f'its picture and state {i + 1}', (3022 if i == 4 else 3021, 3020, way), (h['anim'], h['state'], h['facing']))
        dx = int((players[made, o]['x'] - x) * way)  # P2Dist x as it is made, y on its time 10; whole numbers to a WinMUGEN one
        dy = int(players[made + 10, o]['y'] - y)
        x += way * math.floor(min(50, f32(dx * f32(scale * scale))))
        y += math.floor(min(50, f32(dy * scale)))
        scale = f32(scale + f32(0.2))
        made += 10
    hit, id = t + 92, base + 4 * step
    before = players[hit - 1, o]
    if not hits:
        say(hit, 'nobody is hit', (0, before['state'] == 3021), (helpers[hit][id]['targets'], players[hit, o]['state'] == 3021))
        say(hit + 20, 'its state', 3020, helpers[hit + 20][id]['state'])
        return t
    say(hit, 'the one it hits, in his states', (3021, me['id'], 1), (players[hit, o]['state'], players[hit, o]['owner'], helpers[hit][id]['targets']))
    say(hit, 'its state', 3020, helpers[hit][id]['state'])
    say(hit + 1, 'its state', 3022, helpers[hit + 1][id]['state'])
    say(hit + 1, 'the life it took', before['life'], players[hit + 1, o]['life'])
    say(hit, 'whom its maker has as a target, up to the tick he comes down', {0}, {players[n, p]['targets'] for n in range(hit, hit + 101)})
    # no shake holds him in a custom state: time 0 on hit + 1, and 0.8 up from then on
    say(hit + 10, 'how far he has gone up', 8.0, round(before['y'] - players[hit + 10, o]['y'], 1))
    say(hit + 100, 'how far he has gone up', 80.0, round(before['y'] - players[hit + 100, o]['y'], 1))
    say(hit + 100, 'his state', 3021, players[hit + 100, o]['state'])
    e = players[hit + 101, o]
    say(hit + 101, 'his life, his state, his own', (math.ceil(before['life'] / 2), 5050, True), (e['life'], e['state'], e['owner'] == e['id']))
    a, b = players[hit + 101, o], players[hit + 121, o]
    say(hit + 121, 'the pause holds him', (a['x'], a['y']), (b['x'], b['y']))
    say(hit + 1, 'no power by it', players[hit, p]['power'], players[hit + 1, p]['power'])
    return t


run = sys.argv[1]
if run == 'p83a':
    demi(0, 300, True)
    demi(1, 840, False)
elif run == 'p83b':
    say(330, 'both on one tick', enters(0, 300), enters(1, 300))
    demi(0, 300, True, 0, 2)
    demi(1, 300, True, 1, 2)
else:
    demi(0, 380, True)
    t = demi(1, 820, True, free=False)
    say(t, 'he is hit in it, after his helper came', True, any(5000 <= players[n, 1]['state'] < 5030 for n in range(t + 43, t + 62)))
print(f'{run}: {checks} checks, {bad} differ')
