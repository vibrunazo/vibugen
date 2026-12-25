# Probe 75: a HitDef that outlives its state

Milestone 1d's step 4. `kfm`'s states 1051 and 1061 say `hitdefpersist = 1`, and until this probe no fixture and no state of Bola's did: only `kfm`'s matches, which run when asked, could tell a wrong one.
The reading and the expectations were written before any run. IKEMEN GO's lines are v1.0.0's.

## What IKEMEN GO does, read

1. A Statedef's **`hitdefpersist`** (bytecode.go 4902-4909): when it is false, entering the state resets the HitDef and its guard distances. The compiler writes a 0 for a Statedef that leaves it out
   (compiler.go 6651-6660), so left out and 0 are one thing. It may be an expression.
2. A HitDef that is kept hits from the next state with the attr it was given: the state's own type changes nothing in it.
3. **After contact** (char.go 12537-12541, 1018-1022) a HitDef with `hitonce` other than 0 has its state type replaced by the character's and is marked spent. One without `hitonce` stays as it is, but whom it hit is
   kept (`hitdefTargets`), and it does not hit them again.
4. `MoveContact` begins again in the next state, for `movehitpersist` is left out in all of them.
5. **HitDefAttr** reads the attr while the move type is A.

## The fixture

`tests/synthetic-fixtures/vghdp` against itself. P1 stands 40 units from P2 and goes through eight cases, 60 ticks each, by a clock, `var(1)`. In each it enters a state that has the HitDef, and from there the next one, for 20 ticks, whose
animation has an attack box that reaches P2. In cases a to e and g the first state's animation has none and lasts 3 ticks; in f and h it has one and lasts 30, until P2 stands again.

```bash
VG_ENGINE=spikes/s2/headless/headless.exe VG_STCOMMON=common/vibugen-common.cns VG_CHARS=tests/synthetic-fixtures/vghdp bash oracle/run.sh <release> <run> oracle/probes/p75.input <out> \
  -p1 vghdp/vghdp.def -p2 vghdp/vghdp.def -vgvars 1,3,4,5
python oracle/probes/p75-check.py <out>/p75.trace
```

## Expected

| Case | The next state says | attr | P2 loses | While in the next state: HitDefAttr = SCA, NA | = S, NA | MoveContact |
|---|---|---|---|---|---|---|
| a | `hitdefpersist = 1` | S, NA | 10 | yes | yes | yes |
| b | nothing | S, NA | 0 | no | no | no |
| c | `hitdefpersist = 0` | S, NA | 0 | no | no | no |
| d | `hitdefpersist = var(2)`, 1 | S, NA | 10 | yes | yes | yes |
| e | the same, 0 | S, NA | 0 | no | no | no |
| f | 1; the HitDef has hit already | C, NA | 10, once | yes | **no** | no |
| g | 1, in a state of type A | S, NA | 10 | yes | yes | yes |
| h | as f, with `hitonce = 1` | C, NA | 10, once | yes | **yes** | no |

The runtime: 0 values differ, in the three forms.

**Least sure of**: h's two reads, for the spent mark is a bit of the attr itself; and the tick of the hit in a, d and g, the one the next state is entered on or the one after.
