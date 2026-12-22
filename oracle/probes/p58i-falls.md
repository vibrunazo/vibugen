# Probe 58i: what probe 58 left unread

Written before its runs (2026-12-21). Probe 58's sweep left 86 of 208 deletions alive, and two planted errors survived
the review: the get-up's `state_time >= 1` as `>= 0`, and the fall count never counted. Most are values the fixture
`vgfall` leaves at their default, or branches no run enters. This probe gives them a run.

**Found before any run, by compiling the fixture:** the backend refuses `air.type`, `air.animtype` and `fall.animtype`
wherever a HitDef writes them ("the expression form Flags"): the falls' step counted them as ported, but their values
are packed flags and only `ground.type` and `animtype` were written as such. The generated forms could never emit them;
the interpreter reads them. They are written as the other two now, and the HitDef storage check compares every fall
parameter with IKEMEN GO's (vghd's states 205 and 206): 0 of 931 fields differ in each form. What the values do is
still this probe's.

## What stays unread, and why

Read in the scope table and in the source, not run:

- **`forcecrouch`, `fall.zvelocity`, `down.recover`, `down.recovertime`** (HitDef) and **GetHitVar's `fall.time`,
  `down.recover`, `down.recovertime`** are IKEMEN GO's own, refused by the scope check (plan D11). No compiled character
  reaches the runtime's lines for them (state_runner.gd 288 and 289, the z velocity lines of entity.gd, exp.gd 684, 692
  and 694). MugenVersion's minor part (exp.gd 676) is read by no line of vibugen's common file, the only file that may.
- **`fall.kill`** waits for the KO (step 1c.3), which ports the parameter.
- **The guard's, the ReversalDef's, the hit's EnvShake's and `p2getp1state`'s stops** wait for their steps.

## The fixture

`vgfalli` (new, MUGEN 1.0): vgfall's art, body, commands and constants, but `air.gethit.airrecover.add = 0, 1`,
`down.gethit.offset = 4, 9`, and an action 5030 that ends after 8 ticks. `vgfalli09` is older than 1.0, `vgfalliik` an
IKEMEN GO character, `vgfallq` has `liedown.time = 0`. Both players are the same character. The run is a number, 0 to
15, by the buttons a (1), b (2), c (4) and s (8) both press in the intro. P2's -2 writes what the hit gave it into
var(10) to var(18) and fvar(0) each tick; its own state 0 writes 1 plus the fall flag into var(20) on its first tick;
P1's var(21) is MoveHit. Each run: stock against the headless build with vibugen's common states on the T and E lines,
then the three forms against the headless trace.

## The runs, with what is expected

Ticks are worked out from probe 58's traces and the velocities (y after n moves from 5030's first tick, 211:
`v n + 0.35 n (n - 1) / 2`), read from the source named. A tick marked "about" is not worked out to the tick.

