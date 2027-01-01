# Where vibugen does not do what IKEMEN GO does

vibugen follows IKEMEN GO v1.0.0 (plan, goal 2), and parity is a test on the trace. This page lists, on purpose, the
few places a compiled character does not do what IKEMEN GO does, each with why it cannot be matched or should not be.
Its sibling, `docs/ikemen-vs-mugen.md`, lists where IKEMEN GO differs from Elecbyte's documentation;
`docs/pin-vs-stock.md`, where the oracle's pinned run differs from a stock install.

## A sound plays to its resampled end

- **IKEMEN GO** stops a playing sound at the first frame after its source has been read to its end
  (`SoundChannels.Tick`, sound.go 1340), and its resampler reads the source a 512-sample buffer ahead of what it has
  output. So any sound, at any `freqmul`, can lose up to 513 source samples of its end: up to 23 ms of a 22050 Hz
  sound at `freqmul` 1, 1026 / `freqmul` output samples in general (2.3 s at 0.01). How much is lost depends on where
  the sound's last buffer falls against the speaker's pulls, which in stock are SDL's audio thread's, on wall-clock
  time [run: probe 21 on the headless build, where the pull is one tick, 12 of 12 as modelled; the bound from the model
  over other lengths, not run; read: sound.go, system.go, beep's resample.go].
- **vibugen** plays each sound to its resampled end, with IKEMEN GO's clamp (0.01 to 5) and its ratio.
- **Why not match it:** the amount IKEMEN GO cuts is not determined by the match, only by the audio thread's timing, so
  there is no value to match: two stock runs of the same replay can differ in it. Nothing a character can read depends
  on it (no MUGEN trigger reads whether a sound plays), and the oracle runs with `-nosound` (`docs/pin-vs-stock.md`), so
  no trace shows it.
- **The runtime plays nothing itself**: it hands the game each sound a character asks for (`World.sound_events`). The
  example arena plays them by IKEMEN GO's rules for channels and levels (`arena/sounds.gd`), but in the middle: IKEMEN GO
  moves a sound to the side its character stands on (`StereoEffects`, on by default; sound.go 930-966) [read]. So PlaySnd's `pan` and
  `abspan` and the controller SndPan are handed on and change nothing that is heard there.

## Sine and cosine from 2^29 up

- **IKEMEN GO** computes `sin` and `cos` with Go's `math.Sin` and `math.Cos` and rounds the result to float32 at once
  (`BytecodeExp.cos`, `.sin`, bytecode.go 1720-1732). From |x| = 2^29 (536,870,912) up, Go reduces the argument
  another way (`trigReduce`, an exact reduction) [read: Go's `src/math/sin.go`, `trig_reduce.go`].
- **vibugen** calls Godot's built-in `sin` and `cos` for every argument, rounded to float32 the same way, as it does
  `tan`, `atan`, `exp` and `log` (plan 7.4, "Math functions"). On one million float32 arguments from 2^29 to float32's
  largest, either sign, spread over the exponents, `sin`'s float32 result differs from Go's on 844,982 (20,355 by one
  ulp, 824,627 by more) and `cos`'s on 845,048 (20,242 by one ulp): the two reductions disagree, and the largest
  differences are about 2, the result's sign flipped (`sin` of -8.134322e34: Go -0.99999791, Godot 0.99999851).
  `tan`, `atan`, `exp` and `log` give Go's result on all of them. On the ten million ordinary arguments (8 million
  within ±1e4, 1 million within ±2π, 1 million within ±1e-3) none of the six differs as float32 [run:
  `harness/run.sh <work> math`, Godot 4.8 on Windows x86_64; a cosine planted wrong on one argument fails it]. The
  harness's operator cases leave out the 4,432 `sin` and `cos` cases from 2^29 up, of which 1,323 differ. The
  four-way check (`TestExprsFourWay`) leaves out no such run: it has none, by its seed's luck and not by design. Its
  scenarios hold ±1e30 among their edge values, and a run that puts one under `sin` or `cos` would differ from IKEMEN
  GO with the three arms agreeing (seen when step 3's second part first drew its new fields from the same stream:
  `enemy, cos(vel x)` in the fixture ops, and again when the falls' constants were first drawn from the older
  streams: ops640's scenario 16). Its new fields since come from a stream of their own, which keeps the runs
  it had; a run left out would have to be chosen by its inputs, before its result is seen.
- **Possible in principle, not seen:** below 2^29 the libraries' float64 results differ in the last bit on about a
  quarter of the arguments (2,590,674 of 10 million for `sin`, 2,827,472 for `cos`). IKEMEN GO keeps only the float32,
  and two float64 results one ulp apart round to different float32 values only where a float32 rounding point falls
  between them. None did in the 10 million. If a trace ever shows one, the function moves to a port of Go's (plan 7.4).
- **Why not match it:** no character reaches 2^29. Every `sin` and `cos` in Bola and in the benchmark characters beside
  the repository takes `time`, `gametime` or a variable times a small factor, or an angle from `atan` [read: a text
  search of their CNS files]: the fastest of those on time grows by under 7 a tick and needs 80 million ticks, 15
  days at 60 a second, to reach 2^29, and those on a variable need it to hold over 1.7 billion. Matching it would mean porting Go's reduction (about 160 lines of 64-bit arithmetic) for arguments no
  fight produces (the owner's rule, plan D10).

## Arcsine and arccosine outside [-1, 1]

- **IKEMEN GO** computes `asin` and `acos` with Go's `math.Asin` and `math.Acos`, which give NaN outside [-1, 1], and
  a NaN result is undefined (`BytecodeExp.acos`, `.asin`, bytecode.go 1741-1753; `BytecodeValue.SetF`, 1138-1144). So
  `acos(2)` is undefined, and so is anything computed from it [read].
- **vibugen** calls Godot's built-in `asin` and `acos` for every argument, rounded to float32. Godot clamps the
  argument to [-1, 1]: above 1, `acos` gives 0 and `asin` π/2; below -1, π and -π/2; infinities alike [run: the
  harness's operator cases, 29,612 `asin` and `acos` cases outside [-1, 1], each one of those four values against
  IKEMEN GO's undefined; the four-way expression check, 76 runs of the `acos` and `asin` rows of `ops` and `ops640`].
  Inside [-1, 1] nothing differs: 10,488 operator cases, and the four-way check's other runs of those rows, 0 differ.
  The harness leaves the cases outside the domain out of its comparison and prints their count on every run; the
  four-way check leaves out a run of an expression that applies `asin` or `acos` when IKEMEN GO's result is undefined
  and vibugen's is not, counts it, and still requires the three forms to agree on it.
- **Why not match it:** no character uses them. A census of 22 characters' own states, the benchmark characters among
  them, found no `asin` or `acos` at all (nor `tan`, `ln`, `log` or `exp`) [read: the owner's census, made from
  third-party characters and not kept in this repository]. The owner dropped the branch on that evidence (plan D10).

## A distance that is no number

- **IKEMEN GO**: a HitDef's `snap` with a time holds the getter on the axes on which it moved it. Held on x alone, its offset on y
  is NaN, and `Char.distY` adds it for a character held in a MUGEN character's state, for it asks for x's bind only
  (char.go 9005-9010). `P2Dist y`, `P2BodyDist y` and the others through `distY` are then undefined: 0 in a comparison or in
  arithmetic, kept through a range and `floor`, and 0 once stored in an int variable [read; run: probe 66's case i].
- **vibugen**: the fallback form and the interpreter keep IKEMEN GO's undefined and equal it. The plain form computes with
  the NaN: a comparison with it is false (so is `!` of one, which is written as the opposite comparison), arithmetic gives NaN, and `floor` stored in an int variable gives -2147483648 [run:
  probe 66's case i, two variables in the plain form on ticks 925 to 930, six values in each of the runs p66 and p66s,
  which `TestBindProbe` states exactly; every other value of the case is equal].
- **For which characters:** one hit by such a snap while it already stands at the snap's height, during the hold, when the state it
  is in reads a y distance. Of 68 local characters two write a snap with a time [read, counted locally]. One of them reaches the
  case: its snap has a y of 0 and a time of 1, so two characters standing on the ground are held on x alone for that tick. The other's
  hits only characters in the air, where the two heights are rarely equal. Which state reads the distance then is the one hit's own to
  say: 58 of the 67 folders searched read a y distance somewhere. No such pair has been run.
- **Why not match it:** the plain form's value is a number or a NaN by its type, so matching means a test on every y
  distance read, in every state of every character, for this case. Returning 0 there would be right in a comparison and in
  arithmetic, and wrong in a range that holds 0, where the NaN is right: of about 1,900 y distance reads in the local characters 1,223
  are ranges [read: the orchestrator's text search, 2026-12-24]. Left as it is (the orchestrator's decision, 2026-12-24; the owner can
  overturn it).
- **What follows from it:** a NaN stored in a float variable, a velocity or a position stays there. The trace runner stops on
  it; a game does not.

## Division of a none-typed value by a float between -1 and 1

- **IKEMEN GO** panics: `div` takes the int path when its left operand is none-typed (not undefined: `IsUndefined` is
  false for it), and the float divisor truncates to 0 (`BytecodeExp.div`, bytecode.go 1434-1450) [run: 62 of the harness's
  operator cases].
- **vibugen** prints GDScript's division-by-zero error and carries on. No case of it is compared: there is no IKEMEN GO
  behaviour to match, so it gets no code of its own (the orchestrator's ruling under plan D10), and the oracle writes no
  such case, printing the count on every run (`docs/port-map.md`, `div`).

## A branch the runtime has not ported

- **IKEMEN GO** runs the branch.
- **vibugen** tells two kinds apart (the owner's rule, 2026-12-11; `core/unported.gd`):
  - **What a character's files write** that the runtime has not ported (`Unported.written`, with an id): the compiler
    refuses the character and names the construct, in the shape of the backend's other refusals ("vgunported.cmd:3 the
    command "either": '|' in a step (IKEMEN GO's), not ported yet [command.or]"), so a character that compiles never
    reaches one. The ids come from a table generated from the runtime's own calls
    (`compiler/backend-godot/unported_table.go`, which `TestUnportedTable` keeps equal to them), and
    `TestUnportedDetectors` gives every id a detector. Four today: `command.or` ('|'), `command.key` (L, R, their
    diagonals, N), `command.charge_held` (a charge on a key held, not released), over every command the matcher reads,
    the configuration's included; and `trans.subadd`, over every animation element, the configuration's included
    [run: `TestUnportedCommands`, every key of the matcher in 18 forms and two more commands through the real matcher,
    452 commands: it stops on 272, and the compiler refuses those and no more; `TestUnportedTrans`, the five trans
    types over 36 frame alphas each through the blending: it stops on SubAdd's 36 and nothing else; `TestUnportedRefusals`,
    the fixture `vgunported`, one construct of each, refused with all four named; planted: a key left out, the held
    charge's condition, '|', an over-refusal of every charge, and SubAdd's type swapped for Sub, each fails its test].
    On the day it came in, none of the four refuses Bola, any other committed fixture, the configuration's common
    command and animation files (the release's and the stand-in engine's), or any of the 101 benchmark characters that
    reach the backend [run, counted locally].
  - **What the engine reaches by the game's state** (`Unported.reached`): the world halts. It records why, with the
    entity that was acting when the branch was reached if one was ("posUpdate: a get-hit's stand friction (entity 56,
    player 1, state 1001)"), and the tick (`World.halt_reason`, `halt_tick`); emits `halted` once; drops the rest of that tick (the
    entity's part that reached the branch runs to its end, nothing after it does); and runs no tick after it. A game
    may show the reason. The trace runner, the command trace and the bench stop on the same halt [run: `TestHalt`, the
    fixture `vghalt` in a release and a debug export, which halt on the tick written down before the first run, with
    one signal and nothing moved over ten ticks more; planted: no early return in `tick`, no guard in `check_halt`, a
    tick that goes on to `char_update`, each fails it]. The checks after each entity's turn cost nothing measurable
    [run: ops in the plain form, 4000 ticks a run, seven runs each interleaved on the editor build: 454.6 µs a tick
    before, 456.9 after, the ranges overlapping].
  - **The interpreter** (`vm/`) reaches what it has not ported, by decision: it is a benchmark instrument, the other
    arm of the lifter's check, not a form a game gets, and the forms a game gets refuse a character's own constructs.
- **A release build reports no script error at all**: it checks no GDScript at run time, so an index out of bounds
  passes silently and a call on null crashes the process [run: a release and a debug export of the bench project,
  2026-12-11, `docs/benchmark.md`; read: the kit's README]. The halt never relies on one: the error each stop pushes
  ("ERROR: vibugen: not ported yet: ...") is a log line, and nothing reads it.
- **Why not match it:** until the branch is ported there is nothing of IKEMEN GO's to run, and what ran after a branch
  not ported could differ from IKEMEN GO with nothing to say so. `Unported.reason` is the process's: a new world
  starts with none, and one world at a time halts by it (`docs/port-map.md`, a known limit).

## Sprites in atlases

- **IKEMEN GO** gives each sprite a texture of its own: an indexed sprite's indices sampled nearest, clamped at its
  edges (`Sprite.SetPxl`, image.go 875: no filter; `Texture_GL33.SetData`, render_gl33.go 283-308: `NEAREST`,
  `CLAMP_TO_EDGE`).
- **vibugen** packs a character's indexed sprites into atlases of at most 2048 texels a side, each sprite inside a
  1-texel gutter that repeats its edge, and stores sprites with the same pixels once (`compiler/assets`, `Pack`).
- **Why the samples are the same** [read]: a draw interpolates the texture coordinates across the sprite's quad, so a
  fragment samples inside the sprite's rectangle; on its far edges (a coordinate of exactly x + width, which nearest
  sampling takes to the next texel); or, by rounding, just outside. That is one texel at most, which the gutter holds
  as the edge, as clamping would. Scaling and rotating the quad keep the coordinates inside it, so they change none of
  this. What would read further than the gutter: mipmaps (off: the emitted `.import` files), filtering an index (never:
  the shader fetches the texel under the fragment, `palette_palfx.gdshaderinc`), or a shader that moves coordinates (IKEMEN GO's sprite shader samples where
  it is drawn). Bilinear filtering of a true-colour sprite reads half a texel around it, inside a gutter too, when
  those are baked.
- **Checked** [run]: every sprite's pixels and gutter against IKEMEN GO's decode, on 18 committed characters whose
  sprites are 2 distinct sets (`TestBakeRoundTrip`) and 91 local ones (`TestBakeBenchmarkChars`), 0 differ. What a draw samples:
  probe 32's golden image, unscaled and unrotated only (`oracle/probes/p32-golden.md`).

## Godot's Compatibility renderer blends two-pass sprites one level off

- **IKEMEN GO** draws an AddAlpha or Add1 frame (and a subtraction with alpha) in two passes on OpenGL 3.3, a
  darkening (Zero, OneMinusSrcAlpha) then an add, each into the 8-bit screen (`renderWithBlending`, render.go 770-940).
- **vibugen** draws the same two passes with the same blends (`rendering/blend.gd`; the darkening is the mix blend
  with colour 0). Under Godot's Compatibility renderer, on OpenGL 3.3 itself (NVIDIA 616.92, GeForce RTX 5060 Ti, the
  GPU IKEMEN GO ran on), some of those pixels come out one level off IKEMEN GO's: probe 32, A1 at tick 165, 4,473 of
  16,704 blended pixels (3 of its 10 colour pairs) by 1, and AS200D60 at tick 195, 14,094 of 16,704 (7 of 10 pairs) by 1,
  none by more; its one-pass blends and its other two-pass frames are exact. Under Forward+ (Vulkan 1.4, the same GPU)
  every pixel is exact. Godot's blends alone, flat colours over the fill against the GL formulas: Compatibility 35 of
  168 cases by 1, Forward+ 0 [run].
- **Why not match it:** the difference is in Godot's own drawing, not in a ported function: the passes, blends and
  alphas are IKEMEN GO's to the bit (the blend cases). Flat colours, one variable at a time [run]: a half-float 2D
  target (`rendering/viewport/hdr_2d`) makes it worse (1 off in most cases), premultiplying in the shader
  (`blend_premul_alpha`) does no better, and Godot's ANGLE driver on Direct3D 11 is still 1 off in 26 of 168 cases;
  the squares are uniform, so nothing dithers; and no wider target, rounded at the end, gives Compatibility's values.
  So it is not a project setting among these, nor the GL driver: it stays as Godot's Compatibility renderer draws, with
  no workaround. A real character reaches it (any AddAlpha or Add1 frame), and web exports run Compatibility.
  Decided (the orchestrator, 2026-12-11): both renderers stay in the golden test, each against IKEMEN GO's shot and its
  own measured bar: Compatibility at most one level in blended pixels and none elsewhere, Forward+ exact. Measured on
  one machine only.

## Command keys beyond MUGEN's

- **IKEMEN GO** reads, in a command, L, R and their diagonals (left and right on the pad, whatever the facing), N (no
  direction), `|` (any one of a step's keys), a charge after `/` (a key held that long), and the buttons d, w and m
  beside MUGEN's seven (`InputBuffer.State`, `.StateCharge`, `Command.Step`, input.go 763-1788, 2435-2601).
- **vibugen** ports all ten buttons, d, w and m included. The scope refuses them in a character's own commands, but not
  in the configuration's (IKEMEN GO's `data/common.cmd` defines commands on d and w), and a button no one presses still
  has a counter: a release of it reads 1 on the first tick after a reset [run: the harness's command cases]. L, R, their
  diagonals, N, `|` and a charge after `/` are stops the character writes (`Unported.written`), which the compiler
  refuses (above) [run: the 76 command cases that stop].
- **Why not match it:** the scope refuses all of them in a character's own commands (`cmdkey:` in
  `docs/scope-table.md`), so no compiled character has one, and the configuration's commands use none of them [read:
  `data/common.cmd` of the release].

## A key held, or not held, for 2^31 ticks

- **IKEMEN GO** counts each key's ticks held or not held in an int32 (`InputBuffer`, input.go 673-761), which wraps
  after 2^31 ticks with no change, and `State` and `StateCharge` negate those counts.
- **vibugen** counts the four directions and "no direction" in GDScript's 64-bit int, which does not wrap; the ten
  buttons' counts are in a `PackedInt32Array`, which wraps on a store as Go's int32 does [read].
- **Why not match it** (accepted by the orchestrator under the owner's rule, 2026-12-11; the exception is named in
  `runtimes/godot/README.md`'s Arithmetic rule): 2^31 ticks at 60 a second is 414 days with no key changing; no round lasts that
  [read]. The one wrap a character reaches, `StateCharge` negating the MinInt32 that `ignoreRecent` gives a direction
  pressed this tick, is ported (`input_buffer.gd`, `_charge`) [run: 402 of the harness's command cases fail without
  it].

## Team power sharing is a setting of the world

- **IKEMEN GO** reads `Team.PowerShare` from its configuration (`powerOwner`, char.go 5486-5495): on, an entity of
  side 0 or 1 holds its side's first player's power (`sys.chars[teamside][0]`); off, its root player's. Its
  `defaultConfig.ini` sets it on, and the pin leaves it [read: `oracle/config/config.ini`].
- **vibugen** has both, as `World.power_share`, on unless a game turns it off [run: the harness's power cases, one in four with
  it off, against IKEMEN GO's own function: 0 of 22,203 cases differ]. On, the most a side can hold is the greater of its first player's and
  its last one's `data.power`, as in IKEMEN GO (system.go 4233-4246), worked out when it is asked for and not once a round: it changes when somebody
  joins or leaves. Off, each of many enemies holds its own. On, a side whose first
  player has left stops the world by name, where IKEMEN GO, which lets no player leave, would read an empty place.

## Players join and leave a match that runs

- **IKEMEN GO** has its players before the match and keeps them to its end: `Char.destroy` does nothing for one that is no helper
  (char.go 6772-6775) [read].
- **vibugen** has `World.join` and `World.leave`, for games of other kinds, where enemies come and go. A fight calls neither [run: the
  whole full run is as it was]. Numbers and ids are never given twice, nobody joins or leaves in the middle of a frame, and one who
  has been in a world does not join again: a game makes a new entity, for a round leaves some of his values as they were [run].
- **What a character can notice:** one held in the states of a player who leaves goes on in them, and a state that asks after its holder may never end
  (Bola's 820); in IKEMEN GO a helper that throws and is destroyed would leave the same [read, not run]. One of other commands who has left takes the
  others' lists of their keys with him, so whoever is still in his states has `command` answered from his own list. A game that takes a player out once nobody is in his
  states meets neither.

## The window's height in the camera's y

- **IKEMEN GO**'s camera, in its y smoothing, snaps its y target once `|targetY - ywithoutbound| * sys.heightScale`
  is under 1 (`Camera.action`, camera.go 401), where `sys.heightScale` is the window's height over the game's
  (system.go 685-686, `applyFightAspect`): 720 / 240 = 3 under the pin, whose configuration keeps the default
  GameHeight of 720. So the camera's y, which characters read (`ScreenPos y`, what is bound to the screen) and which
  places the height bounds, depends on the window's size [read; run: a height scale of 1 planted in the runtime
  changes 160 values of probe 43's world and 159 to 163 of probe 42's, so the pin's 3 is what IKEMEN GO ran].
- **vibugen** takes the height scale as a world setting, `World.height_scale`, 3 by default, the pin's value, set by
  the game's configuration and never read from the window at run time. The logic speed (`World.logic_speed`, 60) and
  the zoom switch (`World.zoom_active`, on) are world settings in the same way, at the pin's values; the camera's
  harness varies all three.
- **Why:** a value taken from the window would make a match depend on the window's size, and differ between two
  machines or on a replay. Decided by the orchestrator (2026-12-14), the owner told; taking the window's height
  instead would be one assignment.

## The round's timings as world settings

- **IKEMEN GO** reads the round's timings from the screenpack's `fight.def`, its [Round] group (`loadFightScreen`):
  start.waittime, round.time, callfight.time and ctrl.time time the countdown before the fight (`resetRound`, system.go
  2486; `stepRoundState`, 3273-3330; `FightScreenRound.act`, fightscreen.go 3436-3509), and over.waittime parts round
  states 3 and 4 (`roundState`, system.go 1822-1837). The round's timer is config.ini's Time in counts of fight.def's
  time.framespercount (main.lua 1064). Under the pin, the release's `data/fight.def` (which
  `oracle/config/release.sha256` pins) gives 30, 0, 60, 50 and 45, and 99 counts of 60 ticks with LegacyTime off
  [read; run on the stored slices by `oracle/probes/p49-model.py`, and by probe 49]. The round's time, 5940, is run:
  the headless observer's O line shows `maxtime 5940` on every tick of p49a, b, c and p50 (`oracle/probes/
  p51-timeover.md`). The round's end adds over.hittime 10, over.wintime 45, over.forcewintime 900 (IKEMEN GO's fixed
  value), over.time 300, fadeout.time 30 and clutch.threshold 10 (IKEMEN GO's default; the release sets none)
  [read; to run by probe 51]. A run's `-time`, `-rounds` and `-draws` flags change the round's time, the wins needed
  and the draws allowed (main.lua 1020-1031): the O line gives them as its inputs, and the harness sets them from
  there; a World with no inputs keeps the pin's values.
- **vibugen** takes them as world settings at those values: `World.start_waittime`, `round_time`, `callfight_time`,
  `ctrl_time`, `over_waittime` and `max_round_time`, and for the round's end `over_hittime`, `over_wintime`,
  `over_forcewintime`, `over_time`, `fadeout_time`, `clutch_threshold`, `match_wins` and `max_draws`, and for the KO's
  slow motion `slow_time` 60, `slow_speed` 0.25 and `slow_fadetime` 45. No screenpack is read.
- **Why:** a screenpack is a game's presentation, not a character's or a stage's data, and vibugen has no screenpack
  reader yet. Decided by the orchestrator (step 7), the owner told: reading a `fight.def` belongs with the screenpack
  work.

## The match's last tick

- **IKEMEN GO**, when the round is over and the match with it, holds one tick more before it leaves the fight, with
  every character's states run on it [run: probe 59's run n, tick 587].
- **vibugen** ends the match in place of that tick: `World.tick()` runs nothing more and the world emits `match_ended`.
- **Why:** the match around the character is built to work, not tick for tick (plan D12), and no later tick reads what
  a character does on that one.

## A palette asked for by no one, for two copies of one character

- **IKEMEN GO**'s quick match (main.lua 975-989) gives a player the palette its `-pN.color` or `-pN.pal` flag asks
  for, or palette 1, or, for a character already on the other side, the next palette not taken; it walks the command
  line's flags with Lua's `pairs()`, in no fixed order, so two copies of one character with no flag get 1 and 2 either
  way round from one launch to the next (spike S2 found it; `oracle/run.sh` passes `-p1.color 1 -p2.color 2` for that
  reason). `Char.loadPalettes` then falls back to the first palette the character has (char.go 4530-4551).
- **vibugen** (`World.palette_for`) applies the same rule in player order: P1 first. With a palette asked for, as on
  every run of the oracle, the two agree; the fallback is IKEMEN GO's.
- **Why:** a fixed order is the only reproducible choice; nothing in IKEMEN GO makes `pairs()`'s order meaningful.
  Measured by probe 51 (asked 1 and 2: P1 1, P2 2, against stock) and probe 50 (vgvrs has no palette: both fall back
  to 1, against stock). The no-flag case is read, not run: a run of it would not repeat.

## The drawing's global flags have no reader

- **IKEMEN GO**'s AssertSpecial sets the global flags nobardisplay, nobg, nofg and nomusic, cleared each tick with the
  other global flags (`sys.specialFlag`, system.go 2858); its fight screen, stage and music read them.
- **vibugen** sets and clears them the same way (`World.assert_no_bar_display`, `assert_no_bg`, `assert_no_fg`,
  `assert_no_music`), for whatever draws to read. Nothing in vibugen draws bars, a background or a foreground, or
  plays music yet, so nothing inside vibugen reads them today; a host game's display does.
- **Why:** characters assert them in their intros (in 24 to 54 of the benchmark characters), so refusing them would
  refuse those intros, though the flags change nothing a character computes. The trace cannot see them: the headless
  observer does not print the global flags. Decided by the orchestrator (step 7).

## The common sparks are the game's own

- **IKEMEN GO** takes a HitDef's spark with no `S` from its fight screen's effects (the release's `data/fightfx.air`
  and `.sff`): number 2 lasts 14 ticks there and number 3 lasts 17 [run: probe 60].
- **vibugen** takes it from the actions the game gives, `World.common_anims`, and with none given, or no such number in
  them, makes no spark. The arena gives vibugen's own five (`examples/godot-fighting-arena/effects`), for the numbers 0,
  1, 2, 3 and 40, each of its own length, and a placeholder for the other fourteen numbers the release has. A number the
  release does not have makes no spark in either: Bola names 200 for "none this time".
- **Why:** the release's files are not vibugen's to ship, and a game wants its own look. No trigger sees a hit's spark
  (its id is -1, and NumExplod counts ids of 0 or more), so its length changes nothing a character computes.
- **Where a character can see it:** an Explod of a common action (`anim = F120`) is counted by NumExplod while it lasts, so
  there the game's own length is what the character reads. A game that wants a character to count as in IKEMEN GO gives the
  common action the release's length. Bola's intro 6000 does count: it ends when none of its explods is left. One of them is
  the common action 0, made on the same tick as one of its own that lasts 36, so any length up to 36 changes nothing [read].

## No shadows

- **IKEMEN GO** draws a shadow for each character, unless `noshadow` is asserted, and for an Explod with a `shadow`.
- **vibugen** draws none yet. `noshadow` is accepted and has nothing to take away; an Explod's `shadow` is kept on it for whoever draws.
- **Why:** they come with the stage's own drawing (Milestone 2). No trigger reads one.

## An explod whose action does not exist holds no place

- **IKEMEN GO** makes the explod first and looks for its action last. With none it marks the explod as gone, and clears it away when the explods are next
  updated (char.go 7087-7098, system.go 3048-3067). Until then it is one of the 512 a player may have.
- **vibugen** never keeps it.
- **What differs:** how many explods a player may still make, when it is at the limit and one it made on that very tick had no action. Measured with the
  explod cases (`harness/oracle/explod_cases.go`): one such explod, then 512 more before a frame, leaves 511 in IKEMEN GO and 512 here. The random draws are the same.
- **Why no character reaches it:** it takes 512 live explods, and a bad action number on the tick the limit is met.

## A flash's and a shake's sine

- **IKEMEN GO** works out a palette effect's sine (`sinadd`) and a shake's with Go's `math.Sin`, in float64.
- **vibugen** calls Godot's `sin`. The two may differ in the last bit of a float64. `sinadd` is cut to a whole number afterwards, so a last bit shows only where
  the product is a whole number but for that bit. The effect cases (`harness/oracle/effect_cases.go`) draw periods, times and sizes a character may write: every
  colour is equal, and every shake to the bit as a float32, but for those within 1e-12 of 0, where the sine meets its root.
- **Why:** it is drawing alone: one step of 256 in a colour, or far less than a pixel.

## How many afterimages there may be

- **IKEMEN GO** draws at most `AfterImageMax` afterimages for a player in a frame, 512 in the release's settings (char.go 1551), helpers' included.
- **vibugen** has no such bound but each one's own, 60 kept.
- **Why no character reaches it:** one character draws 60 at most: it would take a player and eight helpers, each with the longest afterimages at once.

## A sprite at a fraction of a pixel

- **IKEMEN GO**'s picture blends the first pixel column of each texel with the texel to its left, by about a fifth, when a body stands at a fraction of a pixel.
- **vibugen** draws every pixel of a texel in the texel's own colour.
- **Measured** [run]: Bola's throw in the release and in the arena with both players at the same positions (x 11.69 and 71.69, 3 pixels a unit), the spark's part left out: 5,899 of
  286,920 pixels differ on one tick (302 of them by more than 8, 59 at most) and 879 of 229,800 on another (9 at most). Every one of player 1's is in the first of a texel's three columns.
  Two other ticks, one with nothing but the stage in the part compared, are equal. The golden images are exact: their sprites stand on whole pixels.
- **Why IKEMEN GO does it: not found.** Its `MSAA` is 0 in that run and its sprites are sampled nearest.
- **What it changes:** the look of an edge, by one pixel. No value a character reads.

## A projectile over a ground that is not at 0

- **IKEMEN GO** has one ground in a fight, at height 0, and gives a projectile a height from it: `postype` left, right, front, back and None, and `projheightbound`.
- **vibugen**'s characters may stand on a ground at any height (`Entity.ground_y`, for games that are no fights). A projectile measures these heights from the ground under the one who fires it, as it is when the projectile is made, and keeps that ground. The orchestrator's decision, 2026-12-28.
- **What it changes in a fight:** nothing. The ground is 0 there, and the traces are the same bytes.

## A projectile's bounds above 2^24

- **IKEMEN GO** keeps `projedgebound`, `projstagebound` and `projheightbound` as int32 and turns them into float32 for each comparison, which rounds a number above 16,777,216.
- **vibugen** refuses such a constant by name.
- **Why no character reaches it:** a bound is a distance on the screen or the stage. Bola's largest is 100, and one a million times farther never ends anything.

## A palette effect whose sine has a period that draws a random or assigns

- **IKEMEN GO** works out `sinadd`'s fourth value twice, and before the other three (bytecode.go 5964-5976): with a `random` in it the generator moves on twice, and an assignment (`:=`) is made twice. A MakeDust's `pos2` is worked out and makes no dust.
- **vibugen** refuses both by name, in PalFX, AllPalFX, BGPalFX, a HitDef and `pos2`; any other value there it does not work out a second time, nor `pos2`'s at all.
- **Why:** none of the benchmark or community characters writes one.

## The clipboard is not kept

- **IKEMEN GO** writes the texts of `DisplayToClipboard` and `AppendToClipboard` for its debug display, and `ClearClipboard` clears them.
- **vibugen** drops the text. A value of theirs that changes something as it is worked out (a `random`, a `:=`) is still worked out, in order.
- **Why:** no trigger reads the clipboard, and a game shows no debug text.

## A gamepad does not shake

- **IKEMEN GO** shakes the player's gamepad for a `ForceFeedback` (bytecode.go 11761-11830), or the opponent's with `self = 0`.
- **vibugen** drops it. As with the clipboard, a value that changes something as it is worked out is still worked out. `self` is refused by name.
- **Why:** nothing a character reads depends on it, and a phone has no gamepad. None of the benchmark or community characters writes `self`.

## Who is played by the computer, and how well, is the game's

- **IKEMEN GO** has a level from 0 to 8 for each player, 0 for a person, which `AILevel` reads. Above 0 its engine presses keys of its own for that
  player, and now and then makes a command true that nobody put in (char.go 13249, input.go 2674-2684); both draw from the world's generator.
- **vibugen** has the level, `World.ai_level` by player number, 0 unless a game sets it, and `AILevel` reads it as IKEMEN GO does [run: probe 88]. It
  presses no key and makes no command true: a character's own AI plays by its states, and whatever else presses is the game's.
- **Why:** how an opponent that is no person plays is the game's to make (the spike's enemies have an AI of its own). A character whose AI is written in its
  states starts on `AILevel` and needs the level alone. A fight with the engine's own keys cannot be compared tick for tick with one without.

## An EnvColor leaves the bars

- **IKEMEN GO** fills the whole 4:3 stage for an `EnvColor` after the fight screen's layer 0 is drawn, and then draws its layers 1 and 2 (system.go 3744-3776): which parts of the life bars stay is the fight screen's own file's choice.
- **vibugen** gives the colour, and which pictures it covers (`World.env_color`, `DrawOrder.Item.covered`) [run: probe 95, on IKEMEN GO's own screen]. What a game has in front of its stage is the game's: the arena's bars and words stay.
- **Why:** the match shell. Nothing a character reads depends on it.

## ModifyExplod works out `under` once

- **IKEMEN GO** works a `ModifyExplod`'s `under` out once more for every explod it changes; every other parameter once (bytecode.go 6588-7198).
- **vibugen** works it out once too.
- **Why:** only an `under` that draws a `random` or assigns with `:=` could tell. None of the 47 characters that compile writes the parameter at all.
