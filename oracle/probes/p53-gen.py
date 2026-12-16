#!/usr/bin/env python3
"""Probe 53's replays, its expected facing and its check that no input lets Bola's throw in
(oracle/probes/p53-movement.md), written for vibugen.

    python oracle/probes/p53-gen.py <out folder>

Writes, into <out folder>:
  - p53a.input: the long movement run, Bola against Bola. A crossover by a forward jump that lands past P2 (pushes in
    the air and on landing), both walking back on the same ticks (opposite keys) from close to the two screen edges,
    each player walking back into its screen edge while the other follows, until the camera reaches its bound on each
    side, a run, a hop back by each, a neutral and a back jump on the same tick, a crouch by both.
  - p53b.input: the time-over run: both walk back, then nothing until the round's fade-out.
  - p53a-facing.trace, p53b-facing.trace: the facing the page expects each player to have at each tick's end, as E
    lines, for `oracle -cmdprobe -facing`. Not runs.

Every tick number here is the page's expectation, written before any run. Before writing anything, the generator
runs a model of both players' x on every tick of each input and fails if a player holds forward on the ground with
control while the two bodies are within THROW_MARGIN pixels: Bola's state -1 throw (bola.cmd 1044-1056) needs
holdfwd, standing, control, P2 standing or crouching, p2bodydist x within [-5, 5] and p2dist y = 0, and its move type
A halts the world. The model: walking at 2.0 forward and -1.8 back, set each tick (state 20); the run at 4.1; the
jump's prejump decay, its x speed (2.5 forward, -2.55 back, 0 neutral) for its 56 air ticks, and the landing's slide
(x 0.9 a tick for 3 ticks); the hop back at -4.0 for its air ticks; stand friction 0.9 and the common states' stop
under 2.0; each move clamped to the camera of the tick before +-145 (screenleft and screenright 15 on a 320 screen;
Bola's edge widths are 0); the camera by p45-cam-check.py's camera_x. It leaves out push, which only moves the two
apart, so the distance it gives is a lower bound wherever a push could act.
"""
import importlib.util
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
spec = importlib.util.spec_from_file_location('camcheck', os.path.join(HERE, 'p45-cam-check.py'))
camcheck = importlib.util.module_from_spec(spec)
spec.loader.exec_module(camcheck)

SEED = 4147          # draws 3 to 14 all give state 191 from Bola's state 190 (the page, "The seed")
CTRL = 312           # both players get control (state 0, the round's fight call), as in probes 43 and 46
THROW_MARGIN = 15    # the model's least body distance on a tick a player holds forward on the ground with control
BODY = 60            # Bola's ground widths, 30 in front and 30 behind: centres 60 apart is body distance 0

# Run a. P1 starts at -70 facing right, P2 at 70 facing left.
WALK = (330, 347)    # P1 walks right 18 ticks: x -34 on tick 347
JUMP = 348           # up and right: state 40 on 348 to 350 (x -32.2, -30.58, -29.122), state 50 from 351
CROSS = JUMP + 3 + 39    # tick 390: P1's x 70.878 passes P2's 70
TURN_P2 = CROSS + 1      # P2 turns at the start of tick 391 (commandUpdate, from tick 390's positions)
LAND = JUMP + 3 + 56     # tick 407: state 52
TURN_P1 = LAND + 15      # tick 422: state 52's animtime 0, the turn, state 0
APART1 = (440, 579)      # both walk back: P1 (facing left) R, P2 (facing right) L
LEFT_LIMIT = (600, 729)  # both hold L: P2 walks back into the left edge, P1 follows
APART2 = (750, 889)
RIGHT_LIMIT = (910, 1039)  # both hold R: P1 walks back into the right edge, P2 follows
APART3 = (1060, 1199)
RUN = 1220               # P1's FF, facing left: L on 1220, L held from 1222 to 1251 (state 100 from 1222)
RUN_END = 1251
HOP_P2 = 1280            # P2's BB, facing right: L on 1280 and 1282 (state 105 from 1282)
HOP_P1 = 1320            # P1's BB, facing left: R on 1320 and 1322
JUMPS = 1380             # P1 up (neutral), P2 up-left (back, facing right), the same tick
CROUCH = (1460, 1499)    # both hold down
FRAMES_A = 1540

