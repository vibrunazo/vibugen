#!/usr/bin/env python3
"""Probe 62's expectation as data (p62-guard.md), written for vibugen before any run, and its comparison with a trace.

    p62-check.py <run> <headless or stock trace>

Each case: the tick P1 attacks on (T), then P2's states as "state:first tick after T", in the order they come; "..." where
the page expects nothing exact, up to the next state given. A state's first tick is the first E line that shows it. It
prints each case that differs, and the lives, the power and the corner push the page gives.
"""
import sys

# the ticks are written T + n. Unless a case says so: the guard starts on T + 1, the HitDef comes on T + 8, a guarded hit's
# shake (9) lasts 10 ticks and its push back (14) 14; an ordinary hit's shake (8) 9 and its knock back (12, and one for a
# MUGEN character) 13; 140 lasts 5.
# Corrected after the first run, which showed three rules the page had missed, each then read in the source (p62-guard.md's
# results; the table as first written is the page's): 120, 10, 12 and 52 last their animation's whole length (AnimTime is 0 only
# after it, anim.go 485); pushed out of guard distance, P2 walks back when control returns and does not guard; down pressed
# or let go in a guard state with control goes through the engine's own 10 or 12, and the guard starts again on that tick
CASES = {
    'a': (204, '0:-14 120:2 130:7 150:8 151:18 20:29 0:46'),
    'b': (280, '0:-14 20:-5 150:0 151:9 140:17 20:18 0:31'),
    'c': (356, '0:-14 10:-12 11:-9 120:1 131:6 152:8 153:18 131:32 140:46 11:51 12:56 0:59'),
    'd': (432, '0:-14 10:-12 11:-9 120:1 131:6 5010:8 5011:17 120:30 12:31 0:34'),
    'e': (508, '0:-14 20:-5 120:1 130:6 5000:8 5001:17 0:30'),
    'f': (584, '0:-14 20:-5 120:1 130:6 150:8 153:18 20:29 0:46'),
    'g': (660, '0:-14 10:-12 11:-9 120:1 131:6 152:8 151:18 20:29 0:46'),
    'h': (746, '0:-14 40:-10 50:-7 120:1 154:6 155:16 130:46 140:55 0:60'),
    'i': (844, '0:-14 40:-10 50:-7 120:1 154:6 155:16 52:46 0:52'),
    'j': (942, '0:-14 40:-10 50:-7 120:1 5020:6 5030:15 ...'),
    'k': (1046, '0:-14 40:-10 50:-7 120:1 132:6 130:31 140:46 0:51'),
    'l': (1130, '0:-14 40:-10 50:-7 120:1 132:6 140:9 51:14 ...'),
    'm': (1204, '0:-14 20:3 0:15'),
    'n': (1268, '0:-14 120:3 130:8 140:15 0:20'),
    'o': (1332, '0:-14 120:3 131:17 120:18 130:23 140:25 10:27 11:30 12:35 0:38'),
    'p': (1406, '0:-14 20:3 5000:8 5001:17 0:30'),
    'q': (1482, '0:-14 10:-12 11:-9 5010:8 5011:17 120:30 12:31 0:34'),
    'r': (1568, '0:-14 40:-10 50:-7 5020:6 ...'),
    's': (1662, '0:-14 20:-5 150:0 151:10 20:21 0:31'),
    't': (1738, '0:-14 20:-5 5000:0 5001:9 0:22 20:23 0:31'),
    'u': (1814, '0:-14 20:-5 120:1 130:6 5000:8 5001:17 0:30'),
    'v': (1890, '0:-14 20:-5 120:1 130:6 150:8 151:18 20:29 0:31'),
    'w': (1966, '0:-14 20:-5 120:1 130:6 150:8 151:18 150:27 151:37 140:51 0:56'),
    'x': (2060, '0:-14 20:-5 120:1 130:6 150:8 151:18 5000:27 5001:36 0:49'),
    'y': (2154, '0:-14 120:2 130:7 150:8 151:18 150:27 151:37 20:48 0:61'),
    'z': (2252, '0:-14 20:-5 120:1 130:6 150:8 151:18 40:26 50:29 ...'),
    'aa': (2356, '0:-14 20:-5 120:1 130:6 150:8 151:18 20:29 0:31'),
}
# the older character's attacker loses one tick less to its hit pause: it stops attacking a tick sooner, and a second
# HitDef comes a tick sooner
OLDER = {
    'c': '0:-14 10:-12 11:-9 120:1 131:6 152:8 153:18 131:32 140:45 11:50 12:56 0:59',
    'w': '0:-14 20:-5 120:1 130:6 150:8 151:18 150:26 151:36 140:50 0:55',
    'x': '0:-14 20:-5 120:1 130:6 150:8 151:18 5000:26 5001:35 0:48',
    'y': '0:-14 120:2 130:7 150:8 151:18 150:26 151:36 20:47 0:61',
}
# at localcoord 640 the same knock-away velocity against half the fall: 44 ticks in the air, down after back is let go
WIDE = {
    'h': '0:-14 40:-10 50:-7 120:1 154:6 155:16 52:60 0:66',
    'i': '0:-14 40:-10 50:-7 120:1 154:6 155:16 52:60 0:66',
}
RUNS = {'p62': {}, 'p62o': OLDER, 'p62w': WIDE}
# P2's life lost in each case, and both players' power at the end of the run: 16 guarded hits and 9 others
LOST = dict(a=12, b=12, c=12, d=40, e=40, f=12, g=12, h=12, i=12, j=40, k=0, l=0, m=0, n=0, o=0, p=40, q=40, r=40, s=12,
            t=40, u=40, v=12, w=24, x=52, y=24, z=12)
