#!/usr/bin/env python3
"""Probe 62's prediction (p62-guard.md), written for vibugen: what IKEMEN GO draws on the ticks of the two shots, computed
from the page's own places before any run. No trace is read.

    p62-predict.py <assets folder of vgguard (vibugen -assets)> <out folder>

The drawing is p32-predict.py's, the sparks p60-predict.py's.
"""
import importlib.util, os

here = os.path.dirname(os.path.abspath(__file__))
spec = importlib.util.spec_from_file_location('p60', os.path.join(here, 'p60-predict.py'))
p60 = importlib.util.module_from_spec(spec)
spec.loader.exec_module(p60)

# the second spark's sparkxy is 42 further forward, which is 42 nearer the attacker (p60-predict.py's rule): 64 - 42. The page
# had 64 + 42, and the first shot showed it
# in the shake the guard's animation is held on its first element
P1, P2 = (1, -70, 0, 201, 1, 1), (2, 70, 0, 150, 1, -1)
# in the shake the getter is drawn a unit off, away from its facing, on each odd tick of its state (char.go 13010-13013):
# 2184 is the state's third tick, 216 its fourth. The page had missed it; the shot showed it
SHAKEN = (2, 71, 0, 150, 1, -1)
p60.SCENES = [(216, [P1, P2], [(1, 64, -40, 9001, 1, 1)]),
              (2184, [P1, SHAKEN], [(1, 22, -40, 9001, 1, 1)])]

if __name__ == '__main__':
    p60.main()
