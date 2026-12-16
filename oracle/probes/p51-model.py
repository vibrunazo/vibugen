"""Predicts every field of the headless observer's O line on every tick of probe 51's runs, from the round's start
to the round's fade-out (Milestone 1b step 7, stop B; oracle/probes/p51-timeover.md), and compares a trace's O lines
with it. Written before the runs, from IKEMEN GO v1.0.0's source:

- Each tick, stepRoundState runs first in System.action, before the characters (system.go 2806), and returns at once
  when FightScreenRound.act() is false (3276-3278). act() gates the countdown at ctrl.time until the fight call
  (p49-model.py says how) and is true at normal speed once the round is over (fightscreen.go 3475-3520).
- The countdown (system.go 3281-3315) as in p49-model.py; the timer counts at intro 0 unless the timerfreeze flag is
  set (3318-3323). The flag is the one the characters asserted on the tick before: it is cleared after
  stepRoundState and before the characters (2858-2859).
- The round's end (3326-3492): roundEnded() is intro < -over.hittime (1796-1798); until then roundEndDecision runs
  each tick (3495-3626), with the lives the characters left on the tick before. On time over it sets both win types
  to Time, compares each side's life over its maximum as round(l * 1000) in float32, with the guard that keeps a full
  bar from tying a short one, and makes the winner's type perfect (life at its maximum) or clutch (life at most
  clutch.threshold percent of it), the finish FT_TO (3) or FT_TODraw (4), the winning side, and each side's effective
  loss (the loser's, or for a draw, whether the side has reached its draw limit, maxDrawsReached 1904-1907). Then,
  in the same tick, intro steps down by one. At -over.hittime the winners' wins count; a button once winposetime is
  below 0 skips to the fade-out's start; at that start the fade-out begins (fade 1); at rs4t - 1 (rs4t is
  -over.waittime) a player not ready (not standing idle with control, unless already in its win or lose pose) holds
  intro at rs4t while winwaittime lasts; below rs4t winposetime counts down; at 0 a round with no winner counts a draw
  and winwaittime is set to 0; winwaittime counts down on every tick after the round's end while above 0.
- No KO is modelled: life 0 stops the runtime's run by name, and no run here reaches it.
- RoundNotOver (system.go 3377 and 3486), added after probe 53's runs for its corrected rows: asserted on the tick
  before, it keeps the fade-out from starting unless the win poses were skipped, and turns intro back one tick at the
  fade-out's start, so the round holds there.

The timings are the release's data/fight.def [Round] values (oracle/config/release.sha256 pins them): start.waittime
30, round.time 0, callfight.time 60, ctrl.time 50, over.hittime 10, over.waittime 45, over.wintime 45,
over.forcewintime 900 (IKEMEN GO's fixed default), over.time 300, fadeout.time 30 (no fade animation, so its duration
is 30), clutch.threshold 10 (IKEMEN GO's default: the release sets none). The fade-out starts at
rs4t - 2 - max(over.time, fade duration) + fade duration = -317.

    python oracle/probes/p51-model.py <run> [--trace <trace>]       (run: a, b, c, d, e, p52, p53a, p53b, p53a-after, p53b-after,
                                                                      p49b, p50)

With no trace, prints the predicted transitions. With a trace, compares every O field of every tick up to the last
the model covers (the fade-out's start), and prints how many ticks and fields differ. Exits 1 on any difference.
"""
import argparse
import struct
import sys

START_WAITTIME, ROUND_TIME, CALLFIGHT_TIME, CTRL_TIME = 30, 0, 60, 50
OVER_HITTIME, OVER_WAITTIME, OVER_WINTIME, OVER_FORCEWINTIME, OVER_TIME, FADEOUT_TIME = 10, 45, 45, 900, 300, 30
CLUTCH_THRESHOLD = 10
RS4T = -OVER_WAITTIME
FADE_START = RS4T - 2 - max(OVER_TIME, FADEOUT_TIME) + FADEOUT_TIME
WT_TIME, WT_PERFECT_ADD, WT_CLUTCH_ADD = 4, 11, 19  # WinType: Time; SetPerfect and SetClutch add PNormal and CNormal
FT_TO, FT_TODRAW = 3, 4
LIFE_MAX = 3000


