; Probe 82 (oracle/probes/p82-helper-hits.md): the states vghblowa and vghblowb share, each with its own copy, so that a trace's state owner
; says whose runs. Whoever is player 1 makes the helpers (400 and on, one state a case), and whoever is player 2 is hit by them or hits
; them (500 and on). Helpers run 1600 and on, whoever is put into another's states 820 and on. Lengths are given in the units of a 320
; screen, with const240p. State +1 keeps, for everyone who runs it, what the triggers of hits say.

; player 1 between two cases: his life, his power, his attack
[Statedef 450]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 450, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 450, towards the other again]
type = Turn
trigger1 = time = 0
trigger1 = facing = ifelse(teamside = 1, -1, 1)

[State 450, his life]
type = LifeSet
trigger1 = time = 0
value = const(data.life)

[State 450, his power]
type = PowerSet
trigger1 = time = 0
value = 1000

[State 450, his attack]
type = AttackMulSet
trigger1 = time = 0
value = 1

; player 2 between two cases: his life, his power, his attack
[Statedef 550]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 550, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 550, towards the other again]
type = Turn
trigger1 = time = 0
trigger1 = facing = ifelse(teamside = 1, -1, 1)

[State 550, his life]
type = LifeSet
trigger1 = time = 0
value = const(data.life)

[State 550, his power]
type = PowerSet
trigger1 = time = 0
value = 1000

[State 550, his attack]
type = AttackMulSet
trigger1 = time = 0
value = 1

; A: a blow of a helper: whose the hit is, the power, the pause
[Statedef 400]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 400, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 400, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1600
pos = const240p(100), 0

[Statedef 500]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 500, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1600]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1600, a blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 1600, gone]
type = DestroySelf
trigger1 = time >= 30

; B: its own attack, not its maker's
[Statedef 401]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 401, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 401, half as much again]
type = AttackMulSet
trigger1 = time = 0
value = 1.5

[State 401, it]
type = Helper
trigger1 = time = 1
id = 7
stateno = 1601
pos = const240p(100), 0

[Statedef 501]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 501, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1601]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1601, a blow]
type = HitDef
trigger1 = time = 2 || time = 24
attr = S, NA
damage = 40, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = 0
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 1601, its own]
type = AttackMulSet
trigger1 = time = 20
value = 2

[State 1601, gone]
type = DestroySelf
trigger1 = time >= 40

; C: juggle points: each helper has its own, and they are spent on one who falls
[Statedef 402]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 402, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 402, the first]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1602
pos = const240p(110), 0

[State 402, the second]
type = Helper
trigger1 = time = 34
id = 8
stateno = 1604
pos = const240p(120), 0

[State 402, the third]
type = Helper
trigger1 = time = 50
id = 9
stateno = 1605
pos = const240p(145), 0

[Statedef 502]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 502, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1602]
type = S
movetype = A
physics = N
anim = 211
velset = 0, 0
juggle = 10

[State 1602, one that throws up]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = low
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-1), const240p(-6)
air.velocity = const240p(-1), const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1

[State 1602, again]
type = ChangeState
trigger1 = time = 20
value = 1603

[Statedef 1603]
type = S
movetype = A
physics = N
anim = 211
juggle = 6

[State 1603, one that throws up]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = low
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-1), const240p(-6)
air.velocity = const240p(-1), const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1

[State 1603, gone]
type = DestroySelf
trigger1 = time >= 40

[Statedef 1604]
type = S
movetype = A
physics = N
anim = 211
velset = 0, 0
juggle = 6

[State 1604, one that throws up]
type = HitDef
trigger1 = time = 1
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = low
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-1), const240p(-6)
air.velocity = const240p(-1), const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1

[State 1604, gone]
type = DestroySelf
trigger1 = time >= 12

[Statedef 1605]
type = S
movetype = A
physics = N
anim = 211
velset = 0, 0
juggle = 15

[State 1605, one that throws up]
type = HitDef
trigger1 = time = 1
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = low
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-1), const240p(-6)
air.velocity = const240p(-1), const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1

[State 1605, gone]
type = DestroySelf
trigger1 = time >= 20

; D: what a helper does to its target, and its end while he is held
[Statedef 403]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 403, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 403, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1606
pos = const240p(100), 0

[Statedef 503]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 503, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1606]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1606, a blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 40
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 1606, less life]
type = TargetLifeAdd
trigger1 = time = 16
value = -20

[State 1606, more power]
type = TargetPowerAdd
trigger1 = time = 16
value = 30

[State 1606, its own]
type = TargetState
trigger1 = time = 18
value = 820

[State 1606, round]
type = TargetFacing
trigger1 = time = 18
value = 1

[State 1606, held]
type = TargetBind
trigger1 = time = 18
time = 40
pos = const240p(20), const240p(-20)

[State 1606, gone]
type = DestroySelf
trigger1 = time >= 28

; whoever a helper holds: in its player's states
[Statedef 820]
type = A
movetype = H
physics = N
velset = 0, 0

[State 820, its picture]
type = ChangeAnim
trigger1 = time = 0
value = 5030

