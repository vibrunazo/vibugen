# Probe 24: the dust of a sliding ground hit

Open since probe 6 (`p6-common-states.md`), which meant to show it and got a throw: `data/system.zss` makes dust under
a character that slides on the ground while being hit, and on landing. The dust is an explod with no id, so no
trigger counts it; only the headless build's `X` lines show it.

## Set-up

Probe 18's run (`tests/synthetic-fixtures/vghit` against itself, no input, `p18.input`) on the headless build, as
pinned and with no common states (`VG_STATES=`). P1's HitDef hits P2 on tick 140 with `ground.velocity` -3,
`ground.slidetime` 6, `ground.hittime` 10, `pausetime` 8, 10.

```bash
VG_ENGINE=spikes/s2/headless/headless.exe VG_CHARS=tests/synthetic-fixtures/vghit bash oracle/run.sh <release> \
  <run folder> oracle/probes/p18.input <out> -p1 vghit/vghit.def -p2 vghit/vghit.def
VG_STATES= VG_ENGINE=spikes/s2/headless/headless.exe VG_CHARS=tests/synthetic-fixtures/vghit bash oracle/run.sh \
  <release> <run folder> oracle/probes/p18.input <out without> -p1 vghit/vghit.def -p2 vghit/vghit.def
```

## Expected, written before the run

Read in IKEMEN GO's source: `data/system.zss` state +1 (dust when the character is in move type H, standing or
crouching, or in state 52, at y 0, and its world x moved by 1 or more since the last tick's state +1; then it stores
its world x), char.go `actionRun` (state +1 runs after the character's own state and before `posUpdate`, so it sees
the move of the previous tick's update; `makeDustSpacing` counts up once a tick at its end) and `makeDust` (an explod
of the fight effects' animation 120 when the count has reached the spacing, 3, which resets it to 0). Probe 18's result
gives P2's moves: 3 on tick 151, then 2.55 and 2.1675; read in `common1.cns.zss` 5001, the stand friction 0.85
continues to time 6 (tick 157), where `velMul` 0.6 brings the move under 1.

1. **With `system.zss`:** P2's moves of 1 or more are on ticks 151 to 156 (3, 2.55, 2.1675, 1.84, 1.57, 1.33), so state
   +1 finds a move on ticks 152 to 157. The spacing lets the first through at once and then one every 3 ticks: dust
   on 152 and 155, and on no other tick. Each is an explod of P2's, id -1, animation 120. P1, in move type A, makes
   none. No other explod in the run.
2. **Without `system.zss`:** no explod at all; every `T`, `E`, `P` and `W` line the same as with it (the dust changes
   nothing a character can read).

## Result (run 2026-12-10, headless)

**Both held.**

1. With `system.zss`: P2's world x moved 3, 2.55, 2.1675, 1.84, 1.57, 1.33 on ticks 151 to 156, then 0.68 on 157 and
   nothing after. Dust appeared on 152 and 155 and on no other tick: two explods of P2's (id 57), id -1, animation
   120, each listed for 27 ticks (152 to 178, 155 to 181). No other explod.
2. Without `system.zss`: no `X` line at all, and the `T`, `E`, `P` and `W` lines are identical to the pinned run's.

So, for the Godot runtime: state +1's dust is drawn only, and nothing a character reads depends on it; it needs the
rule above (move type H standing or crouching, or state 52, at y 0, the previous update's move at least 1, one in 3
ticks) and the fight effects' animation 120.
