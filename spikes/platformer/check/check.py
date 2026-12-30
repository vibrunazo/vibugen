#!/usr/bin/env python3
"""Checks the platformer spike's traces (run.gd) against what README.md expects of each scene.

    python check.py <folder of traces, each named scene.trace> [scene ...]

The numbers come from Bola's own constants, worked out here apart from the runtime: 7 up, gravity 0.25, 2 a tick walking."""
import math
import struct
import sys
from pathlib import Path

UPPER, LOWER, PLATFORM, FAR = -362 / 3, -181 / 3, -200 / 3, -60 / 3
GRID = 1 / 256


def read(path):
    rows = []
    for line in Path(path).read_text().splitlines():
        f = line.split()
        d = dict(x.split('=') for x in f[1:] if '=' in x)
        for k in ('x', 'y', 'vx', 'vy', 'ground', 'posy', 'side', 'lift'):
            if k not in d:
                continue
            d[k] = struct.unpack('>f', bytes.fromhex(d[k]))[0]
        rows.append(dict(d, tick=int(f[0]), state=int(d['state']), type=f[2]))
    return rows


def moves_to(drop, speed=0.0):
    """How many moves until the feet are at or past a floor `drop` below, falling, and how far past it they are"""
    y, v, n = 0.0, speed, 0
    while True:
        y, v, n = y + v, v + 0.25, n + 1
        if v > 0 and y >= drop:
            return n, y - drop


class Check:
    def __init__(self, rows):
        self.rows, self.wrong = rows, []

    def that(self, ok, what):
        if not ok:
            self.wrong.append(what)

    def common(self, until):
        """What holds in every scene, up to a tick: exactly 0 on the ground, never 0 or more in the air but on the tick it lands"""
        for r in self.rows:
            if r['tick'] > until:
                break
            if r['type'][0] in 'SC' and r['state'] not in (40, 52, 820): # one who lies bounces, off the ground; one held stands where he is held
                self.that(r['posy'] == 0, f"tick {r['tick']}: stands in state {r['state']} with Pos Y {r['posy']}")
            if r['type'][0] == 'A' and r['state'] == 50 and r['tick'] > self.rows[0]['tick']:
                self.that(r['posy'] < 0 or r['vy'] <= 0, f"tick {r['tick']}: falls in the air with Pos Y {r['posy']}")

    def flight(self, floor, moves, past, after=0):
        """From the first tick in state 50 to state 52: how many moves, how far past the floor, on which floor"""
        air = [r for r in self.rows if r['state'] == 50 and r['tick'] > after]
        land = [r for r in self.rows if r['state'] == 52 and r['tick'] > after]
        if not air or not land:
            self.that(False, f'no flight and landing: {len(air)} ticks in the air, {len(land)} landing')
            return None
        # a jump's first tick in state 50 has moved once; a fall's is the tick it left on, which has not moved down yet
        n = land[0]['tick'] - air[0]['tick'] + (1 if air[0]['vy'] < -1 else 0)
        self.that(n == moves, f'lands on move {n}, not {moves}')
        # a line is written at the tick's end, when state 52 has put him on the floor: what the landing read is the last move's
        last = [r for r in air if r['tick'] < land[0]['tick']][-1]
        read_past = last['y'] + last['vy'] - land[0]['ground']
        self.that(abs(read_past - past) < 2 * GRID, f'Pos Y {read_past} at the landing, not {past}')
        self.that(abs(land[0]['ground'] - floor) <= GRID, f"lands on {land[0]['ground']}, not {floor}")
        self.that(self.rows[-1]['state'] in (0, 20) and abs(self.rows[-1]['y'] - floor) <= GRID, f"ends in state {self.rows[-1]['state']} at {self.rows[-1]['y']}")
        return land[0]['tick']


def walk_off(c):
    c.flight(0, *moves_to(-UPPER))


def walk_down(c):
    # from 120 2/3 onto 60 1/3: the same drop as from there to the floor
    c.flight(LOWER, *moves_to(LOWER - UPPER))


def jump(c, floor=0.0):
    c.flight(floor, 57, 0.0)


def jump_ledge(c):
    jump(c, LOWER)


