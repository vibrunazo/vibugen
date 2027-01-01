; Probe 84 (oracle/probes/p84-helper-shots.md): the states vghshota and vghshotb share, each with its own copy, so that a trace's state owner
; says whose runs. Whoever is player 1 makes the helpers that fire, or that hit their own side (400 and on, one state a case); player 2 is
; hit, or stands by (500 and on). Helpers run 1600 and on, a player's further states 1640 and on. Lengths are given in the units of a 320
; screen, with const240p. State +1 keeps, for everyone who runs it, what the triggers say.

; player 1 between two cases: his life, his power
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

; player 2 between two cases: his life, his power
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

; A: fired by a helper with an attack of its own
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
pos = const240p(20), 0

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
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1600, its attack]
type = AttackMulSet
trigger1 = time = 0
value = 2

[State 1600, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 1000
offset = const240p(18), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10

[State 1600, gone]
type = DestroySelf
trigger1 = time >= 60

; B: from behind, by one that looks the other way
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

[State 401, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1601
pos = const240p(160), 0
facing = -1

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
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1601, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 1000
offset = const240p(18), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10

[State 1601, gone]
type = DestroySelf
trigger1 = time >= 50

; C: the six places one can be fired from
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

[State 402, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1602
pos = const240p(10), 0
facing = -1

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
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1602, from p1]
type = Projectile
trigger1 = time = 2
projid = 1
projanim = 0
offset = const240p(10), const240p(-70)
velocity = const240p(1), 0
postype = p1
projremovetime = 6

[State 1602, from p2]
type = Projectile
trigger1 = time = 2
projid = 2
projanim = 0
offset = const240p(10), const240p(-70)
velocity = const240p(1), 0
postype = p2
projremovetime = 6

[State 1602, from front]
type = Projectile
trigger1 = time = 2
projid = 3
projanim = 0
offset = const240p(10), const240p(-70)
velocity = const240p(1), 0
postype = front
projremovetime = 6

[State 1602, from back]
type = Projectile
trigger1 = time = 2
projid = 4
projanim = 0
offset = const240p(10), const240p(-70)
velocity = const240p(1), 0
postype = back
projremovetime = 6

[State 1602, from left]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 0
offset = const240p(10), const240p(-70)
velocity = const240p(1), 0
postype = left
projremovetime = 6

[State 1602, from right]
type = Projectile
trigger1 = time = 2
projid = 6
projanim = 0
offset = const240p(10), const240p(-70)
velocity = const240p(1), 0
postype = right
projremovetime = 6

[State 1602, gone]
type = DestroySelf
trigger1 = time >= 30

; D: it ends while its projectile flies, which puts him into a state of its player's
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
stateno = 1603
pos = const240p(20), 0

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

[Statedef 1603]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1603, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 1000
offset = const240p(18), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10
p2stateno = 820

[State 1603, gone]
type = DestroySelf
trigger1 = time >= 4

; whoever is held: in its player's states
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

; E: its player lies as it meets him, and gets up
[Statedef 404]
type = L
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
stateno = 1604
pos = const240p(100), 0

[State 404, up]
type = ChangeState
trigger1 = time = 14
value = 1640

; he stands
[Statedef 1640]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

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

[Statedef 1604]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1604, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 1000
offset = const240p(0), const240p(-30)
velocity = const240p(2), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10

[State 1604, gone]
type = DestroySelf
trigger1 = time >= 50

; F: one that hits both sides: whoever fired it, not its player, and the other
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

[State 405, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1605
pos = const240p(-60), 0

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

[Statedef 1605]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1605, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 1000
offset = const240p(0), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10
affectteam = B
projhits = 3
projmisstime = 6

; G: one that hits its own side alone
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

[State 406, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1606
pos = const240p(20), 0

[State 406, one that stands by]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1613
pos = const240p(160), 0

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

[Statedef 1606]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1606, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 1000
offset = const240p(18), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10
affectteam = F

[State 1606, gone]
type = DestroySelf
trigger1 = time >= 60

; one that stands by
[Statedef 1613]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

; H: a blow of his that hits both sides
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

[State 407, one that stands by]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1613
pos = const240p(60), 0

[State 407, a blow]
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
affectteam = B

[State 407, his picture]
type = ChangeAnim
trigger1 = time = 2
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

; I: a blow of a helper on its own player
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

[State 408, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1607
pos = const240p(-25), 0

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

[Statedef 1607]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1607, a blow]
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
affectteam = F

[State 1607, gone]
type = DestroySelf
trigger1 = time >= 40

; J: the same, and he guards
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

[State 409, he may]
type = CtrlSet
trigger1 = time = 0
value = 1

[State 409, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1607
pos = const240p(25), 0
facing = -1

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

; K: a blow of a helper on its own player and the other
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
x = const240p(20) - camerapos x
y = 0

[State 410, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1608
pos = const240p(-15), 0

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

[Statedef 1608]
type = S
movetype = A
physics = N
anim = 212
velset = 0, 0

[State 1608, a blow]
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
affectteam = B

[State 1608, gone]
type = DestroySelf
trigger1 = time >= 40

; L: a blow of his on a helper of his that reverses the other side's
[Statedef 411]
type = S
movetype = A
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
stateno = 1609
pos = const240p(60), 0

[State 411, a blow]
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
affectteam = F

[State 411, his picture]
type = ChangeAnim
trigger1 = time = 2
value = 201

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

[Statedef 1609]
type = S
movetype = A
physics = N
anim = 212
velset = 0, 0

[State 1609, it]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 45
pausetime = 8, 12
sparkno = -1
ground.type = high
getpower = 30
givepower = 10

; M: his and his helper's at one place on one tick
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

[State 412, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1610
pos = const240p(40), 0

[State 412, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 1000
offset = const240p(58), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10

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

[Statedef 1610]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1610, a projectile]
type = Projectile
trigger1 = time = 2
projid = 6
projanim = 1000
offset = const240p(18), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10

[State 1610, gone]
type = DestroySelf
trigger1 = time >= 50

; N: fired by a helper of a helper's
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
stateno = 1611
pos = const240p(20), 0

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

[Statedef 1611]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1611, its own]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1615
pos = 0, 0

[State 1611, gone]
type = DestroySelf
trigger1 = time >= 50

[Statedef 1615]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1615, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 1000
offset = const240p(18), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10

[State 1615, gone]
type = DestroySelf
trigger1 = time >= 50

; O: a helper holds its own player, in a state of his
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
stateno = 1612
pos = const240p(-25), 0

[Statedef 514]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 514, its place]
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
affectteam = F
p2stateno = 820

[State 1612, he is held]
type = TargetBind
trigger1 = time = 4
time = 8
pos = const240p(20), const240p(-20)

[State 1612, gone]
type = DestroySelf
trigger1 = time >= 40

; P: it meets one a helper of the other's has fired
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
stateno = 1617
pos = const240p(20), 0

[Statedef 515]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 515, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[State 515, his]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1616
pos = const240p(20), 0

[Statedef 1616]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1616, a projectile]
type = Projectile
trigger1 = time = 2
projid = 6
projanim = 1000
offset = const240p(16), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10

[State 1616, gone]
type = DestroySelf
trigger1 = time >= 50

[Statedef 1617]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1617, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 1000
offset = const240p(18), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10

[State 1617, gone]
type = DestroySelf
trigger1 = time >= 50

; Q: juggling without the count
[Statedef 416]
type = S
movetype = A
physics = N
anim = 211
juggle = 10
ctrl = 0
velset = 0, 0

[State 416, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 416, one that throws up]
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
ground.velocity = 0, const240p(-6)
air.velocity = 0, const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1

[State 416, the next]
type = ChangeState
trigger1 = time = 8
value = 1641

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

; more than there is left, and not counted
[Statedef 1641]
type = S
movetype = A
physics = N
anim = 211
juggle = 10
ctrl = 0
velset = 0, 0

[State 1641, no count]
type = AssertSpecial
trigger1 = 1
flag = nojugglecheck

[State 1641, one that throws up]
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
ground.velocity = 0, const240p(-6)
air.velocity = 0, const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1

[State 1641, the next]
type = ChangeState
trigger1 = time = 8
value = 1642

; all there is left
[Statedef 1642]
type = S
movetype = A
physics = N
anim = 211
juggle = 5
ctrl = 0
velset = 0, 0

[State 1642, one that throws up]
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
ground.velocity = 0, const240p(-6)
air.velocity = 0, const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1

[State 1642, the next]
type = ChangeState
trigger1 = time = 8
value = 1643

; nothing is left
[Statedef 1643]
type = S
movetype = A
physics = N
anim = 211
juggle = 1
ctrl = 0
velset = 0, 0

[State 1643, one that throws up]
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
ground.velocity = 0, const240p(-6)
air.velocity = 0, const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1

; R: juggling with projectiles, without the count: by its own word, and by its player's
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
stateno = 1614
pos = const240p(60), 0

[State 417, no count]
type = AssertSpecial
trigger1 = time = [24, 40]
flag = nojugglecheck

[Statedef 517]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 517, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1614]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1614, no count]
type = AssertSpecial
trigger1 = time < 24
flag = nojugglecheck

[State 1614, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 211
offset = const240p(40), const240p(0)
velocity = const240p(0), 0
attr = S, NP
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
ground.velocity = 0, const240p(-6)
air.velocity = 0, const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1
projremovetime = 3
air.juggle = 10

[State 1614, a projectile]
type = Projectile
trigger1 = time = 16
projid = 5
projanim = 211
offset = const240p(40), const240p(0)
velocity = const240p(0), 0
attr = S, NP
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
ground.velocity = 0, const240p(-6)
air.velocity = 0, const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1
projremovetime = 3
air.juggle = 10

[State 1614, a projectile]
type = Projectile
trigger1 = time = 26
projid = 5
projanim = 211
offset = const240p(40), const240p(0)
velocity = const240p(0), 0
attr = S, NP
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
ground.velocity = 0, const240p(-6)
air.velocity = 0, const240p(-4)
getpower = 40, 20
givepower = 25, 10
fall = 1
air.fall = 1
projremovetime = 3
air.juggle = 10

[State 1614, gone]
type = DestroySelf
trigger1 = time >= 70

; S: he falls, lies and gets up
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

[State 418, one that throws up]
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

[State 418, his picture]
type = ChangeAnim
trigger1 = time = 2
value = 201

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

; T: his and his helper's at one place on one tick, of a blow's attack type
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
stateno = 1618
pos = const240p(40), 0

[State 419, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 1000
offset = const240p(58), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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

[Statedef 1618]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1618, a projectile]
type = Projectile
trigger1 = time = 2
projid = 6
projanim = 1000
offset = const240p(18), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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

[State 1618, gone]
type = DestroySelf
trigger1 = time >= 50

; U: after one of his helper's, a blow that may not follow it, and one that may
[Statedef 420]
type = S
movetype = A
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
stateno = 1619
pos = const240p(20), 0

[State 420, one that may not follow a blow of id 4]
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
ground.hittime = 12
ground.velocity = const240p(-3)
air.velocity = const240p(-2), const240p(-3)
getpower = 40, 20
givepower = 25, 10
nochainid = 4

[State 420, one that may]
type = HitDef
trigger1 = time = 24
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
nochainid = 3

[State 420, his picture]
type = ChangeAnim
trigger1 = time = 14
value = 201

[Statedef 520]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 520, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1619]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1619, a projectile]
type = Projectile
trigger1 = time = 2
projid = 5
projanim = 1000
offset = const240p(18), const240p(-30)
velocity = const240p(8), 0
projremovetime = 60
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
getpower = 40, 20
givepower = 25, 10
id = 4

[State 1619, gone]
type = DestroySelf
trigger1 = time >= 50

; V: one ends, and is asked after on that same tick by one whose turn comes later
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

[State 421, the one that ends]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1620
pos = const240p(20), 0

[State 421, the one that asks]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1621
pos = const240p(30), 0

[Statedef 521]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 521, its place]
type = PosSet
trigger1 = time = 0
x = const240p(60) - camerapos x
y = 0

