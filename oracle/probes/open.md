# Open before the Milestone 0 gate

What the oracle's probes have not settled yet. Each has to be closed, or moved on by a decision, before the gate
(plan section 11) can pass.

| Item | Why it is open | Where it goes |
|---|---|---|
| A Pause, crossed by a changed input | Bola's only Pause needs its anti-combo counter (`var(26)`), which a scripted match does not reach simply | A synthetic fixture (step 4) |
| World X while the camera moves | Probe 7 showed it exact where the camera rests on an integer bound. While it moves, `posX()`'s 32-bit `pos - cam` can round | S2, tracing `pos[0]` directly |
| The kfm scenarios with and without `system.zss` | Probes 6 and 9 used Bola. Runs with kfm stay local | Step 2, local only |
| A Turns match showing the life recovery | Why `system.zss` stays (probe 6) was read, not run | Step 2 |
| A sliding ground hit | Probe 6 meant to show dust and got a throw. Dust has id -1, so no trigger counts it | Step 2, with S2 to see the explod |
| All of a character's variables | The trace's hash covers `var(0..59)` and `fvar(0..39)`, and says so in its header. IKEMEN GO's variables have no upper index | S2 |
| The generator's state in every record | Stock Lua cannot read it without drawing (probe 5) | S2 |
| Events (sounds, hits), live projectile and explod ids, global palette effects | Not readable through stock Lua | S2 |
| The engine's own draw sites | No probe match reached them (`draws.md`): a simultaneous hit, a lie-down recovery, a `random` explod offset, a target drop | A match that reaches them, with S2 placing each draw |
| `var(3)` reads 0 on tick 0 | Tick 0's states draw, yet the traced variable is 0 (`draws.md`) | Step 2 or S2 |
| ZSS states the decoder refuses | The oracle runs IKEMEN GO's `common1.cns.zss` and `system.zss`; step 1's decoder accepts only CNS block shapes | Before any trace comparison that enters those states: vibugen's own common states, or a ZSS-aware decoder |
