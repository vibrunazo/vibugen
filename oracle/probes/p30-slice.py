"""Probe 30's stored slice of a headless trace (traces/p30-tev.trace): the header, every tick's T, E and V lines, and
the W lines of tick 140, the seed tick TestCommandProbe starts from. Written for vibugen.

    python oracle/probes/p30-slice.py <out folder>/p30.trace <slice>
"""
import sys

out, tick = [], None
for line in open(sys.argv[1], encoding="utf-8"):
    kind = line[:2]
    if kind == "T ":
        tick = int(line.split()[1])
    if line.startswith("#") or kind in ("T ", "E ", "V ") or (kind == "W " and tick == 140):
        out.append(line)
open(sys.argv[2], "w", encoding="utf-8", newline="\n").write("".join(out))
