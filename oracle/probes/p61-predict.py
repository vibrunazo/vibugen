#!/usr/bin/env python3
"""Probe 61's prediction (p61-offset.md), written for vibugen: what IKEMEN GO draws on the ticks of the three shots, computed
from the page's own places before any run. No trace is read.

    p61-predict.py <assets folder of vgoffset (vibugen -assets)> <out folder>

The drawing is p32-predict.py's, the sparks p60-predict.py's. Added here (char.go 10141-10147, 12887): the offset moves
the picture, and a spark takes its attacker's offset with the attacker's place on the tick it is made.
"""
import importlib.util, os

here = os.path.dirname(os.path.abspath(__file__))
spec = importlib.util.spec_from_file_location('p60', os.path.join(here, 'p60-predict.py'))
p60 = importlib.util.module_from_spec(spec)
spec.loader.exec_module(p60)

BODY, SHORT, LONG = 5000, 200, 201
P2 = (2, 70, 0, BODY, 1, -1)
# (tick, [player, x, y, animation, element, facing] for P1 and P2, then the sparks). Tick 625 is written as 1625 for the
# older character's run, whose offset is still there
p60.SCENES = [(265, [(1, -30, 0, SHORT, 1, 1), P2], [(1, 104, -40, 9001, 1, 1)]),
              (625, [(1, -70, 0, LONG, 1, 1), P2], []),
              (1625, [(1, -30, 0, LONG, 1, 1), P2], [])]

if __name__ == '__main__':
    p60.main()