- **a (0). Every fall parameter.** `ground.velocity = -3, -8`, `animtype = light`, `air.animtype = medium`,
  `fall.animtype = hard`, `fall.xvelocity = 1.5`, `fall.yvelocity = -5`, `fall.recover = 0`, `fall.damage = 20`; P2 holds
  x from 205. Expected: var(10) 2 (a fall's animation type, gethitAnimtype 7879), var(11) 0, var(13) 20, fvar(0) -5. No
  recovery though x is held. 5030 on 211, 5050 by 232, 5100 on 261, its damage on its time 3, 264: 20 through the
  fall's defence (1.5) is 13, so life 950 to 937, and var(13) 0 after. 5101 on 267 with velocity 1.5, -5.
- **b (1). A late recovery.** `fall.recover = 1`, `fall.recovertime = 50`, y velocity -8; P2 holds x from 205. The fall
  time counts from 201, the shake included (12097-12099), so CanRecover holds first on 251 (the default 4 would give
  5210 on 232): 5210 on 251 with y velocity 6. On 255: 6 times 0.2, plus 1, plus 0.35: 2.55.
- **b09. The same, older than 1.0.** On 255: 2.2, halved 1.1, above -3 so -0.9, above -2 so -1.9, plus 0.35: -1.55. All
  three adjustments run. And no PosFreeze on 252 to 254.
- **r (1). 5200 held.** As b, x from input frame 259 on. P2 falls through y -20 to 10 in 255 to 258: it enters 5200
  there, stays at least one tick in it, and lands in 5201 when y reaches 10 (259).
- **c (2). In the air, no fall.** P2 in state 600 (type A, y -20) is hit with `air.type = low`, `ground.type = high`,
  `air.animtype = back`, `animtype = light`, `fall = 0`. Expected: 5020 on 200, var(17) 2, var(10) 3, animation 5030;
  5030 on 211; 5035 when its 8 ticks are over (the first run to enter it), 5040 when 5035's 5 are, or at the hit's end
  on 232; 52 on 235. var(16) 0 throughout.
- **d (3). In the air, a fall for the air alone.** `fall = 0`, `air.fall = 1`, `fall.animtype = medium`,
  `air.animtype = hard`. Expected: var(16) 1, var(10) 1; 5050, 5100, 5101, 5110.
- **e (4). `air.type = none`.** The result is -1 (10881-10891): P2 stays in 600 with life 1000 (the damage needs 1,
  11343), P1 has no hitpause (13624-13625), var(21) not 0.
- **f (5). `forcenofall`.** The launch of 300, then a hit on the falling P2 two ticks after 5050 is seen, with
  `fall = 0` and `forcenofall = 1`. Expected: var(16) goes from 1 to 0; 5020, 5030, 5035, 5040, 52, never 5100.
- **g (6). Lying, thrown up, with a bounce.** Five ticks after P2 is seen in 5110 (283): `down.velocity = -2, -5`,
  `down.bounce = 1`, `fall.xvelocity = -1`, `fall.yvelocity = -3`. Expected: 5080 on 283; the down hit's offset once, P2 4
  toward P1's side by its facing and 9 down, on 284; 5030 (not 5081) on 294; 5100 on about 327; var(15) 2; 5101 with
  velocity -1, -3; and in 5110 only half the time left: 26 or 27 ticks, not 60.
- **o (15). The same with `down.bounce = 0`.** fvar(0) 0: 5100 goes to 5110 in one tick with no 5101. 5100 never has
  a time 1, so the count stays 1 and the time left is not halved.
- **h (7). Three falls.** As g, ten ticks after each of the first two times P2 is seen in 5110; the third time, two
  ticks after. The time left is 48, 24 after the second fall, 12 at the third hit, 6 after the third fall: 10 or less,
  so NotHitBy's slot 0 is set (12393-12396). Expected: var(15) 3; the last attack, `hitflag = MAFD` as the others, misses,
  and P2 goes to 5120 about 6 ticks after it lay down.
- **i (8). A hit on the bounce.** Three ticks after P2 is seen in 5101 (260), y not 0: `air.velocity = -4, -5`, not
  `down.velocity = -1, -1`. Expected: 5020 (not 5080) on 260, no offset, 5030 on 271 with velocity -4, -5.
- **j (9). Cornered, in the air; k (10). Cornered, lying.** Both walk right from 150 to 400 as probe 55's g2.
  `ground.`, `air.` and `down.cornerpush.veloff` are -2, -6 and -9. Expected: in j, P1 moves back from 429 by 6, 4.2,
  2.94, 2.058, 1.4406 and 1.00842; in k, from the end of its hitpause, by 9, 6.3, 4.41, 3.087, 2.1609, 1.51263 and 1.058841.
- **l (11). HitFallSet.** On 150 P2, nobody's target, sets value 1, xvel 3 and yvel -2: value ends the parameters
  (11209-11211), so the flag is set for the tick (var(16) 1 on 150, 0 on 151) and fvar(0) does not become -2. Hit on 200
  with no fall: in 5030, yvel -7 alone (time 2) leaves var(16) 0; value 1 and xvel 2 (time 4) make it a fall, with fvar(0)
  still -7. 5101 has velocity 2, -7. Hit on 500 with a fall and `fall.xvelocity = 1`: value 1 alone changes neither
  velocity (5101: 1, -4.5). Hit on 800, value 0 in 5050: P2 no longer counts as falling, and the attack of 840 with no F
  lands, where run g of probe 58 missed. Each time 5120 ends, var(20) is 2: 5120's HitFallSet, read by state 0.
- **m (12) and mik. A juggle cost left over.** P1 enters a state of `juggle = 14` that hits nothing, a tick of move type
  I, then an attack that gives no cost, on a P2 with 13 points left. Expected: in m the cost is still 14 and the attack
  is refused; in mik, an IKEMEN GO character, the idle tick puts it to 0 (12147-12153) and the attack lands.
- **n (13). The fast recovery.** P2, lying, presses a, and ten ticks later its back. Each press takes 1 to half of the
  time left, by one draw of the random stream (12658-12668): the generator moves twice, and 5120 comes before 337.
- **p (14). A second hit pause.** P1's state 480 changes to 481 from controller index 1 inside its hit pause; 481's
  controller of index 1 (`ignorehitpause`) counts in var(30). Expected: no count in the first hit pause after the
  change, one each tick after it, and one each tick of 481's own hit pause.
- **q (13, vgfallq). Nothing to wait for.** `liedown.time = 0`: 5110 on 277 is held for one tick, 5120 on 278 (12021).

## Plants, against these runs

The get-up at `>= 0` (q), the fall count not counted (g, h), each surviving line of the sweep's list (the 86, by
`--only`), and in the generated forms each fall parameter's line in the emitted HitDef.

