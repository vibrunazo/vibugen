#!/usr/bin/env python3
"""Probe 60's prediction (p60-sparks.md), written for vibugen: what IKEMEN GO draws on the ticks of the spark shots,
computed from the model below before any run. No trace is read: the players' places are the page's.

    p60-predict.py <assets folder of vgspark (vibugen -assets)> <out folder>

The drawing itself is p32-predict.py's (its docstring says what is read in IKEMEN GO). Added here, each read at v1.0.0:
- a spark's place (char.go 11466-11539, 1767-1787): the getter's edge toward the attacker (ground.front is 16) less
  sparkxy's x, mirrored by the attacker's facing; sparkxy's y above the attacker's;
- it does not follow the attacker (bindtime 1, 1700; the bind ends with the spark's first update, 1941-);
- its element on the k-th tick after the hit's is the one holding k: 9001's elements hold six ticks each;
- it is drawn after both players (layer 1, 11522), in the attacker's palette.
"""
import importlib.util, json, os, sys
from PIL import Image

spec = importlib.util.spec_from_file_location('p32', os.path.join(os.path.dirname(os.path.abspath(__file__)), 'p32-predict.py'))
p32 = importlib.util.module_from_spec(spec)
spec.loader.exec_module(p32)

BODY, ATTACK = 5000, 200


def h_x(k):
    """P2's x k ticks after attack h lands: 3 left on the hit's tick, held for the two ticks of its hit pause, then 3
    a tick."""
    return 70 - 3 - 3 * max(0, k - 2)


# (tick, [player, x, y, animation, element, facing] for P1 and P2, then the sparks)
SCENES = [(200 + k, [(1, -70, 0, ATTACK, 1, 1), (2, 70, 0, BODY, 1, -1)], [(1, 64, -40, 9001, k // 6 + 1, 1)])
          for k in (5, 8, 14)]
SCENES += [(565, [(1, -70, 0, BODY, 1, 1), (2, 70, 0, BODY, 1, -1)],
            [(1, 64, -40, 9001, 1, 1), (2, -64, -40, 9002, 1, -1)])]
SCENES += [(620 + k, [(1, -70, 0, BODY, 1, 1), (2, h_x(k), 0, ATTACK, 1, -1)], [(2, -64, -40, 9001, k // 6 + 1, -1)])
           for k in (5, 8, 14)]
# run o: vgsparko's draw.offset, 8 forward and 6 up, on everything; both sparks in their last element, P1's, the newer,
# drawn first and so behind P2's
SCENES += [(240, [(1, -62, -6, BODY, 1, 1), (2, 62, -6, BODY, 1, -1)],
            [(1, 8, -46, 9005, 2, 1), (2, -8, -46, 9005, 2, -1)])]


def lines(entities):
    """The entities as p32-predict.py reads them from a trace: only the fields it takes."""
    out = []
    for pn, x, y, anim, elem, facing in entities:
        f = ['0'] * 25
        f[0], f[4], f[10], f[11], f[14], f[15], f[19] = 'E', str(pn), str(x), str(y), str(anim), str(elem), str(facing)
        out.append(f)
    return out


def main():
    assets, out = sys.argv[1], sys.argv[2]
    os.makedirs(out, exist_ok=True)
    for tick, players, sparks in SCENES:
        # p32 sorts its entities by player number, which is stable: the sparks are numbered past the players for the
        # order and drawn in their attacker's palette
        real = p32.remap_for
        p32.trace_tick = lambda *_: (['T'] + ['0'] * 9, lines(players) + lines([(pn + 10,) + tuple(r) for pn, *r in sparks]))
        p32.remap_for = lambda pn, *a: real(pn % 10, *a)
        img, reg, stats, draws = p32.predict(assets, None, tick)
        p32.remap_for = real
        Image.fromarray(img).save(os.path.join(out, f'predict-{tick}.png'))
        Image.fromarray(reg).save(os.path.join(out, f'regions-{tick}.png'))
        json.dump({'draws': draws}, open(os.path.join(out, f'draws-{tick}.json'), 'w'))
        print(tick, {k: f'{v[0]} written, {v[1]} clamped' for k, v in stats.items()},
              [(d['group'], d['x'], d['y'], d['flip_h'], d['row']) for d in draws],
              'opaque', int((reg == 1).sum()), 'blended', int((reg == 2).sum()))


if __name__ == '__main__':
    main()
