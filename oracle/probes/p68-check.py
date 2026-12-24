#!/usr/bin/env python3
"""Probe 68's expectation as data (p68-bola-supers.md), written for vibugen before any run, and its comparison with a trace of
the headless build.

    p68-check.py <p68a or p68b> <headless trace>
"""
import sys

# Corrected after the first run (the page's results say why): the ground reached 3 and 5 ticks sooner, 52 between 819 and 0, 815's end
# with the other's getting up, and no power from a super's hits.
# (first tick, last tick, player): the states entered in between, "state:tick", "/t" while it is the other's
STATES = {
    'p68a': {(375, 634, 1): '814:392 816:469 817:560', (375, 609, 2): '822/t:433 827/t:601',
             (634, 690, 1): '819:635 52:669 0:684', (609, 611, 2): '5035:610'},
    'p68b': {(375, 750, 1): '815:392 819:690 52:724 0:739', (375, 684, 2): '823/t:433 5110:684'},
}
LIFE = {'p68a': {(433, 2): 1000, (434, 2): 980, (480, 2): 980, (481, 2): 975, (510, 2): 975, (511, 2): 965, (601, 2): 965, (602, 2): 905},
        'p68b': {(433, 2): 1000, (434, 2): 950, (493, 2): 950, (494, 2): 942, (503, 2): 942, (504, 2): 934, (593, 2): 870, (594, 2): 862, (613, 2): 862, (614, 2): 852}}
POWER = {'p68a': {(391, 1): 3000, (392, 1): 2000, (479, 1): 2000, (509, 1): 2000, (559, 1): 2000, (560, 1): 1000},
         'p68b': {(391, 1): 3000, (392, 1): 2000}}
SUPERS = {'p68a': [(392, 1, 32), (560, 1, 40)], 'p68b': [(392, 1, 32)]}  # first tick, player, ticks of its pause


def main():
    run, path = sys.argv[1:3]
    e, snd, sparks, rnd, tick = {}, [], [], 0, None
    for l in open(path, encoding='utf-8', errors='replace'):
        f = l.split()
        if f and f[0] == 'T':
            if tick is None or int(f[1]) == 0:
                rnd += 1
            tick = int(f[1])
        elif rnd != 1 or not f:
            continue
        elif f[0] == 'E' and f[4] in '12' and f[5] == '0':
            e[tick, int(f[4])] = dict(state=f[7] + ('' if f[6] == f[3] else '/t'), life=int(f[16]), power=int(f[17]), pause=int(f[21]), id=f[3])
        elif f[0] == 'Z' and f[1] == 'snd' and f[3].endswith('20,0'):
            snd.append((tick, f[2]))
        elif f[0] == 'X':
            sparks.append((tick, l))
    bad = checks = 0

    def check(name, want, got):
        nonlocal bad, checks
        checks += 1
        if want != got:
            bad += 1
            print(f'{name}: expected {want}, got {got}')

    def states(a, b, p):
        out, prev = [], e[a, p]['state']
        for t in range(a, b + 1):
            s = e[t, p]['state']
            if s != prev:
                out.append(f'{s}:{t}')
            prev = s
        return ' '.join(out)

    def pause(t, by, ticks):
        for p in (1, 2):
            check(f'the pause of {t}, player {p}', [0] + list(range(ticks, 0, -1)) + [0], [e[t + i, p]['pause'] for i in range(ticks + 2)])
        check(f'the sound of {t}', [(t, e[t, by]['id'])], [s for s in snd if t <= s[0] <= t + ticks])
    for (a, b, p), want in STATES[run].items():
        check(f'player {p}, {a} to {b}', want, states(a, b, p))
    for (t, p), v in LIFE[run].items():
        check(f'player {p} life on {t}', v, e[t, p]['life'])
    for (t, p), v in POWER[run].items():
        check(f'player {p} power on {t}', v, e[t, p]['power'])
    for s in SUPERS[run]:
        pause(*s)
    # player 2's own super, from the tick of its throw
    h = next((t for t in range(700, max(t for t, _ in e)) if (t, 2) in e and e[t, 2]['state'] == '810'), None)
    check('player 2 holds player 1', True, h is not None)
    if h is None:
        print('  its keys are not set yet')
    else:
        print(f'  player 2 holds player 1 from {h}')
        t = next((t for t in range(h, h + 60) if (t, 2) in e and e[t, 2]['state'] in ('814', '815')), None)
        check('its super', h + 20, t)
        if t is not None:
            pause(t, 2, 32)
            if run == 'p68a':
                check('815 and what it does', '823/t:%d' % (t + 41), states(t, t + 222, 1))
                check('its life', [140, 90] + [90 - 8 * i for i in range(1, 12)] + [2, 0],
                      [e[t + i, 1]['life'] for i in (41, 42)] + [e[t + 102 + 10 * i, 1]['life'] for i in range(11)] + [e[t + 221, 1]['life'], e[t + 222, 1]['life']])
            else:
                check('814 and what it does', f'816:{t + 77} 819', ' '.join(states(t, t + 118, 2).split(':819')[0].split(' ')[:1] + ['819' if '819' in states(t, t + 118, 2) else '']))
                check('the other', f'822/t:{t + 41} 5050:{t + 110}', states(t, t + 110, 1))
                check('its life', [1000, 980], [e[t + 41, 1]['life'], e[t + 42, 1]['life']])
    print(f'{run}: {checks} checks, {bad} differ; {len(sparks)} X lines')
    return bad > 0


if __name__ == '__main__':
    sys.exit(main())
