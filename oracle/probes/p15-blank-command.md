# Probe 15: a command's second, blank definition

Under the pin, the release's `data/common.cmd` adds 18 commands to every character. Among them is `recovery` with no
`command` at all, a blank definition, beside the one a character usually has. If a blank definition could match,
`command = "recovery"` would be true every tick for every character, which is a finding about all of them.

## Set-up

`ord` (`tests/synthetic-fixtures/ord`) with its own `recovery` on `a+b`. Its state -3 stores, every tick,
`var(55) = command = "recovery"`, counts it in `var(56)`, and stores `var(57) = command = "menu"`: `menu` has only the
configuration's blank definition. Probe 14's input, plus P1's `a` and `b` together on record 15 (`p15.input`).

The frontend shows the two definitions: `recovery` from `ord.cmd` line 23 (origin `character`, one step) and from
`data/common.cmd` line 6 (origin `configuration`, no steps); `menu` only from `data/common.cmd` line 145, no steps.

```bash
VG_CHARS=tests/synthetic-fixtures/ord bash oracle/run.sh <release> <run folder> oracle/probes/p15.input <out folder> \
  -p1 ord/ord.def -p2 ord/ord.def \
  -vgvars 1,2,3,4,5,7,8,9,11,22,30,40,41,42,43,44,45,46,50,51,52,53,54,55,56,57,f1,f2,f3,f10,f11,f20,f21
```

## Expected, written before the run

Read in IKEMEN GO's source:
- `Command.Step` (input.go) returns at once for a command with no steps, before anything can complete it, so its
  buffer timer is never set; it only counts down from 0.
- The `command` trigger (char.go `Char.command`) is true when any definition of the name has its buffer timer above
  0. The only other writer of the timer is `CommandList.Assert`, the `AssertCommand` controller, which `ord` does not
  use. The AI's cheat does not apply: both slots are human.

So a blank definition never matches, and adds nothing to the other:
1. P1: `var(55)` is 1 on tick 15 only (`a+b`, `buffer.time` 1); `var(56)` is 1 from tick 15. Every other tick
   `var(55)` is 0, from tick 0.
2. P2 (no input): `var(55)` and `var(56)` 0 throughout.
3. Both: `var(57)` (`menu`, blank only) 0 throughout.
4. Everything probe 14 checks still holds (`p14-check.py` on this trace): the reads added here change nothing else.

## Result (run 2026-12-10, stock IKEMEN GO v1.0.0, pin `df699ddbe518b4cf`)

**All four held.** P1's `recovery` is true on tick 15 only, and its count is 1 from tick 15; P2's never; `menu` never,
for either, over ticks 0 to 119. `p14-check.py` on this trace: 27 checks, none failed.

So a blank definition never matches. Of the 18 commands `data/common.cmd` adds, 16 are blank: all 12 that share a name
with a character's command (`recovery`, `holdfwd`, `holdback`, `holdup`, `holddown`, `x`, `y`, `z`, `a`, `b`, `c`,
`start`) and `d`, `w`, `m`, `menu`. They change no command a character defines. Only `TagShiftBack` (on `d`) and
`TagShiftFwd` (on `w`) have keys, IKEMEN GO's own, under names a MUGEN character does not use.

What the blank ones do change is what compiles: the compiler refuses a `command` trigger naming a command that does
not exist ("Command doesn't exist"), and under the pin these 16 names always exist. A character that reads
`command = "holdfwd"` without defining it compiles under the pin, and the trigger is always false.

That refusal has been run, by accident: `TestSyntheticFixtures` compiles `ord` under the pin in the tests' engine
folder of ours, whose `common.cmd` at first defined only `vg common`. From f450ee4 the compile of `ord` failed with
"ord.cns:412: Command doesn't exist: menu", until bac6ac3 gave that file a blank `menu` (and `recovery`) as the
release has.

## The runtime (run 2026-12-11: stock pin `aa9fff18a3bfce34`, headless `e433304e634ce67c`)

The headless run's 1,560 `T`, `E` and `V` lines equal stock's; `traces/p15-tev.trace` is its slice (`tev-slice.py`,
with tick 0's `W` lines). ord's states do not run in the runtime yet (the backend refuses some of its triggers, and it
acts from its intro), so `TestBlankCommandProbe` runs its commands alone (`runtimes/godot/harness/cmd_trace.gd`): the
runtime's `commandUpdate` on the probe's replay, each tick's facing, state and control taken from the trace, the
command data the backend writes, which holds ord's recovery and the configuration's blank recovery and menu (from the tests' engine folder's `common.cmd`, which has a blank recovery and menu as the release's
`data/common.cmd` does). Ticks 0 to 119, both players: var(55),
var(56) and var(57), 720 values, 0 differ; recovery is true on P1's tick 15 only. Planted: a blank command buffered,
719 differ; the keys a tick late, 3 differ.