# Run b: both walk back, then nothing; the round time is 2 counts (120 ticks) and P2 starts at life 500
APART_B = (330, 389)
FRAMES_B = 800


def span(a, b, keys):
    return f'{a} {keys}' if a == b else f'{a}-{b} {keys}'


def run_a():
    """The input lines of run a, and each player's keys by tick."""
    lines = ['# Probe 53, run a (p53-movement.md): Bola against Bola, movement only. Written by p53-gen.py.',
             f'seed {SEED}', 'pmtime 0', f'frames {FRAMES_A}',
             '# the crossover: P1 walks 18 ticks and jumps forward; no key held until both have landed and turned',
             span(*WALK, 'p1 R'), span(JUMP, JUMP, 'p1 UR'),
             '# both walk back on the same ticks, from close: P1 faces left (back R), P2 faces right (back L)',
             span(*APART1, 'p1 R'), span(*APART1, 'p2 L'),
             '# the left edge and the camera\'s left bound: P2 walks back (L), P1 follows (L, forward)',
             span(*LEFT_LIMIT, 'p1 L'), span(*LEFT_LIMIT, 'p2 L'),
             '# both back again', span(*APART2, 'p1 R'), span(*APART2, 'p2 L'),
             '# the right edge and the camera\'s right bound: P1 walks back (R), P2 follows (R, forward)',
             span(*RIGHT_LIMIT, 'p1 R'), span(*RIGHT_LIMIT, 'p2 R'),
             '# both back again', span(*APART3, 'p1 R'), span(*APART3, 'p2 L'),
             '# P1 runs (FF facing left: L, L, then L held)', span(RUN, RUN, 'p1 L'), span(RUN + 2, RUN_END, 'p1 L'),
             '# P2 hops back (BB facing right: L, L)', span(HOP_P2, HOP_P2, 'p2 L'), span(HOP_P2 + 2, HOP_P2 + 2, 'p2 L'),
             '# P1 hops back (BB facing left: R, R)', span(HOP_P1, HOP_P1, 'p1 R'), span(HOP_P1 + 2, HOP_P1 + 2, 'p1 R'),
             '# a neutral jump by P1 and a back jump by P2 on the same tick', span(JUMPS, JUMPS, 'p1 U'),
             span(JUMPS, JUMPS, 'p2 UL'),
             '# both crouch', span(*CROUCH, 'p1 D'), span(*CROUCH, 'p2 D')]
    return lines


def run_b():
    return ['# Probe 53, run b (p53-movement.md): Bola against Bola, the round ends by time over; flags -time 2 and',
            '# -p2.life 500. Written by p53-gen.py.',
            f'seed {SEED}', 'pmtime 0', f'frames {FRAMES_B}',
            '# both walk back on the same ticks: P1 L, P2 R', span(*APART_B, 'p1 L'), span(*APART_B, 'p2 R')]


def keys_by_tick(lines, frames):
    """{player: [set of keys]} from an input's key lines."""
    out = {1: [set() for _ in range(frames)], 2: [set() for _ in range(frames)]}
    for line in lines:
        if line.startswith('#') or not line[:1].isdigit():
            continue
        rng, who, keys = line.split()
        a, _, b = rng.partition('-')
        for t in range(int(a), int(b or a) + 1):
            out[int(who[1])][t] |= set(keys)
    return out


def facing_a(t):
    return (1 if t < TURN_P1 else -1), (-1 if t < TURN_P2 else 1)


def facing_b(t):
    return 1, -1


