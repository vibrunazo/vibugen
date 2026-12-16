# Probe 52: LifeSet, against IKEMEN GO

Milestone 1b step 8, its first item (8.0). Probe 51 ported `LifeSet` with the round's end, but no fixture had one:
the swap that emits it as a `LifeAdd` and the interpreter's `lifeSet` case were caught by nothing. This probe is
vgover's sixth run, f, which sets life by `LifeSet` only: an ordinary value, a value above the maximum, a value after
the time over that changes the round's end while it is decided, and a value in the round's no-damage time.

## What IKEMEN GO does (read)

- **lifeSet.Run** (bytecode.go 10116-10130): `Char.lifeSet` with the value as an int.
- **Char.lifeSet** (char.go 8738-8790): nothing for an alive entity while `sys.roundNoDamage()` (system.go 1801-1803:
  `intro` from -over.hittime to -over.waittime, -10 to -45); otherwise life is clamped to 0 and `lifeMax`. Life 0
  sets the win type and the KO, which the runtime stops on by name, so no row here sets 0 or less.
- The guard against the no-damage time is in `lifeSet`, which `lifeAdd` ends in too: probe 51's run a already fails
  when it is dropped, through a `LifeAdd`. What this probe adds for the guard is `LifeSet`'s own way to it: P2's life
  on tick 285 in the E line.
- The round's end as probe 51 reads it (`p51-timeover.md`); the decision runs on every tick until `intro` is below
  -over.hittime, with the lives the characters left on the tick before.

## The fixture

`tests/synthetic-fixtures/vgover`, unchanged but for run f: a VarSet that sets var(1) to 6 when the command
`holddown` is true before game time 20, and four `LifeSet`s in its state -2:

| Game time | Player | Value | Life after |
|---|---|---|---|
| 150 | P1 | 1000 | 1000 |
| 150 | P2 | 5000 | 3000 (the maximum) |
| 262 | P1 | 3000 | 3000 (after the time over, before -over.hittime) |
| 285 | P2 | 100 | 3000 (in the no-damage time: ignored) |

Probe 51's runs press no direction before game time 20, so run f's VarSet and its `LifeSet`s never run in them: the
five stored slices of probe 51 are expected unchanged, but for their header's pin, which hashes the fixture's files.
They are rerun headless after this change, and compared with the stored slices line for line below the header.

## Run

vgover on both sides, the release's stage, the pin; three arms (stock; ours, `VG_STCOMMON=common/vibugen-common.cns`;
the headless build with ours), as probe 51:

```bash
env VG_CHARS=tests/synthetic-fixtures/vgover bash oracle/run.sh <release> <run> oracle/probes/p52.input <out> \
  -p1 vgover/vgover.def -p2 vgover/vgover.def -p1.color 1 -p2.color 2 -time 2
```

O's inputs: maxtime 120, matchwins 2 2, maxdraws 1 1, asked 1 2. Both controllers hold down on frames 3 to 8. The
model's command: `python oracle/probes/p51-model.py p52 --trace <trace>`.

## Expected, written before the run

The O line is given on every tick by `p51-model.py`'s row `p52`; its transitions are below, with what the E lines show.

1. **Before the round's end**, as every run of probe 51: intro 80 on tick 0, intro 0 on tick 140, when the timer
   counts from 120 to 119; both players get control at 140 (E ctrl 1). var(1) is 6 for both from the tick the
   `holddown` command is first true (a tick or two after frame 3). Holding down without control in the intro moves
   no one: both stay in state 0, state type S. var(24) MatchNo 1, var(25) PalNo 1 for P1 and 2 for P2, var(26) WinKO
   and var(27) LoseKO 0, from tick 1.
2. **Tick 150:** P1's life 1000; P2's stays 3000 (5000 clamped).
3. **Tick 259, time over** (time 0, intro -1): finish 3, winteam 1, wintype 4 15 (P2's perfect: a full bar against
   1000 / 3000), effloss 1 0. var(20) Win 1, var(28) WinTime 1 and var(30) WinPerfect 1 for P2; var(21) Lose 1 and
   var(29) LoseTime 1 for P1; on ticks 259 to 262.
4. **Tick 262:** P1's life 3000. **Tick 263:** the decision reads both full bars: finish 4, winteam -1, wintype 4 4,
   effloss 0 0. var(22) DrawGame 1 for both from 263; Win, Lose, WinTime, LoseTime and WinPerfect 0 for both from 263.