def f32(x):
    return struct.unpack('<f', struct.pack('<f', x))[0]


# Each run: the round's time and the wins and draws it gives (the O line's inputs), the palettes asked for, the ticks
# the timerfreeze flag is asserted on, each player's life from a tick on (the life the characters leave at the end of
# that tick), the ticks a player is not ready on, and the tick a button is held on. Probe 51's runs are vgover against
# vgover (p51-timeover.md says what each does); p49b and p50 are the stored runs the model's start is checked against.
RUNS = {
    'a': dict(maxtime=120, matchwins=2, life={0: [(150, 3000)], 1: [(150, 2999)]}),
    'b': dict(maxtime=120, matchwins=2, life={0: [(150, 2996)], 1: [(150, 2990), (160, 2997)]}),
    'c': dict(maxtime=120, matchwins=2, freeze=range(200, 230), life={0: [(150, 1)], 1: [(150, 299)]}),
    'd': dict(maxtime=120, matchwins=2, life={0: [(262, 2500)], 1: [(150, 2800)]}, not_ready={0: (250, None)}),
    'e': dict(maxtime=120, matchwins=1, life={1: [(150, 2700)]}, button=360),
    # probe 52 (p52-lifeset.md): vgover's run f, LifeSet; P2's 5000 clamped to 3000 and its 100 in the no-damage time
    # ignored leave it at 3000 throughout
    'p52': dict(maxtime=120, matchwins=2, life={0: [(150, 1000), (262, 3000)]}),
    # probe 53 (p53-movement.md): Bola against Bola, whose life is 1000 and whose state 191 asserts the intro flag
    # from tick 0 to 199; run b gives P2 a start life of 500 (-p2.life 500)
    'p53a': dict(maxtime=5940, matchwins=2, lifemax=1000, flag=range(0, 200)),
    'p53b': dict(maxtime=120, matchwins=2, lifemax=1000, flag=range(0, 200), life={1: [(0, 500)]}),
    # Corrected after the runs (p53-movement.md, its results): state 191 asserts the intro flag on tick 200 as well,
    # and in run b Bola's state 182 asserts RoundNotOver on every tick from 520 (read on the tick after, as the intro
    # flag is), which holds the round at the fade-out's start. The rows above are the prediction made before the runs.
    'p53a-after': dict(maxtime=5940, matchwins=2, lifemax=1000, flag=range(0, 201)),
    'p53b-after': dict(maxtime=120, matchwins=2, lifemax=1000, flag=range(0, 201), life={1: [(0, 500)]},
                       roundnotover=range(520, 100000)),
    'p49b': dict(maxtime=5940, matchwins=2, asked=(1, 2), pal=(1, 1), flag=range(0, 150)),
    'p50': dict(maxtime=5940, matchwins=2, asked=(1, 2), pal=(1, 1)),
}


def life_at(run, player, tick):
    """The player's life at the end of the tick."""
    v = run.get('lifemax', LIFE_MAX)
    for t, life in run.get('life', {}).get(player, []):
        if tick >= t:
            v = life
    return v


def ready(run, player, tick):
    """Whether the player ended the tick standing idle with control (no run has one in its win or lose pose here)."""
    lo, hi = run.get('not_ready', {}).get(player, (None, None))
    return lo is None or tick < lo or (hi is not None and tick >= hi)