[State 820, back]
type = SelfState
trigger1 = time = 30
value = 5050

; E: p1stateno and p2stateno: it ends, and he goes on in the states of its player, where he makes a helper
[Statedef 404]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 404, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 404, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1607
pos = const240p(100), 0

[Statedef 504]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 504, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1607]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1607, a blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
p1stateno = 1608
p2stateno = 821

[Statedef 1608]
type = S
movetype = A
physics = N
anim = 0
velset = 0, 0

[State 1608, gone]
type = DestroySelf
trigger1 = time >= 6

; whoever a helper threw: a helper of his own is made here, and by his own state -2
[Statedef 821]
type = A
movetype = H
physics = N
velset = 0, const240p(-1)

[State 821, its picture]
type = ChangeAnim
trigger1 = time = 0
value = 5030

[State 821, made here]
type = Helper
trigger1 = time = 12
id = 9
stateno = 1609
pos = 30, -10
size.height = 40
size.ground.front = 9
size.ground.back = 8

[State 821, less life]
type = LifeAdd
trigger1 = time = 14
value = -5

[State 821, a command]
type = VarAdd
trigger1 = command = "a"
var(3) = 1
ignorehitpause = 1

[State 821, its height]
type = VarSet
trigger1 = time = 5
var(55) = const(size.height)

[State 821, back]
type = SelfState
trigger1 = time = 30
value = 5050

; made in the states of another
[Statedef 1609]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1609, gone]
type = DestroySelf
trigger1 = time >= 24

; F: at the stage's edge: a helper is pushed back, its player is not
[Statedef 405]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 405, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 405, at the stage's edge, or that far from the screen's middle, until the camera comes to rest]
type = PosSet
trigger1 = time < 38
x = const240p(100)

[State 405, it]
type = Helper
trigger1 = time = 40
id = 7
stateno = 1610
postype = p2
pos = const240p(22), 0
facing = -1

[Statedef 505]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 505, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 505, at the stage's edge, or that far from the screen's middle, until the camera comes to rest]
type = PosSet
trigger1 = time < 38
x = const240p(240)

[Statedef 1610]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1610, a blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
ground.cornerpush.veloff = const240p(-6)

[State 1610, gone]
type = DestroySelf
trigger1 = time >= 40

; G: its player and it hit on one tick
[Statedef 406]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 406, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 406, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1611
pos = const240p(100), 0

[State 406, a blow]
type = HitDef
trigger1 = time = 3
attr = S, NA
damage = 20, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 4, 5
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 406, his picture]
type = ChangeAnim
trigger1 = time = 3
value = 201

[Statedef 506]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 506, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1611]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1611, a blow]
type = HitDef
trigger1 = time = 3
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 1611, gone]
type = DestroySelf
trigger1 = time >= 40

; H: the same, and his puts the other into a state of his
[Statedef 407]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 407, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 407, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1611
pos = const240p(100), 0

[State 407, a blow]
type = HitDef
trigger1 = time = 3
attr = S, NA
damage = 20, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 4, 5
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
p2stateno = 822

[State 407, his picture]
type = ChangeAnim
trigger1 = time = 3
value = 201

[Statedef 507]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 507, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; whoever was put here by one of two blows
[Statedef 822]
type = S
movetype = H
physics = N
velset = 0, 0

[State 822, its picture]
type = ChangeAnim
trigger1 = time = 0
value = 5000

[State 822, back]
type = SelfState
trigger1 = time = 20
value = 0
ctrl = 1

; I: two helpers, the later one's puts him into a state
[Statedef 408]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 408, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 408, one]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1611
pos = const240p(100), 0

[State 408, one with a state for him]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1612
pos = const240p(98), 0

[Statedef 508]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 508, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1612]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1612, a blow]
type = HitDef
trigger1 = time = 3
attr = S, NA
damage = 50, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
p2stateno = 822

[State 1612, gone]
type = DestroySelf
trigger1 = time >= 40

; J: two helpers, the older one's puts him into a state
[Statedef 409]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 409, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 409, one with a state for him]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1612
pos = const240p(98), 0

[State 409, one]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1611
pos = const240p(100), 0

[Statedef 509]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 509, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; K: a helper's blow and his meet: both land
[Statedef 410]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 410, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 410, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1600
pos = const240p(100), 0

[Statedef 510]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 510, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 510, a blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 35, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 510, his picture]
type = ChangeAnim
trigger1 = time = 2
value = 212

; L: the same, his of a higher priority
[Statedef 411]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 411, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 411, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1600
pos = const240p(100), 0

[Statedef 511]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 511, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 511, a blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 35, 0
animtype = light
guardflag = MA
hitflag = MAF
priority = 5, Hit
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 511, his picture]
type = ChangeAnim
trigger1 = time = 2
value = 212

; M: a helper is hit, at the stage's edge: its own life, no power for its player, no push for who hits; it ends while it is his target
[Statedef 412]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 412, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 412, at the stage's edge, or that far from the screen's middle, until the camera comes to rest]
type = PosSet
trigger1 = time < 38
x = const240p(-60)

