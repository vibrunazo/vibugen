"""Predicts the round state of every tick from the round's start, and compares it with a stored slice's T lines
(Milestone 1b step 7, before the port; oracle/probes/p49-round.md).

IKEMEN GO v1.0.0's round start, read in source:
- resetRound sets sys.intro = start.waittime + ctrl.time + 1 (system.go 2486).
- Each tick, stepRoundState runs first in action() (system.go 2806), before the global AssertSpecial flags are cleared
  (2858-2859) and before the characters. So the intro flag it reads is the one the characters asserted on the tick
  before.
- It returns at once, stepping nothing, when FightScreenRound.act() is false (system.go 3276-3278). act() is true while
  intro > ctrl.time (the pre-intro branch, fightscreen.go 3486-3491, then tickFrame()). At intro <= ctrl.time it runs
  handleRoundIntro: the round call is in phase 1 once its timer reaches round.time, and the fight call, once the round
  call is past phase 0, counts its own timer to callfight.time and enters phase 1 on the call that finds it there
  (fightscreen.go 3539-3651); act() is then fightDisplayPhase > 0 (3510). So with round.time 0 the countdown stalls at
  ctrl.time for callfight.time ticks.
- The intro step (system.go 3281-3315): above ctrl.time it counts down, and is held at ctrl.time + 1 while the intro
  flag is set; from ctrl.time to 1 it counts down (posReset at ctrl.time, control at 0).
- roundState() (system.go 1822-1837): 0 while intro > ctrl.time + 1, 1 while intro > 0, 2 at 0 (before any KO or time
  over, which this model does not reach: it compares up to the first tick a slice shows round state 3).

The four timings are the release's data/fight.def [Round] values, which oracle/config/release.sha256 pins:
start.waittime 30, round.time 0, callfight.time 60, ctrl.time 50.

The intro flag is not traced. A character asserts it from its own intro state: Bola's 191 (and 192) runs
`AssertSpecial flag = Intro` on every tick, before the ChangeState that leaves it, so it asserts on each tick its E line
shows 191 or 192 and on the tick after the last (the tick it leaves). The release's own common 191 and vibugen's assert
nothing. --assert names the players that assert, by id; the table below gives each stored slice's.

--no-persist predicts with the flag cleared before stepRoundState reads it, the reading the source rules out: it is
the alternative a probe must tell apart (p49-round.md).

    python oracle/probes/p49-model.py <slice>... [--no-persist] [--assert 56,57] [--flag-ticks 0-99]

--flag-ticks gives the ticks the flag is asserted on outright, for a fixture whose intro state asserts on a range of
its own ticks (probe 49), in place of the rule above.

Prints, per slice, the ticks on which the round state changes, predicted and stored, and the ticks that differ. Exits 1
on any difference.
"""
import argparse
import os
import sys

START_WAITTIME, ROUND_TIME, CALLFIGHT_TIME, CTRL_TIME = 30, 0, 60, 50
INTRO_STATES = (191, 192)

# Players that assert the intro flag, by slice: Bola is id 56 in these (P1); every other slice's characters run the
# release's common 191 or vibugen's, which assert nothing.
ASSERTS = {'p4-entities': [56], 'p7-edge': [56], 'p8-base': [56], 'p41-tev': [56], 'p43-tev': [56], 'p46-tev': [56]}
# Left out, with the reason: p1's replay presses a key in the intro (tick 40), so IKEMEN GO skips the intros with the
# shutter (runIntroSkip, system.go 2697-2730), which the port halts on by name. Slices cut at tick 139 hold no tick of
# the intro.
LEFT_OUT = {'p1': 'a key pressed in the intro: the intro skip'}


def read(path):
    """Each tick's stored round state (T lines), and each tick's states of the players (E lines, helpers left out)."""
    rs, states = {}, {}
    for line in open(path, encoding='utf-8'):
        p = line.split()
        if not p:
            continue
        if p[0] == 'T':
            rs[int(p[1])] = int(p[3])
        elif p[0] == 'E' and p[5] == '0':
            states.setdefault(int(p[1]), {})[int(p[3])] = int(p[7])
    return rs, states


def asserted(states, ids, last):
    """The ticks on which one of the players asserted the intro flag."""
    out = set()
    for t in range(last + 1):
        for i in ids:
            if states.get(t, {}).get(i) in INTRO_STATES or states.get(t - 1, {}).get(i) in INTRO_STATES:
                out.add(t)
    return out


def predict(last, flag_ticks, persist=True):
    intro = START_WAITTIME + CTRL_TIME + 1
    round_phase, fight_phase, fight_timer = 0, 0, 0
    out = {}
    for t in range(last + 1):
        flag = (t - 1 if persist else t) in flag_ticks
        if intro > CTRL_TIME:
            go = True
        else:
            if round_phase < 1 and t >= 0:
                round_phase = 1 if ROUND_TIME <= 0 else round_phase  # round.time 0: phase 1 on the first call
            if fight_phase == 0 and round_phase > 0:
                if fight_timer >= CALLFIGHT_TIME:
                    fight_phase = 1
                else:
                    fight_timer += 1
            go = fight_phase > 0
        if go:
            if intro > CTRL_TIME:
                intro -= 1
                if flag and intro <= CTRL_TIME:
                    intro = CTRL_TIME + 1
            elif intro > 0:
                intro -= 1
        out[t] = 0 if intro > CTRL_TIME + 1 else 1 if intro > 0 else 2
    return out


def changes(seq, last):
    out, prev = [], None
    for t in range(last + 1):
        if t in seq and seq[t] != prev:
            out.append(f'{seq[t]}@{t}')
            prev = seq[t]
    return ' '.join(out)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('slices', nargs='+')
    ap.add_argument('--no-persist', action='store_true')
    ap.add_argument('--assert', dest='ids', default=None)
    ap.add_argument('--flag-ticks', default=None)
    a = ap.parse_args()
    bad = 0
    for path in a.slices:
        name = os.path.basename(path).removesuffix('.trace')
        if name in LEFT_OUT:
            print(f'{name}: left out, {LEFT_OUT[name]}')
            continue
        rs, states = read(path)
        if 0 not in rs:
            print(f'{name}: left out, no tick 0')
            continue
        last = max(t for t in rs if all(rs[u] <= 2 for u in range(0, t + 1) if u in rs))
        ids = [int(i) for i in a.ids.split(',')] if a.ids else ASSERTS.get(name, [])
        flags = asserted(states, ids, last)
        if a.flag_ticks:
            lo, _, hi = a.flag_ticks.partition('-')
            flags, ids = set(range(int(lo), int(hi or lo) + 1)), [f'ticks {a.flag_ticks}']
        want = predict(last, flags, not a.no_persist)
        diff = [t for t in range(last + 1) if t in rs and rs[t] != want[t]]
        print(f'{name}: ticks 0 to {last}, asserting {ids or "none"}; predicted {changes(want, last)}; '
              f'stored {changes(rs, last)}; {len(diff)} differ' + (f' (first {diff[0]})' if diff else ''))
        bad += bool(diff)
    return 1 if bad else 0


if __name__ == '__main__':
    sys.exit(main())
