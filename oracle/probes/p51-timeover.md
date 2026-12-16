# Probe 51: the round's end by time over

Milestone 1b step 7, stop B. From the round's timer running out to the round's fade-out: the decision on time over,
the win types, the wins and draws, the wait for round state 4, the win and lose poses, and the triggers that read
them, Win, Lose, DrawGame, WinTime, LoseTime, WinPerfect, MatchOver, MatchNo, with WinKO and LoseKO read as false
(no KO). LifeAdd and LifeSet are ported with it, to end a round with unequal life without hits, and each player's
palette now comes from the run (P2's was 1 where the oracle's is 2). The next round, the match's end, the fade-out's
start, the win-pose skip and AssertSpecial's roundnotover stop the runtime's run by name.

## What IKEMEN GO does, read

- **The timer** counts at intro 0 unless the timerfreeze flag is set (system.go 3318-3323), the flag the characters
  asserted on the tick before (cleared at 2858-2859, after stepRoundState). It stops once intro is below 0. The
  pin's round time is 99 counts of 60 ticks, 5940 (main.lua 965 and 1064, `setRoundTime`, script.go 6787-6798, with
  LegacyTime off); `-time N` makes it N times 60 (main.lua 1020-1021).
- **roundEndDecision** (system.go 3495-3626) runs on every tick from intro 0 until `roundEnded()`, intro below
  -over.hittime (1796-1798), with the lives the characters left on the tick before. On time over (the timer at 0) it
  sets both win types to Time; it compares each side's life over its maximum, in float32, as round(l * 1000), and
  also as whether each is a full bar, so that a full bar never ties a short one that rounds to it; the winner's win
  type becomes perfect (every life of its side at its maximum) or else clutch (each at most clutch.threshold percent
  of it, 10: IKEMEN GO's default, fightscreen.go 3186, which the release does not set); the finish is FT_TO (3), or
  FT_TODraw (4) for a draw, with winTeam the winning side or -1; each side's effective loss is the loser's, or for a
  draw whether its draws have reached its draw limit (maxDrawsReached, 1904-1907). A KO is not modelled: life 0
  stops the runtime's run by name.
- **After the round's end** (system.go 3326-3492), in the same tick and each tick after, intro steps down by one. At
  -over.hittime (-10) the winners' wins count. A button once winposetime is below 0 skips to the fade-out's start.
  At rs4t - 1 (rs4t is -over.waittime, -45), while winwaittime lasts, a player not standing idle with control (and
  not yet in a win or lose pose) holds intro at rs4t; once none holds it, control is taken from every player. Below
  rs4t winposetime counts down from over.wintime (45); at 0 a round with no winner counts a draw and winwaittime is
  set to 0; from then each player alive, fighting, not in a hit pause and not yet posed is sent to 180 (win), 170
  (lose) or 175 (neither), and marked so that it is sent once. winwaittime, over.forcewintime (900, fixed in
  IKEMEN GO) at the round's start, counts down on every tick after the round's end. The fade-out starts at
  rs4t - 2 - max(over.time, the fade's duration) + the fade's duration: 300 and 30 give -317.
- **The characters in round states 3 and 4:** power does not change once intro is below 0 (`setPower`, char.go
  8796-8801); the hard-coded jump is blocked while intro is between -over.waittime and 0 (11747); life does not change
  from -over.hittime to -over.waittime (`roundNoDamage`, system.go 1801-1803, read in `lifeSet`, char.go 8738-8741);
  the over flag is cleared each tick while the round has not ended (12246-12248).
- **LifeAdd** (bytecode.go 10082-10106, compiled in the order absolute, kill, value: compiler_functions.go
  3197-3216): a heal by a MUGEN character is made absolute; otherwise the value is divided by `finalDefense` (data.
  defence / 100, in float32, recomputed each tick in `Char.update`, char.go 12424-12428; 1.0 before the first tick),
  rounded, at least 1 of damage, and without kill the life stays at 1 (char.go 8698-8736). **LifeSet** clamps to 0 and
  the maximum (8738-8744).
- **The triggers** (char.go 5427-5429, 5624-5637, 6357-6374; system.go 1629-1633): Win is winTeam equal to the side,
  Lose the other side; DrawGame is round state 3 or more with winTeam -1; WinTime and LoseTime add finish FT_TO,
  WinKO and LoseKO finish FT_KO; WinPerfect is a win with a perfect win type; MatchOver is a side's wins at its
  required wins (above 0). WinSpecial, WinHyper and WinClutch are IKEMEN GO's own: the build refuses them by name.
- **The palette:** main.lua (975-989) gives a side its `-pN.color` (or `.pal`); `Char.loadPalettes` (char.go
  4530-4551) keeps the number if the character has that palette, else takes the first it has, else 1.

## Seen before this page

The headless observer's O line (`spikes/s2/driver/s2_observe.go`) was added and the stored scenarios p49a, b, c and
p50 rerun on it before this page: stock, ours and the headless build write the same T, E, P and V lines (990, 1,140,
990, 600), and their O lines were looked at. Only intro and time change in them; the pin's round time shows there
as `maxtime 5940` on every tick (run), the wins needed as `matchwins 2 2`, the draws allowed as `maxdraws 1 1`, the
palettes asked as `asked 1 2` and the palettes had as `pal 1 1` (vgintro and vgvrs have no palette, so P2 falls back
to 1). `p51-model.py`'s start, run against those O lines (run): p49b (its flag ticks 0 to 149) every field of ticks
0 to 379, 0 differ; p50 every field of ticks 0 to 199, 0 differ. The observer's commit regenerated the three slices
the full run makes again (p12, p15, p30), each in its pin line only.

## The fixture

`tests/synthetic-fixtures/vgover`: vgintro's constants with life 3000 and defence 200, its blank actions with 170 and
180 (no 175), the shared clean-room sprites for two palettes, and a state -2 that:
- reads which run it is from the button both controllers press on frames 3 to 8 (a, b, c, x or y: var(1) 1 to 5);
- writes on every tick, for each player, Win, Lose, DrawGame, MatchOver, MatchNo, PalNo, WinKO, LoseKO, WinTime,
  LoseTime, WinPerfect and RoundState into var(20) to var(31), inside the E line's variable hash (var(0..59)), so
  that stock's run checks them;
- changes life and power, asserts timerfreeze or takes P1 out of control on given game times (a controller on game
  time g runs on tick g).

Its state 1000 stands without control; its 180 is the win pose. The common states 170 and 175 are the release's in
stock and vibugen's (`common/vibugen-common.cns`, new) in ours.

## Runs

vgover on both sides, the release's stage, the pin; three arms each (stock; ours, `VG_STCOMMON=common/vibugen-common.cns`;
the headless build with ours). Every run is given `-time 2 -p1.color 1 -p2.color 2`, run e also `-rounds 1`:

```bash
env VG_CHARS=tests/synthetic-fixtures/vgover bash oracle/run.sh <release> <run> oracle/probes/p51a.input <out> \
  -p1 vgover/vgover.def -p2 vgover/vgover.def -p1.color 1 -p2.color 2 -time 2
```

| Run | Input | Flags | O's inputs | What it is for |
|---|---|---|---|---|
| a | `p51a.input`, button a; P1 up on frames 280-282 | `-time 2` | maxtime 120, matchwins 2 2, maxdraws 1 1, asked 1 2 | a perfect by the guard; power and life ignored after the round's end; the jump blocked |
| b | `p51b.input`, button b | `-time 2` | as a | a draw by rounding; the draw's 175 going on to 170; a heal made absolute |
| c | `p51c.input`, button c | `-time 2` | as a | the timer held 30 ticks; a clutch for side 2; LifeAdd without kill |
| d | `p51d.input`, button x | `-time 2` | as a | P1 never ready: round state 4 waits for over.forcewintime; the winner changing while the end is decided |
| e | `p51e.input`, button y; P1 z on frame 360 | `-time 2 -rounds 1` | maxtime 120, matchwins 1 1, maxdraws 1 1, asked 1 2 | MatchOver true; the win poses skipped |

The model's command: `python oracle/probes/p51-model.py <a..e> --trace <trace>`.

## Expected, written before the runs

The O line is given on every tick by `p51-model.py` (every field, every tick, up to the fade-out's start); below are
its transitions and what the E and W lines show. pal is `1 2` on every tick of every run: vgover has both palettes.
WT_Time is 4, a perfect Time win 15, a clutch Time win 23.

**Every run, before the round's end:** intro 80 on tick 0, the countdown held at ctrl.time (50) for the fight call,
intro 0 on tick 140, when the timer counts from 120 to 119. Players get control at 140 (E ctrl 1). winpose 45,
winwait 900, finish 0, winteam -1, wintype 0 0, wins 0 0, draws 0, effloss 0 0, fade 0. var(24) MatchNo 1 and
var(25) PalNo 1 for P1 and 2 for P2 on every tick; var(26) WinKO and var(27) LoseKO 0 on every tick.

1. **Run a.** P2's life 2999 from tick 150 (-2 / 2), P1's power 100 from 200. Time over on tick 259 (time 0, intro
   -1): finish 3, winteam 0, wintype 15 4 (perfect: 3000 and 2999 round to the same thousandth, but only P1 is a full
   bar), effloss 0 1. var(20) Win 1, var(28) WinTime 1 and var(30) WinPerfect 1 for P1, var(21) Lose 1 and var(29)
   LoseTime 1 for P2, from tick 259. P1's power stays 100 at tick 270 (+500 ignored); P2's life stays 2999 at tick 280
   (in the no-damage time); P1 stays in state 0 on ticks 280 to 282 (up held, the jump blocked). wins 1 0 on tick 268.
   Control off for both on tick 304 (intro -46, winpose 44). Tick 348 (intro -90): winpose 0, winwait 0; P1 in 180,
   P2 in 170 (anims 180 and 170). Tick 575: intro -317, fade 1: the runtime's run stops there by name.
2. **Run b.** P1 2996 from tick 150; P2 2990 at 150, 2997 from 160 (+7 made absolute). Time over on 259: finish 4,
   winteam -1, wintype 4 4, effloss 0 0; var(22) DrawGame 1 for both from 259, Win and Lose 0 throughout. No wins.
   Tick 348: draws 1; both players in 175, which goes on to 170 within the tick (no action 175): the E line shows 170,
   anim 170. Fade on 575.
3. **Run c.** P1's life 1 from tick 150 (no kill), P2's 299 (-5402 / 2). The timer holds at 59 on ticks 200 to 230
   (P1 asserts timerfreeze on 200 to 229, read a tick late), and reaches 0 on tick 289: finish 3, winteam 1, wintype 4
   23 (P2's clutch: 299 is at most 300), effloss 1 0. Win, WinTime for P2 and Lose, LoseTime for P1 from 289;
   WinPerfect 0. wins 0 1 on 298; control off on 334; tick 378: P2 in 180, P1 in 170. Fade on 605.
4. **Run d.** P2 2800 from tick 150. P1 in state 1000 without control from tick 250. Time over on 259: P1 wins
   (winteam 0, wintype 15 4, effloss 0 1) on ticks 259 to 262; P1 drops to 2500 on tick 262, and from tick 263 P2 wins
   (winteam 1, wintype 4 4, effloss 1 0; Win and WinTime move to P2, Lose and LoseTime to P1, P1's WinPerfect back to
   0). wins 0 1 on 268. From tick 303 intro is held at -45 (round state 3) on every tick while P1 is not ready, until
   winwaittime reaches 0 on tick 1158; P2 keeps control through the hold. Tick 1159: intro -46, control off,
   winpose 44. Tick 1203: P1 (from 1000) in 170, P2 in 180. Fade on 1430.
5. **Run e.** P2 2700 from tick 150. Time over on 259 as in a (P1's perfect); wins 1 0 on 268, and var(23)
   MatchOver 1 for both from tick 268 (one win needed). Tick 348: P1 in 180, P2 in 170. Tick 360: P1's z skips the
   poses: intro -317, fade 1, winpose -12; the runtime's run stops there by name.
6. **Every run:** stock, ours and the headless build write the same T, E, P and V lines.

Where a run differs from an item, the page says so and why before anything is built on it.

## What each design row is for: the plant that must fail it

Each plant is in the runtime (or vibugen's common states), and must fail the run named and no other:

| Design row | Plant | Fails |
|---|---|---|
| the perfect guard (a full bar against a short one) | the full-bar comparison dropped | a only (a draw) |
| the rounding to a thousandth | lives compared exactly | b only (P2 wins) |
| 175 going on to 170 | 175's ChangeState dropped | b only |
| the rs4 wait for readiness | readiness ignored | d only |
| over.forcewintime ending the wait | winwaittime ignored by the wait | d only (held to the run's end) |
| timerfreeze | the timer counted under the flag | c only |
| the decision on every tick to -over.hittime | decided once | d only |
| clutch | the clutch check dropped | c only (wintype 4 4) |
| a heal made absolute | not made absolute | b only (P2 2994) |
| LifeAdd's division by the defence | not divided | a (2998), b (2992), c (life 0: the KO stop) |
| kill = 0 | kill ignored | c only (the KO stop) |
| absolute | ignored | b, d, e (c's -10000 still ends at 1 without kill) |
| no damage from -10 to -45 | life changed there | a only (2997) |
| power after the round | changed | a only (600) |
| the jump blocked in round state 3 | not blocked | none: a misreading, see below |
| `-rounds 1` (matchwins, an input) | the default read | e only (MatchOver 0) |
| `-time 2` (maxtime, an input) | the default read | every run |
| the asked palette (an input) | ignored, every player 1 | every run (pal, var(25)) |
| the palette's fallback | the asked number kept | p50 (var(3104) 2 for P2) |
| the win-pose skip | no stop | e only |
| the poses sent once | sent on every tick | every run (state time) |

## The oracle's reach: what stock checks and what rests on the headless build

Stock writes the T, E, P and V lines. Through vgover's variables in the E line's hash it checks Win, Lose, DrawGame,
WinTime, LoseTime, WinPerfect, MatchOver, MatchNo, PalNo and RoundState on every tick; with them, winteam, finish,
pal, and the perfect win type. TimeRemaining is IKEMEN GO's own and refused by the scope check, so vgover does not
read it: **the timer rests on the headless build's O line**, plus what stock does see of it, the tick round state 2
becomes 3 and Win, Lose or DrawGame change, which the timer's 0 causes. **Resting on the headless build's reading
alone:** intro (beyond the round state it gives), winpose, winwait, effloss, fade and draws; the wins (but MatchOver
in run e); the clutch and the non-perfect win types (WinClutch is IKEMEN GO's own).

## Left out of the runtime's runs

- **NotHitBy in the common states 170 and 175.** vibugen's common file keeps it, as the file is what IKEMEN GO runs in
  the ours arm and what a character gets; the runtime's probe builds skip that controller by name (`commonSkip`, as
  5900's RemapPal), because a hit stops the run in 1b and nothing reads the flag. It is ported with its reader, with
  hits, in 1c. A character's own NotHitBy stays refused.

## What `-time 2` cannot show, and what no run reaches

`-time 2` shortens only the fight before the time over; nothing in this scope needs more of it. No run reaches: the
draw limit (maxDrawsReached matters only after a draw is counted, which happens after the last decision; and the
pin's maxdraws, 1, is also the World's default, so an ignored maxdraws input is equivalent here); a hit pause or a KO
at the poses (no hits: a hit stops the run); a character with no win state 180; the fade-out after its start, the
next round and the match's end (stops by name); roundnotover (refused by the build); the over flag's clear in
actionFinish for a player already posed while the round has not ended (the poses come after it has).

## Results

Run on 2026-12-15 after the page, the model, the inputs and the fixture were committed. In each run stock, ours and
the headless build write the same T, E, P and V lines (a 1,800, b 1,800, c 1,920, d 4,380, e 1,173). Pins, the same
for every run (a pin hashes the files, not the input or the flags): stock `38f09cf8e590d4ab`, ours `7f8cfd3a848b4ae8`,
headless `a54e6dbf7f7517c8`.

**Misses.** One, in the page's wording, none in a prediction: MatchNo, PalNo, WinKO and LoseKO are in their variables
from tick 1, not on every tick: on tick 0 the variables are empty, as vibugen's (and the release's) 5900 clears them
then, which the fixture's own section already says. The model's comparison first reported 5 ticks of run c as
differing; the cause was the comparison, not the model: run c's input goes on past its round's end, the round 2 ticks
count from 0 again, and the parser had taken them for round 1's. It now reads round 1 only (the T line's round field).

**The O line,** `p51-model.py --trace` against each headless trace: every field of every tick, 0 differ in all five
(a ticks 0 to 575, b 0 to 575, c 0 to 605, d 0 to 1430, e 0 to 360), and again 0 on p49b and p50. Two plants in the
model fail it: clutch.threshold 9 (run c, 317 ticks), over.forcewintime 899 (run d, every tick).

**The E and W lines,** item by item, as expected for both players:
- a: P2 2999 from tick 150; P1's power 100 from 200, unchanged at 270; P2 still 2999 at 280; P1 in state 0 through
  ticks 280 to 282 (up held); control on at 140, off at 304; 180 and 170 at 348. Win, WinTime, WinPerfect 1 for P1
  and Lose, LoseTime 1 for P2 from tick 259.
- b: 2996 and 2990 at 150, 2997 at 160; DrawGame 1 for both from 259; both in 170 at 348, anim 170.
- c: 1 and 299 at 150; P2's Win and WinTime, P1's Lose and LoseTime from 289; control off at 334; P1 170, P2 180 at
  378.
- d: P2 2800 at 150; P1 in 1000 without control from 250, 2500 at 262; Win and WinTime with P1 on 259 to 262, with P2
  from 263 (P1's WinPerfect back to 0); P2's control on until 1159; P1 170, P2 180 at 1203.
- e: P2 2700 at 150; MatchOver 1 for both from 268; 180 and 170 at 348.

Every run's MatchNo is 1, PalNo 1 for P1 and 2 for P2, WinKO and LoseKO 0, from tick 1.

**A design row misread.** The page has run a's up press, in round state 3, show the jump blocked there (char.go
11747). It cannot: on time over `Char.inputWait` (char.go 9297-9312) holds every player's commands from the timer's 0,
resetting their buffers each tick without stepping them (commandUpdate, 13280-13284), so no up press reaches the jump
key at all. Run a shows P1 staying in state 0, as expected, but for that reason; the plant "not blocked" fails no run,
and the block stays unchecked until a KO ends a round (a KO does not start the input wait before over.waittime).

The slices are stored, every line of round 1 from tick 0 to the tick the runtime stops on (the fade-out's start, or
run e's skip): `traces/p51a-tev.trace` to `p51e-tev.trace`, 3.9 MB in all.