[State 412, it]
type = Helper
trigger1 = time = 40
id = 7
stateno = 1613
pos = const240p(-90), 0

[Statedef 512]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 512, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 512, at the stage's edge, or that far from the screen's middle, until the camera comes to rest]
type = PosSet
trigger1 = time < 38
x = const240p(-110)

[State 512, a blow]
type = HitDef
trigger1 = time = 44
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 40
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
ground.cornerpush.veloff = const240p(-6)

[State 512, his picture]
type = ChangeAnim
trigger1 = time = 44
value = 212

; one that stands by
[Statedef 1613]
type = S
movetype = I
physics = S
anim = 0
ctrl = 1
velset = 0, 0

; N: a helper falls and lies, and its player presses buttons
[Statedef 413]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 413, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 413, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1613
pos = const240p(90), 0

[Statedef 513]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 513, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 513, one that throws up]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = low
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-1), const240p(-4)
air.velocity = const240p(-1), const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1

[State 513, his picture]
type = ChangeAnim
trigger1 = time = 4
value = 212

[State 513, and that no more]
type = ChangeAnim
trigger1 = time = 20
value = 0

; O: a helper dies
[Statedef 414]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 414, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 414, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1614
pos = const240p(90), 0

[Statedef 514]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 514, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 514, one that throws up]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = low
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-1), const240p(-6)
air.velocity = const240p(-1), const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1

[State 514, his picture]
type = ChangeAnim
trigger1 = time = 4
value = 212

[State 514, and that no more]
type = ChangeAnim
trigger1 = time = 20
value = 0

; one that stands by, with little life
[Statedef 1614]
type = S
movetype = I
physics = S
anim = 0
ctrl = 1
velset = 0, 0

[State 1614, little]
type = LifeSet
trigger1 = time = 0
value = 50

; P: one that is held to its player is hit
[Statedef 415]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 415, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 415, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1615

[State 415, along]
type = VelSet
trigger1 = time = 20
x = const240p(-1)

[Statedef 515]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 515, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 515, a blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 515, his picture]
type = ChangeAnim
trigger1 = time = 4
value = 212

; one that is held
[Statedef 1615]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1615, held]
type = BindToParent
trigger1 = time = 0
time = -1
pos = const240p(90), 0

; Q: its player holds back: one without keys of its own guards, and one with them
[Statedef 416]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 416, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 416, without]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1613
pos = const240p(90), 0

[State 416, with]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1613
pos = const240p(85), 0
keyctrl = 1

[Statedef 516]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 516, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 516, a blow]
type = HitDef
trigger1 = time = 6
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 516, his picture]
type = ChangeAnim
trigger1 = time = 6
value = 212

; R: a helper is thrown: in the states of the other it makes one too
[Statedef 417]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 417, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 417, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1613
pos = const240p(90), 0
keyctrl = 1
size.height = 40

[Statedef 517]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 517, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 517, a blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
p1stateno = 823
p2stateno = 821

[State 517, his picture]
type = ChangeAnim
trigger1 = time = 4
value = 212

; whoever threw a helper
[Statedef 823]
type = S
movetype = A
physics = N
anim = 0
velset = 0, 0

[State 823, held]
type = TargetBind
trigger1 = time = 0
time = 8
pos = const240p(25), const240p(-15)

[State 823, less life]
type = TargetLifeAdd
trigger1 = time = 5
value = -60

; S: a projectile meets two helpers
[Statedef 418]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 418, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 418, the nearer]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1613
pos = const240p(80), 0

[State 418, the farther]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1613
pos = const240p(50), 0

[Statedef 518]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 518, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 518, it]
type = Projectile
trigger1 = time = 3
projid = 3
projanim = 1000
offset = const240p(10), const240p(-30)
velocity = const240p(5), 0
projhits = 2
projmisstime = 4
projremovetime = 40
attr = S, NP
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 30, 15
givepower = 25, 10

; T: a helper reverses his blow
[Statedef 419]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 419, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 419, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1616
pos = const240p(85), 0

[Statedef 519]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 519, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 519, a blow]
type = HitDef
trigger1 = time = 6
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 519, his picture]
type = ChangeAnim
trigger1 = time = 6
value = 212

; one that reverses
[Statedef 1616]
type = S
movetype = A
physics = N
anim = 211
velset = 0, 0

[State 1616, it]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 45
pausetime = 8, 12
sparkno = -1
ground.type = high
getpower = 30
givepower = 10

[State 1616, gone]
type = DestroySelf
trigger1 = time >= 40

; U: he reverses a helper's
[Statedef 420]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 420, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 420, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1600
pos = const240p(100), 0

[Statedef 520]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 520, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 520, it]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 45
pausetime = 8, 12
sparkno = -1
ground.type = high
getpower = 30
givepower = 10

[State 520, his picture]
type = ChangeAnim
trigger1 = time = 0
value = 212

; V: a HitOverride of a helper's takes his blow
[Statedef 421]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 421, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 421, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1617
pos = const240p(90), 0

[Statedef 521]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 521, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 521, a blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 521, his picture]
type = ChangeAnim
trigger1 = time = 4
value = 212