def predict(run, last):
    maxtime, matchwins, maxdraws = run['maxtime'], run['matchwins'], 1
    asked, pal = run.get('asked', (1, 2)), run.get('pal', (1, 2))
    intro = START_WAITTIME + CTRL_TIME + 1
    cur = maxtime
    finish, winteam, wintype = 0, -1, [0, 0]
    winpose, winwait, wins, draws, effloss, fade = OVER_WINTIME, OVER_FORCEWINTIME, [0, 0], 0, [0, 0], 0
    round_phase, fight_phase, fight_timer, skipped = 0, 0, 0, False
    freeze, flag, rno = set(run.get('freeze', ())), set(run.get('flag', ())), set(run.get('roundnotover', ()))
    out = {}

    def md(i):
        return maxdraws >= 0 and draws >= maxdraws

    def decision(t):
        nonlocal finish, winteam, wintype, effloss
        if intro > 0:
            return False
        if cur == 0:
            wintype = [WT_TIME, WT_TIME]
            life = [life_at(run, p, t - 1) for p in (0, 1)]
            lmax = run.get('lifemax', LIFE_MAX)
            ratio = [f32(f32(life[p]) / f32(lmax)) for p in (0, 1)]
            if round(f32(ratio[0] * 1000) + 0.0) != round(f32(ratio[1] * 1000) + 0.0) or \
                    (ratio[0] >= 1.0) != (ratio[1] >= 1.0):
                w = 1 if ratio[0] < ratio[1] else 0
                if life[w] >= lmax:
                    wintype[w] += WT_PERFECT_ADD
                elif not f32(life[w]) > f32(f32(lmax) * f32(CLUTCH_THRESHOLD / 100.0)):
                    wintype[w] += WT_CLUTCH_ADD
                finish, winteam = FT_TO, w
            else:
                finish, winteam = FT_TODRAW, -1
        effloss = [int(md(i)) for i in (0, 1)] if winteam < 0 else [int(winteam != i) for i in (0, 1)]
        return cur == 0

    for t in range(last + 1):
        if intro > CTRL_TIME:
            go = True
            round_phase = fight_phase = fight_timer = 0
        elif intro >= 0 and fight_phase < 2:
            if round_phase < 1:
                round_phase = 1  # round.time 0
            if fight_phase == 0:
                if fight_timer >= CALLFIGHT_TIME:
                    fight_phase, fight_timer = 1, 0
                else:
                    fight_timer += 1
            go = fight_phase > 0
        else:
            go = True
        if go:
            if intro > CTRL_TIME:
                intro -= 1
                if (t - 1) in flag and intro <= CTRL_TIME:
                    intro = CTRL_TIME + 1
            elif intro > 0:
                intro -= 1
            if intro == 0 and (t - 1) not in freeze:
                if maxtime > 0 and cur > 0:
                    cur -= 1
            if intro < -OVER_HITTIME or decision(t):
                intro -= 1
                if intro == -OVER_HITTIME and finish != 0:
                    winner = [effloss[1], effloss[0]]
                    if not winner[0] or not winner[1] or md(0) or md(1):
                        for i in (0, 1):
                            if winner[i]:
                                wins[i] += 1
                if not skipped and winpose < 0 and run.get('button') == t:
                    intro, skipped = min(intro, FADE_START), True
                if intro == FADE_START and not fade and ((t - 1) not in rno or skipped):
                    fade = 1
                if winpose > 0:
                    if winwait > 0 and intro == RS4T - 1:
                        if not all(ready(run, p, t - 1) for p in (0, 1)):
                            intro = RS4T
                if intro < RS4T:
                    winpose -= 1
                if winpose == 0:
                    if not (effloss[1] or effloss[0]):  # no winner: a draw
                        draws += 1
                    winwait = 0
                if winwait > 0:
                    winwait -= 1
                if not skipped and (t - 1) in rno and intro == FADE_START:
                    intro += 1  # RoundNotOver: the fade-out cannot start, so the countdown turns back (system.go 3486)
        out[t] = dict(intro=intro, time=cur, finish=finish, winteam=winteam, wintype=tuple(wintype), winpose=winpose,
                      winwait=winwait, wins=tuple(wins), draws=draws, effloss=tuple(effloss), fade=fade, pal=pal,
                      maxtime=maxtime, matchwins=(matchwins, matchwins), maxdraws=(maxdraws, maxdraws), asked=asked)
        if fade:
            return out, t
    return out, last


