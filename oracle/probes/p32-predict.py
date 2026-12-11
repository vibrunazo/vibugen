#!/usr/bin/env python3
"""Probe 32's prediction (p32-golden.md), written for vibugen: the fight area (columns 160 to 1119) IKEMEN GO draws
on a traced tick, computed from what is read in its source, before any shot is taken.

    p32-predict.py <assets folder (vibugen -assets)> <trace> <ticks, comma-separated> <out folder> [--fill r,g,b]

--fill is the stage's bgclearcolor (vggold's stage's, 64,96,128, when left out).

For each tick N it writes <out>/predict-N.png (960x720, RGB), <out>/regions-N.png (0 the fill, 1 a pixel only
opaque draws touched, 2 a pixel a blended draw touched) and <out>/draws-N.json, the draws in order as the Godot side
draws them (harness/golden.gd: each sprite, its top-left on the screen, its flips, its palette row and its frame's
transparency), and prints, by blend mode, the pixels each mode's passes
wrote and how many of those had a channel clamped at 0 or 255.

What it takes from IKEMEN GO v1.0.0 [read]:
- placement (anim.go Animation.Draw 916-1006, render.go initRenderSpriteQuad 637-663, renderSpriteQuad 535-537; probe
  31's measured scale and origin): a frame's axis point is at 640 + 3 * (x + facing * H * xoffset) across and
  600 + 3 * (y + V * yoffset) down, x and y the entity's position less the camera's; a sprite pixel is a 3x3 block;
  unflipped (facing * H > 0) column c covers 640... + 3 * (c - axis x) onward, flipped it covers + 3 * (axis x - c - 1)
  onward, so a flip mirrors the sprite about its axis point; rows the same with V;
- the palette: a sprite draws the row its own palette is remapped to as the round starts: palette 1,1 to 1,palno
  (resetRound, system.go 2528, for SFF v1; state 5900's RemapPal 1,1 to 1,palno, for both), with an SFF v2
  palette's duplicates, and for SFF v1 the palettes of sprites 0,0 and 9000,0 as well (Char.remapPal, char.go
  9377-9467); P1 has palette 1, P2 palette 2 (oracle/run.sh); entry 0's alpha is as the decode gives it;
- blending (anim.go alphaToBlend 831-871, render.go renderWithBlending 770-939, sprite.frag.glsl 65-131, with PalFX
  neutral): an AIR frame's transparency gives a mode and source and destination alphas out of 255 (src + dst = 256
  becomes dst = 255 - src), then one or two passes, each a GL blend of the shader's colour (the palette's RGB, its
  alpha times the pass's alpha) onto the 8-bit framebuffer, rounded to the nearest 1/255 after each pass;
- draw order: P1, then P2 (the fixture gives P2 the higher sprite priority in state 1100).
"""
import json, os, sys
import numpy as np
from PIL import Image

FILL = (64, 96, 128)  # vggold's stage; --fill gives another stage's
TT_NONE, TT_ADD, TT_SUB = 0, 1, 2


def load(assets):
    anims = {a['no']: a for a in json.load(open(os.path.join(assets, 'animations.json')))}
    sprites = {(s['group'], s['number']): s for s in json.load(open(os.path.join(assets, 'sprites.json')))}
    bin_ = open(os.path.join(assets, 'sprites.bin'), 'rb').read()
    pals = json.load(open(os.path.join(assets, 'palettes.json')))
    pt = json.load(open(os.path.join(assets, 'palette_table.json')))
    table = {(g, n): r for g, n, r in pt['table']}
    return anims, sprites, bin_, pals, table, pt


def remap_for(palno, sprites, pals, table, pt):
    """Each palette's row as the round starts for a player given palno (Char.remapPal from 1,1 to 1,palno)."""
    remap = list(range(len(pals)))
    si, di = table.get((1, 1)), table.get((1, palno))
    if si is None or di is None:
        return remap
    remap[si] = di
    for dup in (pt.get('duplicates') or {}).get(str(si), []):
        remap[dup] = di
    if pt['sff_version'] == 1:
        for key in ((0, 0), (9000, 0)):
            if key in sprites:
                remap[sprites[key]['palidx']] = di
    return remap


def trace_tick(path, tick):
    t, es = None, []
    for l in open(path):
        f = l.split()
        if not f or int(f[1]) != tick if f[0] in ('T', 'E') else True:
            continue
        if f[0] == 'T':
            t = f
        elif f[0] == 'E':
            es.append(f)
    return t, es


def passes(trans, sa, da):
    """renderWithBlending for an indexed sprite (source factor SrcAlpha), PalFX neutral: [(equation, src factor,
    dst factor, alpha)]."""
    if trans == TT_NONE:
        sa, da = 255, 0  # alphaToBlend's TT_default fallback is TT_none 255/0; a frame's none is 255/0 too
    if sa + da == 256:
        da = 255 - sa
    sa, da = min(max(sa, 0), 255), min(max(da, 0), 255)
    src, dst = sa / 255.0, da / 255.0
    if trans == TT_NONE:
        dst = 0.0
    if trans == TT_SUB:
        if src == 0 and dst == 1:
            return []
        if src == 1 and dst == 1:
            return [('revsub', 'srcalpha', 'one', 1.0)]
        out = []
        if dst < 1:
            out.append(('add', 'zero', 'oneminussrcalpha', 1 - dst))
        if src > 0:
            out.append(('revsub', 'srcalpha', 'one', src))
        return out
    if src == 0 and dst == 1:
        return []
    if src == 1 and dst == 0:
        return [('add', 'srcalpha', 'oneminussrcalpha', 1.0)]
    if src == 1 and dst == 1:
        return [('add', 'srcalpha', 'one', 1.0)]
    out = []
    if dst < 1:
        out.append(('add', 'zero', 'oneminussrcalpha', 1 - dst))
    if src > 0:
        out.append(('add', 'srcalpha', 'one', src))
    return out