; one with a HitOverride
[Statedef 1617]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1617, it]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
time = 20
stateno = 1618

; where it leads
[Statedef 1618]
type = S
movetype = I
physics = N
anim = 0
velset = const240p(-2), 0

[State 1618, gone]
type = DestroySelf
trigger1 = time >= 20

; W: DestroySelf by a player; the older of two with one id ends, and the other asks for it
[Statedef 422]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 422, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 422, nothing]
type = DestroySelf
trigger1 = time = 1

[State 422, and his state goes on]
type = VarSet
trigger1 = time = 1
var(41) = 1

[State 422, the older]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1619
pos = const240p(-20), 0

[State 422, the younger]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1620
pos = const240p(-30), 0

[Statedef 522]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 522, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; one that ends
[Statedef 1619]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1619, gone]
type = DestroySelf
trigger1 = time >= 6

; one that asks for the other by his id
[Statedef 1620]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1620, his id]
type = VarSet
trigger1 = time = 0
var(42) = helper(7), id

[State 1620, whether he is there]
type = VarAdd
trigger1 = playerid(var(42)), alive
var(43) = 1

[State 1620, his state]
type = VarSet
trigger1 = 1
var(44) = playerid(var(42)), time

[State 1620, gone]
type = DestroySelf
trigger1 = time >= 14

; X: a pause that holds a helper and not who holds it
[Statedef 423]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 423, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 423, held]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1621

[State 423, it]
type = Pause
trigger1 = time = 4
time = 12
movetime = 12

[State 423, along]
type = VelSet
trigger1 = time = 2
x = const240p(2)

[Statedef 523]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 523, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; one that is held
[Statedef 1621]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1621, held]
type = BindToParent
trigger1 = time = 0
time = -1
pos = const240p(-20), 0

[State 1621, gone]
type = DestroySelf
trigger1 = time >= 24

; Y: one blow meets player 1 at the edge and his helper in the air: the push of who hits is his alone
[Statedef 424]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 424, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 424, at the stage's edge, or that far from the screen's middle, until the camera comes to rest]
type = PosSet
trigger1 = time < 38
x = const240p(-240)

[State 424, his control]
type = CtrlSet
trigger1 = time = 40
value = 0

[State 424, it]
type = Helper
trigger1 = time = 40
id = 7
stateno = 1624
pos = const240p(8), 0

[Statedef 524]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 524, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 524, at the stage's edge, or that far from the screen's middle, until the camera comes to rest]
type = PosSet
trigger1 = time < 38
x = const240p(-180)

[State 524, a blow]
type = HitDef
trigger1 = time = 44
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
ground.cornerpush.veloff = const240p(-6)
air.cornerpush.veloff = const240p(-2)
guard.cornerpush.veloff = const240p(-5)
airguard.cornerpush.veloff = const240p(-1)

[State 524, his picture]
type = ChangeAnim
trigger1 = time = 44
value = 212

; Z: the same, and both guard
[Statedef 425]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 425, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 425, at the stage's edge, or that far from the screen's middle, until the camera comes to rest]
type = PosSet
trigger1 = time < 38
x = const240p(-240)

[State 425, his control]
type = CtrlSet
trigger1 = time = 40
value = 1

[State 425, it]
type = Helper
trigger1 = time = 40
id = 7
stateno = 1624
pos = const240p(8), 0

[Statedef 525]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 525, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 525, at the stage's edge, or that far from the screen's middle, until the camera comes to rest]
type = PosSet
trigger1 = time < 38
x = const240p(-180)

[State 525, a blow]
type = HitDef
trigger1 = time = 44
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
ground.cornerpush.veloff = const240p(-6)
air.cornerpush.veloff = const240p(-2)
guard.cornerpush.veloff = const240p(-5)
airguard.cornerpush.veloff = const240p(-1)

[State 525, his picture]
type = ChangeAnim
trigger1 = time = 44
value = 212

; one that hangs in the air
[Statedef 1624]
type = A
movetype = I
physics = N
anim = 0
ctrl = 1
velset = 0, 0

; AA: two helpers on one tick, each with a state for him
[Statedef 426]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 426, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 426, one]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1612
pos = const240p(98), 0

[State 426, the later]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1625
pos = const240p(100), 0

[Statedef 526]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 526, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1625]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1625, a blow]
type = HitDef
trigger1 = time = 3
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
p2stateno = 820

[State 1625, gone]
type = DestroySelf
trigger1 = time >= 40

; AB: a helper that dies by its own hand
[Statedef 427]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 427, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 427, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1626
pos = const240p(60), 0

[Statedef 527]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 527, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; one that takes its own life
[Statedef 1626]
type = S
movetype = I
physics = S
anim = 0
ctrl = 1
velset = 0, 0

[State 1626, by its own hand]
type = LifeAdd
trigger1 = time = 10
value = -2000

[State 1626, gone]
type = DestroySelf
trigger1 = time >= 30

; AC: whom it hit, once it has ended: his own HitFallSet with a velocity
[Statedef 428]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 428, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 428, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1629
pos = const240p(100), 0

