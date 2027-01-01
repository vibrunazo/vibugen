# What the compared runs exercise

Which of MUGEN's controllers and triggers, and which of vibugen's common states, really ran in the runs that are
compared with IKEMEN GO tick for tick. `TestCoveragePage` writes this page from the runs' files in
`compiler/backend-godot/testdata/coverage`, and each run's own test holds its file; don't edit it.

- **A controller counts when it ran**: its triggers held and the interpreter carried it out. One that was only looked
  at does not count.
- **A trigger counts when the interpreter evaluated its opcode.** One that is only named, after a condition that never
  held, does not count. `Cond` shows when its condition held. P2MoveType and its like are MoveType after a redirect, and
  count for both names.
- The interpreter form is what is counted. The plain and the fallback form of the same run equal it tick for tick.
- **Exercised is not checked.** A run can pass over a mistake that changes nothing in it. What no check catches is marked
  "unchecked" in the rows of the [port map](port-map.md#ikemen-gos-functions) and listed under
  [What no test catches yet](port-map.md#what-no-test-catches-yet).
- A cell names the first three runs, and how many more there are; `oracle/probes/p<number>-*.md` tells what each is.
  `kfm`'s runs are kept out of the repository, so its column says only yes, and only `TestKfmMatches` holds it.
- Not counted: the checks with a runner of their own, such as probe 76 and the expressions run four ways
  (`TestExprsFourWay`).

| | Controllers, of 89 | Triggers, of 132 |
|---|---|---|
| The compiler writes | 84 | 119 |
| Exercised in any of the 211 stored runs | 82 | 111 |
| in Bola's own states | 48 | 59 |
| in the test characters' own states | 75 | 110 |
| in vibugen's common states | 26 | 27 |
| in `kfm`'s own states | 35 | 33 |

## Controllers

| Controller | Bola | Test characters | Common states | `kfm` | |
|---|---|---|---|---|---|
| AfterImage | p43 p46 p53a +21 |  |  | yes |  |
| AfterImageTime |  |  |  | yes | written, only in `kfm`'s runs |
| AllPalFX | p68a p79a p79b +1 | p69 |  |  |  |
| AngleAdd |  | p93 p93c p93x |  |  |  |
| AngleDraw |  | p93 p93c p93x |  |  |  |
| AngleMul |  |  |  |  | not written yet |
| AngleSet |  | p93 p93c p93x |  |  |  |
| AppendToClipboard |  |  |  |  | **written, in no run** |
| AssertSpecial | p43 p46 p53a +21 | p42 p42-640 p48a +58 | p42 p42-640 | yes |  |
| AttackDist |  | p89 p89x |  |  |  |
| AttackMulSet | p43 p46 p53a +21 | p80 p80x p82 +3 |  |  |  |
| BGPalFX | p53b p65b p68a +10 | p69 |  |  |  |
| BindToParent | p81a p81b p81c +3 | p80 p80k p80x +6 |  |  |  |
| BindToRoot |  | p80 p80x |  |  |  |
| BindToTarget |  | p89 p89x |  |  |  |
| ChangeAnim | p43 p46 p53a +21 | p35 p39 p40 +30 | p19 p22 p26 +187 | yes |  |
| ChangeAnim2 | p65a p65b p68a +15 | p63 p63s |  | yes |  |
| ChangeState | p43 p46 p53a +21 | p12 p16 p19 +176 | p16 p19 p22 +183 | yes |  |
| ClearClipboard | p43 p46 p53a +21 |  |  |  |  |
| CtrlSet | p43 p53a p74a +7 | p39 p40 p62g +6 | p42 p42-640 p43 +53 | yes |  |
| DefenceMulSet |  | p55e2 p55i p59r +2 | p19 p55a p55b +70 |  |  |
| DestroySelf | p81a p81b p81c +6 | p16 p80 p80k +17 |  |  |  |
| DisplayToClipboard | p43 p46 p53a +21 |  |  |  |  |
| EnvColor |  | p93 p93c p93x |  |  |  |
| EnvShake | p68a p68b p79a +4 |  |  | yes |  |
| Explod | p68a p68b p81a +5 | p69 p69r p80 +7 | p58a p58b p58c +81 | yes |  |
| ExplodBindTime |  |  |  |  | not written yet |
| FallEnvShake |  | p69 | p58a p58b p58c +78 |  |  |
| ForceFeedback |  | p89 p89x |  |  |  |
| GameMakeAnim |  | p89 p89x p93 +2 |  |  |  |
| Gravity | p81c | p39 |  |  |  |
| Helper | p79a p79b p81a +8 | p16 p80 p80k +18 |  |  |  |
| HitAdd | p68a p68b | p67 p67s |  |  |  |
| HitBy |  | p55d |  |  |  |
| HitDef | p65a p65b p68a +13 | p26 p26b p55a +127 |  | yes |  |
| HitFallDamage |  |  | p58a p58b p58c +78 |  |  |
| HitFallSet |  | p58il p82 p82x | p58a p58b p58c +39 |  |  |
| HitFallVel |  |  | p58a p58b p58d +71 |  |  |
| HitOverride |  | p70 p70k p70x +7 |  | yes |  |
| HitVelSet |  |  | p19 p55a p55b +136 | yes |  |
| LifeAdd | p68a p68b p74a +1 | p51a p51b p51c +11 |  |  |  |
| LifeSet | p83a p83b p83c +2 | p52 p59a p59b +47 |  |  |  |
| MakeDust | p68a p68b p74d +7 | p69 p93 p93c +1 | p42 p42-640 p43 +3 |  |  |
| ModifyExplod |  | p93 p93c p93x |  |  |  |
| MoveHitReset |  | p89 p89x |  |  |  |
| NotHitBy | p46 p53b p65b +16 | p55d p59s p67 +5 | p51a p51b p51c +86 | yes |  |
| Null | p43 p46 p53a +21 | p51a p51c p51d +1 | p62 p62o p62w +2 | yes |  |
| Offset | p74a p74c p74d +3 | p61 p61o p61w +1 |  |  |  |
| PalFX | p74a p79a p79b +10 | p69 p80 p80x | p58e p58e09 p58f +4 | yes |  |
| ParentVarAdd |  | p80 p80x p85 |  |  |  |
| ParentVarSet |  | p80 p80x |  |  |  |
| Pause | p83a p83b p83c +2 | p67 p67s p67t +14 |  | yes |  |
| PlayerPush | p46 p68a p68b +3 | p44c p66 p66e +5 |  |  |  |
| PlaySnd | p43 p46 p53a +21 | p89 p89x | p58a p58b p58c +78 | yes |  |
| PosAdd | p46 p68a p68b +12 | p39 p44e p44h +17 | p58a p58b p58d +71 | yes |  |
| PosFreeze | p81a p81b | p39 | p58a p58b p58d +77 | yes |  |
| PosSet | p43 p46 p53a +16 | p26 p26b p39 +67 | p42 p42-640 p43 +106 | yes |  |
| PowerAdd | p74a p81d p83e | p39 p51a p80 +1 |  |  |  |
| PowerSet |  | p39 p80 p80x +5 |  |  |  |
| Projectile | p79a p79b p79c +2 | p19 p22 p78 +8 |  |  |  |
| RemapPal |  |  |  |  | not written yet |
| RemoveExplod | p81a | p69 p80 p80x +5 |  |  |  |
| ReversalDef |  | p71 p71k p71x +4 |  | yes |  |
| ScreenBound | p46 p68a p68b +5 | p44i p44j p59w |  | yes |  |
| SelfState | p65a p65b p68a +14 | p26 p26b p39 +31 | p58e p58e09 p58ir2 | yes |  |
| SndPan |  | p89 p89x |  |  |  |
| SprPriority | p81a p81b p81c +3 | p72 p72b |  | yes |  |
| StateTypeSet | p74d p81c p81d +2 | p39 p48g p48j +6 | p56b p58a p58b +94 |  |  |
| StopSnd |  | p89 p89x |  |  |  |
| SuperPause | p68a p68b p79a +11 | p67 p67s p67t +5 |  | yes |  |
| TargetBind |  | p66 p66e p66k +11 |  | yes |  |
| TargetDrop |  | p63 p63s p64 +4 |  |  |  |
| TargetFacing |  | p66 p66s p82 +1 |  | yes |  |
| TargetLifeAdd |  | p66 p66k p66s +2 |  | yes |  |
| TargetPowerAdd |  | p66 p66s p82 +1 |  |  |  |
| TargetState |  | p66 p66s p82 +1 |  | yes |  |
| TargetVelAdd |  |  |  |  | not written yet |
| TargetVelSet |  | p89 p89x |  |  |  |
| Trans |  | p93 p93c p93x |  |  |  |
| Turn | p68a p68b | p39 p48a p48d +24 |  | yes |  |
| VarAdd | p43 p46 p53a +21 | p28 p29 p35 +54 |  |  |  |
| VarRandom | p43 p46 p53a +21 | p47 |  |  |  |
| VarRangeSet |  | p50 p59s | p16 p19 p22 +173 |  |  |
| VarSet | p43 p46 p53a +21 | p12 p16 p19 +171 | p42 p42-640 p45a +87 | yes |  |
| VelAdd | p68a p68b | p39 p86 | p58a p58b p58c +96 | yes |  |
| VelMul | p65b p68a p68b +9 | p39 p86 | p19 p42 p42-640 +136 | yes |  |
| VelSet | p43 p46 p53a +20 | p12 p16 p28 +20 | p16 p19 p22 +198 | yes |  |
| VictoryQuote |  |  |  |  | not written yet |
| Width | p74a p74b p74d +4 | p48a p48b p48c +6 |  | yes |  |

## Triggers

| Trigger | Bola | Test characters | Common states | `kfm` | |
|---|---|---|---|---|---|
| Abs | p46 p65a p65b +18 | p12 | p16 p19 p22 +197 |  |  |
| Acos |  | p12 |  |  |  |
| AILevel |  | p88 p88a p88t +1 |  |  |  |
| Alive |  | p59a p59b p59c +35 | p16 p19 p22 +197 | yes |  |
| Anim | p43 p46 p53a +21 | p35 p39 p40 +20 | p16 p19 p22 +198 | yes |  |
| AnimElem |  |  |  |  | compiled to AnimElemTime, and counted there |
| AnimElemNo | p43 p46 p53a +21 | p35 |  |  |  |
| AnimElemTime | p43 p46 p53a +21 | p35 |  | yes |  |
| AnimExist |  | p63 p63s |  |  |  |
| AnimTime | p43 p46 p53a +21 | p35 p39 p40 | p19 p42 p42-640 +159 | yes |  |
| Asin |  | p12 |  |  |  |
| Atan | p74a p74b p74d +3 | p12 |  |  |  |
| AuthorName |  | p50 |  |  |  |
| BackEdge |  |  |  |  | not written yet |
| BackEdgeBodyDist |  | p48a p48b p48c +8 |  | yes |  |
| BackEdgeDist |  | p48a p48b p48c +7 |  | yes |  |
| BottomEdge |  |  |  |  | not written yet |
| CameraPos |  | p12 p67 p67s +35 |  |  |  |
| CameraZoom |  |  |  |  | not written yet |
| CanRecover |  | p82 p82g p82k +1 | p58a p58b p58d +88 | yes |  |
| Ceil | p79a p79b p79c +6 | p12 p80 p80k +1 |  |  |  |
| Command | p43 p46 p53a +21 | p30 p39 p40 +150 | p42 p42-640 p44a +131 | yes |  |
| Cond |  | p12 p86 | p42 p42-640 p44c +23 |  |  |
| Const | p43 p46 p53a +21 | p12 p39 p40 +30 | p16 p19 p22 +197 | yes |  |
| Const240p |  | p62 p62g p62k +50 | p42 p42-640 p45a +98 |  |  |
| Const480p |  |  |  |  | not written yet |
| Const720p |  | p88 p88a p88t +1 |  |  |  |
| Cos | p68a p68b p74a +8 | p12 |  |  |  |
| Ctrl | p43 p46 p53a +20 | p16 p19 p22 +51 |  | yes |  |
| DrawGame |  | p51a p51b p51c +26 |  |  |  |
| E |  |  |  |  | compiled to its number: nothing to evaluate |
| Exp |  | p12 p28 |  |  |  |
| Facing | p74a p74c p74d +8 | p39 p40 p54a +18 |  |  |  |
| Floor | p43 p46 p53a +21 | p12 p63 p63s +9 | p58a p58b p58c +81 | yes |  |
| FrontEdge |  |  |  |  | not written yet |
| FrontEdgeBodyDist |  | p48a p48b p48c +7 |  | yes |  |
| FrontEdgeDist |  | p48a p48b p48c +7 |  |  |  |
| FVar | p43 p46 p53a +21 | p12 p28 p39 +3 |  |  |  |
| GameHeight |  |  |  |  | not written yet |
| GameTime | p43 p46 p53a +21 | p39 p40 p50 +143 |  |  |  |
| GameWidth |  | p48a p48b p48c +9 |  |  |  |
| GetHitVar | p43 p46 p53a +21 | p12 p58ia p58ib +77 | p19 p55a p55b +142 | yes |  |
| HitCount | p68a p68b | p67 p67s p67t +22 |  |  |  |
| HitDefAttr |  | p71 p71k p71x +1 |  | yes |  |
| HitFall |  | p58ia p58ib p58ib09 +24 | p58a p58b p58d +91 |  |  |
| HitOver |  | p82 p82g p82k +1 | p19 p55a p55b +141 |  |  |
| HitPauseTime |  | p61 p61o p61w +5 |  |  |  |
| HitShakeOver |  | p82 p82g p82k +1 | p19 p55a p55b +136 | yes |  |
| HitVel |  | p12 p84 p84k +1 |  |  |  |
| ID | p65a p65b p68a +12 | p39 p40 p63 +19 |  |  |  |
| IfElse | p43 p53a p65a +15 | p12 p26 p26b +106 | p19 p42 p42-640 +144 | yes |  |
| InGuardDist |  | p62 p62c p62g +13 | p56b p62 p62c +28 |  |  |
| IsHelper | p81a p81b p81c +6 | p80 p80k p80x +17 |  |  |  |
| IsHomeTeam | p43 p46 p53a +21 | p84 p84k p84x |  |  |  |
| LeftEdge |  |  |  |  | not written yet |
| Life | p43 p46 p53a +21 | p12 p59a p59b +25 |  |  |  |
| LifeMax |  | p80 p80k p80x |  |  |  |
| Ln |  | p12 p93 p93c +1 |  |  |  |
| Log |  | p12 |  |  |  |
| Lose |  | p51a p51b p51c +26 |  |  |  |
| LoseKO |  | p51a p51b p51c +26 |  |  |  |
| LoseTime |  | p51a p51b p51c +3 |  |  |  |
| MatchNo | p43 p46 p53a +21 | p51a p51b p51c +3 |  |  |  |
| MatchOver | p65b p68a p74c +1 | p51a p51b p51c +26 | p59a p59c p59d +32 |  |  |
| MoveContact | p74a p74b p74c +8 | p55a p55b p55c +40 |  | yes |  |
| MoveGuarded | p74a p74b p74c +7 | p62 p62c p62g +11 |  |  |  |
| MoveHit | p65a p65b p68a +16 | p58ia p58ib p58ib09 +44 |  | yes |  |
| MoveReversed |  | p71 p71k p71x +7 |  |  |  |
| MoveType | p43 p46 p53a +21 | p39 p40 p72 +1 |  | yes |  |
| Name |  | p88 p88a p88t +1 |  |  |  |
| NumEnemy |  | p88 p88a p88t +1 |  |  |  |
| NumExplod |  | p67 p67s p67t +12 |  |  |  |
| NumHelper | p43 p46 p53a +21 | p16 p80 p80k +8 |  |  |  |
| NumPartner | p46 p79a p79b +1 |  |  |  |  |
| NumProj | p79a p79b | p78 p78k p78x +5 |  |  |  |
| NumProjID | p79a p79b p79c | p78 p78k p78x +5 |  |  |  |
| NumTarget | p65a p65b p68a +8 | p59s p63 p63s +26 |  |  |  |
| P1Name |  |  |  |  | compiled to Name, and counted there |
| P2BodyDist | p43 p46 p53a +17 | p12 p39 p40 +6 |  | yes |  |
| P2Dist | p46 p65a p65b +13 | p12 p39 p40 +46 | p58e p58e09 p58f +4 |  |  |
| P2Life |  | p59a p59b p59c +20 |  |  |  |
| P2MoveType | p43 p46 p53a +15 | p39 p40 |  | yes |  |
| P2Name | p43 p46 p53a +21 | p63 p63s p64 +6 |  |  |  |
| P2StateNo | p43 p46 p53a +21 | p39 p40 p58a +56 |  |  |  |
| P2StateType | p43 p46 p53a +15 | p39 p40 |  | yes |  |
| P3Name |  | p88 p88a p88t +1 |  |  |  |
| P4Name |  | p88 p88a p88t +1 |  |  |  |
| PalNo | p43 p46 p53a +21 | p50 p51a p51b +4 |  |  |  |
| ParentDist |  | p12 p88 p88a +2 |  |  |  |
| Pi |  |  |  |  | compiled to its number: nothing to evaluate |
| PlayerIDExist |  | p84 p84k p84x +1 |  |  |  |
| Pos | p43 p46 p53a +21 | p12 p39 p40 +1 | p19 p42 p42-640 +143 | yes |  |
| Power | p46 p68a p68b +16 | p39 p40 p64 +11 |  | yes |  |
| PowerMax |  | p88 p88a p88t +1 |  |  |  |
| PrevStateNo | p43 p46 p53a +20 | p39 p40 p66 +15 | p42 p42-640 | yes |  |
| ProjCancelTime |  | p12 p78 p78k +6 |  |  |  |
| ProjContact |  |  |  |  | compiled to ProjContactTime, and counted there |
| ProjContactTime | p81c p81d p83d | p12 p78 p78k +10 |  |  |  |
| ProjGuarded |  |  |  |  | compiled to ProjGuardedTime, and counted there |
| ProjGuardedTime | p79a p79b p79c | p12 p78 p78k +4 |  |  |  |
| ProjHit |  |  |  |  | compiled to ProjHitTime, and counted there |
| ProjHitTime | p79a p79b p79c | p12 p78 p78k +6 |  |  |  |
| Random | p43 p46 p53a +21 | p69 p93 p93c +1 |  |  |  |
| RightEdge |  |  |  |  | not written yet |
| RootDist |  | p12 p88 p88a +2 |  |  |  |
| RoundNo |  | p50 p59a p59b +55 | p16 p19 p22 +173 |  |  |
| RoundsExisted |  | p50 p59a p59b +21 | p16 p19 p22 +173 |  |  |
| RoundState | p43 p46 p53a +21 | p12 p16 p19 +109 |  | yes |  |
| ScreenHeight |  |  |  |  | not written yet |
| ScreenPos |  | p12 p48a p48b +8 |  | yes |  |
| ScreenWidth |  |  |  |  | not written yet |
| SelfAnimExist | p43 p53a p74a +10 | p35 p63 p63s | p16 p19 p22 +175 | yes |  |
| Sin | p46 p68a p68b +15 | p12 |  |  |  |
| StageVar |  |  |  |  | not written yet |
| StateNo | p43 p46 p53a +21 | p12 p28 p29 +110 |  | yes |  |
| StateType | p43 p46 p53a +21 | p39 p40 p42 +24 | p56b p62 p62c +28 | yes |  |
| SysFVar |  | p12 p59r |  |  |  |
| SysVar | p43 p53a p74a +10 | p12 p59r | p42 p42-640 p45a +87 |  |  |
| Tan |  | p12 |  |  |  |
| TeamMode |  | p88 p88a p88t +1 |  |  |  |
| TeamSide | p43 p46 p53a +21 | p12 p16 p19 +149 |  |  |  |
| TicksPerSecond |  |  |  |  | not written yet |
| Time | p43 p46 p53a +21 | p16 p19 p22 +156 | p16 p19 p22 +199 | yes |  |
| TimeMod |  |  |  |  | compiled to Time, and counted there |
| TopEdge |  |  |  |  | not written yet |
| UniqHitCount | p81c p81d p83d | p67 p67s p67t +14 |  |  |  |
| Var | p43 p46 p53a +21 | p12 p16 p19 +164 |  | yes |  |
| Vel | p43 p46 p53a +19 | p12 p39 p40 +10 | p16 p19 p22 +197 | yes |  |
| Win | p43 p46 p53a +21 | p51a p51b p51c +26 |  |  |  |
| WinKO |  | p51a p51b p51c +26 |  |  |  |
| WinPerfect |  | p51a p51b p51c +26 |  |  |  |
| WinTime |  | p51a p51b p51c +3 |  |  |  |

## vibugen's common states

`common/vibugen-common.cns` is held against IKEMEN GO's own common states by a set of runs, probes 42, 57, 58 and 62:
IKEMEN GO plays each with its own file and with ours, and no line of the two traces differs
([probe 77](../oracle/probes/p77-common-set.md)); the runtime plays ours, and is compared with that. The 42 of them that
the runtime plays enter 48 of the file's 50 states and run 214 of its 252 controllers. Their characters read `mugenversion`
as 0.5 (older than MUGEN 1.0), 1.0, 1.1 (an IKEMEN GO character). A controller that waits for a version is
named below like any other when it did not run.

The controllers by their place in the state, counted from 1:

| State | Never ran in any stored run | Ran only outside the set |
|---|---|---|
| 0 | ChangeState (4) |  |
| 11 | ChangeAnim (1) |  |
| 120 |  | StateTypeSet (1), StateTypeSet (2) |
| 140 | StateTypeSet (1), StateTypeSet (2) |  |
| 150 | StateTypeSet (4) |  |
| 151 | StateTypeSet (4), StateTypeSet (5) |  |
| 152 | StateTypeSet (3) |  |
| 153 | StateTypeSet (4) |  |
| 170, not entered by the set |  | NotHitBy (1) |
| 175, not entered by the set | ChangeAnim (2), NotHitBy (3) | ChangeState (1) |
| 190 |  | ChangeAnim (1) |
| 5000 | ChangeAnim (3) |  |
| 5010 | ChangeAnim (3) | ChangeAnim (2), StateTypeSet (5) |
| 5020 | ChangeAnim (1) |  |
| 5030 |  | ChangeAnim (1) |
| 5040 | ChangeState (1) |  |
| 5080 | VarAdd (2), VarSet (3) |  |
| 5110 | ChangeAnim (1), ChangeAnim (10) |  |
| 5150 | ChangeAnim (1) | ChangeAnim (3), ChangeAnim (4) |
| 5200 | ChangeAnim (1) |  |
| 5201 | Turn (1) |  |
| 5210 | Turn (3), VelAdd (10), VelAdd (11), VelAdd (12), VelAdd (13) |  |
| 5900 | ChangeState (5) |  |

## The runs

States entered by each player from the first compared tick on, the common ones among them.

| Run | Player 1 | States | Player 2 | States |
|---|---|---|---|---|
| p12 | ops | 1000 | ops | 1000 |
| p16 | vghelper | 0 1000 | vghelper | 0 |
| p19 | vgproj | 0 210 | vgproj | 0 5000 5001 |
| p22 | vgtrade | 0 250 | vgtrade | 0 250 |
| p26 | vgthrow | 0 281 | vgthrow | 0 282 |
| p26b | vgthrow | 0 282 | vgthrow | 0 281 |
| p28 | vgnan | 1000 | vgnan | 1000 |
| p29 | vgblock | 1000 | vgblock | 1000 |
| p30 | vgcmd | 1000 | vgcmd | 1000 |
| p35 | vganim | 1000 1001 | vganim | 1000 1001 |
| p39 | vgphys | 0 10 11 12 20 40 50 52 2000 2001 2002 | vgphys | 0 |
| p40 | vgphys | 0 10 11 12 20 30 40 50 52 | vgphys | 0 20 |
| p42 | vgcommon | 0 10 11 12 20 40 45 50 52 100 105 106 | vgcommon | 0 |
| p42-640 | vgcommon640 | 0 10 11 12 20 40 45 50 52 100 105 106 | vgcommon640 | 0 |
| p43 | bola | 0 10 12 20 40 50 52 100 105 106 191 | vgcmd | 0 1000 |
| p44a | vgpush | 0 20 | vgpush | 0 |
| p44b | vgpush | 0 | vgpush | 0 20 |
| p44c | vgpush | 0 1100 | vgpush | 0 20 |
| p44d | vgpush | 0 20 | vgpush | 0 20 |
| p44e | vgpush | 0 20 1200 | vgpush | 0 |
| p44f | vgpush | 0 20 | vgpush640 | 0 |
| p44g | vgpush | 0 20 | vgpush | 0 20 |
| p44h | vgpush | 0 1300 | vgpush | 0 20 |
| p44i | vgpush | 0 52 1400 | vgpush | 0 |
| p44j | vgpush | 0 1500 | vgpush | 0 |
| p45a | vgcommon | 0 20 | vgcommon | 0 20 40 50 52 |
| p45a-640 | vgcommon640 | 0 20 | vgcommon640 | 0 20 40 50 52 |
| p46 | bola | 0 20 191 1700 | vgcmd | 0 1000 |
| p47 | vgrand | 0 1100 | vgrand | 0 1100 |
| p48a | vgedge | 0 20 1200 | vgedge | 0 20 1200 |
| p48b | vgedge | 0 20 52 1200 1400 1500 | vgedge | 0 20 52 1200 1400 |
| p48c | vgedge | 0 1300 1600 | vgedge | 0 20 |
| p48d | vgedge | 0 20 1200 | vgedge640 | 0 20 1200 |
| p48e | vgedge640 | 0 1300 1600 | vgedge | 0 20 |
| p48f | vgedge | 0 52 1700 | vgedge | 0 20 |
| p48g | vgedge | 0 1800 | vgedge | 0 20 |
| p48h | vgedge | 0 52 1710 | vgedge | 0 20 |
| p48i | vgedge640 | 0 20 52 1200 1400 1500 | vgedge | 0 20 52 1200 1400 |
| p48j | vgedge | 0 1810 1811 | vgedge | 0 20 |
| p49a | vgintroa | 0 191 | vgintro0 | 0 |
| p49b | vgintroa | 0 191 | vgintrob | 0 191 |
| p49c | vgintroa640 | 0 191 | vgintro0 | 0 |
| p50 | vgvrs | 0 | vgvrs | 0 |
| p51a | vgover | 0 180 | vgover | 0 170 |
| p51b | vgover | 0 170 | vgover | 0 170 |
| p51c | vgover | 0 170 | vgover | 0 180 |
| p51d | vgover | 0 170 1000 | vgover | 0 180 |
| p51e | vgover | 0 180 | vgover | 0 170 |
| p52 | vgover | 0 170 | vgover | 0 170 |
| p53a | bola | 0 10 11 12 20 40 50 52 100 105 106 191 | bola | 0 10 11 12 20 40 50 52 105 106 191 |
| p53b | bola | 0 20 182 191 | bola | 0 20 170 191 |
| p54a | vgturn | 0 | vgturn | 0 |
| p54b | vgturn09 | 0 | vgturn09 | 0 |
| p55a | vghit | 0 200 | vghit | 0 5000 5001 |
| p55b | vghit | 0 200 | vghit | 0 10 11 5010 5011 |
| p55c | vghit | 0 211 5000 5001 | vghit | 0 5000 5001 |
| p55d | vghit | 0 210 | vghit | 0 5000 5001 |
| p55e | vghit | 0 | vghit | 0 |
| p55e2 | vghit | 0 200 | vghit | 0 5000 5001 |
| p55f | vghit | 0 220 | vghit | 0 5000 5001 |
| p55g | vghit | 0 213 | vghit | 0 10 11 20 5000 5001 |
| p55g2 | vghit | 0 20 214 | vghit | 0 20 5000 5001 |
| p55h | vghit | 0 230 231 232 | vghit | 0 5000 5001 |
| p55h09 | vghit09 | 0 230 231 232 | vghit09 | 0 5000 5001 |
| p55h2 | vghit | 0 240 241 242 243 | vghit | 0 5000 5001 |
| p55h2ik | vghitik | 0 240 241 242 243 | vghitik | 0 5000 5001 |
| p55i | vghit | 0 215 | vghit | 0 5000 5001 |
| p56a | vggd | 0 200 | vggd | 0 20 |
| p56b | vggd | 0 200 | vggd | 0 120 |
| p57a | vggh | 0 200 201 202 203 204 205 206 207 208 209 210 211 | vggh | 0 10 11 5000 5001 5010 5011 |
| p57b | vggh | 0 200 201 202 203 204 205 206 207 208 209 210 211 | vggh51 | 0 10 11 5000 5001 5010 5011 |
| p58a | vgfall | 0 300 | vgfall | 0 5000 5030 5050 5100 5101 5110 5120 |
| p58b | vgfall | 0 300 310 | vgfall | 0 5000 5020 5030 5050 5100 5101 5110 5120 |
| p58c | vgfall | 0 320 | vgfall | 0 5070 5071 5110 5120 |
| p58d | vgfall | 0 300 330 | vgfall | 0 5000 5030 5050 5080 5081 5100 5101 5110 5120 |
| p58e | vgfall | 0 340 | vgfall | 0 52 5000 5030 5201 |
| p58e09 | vgfall09 | 0 340 | vgfall09 | 0 52 5000 5030 5201 |
| p58f | vgfall | 0 350 | vgfall | 0 52 5000 5030 5050 5210 |
| p58f09 | vgfall09 | 0 350 | vgfall09 | 0 52 5000 5030 5050 5210 |
| p58g | vgfall | 0 300 360 361 362 | vgfall | 0 5000 5020 5030 5050 5100 5101 5110 5120 |
| p58h | vgfall | 0 370 | vgfall | 0 5000 5030 5050 5110 5120 |
| p58h09 | vgfall09 | 0 370 | vgfall09 | 0 5000 5030 5050 5110 5120 |
| p58ia | vgfalli | 0 400 | vgfalli | 0 5000 5030 5050 5100 5101 5110 5120 |
| p58ib | vgfalli | 0 401 | vgfalli | 0 52 5000 5030 5035 5050 5210 |
| p58ib09 | vgfalli09 | 0 401 | vgfalli09 | 0 52 5000 5030 5035 5050 5210 |
| p58ic | vgfalli | 0 402 | vgfalli | 0 52 600 5020 5030 5035 5040 |
| p58id | vgfalli | 0 403 | vgfalli | 0 600 5020 5030 5050 5100 5101 5110 5120 |
| p58ie | vgfalli | 0 404 | vgfalli | 0 600 |
| p58if | vgfalli | 0 300 405 | vgfalli | 0 52 5000 5020 5030 5035 5040 5050 |
| p58ig | vgfalli | 0 300 406 | vgfalli | 0 5000 5030 5035 5050 5080 5100 5101 5110 5120 |
| p58ih | vgfalli | 0 300 406 407 | vgfalli | 0 5000 5030 5035 5050 5080 5100 5101 5110 5120 |
| p58ii | vgfalli | 0 300 409 | vgfalli | 0 5000 5020 5030 5035 5050 5100 5101 5110 5120 |
| p58ij | vgfalli | 0 20 410 | vgfalli | 0 20 52 600 5020 5030 5040 |
| p58ik | vgfalli | 0 20 300 410 | vgfalli | 0 20 5000 5030 5035 5050 5080 5081 5100 5101 5110 5120 |
| p58il | vgfalli | 0 411 412 413 | vgfalli | 0 52 5000 5020 5030 5035 5040 5050 5100 5101 5110 5120 |
| p58im | vgfalli | 0 300 470 472 | vgfalli | 0 5000 5030 5035 5050 5100 5101 5110 5120 |
| p58imik | vgfalliik | 0 300 470 472 | vgfalliik | 0 5000 5020 5030 5035 5050 5100 5101 5110 |
| p58in | vgfalli | 0 300 | vgfalli | 0 5000 5030 5035 5050 5100 5101 5110 5120 |
| p58io | vgfalli | 0 300 408 | vgfalli | 0 5000 5030 5035 5050 5080 5100 5101 5110 5120 |
| p58ip | vgfalli | 0 480 481 | vgfalli | 0 5000 5001 |
| p58iq | vgfallq | 0 300 | vgfallq | 0 5000 5030 5035 5050 5100 5101 5110 5120 |
| p58ir2 | vgfalli | 0 401 | vgfalli | 0 52 5000 5030 5035 5050 5200 5201 |
| p59a | vgko | 0 180 300 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59b | vgko | 0 301 | vgko | 0 5000 5001 |
| p59c | vgko | 0 180 302 | vgko | 0 600 5020 5030 5050 5100 5101 5110 5150 |
| p59d | vgko | 0 180 303 304 | vgko | 0 5000 5030 5050 5080 5081 5100 5101 5110 5150 |
| p59e | vgko | 0 180 300 | vgko | 0 610 5000 5030 5050 5100 5101 5110 5150 |
| p59f | vgko | 0 180 | vgko | 0 5030 5050 5100 5101 5110 5150 |
| p59g | vgko | 0 5000 5030 5050 5100 5101 5110 5150 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59h1 | vgko | 0 305 5030 5050 5100 5101 5110 5150 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59h2 | vgko | 0 305 5030 5050 5100 5101 5110 5150 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59k1 | vgko | 0 180 300 306 | vgko | 0 5000 5020 5030 5050 5100 5101 5110 5150 |
| p59k2 | vgko | 0 180 300 307 | vgko | 0 5000 5020 5030 5050 5100 5101 5110 5150 |
| p59l1 | vgko | 0 180 308 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59l2 | vgko | 0 309 | vgko | 0 5000 5030 5050 5100 5101 5110 5120 |
| p59n | vgko | 0 180 300 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59o | vgko | 0 180 300 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59p | vgko | 0 180 300 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59q | vgko | 0 300 5030 5050 5100 5101 5110 5150 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59r | vgko | 0 180 300 | vgko | 0 5000 5001 5030 5050 5100 5101 5110 5150 |
| p59s | vgko | 0 180 300 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59t | vgko | 0 20 180 300 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59u | vgko | 0 180 310 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59v | vgko | 0 180 300 | vgko | 0 5000 5030 5050 5100 5101 5110 5150 |
| p59w | vgko | 0 180 304 5000 5030 5050 5100 5101 5110 5120 | vgko | 0 303 5030 5050 5100 5101 5110 5150 |
| p60 | vgspark | 0 200 201 202 203 204 205 5000 5001 | vgspark | 0 207 5000 5001 |
| p60k | vgspark | 0 20 208 | vgspark | 0 20 5000 5001 |
| p60o | vgsparko | 0 180 200 201 5000 5001 | vgsparko | 0 200 5000 5001 5030 5050 5100 5150 |
| p61 | vgoffset | 0 200 201 202 203 204 205 206 207 208 209 5000 5001 | vgoffset | 0 212 5000 5001 |
| p61o | vgoffset09 | 0 200 201 202 203 204 205 206 207 208 209 5000 5001 | vgoffset09 | 0 212 5000 5001 |
| p61w | vgoffset | 0 200 201 202 203 204 205 206 207 208 209 | vgoffset640 | 0 210 212 5000 5001 |
| p62 | vgguard | 0 300 301 302 303 304 305 306 307 308 309 310 311 312 313 314 315 316 317 318 319 320 321 322 323 324 325 326 | vgguard | 0 10 11 12 20 40 50 51 52 120 130 131 132 140 150 151 152 153 154 155 5000 5001 5010 5011 5020 5030 5040 |
| p62c | vgguard | 0 20 340 341 342 | vgguard | 0 20 40 50 120 130 150 151 154 155 |
| p62g | vgguard | 0 314 350 | vgguard | 0 10 11 12 20 120 130 131 140 150 151 152 153 |
| p62k | vgguard | 0 180 306 307 343 | vgguard | 0 20 120 130 140 150 151 5000 5001 5030 5050 5100 5101 5110 5150 |
| p62l | vgguard | 0 300 301 302 303 304 305 306 307 308 309 310 311 312 313 314 315 316 317 318 | vgguard | 0 40 50 52 140 150 151 154 155 5000 5001 |
| p62o | vgguard09 | 0 300 301 302 303 304 305 306 307 308 309 310 311 312 313 314 315 316 317 318 319 320 321 322 323 324 325 326 | vgguard09 | 0 10 11 12 20 40 50 51 52 120 130 131 132 140 150 151 152 153 154 155 5000 5001 5010 5011 5020 5030 5040 |
| p62w | vgguard | 0 300 301 302 303 304 305 306 307 308 309 310 311 312 313 314 315 316 317 318 319 320 321 322 323 324 325 326 | vgguard640 | 0 10 11 12 20 40 50 51 52 120 130 131 132 140 150 151 152 153 154 155 5000 5001 5010 5011 5020 5030 5040 |
| p63 | vgcusa | 0 20 120 130 140 150 151 310 320 330 340 350 360 370 1010 1020 1024 1030 1040 1050 1070 1080 1081 1082 5000 5001 | vgcusb | 0 20 120 130 140 150 151 310 320 330 340 350 360 370 1010 1020 1024 1030 1040 1050 1070 1080 1081 1082 5000 5001 |
| p63s | vgcusb | 0 20 120 130 140 150 151 310 320 330 340 350 360 370 1010 1020 1024 1030 1040 1050 1070 1080 1081 1082 5000 5001 | vgcusa | 0 20 120 130 140 150 151 310 320 330 340 350 360 370 1010 1020 1024 1030 1040 1050 1070 1080 1081 1082 5000 5001 |
| p64 | vgowna | 0 310 330 360 1010 1020 5000 5001 | vgownb | 0 310 330 1010 1020 1090 5000 5001 |
| p64k | vgowna | 0 180 340 360 1010 1070 5030 5050 5100 5101 5110 5150 | vgownb | 0 180 350 1010 1060 1090 5150 |
| p64s | vgownb | 0 310 330 1010 1020 1090 5000 5001 | vgowna | 0 310 330 360 1010 1020 5000 5001 |
| p65a | bola | 0 20 191 800 801 810 811 812 813 820 | bola | 0 20 191 800 801 810 811 820 5000 5030 5050 5100 5101 5110 5120 |
| p65b | bola | 0 20 181 191 800 801 810 811 | bola | 0 191 820 821 5035 5050 5100 5101 5110 5150 |
| p66 | vgbinda | 0 317 318 1010 1011 1012 1013 1014 1015 1016 1019 1020 1021 1022 1023 1025 1026 1027 1107 1109 1110 5000 5001 | vgbindb | 0 52 1024 1100 1101 1102 1103 1104 1105 1106 1108 5000 5001 5020 5030 5050 5100 5101 5110 5120 |
| p66e | vgbinda | 0 1042 1043 1044 1045 5000 5001 | vgbindb | 0 1100 1113 1114 |
| p66k | vgbinda | 0 180 1013 1040 | vgbindb | 0 1100 1111 |
| p66s | vgbindb | 0 317 318 1010 1011 1012 1013 1014 1015 1016 1019 1020 1021 1022 1023 1025 1026 1027 1107 1109 1110 5000 5001 | vgbinda | 0 52 1024 1100 1101 1102 1103 1104 1105 1106 1108 5000 5001 5020 5030 5050 5100 5101 5110 5120 |
| p66t | vgbinda | 0 180 1013 1041 | vgbindb | 0 170 1100 1112 |
| p67 | vgpausea | 0 120 130 140 150 151 400 401 402 403 404 405 406 407 410 411 412 413 414 421 422 430 431 432 440 441 442 443 444 450 451 452 453 454 460 470 471 480 481 482 483 484 485 486 487 489 490 491 492 493 5000 5001 | vgpauseb | 0 20 140 150 151 500 510 511 512 522 523 550 551 552 554 555 556 1120 1121 1122 5000 5001 |
| p67s | vgpauseb | 0 120 130 140 150 151 400 401 402 403 404 405 406 407 410 411 412 413 414 421 422 430 431 432 440 441 442 443 444 450 451 452 453 454 460 470 471 480 481 482 483 484 485 486 487 489 490 491 492 493 5000 5001 | vgpausea | 0 20 150 151 500 510 511 512 522 523 550 551 552 554 555 556 1120 1121 1122 5000 5001 |
| p67t | vgpausea | 0 180 495 496 | vgpauseb | 0 5000 5001 5030 5050 5100 5101 5110 5150 |
| p67u | vgpausea | 0 497 498 | vgpauseb | 0 560 |
| p67v | vgpausea | 0 498 499 | vgpauseb | 0 560 561 |
| p68a | bola | 0 20 52 191 800 810 814 816 817 819 820 823 5110 5150 | bola | 0 20 52 191 800 810 815 819 820 822 827 5035 5100 5101 5110 5120 |
| p68b | bola | 0 20 52 191 800 810 815 819 820 822 5050 5100 5101 5110 5120 | bola | 0 20 52 191 800 810 814 816 819 820 823 5110 5120 |
| p69 | vgexploda | 0 400 401 402 403 404 405 406 407 408 409 410 411 412 413 415 416 417 418 450 | vgexplodb | 0 120 130 140 150 151 500 501 502 503 504 505 1100 1101 1102 5000 5001 |
| p69r | vgexploda | 0 180 414 | vgexplodb | 0 500 5000 5030 5050 5100 5101 5110 5150 |
| p70 | vgslota | 0 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 418 419 420 421 422 423 424 425 426 427 450 470 471 | vgslotb | 0 120 130 500 501 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 518 519 520 521 522 523 524 525 526 527 550 560 561 563 564 565 1100 5000 5001 |
| p70k | vgslota | 0 180 440 450 | vgslotb | 0 540 541 542 550 561 5000 5001 5030 5050 5150 |
| p70x | vgslotb | 0 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 418 419 420 421 422 423 424 425 426 427 450 470 471 | vgslota | 0 120 130 500 501 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 518 519 520 521 522 523 524 525 526 527 550 560 561 563 564 565 1100 5000 5001 |
| p71 | vgreva | 0 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 418 419 420 421 422 423 424 425 426 427 428 450 574 1100 5000 5001 5050 | vgrevb | 0 500 501 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 518 519 520 521 522 523 524 525 526 527 528 550 570 571 572 573 575 5000 5001 |
| p71k | vgreva | 0 180 401 402 440 450 | vgrevb | 0 501 502 540 550 570 5000 5030 5050 5100 5101 5110 5150 |
| p71x | vgrevb | 0 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 418 419 420 421 422 423 424 425 426 427 428 450 574 1100 5000 5001 5050 | vgreva | 0 500 501 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 518 519 520 521 522 523 524 525 526 527 528 550 570 571 572 573 575 5000 5001 |
| p72 | vgspr | 191 1100 1200 1400 | vgspr | 191 1100 1300 1400 |
| p72b | vgspr | 0 180 191 1100 1200 1400 1410 | vgspr | 191 1100 1300 1400 5000 5030 5050 5100 |
| p74a | bola | 0 10 11 12 20 40 50 52 120 131 140 191 195 200 210 220 230 410 430 600 800 801 810 820 1000 1100 1220 1500 5000 5001 5010 5011 5020 5030 5035 5040 5050 5100 5101 5110 5120 | bola | 0 10 11 12 20 40 50 52 120 130 131 140 150 151 191 200 210 230 240 400 410 430 610 640 800 801 810 811 812 813 820 1000 1100 5000 5001 |
| p74b | bola | 0 10 11 12 20 40 50 52 120 130 131 140 150 151 152 153 191 200 210 230 240 410 430 610 630 800 801 810 812 820 1000 1220 5000 5001 5010 5011 5030 5050 5100 5101 5110 5120 | bola | 0 10 11 12 20 40 50 52 120 130 140 151 152 191 200 210 230 240 400 410 430 600 630 800 801 810 811 812 813 820 1100 5000 5001 5010 5011 5030 5100 5101 5110 5120 |
| p74c | bola | 0 10 11 12 20 40 50 52 191 200 210 220 230 250 400 430 600 630 800 801 810 820 5000 5001 5020 5030 5035 5040 5050 5100 5101 5110 5150 | bola | 0 10 11 12 20 40 50 52 105 106 120 130 182 191 200 230 240 400 430 640 800 801 810 811 813 820 5000 5001 5010 5030 5050 5100 5101 5110 5120 |
| p74d | bola | 0 10 11 12 20 40 50 52 120 140 150 151 154 155 182 191 200 210 230 240 400 410 600 610 630 640 800 801 810 811 820 5000 5001 5010 5011 5030 5070 5071 5100 5101 5110 5120 | bola | 0 10 11 12 20 40 50 52 120 140 191 200 210 220 240 250 400 430 440 600 610 630 640 800 801 810 811 820 1100 5000 5020 5030 5035 5040 5100 5101 5110 5150 |
| p75 | vghdp | 0 1000 1100 1101 1110 1111 1120 1121 1130 1131 1140 1141 1150 1151 1160 1161 | vghdp | 0 2000 5000 5001 |
| p78 | vgshota | 0 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 418 419 420 421 422 423 424 425 426 427 428 429 430 431 432 450 5000 5001 | vgshotb | 0 20 120 130 140 150 151 500 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 518 520 521 522 523 524 525 526 527 528 529 530 531 532 550 575 1100 5000 5001 5020 5030 5050 5080 5110 |
| p78k | vgshota | 0 180 400 440 | vgshotb | 0 500 540 5000 5001 5030 5050 5100 5101 5110 5150 |
| p78x | vgshotb | 0 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 418 419 420 421 422 423 424 425 426 427 428 429 430 431 432 450 5000 5001 | vgshota | 0 20 120 130 140 150 151 500 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 518 520 521 522 523 524 525 526 527 528 529 530 531 532 550 575 1100 5000 5001 5020 5030 5050 5080 5110 |
| p79a | bola | 0 40 50 191 1210 1600 3000 3010 5020 5030 5100 5101 5110 5120 | bola | 0 191 3000 5000 5020 5030 5050 5100 5101 5110 5120 12110 |
| p79b | bola | 0 20 40 50 140 150 151 191 1210 1600 3010 | bola | 0 20 120 130 191 3000 5000 5030 5050 5100 5101 5110 5120 12110 |
| p79c | bola | 0 191 1210 3000 3010 5000 5030 5100 5101 5110 5120 12110 | bola | 0 191 1210 3000 3010 5000 5030 5100 5101 5110 5120 12110 |
| p80 | vghelpa | 0 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 450 | vghelpb | 0 500 501 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 550 5000 5001 |
| p80k | vghelpa | 0 180 400 440 | vghelpb | 0 500 540 5000 5030 5050 5100 5101 5110 5150 |
| p80x | vghelpb | 0 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 450 | vghelpa | 0 500 501 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 550 5000 5001 |
| p81a | bola | 0 20 192 230 3200 | bola | 0 50 52 192 1200 3200 5000 5001 |
| p81b | bola | 0 50 52 191 1200 3200 | bola | 0 52 192 1200 3200 |
| p81c | bola | 0 10 11 12 20 40 50 52 100 120 140 150 151 191 200 210 230 240 430 440 600 610 630 640 820 1100 1220 5000 5001 5020 5030 5035 5040 5050 5100 5101 5110 5120 | bola | 0 10 11 12 20 40 50 51 52 120 130 140 150 151 192 200 210 230 240 250 410 440 610 640 800 801 810 813 1000 1220 3200 5000 5001 5070 5071 5110 5120 |
| p81d | bola | 0 10 11 12 20 40 50 52 100 192 195 200 210 230 240 400 410 430 440 600 630 640 800 801 810 812 820 1100 1600 5000 5001 5030 5035 5040 5050 5100 5101 5110 5120 | bola | 0 10 11 12 20 40 50 52 120 131 140 150 151 152 192 195 200 210 220 230 240 410 610 640 800 801 810 811 813 820 1700 3200 5000 5001 5020 5030 5035 5040 5050 5070 5071 5100 5101 5110 5120 |
| p82 | vghblowa | 0 120 130 140 150 151 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 418 419 420 421 422 423 424 425 426 427 428 429 430 431 450 5000 5001 | vghblowb | 0 500 501 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 518 519 520 521 522 523 524 525 526 527 528 529 530 531 550 820 821 822 823 824 5000 5001 5020 5030 5050 5100 5101 |
| p82g | vghblowa | 0 180 441 442 443 | vghblowb | 0 20 120 130 150 151 541 542 543 5000 5030 5050 5100 5101 5110 5150 |
| p82k | vghblowa | 0 180 440 5000 5001 | vghblowb | 0 540 5000 5030 5050 5100 5101 5110 5150 |
| p82x | vghblowb | 0 120 130 140 150 151 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 418 419 420 421 422 423 424 425 426 427 428 429 430 431 450 5000 5001 | vghblowa | 0 500 501 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 518 519 520 521 522 523 524 525 526 527 528 529 530 531 550 820 821 822 823 824 5000 5001 5020 5030 5050 5100 5101 |
| p83a | bola | 0 10 11 20 192 3020 | bola | 0 10 11 192 3020 3021 5050 5100 5101 5110 5120 |
| p83b | bola | 0 10 11 191 3020 3021 5050 5100 5101 5110 5120 | bola | 0 10 11 192 3020 3021 5050 5100 5101 5110 5120 |
| p83c | bola | 0 10 11 20 40 50 52 192 230 3020 3021 5050 5100 5101 5110 5120 | bola | 0 10 11 192 3020 3021 5000 5001 5050 5100 5101 5110 5120 |
| p83d | bola | 0 10 11 12 20 40 50 51 52 120 132 140 191 210 230 240 440 600 610 630 800 801 810 811 820 1100 1220 1700 3020 3200 5000 5020 5030 5035 5040 5050 5070 5071 5100 5101 5110 5120 | bola | 0 10 11 12 20 40 50 52 120 192 200 210 230 400 410 430 440 600 610 630 800 801 810 812 813 820 1000 1700 3020 3021 3200 5000 5001 5030 5035 5050 5070 5071 5100 5101 5110 5120 |
| p83e | bola | 0 10 11 12 20 40 50 52 100 105 120 140 192 200 210 220 230 240 400 430 440 610 640 1000 1500 1600 1700 3021 5000 5001 5010 5011 5030 5050 5070 5071 5100 5101 5110 5120 | bola | 0 10 11 12 20 40 50 52 105 106 120 130 131 140 192 200 210 220 230 400 430 440 600 610 630 1220 1600 3020 3200 5000 5001 5030 5050 5100 5101 5110 5120 |
| p84 | vghshota | 0 20 140 150 151 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 418 419 420 421 422 450 820 1640 1641 1642 1643 5000 5001 5050 5100 5101 5110 | vghshotb | 0 500 501 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 518 519 520 521 522 550 820 5000 5001 5020 5030 5050 5100 5101 5110 5120 |
| p84k | vghshota | 0 440 5000 5030 5050 5100 5101 5110 5150 | vghshotb | 0 180 540 |
| p84x | vghshotb | 0 20 140 150 151 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 418 419 420 421 422 450 820 1640 1641 1642 1643 5000 5001 5050 5100 5101 5110 | vghshota | 0 500 501 502 503 504 505 506 507 508 509 510 511 512 513 514 515 516 517 518 519 520 521 522 550 820 5000 5001 5020 5030 5050 5100 5101 5110 5120 |
| p85 | vgsum | 0 201 202 | vgsum | 0 5000 5001 |
| p86 | vgvel | 0 300 | vgvel | 0 300 |
| p87 | vghshotc | 0 600 601 602 603 | vghshotc | 0 700 5000 5020 5030 5050 5100 5101 |
| p88 | vgteama | 0 400 | vgteamb | 0 400 |
| p88 | vgteamc | 0 400 | vgteamd | 0 400 |
| p88a | vgteama | 400 | vgteamc | 400 |
| p88t | vgteama | 0 400 | vgteamb | 0 400 |
| p89 | vgsmalla | 0 400 401 402 403 404 405 406 | vgsmallb | 0 500 502 503 505 604 605 5000 5001 |
| p89x | vgsmallb | 0 400 401 402 403 404 405 406 | vgsmalla | 0 500 502 503 505 604 605 5000 5001 |
| p91 | vgteama | 0 400 | vgteamb | 0 400 |
| p91 | vgteamc | 0 400 | vgteamd | 0 400 5030 5050 5100 5101 5110 |
| p92 | vgpblowa | 0 400 401 402 403 404 405 406 407 420 5000 5001 | vgpblowb | 0 500 501 502 503 505 5000 5001 |
| p92x | vgpblowb | 0 400 401 402 403 404 405 406 407 420 5000 5001 | vgpblowa | 0 500 501 502 503 505 5000 5001 |
| p93 | vgpica | 0 400 401 402 403 404 410 412 502 5000 5001 | vgpicb | 0 400 401 402 420 500 502 503 510 512 5000 5001 |
| p93c | vgpicc | 0 400 401 402 403 404 410 412 502 5000 5001 | vgpica | 0 400 401 402 420 500 502 503 510 512 5000 5001 |
| p93x | vgpicb | 0 400 401 402 403 404 410 412 502 5000 5001 | vgpica | 0 400 401 402 420 500 502 503 510 512 5000 5001 |
