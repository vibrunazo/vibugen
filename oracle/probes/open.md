# Open before the Milestone 0 gate

What the oracle's probes have not settled yet. Each has to be closed, or moved on by a decision, before the gate
(plan section 11) can pass.

| Item | Why it is open | Where it goes |
|---|---|---|
| A Pause, crossed by a changed input | Bola's only Pause needs its anti-combo counter (`var(26)`), which a scripted match does not reach simply | A synthetic fixture (step 4) |
| World X while the camera moves | Probe 7 showed it exact where the camera rests on an integer bound | Settled by S2: its observer writes `pos` directly (`W` lines) |
| The kfm scenarios with and without `system.zss` | Probes 6 and 9 used Bola. Runs with kfm stay local | Step 2, local only |
| A Turns match past its first turn | Probe 23 ran the life recovery (held, with and without `system.zss`), but the trace stops when the next character comes in: the replay writer writes one sync marker, and each fight reads its own | The replay writer, once a fixture needs a second turn |
| A sliding ground hit | Probe 6 meant to show dust and got a throw. Dust has id -1, so no trigger counts it | Step 2, with S2 to see the explod |
| All of a character's variables; the generator's state; events; live projectile and explod ids; global palette effects | Stock Lua cannot read them (probe 5 for the generator) | Settled by S2 on Windows (`spikes/s2/README.md`). Open there: a hit as one event (the trace's header says how repeats show) |
| The headless build on Linux | `GOOS=linux` builds it, but it has not been run. Whether the oracle runs in CI is a later question: it also needs the release's files, which this repository cannot hold | Later |
| The engine's own draw sites | No probe match reached them (`draws.md`): a simultaneous hit, a lie-down recovery, a `random` explod offset, a target drop | A match that reaches them, with S2's `G` lines placing each draw |
| ZSS states the decoder refuses | The oracle runs IKEMEN GO's `common1.cns.zss` and `system.zss`; step 1's decoder accepts only CNS block shapes | Before any trace comparison that enters those states: vibugen's own common states, or a ZSS-aware decoder |
