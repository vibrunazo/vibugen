# Probe 34's skips: which of Bola's refused units a world run may leave out, measured in IKEMEN GO

**Over since 2026-12-31:** the build refuses none of Bola's units, so the list and the script that measured it, `bola-skips.py`, are gone. What
follows is how it was while there were some.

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

## Results

Run on 2026-12-14, after the page, the script and the census's output were committed (the reads' commit itself
waited for a full run; the census was written from that tree).

**The ours arm against stock: held.** The reference run's `T`, `E` and `P` lines equal the stored stock run on all
7,460, and its command states equal `p34/p34.cmds` on all 4,960 lines. (The stock run stores no `V` lines.)

**The plants: both caught as written.**
- `plant bola.cmd:1153`: 11,197 lines differ, the first on tick 1246, in the window that performs the stand light
  punch.
- `ss.sts:1709`, found by `measure` alone: 4,336 lines differ from tick 312, round state 2's first tick, and only
  the variables: field 26 of the `E` lines (the variable hash) and field 7 of the `W` lines.

**The measurement.** States run: -3, -2, -1, 0, 10, 11, 12, 20, 40, 50, 52, 100, 105, 106, 190, 191, 200, 210, 230,
240, 430, 440, 1000, 1100, 1210, 1220, 1700 and 5900; 135 candidates and the plant. 115 may be left out (all of
them out at once, the run equals the reference); 20 cannot, each alone; no set changes the run only together; 104
runs. `compiler/backend-godot/testdata/bola-skips.txt` holds the 115.

Each of the 20, run alone, and the lines it changes (a line-by-line diff of the trace):

| Unit | State | What | Lines it changes |
|---|---|---|---|
| `especial.sts:61`, `:114`, `:410`, `:581`, `:884` | 1000, 1100, 1210, 1220, 1700 | PlaySnd | its `Z snd` lines only (the headless observer writes one per sound played) |
| `ss.sts:1963` | -3 | PlaySnd, whose channel is `0*(var(9) := 15)`, when a state starts: 40, a landing (anim 47), 105, an attack | its `Z snd` lines, and var(9) (`E`, `W`) |
| `ss.sts:274`, `:281`, `:1036`, `:1165` | -2 | VarRandom, every tick | the generator (`G`), variables, and from there the run |
| `ss.sts:1945` | -3 | VarSet reading Random | the same |
| `intro.sts:36` | 190 | ChangeState into `191 + floor(random*.002)` | the generator and the round's start |
| `intro.sts:53` | 191 | AssertSpecial Intro (flag_g) | the round's start (`T` from tick 140) |
| `especial.sts:383` | 1210 | Projectile | its `P` and `J` lines |
| `especial.sts:368`, `:375` | 1210 | PalFX, AllPalFX | the palette effects (`L`; `F` and the `E` and `W` fields that carry them) |
| `especial.sts:588` | 1220 | Width | `T` and `E` on 12 ticks |
| `normal.sts:898` | 440 | MakeDust | its explods (`X`) |
| `especial.sts:867`, `:873` | 1700 | ScreenBound, PosSet x | the camera and P1's position, and from there the run |

**What differs from the expectation.**
- **PlaySnd cannot be left out where it plays**, against "may": the headless observer writes each sound as a `Z snd`
  line, which the measurement reads. The 14 PlaySnds that never play in this run may. And state -3's PlaySnd also
  assigns var(9) in its channel parameter.
- **VarRandom and Random cannot**, as expected where they fire; state -2's four fire every tick.
- **State 190's ChangeState that cannot is the Random one**, not one reading P2's or the author's name (those three
  may: none acts against vgcmd).
- **State 191's AssertSpecial Intro cannot**: it holds the round's start, which the page did not name.
- AfterImage, BGPalFX, SuperPause, Pause, Helper, HitDef, NotHitBy, HitBy, AttackMulSet and the juggle may, as
  expected; PlayerPush may.

**For the world run (probe 43, movement only)**: of the 20, those in states it runs are state -2's four VarRandoms
and state -3's Random VarSet (every tick), state -3's PlaySnd (on jumps, landings and the hop back), state 190's
Random ChangeState and state 191's AssertSpecial Intro (the round's start). The world cannot run probe 43 to its end
until the generator with VarRandom and Random, PlaySnd's parameters, and the Intro flag are ported, or the run is
cut to before the first of them acts.

## Later: the list's claim on Bola's own wins (2026-12-16)

Probe 53's run b (Bola against Bola, P1 winning by time over) is the first run Bola wins. There state -2's BGPalFX
(`ss.sts` 1556), on the list, changes the F lines (the background's palette effect while var(15), which Bola's win
counts up, is 1 to 5): 369 lines, all F, every other line and the command states equal. By the orchestrator's ruling
it stays, marked "F only" in the list, whose claim is now "no line the runtime compares": the runtime compares no F
line until the PalFX family (1d). `bola-skips.py check` fails on any differing line of another letter, and on any
line at all with the marked entries kept in. Two entries were added by ruling, marked "by name": Bola's NotHitBy in
its poses 170 and 182, skipped in probe builds until hits (`p53-movement.md`).

## Later: the palette effects compared (1d.2b, 2026-12-24)

The runtime has PalFX, AllPalFX, BGPalFX and AfterImage, and its tests compare the L and F lines. The five units of the list they
alone kept there have left it (46 to 41): the three AfterImages, state -2's PalFX and its BGPalFX, the one entry marked "F only".
So the list's claim is "no line of the run" again, and `bola-skips.py check` allows none.