def jump_up(c):
    c.flight(LOWER, *moves_to(LOWER, -7.0))


def wall(c):
    c.that(all(r['x'] <= 90 + 1e-4 for r in c.rows), 'past the wall')
    c.that(any(abs(r['x'] - 90) < 1e-3 for r in c.rows), f"stops at {max(r['x'] for r in c.rows)}, not 90")
    c.that(all(r['state'] in (0, 5, 20) for r in c.rows), 'a state other than standing and walking')


def leap(c):
    c.that(c.rows[-1]['x'] == 90, f"ends at {c.rows[-1]['x']}, not 90")
    c.that(all(r['x'] <= 90 or r['tick'] == 10 for r in c.rows), 'in the ledge after the tick of the leap')


def leap_gap(c):
    c.that(all(r['state'] == 0 for r in c.rows), 'in no state but 0')
    c.that(abs(c.rows[-1]['x'] - 75) < 0.01 and c.rows[-1]['y'] == c.rows[-1]['ground'] == -30, 'stands on the other block, at 75')


def leap_thin(c):
    c.that(c.rows[-1]['x'] == 30, f"ends at {c.rows[-1]['x']}, not 30")


def corner(c):
    """Beside a ledge from x 100, 60 1/3 high: his feet are over its top as he comes within 10 of it, so he goes on to 95.5, and no further"""
    moves, past = moves_to(62, 0.5)
    c.that(abs(max(r['x'] for r in c.rows) - 95.5) < 1e-3, f"gets to {max(r['x'] for r in c.rows)}, not 95.5")
    c.that(all(b['x'] >= a['x'] for a, b in zip(c.rows, c.rows[1:]) if a['tick'] > 5), 'he is moved back out of the ledge')
    land = next((r['tick'] for r in c.rows if r['state'] == 52), 0)
    c.that(land == 5 + moves, f'lands on tick {land}, not {5 + moves}')
    c.that(c.rows[-1]['y'] == 0 and c.rows[-1]['state'] == 0, f"ends in state {c.rows[-1]['state']} at {c.rows[-1]['y']}")


def attack_fall(c):
    began, off, land = kick(c, 1000 / 3)
    c.that(land == 0 or c.rows[land]['ground'] == round(FAR / GRID) * GRID, 'lands elsewhere')
    # the kick's eighth picture, 33 ticks in, is where its state stops attacking: from there he falls as from a walk. In that one tick
    # the state's physics is the ground's, and he gains no speed
    c.that([r['tick'] for r in c.rows if r['state'] == 50][:1] == [c.rows[began]['tick'] + 33], 'does not fall in state 50 from the kick\'s tick 33')
    c.that(all(r['ctrl'] == '1' for r in c.rows if r['state'] == 50), 'falls without control')
    y, v, i = 0.0, 0.0, off
    while y < FAR - UPPER:
        i, y = i + 1, y + v
        v += 0 if i == began + 33 else 0.25
    c.that(i == land, f'lands {land - off} ticks past the edge, not {i - off}')


def attack_land(c):
    began, off, land = kick(c, 0)
    c.that(all(r['state'] != 50 for r in c.rows), 'the kick ends in the air')
    c.that(land - off == moves_to(30)[0], f'lands {land - off} ticks past the edge, not {moves_to(30)[0]}')


def attack_after(c):
    kick(c, 0)
    for r in c.rows[66:71]:
        c.that(r['state'] == 430 and r['type'] == 'CA' and r['posy'] == -20, f"tick {r['tick']}: state {r['state']} {r['type']} at Pos Y {r['posy']}, not 430 CA at -20")


def in_air(c, wanted):
    """The states he is in over the floor, in their order: all but the last fall of one who is hit are of type A, and he comes down"""
    up = [r for r in c.rows if r['posy'] < 0]
    states = [r['state'] for i, r in enumerate(up) if i == 0 or r['state'] != up[i - 1]['state']]
    c.that(states == wanted, f'in the air in {states}, not in {wanted}')
    c.that(all(r['type'][0] == 'A' for r in up if r['state'] != 5101), 'in the air in a state of the ground')
    c.that(c.rows[-1]['posy'] == 0 and c.rows[-1]['state'] == 0, f"ends in state {c.rows[-1]['state']} at Pos Y {c.rows[-1]['posy']}")


