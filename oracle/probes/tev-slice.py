"""A stored slice of a headless trace (traces/p30-tev.trace, traces/p15-tev.trace): the header, every tick's T, E and V
lines, and the W lines of one tick, the seed tick a runtime comparison starts from. Written for vibugen.

    python oracle/probes/tev-slice.py <out folder>/<probe>.trace <slice> <tick of the W lines>
"""
import sys

w_tick = int(sys.argv[3])
out, tick = [], None
for line in open(sys.argv[1], encoding="utf-8"):
    kind = line[:2]
    if kind == "T ":
        tick = int(line.split()[1])
    if line.startswith("#") or kind in ("T ", "E ", "V ") or (kind == "W " and tick == w_tick):
        out.append(line)
open(sys.argv[2], "w", encoding="utf-8", newline="\n").write("".join(out))