def mode_name(trans, sa, da):
    return {TT_NONE: 'none', TT_SUB: 'sub'}.get(trans, 'add' if (sa, da) == (255, 255) else f'add {sa}/{da}')


def blend(dst, rgb, a, p):
    """One pass on the 8-bit dst (float 0..255 arrays): the GL blend, clamped, rounded to the nearest 1/255. Gives
    the new dst and whether a channel was clamped."""
    eq, sf, df, alpha = p
    s, d = rgb / 255.0, dst / 255.0
    sa = (a / 255.0 * alpha)[..., None]
    fs = {'srcalpha': sa, 'one': 1.0, 'zero': 0.0}[sf]
    fd = {'oneminussrcalpha': 1 - sa, 'one': 1.0}[df]
    r = s * fs + d * fd if eq == 'add' else d * fd - s * fs
    clamped = ((r < 0) | (r > 1)).any(axis=-1)
    return np.floor(np.clip(r, 0, 1) * 255 + 0.5), clamped


def predict(assets, trace, tick, fill=FILL):
    anims, sprites, bin_, pals, table, pt = load(assets)
    t, es = trace_tick(trace, tick)
    camx, camy = float(t[6]), float(t[7])
    img = np.zeros((720, 1280, 3))
    img[:, 160:1120] = fill
    regions = np.zeros((720, 1280), np.uint8)
    stats, draws = {}, []
    for e in sorted(es, key=lambda e: int(e[4])):  # P1, then P2
        pn, x, y, anim, elem, facing = int(e[4]), float(e[10]), float(e[11]), int(e[14]), int(e[15]), int(e[19])
        fr = anims[anim]['frames'][elem - 1]
        spr = sprites[(fr['Group'], fr['Number'])]
        w, h = spr['size']
        axx, axy = spr['axis']
        pix = np.frombuffer(bin_, np.uint8, w * h, spr['bin_offset']).reshape(h, w)
        row = remap_for(pn, sprites, pals, table, pt)[spr['palidx']]
        pal = np.array([[c & 255, c >> 8 & 255, c >> 16 & 255, c >> 24 & 255] for c in pals[row]] +
                       [[0, 0, 0, 0]] * 256, float)[:256]
        xs, ys = facing * fr['Hscale'], fr['Vscale']
        ax = 640 + 3 * (x - camx + xs * fr['Xoffset'])
        ay = 600 + 3 * (y - camy + ys * fr['Yoffset'])
        cols = ax + 3 * (np.arange(w) - axx if xs > 0 else axx - np.arange(w) - 1)
        rows = ay + 3 * (np.arange(h) - axy if ys > 0 else axy - np.arange(h) - 1)
        assert np.all(cols == np.round(cols)) and np.all(rows == np.round(rows)), 'not on whole pixels'
        rgba = pal[pix]  # h, w, 4
        big = np.repeat(np.repeat(rgba, 3, 0), 3, 1)
        X0, Y0 = int(cols.min()), int(rows.min())
        draws.append({'group': fr['Group'], 'number': fr['Number'], 'x': X0, 'y': Y0, 'flip_h': bool(xs < 0),
                      'flip_v': bool(ys < 0), 'row': row, 'trans': fr['TransType'], 'src': fr['SrcAlpha'],
                      'dst': fr['DstAlpha']})
        if xs < 0:
            big = big[:, ::-1]
        if ys < 0:
            big = big[::-1]
        # what of it is on the screen (a flipped frame can hang past an edge)
        y0, y1, x0, x1 = max(Y0, 0), min(Y0 + 3 * h, 720), max(X0, 0), min(X0 + 3 * w, 1280)
        big = big[y0 - Y0:y1 - Y0, x0 - X0:x1 - X0]
        sl = (slice(y0, y1), slice(x0, x1))
        mode = mode_name(fr['TransType'], fr['SrcAlpha'], fr['DstAlpha'])
        ps = passes(fr['TransType'], fr['SrcAlpha'], fr['DstAlpha'])
        clamped = np.zeros(big.shape[:2], bool)
        for p in ps:
            img[sl], c = blend(img[sl], big[..., :3], big[..., 3], p)
            clamped |= c
        touched = big[..., 3] > 0
        opaque = ps == [('add', 'srcalpha', 'oneminussrcalpha', 1.0)]
        regions[sl][touched] = np.maximum(regions[sl][touched], 1 if opaque else 2)
        st = stats.setdefault(mode, [0, 0])
        st[0] += int(touched.sum())
        st[1] += int((clamped & touched).sum())
    return img[:, 160:1120].astype(np.uint8), regions[:, 160:1120], stats, draws


def main():
    assets, trace, ticks, out = sys.argv[1], sys.argv[2], [int(t) for t in sys.argv[3].split(',')], sys.argv[4]
    fill = tuple(int(c) for c in sys.argv[sys.argv.index('--fill') + 1].split(',')) if '--fill' in sys.argv else FILL
    os.makedirs(out, exist_ok=True)
    for t in ticks:
        img, reg, stats, draws = predict(assets, trace, t, fill)
        Image.fromarray(img).save(os.path.join(out, f'predict-{t}.png'))
        json.dump({'draws': draws}, open(os.path.join(out, f'draws-{t}.json'), 'w'))
        Image.fromarray(reg).save(os.path.join(out, f'regions-{t}.png'))
        print(t, {k: f'{v[0]} written, {v[1]} clamped' for k, v in stats.items()},
              'opaque', int((reg == 1).sum()), 'blended', int((reg == 2).sum()))


if __name__ == '__main__':
    main()
