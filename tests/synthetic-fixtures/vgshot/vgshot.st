; Probe 78 (oracle/probes/p78-projectile.md): the states vgshota and vgshotb share, each with its own copy, so that a trace's state owner
; says whose runs. Whoever is player 1 fires (400 and on, one state a case) and whoever is player 2 is the target (500 and on). 575 is
; where a slot of HitOverride leads; 1100 is a p2stateno. Lengths are given in the units of a 320 screen, with const240p.

; player 1 between two cases: its life full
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

[State 450, its life]
type = LifeSet
trigger1 = time = 0
value = const(data.life)

[State 450, its slot]
type = HitOverride
trigger1 = time = 0
attr =
time = 1

; player 2 between two cases: its life full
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

[State 550, its life]
type = LifeSet
trigger1 = time = 0
value = const(data.life)

[State 550, its slot]
type = HitOverride
trigger1 = time = 0
attr =
time = 1

; A: one that flies and hits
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

[State 400, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(8), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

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

; B: the same, guarded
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

[State 401, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = 0, const240p(-30)
velocity = const240p(8), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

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

[State 501, to stand, and guard while back is held]
type = ChangeState
trigger1 = time = 0
value = 0
ctrl = 1

; C: from behind the one who fires, on a screen that has moved; its box reaches everything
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
x = const240p(100) - camerapos x
y = 0

[State 402, the projectile]
type = Projectile
trigger1 = time = 20
projid = 7
projanim = 1002
offset = 0, 0
attr = S, SP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
postype = back
projremovetime = 12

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
x = const240p(140) - camerapos x
y = 0

; D: the same, facing left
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
x = const240p(100) - camerapos x
y = 0

[State 403, turned round]
type = Turn
trigger1 = time = 0

[State 403, the projectile]
type = Projectile
trigger1 = time = 20
projid = 7
projanim = 1002
offset = 0, 0
attr = S, SP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
postype = back
projremovetime = 12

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
x = const240p(40) - camerapos x
y = 0

[State 503, turned round]
type = Turn
trigger1 = time = 0

; E: one that stays where it is and hits once: p2stateno, kill = 0, getpower = 0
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

[State 404, the projectile]
type = Projectile
trigger1 = time = 4
projid = 7
projanim = 1002
offset = 0, 0
attr = S, NP
damage = 2000
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 0
givepower = 10, 5
projremove = 0
projremovetime = 25
p2stateno = 1100
kill = 0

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

; F: three hits, projmisstime = 5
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

[State 405, the projectile]
type = Projectile
trigger1 = time = 4
projid = 7
projanim = 1002
offset = 0, 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 2, 2
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
projhits = 3
projmisstime = 5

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

; G: two at once, NP: one hits a tick
[Statedef 406]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 406, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 406, the projectile]
type = Projectile
trigger1 = time = 4
projid = 7
projanim = 1002
offset = 0, 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 0, 4
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

[State 406, the other]
type = Projectile
trigger1 = time = 4
projid = 8
projanim = 1002
offset = 0, 0
attr = S, NP
damage = 25
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 0, 4
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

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

; H: two at once, NA: both hit
[Statedef 407]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 407, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 407, the projectile]
type = Projectile
trigger1 = time = 4
projid = 7
projanim = 1002
offset = 0, 0
attr = S, NA
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 0, 4
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

[State 407, the other]
type = Projectile
trigger1 = time = 4
projid = 8
projanim = 1002
offset = 0, 0
attr = S, NA
damage = 25
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 0, 4
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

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

; I: against one of the other player's: two hits against one, of one priority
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

