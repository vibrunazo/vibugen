#!/usr/bin/env python3
"""Checks a trace of probe 75 against what its page expects (oracle/probes/p75-hitdefpersist.md), written for vibugen.

    python oracle/probes/p75-check.py <p75.trace>
"""
import sys

# the case, the clock it begins on, its two states, the life P2 loses, and while the second state lasts: var(3), var(4) and
# whether MoveContact is ever above 0
CASES = [('a', 11, 1100, 10, 1, 1, True), ('b', 71, 1110, 0, 0, 0, False), ('c', 131, 1120, 0, 0, 0, False), ('d', 191, 1130, 10, 1, 1, True),
         ('e', 251, 1130, 0, 0, 0, False), ('f', 311, 1140, 10, 1, 0, False), ('g', 371, 1150, 10, 1, 1, True), ('h', 431, 1160, 10, 1, 1, False)]


def main():
    ticks = {}
    for l in open(sys.argv[1], encoding='utf-8'):
        f = l.split()
        if f and f[0] == 'E' and f[2] in '01':
            ticks.setdefault(int(f[1]), {})[f[2]] = (int(f[7]), int(f[16]))
        elif f and f[0] == 'V' and f[2] == '0':
            ticks.setdefault(int(f[1]), {})['v'] = {int(k): int(v) for k, v in (x.split('=') for x in f[3:])}
    clock = {t['v'][1]: n for n, t in ticks.items() if 'v' in t and t['v'].get(1, 0) > 0}
    bad = 0
    for name, at, state, life, v3, v4, contact in CASES:
        window = [ticks[clock[at] + i] for i in range(60)]
        second = [t for t in window if t['0'][0] == state + 1]
        read = second[1:]  # the records are of the tick before
        lost = ticks[clock[at] - 1]['1'][1] - window[-1]['1'][1]
        hit = [i for i, t in enumerate(window) if t['1'][0] == 5000]
        got = (lost, {t['v'][3] for t in read}, {t['v'][4] for t in read}, any(t['v'][5] > 0 for t in read))
        ok = len(second) == 20 and got == (life, {v3}, {v4}, contact)
        bad += not ok
        print(f"{name}: {'as expected' if ok else 'NOT AS EXPECTED'}: P2 loses {lost}, 5000 first {hit[0] if hit else 'never'} ticks after the case begins; in {state + 1} for {len(second)} ticks: "
              f"any attr {sorted(got[1])}, S {sorted(got[2])}, contact {got[3]}")
    sys.exit(bad > 0)


if __name__ == '__main__':
    main()