def parse(path):
    """Each tick of round 1's O fields, from the trace's T and O lines (a run that goes on into round 2 counts its
    ticks from 0 again: the T line's fourth field is the round)."""
    out, t = {}, None
    for line in open(path, encoding='utf-8'):
        p = line.split()
        if not p:
            continue
        if p[0] == 'T':
            t = int(p[1]) if p[4] == '1' else None
        elif p[0] == 'O' and t is not None:
            i = p.index
            out[t] = dict(intro=int(p[i('intro') + 1]), time=int(p[i('time') + 1]), finish=int(p[i('finish') + 1]),
                          winteam=int(p[i('winteam') + 1]),
                          wintype=(int(p[i('wintype') + 1]), int(p[i('wintype') + 2])),
                          winpose=int(p[i('winpose') + 1]), winwait=int(p[i('winwait') + 1]),
                          wins=(int(p[i('wins') + 1]), int(p[i('wins') + 2])), draws=int(p[i('draws') + 1]),
                          effloss=(int(p[i('effloss') + 1]), int(p[i('effloss') + 2])), fade=int(p[i('fade') + 1]),
                          pal=(int(p[i('pal') + 1]), int(p[i('pal') + 2])), maxtime=int(p[i('maxtime') + 1]),
                          matchwins=(int(p[i('matchwins') + 1]), int(p[i('matchwins') + 2])),
                          maxdraws=(int(p[i('maxdraws') + 1]), int(p[i('maxdraws') + 2])),
                          asked=(int(p[i('asked') + 1]), int(p[i('asked') + 2])))
    return out


def transitions(seq, last):
    lines, prev = [], None
    for t in range(last + 1):
        if t in seq:
            cur = {k: v for k, v in seq[t].items() if k not in ('intro', 'time', 'winpose', 'winwait')}
            if cur != prev:
                lines.append(f'  {t}: ' + ' '.join(f'{k} {v}' for k, v in cur.items()))
                prev = cur
    return '\n'.join(lines)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('run', choices=sorted(RUNS))
    ap.add_argument('--trace')
    ap.add_argument('--last', type=int, default=4000)
    a = ap.parse_args()
    run = RUNS[a.run]
    if not a.trace:
        want, end = predict(run, a.last)
        print(f'{a.run}: ticks 0 to {end}')
        for t in sorted(want):
            prev = want.get(t - 1)
            if prev is None or any(want[t][k] != prev[k] for k in ('finish', 'winteam', 'wintype', 'wins', 'draws',
                                                                     'effloss', 'fade')) or \
                    (prev['time'] > 0 and want[t]['time'] == 0) or (prev['intro'] > 0 and want[t]['intro'] == 0) or \
                    want[t]['intro'] in (-OVER_HITTIME, RS4T, RS4T - 1) or want[t]['winpose'] == 0 or \
                    (prev['winwait'] > 0 and want[t]['winwait'] == 0):
                print(f'  {t}: ' + ' '.join(f'{k} {v}' for k, v in want[t].items() if k not in
                                           ('maxtime', 'matchwins', 'maxdraws', 'asked')))
        return 0
    got = parse(a.trace)
    last = max(got)
    want, end = predict(run, min(last, a.last))
    ticks, fields, first = 0, 0, None
    for t in range(end + 1):
        if t not in got:
            ticks += 1
            first = first if first is not None else (t, 'no O line')
            continue
        bad = [k for k in want[t] if want[t][k] != got[t][k]]
        if bad:
            ticks += 1
            fields += len(bad)
            if first is None:
                first = (t, ', '.join(f'{k} {want[t][k]} predicted, {got[t][k]} traced' for k in bad))
    print(f'{a.run}: ticks 0 to {end}, {ticks} ticks and {fields} fields differ' +
          (f'; first at tick {first[0]}: {first[1]}' if first else ''))
    return 1 if ticks else 0


if __name__ == '__main__':
    sys.exit(main())
