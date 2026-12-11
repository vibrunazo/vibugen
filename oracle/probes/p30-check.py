"""Check probe 30's trace against the expected answers: oracle/probes/p30-expected.txt, which IKEMEN GO's own matcher
gives (p30-commands.md). Each player's var(1) to var(25) must read 1 on exactly the ticks the file lists, and 0 on every
other tick of the trace; the E line's cmds field, which the tracer reads through IKEMEN GO's own Lua command(), must
read x's state as var(1) does. Written for vibugen.

    python oracle/probes/p30-check.py <out folder>/p30.trace [oracle/probes/p30-expected.txt]
"""
import os
import re
import sys

trace = sys.argv[1]
expected_path = sys.argv[2] if len(sys.argv) > 2 else os.path.join(os.path.dirname(__file__), "p30-expected.txt")

want = {}  # (player, var) -> set of ticks
names = {}
for line in open(expected_path, encoding="utf-8"):
    m = re.match(r"p(\d) var\((\d+)\) (\S+):(.*)$", line.strip())
    if not m:
        continue
    p, n = int(m.group(1)), int(m.group(2))
    names[n] = m.group(3)
    ticks = set()
    for part in m.group(4).split():
        if part == "never":
            continue
        a, _, b = part.partition("-")
        ticks.update(range(int(a), int(b or a) + 1))
    want[(p, n)] = ticks

got = {k: set() for k in want}
seen = set()
pno = {}  # slot -> player number
x_cmd = {}  # (player, tick) -> the E line's x digit
cur = None
for line in open(trace, encoding="utf-8"):
    f = line.split()
    if not f:
        continue
    if f[0] == "E" and int(f[5]) == 0:  # a player, not a helper
        t, slot = int(f[1]), int(f[2])
        pno[slot] = int(f[4])
        x_cmd[(pno[slot], t)] = f[24][3]  # holdfwd, holdback, a, x, y
    elif f[0] == "V":
        t, slot = int(f[1]), int(f[2])
        p = pno[slot]
        for kv in f[3:]:
            k, v = kv.split("=")
            if k.startswith("f"):
                continue
            n = int(k)
            if (p, n) in want:
                seen.add((p, n, t))
                if float(v) != 0:
                    got[(p, n)].add(t)

fails = 0
ticks = sorted({t for (_, _, t) in seen})
for (p, n), w in sorted(want.items()):
    have = [t for t in ticks if (p, n, t) in seen]
    g = got[(p, n)]
    if not have:
        print(f"FAIL p{p} var({n}) {names[n]}: not in the trace")
        fails += 1
    elif g != w:
        print(f"FAIL p{p} var({n}) {names[n]}: reads 1 on {sorted(g)[:20]}, expected {sorted(w)[:20]}")
        fails += 1
    else:
        print(f"ok   p{p} var({n}) {names[n]}: {len(w)} ticks of {len(have)}")
x_bad = [k for k, d in x_cmd.items() if (d == "1") != (k[1] in got.get((k[0], 1), set()))]
print(("FAIL" if x_bad else "ok  ") + f" the E line's x against var(1): {len(x_bad)} ticks differ of {len(x_cmd)}")
fails += 1 if x_bad else 0
print(f"{fails} failed, over ticks {ticks[0]} to {ticks[-1]}" if ticks else "no V lines")
sys.exit(1 if fails or not ticks else 0)