def attack_ends(c):
    in_air(c, [430, 50])


def attack_next(c):
    in_air(c, [440, 430, 50])


def attack_hit(c):
    in_air(c, [440, 5050, 5101])


def attack_held(c):
    """Seized in the air, over the edge, into a state of the ground of the other one's: it holds him where he is, 50 ticks of its own time, and he falls after it"""
    rows = [r for r in c.rows if r['player'] == '0']
    held = [r for r in rows if r['state'] == 820]
    c.that(50 <= len(held) <= 51, f'{len(held)} ticks in 820')
    c.that(len({(r['x'], r['y']) for r in held}) == 1 and held[0]['posy'] < 0, 'he moves in it, or is on the ground')
    after = [r for r in rows if held and r['tick'] > held[-1]['tick']]
    c.that(after and after[0]['state'] == 50 and after[0]['type'][0] == 'A', f"after it state {after[0]['state'] if after else 'none'}")
    c.that(rows[-1]['state'] == 0 and abs(rows[-1]['y'] - PLATFORM) < GRID, f"ends in {rows[-1]['state']} at {rows[-1]['y']}, not on the platform")


def bound_hit(c):
    """Held up by a bind, 20 over the floor, in the own state of one hit (5001); it is over, he is 20 up in state 0's place, and falls"""
    rows = [r for r in c.rows if r['player'] == '0']
    up = [r for r in rows if r['state'] == 5001 and r['y'] == -20]
    c.that(len(up) > 10, f'{len(up)} ticks held up')
    after = [r for r in rows if up and r['tick'] > up[-1]['tick']]
    c.that([r['state'] for r in after[:2]] == [0, 50], f"the hit over: states {[r['state'] for r in after[:2]]}, not 0 while the bind lasts and then 50")
    c.that(any(r['state'] == 50 for r in after) and any(r['state'] == 52 for r in after), 'he does not fall and land')
    c.that(rows[-1]['state'] == 0 and rows[-1]['y'] == 0, f"ends in {rows[-1]['state']} at {rows[-1]['y']}")


def bound_edge(c):
    """The same beside the ledge's edge at 100, as high as its top: he stands on nothing there while he is bound"""
    rows = [r for r in c.rows if r['player'] == '0']
    top = next(r['y'] for r in c.rows if r['player'] == '1')
    up = [r for r in rows if r['state'] == 5001 and r['x'] < 100 and r['y'] == top]
    c.that(len(up) > 10, f'{len(up)} ticks held there')
    after = [r for r in rows if up and r['tick'] > up[-1]['tick']]
    c.that(any(r['state'] == 50 for r in after) and any(r['state'] == 52 for r in after), 'he does not fall and land')
    c.that(not any(r['state'] in (5040, 5050) for r in rows), 'he falls as one hit')
    c.that(rows[-1]['state'] == 0 and rows[-1]['y'] == 0, f"ends in {rows[-1]['state']} at {rows[-1]['y']}")


def kick(c, edge):
    """Where the slide kick begins, is over the edge and lands: from the edge on it is the same state, in the air, without control"""
    began = next((i for i, r in enumerate(c.rows) if r['state'] == 440), 0)
    off = next((i for i, r in enumerate(c.rows) if r['x'] > edge), 0)
    land = next((i for i, r in enumerate(c.rows) if i > off and r['state'] == 52), 0)
    c.that(0 < began < off < land, f'kick, edge and landing at lines {began}, {off} and {land}')
    c.that(c.rows[off - 1]['type'] == 'CA', f"on the ground his type is {c.rows[off - 1]['type']}, not CA")
    for r in c.rows[off:min(land, began + 33)]:
        c.that(r['state'] == 440 and r['type'] == 'AA' and r['ctrl'] == '0', f"tick {r['tick']}: state {r['state']} {r['type']}, control {r['ctrl']}")
    return began, off, land