[State 408, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(7), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
projhits = 2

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

[State 508, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(7), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

; J: the same with one hit each, priority 3 against 1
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

[State 409, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(7), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
projpriority = 3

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

[State 509, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(7), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

; K: an attribute of A from one who stands, against NotHitBy = S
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

[State 410, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(8), 0
attr = A, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

[Statedef 510]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 510, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 510, not hit by S]
type = NotHitBy
trigger1 = time = 0
value = S
time = 40

; L: the same against NotHitBy = A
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

[State 411, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(8), 0
attr = A, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

[Statedef 511]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 511, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 511, not hit by A]
type = NotHitBy
trigger1 = time = 0
value = A
time = 45

; M: affectteam = B: its own player is not hit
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

[State 412, the projectile]
type = Projectile
trigger1 = time = 4
projid = 7
projanim = 1002
offset = 0, 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
affectteam = B
projremovetime = 10

[Statedef 512]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 512, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; N: affectteam = F: nobody is hit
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

[State 413, the projectile]
type = Projectile
trigger1 = time = 4
projid = 7
projanim = 1002
offset = 0, 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
affectteam = F
projremovetime = 10

[Statedef 513]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 513, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; O: hitflag = H against one who crouches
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

[State 414, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-20)
velocity = const240p(8), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = H
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

[Statedef 514]
type = C
movetype = I
physics = N
anim = 11
ctrl = 0
velset = 0, 0

[State 514, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; P: two that make fall, air.juggle = 10, on one in the air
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

[State 415, the projectile]
type = Projectile
trigger1 = time = 4
projid = 7
projanim = 1002
offset = 0, 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 0, 4
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
fall = 1
projremovetime = 3
air.juggle = 10

[State 415, the other]
type = Projectile
trigger1 = time = 14
projid = 8
projanim = 1002
offset = 0, 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 0, 4
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
fall = 1
projremovetime = 3
air.juggle = 10

[Statedef 515]
type = A
movetype = I
physics = N
anim = 41
ctrl = 0
velset = 0, 0

[State 515, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = const240p(-40)

; Q: air.juggle = 20 against one who stands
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

[State 416, the projectile]
type = Projectile
trigger1 = time = 4
projid = 7
projanim = 1002
offset = 0, 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 0, 4
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
projremovetime = 3
air.juggle = 20

[Statedef 516]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 516, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; R: on one who lies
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

[State 417, the projectile]
type = Projectile
trigger1 = time = 4
projid = 7
projanim = 1002
offset = 0, 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAFD
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
fall = 1
down.velocity = const240p(-3), const240p(-4)
down.hittime = 15

[Statedef 517]
type = L
movetype = I
physics = N
anim = 5110
ctrl = 0
velset = 0, 0

[State 517, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; S: one each tick, that lives for a tick
[Statedef 418]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 418, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 418, the projectile]
type = Projectile
trigger1 = time = [4, 15]
trigger1 = numprojid(7) < 2
projid = 7
projanim = 1003
offset = 0, 0
attr = S, HP
damage = 4, 1
animtype = light
guardflag = MA
hitflag = MAFD
pausetime = 0, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-2), const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 0
givepower = 10, 5
projremove = 0
projremovetime = 1
projhits = 1
projmisstime = 1
projpriority = 5
fall = 1

[Statedef 518]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 518, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; T: the same, guarded
[Statedef 419]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 419, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 419, the projectile]
type = Projectile
trigger1 = time = [4, 15]
trigger1 = numprojid(7) < 2
projid = 7
projanim = 1003
offset = 0, 0
attr = S, HP
damage = 4, 1
animtype = light
guardflag = MA
hitflag = MAFD
pausetime = 0, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-2), const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 0
givepower = 10, 5
projremove = 0
projremovetime = 1
projhits = 1
projmisstime = 1
projpriority = 5
fall = 1

[Statedef 519]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 519, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 519, to stand, and guard while back is held]
type = ChangeState
trigger1 = time = 0
value = 0
ctrl = 1

; U: its player is hit while it flies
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
x = const240p(-40) - camerapos x
y = 0

[State 420, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(3), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

[Statedef 520]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 520, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 520, a blow]
type = HitDef
trigger1 = time = 1
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = const240p(-2)
air.velocity = const240p(-2), const240p(-3)
getpower = 30, 20
givepower = 10, 5

; V: against a HitDef of a higher priority that reaches nobody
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

[State 421, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(8), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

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
trigger1 = time = 0
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = const240p(-2)
air.velocity = const240p(-2), const240p(-3)
getpower = 30, 20
givepower = 10, 5
priority = 7

; W: in a SuperPause of the other's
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

[State 422, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(8), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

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

[State 522, a super pause]
type = SuperPause
trigger1 = time = 4
time = 10
movetime = 10
anim = -1
darken = 0
poweradd = 0

; X: in a Pause of its own player's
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

[State 423, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(8), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

[State 423, a pause]
type = Pause
trigger1 = time = 4
time = 10
movetime = 10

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

; Y: upwards, past projheightbound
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

[State 424, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = 0, const240p(-20)
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
projheightbound = const240p(-100), const240p(1)

[Statedef 524]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 524, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; Z: downwards, past projheightbound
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

[State 425, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-70)
velocity = 0, const240p(20)
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

[Statedef 525]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 525, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

; AA: projremovetime = -2: as long as its action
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

[State 426, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1004
offset = const240p(30), const240p(-30)
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
projremovetime = -2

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

; AB: on one at the screen's edge: its player is not pushed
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
x = const240p(90) - camerapos x
y = 0

[State 427, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(8), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
ground.cornerpush.veloff = const240p(-6)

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
x = const240p(150) - camerapos x
y = 0

; AC: where each postype puts one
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

[State 428, p1]
type = Projectile
trigger1 = time = 4
projid = 11
projanim = 1005
offset = const240p(10), const240p(-20)
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
postype = p1
projremovetime = 5

[State 428, p2]
type = Projectile
trigger1 = time = 4
projid = 12
projanim = 1005
offset = const240p(10), const240p(-20)
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
postype = p2
projremovetime = 5

[State 428, front]
type = Projectile
trigger1 = time = 4
projid = 13
projanim = 1005
offset = const240p(10), const240p(-20)
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
postype = front
projremovetime = 5

[State 428, back]
type = Projectile
trigger1 = time = 4
projid = 14
projanim = 1005
offset = const240p(10), const240p(-20)
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
postype = back
projremovetime = 5

[State 428, left]
type = Projectile
trigger1 = time = 4
projid = 15
projanim = 1005
offset = const240p(10), const240p(-20)
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
postype = left
projremovetime = 5

[State 428, right]
type = Projectile
trigger1 = time = 4
projid = 16
projanim = 1005
offset = const240p(10), const240p(-20)
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
postype = right
projremovetime = 5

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

; AD: backwards, past projedgebound
[Statedef 429]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 429, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 429, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(-12), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
projedgebound = const240p(20)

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

; AE: on the tick of a blow of its player's
[Statedef 430]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 430, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 430, a blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = const240p(-2)
air.velocity = const240p(-2), const240p(-3)
getpower = 30, 20
givepower = 10, 5

[State 430, the projectile]
type = Projectile
trigger1 = time = 4
projid = 7
projanim = 1002
offset = 0, 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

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
x = const240p(20) - camerapos x
y = 0

; AF: on one with a slot of HitOverride for S, NP; the projectile S, NP, from one who stands, with p2stateno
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

[State 431, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(8), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5
p2stateno = 1100

[Statedef 531]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 531, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 531, a slot]
type = HitOverride
trigger1 = time = 0
attr = S, NP
stateno = 575
time = 40

; AG: the same slot, the projectile A, NP
[Statedef 432]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 432, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 432, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(8), 0
attr = A, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

[Statedef 532]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 532, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 532, a slot]
type = HitOverride
trigger1 = time = 0
attr = S, NP
stateno = 575
time = 40

; where a slot leads
[Statedef 575]
type = S
movetype = I
physics = N
anim = 5000
ctrl = 0
velset = 0, 0

; where case E's sends the one it hits
[Statedef 1100]
type = S
movetype = H
physics = N
anim = 5001
ctrl = 0
velset = 0, 0

[State 1100, its own again]
type = SelfState
trigger1 = time = 15
value = 0
ctrl = 0

; run k: a KO by one, with another still on the way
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

[State 440, the projectile]
type = Projectile
trigger1 = time = 0
projid = 7
projanim = 1000
offset = const240p(30), const240p(-30)
velocity = const240p(8), 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

[State 440, the slow one]
type = Projectile
trigger1 = time = 0
projid = 8
projanim = 1005
offset = const240p(30), const240p(-30)
velocity = 0.25, 0
attr = S, NP
damage = 40, 10
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 6, 8
guard.pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-4)
getpower = 30, 15
givepower = 10, 5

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

[State 540, its life]
type = LifeSet
trigger1 = time = 0
value = 30

; What each reads on every tick, a hit pause included; var(25) asks as Bola does, with the number in parentheses
[Statedef +1]

[State +1, projhittime(7)]
type = VarSet
trigger1 = 1
var(10) = projhittime(7)
ignorehitpause = 1

[State +1, projhittime(8)]
type = VarSet
trigger1 = 1
var(11) = projhittime(8)
ignorehitpause = 1

[State +1, projhittime(0)]
type = VarSet
trigger1 = 1
var(12) = projhittime(0)
ignorehitpause = 1

[State +1, projguardedtime(7)]
type = VarSet
trigger1 = 1
var(13) = projguardedtime(7)
ignorehitpause = 1

[State +1, projguardedtime(8)]
type = VarSet
trigger1 = 1
var(14) = projguardedtime(8)
ignorehitpause = 1

[State +1, projcontacttime(7)]
type = VarSet
trigger1 = 1
var(15) = projcontacttime(7)
ignorehitpause = 1

[State +1, projcontacttime(8)]
type = VarSet
trigger1 = 1
var(16) = projcontacttime(8)
ignorehitpause = 1

[State +1, projcontacttime(0)]
type = VarSet
trigger1 = 1
var(17) = projcontacttime(0)
ignorehitpause = 1

[State +1, projcanceltime(7)]
type = VarSet
trigger1 = 1
var(18) = projcanceltime(7)
ignorehitpause = 1

[State +1, numproj]
type = VarSet
trigger1 = 1
var(19) = numproj
ignorehitpause = 1

[State +1, numprojid(7)]
type = VarSet
trigger1 = 1
var(20) = numprojid(7)
ignorehitpause = 1

[State +1, numprojid(8)]
type = VarSet
trigger1 = 1
var(21) = numprojid(8)
ignorehitpause = 1

[State +1, projhit7 = 1 < 3]
type = VarSet
trigger1 = 1
var(22) = projhit7 = 1, < 3
ignorehitpause = 1

[State +1, projguarded7 = 1 < 3]
type = VarSet
trigger1 = 1
var(23) = projguarded7 = 1, < 3
ignorehitpause = 1

[State +1, projcontact = 1]
type = VarSet
trigger1 = 1
var(24) = projcontact = 1
ignorehitpause = 1

[State +1, projhit(8) = 1 = 1]
type = VarSet
trigger1 = 1
var(25) = projhit(8) = 1, = 1
ignorehitpause = 1

[State +1, enemynear(0) projhittime(7)]
type = VarSet
trigger1 = 1
var(26) = enemynear(0), projhittime(7)
ignorehitpause = 1

[State +1, enemynear(0) projcontacttime(0)]
type = VarSet
trigger1 = 1
var(27) = enemynear(0), projcontacttime(0)
ignorehitpause = 1

[State +1, enemynear(0) numproj]
type = VarSet
trigger1 = 1
var(28) = enemynear(0), numproj
ignorehitpause = 1

[State +1, enemynear(0) projcontact = 1 = 1]
type = VarSet
trigger1 = 1
var(29) = enemynear(0), projcontact = 1, = 1
ignorehitpause = 1

[State +1, movehit]
type = VarSet
trigger1 = 1
var(30) = movehit
ignorehitpause = 1

[State +1, movecontact]
type = VarSet
trigger1 = 1
var(31) = movecontact
ignorehitpause = 1

[State +1, hitcount]
type = VarSet
trigger1 = 1
var(32) = hitcount
ignorehitpause = 1

[State +1, numtarget]
type = VarSet
trigger1 = 1
var(33) = numtarget
ignorehitpause = 1

[State +1, uniqhitcount]
type = VarSet
trigger1 = 1
var(34) = uniqhitcount
ignorehitpause = 1

; the win pose
[Statedef 180]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0

[Statedef -2]

[State -2, no bars]
type = AssertSpecial
trigger1 = 1
flag = nobardisplay

[State -2, run k]
type = VarSet
trigger1 = gametime < 20 && command = "a"
var(1) = 1

[State -2, before a case]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1
trigger1 = gametime >= 196 && (gametime - 196) % 50 = 0
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, a case]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1
trigger1 = gametime >= 204 && gametime < 1854 && (gametime - 204) % 50 = 0
value = ifelse(teamside = 1, 400, 500) + (gametime - 204) / 50

[State -2, run k, the KO]
type = ChangeState
trigger1 = var(1) = 1 && roundno = 1 && gametime = 204
value = ifelse(teamside = 1, 440, 540)
ctrl = 0

[State -2, run k, the ticks of the second round]
type = VarAdd
trigger1 = roundno = 2 && roundstate = 2
var(4) = 1
ignorehitpause = 1

[State -2, run k, A]
type = ChangeState
trigger1 = roundno = 2 && roundstate = 2 && var(4) = 10
value = ifelse(teamside = 1, 400, 500)
