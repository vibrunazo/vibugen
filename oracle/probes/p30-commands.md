# Probe 30: the command matcher on vgcmd

The runtime's command matcher (`runtimes/godot/vibugen_runtime/input`) equals IKEMEN GO's own `InputBuffer` and
`CommandList` on 20,076 random cases, through glue written by hand on both sides (`harness/oracle/cmd_cases.go`). This
probe runs the matcher where IKEMEN GO runs it, in a match: the replay's keys, the round's reset, each player's
facing, the order of a tick, and the `command` trigger read by a character's own state. Its expectations come from
IKEMEN GO's own matcher (`oracle -cmdprobe`) and from reading the engine around it, and are committed before the run.
Then `TestCommandProbe` runs the same ticks in the runtime, in its three forms, against the stored trace.

## Set-up

`vgcmd` (`tests/synthetic-fixtures/vgcmd`), on both sides. Its 26 commands are the cases below; its state -1 stores
each command's state in a variable of its own every tick (`var(1) = command = "x"` to `var(25) = command = "heldb"`),
then enters state 1000 once the round starts: the player stands still, with no control. No `[Defaults]`: a command has
IKEMEN GO's own time 15 and buffer.time 1 unless it writes its own. The input (`p30.input`) presses nothing before
frame 150, only a, b, c, x, y, z and the directions (s is the start button), and gives each case a window of its own.
P1 faces right, P2 left; P2 repeats five cases mirrored.

```bash
VG_CHARS=tests/synthetic-fixtures/vgcmd bash oracle/run.sh <release> <run folder> oracle/probes/p30.input <out folder> \
  -p1 vgcmd/vgcmd.def -p2 vgcmd/vgcmd.def -vgvars 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25
python oracle/probes/p30-check.py <out folder>/p30.trace
```

The same with `VG_ENGINE=spikes/s2/headless/headless.exe` gives the headless trace, which is stored if its
stock-visible lines equal stock's (`oracle/README.md`).

## Expected, written before the run

**Computed by IKEMEN GO's own matcher.** `p30-expected.txt` lists, for each player and variable, the ticks on which it
reads 1: `oracle -cmdprobe` compiles vgcmd's commands and the release's `data/common.cmd` with IKEMEN GO's own code
(`compileCmd`, as compiler.go does for a MUGEN character), and runs each player's list through IKEMEN GO's own
`InputBuffer` and `CommandList.Step` on the script's keys from tick 0, P2 with back and forward swapped, SOCD method 0.
`p30-check.py` requires the trace to read exactly that, and the E line's `cmds` field, which the tracer reads through
IKEMEN GO's Lua `command("x")`, to agree with var(1) on every tick.

**Read in IKEMEN GO's source**, what the computed table assumes of the engine around the matcher:
1. The round's reset empties every command list before the round's first tick (system.go 2525). From tick 0,
   `CharList.action` runs `commandUpdate` first (char.go 13382), and a player's state -1 runs after it in the same
   tick (`actionRun`): var(n) on tick t is the command's state after tick t's `Step`, on the replay's frame t (probe
   15's a+b on frame 15 read on tick 15).
2. Nothing else resets them: `inputWait` is false until the round ends (char.go 9297-9312); no Lua file of the
   release calls `playerBufReset`; `commandBufReset` resets the menus' lists, not a character's. So `rel_a` (`~a`, a
   never pressed) reads 1 on tick 0, the first tick after the reset, and on no tick before a is first released (209).
3. `updateFBFlip` (char.go 6508-6531): `input.fbflipenemydistance` is -1 (IKEMEN GO's default and the release's
   `common.const`), so back and forward swap only while a player faces left: P2's L is forward.
4. The pin's `SOCDResolution = 0` (`oracle/config/config.ini`) applies to a replay's keys too (`InputUpdate`): L and R
   together reach the buffer as back and forward together.
5. In state 1000 the player has no control, so `commandUpdate`'s automatic turn and `actionRun`'s hard-coded keys
   never act; nothing turns either player.

**The cases**, each read from `Command.Step` and `InputBuffer.State`; the computed table agrees with every one (P1
unless named; a tick is the one a variable reads 1 on):