[Statedef 528]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 528, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1629]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1629, a blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 40
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
fall.yvelocity = const240p(-2)

[State 1629, gone]
type = DestroySelf
trigger1 = time >= 20

; AD: the same, and its player hit him before it
[Statedef 429]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 429, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 429, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1630
pos = const240p(100), 0

[State 429, a blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 20, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 4, 5
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 40
ground.velocity = 0
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
fall.yvelocity = const240p(-2)

[State 429, his picture]
type = ChangeAnim
trigger1 = time = 2
value = 201

[Statedef 529]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 529, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1630]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1630, a blow]
type = HitDef
trigger1 = time = 14
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 40
ground.velocity = 0
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
fall.yvelocity = const240p(-2)

[State 1630, gone]
type = DestroySelf
trigger1 = time >= 24

; AE: its player and it hit him on one tick, it ends, and then its player's with nochainid and one without
[Statedef 430]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 430, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 430, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1631
pos = const240p(100), 0

[State 430, with an id, and a state for him]
type = HitDef
trigger1 = time = 3
attr = S, NA
damage = 20, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 4, 5
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
id = 77
p2stateno = 824

[State 430, not after that one]
type = HitDef
trigger1 = time = 30
attr = S, NA
damage = 15, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 4, 5
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
nochainid = 77

[State 430, after any]
type = HitDef
trigger1 = time = 45
attr = S, NA
damage = 15, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 4, 5
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 430, his picture]
type = ChangeAnim
trigger1 = time = 3
value = 201

[Statedef 530]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 530, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; whoever was put here by one of two blows, for longer
[Statedef 824]
type = S
movetype = H
physics = N
velset = 0, 0

[State 824, its picture]
type = ChangeAnim
trigger1 = time = 0
value = 5000

[State 824, back]
type = SelfState
trigger1 = time = 60
value = 0
ctrl = 1

[Statedef 1631]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1631, a blow]
type = HitDef
trigger1 = time = 3
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
id = 78

[State 1631, gone]
type = DestroySelf
trigger1 = time >= 20

; AF: player 2 and a helper of his hit one of player 1's on one tick
[Statedef 431]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 431, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 431, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1613
pos = const240p(90), 0

[Statedef 531]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 531, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 531, his]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1632
pos = const240p(20), 0

[State 531, a blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 531, his picture]
type = ChangeAnim
trigger1 = time = 4
value = 212

[Statedef 1632]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1632, a blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 1632, gone]
type = DestroySelf
trigger1 = time >= 30

; run k, player 1: his helper's blow ends the round
[Statedef 440]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 440, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 440, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1622
pos = const240p(100), 0

[State 440, back to standing]
type = ChangeState
trigger1 = time = 90
value = 0
ctrl = 1

[Statedef 1622]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1622, one that throws up]
type = HitDef
trigger1 = time = 5
attr = S, HA
damage = 2000, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = low
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-1), const240p(-6)
air.velocity = const240p(-1), const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1

; run k, player 2: a helper of his that hits when he is out
[Statedef 540]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 540, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 540, it]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1623
pos = const240p(100), 0

[Statedef 1623]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1623, a blow]
type = HitDef
trigger1 = time = 40
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 1623, held into the next round]
type = TargetBind
trigger1 = time = 60
time = -1
pos = const240p(20), 0

; run g, player 1: he and his helper hit on one tick whoever guards with 25 life
[Statedef 441]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 441, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 441, his power]
type = PowerSet
trigger1 = time = 0
value = 1000

[State 441, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1627
pos = const240p(100), 0

[State 441, a blow]
type = HitDef
trigger1 = time = 5
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 441, his picture]
type = ChangeAnim
trigger1 = time = 5
value = 201

[State 441, back to standing]
type = ChangeState
trigger1 = time = 60
value = 0
ctrl = 1

; run g, player 2: he holds back
[Statedef 541]
type = S
movetype = I
physics = N
anim = 0
ctrl = 1
velset = 0, 0

[State 541, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 541, his life]
type = LifeSet
trigger1 = time = 0
value = 25

[State 541, his power]
type = PowerSet
trigger1 = time = 0
value = 1000

; run g, player 1: he and his helper hit on one tick whoever guards with 15 life, and neither blow may kill
[Statedef 442]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 442, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 442, his power]
type = PowerSet
trigger1 = time = 0
value = 1000

[State 442, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1628
pos = const240p(100), 0

[State 442, a blow]
type = HitDef
trigger1 = time = 5
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
guard.kill = 0

[State 442, his picture]
type = ChangeAnim
trigger1 = time = 5
value = 201

[State 442, back to standing]
type = ChangeState
trigger1 = time = 60
value = 0
ctrl = 1

; run g, player 2: he holds back
[Statedef 542]
type = S
movetype = I
physics = N
anim = 0
ctrl = 1
velset = 0, 0

[State 542, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 542, his life]
type = LifeSet
trigger1 = time = 0
value = 15

[State 542, his power]
type = PowerSet
trigger1 = time = 0
value = 1000

; run g, player 1: he and his helper hit on one tick whoever guards with 15 life
[Statedef 443]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 443, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 443, his power]
type = PowerSet
trigger1 = time = 0
value = 1000

