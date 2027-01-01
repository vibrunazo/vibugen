# Where IKEMEN GO differs from Elecbyte's documentation

vibugen follows IKEMEN GO v1.0.0 (plan, goal 2). Each difference found is listed here, with where it was found
and whether it was read or run. MUGEN 1.1b1 itself is not run, so "Elecbyte" below means Elecbyte's documentation.

## NumExplod does not count the explods the engine makes

- **Elecbyte** (`docs/trigger.html`, NumExplod): with no id, NumExplod counts all of the player's explods. It does not say whether a hit's
  spark or MakeDust's dust is one.
- **IKEMEN GO:** those are explods too, a slide's dust as well, but with the id -1, and `Explod.matchId` asks for an id of 0 or more
  (char.go 1849). So NumExplod counts none of them, RemoveExplod takes none, and no character can tell that they are there. An `Explod` with
  no `id` is counted: its id is 0, and an id below 0 becomes 0 (bytecode.go 6199, 6242). Run: probe 69, cases A and M.
- An earlier version of this page said that an Explod with no id is not counted. That was read in `Explod.clear`, and `explod.Run` sets the
  id after it.

## MakeDust's second cloud never shows

- **Elecbyte** (`docs/sctrls.html`, MakeDust): `pos2` is where a second cloud is drawn at the same time as the first.
- **IKEMEN GO:** the two are made one after the other through one count of ticks, `makeDustSpacing`, which the first puts back to 0, so
  the second finds it below `spacing`, always (char.go 9314-9328, bytecode.go 10957-10963). Run: probe 69, case M.

## A Pause or SuperPause starts on the next tick

- **MUGEN**, per IKEMEN GO's own comment (system.go, `System.action`, where the pause timers start): the pause starts
  in the same frame the controller is called, after all characters have run. Elecbyte's documentation does not say
  when it starts; this is the IKEMEN GO developers' reading of MUGEN, not run here.
- **IKEMEN GO:** the controller sets a buffer, and the pause starts at the next tick frame, before the characters
  run. Run: in probe 3 the kamehameha's SuperPause runs on tick 340, and P2's pause time is 32 on tick 341
  (`docs/tick-spec.md` section 2).

## Most operators read an undefined value as 0

- **Elecbyte** (`docs/cns.html`, the section on bottom): bottom anywhere in an expression makes the whole expression
  bottom. The one exception is the branch that `IfElse` or `Cond` does not return. A trigger whose condition is
  bottom never fires. A trigger redirected to a destination that does not exist returns bottom (`docs/trigger.html`).
  So `enemy(1), life = 0` in a two-player match is bottom.
- **IKEMEN GO:** the redirect gives undefined, IKEMEN GO's bottom, but most operators read undefined as 0, or false:
  - read as 0: `+ - * / % **` (undefined as dividend or base), `= != < > <= >=`, `& | ^`, and `&& || ^^` in a
    CNS controller. So `enemy(1), life = 0` is **true**, and `enemy(1), life + 1` is 1;
  - unary `-` gives 0, and `~` gives -1;
  - kept: range checks (with `=` or `!=`), `!`, and every MUGEN function (`abs`, `acos`, `asin`, `atan`, `ceil`,
    `cos`, `exp`, `floor`, `ln`, `log`, `sin`, `tan`);
  - created: `/` and `%` with an undefined divisor divide by 0;
  - `ifelse` and `cond` with an undefined condition give their third argument, where Elecbyte's rule gives bottom.
  As Elecbyte writes, `IfElse` evaluates every argument and `Cond` only the one it returns.
- Run: probes 11 and 12 (`oracle/probes/p11-disputed.md`, `oracle/probes/p12-operators.md`), on stock IKEMEN GO and
  the headless build. This is the plan's first named difference (6.2). The Elecbyte side is read in its
  documentation, not run in MUGEN.

## A HitOverride makes a HitDef with p2stateno miss, whoever's states it names

