#!/usr/bin/env python3
"""Probe 95's expectation (p95-turned.md), written for vibugen before any shot: what IKEMEN GO draws of vgangle's ten cases, worked out from
what is read in its source, and its comparison with shots of stock. Two things were set right after the run (p95-turned.md, Found).

    p95-check.py <assets folder (vibugen -assets)> <trace> <folder of shots> [<a shot's name, its tick for {N}>] [--ours r,g,b line|body]

The name is gold-{N}.png when left out, IKEMEN GO's committed shots. --ours is for what vibugen's views draw (TestTurnedImage): the stage's
colour is that, and the stage has one thing of its own, a line on the ground or a body, which an EnvColor must hide.

A picture's axis is at 640 + 3 * (x + facing * scale x * the element's offset) across, whether H mirrors the element or not, and as much down from
row 600; round that point it is
sized first and then turned, to the left when it faces right and to the right when it faces left. A pixel of the screen shows the pixel of the
picture its middle falls into; along a turned picture's edges IKEMEN GO mixes the two sides. So a pixel of a turned one differs when a channel is
outside what it and its eight neighbours have here, and the same is counted for it drawn otherwise: turned the other way, or before it is sized.
"""
import importlib.util
import os
import sys

import numpy as np
from PIL import Image

spec = importlib.util.spec_from_file_location('predict', os.path.join(os.path.dirname(os.path.abspath(__file__)), 'p32-predict.py'))
P = importlib.util.module_from_spec(spec)
spec.loader.exec_module(P)
NONE, ADD, SUB = 0, 1, 2
FILL = (64, 96, 128)
OF_THE_STAGE = {'body': (slice(0, 720), slice(180, 230)), 'line': (slice(598, 602), slice(160, 1120))} # where vibugen's stages have it
PLAIN = (NONE, 255, 0)
START, TICKS = 150, 20
# by case: the action, AngleDraw's angle and scale, and how it is blended
CASES = [(1200, 30, (1, 1), PLAIN), (1200, 30, (2, .5), PLAIN), (1201, 30, (1, 1), PLAIN), (1200, -100, (.75, -1.5), PLAIN), (1200, 0, (1, 1), (ADD, 128, 128)),
         (1202, 0, (1, 1), PLAIN), (1200, 0, (1, 1), (SUB, 255, 255)), (1200, 0, (1, 1), PLAIN), (1200, 0, (1, 1), PLAIN), (1200, 0, (1, 1), PLAIN)]
# player 1's explods from case 7 on: where, whether in front (ontop), and whether under all that stands on the stage
EXPLODS = [(-30, True, False), (0, False, False), (30, False, True)]


def sprite(assets, group, number, palno):
    anims, sprites, bin_, pals, table, pt = P.load(assets)
    s = sprites[(group, number)]
    w, h = s['size']
    pix = np.frombuffer(bin_, np.uint8, w * h, s['bin_offset']).reshape(h, w)
    row = P.remap_for(palno, sprites, pals, table, pt)[s['palidx']]
    pal = np.array([[c & 255, c >> 8 & 255, c >> 16 & 255, c >> 24 & 255] for c in pals[row]] + [[0, 0, 0, 0]] * 256, float)[:256]
    return pal[pix], s['axis']


def put(img, rgba, axis, at, size, angle, blend, turned_first=False):
    """The picture, its axis at a place of the screen, size times 3 pixels to one of its own, turned to the left by angle degrees"""
    y, x = np.mgrid[0:720, 0:1280]
    dx, dy = x + .5 - at[0], y + .5 - at[1]
    a = np.radians(angle)
    if turned_first:
        dx, dy = dx / size[0], dy / size[1]
    u, v = dx * np.cos(a) - dy * np.sin(a), dx * np.sin(a) + dy * np.cos(a)
    if not turned_first:
        u, v = u / size[0], v / size[1]
    c, r = np.floor(u / 3 + axis[0]).astype(int), np.floor(v / 3 + axis[1]).astype(int)
    there = (c >= 0) & (c < rgba.shape[1]) & (r >= 0) & (r < rgba.shape[0])
    there[:, :160] = there[:, 1120:] = False
    for p in P.passes(*blend):
        img[there], _ = P.blend(img[there], rgba[r[there], c[there], :3], rgba[r[there], c[there], 3], p)
    return there


