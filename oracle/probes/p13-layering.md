# Probe 13: the frontend's driver reads the pin as IKEMEN GO merges it

The frontend's driver (`compiler/cns/vg_driver.go`) layers the pin, `oracle/config/config.ini`, over IKEMEN GO's
defaults with a reader of its own, written from `config.go`: a key of the file replaces the default of the same name,
the first value of a repeated key wins, and keys are case-sensitive. That was read, not run. IKEMEN GO rewrites the
configuration file it is given, with every setting as it merged them (`oracle/run.sh`), so an oracle run leaves the
engine's own merge in its run folder.

## Set-up

Any oracle run under the pin: here `p1.input` on stock IKEMEN GO v1.0.0, pin `63952a63ab7f908e`. The check compares
what the compile reads from the configuration, the motif and the `[Common]` lists (states, commands, constants,
animations, effect packs), as the driver reads them from the pin over the defaults, with the same values read from
the engine's rewritten file alone, with no defaults under it.

## Expected, written before the run

The driver's reading, as committed in 4116e66 before this run: motif `data/ikemen1/system.def`; States
`data/system.zss`; Cmd `data/common.cmd`; Const `data/common.const`; Air `data/common.air`; Fx `data/gofx/gofx.def`.

## Run

```bash
bash oracle/run.sh <IKEMEN GO release folder> <run folder> oracle/probes/p1.input <out folder>
cd compiler && VG_ORACLE_RUN=<run folder> go test -vet=off -count=1 -run TestDriverLayeringAgainstOracle -v ./cns
```

## Result

Held. The engine wrote the six values the driver reads, each the same. Without `VG_ORACLE_RUN` the test is skipped,
since the run folder is not part of the repository.

The check can fail. With the defaults left out of the driver's layering it reports the motif and the command,
constant, animation and pack lists empty where the engine wrote them; with the defaults winning over the pin it
reports IKEMEN GO's nine ZSS state files where the engine wrote `data/system.zss`. Both were planted and caught.

Not covered: the configuration's other settings. The compile reads none of them (`compiler.go` reads
`Common.Cmd` and `Common.States`; the driver reads the motif, the other lists and the fight screen the motif names).
