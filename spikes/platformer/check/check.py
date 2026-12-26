#!/usr/bin/env python3
"""Checks the platformer spike's traces (run.gd) against what README.md expects of each scene.

    python check.py <folder of traces, each named scene.trace> [scene ...]

The numbers come from Bola's own constants, worked out here apart from the runtime: 7 up, gravity 0.25, 2 a tick walking."""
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
        for k in ('x', 'y', 'vx', 'vy', 'ground', 'posy'):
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

    def common(self):
        """What holds in every scene: exactly 0 on the ground, never 0 or more in the air but on the tick it lands"""
        for r in self.rows:
            if r['type'][0] != 'A' and r['state'] not in (40, 52):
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


SCENES = dict(walk_off=walk_off, walk_down=walk_down, jump=jump, jump_ledge=jump_ledge, jump_up=jump_up, wall=wall, pit=pit,
              slope=slope, slope_down=slope, through=through, ceiling=ceiling)


def main():
    folder, names = Path(sys.argv[1]), sys.argv[2:] or list(SCENES)
    bad = 0
    for name in names:
        c = Check(read(folder / f'{name}.trace'))
        c.common()
        SCENES[name](c)
        bad += bool(c.wrong)
        print(f"{name}: {len(c.rows)} ticks, " + ('as expected' if not c.wrong else f'{len(c.wrong)} wrong: ' + '; '.join(c.wrong[:3])))
    print(f'{len(names) - bad} of {len(names)} scenes as expected')
    return 1 if bad else 0


if __name__ == '__main__':
    sys.exit(main())