def air_facing(way):
    def check(c):
        hit = [r for r in c.rows if r['player'] == '0' and r['state'] == 600]
        c.that(hit and all(r['facing'] == str(way) for r in hit), f"faces {[r['facing'] for r in hit][:1]} in the air attack, not {way}")
    return check


def slid(c, player, edge, way):
    """The first line of one who is past an edge, and the one before it"""
    rows = [r for r in c.rows if r["player"] == player]
    i = next((i for i, r in enumerate(rows) if (r['x'] - edge) * way > 0), None)
    return (rows, None, None) if i is None else (rows, rows[i - 1], rows[i])


def hit_fall(c):
    rows, before, off = slid(c, '1', 100, -1)
    c.that(off is not None and before['type'][:2] == 'SH' and off['state'] == 5040, f"off the edge in state {off and off['state']}, not 5040")
    c.that(any(r['state'] == 52 for r in rows) and rows[-1]['state'] == 0 and rows[-1]['y'] == 0, f"ends in state {rows[-1]['state']} at {rows[-1]['y']}")


def lying_fall(c):
    rows, before, off = slid(c, '0', 1000 / 3, 1)
    c.that(off is not None and before['type'][0] == 'L' and off['state'] == 5050, f"off the edge in state {off and off['state']}, not 5050")
    air = [r for r in rows if r['state'] == 5050]
    c.that(any(r['state'] == 5100 for r in rows) and air and air[-1]['posy'] >= 25 and air[-1]['ground'] == 0, 'does not land 25 below the floor')


def land_fall(c):
    land = next((r['tick'] for r in c.rows if r['state'] == 52), 0)
    c.that(land == 8, f'lands on tick {land}, not 8')
    _, before, off = slid(c, '0', 1000 / 3, 1)
    c.that(off is not None and before['state'] == 52 and before['ctrl'] == '0' and off['state'] == 50 and off['ctrl'] == '1',
           f"off the edge from state {before and before['state']} in {off and off['state']}")
    c.flight(PLATFORM, *moves_to(PLATFORM - UPPER), after=land)  # onto the platform beside the ledge


def passed_edge(c):
    """From 70 up beside the lower ledge's edge at 100, 3 along a tick: he sinks below its top, 60 1/3, is past the edge long before he is 25 below it,
    and from there on it is the floor at 0 that he has to be 25 below"""
    x, y, v, want, sunk = 114.0, -70.0, 2.0, [], 0
    while not want or want[-1][1] < 25 or x > 100:
        x, y, v = x - 3, y + v, v + 0.35
        ground = LOWER if x > 100 else 0
        sunk += y > ground and x > 100
        want.append((x, y - ground, ground))
    c.that(sunk == 1 and max(p for x, p, _ in want if x > 100) < 25, 'the scene itself: he is not below the top before the edge, or lands there')
    air = [r for r in c.rows if r['state'] == 5050]
    c.that(len(air) == len(want), f'{len(air)} ticks in the air, not {len(want)}')
    for r, (x, p, ground) in zip(air, want):
        c.that(abs(r['x'] - x) < 1e-3 and abs(r['posy'] - p) < 0.01 and abs(r['ground'] - ground) <= GRID,
               f"tick {r['tick']}: at {r['x']}, Pos Y {r['posy']}, ground {r['ground']}, not {x}, {p:.3f}, {ground:.3f}")
    c.that(any(r['state'] == 5100 for r in c.rows) and c.rows[-1]['state'] == 0 and c.rows[-1]['y'] == 0, f"ends in state {c.rows[-1]['state']} at {c.rows[-1]['y']}")


