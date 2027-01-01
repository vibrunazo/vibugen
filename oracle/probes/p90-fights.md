# Probe 90: the benchmark characters' first fights

After step A, 35 of the 47 benchmark characters that compile have nothing refused in the states every fight goes through
([docs/benchmark-count.md](../../docs/benchmark-count.md)); before it there were four: Bola's two versions, `kfm` and `kfm720`. This probe lets
the other 31 fight, here and in IKEMEN GO. Figures and names only: nothing of theirs, and nothing made from them, is in the repository.

## The fights

[p90-fights.py](p90-fights.py) makes them on the headless build: each character against `kfm`, with vibugen's common states (as the character's own
`stcommon`), 3,000 ticks of keys drawn by `fight-gen.py` from both characters' commands.

- seed 1: the character on the left, the start power a character starts with;
- seed 2: the character on the right, both sides' power 3,000, so that the moves that cost power come too.

`apelao`, which has nothing refused at all, also fights by seeds 3 to 6, and against Bola v1.1.

`TestLocalFights` (`compiler/backend-godot/local_fights_test.go`, `VG_FIGHTS` names the work folder) plays each in Godot. The interpreter goes first, with every unit of the character
but the common states' RemapPal: it stops by name where it reaches something that is not ported. Then the plain and the fallback form, without the
refused units, are compared up to the tick before that stop, which no refused unit has touched.

## Expected, before the run

- Up to its end, or the tick before its first stop by name, each fight is equal to IKEMEN GO's: every field the trace holds, in the three forms, 0 differ. Where from: what
  these units need has been compared by probes and by the harness's cases, one thing at a time; no fight has put these together before.
- `apelao`'s go to their end, without a stop: the census refuses nothing of its. The runtime has stops of its own that the census does not see,
  and a blow with `P` in its `hitflag` is the known one.
- The others mostly stop, and by what step B and C bring: ModifyExplod first of all, then AngleSet, AngleDraw, Trans and Projectile's parameters. A stop by anything else is
  news. A fight that stops before tick 200, when the keys begin, says that the count's guess at the basic states was wrong for that character.
- I do expect errors: Bola v1.0's first fights, with nothing refused either, found one in the written code (probe 85).