[Statedef 1620]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1620, gone]
type = DestroySelf
trigger1 = time >= 4

[Statedef 1621]
type = S
movetype = I
physics = N
anim = 210
velset = 0, 0

[State 1621, whom it asks after]
type = VarSet
trigger1 = time = 1
var(5) = root, var(5)

[State 1621, gone]
type = DestroySelf
trigger1 = time >= 20

; W: two of his helpers, each with a blow for its own side, on one tick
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

[State 422, the one]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1623
pos = const240p(45), 0

[State 422, the other]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1624
pos = const240p(75), 0
facing = -1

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

[Statedef 1623]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1623, a blow]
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
affectteam = F

[State 1623, gone]
type = DestroySelf
trigger1 = time >= 40

[Statedef 1624]
type = S
movetype = A
physics = N
anim = 210
velset = 0, 0

[State 1624, a blow]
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
affectteam = F

[State 1624, gone]
type = DestroySelf
trigger1 = time >= 40

; run k, player 1: his own helper's blow ends the round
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
pos = const240p(-25), 0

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
affectteam = F

[State 1622, gone]
type = DestroySelf
trigger1 = time >= 60

; run k, player 2: he stands by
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

[State 540, back to standing]
type = ChangeState
trigger1 = time = 60
value = 0
ctrl = 1

