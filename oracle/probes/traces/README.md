# Stored traces

Made by the headless build (spike S2) under the final pin (pin hash `29a5115b52ede4fc`; `9634941b14d9ff67` for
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
| `p12-ticks139-169.trace` | `p12.input` | `VG_CHARS=tests/synthetic-fixtures/ops`, `-p1 ops/ops.def -p2 ops/ops.def -vgvars` (the list `rows.py vars` writes); ticks 139 to 169 only, pin `cad8c4313d0a4267` |
| `p28-ticks139-169.trace` | `p28.input` | `VG_CHARS=tests/synthetic-fixtures/vgnan`, `-p1 vgnan/vgnan.def -p2 vgnan/vgnan.def -vgvars 10,f10,11,f11,12,f12,f13,14,f14`; ticks 139 to 169 only, pin `d5d01d3085789cd1` |
| `p29-ticks139-169.trace` | `p29.input` | `VG_CHARS=tests/synthetic-fixtures/vgblock`, `-p1 vgblock/vgblock.def -p2 vgblock/vgblock.def -vgvars 10,20,21,22,23,24,25,f26,27,29`; ticks 139 to 169 only, pin `e82347bd77f90255` |

They are examples of the format, not goldens. Probes 1 to 5 first ran on the release's stage, before the pin had one
of its own; `rerun-pin.md` reruns every probe under the final pin.

Rerun again the same day when the headless binary became reproducible (`spikes/s2/README.md`, "A reproducible
binary"): the binary's hash, and so the pin, changed; every other line of all five is the same.

`p28-ticks139-169.trace` is probe 28's slice, made the same way (stock pin `426e77636a294608`, the same `T`, `E`, `P`
and `V` lines): `TestNonFiniteProbe` compares the runtime's three forms against it.

`p29-ticks139-169.trace` is probe 29's slice, made the same way (stock pin `ed3dec77857f6bd4`, the same 850 `T`, `E`,
`P` and `V` lines): `TestBlockProbe` compares the runtime's three forms against it.

`p12-ticks139-169.trace` is the one golden here: the reference step 3 of Milestone 1a compares the Godot runtime
against (`compiler/backend-godot`, `TestOpsTrace`). Probe 12's page holds its table, not its trace; this slice is the
ticks around ops's entry into state 1000 (tick 140) and the 29 after, from a headless run whose `T`, `E`, `P` and `V`
lines equal stock's (stock pin `965eb07b9dbf75d6`). `TestOpsStoredTrace`, given a fresh headless trace in `VG_P12_TRACE`, checks
that the slice is still what the oracle gives, header and pin included.