POWER = (16 * 10 + 9 * 30, 16 * 8 + 9 * 20)
# the variables state -2 records (vgguard.cns), from the headless build's W lines. P2's var(11), GetHitVar(guarded), and
# var(12), GetHitVar(hitcount): the ticks they change on. A guarded hit does not touch the count
CHANGES = {11: [(213, 1), (441, 0), (593, 1), (949, 0), (1663, 1), (1739, 0), (1899, 1), (2088, 0), (2163, 1)],
           12: [(441, 1)]}
# (player, tick, variable, value). P1 does not run state -2 in its hit pause, so what it records there is what it had
VALUES = [('1', 213, 13, 0), ('1', 217, 13, 0), ('1', 218, 13, 1), ('1', 231, 13, 14), ('1', 249, 13, 32), ('1', 250, 13, 0),
          ('1', 218, 14, 1000), ('1', 447, 13, 0), ('1', 447, 14, 1001), ('1', 2181, 13, 14),
          ('2', 213, 15, 140610), ('2', 281, 15, 80808), ('2', 753, 15, 140607), ('2', 213, 16, 160), ('1', 213, 16, 160),
          ('2', 204, 10, 0), ('2', 205, 10, 1), ('2', 1205, 10, 0), ('2', 1217, 10, 0), ('2', 1269, 10, 1)]
# in the older character's run P1's guard pause ends a tick sooner
VALUES_OLDER = {('1', 217, 13): 1, ('1', 218, 13): 2, ('1', 231, 13): 15, ('1', 249, 13): 0, ('1', 218, 14): 2000, ('1', 447, 14): 2002}
# run c: P1's place from the headless build's W lines, the tick each push starts on and the places after it; P2 stays at 245
PUSH = [(434, [210.62, 205.72, 202.29, 199.889, 198.2083, 197.0318]),
        (514, [190.5318, 185.9818, 182.7968, 180.5673, 179.0067, 177.9142]),
        (592, [173.9142, 171.1142, 169.1542, 167.7822])]
RUN_C = '20:150 120:421 130:426 150:428 151:438 130:452'
# run k: P2 from the attack in the first round, then from the first attack in the second
RUN_K = '20:195 120:201 130:206 5000:208 5030:217'
RUN_K2 = '5000:75 5001:84 0:97 20:148 120:154 150:159 151:169 130:183 140:184 0:189'