def passed_again(c):
    """From 30 up over the floor at 0, down at 2: 11.25 below it he is thrown up again at 10, past the platform's top, and it is the platform he falls to:
    he lands once he is 25 below that"""
    y, v, want, over = -30.0, 2.0, [], False
    while not want or want[-1][1] < 25 or v < 0:
        if len(want) == 11:
            v = -10.0
        y, v = y + v, v + 0.35
        over = over or y <= PLATFORM
        want.append((y, y - (PLATFORM if over else 0)))
    c.that(0 < want[10][1] < 25 and over, 'the scene itself: he is not below the floor, or not thrown past the platform')
    air = [r for r in c.rows if r['state'] == 5050]
    c.that(len(air) == len(want), f'{len(air)} ticks in the air, not {len(want)}')
    for r, (y, p) in zip(air, want):
        c.that(abs(r['y'] - y) < 0.01 and abs(r['posy'] - p) < 0.01, f"tick {r['tick']}: at {r['y']}, Pos Y {r['posy']}, not {y:.3f}, {p:.3f}")
    c.that(c.rows[-1]['state'] == 0 and abs(c.rows[-1]['y'] - PLATFORM) <= GRID, f"ends in state {c.rows[-1]['state']} at {c.rows[-1]['y']}")


def just_under(c):
    """At his highest he is 0.4 under the platform's top: he was never over it, so it is the floor at 0 that he falls to"""
    moves, _ = moves_to(66, -0.25)
    top = min(r['y'] for r in c.rows)
    c.that(abs(top + 66.25) < 1e-3 and top > PLATFORM, f'rises to {top}, not -66.25')
    c.that(all(r['ground'] == 0 for r in c.rows if r['tick'] > 5), 'measures from the platform')
    land = next((r['tick'] for r in c.rows if r['state'] == 52), 0)
    c.that(land == 5 + moves and c.rows[-1]['y'] == 0, f"lands on tick {land}, not {5 + moves}, and ends at {c.rows[-1]['y']}")


def two_tops(c):
    """From 0.5 under the platform's top, 10 down in one tick: past a solid top at -58 too, and that one he was over: he lands on it at once"""
    land = next((r for r in c.rows if r['state'] == 52), None)
    c.that(land is not None and land['tick'] == 6 and land['ground'] == -58, f"lands {(land['tick'], land['ground']) if land else 'never'}, not on tick 6 at -58")
    c.that(c.rows[-1]['state'] == 0 and c.rows[-1]['y'] == -58, f"ends in state {c.rows[-1]['state']} at {c.rows[-1]['y']}")


def next_block(c):
    """From 40 over a block 20 high, 3 along a tick: he is 25 below its top, over the next one, on the tick this works out"""
    y, v, n = -60.0, 2.0, 0
    while y < -20 + 25:
        y, v, n = y + v, v + 0.35, n + 1
    air = [r for r in c.rows if r['state'] == 5050]
    c.that(any(r['x'] < 50 and r['posy'] > 0 for r in air), 'is not in the first block before he comes to the next')
    c.that(10 + 3 * n > 50 and len(air) == n and abs(air[-1]['x'] - (10 + 3 * n)) < 1e-3, f"{len(air)} ticks to {air[-1]['x']}, not {n} to {10 + 3 * n}")
    c.that(any(r['state'] == 5100 and r['y'] == -20 for r in c.rows), 'does not land on the block')


def mover_under(c):
    r = next(r for r in c.rows if r['tick'] == 11)
    c.that(r['state'] == 52 and r['posy'] == 0, f"after the lift has come up: state {r['state']}, Pos Y {r['posy']}")
    c.that(all(r['posy'] == 0 for r in c.rows if r['tick'] > 11), 'is not on it later')


def dead(c):
    for r in c.rows:
        c.that(r['p2'] == ('1' if r['tick'] <= 10 else '-1'), f"tick {r['tick']}: P2 is {r['p2']}")


def comes_again(c):
    first, next_one = ([r for r in c.rows if r['player'] == n] for n in '13')
    down = next(r['tick'] for r in first if r['state'] == 5150)
    c.that(first[-1]['tick'] - down == 59, f"lies from {down} to {first[-1]['tick']}, not 60 ticks")
    came = next_one[0]['tick'] if next_one else 0
    c.that(came - down == 60 + 181, f'another comes on tick {came}, not 241 after {down}')
    c.that({r['player'] for r in c.rows} == {'0', '1', '3'}, f"the players: {sorted({r['player'] for r in c.rows})}")
    c.that(all(r['state'] == 0 and r['ctrl'] == '1' and r['x'] == 60 and r['y'] == 0 for r in next_one), 'does not stand where the first began, with control')
    c.that(all(r['p2'] == ('1' if r['tick'] <= 10 else '3' if came and r['tick'] >= came else '-1') for r in c.rows), 'P2 is not the one, nobody, and then the other')


