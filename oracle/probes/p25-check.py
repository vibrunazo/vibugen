"""Count the generator's draws on each tick of a headless trace, from its G lines, and compare with probe 25's page.

    python oracle/probes/p25-check.py <out>/p25.trace [seed]

IKEMEN GO's generator is the minimal standard one (common.go Random): each draw multiplies the state by 16807 modulo
2^31 - 1, so the number of draws between two G lines is the number of steps from one state to the next.
"""
import sys

M = 2**31 - 1
trace = sys.argv[1]
seed = int(sys.argv[2]) if len(sys.argv) > 2 else 12345
expected = {140: 2, 150: 2, 155: 1, 164: 1, 170: 1, 174: 1}

prev, tick, counts = seed, None, {}
for line in open(trace):
    a = line.split()
    if not a:
        continue
    if a[0] == 'T':
        tick = int(a[1])
    elif a[0] == 'G':
        g, n = int(a[1]), 0
        s = prev
        while s != g:
            s = s * 16807 % M
            n += 1
            if n > 10000:
                sys.exit(f'tick {tick}: no path from {prev} to {g} within 10000 draws')
        if n:
            counts[tick] = n
        prev = g
fails = 0
for t in sorted(set(counts) | set(expected)):
    got, want = counts.get(t, 0), expected.get(t, 0)
    ok = got == want
    fails += not ok
    print(f"{'ok  ' if ok else 'FAIL'} tick {t}: {got} draws (expected {want})")
print(f"{sum(counts.values())} draws in all; {fails} failed")
sys.exit(1 if fails else 0)