# run l: P2 from its last ordinary hit before each case to the end of the case, and its life after it
RUN_L = [('b', '0:234 40:237 50:240 52:279 150:280 151:289 140:297 0:302', 234, 340),
         ('f', '0:538 40:548 50:551 52:590 150:592 151:602 140:616 0:621', 538, 640),
         ('s', '0:1596 40:1651 50:1654 154:1662 155:1672 52:1700 0:1706', 1596, 1715)]

# run g: P2's states by case (gd's 130 on T + 10, where 120's five ticks end, was missing from the page); then (tick, P2's x, its velocity, its control), None where the page gives none
RUN_G = [('ga', 210, 51, '0:-14 20:-5 120:1 130:6 150:8 151:18 130:24 140:46 0:51'),
         ('gb', 300, 59, '0:-14 10:-12 11:-9 120:1 131:6 152:8 153:18 131:24 140:46 11:51 12:56 0:59'),
         ('gc', 390, 40, '0:-14 20:6 120:9 140:13 0:18'), ('gd', 450, 40, '0:-14 120:5 130:10 140:13 0:18'),
         ('ge', 510, 40, '0:-14 120:3 130:8 131:12 130:18 140:25 0:30')]
VALUES_G = [(233, None, -1.88575, None), (234, None, 0, None), (323, None, -1.52003, None), (324, None, 0, None),
            (395, 70, None, None), (398, 76.6, None, None), (455, 72.2, None, None), (456, 74.07, None, None),
            (459, 78.159, None, None), (470, 78.159, None, None),
            (518, None, None, 1), (519, None, None, 0), (534, None, None, 0), (535, None, None, 1)]


def read(path, round_no='1'):
    """P2's state, both lives and powers by tick of one round, from the E lines; the world's x from the W lines."""
    e, w, tick, this = {}, {}, None, None
    for l in open(path, encoding='utf-8', errors='replace'):
        f = l.split()
        if f and f[0] == 'T':
            tick, this = int(f[1]), f[4]
        elif this != round_no:
            continue
        elif f and f[0] == 'E' and f[4] in '12':
            e.setdefault(tick, {})[f[4]] = (int(f[7]), int(f[16]), int(f[17]))
        elif f and f[0] == 'W':
            w.setdefault(tick, []).append(f)
    return e, w


def segments(e, first, last):
    out, prev = [], None
    for t in range(first, last + 1):
        s = e[t]['2'][0]
        if s != prev:
            out.append((s, t))
        prev = s
    return out


def compare(name, want, got, t0):
    want = want.split()
    exact = '...' not in want
    want = [(int(x.split(':')[0]), int(x.split(':')[1]) + t0) for x in want if x != '...']
    g = got if exact else got[:len(want)]
    if g != want:
        print(f'{name}: expected {" ".join(f"{s}:{t - t0}" for s, t in want)}\n{" " * len(name)}       got {" ".join(f"{s}:{t - t0}" for s, t in g)}')
        return 1
    return 0


def variables(run, w):
    bad, ids = 0, {'1': '56', '2': '57'}

    def var(p, t, n):
        f = next(' '.join(f) for f in w[t] if f[1] == ids[p])
        return dict(tuple(map(int, x.split('='))) for x in f[f.index(' vars {') + 7:].split('}')[0].replace(',', ' ').split()).get(n, 0)
    for n, want in CHANGES.items():
        want = [(t - (run == 'p62o' and t == 2088), v) for t, v in want]
        got, prev = [], 0
        for t in sorted(w):
            v = var('2', t, n)
            if v != prev:
                got.append((t, v))
            prev = v
        if got != want:
            bad += 1
            print(f'P2 var({n}) changes: expected {want}, got {got}')
    for p, t, n, v in VALUES:
        if run == 'p62o':
            v = VALUES_OLDER.get((p, t, n), v)
        if var(p, t, n) != v:
            bad += 1
            print(f'P{p} var({n}) on {t}: expected {v}, got {var(p, t, n)}')
    return bad


