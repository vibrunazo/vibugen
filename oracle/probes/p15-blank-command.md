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

## Result

To be written after the run.