[State 443, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1627
pos = const240p(100), 0

[State 443, a blow]
type = HitDef
trigger1 = time = 5
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 443, his picture]
type = ChangeAnim
trigger1 = time = 5
value = 201

[State 443, back to standing]
type = ChangeState
trigger1 = time = 60
value = 0
ctrl = 1

; run g, player 2: he holds back
[Statedef 543]
type = S
movetype = I
physics = N
anim = 0
ctrl = 1
velset = 0, 0

[State 543, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 543, his life]
type = LifeSet
trigger1 = time = 0
value = 15

[State 543, his power]
type = PowerSet
trigger1 = time = 0
value = 1000

[Statedef 1627]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1627, a blow]
type = HitDef
trigger1 = time = 5
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10

[State 1627, gone]
type = DestroySelf
trigger1 = time >= 40

[Statedef 1628]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1628, a blow]
type = HitDef
trigger1 = time = 5
attr = S, NA
damage = 30, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 8, 10
guard.pausetime = 5, 7
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
guard.kill = 0

[State 1628, gone]
type = DestroySelf
trigger1 = time >= 40

; What each reads on every tick, a hit pause and a pause of its own included. A redirect that finds nobody gives nothing, which a variable
; takes as 0

[Statedef +1]

[State +1, numtarget]
type = VarSet
trigger1 = 1
var(10) = numtarget
ignorehitpause = 1

[State +1, (target, id)]
type = VarSet
trigger1 = 1
var(11) = (target, id)
ignorehitpause = 1

[State +1, movecontact]
type = VarSet
trigger1 = 1
var(12) = movecontact
ignorehitpause = 1

[State +1, movehit]
type = VarSet
trigger1 = 1
var(13) = movehit
ignorehitpause = 1

[State +1, moveguarded]
type = VarSet
trigger1 = 1
var(14) = moveguarded
ignorehitpause = 1

[State +1, movereversed]
type = VarSet
trigger1 = 1
var(15) = movereversed
ignorehitpause = 1

[State +1, hitcount]
type = VarSet
trigger1 = 1
var(16) = hitcount
ignorehitpause = 1

[State +1, uniqhitcount]
type = VarSet
trigger1 = 1
var(17) = uniqhitcount
ignorehitpause = 1

[State +1, hitshakeover]
type = VarSet
trigger1 = 1
var(18) = hitshakeover
ignorehitpause = 1

[State +1, hitover]
type = VarSet
trigger1 = 1
var(19) = hitover
ignorehitpause = 1

[State +1, hitfall]
type = VarSet
trigger1 = 1
var(20) = hitfall
ignorehitpause = 1

[State +1, canrecover]
type = VarSet
trigger1 = 1
var(21) = canrecover
ignorehitpause = 1

[State +1, inguarddist]
type = VarSet
trigger1 = 1
var(22) = inguarddist
ignorehitpause = 1

[State +1, alive]
type = VarSet
trigger1 = 1
var(23) = alive
ignorehitpause = 1

[State +1, power]
type = VarSet
trigger1 = 1
var(24) = power
ignorehitpause = 1

[State +1, gethitvar(damage)]
type = VarSet
trigger1 = 1
var(25) = gethitvar(damage)
ignorehitpause = 1

[State +1, gethitvar(hitcount)]
type = VarSet
trigger1 = 1
var(26) = gethitvar(hitcount)
ignorehitpause = 1

[State +1, gethitvar(fallcount)]
type = VarSet
trigger1 = 1
var(27) = gethitvar(fallcount)
ignorehitpause = 1

[State +1, gethitvar(hitshaketime)]
type = VarSet
trigger1 = 1
var(28) = gethitvar(hitshaketime)
ignorehitpause = 1

[State +1, gethitvar(hittime)]
type = VarSet
trigger1 = 1
var(29) = gethitvar(hittime)
ignorehitpause = 1

[State +1, gethitvar(slidetime)]
type = VarSet
trigger1 = 1
var(30) = gethitvar(slidetime)
ignorehitpause = 1

[State +1, gethitvar(ctrltime)]
type = VarSet
trigger1 = 1
var(31) = gethitvar(ctrltime)
ignorehitpause = 1

[State +1, gethitvar(chainid)]
type = VarSet
trigger1 = 1
var(32) = gethitvar(chainid)
ignorehitpause = 1

[State +1, gethitvar(animtype)]
type = VarSet
trigger1 = 1
var(33) = gethitvar(animtype)
ignorehitpause = 1

[State +1, gethitvar(groundtype)]
type = VarSet
trigger1 = 1
var(34) = gethitvar(groundtype)
ignorehitpause = 1

[State +1, gethitvar(airtype)]
type = VarSet
trigger1 = 1
var(35) = gethitvar(airtype)
ignorehitpause = 1

[State +1, gethitvar(fall)]
type = VarSet
trigger1 = 1
var(36) = gethitvar(fall)
ignorehitpause = 1

