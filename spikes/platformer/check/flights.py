#!/usr/bin/env python3
"""The two rules for the ground's height, held against each other and against the flat twin (README.md, "The two rules").

    python flights.py expect             the model: each flight's landing and each rule's wrong answers, and flights.json for flights.gd
    python flights.py check <folder>     the traces of flights.gd (below, held, twin, control .trace) against the model and the twin

The model knows the level's surfaces and the rules' words, not the runtime. One tick: the place moves by the speed, then the speed grows."""
import json
import sys
from collections import defaultdict
from pathlib import Path

from check import GRID, LOWER, PLATFORM, UPPER, read

BOTTOM, WIDTH, EDGE = 300.0, 10.0, 25.0 # the level's bottom, his half width, how far below the ground state 5050 lands (Bola's constant)
THRESHOLDS = (-60, -40, -30, -20, -10, 10, 25)
SURFACES = [ # x from, x to, height at each end
    (-1300 / 3, -300, PLATFORM, PLATFORM), (-300, -400 / 3, PLATFORM, 0), (-400 / 3, 500, 0, 0), (100, 700 / 3, LOWER, LOWER),
    (700 / 3, 1000 / 3, UPPER, UPPER), (1150 / 3, 1400 / 3, PLATFORM, PLATFORM), (1720 / 3, 2500 / 3, -20, -20)]
WALLS = [(100, LOWER, 1), (700 / 3, UPPER, 1)] # x, its top, the side one comes from: the ledges' left sides
# name: x, y, speed along and up for a jump (gravity 0.25), and for a hit fall (0.35); None: not flown that way
PLACES = {
    'off_upper': (334, UPPER, (1.8, 0), (1.8, 0)), 'off_upper_left': (232.5, UPPER, (-1.8, 0), (-1.8, 0)), 'off_lower': (99, LOWER, (-1.8, 0), (-1.8, 0)),
    'same_floor': (0, 0, (0, -7), (0, -7.5)), 'same_ledge': (170, LOWER, (0, -7), (0, -7.5)), 'up_to_lower': (60, 0, (2.5, -7), (2.5, -7.5)),
    'lower_down': (130, LOWER, (-2.5, -7), (-2.5, -7.5)), 'over_platform': (320, UPPER, (2.4, -7), (2.4, -7.5)),
    'onto_platform': (425, 0, (0, -7), (0, -7.5)), 'past_platform': (387, 0, (1.75, -7), (1.75, -7.5)),
    'down_slope': (-310, PLATFORM, (2.5, -7), (2.5, -7.5)), 'up_slope': (-100, 0, (-2.5, -7), (-2.5, -7.5)), 'platforms_edge': (400, PLATFORM, None, (2.1, -5))}


def heights(x):
    """Every surface at x, the highest first (y grows downward)"""
    return sorted(a + (b - a) * (x - l) / (r - l) for l, r, a, b in SURFACES if l <= x < r)


def snap(y):
    return round(y / GRID) * GRID


def below(x, y):
    return next((h for h in heights(x) if h >= y - 0.01), BOTTOM)


def fly(place, kind):
    """The flight's ticks as (x, y, speed after, height by each rule, the surface passed or None), and where it lands"""
    x, y, jump, hit = PLACES[place]
    vx, vy = jump if kind == 'jump' else hit
    gravity, past = (0.25, 0.0) if kind == 'jump' else (0.35, EDGE)
    y = snap(y)
    held, passed, ticks = y, None, []
    while True:
        to_x, to_y = x + vx, y + vy
        for wall, top, side in WALLS:
            if vx > 0 and x < wall and to_x + WIDTH > wall and y - 0.1 > top:
                to_x = max(x, wall - WIDTH)
        crossed = [h for h in heights(to_x) if h < to_y and h >= y - (0.01 if place not in ('down_slope', 'up_slope') else abs(vx))]
        if passed is not None: # still over the one it passed, or past its edge
            near = [h for h in heights(to_x) if abs(h - passed) <= abs(vx) + 1]
            passed = near[0] if near else None
        elif crossed and vy > 0:
            passed = crossed[0]
        shown = vy + (gravity if kind == 'jump' else 0) # a trace's speed: state 5050 adds its own at the start of a tick
        x, y, vy = to_x, to_y, vy + gravity
        low = below(x, y)
        if passed is not None:
            held = low = passed
        elif y >= held:
            held = low
        ticks.append((x, y, shown, snap(low), snap(held), passed))
        if vy > 0 and y - snap(low) >= past:
            return ticks, snap(low)
        if y > BOTTOM:
            return ticks, None


def wrong_answers(rows, lands):
    """Falling ticks on which a Pos Y against a threshold answers otherwise than over the floor he lands on: rows of (y, speed, ground)"""
    return sum((y - ground >= t) != (y - lands >= t) for y, vy, ground in rows if vy > 0 for t in THRESHOLDS)


