# Probe 78: Projectile

Milestone 2's first feature. The reading and the expectations were written before any run; the results are at the end. IKEMEN GO's lines are char.go's at v1.0.0 unless another file is named.

Probes 19 and 22 settled when a projectile is made, moves, hits, trades and is taken away. This one is about everything else a character's code can reach.

## What IKEMEN GO does, read

1. **A projectile is a thing of its own with a HitDef of its own** (2409-2551): HitDef's defaults, but for the guard distance, which is `proj.attack.dist` measured from the projectile's axis, not from its boxes (13703-13731). It takes the attack
   multiplier of the one who fires when it is made. Its lengths are in the units of the one who fires.
2. **Where it begins** (6951-7008): `postype` p1 and p2 at that one's axis, x forward as *that* one faces; front and back at the screen's edge, by the way the one who fires faces, with y from the ground; left and right at that edge, x to the right.
   It always faces as the one who fires, turned round by a velocity below 0 (7637-7642).
3. **A tick** (system.go 2867-2890, 3012-3046, 3180-3189): the characters' code, then every projectile's update, which first asks whether it is over, then moves it; the ones that are over are taken out of the list; then two projectiles against each
   other, then blows, then projectiles against bodies; then its tick: hits, times, pause.
4. **Over** (2589-2602): `projremovetime` 0 (counted down in each tick with no pause), or the action's end when it is -2; past the screen's edge by more than `projedgebound`, the stage's by more than `projstagebound` going that way, `projheightbound`
   going up or down. All asked before it moves, so one more place is seen past the bound. A `projscreenbound` does not exist and is not read.
5. **A contact** (13806-13828): the hit pause is the projectile's, not the one's who fires, whose MoveHit and MoveContact stay 0. For a WinMUGEN character it is one shorter (13822, 13825), for hit and for guard. It is counted down in the contact's own
   tick, and holds the projectile in place one tick longer than it lasts (2825-2877).
6. **Its hits** (2830-2842): one less in the tick after a contact, whoever and however many it touched. At 0 it is over, unless `projremove = 0`: then it stays, active, and hits no more. Between two hits it waits its pause, then `projmisstime`.
7. **NP, SP and HP: one a tick** (13799, 13834). Of several of one player's on the same tick, the first to touch hits, the next on the next tick. With another attribute all hit at once.
8. **The contact times** (6050-6085, 12155, 13818-13829): one clock per player, with the id of the last to touch and whether it was hit, guarded or cancelled. It reads 0 on the tick after the contact and counts on, in a hit pause too, until
   the next contact. An id of 0 or less asks for any.
9. **The old forms** `ProjHit7 = 1`, `ProjGuarded7 = 1`, `ProjContact = 1, < 3` (compiler.go 5237-5311): the id is the digits joined to the name. **A number in parentheses is not read: the id is 0, any projectile** (1209-1247).
10. **Whom it may hit**: never the one who fires, with any `affectteam` (13693-13697); then by team. The S, C or A that HitBy and NotHitBy ask is its own `attr`'s, not the state of the one who fires, for a character of any version (10678-10686).
    NotHitBy keeps out what shares its state type *or* its attack type (10551-10555).
    A HitDef that is active on the target, of any priority, does not save it (10725, 10769).
11. **Juggling** (13786-13792): `air.juggle` against the points left, asked even of one that stands, for a MUGEN character; for an IKEMEN GO one only of one that already falls.
12. **Two projectiles** (2721-2738): the lower or equal `projpriority` loses a hit, the higher a point of its priority. One with no hit left is cancelled, with no pause; the other is held for `pausetime`, whole for every version. The boxes are the Clsn2 of both.
13. **A pause** of either kind holds it, whoever asked for it (2563-2574).
14. **What a projectile does not do** (10820-11713): push the one who fires out of the corner, turn it, change its state for `p1stateno` alone, give it a priority in drawing, or keep its HitDef from hitting. One with a slot of HitOverride is asked by the projectile's
    own S, C or A, and the slot takes it even with `p2stateno`, which makes a character's blow miss (10911-10936).

## The fixture

`tests/synthetic-fixtures/vgshot`: `vgshota`, an IKEMEN GO character at localcoord 320, and `vgshotb`, a WinMUGEN one, as Bola is, at 640, which share `vgshot.st`. Player 1 fires, player 2 is the target; they stand 120 apart. A disc of 12 flies at 8 a tick from 30 in front of player 1,
with `damage = 40, 10`, `pausetime = 6, 8`, `guard.pausetime = 4, 10`. State +1 keeps the projectile triggers with ids 7, 8 and 0, the old forms, the same through `enemynear(0)`, and MoveHit and its kin, in a hit pause too.

- **p78**: `vgshota` fires at `vgshotb`. **p78x**: the other way round. Player 2 holds back in cases B and T.
- **p78k**: two rounds: a projectile's KO while another flies, and case A again in the second round.

## Expected

`p78-check.py` holds it. A case begins every 50 ticks, from 204; T is its first tick. `w` is 1 when the one who fires is the WinMUGEN character, else 0.

