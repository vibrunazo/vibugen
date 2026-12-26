# Probe 77: vibugen's common states against IKEMEN GO's own, as one set

Milestone 1's exit gate asks that `common/vibugen-common.cns`, vibugen's own common states, do what IKEMEN GO's own
`common1.cns` does. Probes 42 (standing to hopping back), 57 (a hit on the ground), 58 and 58i (the falls) and 62 (the
guard) each held a part of the file when it was written, and the file has changed since: the effects of 5100, 5110,
5201 and 5210 came after the guard's comparison. This page runs all of them again on one file, and stores probe 57's
two traces, which the runtime had never played.

    bash oracle/probes/p77-run.sh <release> spikes/s2/headless/headless.exe <work folder>

43 runs, each twice on the headless build: once with the release's own common states, once with ours
(`VG_STCOMMON`). Every line of the two traces is compared but the header, by kind and by tick: the round and the
camera, the entities, the positions with every variable, the explods, the palette effects, the sounds, the generator.

The characters are of three versions, which the file's branches on `mugenversion(major)` tell apart: older than MUGEN
1.0 (58e09, 58f09, 58h09, 58ib09, 62o), MUGEN 1.0 (all the others) and an IKEMEN GO character (58imik). None is of 1.1,
which the file does not ask for: it asks only for the major version, and 1.0 and 1.1 have the same.

## Expected, written before the run

1. **No line differs in any of the 43 runs.** Every difference the four probes' pages name was closed since: the
   explods of 5100 and 5201 and the flash of 5201 and 5210 (probe 58, 2026-12-24), and 62k's 20 lines, which counted
   an explod our file did not make then.
2. **The run with our file is still the stored trace** wherever there is one (39 of the 43; not 57a, 57b and 58ir), line
   for line but for the header's pin, since no later change to the file touched what these runs do but the effects,
   whose traces were stored again.
3. **The runtime plays 57a and 57b as IKEMEN GO does**, in the three forms: 0 values differ. Each state it enters there
   is entered in probe 55 or 58 too, with other timings.
4. What the set does not reach is listed on `docs/coverage.md`, by state and controller, from the runtime's own runs.
