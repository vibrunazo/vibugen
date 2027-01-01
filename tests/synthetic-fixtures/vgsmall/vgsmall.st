; Probe 89 (oracle/probes/p89-small.md), written for vibugen: whoever is player 1 acts (400 and on), player 2 stands by or is struck (500 and on). Lengths are in the
; units of a 320 screen, with const240p, but for what a controller itself is asked about. +1 keeps what the triggers say.

[Statedef 400]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 400, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 400, at 2]
type = GameMakeAnim
trigger1 = time = 2
value = 60
pos = 10, -20

[State 400, at 3]
type = GameMakeAnim
trigger1 = time = 3
value = S211
under = 1

[State 400, at 4]
type = GameMakeAnim
trigger1 = time = 4
value = 211

[State 400, at 5]
type = GameMakeAnim
trigger1 = time = 5
value = S9999

[State 400, at 6]
type = GameMakeAnim
trigger1 = time = 6
value = F40
random = 20, 30
pos = 1, 2

[State 400, at 7]
type = GameMakeAnim
trigger1 = time = 7
value = 60 + (var(0) = 0) + 200 * (var(0) != 0)
random = 0

[State 400, at 8]
type = GameMakeAnim
trigger1 = time = 8
pos = 3

[State 400, at 9]
type = Explod
trigger1 = time = 9
anim = 0
id = 5

[State 400, at 12]
type = RemoveExplod
trigger1 = time = 12
id = 0

[State 400, at 14]
type = RemoveExplod
trigger1 = time = 14

[State 400, at 15]
type = ForceFeedback
trigger1 = time = 15
waveform = sinesquare
time = 20
ampl = 200, 3, 0, 0

[Statedef 401]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 401, at 2]
type = PlaySnd
trigger1 = time = 2
value = S5, 0
lowpriority = 1
channel = 3

[State 401, at 3]
type = PlaySnd
trigger1 = time = 3
value = S5, 0
loop = 1
volume = 50

[State 401, at 4]
type = PlaySnd
trigger1 = time = 4
value = S5, 0
loop = 1
volumescale = 60

[State 401, at 5]
type = PlaySnd
trigger1 = time = 5
value = S5, 1
loop = 0
volume = -100

[State 401, at 6]
type = PlaySnd
trigger1 = time = 6
value = F5, 2
pan = -40

[State 401, at 7]
type = PlaySnd
trigger1 = time = 7
value = S5, 3
abspan = 25

[State 401, at 8]
type = PlaySnd
trigger1 = time = 8
value = S5, 4

[State 401, at 9]
type = PlaySnd
trigger1 = time = 9
value = S5, 5
volumescale = 80
volume = 50

[State 401, at 10]
type = PlaySnd
trigger1 = time = 10
value = S5, 6
lowpriority = time > 20
pan = var(0) + 7
loop = time < 20
channel = 0

[State 401, at 11]
type = StopSnd
trigger1 = time = 11
channel = 3

[State 401, at 12]
type = StopSnd
trigger1 = time = 12
channel = -1

[State 401, at 13]
type = StopSnd
trigger1 = time = 13
channel = time - 9

[State 401, at 14]
type = SndPan
trigger1 = time = 14
channel = 3
pan = 20

[State 401, at 15]
type = SndPan
trigger1 = time = 15
channel = 3
abspan = -15

[State 401, at 16]
type = SndPan
trigger1 = time = 16
channel = time - 9
pan = time * 2

[State 401, at 17]
type = SndPan
trigger1 = time = 17
channel = 2

[Statedef 402]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 402, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 402, for the distance]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = 0, 0

[State 402, at 6]
type = AttackDist
trigger1 = time = 6
value = const240p(30)

[State 402, at 10]
type = AttackDist
trigger1 = time = 10
value = const240p(100)

[State 402, at 14]
type = AttackDist
trigger1 = time = 14
value = const240p(-5)

[State 402, at 18]
type = AttackDist
trigger1 = time = 18
value = const240p(30), const240p(100)

[State 402, at 22]
type = Turn
trigger1 = time = 22

[State 402, at 26]
type = AttackDist
trigger1 = time = 26
value = const240p(50)

[State 402, at 30]
type = AttackDist
trigger1 = time = 30
value = const240p(50), const240p(60)

[State 402, another]
type = HitDef
trigger1 = time = 34
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = 0, 0

[State 402, at 40]
type = Turn
trigger1 = time = 40

[Statedef 502]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 502, his place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[Statedef 403]
type = S
movetype = A
physics = N
anim = 211
ctrl = 0
velset = 0, 0

[State 403, his place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 403, the first]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = 0, 0

[State 403, at 14]
type = MoveHitReset
trigger1 = time = 14