- **Elecbyte** (`docs/sctrls.html`, HitOverride): a matching HitDef does not affect one with an active override when it has a `p1stateno`, or
  when its `p2getp1state` is 1.
- **IKEMEN GO:** when it has a `p1stateno` or a `p2stateno` of 0 or more (char.go 10932-10935); `p2getp1state` is not looked at. So a HitDef with
  no `p2stateno`, whose `p2getp1state` is 1 by default, is overridden, and one with `p2stateno` and `p2getp1state = 0` misses. Run: probe 70,
  cases C, J and K; the last was read.

## A slot of HitOverride waits in its character's hit pause

- **MUGEN**, per IKEMEN GO's own comment (char.go 11812): the slots' times go down in a hit pause too. Not run here.
- **IKEMEN GO:** they stand still in the character's own hit pause and while a pause holds it. Run: probe 70, cases N and O.

## ReversalDef takes all of HitDef's parameters

- **Elecbyte** (`docs/sctrls.html`, ReversalDef): a ReversalDef takes five of HitDef's parameters (`pausetime`,
  `sparkno`, `hitsound`, `p1stateno`, `p2stateno`) besides its own, and its notes add `sparkxy`, as an offset to the
  sparkxy of the hit it reverses.
- **IKEMEN GO:** its compile function reads every HitDef parameter for a ReversalDef, and its Run function hands each
  one, other than its own three, to HitDef's (`reversalDef.Run`, `hitDef.runSub`). Those that reach the reversed one or the reverser in
  `hitResultCheck` count: run in probe 71 are `numhits`, `getpower`, `p2facing`, `fall`, `ground.type` and a palette effect; `damage`, `priority`, `hitflag`,
  `givepower` and `p1facing` do nothing there. Of the reversed HitDef's `sparkxy` only the y is added to the spark's place (char.go 11497-11499; read).
  What MUGEN does with the other parameters is not documented. Characters do write them.

## PlaySnd applies `volume` whatever the character's version

- **Elecbyte** (`docs/sctrls.html`, PlaySnd): `volume` was the key before version 1.0 RC8, and MUGEN ignores it since;
  `volumescale` replaced it.
- **IKEMEN GO:** `playSnd.Run` adds `volume` × 25/128 to the volume for every character, whatever its version. Its one
  version rule here is the WinMUGEN loop bug: with no `ikemenversion` and no `volumescale`, a looping sound plays at
  volume 100 (`docs/version-rules.md`). So a MUGEN 1.1 character that writes `volume` sounds louder or quieter in IKEMEN
  GO than in MUGEN. Read in source, not run; a trace cannot hear it.

## BindToTarget without a height keeps the character's own, and binds the target

- **Elecbyte** (`docs/sctrls.html`, BindToTarget): the character is bound to a place from the target's axis for `time` ticks. What `pos` is when left out, or given
  with one number, is not said.