def model(keys, frames, facing, hops, runs):
    """Both players' x on every tick (the docstring's model); fails on a tick the throw could fire."""
    f = camcheck.f
    x = [f(-70), f(70)]
    v = [0.0, 0.0]
    cam = f(0)
    phase = [None, None]  # (kind, ticks left, x speed) while not in control
    failures, least = [], None
    for t in range(frames):
        if t < CTRL:
            continue
        fac = facing(t)
        for p in (0, 1):
            k = keys[p + 1][t]
            fwd = 'R' if fac[p] > 0 else 'L'
            back = 'L' if fac[p] > 0 else 'R'
            ph = phase[p]
            if ph is None:
                if t in hops[p]:
                    phase[p] = ('hop', 31 + 7, -4.0 * fac[p])
                elif 'U' in k:
                    sx = 2.5 if fwd in k else -2.55 if back in k else 0.0
                    phase[p] = ('jump', 3 + 56 + 15, sx * fac[p])
                elif 'D' in k:
                    v[p] = v[p] * 0.75 * 0.9
                elif fwd in k and t in runs[p]:
                    v[p] = 4.1 * fac[p]
                elif fwd in k:
                    v[p] = 2.0 * fac[p]
                elif back in k:
                    v[p] = -1.8 * fac[p]
                else:
                    v[p] = v[p] * 0.9
                    if abs(v[p]) < 2.0:
                        v[p] = 0.0
                if phase[p] is None and fwd in k and 'U' not in k and 'D' not in k:
                    body = abs(float(x[1]) - float(x[0])) - BODY
                    least = body if least is None else min(least, body)
                    if body < THROW_MARGIN:
                        failures.append((t, p + 1, body))
            ph = phase[p]
            if ph is not None:
                kind, left, sx = ph
                if kind == 'jump':
                    done = 3 + 56 + 15 - left
                    if done < 3:
                        v[p] = v[p] * 0.9
                    elif done < 3 + 56:
                        v[p] = sx
                    else:
                        v[p] = v[p] * 0.9 if done < 3 + 56 + 3 else 0.0
                else:
                    v[p] = sx if left > 7 else 0.0
                phase[p] = None if left <= 1 else (kind, left - 1, sx)
        for p in (0, 1):
            x[p] = f(max(min(float(x[p]) + v[p], float(cam) + 145), float(cam) - 145))
        lo, hi = (0, 1) if x[0] <= x[1] else (1, 0)
        cam = camcheck.camera_x(cam, x[lo], x[hi], v[lo], v[hi])
    return failures, least


def write_facing(path, frames, facing, title):
    with open(path, 'w', encoding='utf-8', newline='\n') as fh:
        fh.write(f'# probe 53 {title}: the expected facing at each tick\'s end (p53-gen.py), not a run\n')
        for t in range(frames - 2):
            for slot, fc in enumerate(facing(t)):
                fh.write(f'E {t} {slot} 0 0 0 0 0 S I 0 0 0 0 0 0 0 0 0 {fc}\n')


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    out = sys.argv[1]
    a, b = run_a(), run_b()
    ka, kb = keys_by_tick(a, FRAMES_A), keys_by_tick(b, FRAMES_B)
    runs_a = [set(range(RUN + 2, RUN_END + 1)), set()]
    hops_a = [{HOP_P1 + 2}, {HOP_P2 + 2}]
    bad = False
    for name, keys, frames, facing, hops, runs in (('a', ka, FRAMES_A, facing_a, hops_a, runs_a),
                                                   ('b', kb, FRAMES_B, facing_b, [set(), set()], [set(), set()])):
        failures, least = model(keys, frames, facing, hops, runs)
        print(f'run {name}: least body distance on a tick forward is held with control: {least}')
        for t, p, body in failures[:10]:
            print(f'  tick {t}: P{p} holds forward with the bodies {body:.2f} apart (under {THROW_MARGIN})')
        bad = bad or bool(failures)
    if bad:
        sys.exit('the throw could fire: no file written')
    for name, lines in (('p53a.input', a), ('p53b.input', b)):
        with open(os.path.join(out, name), 'w', encoding='utf-8', newline='\n') as fh:
            fh.write('\n'.join(lines) + '\n')
    write_facing(os.path.join(out, 'p53a-facing.trace'), FRAMES_A, facing_a, 'run a')
    write_facing(os.path.join(out, 'p53b-facing.trace'), FRAMES_B, facing_b, 'run b')


if __name__ == '__main__':
    main()
