#!/usr/bin/env python3
"""Probe 65's expectation as data (p65-bola-throw.md), written for vibugen before any run, and its comparison with a trace of
the headless build.

    p65-check.py <p65a or p65b> <headless trace>
"""
import sys

# every tick below is the page's, from the first run's inputs; those were pressed before the round gave control, and all of
# them come this much later since
LATER = 130
# (first tick, last tick, player): the states entered in between, "state:tick", "/t" while it is the other's
STATES = {
    'p65a': {(190, 325, 1): '20:200 800:238 810:242 801:294 0:306', (190, 325, 2): '820/t:242 0:293',
             (326, 400, 1): '800:330 810:334 801:365 0:377', (326, 400, 2): '820/t:334 0:364',
             (401, 500, 1): '800:410 810:414 811:434 810:437 812:450 810:459 801:474 0:486', (401, 460, 2): '820/t:414 5000:459',
             (720, 780, 1): '813:726 810:735 801:750 0:762', (720, 736, 2): '5000:735',
             (1010, 1030, 2): '811:1020 810:1023', (1010, 1090, 1): '0:1074'},
    'p65b': {(230, 279, 1): '800:238 810:242 811:262 810:265 811:275 810:278', (230, 291, 2): '820/t:242 821/t:280 5035:290'},
}
LIFE = {'p65a': {(437, 2): 1000, (438, 2): 985, (459, 2): 985, (460, 2): 935, (735, 2): 935, (736, 2): 885, (1023, 1): 1000, (1024, 1): 985},
        'p65b': {(265, 2): 20, (266, 2): 5, (278, 2): 5, (279, 2): 0}}
# first written with action 820 on 242, the hit's own tick, and facing 1: the thrown one's state first runs a tick later, and
# p2facing = 1 turns it to face its thrower (char.go 11645), as it stood
ANIM = {'p65a': {241: 0, 242: 0, 243: 820, 348: 820, 349: 821, 352: 822, 355: 823, 358: 820, 361: 821}, 'p65b': {242: 0, 243: 820}}
FACING = {'p65a': {241: -1, 242: -1, 292: -1}, 'p65b': {}}


def main():
    run, path = sys.argv[1:3]
    e, o, rnd, tick = {}, {}, 0, None
    for l in open(path, encoding='utf-8', errors='replace'):
        f = l.split()
        if f and f[0] == 'T':
            if tick is None or int(f[1]) == 0:
                rnd += 1
            tick = int(f[1]) - (LATER if rnd == 1 else 0)
        elif f and f[0] == 'E' and f[4] in '12' and f[5] == '0':
            e[rnd, tick, int(f[4])] = dict(state=f[7] + ('' if f[6] == f[3] else '/t'), life=int(f[16]), anim=int(f[14]), facing=int(f[19]))
        elif f and f[0] == 'O':
            o[rnd, tick] = tuple(f[f.index('wintype') + 1:][:2])
    bad = checks = 0

    def check(name, want, got):
        nonlocal bad, checks
        checks += 1
        if want != got:
            bad += 1
            print(f'{name}: expected {want}, got {got}')

    def states(a, b, p):
        out, prev = [], e[1, a, p]['state']
        for t in range(a, b + 1):
            s = e[1, t, p]['state']
            if s != prev:
                out.append(f'{s}:{t}')
            prev = s
        return ' '.join(out)
    for (a, b, p), want in STATES[run].items():
        check(f'player {p}, {a} to {b}', want, states(a, b, p))
    for (t, p), v in LIFE[run].items():
        check(f'player {p} life on {t}', v, e[1, t, p]['life'])
    for t, v in ANIM[run].items():
        check(f'player 2 action on {t}', v, e[1, t, 2]['anim'])
    for t, v in FACING[run].items():
        check(f'player 2 facing on {t}', v, e[1, t, 2]['facing'])
    if run == 'p65a':
        for at, by in ((680, 1), (960, 2)):
            t0 = min((t for t in range(at, at + 45) if e[1, t, by]['state'] == '800'), default=None)
            check(f'{at}: a throw', True, t0 is not None)
            if t0 is not None:
                print(f'  {at}: thrown on {t0}')
                check(f'{at}: held 4 later', ('810', '820/t'), (e[1, t0 + 4, by]['state'], e[1, t0 + 4, 3 - by]['state']))
    else:
        check('win types on 278', ('0', '0'), o[1, 278])
        check('win types on 279', ('5', '0'), o[1, 279])
        check('a second round', True, rnd >= 2)
        if rnd >= 2:
            first = min(t for r, t, p in e if r == 2)
            # first written 20 for player 2: a start life is the first round's only (system.go 4323)
            check('its first tick', (False, 1000, False, 1000), tuple(x for p in (1, 2) for x in (e[2, first, p]['state'].endswith('/t'), e[2, first, p]['life'])))
    print(f'{run}: {checks} checks, {bad} differ')
    return bad > 0


if __name__ == '__main__':
    sys.exit(main())
