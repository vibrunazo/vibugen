#!/usr/bin/env python3
"""Probe 34's check (oracle/probes/p34-bola-commands.md), written for vibugen.

    python oracle/probes/p34-check.py <p34.trace> <p34.cmds> <the trace of the same run without the overlay>

Requires:
  - the run with the command overlay (VG_CMDS) to write the same T, E and V lines as the run without it;
  - on every tick of the overlay's C lines, P1's bit for each name in p34-names.txt to equal p34-expected-facing.txt
    (IKEMEN GO's own matcher, oracle -cmdprobe -all, with each tick's facing from the run's E lines), and P2's to be 0
    (it presses nothing, and its commands are vgcmd's);
  - the tracer's own cmds field (holdfwd, holdback, a, x, y through the same command()) to agree with the overlay's
    bits for those names;
  - P1 never in a hit pause or a pause, which the prediction does not model.
It also reports where the prediction made before the run (p34-expected.txt, P1 facing right throughout) differs from
the overlay, and requires each such tick to fall where P1 faced left, or within 40 ticks after (a command's time and
buffer are shorter).
Prints what it compared and exits 1 on any difference.
"""
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))


def lines(path):
    return [l.rstrip('\n') for l in open(path, encoding='utf-8') if not l.startswith('#')]


def expected(name):
    """By player and name, the set of ticks on which the command reads 1."""
    out = {}
    for l in open(os.path.join(HERE, name), encoding='utf-8'):
        m = re.match(r'p(\d) command "(.*)":(.*)', l)
        if not m:
            continue
        ticks = set()
        for r in m.group(3).split():
            if r == 'never':
                continue
            a, _, b = r.partition('-')
            ticks.update(range(int(a), int(b or a) + 1))
        out[(int(m.group(1)), m.group(2))] = ticks
    return out


def main():
    trace, cmds, plain = sys.argv[1], sys.argv[2], sys.argv[3]
    bad = []
    a, b = lines(trace), lines(plain)
    if a != b:
        n = next((i for i, (x, y) in enumerate(zip(a, b)) if x != y), min(len(a), len(b)))
        bad.append(f'the trace with the overlay differs from the one without it: {len(a)} and {len(b)} lines, the first '
                   f'difference at line {n + 1}')
    print(f'T, E and V lines: {len(a)} with the overlay, {len(b)} without; equal: {a == b}')
    names = [n.strip() for n in open(os.path.join(HERE, 'p34-names.txt'), encoding='utf-8') if n.strip()]
    exp, before = expected('p34-expected-facing.txt'), expected('p34-expected.txt')
    e_lines = {}
    for l in a:
        f = l.split(' ')
        if f[0] == 'E' and f[5] == '0':  # a player, not a helper
            e_lines[(int(f[1]), int(f[4]))] = f
    compared, differ, odd, prerun, left = 0, {}, [], {}, set()
    five = ['holdfwd', 'holdback', 'a', 'x', 'y']
    for l in lines(cmds):
        f = l.split(' ')
        tick, player, bits = int(f[1]), int(f[2]), f[3]
        if len(bits) != len(names):
            bad.append(f'tick {tick} player {player}: {len(bits)} bits for {len(names)} names')
            continue
        e = e_lines.get((tick, player))
        if e is not None and player == 1 and (e[20] != '0' or e[21] != '0'):
            odd.append(f'tick {tick}: hitpause {e[20]}, pausetime {e[21]}')
        if e is not None and player == 1 and e[19] != '1':
            left.add(tick)
        for i, n in enumerate(names):
            want = '1' if player == 1 and tick in exp.get((1, n), set()) else '0'
            compared += 1
            if bits[i] != want:
                differ.setdefault((player, n), []).append(tick)
            if bits[i] != ('1' if player == 1 and tick in before.get((1, n), set()) else '0'):
                prerun.setdefault(n, []).append(tick)
        if e is not None:
            for k, n in enumerate(five):
                if n in names and e[24][k] != bits[names.index(n)]:
                    bad.append(f'tick {tick} player {player}: the tracer reads {n} {e[24][k]}, the overlay '
                               f'{bits[names.index(n)]}')
    print(f'{compared} command states compared, {len(names)} names on each player and tick; {len(differ)} names differ')
    for (p, n), ts in sorted(differ.items())[:20]:
        bad.append(f'p{p} {n!r}: {len(ts)} ticks differ, from tick {ts[0]}')
    if odd:
        bad.append(f'{len(odd)} ticks the prediction does not model, the first: {odd[0]}')
    near = {t + k for t in left for k in range(41)}
    away = sorted({t for ts in prerun.values() for t in ts if t not in near})
    print(f'the prediction made before the run (P1 facing right throughout): {len(prerun)} names differ from the '
          f'overlay, on {len({t for ts in prerun.values() for t in ts})} ticks; P1 faced left on {len(left)} ticks; '
          f'differing ticks not in or within 40 after those: {len(away)}')
    if away:
        bad.append(f'the prediction made before the run differs away from a turn, from tick {away[0]}')
    for x in bad:
        print('DIFFERS: ' + x)
    sys.exit(1 if bad else 0)


main()