[State +1, gethitvar(guarded)]
type = VarSet
trigger1 = 1
var(37) = gethitvar(guarded)
ignorehitpause = 1

[State +1, gethitvar(isbound)]
type = VarSet
trigger1 = 1
var(38) = gethitvar(isbound)
ignorehitpause = 1

[State +1, numhelper]
type = VarSet
trigger1 = 1
var(39) = numhelper
ignorehitpause = 1

[State +1, numhelper(7)]
type = VarSet
trigger1 = 1
var(40) = numhelper(7)
ignorehitpause = 1

[State +1, (helper(7), id)]
type = VarSet
trigger1 = 1
var(45) = (helper(7), id)
ignorehitpause = 1

[State +1, projcontacttime(3)]
type = VarSet
trigger1 = 1
var(46) = projcontacttime(3)
ignorehitpause = 1

[State +1, const(size.height)]
type = VarSet
trigger1 = 1
var(47) = const(size.height)
ignorehitpause = 1

[State +1, const(size.ground.front)]
type = VarSet
trigger1 = 1
var(48) = const(size.ground.front)
ignorehitpause = 1

[State +1, const(size.ground.back)]
type = VarSet
trigger1 = 1
var(49) = const(size.ground.back)
ignorehitpause = 1

[State +1, const(size.air.front)]
type = VarSet
trigger1 = 1
var(50) = const(size.air.front)
ignorehitpause = 1

[State +1, const(size.air.back)]
type = VarSet
trigger1 = 1
var(51) = const(size.air.back)
ignorehitpause = 1

[State +1, (enemynear, id)]
type = VarSet
trigger1 = 1
var(52) = (enemynear, id)
ignorehitpause = 1

[State +1, (enemynear, numtarget)]
type = VarSet
trigger1 = 1
var(53) = (enemynear, numtarget)
ignorehitpause = 1

[State +1, p2bodydist x]
type = VarSet
trigger1 = 1
var(54) = p2bodydist x
ignorehitpause = 1

[State +1, gethitvar(xvel)]
type = VarSet
trigger1 = 1
fvar(10) = gethitvar(xvel)
ignorehitpause = 1

[State +1, gethitvar(yvel)]
type = VarSet
trigger1 = 1
fvar(11) = gethitvar(yvel)
ignorehitpause = 1

[State +1, p2dist x]
type = VarSet
trigger1 = 1
fvar(12) = p2dist x
ignorehitpause = 1

[State +1, vel x]
type = VarSet
trigger1 = 1
fvar(13) = vel x
ignorehitpause = 1

[State +1, gethitvar(fall.yvel)]
type = VarSet
trigger1 = 1
fvar(14) = gethitvar(fall.yvel)
ignorehitpause = 1

[State +1, gethitvar(yaccel)]
type = VarSet
trigger1 = 1
fvar(15) = gethitvar(yaccel)
ignorehitpause = 1

[State +1, the ticks a helper is there]
type = VarAdd
trigger1 = ishelper
var(9) = 1
ignorehitpause = 1

[State +1, the one that is his target ends]
type = DestroySelf
trigger1 = ishelper && roundno = 1
trigger1 = root, var(1) = 0 && gametime = 1144
ignorehitpause = 1

[State +1, none outlasts its case]
type = DestroySelf
trigger1 = ishelper && roundno = 1
trigger1 = root, var(1) = 0
trigger1 = gametime = 254 || gametime = 324 || gametime = 424 || gametime = 514 || gametime = 594 || gametime = 684 || gametime = 744 || gametime = 804
ignorehitpause = 1

[State +1, none outlasts its case]
type = DestroySelf
trigger1 = ishelper && roundno = 1
trigger1 = root, var(1) = 0
trigger1 = gametime = 864 || gametime = 924 || gametime = 994 || gametime = 1064 || gametime = 1164 || gametime = 1314 || gametime = 1444 || gametime = 1504
ignorehitpause = 1

[State +1, none outlasts its case]
type = DestroySelf
trigger1 = ishelper && roundno = 1
trigger1 = root, var(1) = 0
trigger1 = gametime = 1574 || gametime = 1664 || gametime = 1734 || gametime = 1794 || gametime = 1854 || gametime = 1914 || gametime = 1964 || gametime = 2014
ignorehitpause = 1

[State +1, none outlasts its case]
type = DestroySelf
trigger1 = ishelper && roundno = 1
trigger1 = root, var(1) = 0
trigger1 = gametime = 2114 || gametime = 2214 || gametime = 2284 || gametime = 2334 || gametime = 2434 || gametime = 2534 || gametime = 2614 || gametime = 2684
ignorehitpause = 1

; a win pose, for run k
[Statedef 180]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0

[Statedef -3]

[State -3, counted]
type = VarAdd
trigger1 = 1
var(6) = 1

[Statedef -2]

[State -2, counted]
type = VarAdd
trigger1 = 1
var(5) = 1

[State -2, no bars]
type = AssertSpecial
trigger1 = 1
flag = nobardisplay

[State -2, a HitFallSet of his own, cases AC and AD]
type = HitFallSet
trigger1 = !ishelper && teamside = 2 && var(1) = 0 && roundno = 1 && gametime = 2374
value = 1
yvel = const240p(-3)