- **IKEMEN GO:** with one number the character keeps its own y, and with no `pos` it goes to the target's x and keeps its y [run: probe 89; `bindToTarget.Run`,
  bytecode.go 9782-9811, `Char.bindToTarget`, char.go 8395-8427]. It is placed once, and from then on it is the target that is bound, at where it stands from the character: a character that moves during `time` takes the target along [read, and run
  through the harness's `turns`].

## The most power a side can have, when it shares it

- **Elecbyte** (`docs/trigger.html`, PowerMax): the most power *the player* can have, its `data.power`.
- **IKEMEN GO:** with `Team.PowerShare` on, which is its default, a side has the greater of its first player's and its last one's `data.power`, and each of its
  players reads that (system.go 4233-4246); what a middle one writes counts for nothing [run: probe 88, two a side; a middle one is read]. Alone on its side a character has its own, as in MUGEN.

## A blank `[Remap]` entry leaves the button as it was

- **Elecbyte** (the command-file documentation in the comments of MUGEN 1.1's sample character, its only place): a
  `[Remap]` entry left blank makes that button impossible to press.
- **IKEMEN GO:** the compiler maps a button only when the entry names one (`compiler.go`, the `[Remap]` reading); a
  blank entry is read as no entry, so the button keeps its own mapping and can be pressed. Run in the cut compiler
  (`vg_commands_test.go`, `TestMugenCommandRemap`: `c =` leaves `c` as `c`) and in the engine (probe 14: a command
  on `c`, with `c =` in `[Remap]`, is true on the tick `c` is pressed).

## const(movement.jump.changeanim.threshold) reads the constants table, not [Movement]

- **Elecbyte** (`docs/trigger.html`, Const): `movement.jump.changeanim.threshold` "returns value of the
  `jump.changeanim.threshold` parameter" of `[Movement]`.
- **IKEMEN GO:** `Char.load` reads no `jump.changeanim.threshold` and `CharMovement` has no field for it, and
  `const()` has no case for the name, so it compiles to a lookup in the character's constants table
  (`OC_const_constants`): 0, unless the configuration's common constant files or the character's `[Constants]` set
  that name. Read in source (`char.go`, `compiler.go`), and run in probe 27: the fixture `vgconst` writes
  `jump.changeanim.threshold = 5` in `[Movement]` and reads 0.


## `>` counts the release of a diagonal that the move itself makes

- **Elecbyte** (the comments of the command file of MUGEN 1.1's sample character, its only documentation of the
  command syntax): `>` means no other key is pressed or released between the previous symbol and this one. Read
  only: MUGEN itself is not run, so what MUGEN does with these definitions is not known here.
- **IKEMEN GO:** `GreaterCheckFail` fails a `>` step on any press or release this tick that the step does not name,
  and moving the stick from DF to F is both F's press and DF's release. So `~D, DF, >F, c` never completes: the tick
  that presses F for `>F` releases DF, which `>F` does not name. And `~D, DF, F, >c` never completes: `Command.Step`
  reads F and `>c` in the same tick, forward (a direction then a button, `IsDirToButton`; IKEMEN GO's order for both
  definitions is steps 2, 3, 0, 1), so on the tick F completes, `>c`'s check sees DF's release and undoes F. Run on
  IKEMEN GO's own `InputBuffer` and `Command.Step` (the harness's oracle), on five streams each (D, D, DF, F, then c,
  with DF held two ticks, F held two ticks, a neutral tick before F, or c pressed with F): neither completes on any,
  and `~D, DF, F, c` completes on all five. Read in source: why; run: the order of the steps. Run in the engine too:
  probe 30 (`oracle/probes/p30-commands.md`), stock IKEMEN GO, neither ever reads true, and `~D, DF, F, c` does on
  the same keys.
- **Where it shows:** a character whose command puts `>` on the step after a diagonal, or on a button after a motion
  that ends by leaving a diagonal. Of the random cases' definitions (`harness/oracle/cmd_cases.go`), 2,418 with a `>`
  step are ones their stream builder could not complete on IKEMEN GO's matcher; that count holds this difference
  and any other reason a `>` step fails, not this one alone.

## Transparency alphas are out of 255, not 256

- **Elecbyte** (`docs/air.html`, the AIR frame's transparency; `docs/sctrls.html`, Trans): source and destination
  alphas "range from 0 (low) to 256 (high)"; AS256D256 is A, AS256D128 is A1, and AS128D128 mixes "50% source with 50%
  dest". Read only: MUGEN itself is not run.
- **IKEMEN GO:** the renderer takes alphas from 0 to 255 (`Animation.alphaToBlend`, anim.go 852-866, its own comment
  says so): a source and destination that add up to 256 become destination 255 - source, so AS128D128 is 128 and 127
  out of 255; 256 is clamped to 255; and `renderWithBlending` divides by 255 (render.go 788-789). A plain A is parsed as
  255 and 255, A1 as 255 and 128 (anim.go 132-160). Read in source; the blend cases run the two functions as they are
  (`harness/oracle/ikemen_blend.go`), and probe 32's shots equal a prediction made from them (`oracle/probes/p32-golden.md`).
- **Where it shows:** a weight of n/255 against MUGEN's n/256 moves a blended channel by at most one level; probe 32's
  AS128D128 frame gives the same pixels with destination 127 or 128, so that run cannot tell the two apart.


## A negative state's controllers have no persistence

- **Elecbyte** (`docs/cns.html`, "Trigger Persistency"): `persistent` is described for state controllers with no
  exception for states -3, -2 and -1: 0 activates the controller once "during that state", until P1 leaves it; 2 or
  more, once every that many times the trigger is true. The documentation does not say what "that state" means for a
  negative state, which runs every tick and is never left. Read only: MUGEN itself is not run.
- **IKEMEN GO:** its compiler reads `persistent` only in a state numbered 0 or more (`compiler.go` 6893-6904, `if
  c.stateNo >= 0`): in a negative state every controller keeps persistence 1, and runs every tick its trigger holds.
  Run: probe 35 (`oracle/probes/p35-anims.md`), whose state -2 has a VarAdd with `persistent = 3` and one with
  `persistent = 0`; both add on every tick, on stock and on the headless build.
- **Where it shows:** a character that counts on `persistent` in state -1, -2 or -3 (an effect meant to fire once, or
  every few ticks) fires every tick in IKEMEN GO, and so in vibugen.

## The edge distances are whole numbers

- **Elecbyte** (`docs/trigger.html`, FrontEdgeDist, BackEdgeDist, FrontEdgeBodyDist, BackEdgeBodyDist): each returns
  a float.
- **IKEMEN GO:** their bytecode cases (bytecode.go 2180-2183, 2220-2223) push `int32(dist * (c.localscl /
  oc.localscl))`, an integer truncated toward zero. Run: probe 48 (`oracle/probes/p48-edge.md`), where p48a reads 217
  on the walk's first tick, at a distance of 217.2. The truncation of a negative distance is seen by the four-way
  check and the generated cases, not by a trace.
- **Where it shows:** `FrontEdgeDist < 30` holds at 29.9 by either reading, but `FrontEdgeDist = 0` holds for any
  distance between -1 and 1 exclusive, and an expression that scales a distance (`FrontEdgeDist * 0.5`) loses the
  fraction first.

## The body distances shrink in state types A and L

- **Elecbyte** (`docs/trigger.html`, FrontEdgeBodyDist, BackEdgeBodyDist): the distance from the end of the width bar
  to the screen's edge, with no mention of the state type.
- **IKEMEN GO:** `frontEdgeBodyDist` and `backEdgeBodyDist` (char.go 5299-5310, 5438-5449) subtract a further 0.5 in
  state type A and 1 in state type L, both divided by the local scale, for a character with no `ikemenversion`. Its
  comment calls this MUGEN's own undocumented behaviour; MUGEN is not run here. Read, and checked against the source
  by the generated cases. The trace runs of probe 48 (p48c in A, p48e in L) agree with it, but at their whole-number
  positions the truncation above hides the offset's size: 0.5 and 1 give the same values there.
- **Where it shows:** a jumping or lying character's body distances can read one less than at the same position
  standing, after the truncation.

## GameWidth ignores the camera's zoom for a MUGEN 1.0 character

- **Elecbyte** (`docs/trigger.html`, GameWidth): GameWidth scales inversely with the camera's zoom factor; ScreenWidth
  is the trigger that does not.
- **IKEMEN GO:** the case (bytecode.go 2234-2241) gives a character of `mugenversion` 1.0 its screen width, unscaled,
  when the constant `default.legacygamedistancespec` is 1, and the release's `data/common.const` sets it to 1. Other
  versions get the screen width divided by the camera's scale, as Elecbyte writes. Run: probe 48, where the camera's
  scale is 0.99999988 on p48c's tick 521 and GameWidth still reads exactly 320. A version other than 1.0 is checked
  by the generated cases only.
- **Where it shows:** a 1.0 character on a stage that zooms reads the unzoomed width. MUGEN 1.0 had no zoom, so this
  keeps such characters as they were written.

## Width's player part adds to the character's own width

- **Elecbyte** (`docs/sctrls.html`, Width): `player` "sets the player width in front and behind".
- **IKEMEN GO:** `setWidth` (char.go 7786-7794) makes the width the constants' box for the current state type
  (`size.ground.front`, `size.air.front` and the back ones) plus the given values. `edge` replaces the edge width
  (`setWidthEdge`, 7815-7819), as Elecbyte writes, and `value` does both. Run: probe 48 (p48c reads the player width through
  the push), and in review a plant of `setWidth` without the base box failed the traces
  and the generated cases (2,436 cases).
- **Where it shows:** `Width player = 0, 0` leaves the width as it was in IKEMEN GO, and by Elecbyte's wording would
  make it zero.

Also read and found to agree: Width's values default to 0 when one or both are left out; `value` is ignored when
`edge` or `player` is given, even empty (compiler_functions.go 2580-2614). ScreenPos is measured from the screen's left
and top, as Elecbyte's details say (its first sentence says "top-right"), in the reading character's units.

## guard.hittime follows ground.slidetime, and airguard.cornerpush.veloff the ground's

- **Elecbyte** (`docs/sctrls.html`, HitDef): `guard.hittime` "defaults to same value as" `ground.hittime`, and
  `airguard.cornerpush.veloff` defaults to `guard.cornerpush.veloff`.
- **IKEMEN GO:** `finalizeParams` gives a character with no `ikemenversion` its `ground.slidetime` for the first
  (char.go 880-884; its comment says MUGEN does not do what its documentation says), and any character its
  `ground.cornerpush.veloff` for the second (932). Run: the HitDef that IKEMEN GO's own `hitDef.Run` leaves
  (`TestHitDefStorage`, state 210), and probe 62's case b. MUGEN is not run here.
- **Where it shows:** an attack that gives neither holds a guarding opponent for the length of its slide; one that gives
  `guard.cornerpush.veloff` alone pushes its attacker back by another amount when the guard was in the air.

## Offset moves the boxes, not only the picture

- **Elecbyte** (`docs/sctrls.html`, Offset): it "changes the player's display offset"; the player is drawn shifted from
  its axis. Nothing is said of the collision boxes.
- **IKEMEN GO:** the offset is added wherever a character's boxes are placed too (`offsetX`, `offsetY`, char.go
  10141-10147, read by `clsnCheck`, 10509-10516), so it decides what an attack reaches, what reaches the character, and
  whether two players push each other; and a spark is placed from it. Run: probe 61. MUGEN is not run here, so whether
  it does the same is not known.
- **Where it shows:** an attack that slides its picture back while the character moves forward (Bola's states 220 and
  250) hits from where the picture is, not from where the character stands.

## ModifyExplod places and moves an explod only after a postype

- **Elecbyte** (`docs/sctrls.html`, ModifyExplod): "Syntax is basically the same as Explod", and the controller may change. Nothing is said of a parameter that does nothing.
- **IKEMEN GO:** in the state of a MUGEN character `space`, `facing`, `vfacing`, `pos`, `random`, `vel` and `accel` change nothing unless a `postype` stands before them (`paramLock`, bytecode.go 6588-7198; its compiler puts them in an order of its own). A
  `postype` first puts the place, the velocity, the acceleration and the binding back to those of an explod without them. `facing` then turns only one that looks to the right, and `anim` changes nothing at all. Run: probes 93 and 94. MUGEN is not run here.
- **Where it shows:** a character that moves an explod by `pos` alone sees it stay. 34 of the 47 benchmark characters that compile write a `postype` with theirs.

## A blow can take projectiles away

- **Elecbyte** (`docs/sctrls.html`, HitDef): `hitflag` is made of H, L, A, M, F, D, + and -. There is no P.
- **IKEMEN GO:** a `P` in it takes away any projectile whose Clsn2 the blow's Clsn1 meets, whatever hits and priority it has left (char.go 13775-13793), and the one who strikes is not hit by it on that tick. Run: probe 92. 18 of the benchmark characters write one.
