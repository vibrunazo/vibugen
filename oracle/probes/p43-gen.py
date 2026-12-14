#!/usr/bin/env python3
"""Probe 43's replays and its expected facing (oracle/probes/p43-turns.md), written for vibugen.

    python oracle/probes/p43-gen.py <p34.input> <out folder>

Writes, into <out folder>:
  - p43.input: P1 (Bola) crosses P2 (vgcmd) twice by jumping over it, and is turned once in state 52 at the landing's
    end with no key held and once in state 20 with a direction held across the tick of the turn. Between the
    crossings, facing left with P2 in front, it gives QCF_z, QCB_c and FF with probe 34's keys mirrored (left for
    right); after them, the 14 commands of probe 34 whose states no attack and no unported controller holds, each in a
    window of 40 frames, with the keys probe 34 gave it. P2 presses nothing.
  - p43-push.input: P1 walks into P2, the oracle-only run whose boxes overlap.
  - p43-facing.trace: the facing the page expects each player to have at each tick's end, as E lines (the facing in
    the twentieth field) for `oracle -cmdprobe -facing`: P1 right, left from the first turn, right again from the
    second; P2 left throughout.
Every number here is the page's expectation, written before any run; the page says where each comes from. A key on
frame f acts on tick f (probe 34's stored run: a key on frame 2280 puts P1 in state 40 on tick 2280).
"""
import os
import re
import sys

WALK1 = 400          # crossing 1: right held from here, 32 ticks of walking
JUMP1 = 432          # up and right: state 40 on this tick
TURN1 = JUMP1 + 74   # state 52's last tick (animtime 0): commandUpdate turns P1
WINDOW = 40
LEFT_WINDOWS = TURN1 + 4  # three of the windows while P1 faces left with P2 in front, their keys mirrored
LEFT_KEPT = ['QCF_z', 'QCB_c', 'FF']
BACK1 = LEFT_WINDOWS + WINDOW * len(LEFT_KEPT)  # crossing 2: right (back) held 11 ticks, away from P2
BACK_TICKS = 11
WALK2 = BACK1 + BACK_TICKS + 4  # left (forward) for one tick of walking
JUMP2 = WALK2 + 1    # up and left
TURN2 = JUMP2 + 64   # left still held: walking from state 52's control (JUMP2 + 63), turned in state 20 a tick later
LEFT_END = TURN2 + 5  # the last frame left is held
WINDOWS = 760        # the first of the 14 windows
KEPT = ['QCF_z', 'QCF_c', 'QCB_c', 'QCB_z', 'FF', 'BB', 'c', 'z', 'holdfwd', 'holdback', 'holdup', 'holddown',
        'TagShiftBack', 'TagShiftFwd']
MIRROR = str.maketrans('LR', 'RL')
FRAMES = WINDOWS + WINDOW * len(KEPT) + 40
PUSH_FRAMES = 600


def windows(p34):
    """Each kept window's key lines, as offsets from its first frame, from probe 34's input."""
    out, name, first = {}, None, None
    for line in open(p34, encoding='utf-8').read().split('\n'):
        m = re.match(r'# (\w+): ', line)
        if m:
            name, first = m.group(1), None
            continue
        m = re.match(r'(\d+)(?:-(\d+))? (p1 .*)', line)
        if m and (name in KEPT or name in LEFT_KEPT):
            a = int(m.group(1))
            b = int(m.group(2) or a)
            if first is None:
                first = a
            out.setdefault(name, []).append((a - first, b - first, m.group(3)))
    missing = [k for k in KEPT if k not in out]
    if missing:
        sys.exit(f'probe 34 has no window for {missing}')
    return out


def span(a, b, keys):
    return f'{a} {keys}' if a == b else f'{a}-{b} {keys}'


def main():
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    p34, out = sys.argv[1], sys.argv[2]
    wins = windows(p34)
    lines = ['# Probe 43 (p43-turns.md): two crossings of P2 by a jump, a turn in state 52 and a turn in state 20 with',
             '# a direction held across it, then 14 of probe 34\'s commands. Written by p43-gen.py.',
             'seed 12345', 'pmtime 0', f'frames {FRAMES}',
             '# crossing 1: walk right 32 ticks, jump forward; no key from the jump\'s second tick',
             span(WALK1, JUMP1 - 1, 'p1 R'), span(JUMP1, JUMP1, 'p1 UR'),
             f'# the first turn, by commandUpdate in state 52 at animtime 0, on tick {TURN1}: no key held']
    for i, name in enumerate(LEFT_KEPT):
        base = LEFT_WINDOWS + WINDOW * i
        lines.append(f'# {name}, facing left: its keys mirrored')
        lines += [span(base + a, base + b, keys.translate(MIRROR)) for a, b, keys in wins[name]]
    lines += ['# crossing 2: walk right (back) 11 ticks, then left (forward) one tick, jump forward, left held through',
              '# the landing and the turn',
              span(BACK1, BACK1 + BACK_TICKS - 1, 'p1 R'), span(WALK2, WALK2, 'p1 L'), span(JUMP2, JUMP2, 'p1 UL'),
              span(JUMP2 + 1, LEFT_END, 'p1 L')]
    for i, name in enumerate(KEPT):
        base = WINDOWS + WINDOW * i
        lines.append(f'# {name}')
        lines += [span(base + a, base + b, keys) for a, b, keys in wins[name]]
    with open(os.path.join(out, 'p43.input'), 'w', encoding='utf-8', newline='\n') as f:
        f.write('\n'.join(lines) + '\n')
    push = ['# Probe 43, the oracle-only run (p43-turns.md): P1 walks right into P2, whose boxes overlap. Written by '
            'p43-gen.py.', 'seed 12345', 'pmtime 0', f'frames {PUSH_FRAMES}', span(WALK1, WALK1 + 99, 'p1 R')]
    with open(os.path.join(out, 'p43-push.input'), 'w', encoding='utf-8', newline='\n') as f:
        f.write('\n'.join(push) + '\n')
    with open(os.path.join(out, 'p43-facing.trace'), 'w', encoding='utf-8', newline='\n') as f:
        f.write('# probe 43\'s expected facing at each tick\'s end (p43-gen.py), not a run\n')
        for t in range(FRAMES - 2):
            p1 = -1 if TURN1 <= t < TURN2 else 1
            for slot, facing in ((0, p1), (1, -1)):
                f.write(f'E {t} {slot} 0 0 0 0 0 S I 0 0 0 0 0 0 0 0 0 {facing}\n')


if __name__ == '__main__':
    main()