; What each reads on every tick, a hit pause of its own included. A redirect that finds nobody gives nothing, which a variable takes as 0

[Statedef +1]

[State +1, whom the first helper was]
type = VarSet
trigger1 = numhelper(7)
var(5) = helper(7), id
ignorehitpause = 1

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

[State +1, hitfall]
type = VarSet
trigger1 = 1
var(18) = hitfall
ignorehitpause = 1

[State +1, inguarddist]
type = VarSet
trigger1 = 1
var(19) = inguarddist
ignorehitpause = 1

[State +1, alive]
type = VarSet
trigger1 = 1
var(20) = alive
ignorehitpause = 1

[State +1, power]
type = VarSet
trigger1 = 1
var(21) = power
ignorehitpause = 1

[State +1, gethitvar(damage)]
type = VarSet
trigger1 = 1
var(22) = gethitvar(damage)
ignorehitpause = 1

[State +1, gethitvar(hitcount)]
type = VarSet
trigger1 = 1
var(23) = gethitvar(hitcount)
ignorehitpause = 1

[State +1, gethitvar(fallcount)]
type = VarSet
trigger1 = 1
var(24) = gethitvar(fallcount)
ignorehitpause = 1

[State +1, gethitvar(hitshaketime)]
type = VarSet
trigger1 = 1
var(25) = gethitvar(hitshaketime)
ignorehitpause = 1