def far(c):
    for r, o in zip(c.rows[::2], c.rows[1::2]):
        c.that(r['p2'] == ('1' if abs(o['x'] - r['x']) <= 320 else '-1'), f"tick {r['tick']}: P2 is {r['p2']}, {o['x'] - r['x']} away")
    c.that({r['p2'] for r in c.rows} == {'1', '-1'}, 'never both')


def above_later(c):
    for r, o in zip(c.rows[::2], c.rows[1::2]):
        c.that(r['p2'] == ('1' if o['y'] - r['y'] <= 50 else '-1'), f"tick {r['tick']}: P2 is {r['p2']}, {o['y'] - r['y']} below")
    c.that({r['p2'] for r in c.rows} == {'1', '-1'}, 'never both')


def above(c):
    c.that(all(r['p2'] == '-1' for r in c.rows), 'one on the ledge is P2')


def pit(c):
    air = [r for r in c.rows if r['state'] == 50]
    c.that(len(air) > 20, f'{len(air)} ticks over the pit')
    c.that(all(r['posy'] < 0 for r in air[1:]), 'Pos Y of 0 or more over the pit')
    c.that(not any(r['state'] == 52 for r in c.rows), 'lands over the pit')
    c.that(c.rows[-1]['state'] in (0, 20) and c.rows[-1]['y'] == 0, 'is not put back')


def height_at(x):
    """The slope: from 0 at -133 1/3 to -66 2/3 at -300, where the plateau begins"""
    return 0.0 if x >= -400 / 3 else PLATFORM if x <= -300 else (x + 400 / 3) * 0.4


def slope(c):
    for r in c.rows:
        c.that(r['state'] in (0, 5, 20), f"tick {r['tick']}: state {r['state']} on the slope")
        c.that(abs(r['y'] - height_at(r['x'])) < 0.01, f"tick {r['tick']}: at {r['y']}, the slope is at {height_at(r['x'])}")
    ys = [r['y'] for r in c.rows]
    c.that(max(ys) - min(ys) > 66, f'climbs {max(ys) - min(ys)}, not the whole slope')


def through(c):
    c.flight(PLATFORM, *moves_to(PLATFORM, -7.0))


def ceiling(c):
    top = min(r['y'] for r in c.rows)
    c.that(abs(top + 50) < 1e-3, f'the feet rise to {top}, not -50 (the ceiling at -100, 50 to its head)')
    hit = next((r['tick'] for r in c.rows if abs(r['y'] + 50) < 1e-3), 0)
    land = next((r['tick'] for r in c.rows if r['state'] == 52), 0)
    c.that(land - hit == 16, f'lands {land - hit} moves after the ceiling, not 16')


def way(tick, ticks, length):
    """How far a mover has gone at a tick: there in `ticks`, and back"""
    t = tick % (2 * ticks)
    return length * min(t, 2 * ticks - t) / ticks


def mover_side(c):
    for r in c.rows:
        c.that(abs(r['side'] - (-100 + way(r['tick'], 240, 100))) < 1e-3, f"tick {r['tick']}: the platform is at {r['side']}")
        c.that(r['state'] == 0 and abs(r['x'] - (-95 + way(r['tick'], 240, 100))) < 0.01, f"tick {r['tick']}: state {r['state']} at {r['x']}")
        c.that(r['posy'] == 0 and r['y'] == -50, f"tick {r['tick']}: Pos Y {r['posy']} at {r['y']}")


def mover_lift(c):
    for r in c.rows:
        c.that(abs(r['y'] - way(r['tick'], 210, -90)) <= GRID, f"tick {r['tick']}: at {r['y']}, the lift at {way(r['tick'], 210, -90)}")
        c.that(r['state'] == 0 and r['posy'] == 0, f"tick {r['tick']}: state {r['state']}, Pos Y {r['posy']}")


