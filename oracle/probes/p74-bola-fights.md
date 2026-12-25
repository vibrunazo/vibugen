# Probe 74: generated fights of Bola against Bola

Probe 73's generated fights with the project's own character, whose traces may be kept, so these run in every full run. The keys are nobody's choice: `fight-gen.py` draws them from a seed, weighted towards Bola's
own commands and walking into range.

| Run | Seed | Frames | Both players | Reaches |
|---|---|---|---|---|
| a | 8 | 2,400 | as they are | one round |
| b | 10 | 2,400 | 3,000 power | one round |
| c | 12 | 2,400 | 120 life | a KO and the next round |
| d | 14 | 2,400 | 3,000 power, 120 life | a KO and the next round |

```bash
python oracle/probes/fight-gen.py chars/bola-v1.1/PROG/bola.cmd chars/bola-v1.1/PROG/bola.cmd <seed> 2400 oracle/probes/p74<run>.input 200 xy,ab,Db
VG_ENGINE=spikes/s2/headless/headless.exe VG_STCOMMON=common/vibugen-common.cns VG_CHARS=tests/synthetic-fixtures/vgbolagold bash oracle/run.sh <release> <work> oracle/probes/p74<run>.input <out> \
  -p1 bola-v1.1/bola.def -p2 bola-v1.1/bola.def -s chars/vgbolagold/stage.def [-p1.power 3000 -p2.power 3000] [-p1.life 120 -p2.life 120]
```

**What is kept out of the fights**: x and y together, a and b together, and b while crouching (`xy,ab,Db`): they lead to states of Bola's that are not compiled yet (its helpers and projectiles). The seeds were chosen
by what IKEMEN GO did with them: 8, 10, 12 and 14 are the first four whose intro is not state 192 for either player, which makes a helper. None of the four enters a state with a controller the build refuses.

## Expected, written before the runtime ran them

**0 values differ** in any run or form, and no run stops by name. IKEMEN GO's runs were made first, to choose the seeds; only their states were looked at.

**Least sure of**: two attacks on one tick, hits in the air by moves no probe has used, and the second round, which begins with whatever the first left.

## Result, 2026-12-25

Run: as expected. **0 values differ** in the four runs, in the plain form, the fallback and the interpreter, and none stops (`TestBolaWorld74a` to `d`, commit 5335064). Nothing was corrected on the way.

Between them the four enter the states and run the controllers that `compiler/backend-godot/testdata/p74a-coverage.txt` to `p74d-coverage.txt` list; the tests hold those lines.