[State +1, gethitvar(hittime)]
type = VarSet
trigger1 = 1
var(26) = gethitvar(hittime)
ignorehitpause = 1

[State +1, gethitvar(ctrltime)]
type = VarSet
trigger1 = 1
var(27) = gethitvar(ctrltime)
ignorehitpause = 1

[State +1, gethitvar(animtype)]
type = VarSet
trigger1 = 1
var(28) = gethitvar(animtype)
ignorehitpause = 1

[State +1, gethitvar(fall)]
type = VarSet
trigger1 = 1
var(29) = gethitvar(fall)
ignorehitpause = 1

[State +1, gethitvar(guarded)]
type = VarSet
trigger1 = 1
var(30) = gethitvar(guarded)
ignorehitpause = 1

[State +1, gethitvar(isbound)]
type = VarSet
trigger1 = 1
var(31) = gethitvar(isbound)
ignorehitpause = 1

[State +1, numhelper]
type = VarSet
trigger1 = 1
var(32) = numhelper
ignorehitpause = 1

[State +1, numhelper(7)]
type = VarSet
trigger1 = 1
var(33) = numhelper(7)
ignorehitpause = 1

[State +1, numproj]
type = VarSet
trigger1 = 1
var(34) = numproj
ignorehitpause = 1

[State +1, numprojid(5)]
type = VarSet
trigger1 = 1
var(35) = numprojid(5)
ignorehitpause = 1

[State +1, projhittime(5)]
type = VarSet
trigger1 = 1
var(36) = projhittime(5)
ignorehitpause = 1

[State +1, projguardedtime(5)]
type = VarSet
trigger1 = 1
var(37) = projguardedtime(5)
ignorehitpause = 1

[State +1, projcontacttime(5)]
type = VarSet
trigger1 = 1
var(38) = projcontacttime(5)
ignorehitpause = 1

[State +1, projcanceltime(5)]
type = VarSet
trigger1 = 1
var(39) = projcanceltime(5)
ignorehitpause = 1

[State +1, projcontacttime(0)]
type = VarSet
trigger1 = 1
var(40) = projcontacttime(0)
ignorehitpause = 1

[State +1, gethitvar(recovertime)]
type = VarSet
trigger1 = 1
var(41) = gethitvar(recovertime)
ignorehitpause = 1

[State +1, playeridexist(var(5))]
type = VarSet
trigger1 = 1
var(42) = playeridexist(var(5))
ignorehitpause = 1

[State +1, playeridexist(57)]
type = VarSet
trigger1 = 1
var(43) = playeridexist(57)
ignorehitpause = 1

[State +1, playeridexist(-1)]
type = VarSet
trigger1 = 1
var(44) = playeridexist(-1)
ignorehitpause = 1

[State +1, ishometeam]
type = VarSet
trigger1 = 1
var(45) = ishometeam
ignorehitpause = 1

[State +1, (enemynear, id)]
type = VarSet
trigger1 = 1
var(46) = (enemynear, id)
ignorehitpause = 1

[State +1, p2stateno]
type = VarSet
trigger1 = 1
var(47) = p2stateno
ignorehitpause = 1

[State +1, (enemynear, ishometeam)]
type = VarSet
trigger1 = 1
var(48) = (enemynear, ishometeam)
ignorehitpause = 1

[State +1, (enemynear, gethitvar(recovertime))]
type = VarSet
trigger1 = 1
var(49) = (enemynear, gethitvar(recovertime))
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