def mover_jump(c):
    air = [r for r in c.rows if r['state'] == 50]
    y, v, tick = air[0]['y'], air[0]['vy'], air[0]['tick']
    while not (v > 0 and y >= way(tick, 210, -90)):
        y, v, tick = y + v, v + 0.25, tick + 1
    land = next((r['tick'] for r in c.rows if r['state'] == 52), 0)
    c.that(land == tick and tick - air[0]['tick'] < 57, f'lands on tick {land}, not {tick}')
    c.that(all(r['posy'] == 0 for r in c.rows if r['tick'] >= land), 'Pos Y is not 0 after it')


def mover_hit(c):
    held = [0, 0]
    before = {}
    for r in c.rows:
        n = int(r['player'])
        c.that(r['type'][0] == 'A' or r['posy'] == 0, f"tick {r['tick']}: player {n} at Pos Y {r['posy']}")
        if r['hitpause'] == '1' and n in before and before[n]['hitpause'] == '1':
            held[n] += 1
            b = before[n]
            c.that(abs((r['x'] - b['x']) - (r['side'] - b['side'])) < 1e-3 and r['side'] != b['side'], f"tick {r['tick']}: player {n} goes {r['x'] - b['x']}")
            c.that(r['time'] == b['time'] and r['state'] == b['state'], f"tick {r['tick']}: player {n}'s state goes on")
        before[n] = r
    c.that(held[0] >= 5, f'held for {held[0]} ticks')
    c.that(any(r['player'] == '1' and r['state'] == 5000 for r in c.rows), 'nobody was hit')


def mover_super(c):
    held = 0
    for b, r in zip(c.rows, c.rows[1:]):
        paused = int(r['super']) > 0
        held += paused
        c.that((r['side'] == b['side']) == paused, f"tick {r['tick']}: the platform goes {r['side'] - b['side']}, {r['super']} left of the pause")
        c.that(abs((r['x'] - b['x']) - (r['side'] - b['side'])) < 1e-3 and r['posy'] == 0, f"tick {r['tick']}: he does not go with it")
    c.that(held == 30, f'held {held} ticks, not 30')


SCENES = dict(walk_off=walk_off, walk_down=walk_down, jump=jump, jump_ledge=jump_ledge, jump_up=jump_up, wall=wall, leap=leap, leap_gap=leap_gap, leap_thin=leap_thin, corner=corner, attack_fall=attack_fall, attack_land=attack_land, attack_after=attack_after, attack_ends=attack_ends, attack_next=attack_next, attack_hit=attack_hit, attack_held=attack_held, bound_hit=bound_hit, bound_edge=bound_edge, air_left=air_facing(-1), air_none=air_facing(1), hit_fall=hit_fall, lying_fall=lying_fall, dead=dead, comes_again=comes_again, land_fall=land_fall, next_block=next_block, passed_edge=passed_edge, passed_again=passed_again, just_under=just_under, two_tops=two_tops, mover_under=mover_under, far=far, above=above, above_later=above_later, pit=pit,
              slope=slope, slope_down=slope, through=through, ceiling=ceiling,
              mover_side=mover_side, mover_lift=mover_lift, mover_jump=mover_jump, mover_hit=mover_hit, mover_super=mover_super)


def main():
    folder, names = Path(sys.argv[1]), sys.argv[2:] or list(SCENES)
    bad = 0
    for name in names:
        c = Check(read(folder / f'{name}.trace'))
        c.common(until={'attack_after': 65, 'bound_hit': 4, 'bound_edge': 4}.get(name, math.inf))  # it lifts him after that tick
        SCENES[name](c)
        log = folder / f'{name}.log'  # an engine error does not end a run: a scene may have been played without half of its level
        if log.exists():
            c.wrong[:0] = [line for line in log.read_text(encoding='utf-8', errors='replace').splitlines()
                           if line.startswith('ERROR') and 'still in use at exit' not in line]
        bad += bool(c.wrong)
        print(f"{name}: {len(c.rows)} ticks, " + ('as expected' if not c.wrong else f'{len(c.wrong)} wrong: ' + '; '.join(c.wrong[:3])))
    print(f'{len(names) - bad} of {len(names)} scenes as expected')
    return 1 if bad else 0


if __name__ == '__main__':
    sys.exit(main())