5. **Tick 268** (intro -10): no wins (a draw). **Tick 285:** P2's life stays 3000 (the no-damage time).
6. **Tick 304:** control off for both (intro -46). **Tick 348** (intro -90): winpose 0, winwait 0, draws 1; both
   players go to 175, which goes on to 170 within the tick (vgover has no action 175): the E lines show state 170,
   anim 170, as in probe 51's run b.
7. **Tick 575:** intro -317, fade 1: the runtime's run stops there by name.
8. Stock, ours and the headless build write the same T, E, P and V lines.
9. Probe 51's five runs, headless, after the fixture's change: every line below the header equal to the stored slices.

## What each design row is for: the plant that must fail it

Each plant is in the runtime or the backend, and must fail probe 52 (in the forms named), and of probe 51's runs only
those named:

| Design row | Plant | Fails |
|---|---|---|
| LifeSet sets | emitted as a LifeAdd (the generated forms) | p52, plain and fallback (both 3000 from tick 150 on: a draw from 259) |
| LifeSet sets | the interpreter's `lifeSet` case dropped | p52, interpreter (P1 stays 3000: a draw from 259) |
| the maximum's clamp | no upper clamp | p52 only (P2 5000 from 150; P2 still wins after 263) |
| the no-damage time | the guard in `life_set` dropped | p52 (P2 100 from 285) and p51a (2997 from 280) |

## Left out, and why

- **LifeSet to 0 or less:** life 0 is a KO, a stop by name until KO is ported.
- **LifeAdd of 0:** IKEMEN GO returns at once; going on would add 0 and set the same life. The only difference is
  `receivedDmg`, which only the score reads and the runtime does not keep. Equivalent: no character can see it.
- **LifeAdd's minimum damage** (a value between -1 and 0 made -1): with vgover's defence of 200 the smallest damage,
  -1, becomes -0.5, which Go's `math.Round` takes to -1 as well, so the rule makes no difference here. It shows only
  with a defence above 200 (-1 / 3 rounds to 0). It stays unchecked in the port map.
- **LifeAdd's wrap guard** (a sum past int32): it needs a life near 2^31, which no character has. It stays unchecked
  in the port map, with that reason.

## Results

Run on 2026-12-15 after the page, the model's row, the input and the fixture were committed. Stock, ours and the
headless build write the same 1,800 T, E, P and V lines. Pins: stock `c92d567a8bc66efb`, ours `b151dc7ea4b140d4`,
headless `4fecc5220f59d12f`.

**Misses:** none. Item 1 left var(1)'s first tick open: it is 6 from tick 3 for both.

**The O line,** `p51-model.py p52 --trace` against the headless trace: ticks 0 to 575, 0 ticks and 0 fields differ.

**The E and W lines,** item by item, as expected for both players: control on at 140, off at 304; P1's life 1000 at
150 and 3000 at 262; P2's 3000 on every tick (150's 5000 clamped, 285's 100 ignored); Win, WinTime and WinPerfect 1
for P2 and Lose and LoseTime 1 for P1 on ticks 259 to 262; DrawGame 1 for both from 263, the others 0; both in state
170, anim 170, at 348; no crouch from the down held in the intro (state 0, type S throughout until 348). MatchNo 1,
PalNo 1 and 2, WinKO and LoseKO 0 from tick 1.

**Probe 51 after the fixture's change** (item 9): each of the five headless runs writes every line of its stored slice
again but the header's pin (`4fecc5220f59d12f`).

The slice is stored, every line of round 1 from tick 0 to 575: `traces/p52-tev.trace`. `TestTimeOverProbe` runs it in
the three forms, halting by name on tick 575: E 13,800, K 5,750, O 6,900, R 575, W 17,220 compared in each, 0 differ.

**The plants,** each run alone against probe 51's five runs and this one, each failing what the table names and no
more: LifeSet emitted as a LifeAdd fails p52 plain and fallback (156 values each); the interpreter's case dropped
fails p52 interpreter (156); no upper clamp fails p52 in each form (4,845); the guard in `life_set` dropped fails p52
(290 a form) and p51a (295 a form).


**Swaps and sweep.** `swaps.py` gains two swaps: LifeSet as LifeAdd in the interpreter, and LifeSet with no upper
clamp. Every swap on life (11 of the 524) fails a check. The sweep of `entity.gd` 263-302 and `controllers.gd`
97-121: 31 mutants, 20 caught, 11 survive, each one of the unchecked items above or in `docs/port-map.md` (LifeAdd's
value 0, the fraction made -1, the wrap guard, the reset of absolute and kill, life 0's stop by name).