def main():
    run, (e, w) = sys.argv[1], read(sys.argv[2])
    bad = 0
    if run in RUNS:
        names = list(CASES)
        ends = {}
        for i, n in enumerate(names):
            t, want = CASES[n]
            lead = 24 if ' 40:-10' in want else 14
            end = (CASES[names[i + 1]][0] - (24 if ' 40:-10' in CASES[names[i + 1]][1] else 14) - 1) if i + 1 < len(names) else max(e)
            bad += compare(n, RUNS[run].get(n, want), segments(e, t - 14, end), t)
            lost = 1000 - e[end]['2'][1]
            if n in LOST and lost != LOST[n]:
                bad += 1
                print(f'{n}: P2 loses {lost}, expected {LOST[n]}')
        power = tuple(e[max(e)][p][2] for p in '12')
        if power != POWER or e[max(e)]['2'][1] != 1 or e[max(e)]['1'][1] != 1000:
            bad += 1
            print('at the end: power', power, 'expected', POWER, '; lives', e[max(e)]['1'][1], e[max(e)]['2'][1], 'expected 1000 1')
        if w:
            bad += variables(run, w)
        print(f'{len(names)} cases, {bad} differences')
    elif run == 'p62c':
        bad += compare('c', RUN_C, segments(e, 150, 460), 0)
        if w:
            for t, places in PUSH:
                x = [float(next(f for f in w[k] if f[1] == '56')[3]) for k in range(t - 1, t + len(places) + 2)]
                still = x[1] != x[0] and x[-1] == x[-2] == x[-3]
                if not still or any(abs(a - b) > 0.001 for a, b in zip(x[1:], places)):
                    bad += 1
                    print(f'the push from {t}: expected {places}, got {x}')
        print(bad, 'differences')
    elif run == 'p62k':
        bad += compare('k', RUN_K, segments(e, 195, 229), 0)
        e2, _ = read(sys.argv[2], '2')
        bad += compare('k, the second round', RUN_K2, segments(e2, 75, 200), 0)
        lives = [e[t]['2'][1] for t in (208, 209)] + [e2[t]['2'][1] for t in (159, 160)]
        bad += lives != [12, 0, 1000, 988]
        print(bad, 'differences; life around the two guarded hits', lives)
    elif run == 'p62l':
        for n, want, first, last in RUN_L:
            bad += compare(n, want, segments(e, first, last), 0)
            if e[last]['2'][1] != 988:
                bad += 1
                print(f'{n}: P2 at {e[last]["2"][1]} life, expected 988')
        print(len(RUN_L), 'cases,', bad, 'differences')
    elif run == 'p62g':
        for n, at, last, want in RUN_G:
            bad += compare(n, want, segments(e, at - 14, at + last), at)
        full = {}
        for l in open(sys.argv[2], encoding='utf-8', errors='replace'):
            f = l.split()
            if f and f[0] == 'T':
                tick = int(f[1])
            elif f and f[0] == 'E' and f[4] == '2':
                full[tick] = (float(f[10]), float(f[12]), int(f[18]))
        for t, *want in VALUES_G:
            for what, a, b in zip(('x', 'velocity', 'control'), want, full[t]):
                if a is not None and abs(a - b) > 0.0005:
                    bad += 1
                    print(f'tick {t}: P2\'s {what} expected {a}, got {b}')
        for t in (234, 324):
            if full[t][0] != full[t - 1][0]:
                bad += 1
                print(f'tick {t}: P2 slides on, from {full[t - 1][0]} to {full[t][0]}')
        for t, v in ((209, 1000), (299, 988), (389, 976), (569, 976)):
            if e[t]['2'][1] != v:
                bad += 1
                print(f'tick {t}: P2 at {e[t]["2"][1]} life, expected {v}')
        print(len(RUN_G), 'cases,', bad, 'differences')
    sys.exit(1 if bad else 0)


if __name__ == '__main__':
    main()
