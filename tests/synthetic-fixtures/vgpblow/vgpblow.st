; Probe 92 (oracle/probes/p92-blow-at-a-shot.md), written for vibugen: player 1 strikes (400 and on) at the shots of player 2 (500 and on). Lengths are in the
; units of a 320 screen, with const240p.

[Statedef 400]
type = S
movetype = A
physics = N
anim = 220
ctrl = 0
velset = 0, 0

[State 400, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 400, the blow]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAFP
pausetime = 4, 4
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5

[Statedef 401]
type = S
movetype = A
physics = N
anim = 220
ctrl = 0
velset = 0, 0

[State 401, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 401, the blow]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAFP
pausetime = 4, 4
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5
p1stateno = 420

[State 401, with control]
type = CtrlSet
trigger1 = time = 0
value = 1

[Statedef 402]
type = S
movetype = A
physics = N
anim = 220
ctrl = 0
velset = 0, 0

[State 402, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 402, the blow]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 4, 4
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5

[Statedef 403]
type = S
movetype = A
physics = N
anim = 220
ctrl = 0
velset = 0, 0

[State 403, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 403, the blow]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAFP
pausetime = 4, 4
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5
affectteam = F

[Statedef 404]
type = S
movetype = A
physics = N
anim = 221
ctrl = 0
velset = 0, 0

[State 404, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 404, the blow]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAFP
pausetime = 4, 4
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5

[Statedef 405]
type = S
movetype = A
physics = N
anim = 221
ctrl = 0
velset = 0, 0

[State 405, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 405, the blow]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAFP
pausetime = 4, 4
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5
hitonce = 1

[Statedef 406]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 406, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 406, who strikes at it]
type = Helper
trigger1 = time = 0
id = 6
stateno = 606
pos = const240p(75), 0

[State 406, the shot]
type = Projectile
trigger1 = time = 5
projid = 16
projanim = 1100
attr = S, SP
hitflag = MAF
guardflag = MA
animtype = light
damage = 20, 5
pausetime = 4, 4
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5
offset = const240p(20), const240p(-30)
velocity = const240p(1)
affectteam = B
projremovetime = 60

[Statedef 606]
type = S
movetype = A
physics = N
anim = 220
ctrl = 0
velset = 0, 0

[State 606, the blow]
type = HitDef
trigger1 = time = 1
attr = S, NA
hitflag = MAFP
affectteam = B
sparkno = -1
hitsound = -1

[State 606, turned to it]
type = Turn
trigger1 = time = 0

[State 606, gone]
type = DestroySelf
trigger1 = time = 70

[Statedef 407]
type = S
movetype = A
physics = N
anim = 220
ctrl = 0
velset = 0, 0

[State 407, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 407, the blow]
type = HitDef
trigger1 = time = 0
attr = S, NA
hitflag = MAFP
sparkno = -1
hitsound = -1

[State 407, is over]
type = StateTypeSet
trigger1 = time = 3
movetype = I

[Statedef 420]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[Statedef 500]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 500, his place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 500, the shot]
type = Projectile
trigger1 = time = 5
projid = 10
projanim = 1100
attr = S, SP
hitflag = MAF
guardflag = MA
animtype = light
damage = 20, 5
pausetime = 4, 4
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5
offset = const240p(15), const240p(-30)
velocity = const240p(3)
projremovetime = 60

[Statedef 501]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 501, his place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 501, the shot]
type = Projectile
trigger1 = time = 5
projid = 11
projanim = 1101
attr = S, SP
hitflag = MAF
guardflag = MA
animtype = light
damage = 20, 5
pausetime = 4, 4
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5
offset = const240p(15), const240p(-30)
velocity = const240p(3)
projremovetime = 60

[Statedef 502]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 502, his place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 502, the shot]
type = Projectile
trigger1 = time = 5
projid = 12
projanim = 1102
attr = S, SP
hitflag = MAF
guardflag = MA
animtype = light
damage = 20, 5
pausetime = 4, 4
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5
offset = const240p(5), const240p(-30)
velocity = const240p(90)
projremovetime = 60

[Statedef 503]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 503, his place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 503, the shot]
type = Projectile
trigger1 = time = 5
projid = 13
projanim = 1100
attr = S, SP
hitflag = MAF
guardflag = MA
animtype = light
damage = 20, 5
pausetime = 4, 4
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5
offset = const240p(15), const240p(-30)
velocity = const240p(3)
projremovetime = 60
projhits = 3

[Statedef 505]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 505, his place]
type = PosSet
trigger1 = time = 0
x = const240p(90) - camerapos x
y = 0

[Statedef -2]

[State -2, from 150 on]
type = ChangeState
trigger1 = !ishelper && gametime = 150
value = ifelse(teamside = 1, 400, 500)

[State -2, from 230 on]
type = ChangeState
trigger1 = !ishelper && gametime = 230
value = ifelse(teamside = 1, 400, 501)

[State -2, from 310 on]
type = ChangeState
trigger1 = !ishelper && gametime = 310
value = ifelse(teamside = 1, 401, 500)

[State -2, from 390 on]
type = ChangeState
trigger1 = !ishelper && gametime = 390
value = ifelse(teamside = 1, 400, 502)

[State -2, from 470 on]
type = ChangeState
trigger1 = !ishelper && gametime = 470
value = ifelse(teamside = 1, 402, 500)

[State -2, from 550 on]
type = ChangeState
trigger1 = !ishelper && gametime = 550
value = ifelse(teamside = 1, 403, 500)

[State -2, from 630 on]
type = ChangeState
trigger1 = !ishelper && gametime = 630
value = ifelse(teamside = 1, 404, 503)

[State -2, from 710 on]
type = ChangeState
trigger1 = !ishelper && gametime = 710
value = ifelse(teamside = 1, 405, 503)

[State -2, from 790 on]
type = ChangeState
trigger1 = !ishelper && gametime = 790
value = ifelse(teamside = 1, 406, 505)

[State -2, from 870 on]
type = ChangeState
trigger1 = !ishelper && gametime = 870
value = ifelse(teamside = 1, 407, 500)

[Statedef +1]

[State +1, numproj]
type = VarSet
trigger1 = 1
var(10) = numproj

[State +1, projcanceltime(0)]
type = VarSet
trigger1 = 1
var(11) = projcanceltime(0)

[State +1, projcontacttime(0)]
type = VarSet
trigger1 = 1
var(12) = projcontacttime(0)

[State +1, projhittime(0)]
type = VarSet
trigger1 = 1
var(13) = projhittime(0)

[State +1, movecontact]
type = VarSet
trigger1 = 1
var(14) = movecontact

[State +1, movehit]
type = VarSet
trigger1 = 1
var(15) = movehit

[State +1, ctrl]
type = VarSet
trigger1 = 1
var(16) = ctrl

[State +1, numprojid(13)]
type = VarSet
trigger1 = 1
var(17) = numprojid(13)

[State +1, hitcount]
type = VarSet
trigger1 = 1
var(18) = hitcount

[State +1, projcanceltime(13)]
type = VarSet
trigger1 = 1
var(19) = projcanceltime(13)

[State +1, time]
type = VarSet
trigger1 = 1
var(20) = time
