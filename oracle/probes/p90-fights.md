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

## Run (2027-01-01, the headless build `4e79b5c131d832be`)

68 fights, 185,635 ticks of IKEMEN GO's. 41,800 of them are played in Godot, in the three forms. **The first run found one error**, then 0 differ.

- **The error**: a SuperPause's sound. IKEMEN GO gives it no place to be heard from (bytecode.go 10520-10530), and the runtime said it was heard from where the character stands.
  It showed at 16 ticks. Nobody hears it yet (the arena has no stereo), and no stored trace with a SuperPause's sound has the field: it is as new as step A. Now `sp_sound_begin`; `TestStoredParams` holds it.
- `apelao`: 8 fights, each to the end of its match, on the same tick as IKEMEN GO.
- Of the other 60 fights, 2 go to their end (`DivineTia` and `testp-xhd` on the left), and 58 stop by name:

| Fights | What stopped them | In |
|---|---|---|
| 28 | AngleSet | B |
| 15 | ModifyExplod | B |
| 10 | AngleDraw | B |
| 3 | Trans | B |
| 1 | Projectile's `projhitanim` (`testp-xhd`, tick 1,472) | C |
| 1 | Helper's `helpertype` (`Cyclops`, tick 273) | C |

**Against the expectation.** No stop is news: each is one of the count's reasons. ModifyExplod is not first but second, after AngleSet. `DivineJill`'s two fights stop at tick 198, before the keys begin, on a Trans in a helper's
state 991: a helper made during the intro is in no basic state by number, so the count's guess was wrong for it. The six characters with ModifyExplod in state 6500 stop between ticks 219 and 250, in a helper's state too.
So for 7 of the 31 *basic whole* says little, and with B's two biggest pieces the fights get long: 56 of the 58 stops are B's.

Read, not run: nothing here says what the characters do after their stop.

## Again after step B

The same 68 fights by the same seeds, and two each, by seeds 1 and 2 against `kfm`, of the eight characters whose basic states step B made whole: `DivineAthena`, `DivineMorrigan`, `DivinePsy`, `cvsgouki`, `cvskyo`,
`cvsvega`, `dio` and `ss3goku`. 84 fights, made on the headless build with the lines of probe 93, so that what turns, sizes, blends and covers a picture and each explod are compared too.

### Expected, before the run

- As before: up to its end or the tick before its first stop by name each fight is equal, 0 differ, in the three forms.
- No stop by AngleSet, AngleAdd, AngleDraw, Trans, EnvColor or ModifyExplod, in any.
- **46 fights go to their end**: those of the 20 characters the count refuses nothing of (`apelao`'s eight, and two each of `DivineBlair`, `DivineEliza`, `DivineHiryu`, `DivineJill`, `DivineJuli`, `DivineKFG`, `DivineKFM`,
  `DivineLilith`, `DivineMai`, `DivineMorrigan`, `DivinePoison`, `DivinePsy`, `DivineRobert`, `DivineRock`, `DivineSkullo`, `DivineTia`, `DivineYuka`, `Gambit` and `Haggar`). A stop here is one the count does not see.
- **The other 38 stop, or end, by what their character has left**: Projectile's `projhitanim`, `projremanim` and `projcancelanim` (`DivineAkuma`, `DivineKyosuke`, `DivineSagat`, `testp-xhd`, `dio`, `ss3goku` and the nine
  of `cvs...`), IsHelper with an argument (`DivineAthena`, `Cyclops`, `dio`), a helper of type player (`Axel`, `Cyclops`), the form Discard (`vegettob2`).
- I expect errors: these fights reach for the first time most of what the characters do.

(Before its second run: `dio`'s and `ss3goku`'s intros go on past tick 200, and a key pressed in an intro skips it, which the runtime stops at by name. Their four fights are made again with keys from tick 400 on.)
