# Stored traces

Made by the headless build (spike S2) under the final pin (pin hash `9fd038ac29419e8d`; `8479157ca956492b` for
`p11.trace`, whose pin covers `fx`'s files), with vibugen's stage, and Bola or the synthetic fixture `fx` only. Each
header carries the run's seed. Rerun on 2026-12-10 when the tracer began writing the seed: against the traces stored
before (pin `fc47d8cdc277393b`), every `T`, `E`, `P`, `V`, `G`, `W`, `X` and `F` line was identical; the differences
were the observer's later additions only (`L` lines, `freqmul` on `Z` sound lines, the state fields of `J` lines). Each one's stock-visible lines were checked against a stock run of the same scenario (`oracle/README.md`).

| Trace | Input | Flags |
|---|---|---|
| `p1.trace` | `p1.input` | |
| `p4-entities.trace` | `p4-entities.input` | `-p1.power 3000 -p2.life 1` |
| `p7-edge.trace` | `p7-edge.input` | |
| `p8-base.trace` | `p8-base.input` | |
| `p11.trace` | `p11.input` | `VG_CHARS=tests/synthetic-fixtures/fx`, `-p1 fx/fx.def -p2 fx/fx.def -vgvars 10,...,46,f30,...,f34` (the list in `p11-disputed.md`) |
| `p12-ticks139-169.trace` | `p12.input` | `VG_CHARS=tests/synthetic-fixtures/ops`, `-p1 ops/ops.def -p2 ops/ops.def -vgvars` (the list `rows.py vars` writes); ticks 139 to 169 only, pin `71a3365103c33091`, re-pinned `74e6544e828c5e54` on 2026-12-14 (the pin's `VSync = 0`; every other line the same) |
| `p28-ticks139-169.trace` | `p28.input` | `VG_CHARS=tests/synthetic-fixtures/vgnan`, `-p1 vgnan/vgnan.def -p2 vgnan/vgnan.def -vgvars 10,f10,11,f11,12,f12,f13,14,f14`; ticks 139 to 169 only, pin `9fd438e390cc2f6f` |
| `p15-tev.trace` | `p15.input` | `VG_CHARS=tests/synthetic-fixtures/ord`, `-p1 ord/ord.def -p2 ord/ord.def -vgvars` (the list in `p15-blank-command.md`); every tick's `T`, `E` and `V` lines and tick 0's `W` lines only (`tev-slice.py`), pin `e433304e634ce67c`, re-pinned `640d53a0542ea214` on 2026-12-14 (the pin's `VSync = 0`; every other line the same) |
| `p30-tev.trace` | `p30.input` | `VG_CHARS=tests/synthetic-fixtures/vgcmd`, `-p1 vgcmd/vgcmd.def -p2 vgcmd/vgcmd.def -vgvars 1,...,25`; every tick's `T`, `E` and `V` lines and tick 139's `W` lines only (`tev-slice.py`), pin `7a193838568afd95`, re-pinned `24185fbd2826be09` on 2026-12-14 (the pin's `VSync = 0`; every other line the same) |
| `p29-ticks139-169.trace` | `p29.input` | `VG_CHARS=tests/synthetic-fixtures/vgblock`, `-p1 vgblock/vgblock.def -p2 vgblock/vgblock.def -vgvars 10,20,21,22,23,24,25,f26,27,29`; ticks 139 to 169 only, pin `10d08c9850181005` |
| `p35-ticks139-239.trace` | `p35.input` | `VG_CHARS=tests/synthetic-fixtures/vganim`, `-p1 vganim/vganim.def -p2 vganim/vganim.def -vgvars 20,...,35,37,38,39,40,41` (the list in `p35-anims.md`); ticks 139 to 239 only, pin `efc7c89986a484da` |
| `p39-tev.trace` | `p39.input` | `VG_CHARS=tests/synthetic-fixtures/vgphys`, `-p1 vgphys/vgphys.def -p2 vgphys/vgphys.def -vgvars f20,...,f29,30,...,45` (the list in `p39-phys.md`); every tick's `T`, `E` and `V` lines to tick 419, and every line of ticks 139 to 419, pin `f5cf0e0b919d88b0` (re-cut for step 3's follow-up; `-vgvars` adds 48, f33, 56 and 60, p39-phys.md) |
| `p40-tev.trace` | `p40.input` | the same, with var 46 added to `-vgvars`; every tick's `T`, `E` and `V` lines to tick 469, and every line of ticks 139 to 469, pin `f5cf0e0b919d88b0` |
| `p41-tev.trace` | `p41.input` | Bola on both sides, `VG_STCOMMON=common/vibugen-common.cns` (the ours arm: vibugen's common states beside Bola); every tick's `T`, `E` and `V` lines and every line from tick 400, pin `c26ce2a1e113eb9b`. The stock arm writes the same lines (p41-common.md) and is not stored |
| `p42-tev.trace` | `p42.input` | vgcommon on both sides, `VG_STCOMMON=common/vibugen-common.cns` (the ours arm); every tick's `T`, `E` and `V` lines and every line from tick 139, to tick 859 (the second run, with noautoturn set alone), pin `c981cd2b944538ea`. The stock arm writes the same lines (p42-common.md) and is not stored |
| `p42-640-tev.trace` | `p42.input` | the same with `vgcommon640.def` on both sides (localcoord 640), pin `c981cd2b944538ea` |
| `p43-tev.trace` | `p43.input` | Bola against vgcmd on vgbolagold's stage (probe 34's set-up), `VG_STCOMMON=common/vibugen-common.cns` (the ours arm); every tick's `T`, `E` and `V` lines and every line from tick 139, to tick 1359 (the second run, with three windows facing left), pin `7106ff96daa420bd`. Its command states (`VG_CMDS=oracle/probes/p34-names.txt`) are `p43/p43.cmds`. The stock arm (pin `2b0973043ed729e9`) writes the same `T`, `E`, `P` and `V` lines and command states as far as it ran (to tick 1260: run.sh's 120 s limit stopped it, with the display asleep), and on every tick when run again under the pin with `VSync = 0` (pin `8dc8464ebdebda55`) |
| `p45a-tev.trace`, `p45a-640-tev.trace` | `p45a.input` | vgcommon (and `vgcommon640.def`) on both sides, `VG_STCOMMON=common/vibugen-common.cns` (the ours arm), made by the headless build that writes the camera's `K` line (`ab26b75b9db9a354`); every tick's `T`, `E` and `V` lines and every line from tick 139, to tick 999, pin `7493a4c4074cbf06` |
| `p46-tev.trace` | `p46.input` | Bola against vgcmd on vgbolagold's stage, the ours arm, the same build; every tick's `T`, `E` and `V` lines and every line from tick 139, to tick 1449, pin `88e0882004dca0d6` |
| `p44a-tev.trace` to `p44j-tev.trace` | `p44a.input` to `p44j.input` | vgpush on both sides (p44f: `vgpush640.def` as P2), `VG_CHARS=tests/synthetic-fixtures/vgpush`, the ours arm, the same build; every tick's `T`, `E` and `V` lines and every line from tick 139, to the run's last tick (599; 899 for p44d; 699 for p44g and p44h), pin `e28b0a7fcbf2e537` |
| `p47-tev.trace` | `p47.input` | vgrand on both sides, `VG_CHARS=tests/synthetic-fixtures/vgrand`, the ours arm, the same build; every tick's `T`, `E` and `V` lines and every line from tick 139, to tick 599, pin `b75dd112900cb6e1` |
| `p48i-tev.trace`, `p48j-tev.trace` | `p48i.input`, `p48j.input` | p48i: `vgedge640.def` as P1, vgedge as P2; p48j: vgedge on both sides; `VG_CHARS=tests/synthetic-fixtures/vgedge` with states 1810 and 1811, the headless arm with `VG_STCOMMON=common/vibugen-common.cns`; every tick's `T`, `E` and `V` lines and every line from tick 139, to tick 779 (p48i) and 699 (p48j), pin `3041bb20b3a5481a`. p48a to h, rerun on this fixture, equal their stored slices on every line but the header |
| `p49a-tev.trace`, `p49b-tev.trace`, `p49c-tev.trace` | `p49a.input`, `p49b.input`, `p49c.input` | P1 `vgintroa.def` (p49c: `vgintroa640.def`), P2 `vgintro0.def` (p49b: `vgintrob.def`); `VG_CHARS=tests/synthetic-fixtures/vgintro`, the headless arm with `VG_STCOMMON=common/vibugen-common.cns`; every line from tick 0, to tick 329 (p49a, p49c) and 379 (p49b), pin `7043cbef097c1bb1` |
| `p50-tev.trace` | `p50.input` | vgvrs on both sides; `VG_CHARS=tests/synthetic-fixtures/vgvrs`, the headless arm with `VG_STCOMMON=common/vibugen-common.cns`; every line from tick 0 to tick 161, pin `859c93fad0806e91` (the second part's run; its lines to tick 121 equal the first run's) |
| `p51a-tev.trace` to `p51e-tev.trace` | `p51a.input` to `p51e.input` | vgover on both sides; `VG_CHARS=tests/synthetic-fixtures/vgover`, the headless arm with `VG_STCOMMON=common/vibugen-common.cns`; flags `-p1.color 1 -p2.color 2 -time 2`, run e also `-rounds 1` (the O line's inputs show them); every line of round 1 from tick 0 to 575, 575, 605, 1430 and 360, pin `a54e6dbf7f7517c8` |
| `p52-tev.trace` | `p52.input` | probe 51's set-up with vgover's run f (LifeSet: oracle/probes/p52-lifeset.md), flags `-p1.color 1 -p2.color 2 -time 2`; every line of round 1 from tick 0 to 575, pin `4fecc5220f59d12f` |
| `p53a-tev.trace`, `p53b-tev.trace` | `p53a.input`, `p53b.input` | Bola against Bola on vgbolagold (probe 53, `oracle/probes/p53-movement.md`); `VG_CHARS=tests/synthetic-fixtures/vgbolagold`, the headless arm with `VG_STCOMMON=common/vibugen-common.cns` and `VG_CMDS=oracle/probes/p34-names.txt`; flags `-p1.color 1 -p2.color 2 -s chars/vgbolagold/stage.def`, run b also `-time 2 -p2.life 500`; every line of round 1 from tick 0 to 1539 and 799, pin `dda684955cbdb1b5`; the command states in `../p53/p53a.cmds` and `p53b.cmds` |
| `p55a-tev.trace`, `p55b-tev.trace` | `p55a.input`, `p55b.input` | vghit against itself (probe 55, `oracle/probes/p55-hit.md`, runs a and b); `VG_CHARS=tests/synthetic-fixtures/vghit`, the headless arm with `VG_STCOMMON=common/vibugen-common.cns`; every line of round 1, ticks 0 to 259 (run a) and 0 to 299 (run b), pin `f9001f7cb935f4f9` |
| `p55c-tev.trace` to `p55g-tev.trace` | `p55c.input` to `p55g.input` | vghit against itself (probe 55, runs c to g), as runs a and b: `VG_CHARS=tests/synthetic-fixtures/vghit`, the headless arm with `VG_STCOMMON=common/vibugen-common.cns`; every line of round 1, to the input's last frame; pin `f9001f7cb935f4f9`. Run e no longer checks what it was built for (LifeAdd's minimum damage: its value -0.5 is the integer 0, so nothing happens); kept as a run where nothing hits |
| `p55g2-tev.trace`, `p55i-tev.trace`, `p55e2-tev.trace`, `p55h2-tev.trace`, `p55h2ik-tev.trace` | `p55g2.input`, `p55i.input`, `p55e2.input`, `p55h2.input` (`p55h2ik.input` is the same file under the run's name) | probe 55's runs g2, i, e2, h2 (vghit on both sides) and h2ik (vghitik on both sides), as runs a and b; every line of round 1, to the input's last frame; pin `f9001f7cb935f4f9` |
| `p55h-tev.trace`, `p55h09-tev.trace` | `p55h.input`, `p55h09.input` | probe 55's run h, vghit and vghit09 (a character older than MUGEN 1.0) on both sides, as runs a and b, taken on 2026-12-20 on the fixture as it then was; every line of round 1; pin `f9001f7cb935f4f9` |
| `p56a-tev.trace`, `p56b-tev.trace` | `p56a.input`, `p56b.input` | vggd against itself (probe 56, `oracle/probes/p56-guard-dist.md`); `VG_CHARS=tests/synthetic-fixtures/vggd`, the headless arm with `VG_STCOMMON=common/vibugen-common.cns`; every line of round 1, ticks 0 to 279 (run a), pin `6cb337a7c4766940`, and 0 to 259 (run b, made again with the common states that hold the guard's, step 1c.4), pin `311e7839bff4980d` |
| `p54a-tev.trace`, `p54b-tev.trace` | `p54a.input`, `p54b.input` | vgturn against itself (run a, `vgturn.def`, MUGEN 1.0) and vgturn09 against itself (run b, older than 1.0) (probe 54, `oracle/probes/p54-turn.md`); `VG_CHARS=tests/synthetic-fixtures/vgturn`, the headless arm with `VG_STCOMMON=common/vibugen-common.cns`; every line of round 1 from tick 0 to 259, pin `f07b176418596070` |
| `p48a-tev.trace` to `p48h-tev.trace` | `p48a.input` to `p48h.input` | vgedge on both sides (p48d: `vgedge640.def` as P2; p48e: as P1), `VG_CHARS=tests/synthetic-fixtures/vgedge`, the ours arm, the same build; every tick's `T`, `E` and `V` lines and every line from tick 139, to the run's last tick (799 for p48a; 719 for p48b; 699 for p48c, p48e and p48g; 599 for p48f and p48h; 799 for p48d), pin `4e606bcc864d1489` |

They are examples of the format, not goldens. Probes 1 to 5 first ran on the release's stage, before the pin had one
of its own; `rerun-pin.md` reruns every probe under the final pin.

Rerun again the same day when the headless binary became reproducible (`spikes/s2/README.md`, "A reproducible
binary"): the binary's hash, and so the pin, changed; every other line of all five is the same.

`p28-ticks139-169.trace` is probe 28's slice, made the same way (stock pin `073abcf853a18729`, the same `T`, `E`, `P`
and `V` lines): `TestNonFiniteProbe` compares the runtime's three forms against it.

`p29-ticks139-169.trace` is probe 29's slice, made the same way (stock pin `81fd05303fdbc61f`, the same 850 `T`, `E`,
`P` and `V` lines): `TestBlockProbe` compares the runtime's three forms against it.

`p12-ticks139-169.trace` is the one golden here: the reference step 3 of Milestone 1a compares the Godot runtime
against (`compiler/backend-godot`, `TestOpsTrace`). Probe 12's page holds its table, not its trace; this slice is the
ticks around ops's entry into state 1000 (tick 140) and the 29 after, from a headless run whose `T`, `E`, `P` and `V`
lines equal stock's (stock pin `d2573053a6744fdd`). `TestOpsStoredTrace`, given a fresh headless trace in `VG_P12_TRACE`, checks
that the slice is still what the oracle gives, header and pin included.

Rerun on 2026-12-10 once more, when the release list stopped naming the roster, the screenpack's own files, the stages
and the videos (`oracle/README.md`, "What the fingerprint covers"): each pin changed, every other line of all eight is
the same, and each scenario's stock run (stock pins `a1ac07288a2e3974` for the four on Bola, `8fb9fe256571a6d2` for
`p11.trace`) writes the same `T`, `E`, `P` and `V` lines as its headless run. The headless binary is the same
(`62b925ec57ee62ac`).

`p30-tev.trace` is probe 30's slice of a headless run whose `T`, `E` and `V` lines equal stock's (stock pin
`4039b877ca032513`): `TestCommandProbe` compares the runtime's three forms against it from tick 139, rebuilding each
player's commands from the trace's first tick, and the full run (`tests/full-run.sh`) requires a fresh run's slice to
equal it. Until Milestone 1b step 2 the seed was tick 140 and the slice kept tick 140's `W` lines: the trace does not
hold the animation clock, so the seed moved to the tick before the players enter state 1000, whose change of animation
sets it; the slice's `W` lines moved with it, and every other line is the same.

`p35-ticks139-239.trace` is probe 35's slice, made the same way (stock pin `5a50a6fc2f691ef7`, the same 1,200 `T`, `E`,
`P` and `V` lines): `TestAnimProbe` compares the runtime's three forms against it, the `E` lines' animation and element
included.

`p15-tev.trace` is probe 15's slice of a headless run whose `T`, `E` and `V` lines equal stock's (stock pin
`aa9fff18a3bfce34`): `TestBlankCommandProbe` runs ord's commands, and nothing else of it, through the runtime's commandUpdate on
it (`harness/cmd_trace.gd`), and the full run requires a fresh run's slice to equal it.

`p39-tev.trace` is probe 39's slice of a headless run whose `T`, `E`, `P` and `V` lines equal stock's (stock pin
`bc1fe49a1fd4a837`): every tick's `T`, `E` and `V` lines, which the replay of the keys reads from the round's first
tick (`TraceLib._replay_commands`), and every line of ticks 139 to 419. `TestPhysProbe` compares the runtime's three
forms against it from tick 139 with the replay's keys.

Rerun on 2026-12-14, when the headless observer gained its `K` line (the camera's scale, y target, zoom-in delay,
snap and previous trackers; spikes/s2/driver/s2_observe.go): the headless binary is `ab26b75b9db9a354`, built the same
in two work folders. Each headless pin changed with it; every other line of the slices the full run makes again is the
same, and the headless runs' `T`, `E`, `P` and `V` lines still equal stock's.

Rerun on 2026-12-15, when the headless observer gained its `O` line (the round's state: oracle/probes/p51-timeover.md):
the headless binary is `a3ad19dfc11bc867`. The three slices the full run makes again, `p15-tev.trace`,
`p30-tev.trace` and `p12-ticks139-169.trace`, changed only in their pin line (`tev-slice.py` keeps no `O` line, and
`TestOpsStoredTrace` drops the `O` lines of its fresh run), and the headless runs' `T`, `E`, `P` and `V` lines still
equal stock's. No other slice was rerun: an older slice has no `O` line, and the runtime's tests are to compare `O`
only where a slice holds it.

Rerun on 2027-01-01, when the headless observer's sound lines gained volume, low priority, loop, pan and abspan, and it began to write StopSnd and
SndPan (oracle/probes/p89-small.md): the headless binary is `4e79b5c131d832be`. The three slices the full run makes again changed only in their
pin line: none of them has a sound. No other slice was rerun: the runtime's tests compare the new fields only where a slice holds them.

Rerun on 2027-01-01, when the headless observer gained its lines D, N and Q (a picture turned, sized or blended; EnvColor; an explod whole:
oracle/probes/p93-pictures.md): the headless binary is `9fc9ad7c4b2fb478`. The three slices the full run makes again changed only in their pin
line. Probe 88's three were made again, for what the new lines hold of them. The slices of probes 88 and 91 to 93 are the headless traces without
their F, K and L lines (p88a also without G), each run made as its probe's page says; stock writes the same T, E and P lines.

Rerun on 2026-12-15, when vgover gained probe 52's run f: probe 51's five runs, headless, write every line of their
slices again but the pin, which hashes the fixture's files (`4fecc5220f59d12f`, was `a54e6dbf7f7517c8`). The stored
slices keep their old pin line.