def differ(shot, img, turned):
    low, high = img, img
    if turned:
        near = np.stack([np.roll(img, (dy, dx), (0, 1)) for dy in (-1, 0, 1) for dx in (-1, 0, 1)])
        low, high = near.min(axis=0), near.max(axis=0)
    return int(((shot < low - 1) | (shot > high + 1)).any(axis=2)[:, 160:1120].sum())


def predict(assets, tick, es, way=1, turned_first=False):
    k = (tick - START) // TICKS
    action, angle, scale, blend = CASES[k]
    img = np.zeros((720, 1280, 3))
    img[:, 160:1120] = FILL
    cover = {8: (200, 100, 50), 9: (50, 100, 200)}.get(k)
    touched = np.zeros((720, 1280), bool)

    def explod(x):
        put(img, *sprite(assets, 1000, 0, 1), (640 + 3 * x, 600 - 300), (1, 1), 0, PLAIN)
    if k >= 7 and not cover:
        explod(EXPLODS[2][0])
    if cover:
        img[:, 160:1120] = cover
    if k != 8:
        for player, x, facing in es:
            sx, sy, off = facing * scale[0], scale[1], (0, 0)
            if action == 1201:
                sx, off = -sx, (20, -30)
            touched |= put(img, *sprite(assets, 200, 0, player), (640 + 3 * (x + abs(sx) * facing * off[0]), 600 + 3 * sy * off[1]), (sx, sy), way * angle * facing, blend, turned_first)
        if k >= 7:
            explod(EXPLODS[1][0])
    if k >= 7:
        explod(EXPLODS[0][0])
    return img, touched


def main():
    global FILL
    args = sys.argv[1:]
    ours = '--ours' in args
    if ours:
        FILL = tuple(int(c) for c in args.pop(args.index('--ours') + 1).split(','))
        at = OF_THE_STAGE[args.pop(args.index('--ours') + 1)]
        args.remove('--ours')
    assets, trace, shots = args[:3]
    name = args[3] if len(args) > 3 else 'gold-{N}.png'
    bad = 0
    for k in range(len(CASES)):
        tick = START + TICKS * k + TICKS // 2
        es = [(int(e[4]), float(e[10]), int(e[19])) for e in P.trace_tick(trace, tick)[1]]
        shot = np.array(Image.open(os.path.join(shots, name.replace('{N}', str(tick)))).convert('RGB')).astype(int)
        counts = []
        for way, turned_first in ((1, False), (-1, False), (1, True)) if CASES[k][1] else ((1, False),):
            img, touched = predict(assets, tick, es, way, turned_first)
            stage = 0
            if ours and k < 8:
                stage = int((shot[at] != FILL).any(axis=2).sum())
                img[at] = shot[at]
            counts.append(differ(shot, img, CASES[k][1]))
        area = int(touched.sum())
        ok = counts[0] == 0 and all(c > area // 10 for c in counts[1:2] + (counts[2:] if CASES[k][2] != (1, 1) else []))
        ok = ok and (not ours or k >= 8 or stage > 500)
        bad += not ok
        print(f"case {k}, tick {tick}: {counts[0]} pixels differ of {area}" + (f"; the other way {counts[1]}, turned first {counts[2]}" if counts[1:] else '') + ('' if ok else ' WRONG'),
              f'the sides {shot[300, 40].tolist()}' if k >= 7 else '')
    print(f'{len(CASES)} cases, {bad} wrong')


main()