| Case | T | What it does | Expected |
|---|---|---|---|
| A | 204 | flies and hits | a hit on T + 9; there, held, to T + 14 - w; ProjHitTime 0 on T + 10 |
| B | 254 | guarded; player 2 walks back | player 2 in 120 on the tick after the projectile's axis is nearer than 90; guarded where the boxes meet; ProjGuardedTime 0 on the next tick |
| C, D | 304, 354 | `postype = back`, facing right and left, the camera moved | at the left and the right edge of the screen, y 0; a hit on the tick it is made, T + 20 |
| E | 404 | `projremove = 0`, `projremovetime = 25`, `p2stateno`, `kill = 0`, `getpower = 0`, damage 2,000 | one hit, on T + 4; there and active to T + 34 - w; life 1 |
| F | 454 | `projhits = 3`, `projmisstime = 5`, `pausetime = 2, 2` | hits every 7 - w ticks from T + 4 |
| G | 504 | two on one tick, NP | hits on T + 4 and T + 5; ProjHitTime(7) -1 again after the second |
| H | 554 | the same, NA | both on T + 4 |
| I | 604 | against one of player 2's, two hits against one | they meet on T + 3; player 2's is cancelled; player 1's is held to T + 9, for either version, and hits on T + 16 |
| J | 654 | one hit each, priority 3 against 1 | the same |
| K | 704 | `attr = A, NP` from one who stands, against NotHitBy = S | a hit on T + 9 |
| L | 754 | the same against NotHitBy = A | none; gone past the screen's edge by 40 |
| M | 804 | `affectteam = B`, both in reach | player 2 alone is hit |
| N | 854 | `affectteam = F` | nobody |
| O | 904 | `hitflag = H`, one who crouches | none |
| P | 954 | two of `air.juggle = 10` and `fall = 1` on one in the air | the first alone |
| Q | 1004 | `air.juggle = 20` on one who stands | a hit in p78, none in p78x |
| R | 1054 | on one who lies | a hit, 5080 |
| S | 1104 | 3000's: one each tick from T + 4 to T + 15, that lives for one | 12 hits, one there at a time, life 952 |
| T | 1154 | the same, guarded | 12 guarded, life 988 |
| U | 1204 | player 2 hits player 1 on T + 1 | it flies on and hits on T + 4 |
| V | 1254 | player 2 has a HitDef of priority 7 that reaches nobody | a hit on T + 9 |
| W, X | 1304, 1354 | a SuperPause by player 2, a Pause by player 1, on T + 4 for 10 | it stands from T + 5 to T + 14, and hits on T + 19 |
| Y, Z | 1404, 1454 | up at 20 a tick past -100, down at 20 past 1 | last there on T + 3 |
| AA | 1504 | `projremovetime = -2`, an action of 12 ticks | there from T to T + 11 |
| AB | 1554 | on one at the screen's edge, `ground.cornerpush.veloff` -6 | player 1 does not move |
| AC | 1604 | every postype | each at its place, 5 ticks long |
| AD | 1654 | `velocity = -12`, `projedgebound = 20` | gone past the edge by 20 |
| AE | 1704 | on the tick of a blow of player 1's | both hit on T + 4 |
| AF | 1754 | player 2 has a slot of HitOverride for S, NP; `attr = S, NP`, `p2stateno` | player 2 in the slot's 575, no life lost, no target |
| AG | 1804 | the same slot, `attr = A, NP` | hit as in A |

**Corrected after the first run**, and committed again before the second. K and L asked for `NotHitBy = S, NP` and `A, NP`: I had missed that either half is enough, so the NP of the projectile kept it out in both; the second sentence of rule 10 is new, and the two slots now name a
state type alone. And the check took the contact clock to be -1 before a case's contact; it still counts from the last case's, as rule 8 says. Everything else held in all three runs.

In p78k: the KO on T + 9; the slow one is there on the round's last tick and not on the second round's first; ProjHitTime is -1 again there; then case A.

## Results (2026-12-29)

**Run** on the headless build and on stock with vibugen's common states; `VG_CHARS=tests/synthetic-fixtures/vgshot`, `VG_STCOMMON=common/vibugen-common.cns`; p78k with `-rounds 2`. The second run of p78 and p78x is the one that counts; p78k's first was already right.

| Run | Checks | Differ | Stock against headless, the T, E and P lines |
|---|---|---|---|
| p78 | 302 | 0 | all 5,914 equal |
| p78x | 302 | 0 | all 5,914 equal |
| p78k | 27 | 0 | all 6,372 equal |

**Not reached by a case, read only**: `projstagebound` (the screen's edge comes first on this stage), `hitonce` and `p1stateno` of a projectile, `projhitanim`, `projremanim` and `projcancelanim`, `accel`, `velmul` and `remvelocity`, `supermovetime` and `pausemovetime`,
an action that does not exist, more than two bodies at once. The function cases have those that are ported.

The traces `traces/p78-tev.trace`, `p78x-tev.trace` and `p78k-tev.trace` are the headless runs', whole.

## Run again with a win pose (2026-12-29)

`vgshot` had no state 180, which the winner of p78k's first round changes to: IKEMEN GO goes on in a state that isn't there, and the runtime stops by name. It has one now, as `vgrev` does. **Expected, written before the run:** p78 and p78x, where nobody wins, give the
same traces line for line; p78k the same up to tick 1158, the tick before the change; and all 631 checks hold again.

**Run** on the headless build and on stock: all 631 checks hold, stock's T, E and P lines equal the headless build's, and all three traces are the old ones line for line but for the pin, p78k's too: the state it had not left the same values. The stored traces are these runs'.