| var | command | definition | expected in its window |
|---|---|---|---|
| 1 | `x` | `x` | 150 |
| 2 | `rel_a` | `~a` | 0, the reset; then each release of a: 209, 270 |
| 3 | `ch30a` | `~30a` | a held 29 ticks (180-208): not on 209; 30 ticks (240-269): 270 |
| 4 | `holdF` | `/F` | 300-304, and P2's (L) 300-304 |
| 5 | `chB_F_a` | `~30B, F, a` | back held 29 ticks: not on 360; 30 ticks: 421; P2's (R, L, a) 421 |
| 6 | `qcfx10` | `~D, DF, F, x`, time 10 | ~D and DF on 453 (they run forward), x on 463, the window's last tick: 463; P2 463. x on 514, a tick after its window: not |
| 7 | `qcfa` | `~D, DF, F, a`, time 15 | 553 |
| 8, 9 | `gtF`, `gtc` | `~D, DF, >F, c`; `~D, DF, F, >c` | never (`docs/ikemen-vs-mugen.md`) |
| 10 | `qcfc` | `~D, DF, F, c` | 603 |
| 11 | `gtkept` | `a, >b` | a held 650-652, b on 652: 652 |
| 12, 13 | `gtbroken`, `nogt` | `y, >z`; `y, z` | x between y and z: never; 682 |
| 14, 15 | `dollarD`, `plainD` | `$D`; `D` | DB held from 720: `$D` 720, `D` not; D alone from 725: both 725 |
| 16, 17 | `dollarF`, `plainF` | `$F`; `F` | DF held from 760: `$F` 760, `F` not |
| 18 | `ab` | `a+b` | together on 800: 800; a tick apart (830, 831): not |
| 19, 20 | `buf1`, `buf5` | `z`, buffer.time 1 and 5 | 860; 860-864 |
| 21, 22 | `FF`, `FxF` | `F, F` (`F, >~F, >F`); `F, x, F` | 902, and P2's 902; x between (930-932): `FF` not, `FxF` 932 |
| 23 | `socdBF` | `$B+$F` | L and R together on 960: 960, P1 and P2 |
| 24 | `twice` | `b+c`; and `~D, DF, F, y` | 1000; 1033; b+c on 1063 completes the first way and clears the second's progress, so y on 1064: not |
| 25 | `heldb` | `~D, DF, F, b` | b held from 1100, before the motion: not |
| 20 | `buf5` | `z`, buffer.time 5 | z on 1150 and again on 1153, while its buffer counts: 1150-1157 |

Other ticks the table lists are other cases' keys read by these commands too: `x` on every x, `holdF` while F is held
alone, `qcfc` and `heldb` on 1063 (b+c after a quarter circle).

## The runtime's comparison

`TestCommandProbe` (compiler/backend-godot) compiles vgcmd, decodes the probe's replay into each tick's keys, and runs
the stored trace's players from tick 140, the round's first in state 1000, to 1199, in the plain form, the fallback
form and the interpreter, comparing every V line of both players. Each player's commands at the seed tick are rebuilt
from tick 0, on the trace's facing, from the reset (`TraceLib._replay_commands`); the rebuild stops if a player turns,
is in a hit pause, or the round ends before the seed. The order of each command's steps in the data is compared with
the compiled command's own.

## Result (run 2026-12-11: stock IKEMEN GO v1.0.0, pin `4039b877ca032513`; the headless build, pin `7a193838568afd95`)

**Stock: 49 of the 50 variables, and the `x` digit of every E line, read as the table said; one assumption failed.**
Every case held on its tick: the window's last tick and the one after it, both charges one tick short and on time,
`>` kept and broken, both `>` cases that never complete, `$` against the plain key, the buffer of 1 and of 5 and its
renewal, the repeated direction, the name defined twice and the `ClearName` that undoes the second way, the button
held from before, back and forward together, and P2's five cases with back and forward swapped. The E line's `cmds`
digit for `x` agreed with var(1) on all 2,400 player ticks.

What failed is expectation 1's timing of the reset: `rel_a` did not read 1 on tick 0, for either player (the committed
table, `git show cf93f1b:oracle/probes/p30-expected.txt`, said it would). Its later readings all held. So the command
lists are updated at least once with no key between the round's reset and the trace's tick 0, and `rel_a`'s first
reading falls before the trace begins. The trace's tick 0 is the engine's frame 2 (`docs/tick-spec.md` section 6), and
the record the replay gives tick t is record t (every case above landed on its tick). The table in this folder is now
`oracle -cmdprobe -preframes 2`, which updates the lists twice with no key before tick 0, and the trace equals it; one,
two or three such updates give the same table, so the count is read, not shown (`docs/tick-spec.md`).

**Headless:** its 6,000 `T`, `E` and `V` lines equal stock's. `traces/p30-tev.trace` is its slice (`tev-slice.py`, with tick 140): the
header, every tick's `T`, `E` and `V` lines and tick 140's `W` lines; `p30-check.py` passes on it. (Since Milestone 1b
step 2 the slice keeps tick 139's `W` lines instead, and the runtime's comparison starts from tick 139:
`traces/README.md`.)

**The runtime:** `TestCommandProbe`, ticks 141 to 1199, both players: 21,180 `E` fields and 52,950 `V` values compared
in each of the plain form, the fallback form and the interpreter, 0 differ. The data's order of each of the 30
commands' steps equals the compiled command's own. The rebuild of each player's commands before the seed replays the
two updates with no key, then ticks 0 to 140. Plants, each failing all three forms: no rebuild before the seed (2
differ, `rel_a` on tick 141 for each player, the first update after a reset), the back and forward swap ignored (64),
each tick given the keys of the tick before (250), `commandUpdate` without `Step` (189).