[State +1, hitvel x]
type = VarSet
trigger1 = 1
fvar(12) = hitvel x
ignorehitpause = 1

[State +1, hitvel y]
type = VarSet
trigger1 = 1
fvar(13) = hitvel y
ignorehitpause = 1

[State +1, (enemynear, hitvel x)]
type = VarSet
trigger1 = 1
fvar(14) = (enemynear, hitvel x)
ignorehitpause = 1

[State +1, vel x]
type = VarSet
trigger1 = 1
fvar(15) = vel x
ignorehitpause = 1

[State +1, p2dist x]
type = VarSet
trigger1 = 1
fvar(16) = p2dist x
ignorehitpause = 1

[State +1, none outlasts its case]
type = DestroySelf
trigger1 = ishelper && roundno = 1
trigger1 = root, var(1) = 0
trigger1 = gametime = 264 || gametime = 324 || gametime = 364 || gametime = 454 || gametime = 514 || gametime = 614 || gametime = 684 || gametime = 754
ignorehitpause = 1

[State +1, none outlasts its case]
type = DestroySelf
trigger1 = ishelper && roundno = 1
trigger1 = root, var(1) = 0
trigger1 = gametime = 814 || gametime = 884 || gametime = 944 || gametime = 1004 || gametime = 1064 || gametime = 1124 || gametime = 1214 || gametime = 1274
ignorehitpause = 1

[State +1, none outlasts its case]
type = DestroySelf
trigger1 = ishelper && roundno = 1
trigger1 = root, var(1) = 0
trigger1 = gametime = 1384 || gametime = 1464 || gametime = 1594 || gametime = 1654 || gametime = 1714 || gametime = 1754 || gametime = 1814
ignorehitpause = 1

; a win pose, for run k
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
trigger1 = !ishelper && var(1) = 0 && roundno = 1
trigger1 = gametime = 196 || gametime = 266 || gametime = 326 || gametime = 366 || gametime = 456 || gametime = 516 || gametime = 616 || gametime = 686
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, before a case]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1
trigger1 = gametime = 756 || gametime = 816 || gametime = 886 || gametime = 946 || gametime = 1006 || gametime = 1066 || gametime = 1126 || gametime = 1216
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, before a case]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1
trigger1 = gametime = 1276 || gametime = 1386 || gametime = 1466 || gametime = 1596 || gametime = 1656 || gametime = 1716 || gametime = 1756
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, case A]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 204
value = ifelse(teamside = 1, 400, 500)

[State -2, case B]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 274
value = ifelse(teamside = 1, 401, 501)

[State -2, case C]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 334
value = ifelse(teamside = 1, 402, 502)

[State -2, case D]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 374
value = ifelse(teamside = 1, 403, 503)

[State -2, case E]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 464
value = ifelse(teamside = 1, 404, 504)

[State -2, case F]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 524
value = ifelse(teamside = 1, 405, 505)

[State -2, case G]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 624
value = ifelse(teamside = 1, 406, 506)

[State -2, case H]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 694
value = ifelse(teamside = 1, 407, 507)

[State -2, case I]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 764
value = ifelse(teamside = 1, 408, 508)

[State -2, case J]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 824
value = ifelse(teamside = 1, 409, 509)

[State -2, case K]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 894
value = ifelse(teamside = 1, 410, 510)

[State -2, case L]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 954
value = ifelse(teamside = 1, 411, 511)

[State -2, case M]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1014
value = ifelse(teamside = 1, 412, 512)

[State -2, case N]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1074
value = ifelse(teamside = 1, 413, 513)

[State -2, case O]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1134
value = ifelse(teamside = 1, 414, 514)

[State -2, case P]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1224
value = ifelse(teamside = 1, 415, 515)

[State -2, case Q]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1284
value = ifelse(teamside = 1, 416, 516)

[State -2, case R]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1394
value = ifelse(teamside = 1, 417, 517)

[State -2, case S]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1474
value = ifelse(teamside = 1, 418, 518)

[State -2, case T]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1604
value = ifelse(teamside = 1, 419, 519)

[State -2, case U]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1664
value = ifelse(teamside = 1, 420, 520)

[State -2, case V]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1724
value = ifelse(teamside = 1, 421, 521)

[State -2, case W]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1 && gametime = 1764
value = ifelse(teamside = 1, 422, 522)

[State -2, run k, the KO]
type = ChangeState
trigger1 = !ishelper && var(1) = 1 && roundno = 1 && gametime = 204
value = ifelse(teamside = 1, 440, 540)
ctrl = 0
