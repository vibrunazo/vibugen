# Probe 34's skips: which of Bola's refused units a world run may leave out, measured in IKEMEN GO

Milestone 1b step 5, its first part. The runtime's world cannot run Bola while the build refuses any unit Bola's run
reaches: every tick runs Bola's states -1, -2 and -3, and the attacks probe 34 performs run more. This page measures,
in IKEMEN GO, which of those units can be left out of probe 34's run without changing any line it writes. Those units
are the runtime's skip list (`compiler/backend-godot/testdata/bola-skips.txt`, generated, and only ever shorter); the
others cannot be left out, and the world run ends where the first of them acts, or the step ports it.

The reads the run needed first are ported before this measurement, with their four-way check and swaps: MoveContact,
MoveGuarded and MoveHit (27 of the 29 units of state -1 that read MoveContact are the ChangeStates that start Bola's
attacks), NumProj, NumPartner, and the redirects helper and target, which find no one while no helper or target
exists.

## How it is measured

`oracle/probes/bola-skips.py`, on stcommon-check.py's pattern. Probe 34's input (`p34.input`, as stored) runs with its
ours arm: Bola against vgcmd on vgbolagold's stage, vibugen's common states (`VG_STCOMMON`), the headless build, and
the command overlay of probe 34 (`p34-names.txt`). `reference` runs Bola as it is. `measure` takes the candidates out
of a copy of Bola, all at once, and runs again: the candidates are the units the census (TestBolaRatchet, every
reason) refuses in a state the reference run enters, with the round start's 5900, 190 and 191 and the states -1, -2
and -3. If any line differs, it halves the set until it has the units that change the run, each alone. A last run
takes out, at once, every unit left, and must equal the reference.

A run equals the reference when every line of the trace (`T`, `E`, `W`, `G`, `P`, `X` and the rest) and every line of
the command states is the same, both players. A controller is taken out from its `[State]` header to the next header;
a Statedef's `juggle` by its line. A unit whose text is not found, a run that fails or writes no trace, is invalid,
never a result.

Planted, to show the measurement can fail:
- `plant bola.cmd:1153`: state -1's ChangeState into state 200 (the stand light punch, which the run performs),
  taken out alone, differs.
- One candidate added to `measure`'s: `ss.sts:1709`, state -3's VarSet of var(27) (the anti-combo maximum,
  `floor(350 + life/5 + var(20)*100)` on every tick of round state 2), a controller the build writes. Nothing in this
  run reads var(27): state -3 compares it with var(25), the anti-combo timer, which a hit sets, and var(26), and both
  stay 0. So it changes the run on `W` lines alone, from the first tick of round state 2, and measure must find it
  alone; if it does not, no list is written.

## Expected, written before the run

**The ours arm against stock.** The reference run's `T`, `E`, `P` and `V` lines equal the stored stock run
(`p34/p34.trace`, made with the release's common states) on every tick, and its command states equal `p34/p34.cmds`:
vibugen's common states equal the release's for Bola (probe 41), and probe 34 enters no common state the file does
not hold. (Read: the states P1 enters are on the stored run's `E` lines: 0, 10, 11, 12, 20, 40, 50, 52, 100, 105,
106, 191 and Bola's own.)

**The candidates** (read in the census at the commit of the ports): about 131 units, in 23 states and -1, -2 and -3.
For each kind, whether it may be left out, why, and what the measurement cannot see:

| Kind | Expected | Why | What no trace line reads |
|---|---|---|---|
| DisplayToClipboard, ClearClipboard (25, state -2) | may | debug text, read by nothing a state does | the clipboard's text |
| PlaySnd (20) | may | a sound, read by nothing a state does | the sound |
| HitDef (10), the Statedef's juggle (8), NotHitBy, HitBy, AttackMulSet, AssertSpecial nojugglecheck | may | P2 has no box, so no hit lands and nothing reads what they set | the HitDef's and the juggle's own values, read only by a hit |
| AfterImage (3), PalFX, AllPalFX, BGPalFX | may if no line draws them | drawing only; the headless observer's `F` lines show the palette effect a PalFX sets, so PalFX and AllPalFX differ where they fire | the after-image, the background's palette |
| SuperPause, Pause | may, as far as they never fire | a pause needs power; P1's starts at 0 and probe 34's page records no pause | |
| Projectile (state 1210) | **cannot** | its projectile lives from tick 416 to 435 (the stored run's 20 `P` lines) | |
| PosSet x, ScreenBound, PlayerPush, Width (states 1700, 1220) | PosSet x **cannot** (P1's x jumps by about 150 a tick from tick 1487); the others may, if what they change is not on a line | | the screen bound, the push flag, the width where no line reads it |
| Helper (4, states -2 and 1210) | may if none fires (the stored run has no helper) | | |
| VarRandom (5), Random (2) | cannot where they fire: the draw moves the generator (`G`) and sets a variable (`W`) | | |
| MakeDust (state 440) | **cannot** if it fires: its dust is an explod (`X`) | | |
| LifeAdd, PowerAdd and Helper of state -1 (6, behind `NumHelper(9000)`) | may | no helper exists, so their triggers are false | |
| The others: a controller whose trigger reads what is not ported (HitFall, GetHitVar, ProjContactTime, ProjHitTime, PalNo, Const size.*, RoundNo, MatchNo, IsHomeTeam, Win, P2Name, AuthorName, HitCount, UniqHitCount, Pos x, CallerArgs, Flags) | not predicted, unit by unit | each may be left out only where its controller never acts in this run; state 190's intro ChangeStates read P2's name and the author's, and one of them acts | |

In all: more than 100 may be left out; Projectile, PosSet x and one of state 190's ChangeStates at least cannot.