[State 403, the second]
type = HitDef
trigger1 = time = 20
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = 0, 0

[Statedef 503]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 503, his place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 404]
type = S
movetype = A
physics = N
anim = 211
ctrl = 0
velset = 0, 0

[State 404, his place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 404, for a target]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = 0, 0
p2stateno = 604
id = 3

[State 404, at 8]
type = BindToTarget
trigger1 = time = 8
pos = 10, -5, Head
time = 3

[State 404, at 14]
type = BindToTarget
trigger1 = time = 14
pos = -12, 4, Mid

[State 404, at 20]
type = BindToTarget
trigger1 = time = 20
pos = 15
time = 4

[State 404, at 21]
type = PosAdd
trigger1 = time = 21
x = 2

[State 404, at 27]
type = PosAdd
trigger1 = time = 27
x = 2

[State 404, at 30]
type = BindToTarget
trigger1 = time = 30
pos = 0, 0, Foot

[State 404, at 34]
type = BindToTarget
trigger1 = time = 34
id = 77
pos = 99, 99

[State 404, at 36]
type = BindToTarget
trigger1 = time = 36
id = 3
pos = time, -time

[State 404, at 38]
type = BindToTarget
trigger1 = time = 38

[Statedef 604]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 604, his own again]
type = SelfState
trigger1 = time = 60
value = 500

[Statedef 405]
type = S
movetype = A
physics = N
anim = 211
ctrl = 0
velset = 0, 0

[State 405, his place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 405, for a target]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = 0, 0
p2stateno = 605

[State 405, at 12]
type = TargetVelSet
trigger1 = time = 12
x = 3

[State 405, at 16]
type = TargetVelSet
trigger1 = time = 16
y = -2

[State 405, at 20]
type = TargetVelSet
trigger1 = time = 20
x = 1.5
y = 0.5
id = -1

[State 405, at 24]
type = TargetVelSet
trigger1 = time = 24
x = 9
id = 5

[State 405, at 28]
type = TargetVelSet
trigger1 = time = 28

[State 405, at 32]
type = BindToTarget
trigger1 = time = 32
pos = 10, -5, Head
time = 3

[State 405, at 38]
type = BindToTarget
trigger1 = time = 38
pos = 10, -5, Mid

[State 405, at 42]
type = TargetVelSet
trigger1 = time = 42
x = 0
y = 0

[Statedef 605]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 605, his own]
type = SelfState
trigger1 = time = 1
value = 505

[Statedef 505]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[Statedef 406]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1, -0.5, 0

[Statedef 500]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 500, his place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef -2]

[State -2, from 150 on]
type = ChangeState
trigger1 = gametime = 150
value = ifelse(teamside = 1, 400, 500)

[State -2, from 200 on]
type = ChangeState
trigger1 = gametime = 200
value = ifelse(teamside = 1, 401, 500)

[State -2, from 240 on]
type = ChangeState
trigger1 = gametime = 240
value = ifelse(teamside = 1, 402, 502)

[State -2, from 300 on]
type = ChangeState
trigger1 = gametime = 300
value = ifelse(teamside = 1, 403, 503)

[State -2, from 360 on]
type = ChangeState
trigger1 = gametime = 360
value = ifelse(teamside = 1, 404, 503)

[State -2, from 450 on]
type = ChangeState
trigger1 = gametime = 450
value = ifelse(teamside = 1, 405, 503)

[State -2, from 520 on]
type = ChangeState
trigger1 = gametime = 520
value = ifelse(teamside = 1, 406, 500)

[Statedef +1]

[State +1, numexplod(0)]
type = VarSet
trigger1 = 1
var(10) = numexplod(0)
ignorehitpause = 1

[State +1, numexplod]
type = VarSet
trigger1 = 1
var(11) = numexplod
ignorehitpause = 1

[State +1, inguarddist]
type = VarSet
trigger1 = 1
var(12) = inguarddist
ignorehitpause = 1

[State +1, movehit]
type = VarSet
trigger1 = 1
var(13) = movehit
ignorehitpause = 1

[State +1, movecontact]
type = VarSet
trigger1 = 1
var(14) = movecontact
ignorehitpause = 1

[State +1, hitcount]
type = VarSet
trigger1 = 1
var(15) = hitcount
ignorehitpause = 1

[State +1, numtarget]
type = VarSet
trigger1 = 1
var(16) = numtarget
ignorehitpause = 1

[State +1, time]
type = VarSet
trigger1 = 1
var(17) = time
ignorehitpause = 1

[State +1, uniqhitcount]
type = VarSet
trigger1 = 1
var(18) = uniqhitcount
ignorehitpause = 1