## Results in IKEMEN GO, 2026-12-21, after 341d1ca

Twenty runs (341d1ca's "nineteen" miscounts them), stock and the headless build with vibugen's common states, with
the page's variables traced: the same T, E and V lines on every tick of every run, but for the E line's explod count
(probe 58's known difference: IKEMEN GO's 5100 and 5201 make an explod, vibugen's do not until 1d). No HitDef of the
fixture gives a key twice.

**Held as predicted**: a, b, b09, c, d, e, h, i, j, k, l, n, o, p, q, and g but for its x (below). To the tick and the
value, among them: a's damage 13 on 264; b 2.55 and b09 -1.55 on 255; h's third fall, 6 ticks in 5110, the count 3, the
last attack missing; j's 6, 4.2, 2.94, 2.058, 1.4406, 1.00842 from 429; k's 9 to 1.05884 from 512; n in 5120 on 319;
q in 5120 on 278.

**What the page had wrong**:

- **m did not reach what it was made for: the attack landed in m as in mik.** Its idle tick was a state of its own, and
  entering a state that leaves the move type other than A puts the juggle cost to 0 for every character
  (`StateBytecode.init`, bytecode.go 15547-15551), before the tick's end does it for an IKEMEN GO character. The rule
  of char.go 12147-12153 shows only when the move type leaves A inside a state: 470 now does it by StateTypeSet, and
  471 is gone.
- **r did not hold 5200.** x came on 259 with P2 at y 10.8, past 5200's landing line of 10: 5050, 5200 and 5201 in one
  tick. r2 presses it on 256.
- **f never enters 5035.** The hit's animation, 5001, does not run out before the hit's end on 259, so 5030 goes to 5040.
  The rest held: var(16) 1 to 0 on 228, never 5100. Run c enters 5035.
- **g's P2 is not moved in x by the down hit's offset, and nothing ever is.** `posUpdate` adds the offset to x (char.go
  9811), then sets x from the position before it (9822 and below), with PosFreeze or without; y keeps its 9 only
  because the hit's shake freezes the position. So `down.gethit.offset`'s x has no effect in IKEMEN GO, and no run can
  read the runtime's line for it.

## The three runs made again, expected before they are run

- **m.** P1 enters 470 on 215, is idle in it from 216 and enters 472 on 217 with the cost still 14, over the 13 points
  left: the attack is refused on every tick. P2 keeps 950 life and goes on as in n's first part: 5035 on 219, 5050 on
  224, 5100 on 250, 5101 on 256, 5110 on 277. P1, with no hit pause, is back in 0 on 247.
- **mik.** The end of 216 puts the cost to 0: the attack lands on 217, P2 in 5020 with 900 life from 5030 on 228 on.
- **r2.** On 256 P2 is at y -13.5 when 5050 reads it, between -20 and 10: 5200 on 256, held on 257 and 258, and 5201 on
  259 with r's own position and velocity (142.149994, -3.5; -0.15, -3.06), since 5200 falls as 5050 does.

**Run, 2026-12-21, after 3d8a56f: all three as expected**, stock and the headless build equal on T, E and V. m: P2 keeps
950 life, every state on its tick, P1 back in 0 on 247. mik: 5020 on 217, 5030 on 228 with 900 life, the same E lines from
217 on as its first run. r2: 5200 on 256 to 258, 5201 on 259.

## The runtime

`TestFallProbe58i`: the twenty runs (a, b, b09, c to g, r2, h to q, mik) in the three forms against the headless
slices (`traces/p58i<run>-tev.trace`, the runs' traces without the page's variable lines). **The first run found two
faults of the runtime, both older than this probe:**

- **k: the corner push slowed by a 64-bit 0.7.** `check_corner_push` returned GDScript's 0.7 where IKEMEN GO's pushMul is
  a float32, so a push could end one float32 step off: 416 values from tick 432 on (x 208.726578 against
  208.726563). The 22,203 char cases never drew a push whose last digit it changes. A scan of the runtime for other
  decimals not rounded to float32 finds none.
- **e: a hit of type None stopped the run by name.** Listed as a stop since step 1c.1. It is ported now (hitResult -1,
  char.go 10884-10895 and what follows it): no get-hit, damage, power, counter hit, corner push or hit pause, but
  MoveHit, the target, the sound and the HitDef's facings. The hit cases draw ground.type and air.type None among
  the others, their stop for it gone: 0 of 50,000 differ, 2,266 of 15,000 land a hit.

With both: 60 runs, 0 differ, to the last tick.

**Plants**, the plain form, values that differ:

| Plant | Run and count |
|---|---|
| the get-up at `state_time >= 0` | q 141 (n and g 0: their liedown.time is not 0) |
| the fall count never counted | g 430, h 2,032 |
| the corner push's 0.7 in 64 bits | k 416 (j 0) |
| air.type None as an ordinary hit | e 1,111 |
| `air.type`'s emitted line dropped | e 1,240, c 119 |
| `air.animtype`'s | c 176 (a and d 0: the fall's animation type hides it) |
| `fall.animtype`'s | a 336, d 277 |
| `fall.xvelocity`'s, `fall.yvelocity`'s | a 683, a 1,424 |
| `fall.damage`'s, `fall.recover`'s, `fall.recovertime`'s | a 280, a 4,202, b 1,081 |
| `down.bounce`'s | g 756, h 3,152 |
| `air.cornerpush.veloff`'s, `down.cornerpush.veloff`'s | j 262, k 256 |
| `air.fall`'s, `forcenofall`'s | d 2,922, f 1,988 |

The first two are the errors that survived the falls' review. **`air.juggle` is the one of the ten parameters no run reads**:
it acts for an IKEMEN GO character alone (char.go 1000-1006), and its stored value is checked by TestHitDefStorage.

**The sweep again, over the 86 deletions nothing caught and the new lines of the type None arm** (93 in all, against these
twenty runs and the hit cases, 2026-12-22): 69 caught, 0 not judged. Every new line is caught. The 24 left are all from
the 86:

- **Refused by the scope check, so no compiled character reaches them, 9**: fall.zvelocity (entity.gd 1067, 1068, 1105,
  1106), forcecrouch (state_runner.gd 288, 289), GetHitVar's fall.time, down.recover and down.recovertime (exp.gd 684,
  692, 694). One more, MugenVersion's minor part (exp.gd 676), is read by no line of the common file.
- **Stops that wait for their steps, 7**: the guard's and guardko (hit_result.gd 54, 55; step 1c.4), the ReversalDef's
  (57, 58), EnvShake on hit (149, 150), p2getp1state (state_runner.gd 280).
- **Equivalent, 5**: HitFallSet's locals (entity.gd 1073, 1075, 1079, 1085, 1086). Each is set again before it is read:
  the compiler always writes a value, -1 without one, and it is the first parameter.
- **Unchecked, 2**: `air.juggle` in the interpreter (controllers.gd 478; the storage check reads it in the three forms),
  and NotHitBy's flag of 180 (world.gd 1001: slot 0 already holds the same flag, from the common states' NotHitBy).