[State -2, a HitFallSet of his own, cases AC and AD]
type = HitFallSet
trigger1 = !ishelper && teamside = 2 && var(1) = 0 && roundno = 1 && gametime = 2474
value = 1
yvel = const240p(-3)

[State -2, run k]
type = VarSet
trigger1 = gametime < 20 && command = "a"
var(1) = 1

[State -2, run g]
type = VarSet
trigger1 = gametime < 20 && command = "b"
var(1) = 2

[State -2, one made in the state of another, by his own state -2]
type = Helper
trigger1 = stateno = 821 && time = 16
id = 10
stateno = 1609
pos = 30, -10
size.height = 40
size.ground.front = 9
size.ground.back = 8

[State -2, before a case]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1
trigger1 = gametime = 196 || gametime = 256 || gametime = 326 || gametime = 426 || gametime = 516 || gametime = 596 || gametime = 686 || gametime = 746
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, before a case]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1
trigger1 = gametime = 806 || gametime = 866 || gametime = 926 || gametime = 996 || gametime = 1066 || gametime = 1166 || gametime = 1316 || gametime = 1446
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, before a case]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1
trigger1 = gametime = 1506 || gametime = 1576 || gametime = 1666 || gametime = 1736 || gametime = 1796 || gametime = 1856 || gametime = 1916 || gametime = 1966
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, before a case]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1
trigger1 = gametime = 2016 || gametime = 2116 || gametime = 2216 || gametime = 2286 || gametime = 2336 || gametime = 2436 || gametime = 2536 || gametime = 2616
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, case A]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 204
value = ifelse(teamside = 1, 400, 500)

[State -2, case B]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 264
value = ifelse(teamside = 1, 401, 501)

[State -2, case C]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 334
value = ifelse(teamside = 1, 402, 502)

[State -2, case D]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 434
value = ifelse(teamside = 1, 403, 503)

[State -2, case E]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 524
value = ifelse(teamside = 1, 404, 504)

[State -2, case F]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 604
value = ifelse(teamside = 1, 405, 505)

[State -2, case G]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 694
value = ifelse(teamside = 1, 406, 506)

[State -2, case H]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 754
value = ifelse(teamside = 1, 407, 507)

[State -2, case I]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 814
value = ifelse(teamside = 1, 408, 508)

[State -2, case J]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 874
value = ifelse(teamside = 1, 409, 509)

[State -2, case K]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 934
value = ifelse(teamside = 1, 410, 510)

[State -2, case L]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1004
value = ifelse(teamside = 1, 411, 511)

[State -2, case M]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1074
value = ifelse(teamside = 1, 412, 512)

[State -2, case N]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1174
value = ifelse(teamside = 1, 413, 513)

[State -2, case O]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1324
value = ifelse(teamside = 1, 414, 514)

[State -2, case P]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1454
value = ifelse(teamside = 1, 415, 515)

[State -2, case Q]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1514
value = ifelse(teamside = 1, 416, 516)

[State -2, case R]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1584
value = ifelse(teamside = 1, 417, 517)

[State -2, case S]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1674
value = ifelse(teamside = 1, 418, 518)

[State -2, case T]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1744
value = ifelse(teamside = 1, 419, 519)

[State -2, case U]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1804
value = ifelse(teamside = 1, 420, 520)

[State -2, case V]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1864
value = ifelse(teamside = 1, 421, 521)

[State -2, case W]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1924
value = ifelse(teamside = 1, 422, 522)

[State -2, case X]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1974
value = ifelse(teamside = 1, 423, 523)

[State -2, case Y]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 2024
value = ifelse(teamside = 1, 424, 524)

[State -2, case Z]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 2124
value = ifelse(teamside = 1, 425, 525)

[State -2, case AA]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 2224
value = ifelse(teamside = 1, 426, 526)

[State -2, case AB]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 2294
value = ifelse(teamside = 1, 427, 527)

[State -2, case AC]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 2344
value = ifelse(teamside = 1, 428, 528)

[State -2, case AD]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 2444
value = ifelse(teamside = 1, 429, 529)

[State -2, case AE]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 2544
value = ifelse(teamside = 1, 430, 530)

[State -2, case AF]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 2624
value = ifelse(teamside = 1, 431, 531)

[State -2, run k, the KO]
type = ChangeState
trigger1 = !ishelper && var(1) = 1 && roundno = 1 && gametime = 204
value = ifelse(teamside = 1, 440, 540)
ctrl = 0

[State -2, run g, 1]
type = ChangeState
trigger1 = !ishelper && var(1) = 2 && roundno = 1 && gametime = 204
value = ifelse(teamside = 1, 441, 541)

[State -2, run g, 2]
type = ChangeState
trigger1 = !ishelper && var(1) = 2 && roundno = 1 && gametime = 274
value = ifelse(teamside = 1, 442, 542)

[State -2, run g, 3]
type = ChangeState
trigger1 = !ishelper && var(1) = 2 && roundno = 1 && gametime = 344
value = ifelse(teamside = 1, 443, 543)