def flights():
    for place, (x, y, jump, hit) in PLACES.items():
        for kind, v in (('jump', jump), ('fall', hit), ('recover', hit)):
            if v is not None:
                yield f'{place}.{kind}', place, kind, v


def expect():
    out, total = [], defaultdict(int)
    for name, place, kind, v in flights():
        ticks, lands = fly(place, 'jump' if kind == 'jump' else 'hit')
        press = next((i + 2 for i, t in enumerate(ticks) if t[2] > 0 and -14 <= t[1] - lands), 0) if kind == 'recover' else 0
        out.append(dict(name=name, x=PLACES[place][0], y=snap(PLACES[place][1]), vx=v[0], vy=v[1], state=50 if kind == 'jump' else 5050, lands=lands,
                        moves=len(ticks), press=press))
        if kind != 'recover':
            n = [wrong_answers([(t[1], t[2], t[3 + r]) for t in ticks], lands) for r in (0, 1)]
            total['below'] += n[0]
            total['held'] += n[1]
            print(f'{name:22} lands on {lands:9.3f} after {len(ticks)} moves; wrong answers: below {n[0]}, held {n[1]}')
    print(f"wrong answers in all: below {total['below']}, held {total['held']}")
    Path(__file__).with_name('flights.json').write_text(json.dumps(out, indent='\t') + '\n', newline='\n')


def split(path):
    """A trace of flights.gd: each flight's lines under its name"""
    parts, name = {}, None
    for line in Path(path).read_text().splitlines():
        if line.startswith('flight '):
            name = line.split()[1]
            parts[name] = []
        else:
            parts[name].append(line)
    out = {}
    for name, lines in parts.items():
        tmp = Path(path).with_suffix('.part')
        tmp.write_text('\n'.join(lines))
        out[name] = read(tmp)
        tmp.unlink()
    return out


def check(folder):
    all_flights = {f['name']: f for f in json.loads(Path(__file__).with_name('flights.json').read_text())}
    traces = {m: split(Path(folder) / f'{m}.trace') for m in ('below', 'held', 'twin', 'control') if (Path(folder) / f'{m}.trace').exists()}
    failed = 0
    for mode in [m for m in traces if m != 'twin']:
        cases, counts, off_model, jumps, predicted = defaultdict(list), [0, 0], 0, 0, 0
        for name, _, kind, _ in flights():
            f, rows, twin = all_flights[name], traces[mode][name], traces['twin'][name]
            model, lands = fly(name.split('.')[0], 'jump' if kind == 'jump' else 'hit')
            air = [r for r in rows if r['state'] == f['state']]
            # hard case 1: at or below the ground in the air only under a surface that is there and that he was above before
            for i, r in enumerate(rows):
                if r['type'][0] == 'A' and r['posy'] >= 0 and r['vy'] > 0 and i < len(model):
                    if model[i][5] is None or abs(model[i][5] - r['ground']) > GRID:
                        cases[1].append(f"{name} tick {r['tick']}")
            # hard case 2: the twin's state on every tick from the highest point on
            top = next(i for i, r in enumerate(twin) if r['vy'] > 0)
            for i in range(top, min(len(twin), len(model) + 6)):
                if i >= len(rows) or rows[i]['state'] != twin[i]['state']:
                    cases[2].append(f"{name} tick {i + 1}: {rows[i]['state'] if i < len(rows) else 'none'}, the twin {twin[i]['state']}")
                    break
            # hard case 3: exactly 0 wherever he stands
            cases[3] += [f"{name} tick {r['tick']}" for r in rows if r['type'][0] in 'SC' and r['posy'] != 0]
            if kind != 'recover' and mode != 'control':
                air = air[:len(model)]
                counts[0] += wrong_answers([(r['y'], r['vy'], r['ground']) for r in air], lands)
                predicted += wrong_answers([(m[1], m[2], m[3 if mode == 'below' else 4]) for m in model], lands)
                start = f['y']
                counts[1] += sum((r['posy'] >= t) != (r['y'] - start >= t) for r in air if r['vy'] <= 0 for t in THRESHOLDS)
                jumps += sum(a['ground'] != b['ground'] for a, b in zip(air, air[1:]))
                column = 3 if mode == 'below' else 4
                off_model += sum(abs(r['ground'] - m[column]) > 2 * GRID or abs(r['y'] - m[1]) > 0.01 for r, m in zip(air, model))
        print(f'{mode}: ' + '; '.join(f'hard case {c}: {len(cases[c])} broken' + (f' ({cases[c][0]})' if cases[c] else '') for c in (1, 2, 3)))
        if mode != 'control':
            print(f'  wrong answers while falling {counts[0]} (the model {predicted}), while rising {counts[1]}; the ground changes in the air {jumps} times; ticks off the model {off_model}')
            failed += bool(any(cases.values()) or off_model > 0)
        else:
            failed += not any('.fall' in c for c in cases[2]) # the control must fail there
    return failed


if __name__ == '__main__':
    sys.exit(check(sys.argv[2]) if sys.argv[1] == 'check' else expect())
