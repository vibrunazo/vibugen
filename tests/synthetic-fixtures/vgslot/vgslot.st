; Probe 70 (oracle/probes/p70-hitoverride.md): the states vgslota and vgslotb share, each with its own copy, so that a trace's
; state owner says whose runs. Whoever is player 1 strikes (400 and on, one state a case) and whoever is player 2 has the slots
; (500 and on). 560 to 565 are where the slots lead, 470 a p1stateno, 471 where player 1's own slot leads in case N, 1100 a p2stateno.

; player 1 between two cases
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

; player 2 between two cases: its slots emptied, its life full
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

[State 550, to the left again]
type = Turn
trigger1 = time = 0
trigger1 = facing = ifelse(teamside = 1, -1, 1)

[State 550, its life]
type = LifeSet
trigger1 = time = 0
value = const(data.life)

[State 550, slot 0]
type = HitOverride
trigger1 = time = 0
slot = 0
attr =
time = 1

[State 550, slot 1]
type = HitOverride
trigger1 = time = 0
slot = 1
attr =
time = 1

[State 550, slot 2]
type = HitOverride
trigger1 = time = 0
slot = 2
attr =
time = 1

[State 550, slot 3]
type = HitOverride
trigger1 = time = 0
slot = 3
attr =
time = 1

[State 550, slot 4]
type = HitOverride
trigger1 = time = 0
slot = 4
attr =
time = 1

[State 550, slot 5]
type = HitOverride
trigger1 = time = 0
slot = 5
attr =
time = 1

[State 550, slot 6]
type = HitOverride
trigger1 = time = 0
slot = 6
attr =
time = 1

[State 550, slot 7]
type = HitOverride
trigger1 = time = 0
slot = 7
attr =
time = 1

; A: the same blow, no slot
[Statedef 400]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 400, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 400, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; A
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
x = const240p(20) - camerapos x
y = 0

; B: into a state of move type I; slot 9 is slot 0
[Statedef 401]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 401, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 401, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; B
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
x = const240p(20) - camerapos x
y = 0

[State 501, slot 0]
type = HitOverride
trigger1 = time = 0
slot = 9
attr = SCA, AA
stateno = 560
time = -1

[State 501, slot 1]
type = HitOverride
trigger1 = time = 0
slot = 1
attr = SCA, AA
stateno = 561
time = -1

; C: into one of move type H
[Statedef 402]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 402, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 402, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; C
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
x = const240p(20) - camerapos x
y = 0

[State 502, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 561
time = -1

; D: no stateno
[Statedef 403]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 403, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 403, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; D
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
x = const240p(20) - camerapos x
y = 0

[State 503, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
time = -1

; E: a blow that would kill, into I
[Statedef 404]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 404, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 404, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; E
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
x = const240p(20) - camerapos x
y = 0

[State 504, its life]
type = LifeSet
trigger1 = time = 0
value = 50

[State 504, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 560
time = -1

; F: guarded
[Statedef 405]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 405, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 405, the blow]
type = HitDef
trigger1 = time = 10
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; F
[Statedef 505]
type = S
movetype = I
physics = N
anim = 0
ctrl = 1
velset = 0, 0

[State 505, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 505, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 561
time = -1

[State 505, free to guard]
type = ChangeState
trigger1 = time = 1
value = 0
ctrl = 1

; G: guarded, the hit would kill and the guard may not
[Statedef 406]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 406, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 406, the blow]
type = HitDef
trigger1 = time = 10
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
guard.kill = 0

; G
[Statedef 506]
type = S
movetype = I
physics = N
anim = 0
ctrl = 1
velset = 0, 0

[State 506, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 506, its life]
type = LifeSet
trigger1 = time = 0
value = 50

[State 506, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 561
time = -1

[State 506, free to guard]
type = ChangeState
trigger1 = time = 1
value = 0
ctrl = 1

; H: the lowest slot that fits
[Statedef 407]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 407, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 407, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; H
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
x = const240p(20) - camerapos x
y = 0

[State 507, slot 5]
type = HitOverride
trigger1 = time = 0
slot = 5
attr = S, NA
stateno = 562
time = -1

[State 507, slot 0, crouching]
type = HitOverride
trigger1 = time = 0
slot = 0
attr = C, NA
stateno = 560
time = -1

[State 507, slot 1, a special]
type = HitOverride
trigger1 = time = 0
slot = 1
attr = S, SA
stateno = 560
time = -1

[State 507, slot 2]
type = HitOverride
trigger1 = time = 0
slot = 2
attr = S, NA
stateno = 563
time = -1

; I: a blow that calls itself crouching, by one who stands
[Statedef 408]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 408, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 408, the blow]
type = HitDef
trigger1 = time = 4
attr = C, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; I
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
x = const240p(20) - camerapos x
y = 0

[State 508, slot 0, crouching]
type = HitOverride
trigger1 = time = 0
slot = 0
attr = C, NA
stateno = 560
time = -1

[State 508, slot 1, standing]
type = HitOverride
trigger1 = time = 0
slot = 1
attr = S, NA
stateno = 561
time = -1

; J: with p1stateno, against a slot of 10 ticks
[Statedef 409]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 409, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 409, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 470

; J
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
x = const240p(20) - camerapos x
y = 0

[State 509, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 560
time = 10

; K: with p2stateno, against a slot of 10 ticks
[Statedef 410]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 410, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 410, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p2stateno = 1100

; K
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
x = const240p(20) - camerapos x
y = 0

[State 510, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 560
time = 10

; L: a slot of time 0 made on the very tick; slot -3 is slot 0
[Statedef 411]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 411, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 411, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; L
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
x = const240p(20) - camerapos x
y = 0

[State 511, the slot]
type = HitOverride
trigger1 = time = 4
slot = -3
attr = SCA, AA
stateno = 560
time = 0

; M: a slot of time 1 made a tick before
[Statedef 412]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 412, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 412, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; M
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
x = const240p(20) - camerapos x
y = 0

[State 512, the slot]
type = HitOverride
trigger1 = time = 3
attr = SCA, AA
stateno = 560
time = 1

; N: the slot through its own hit pause: struck first, its own slot has it strike back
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
x = const240p(-40) - camerapos x
y = 0

[State 413, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 471
time = -1

; N
[Statedef 513]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 513, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 513, the slot]
type = HitOverride
trigger1 = time = 2
attr = SCA, AA
stateno = 560
time = 2

[State 513, the first blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 10, 0
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = 0
palfx.time = 4
palfx.add = 64, 0, 0

; O: the slot through a pause
[Statedef 414]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 414, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 414, the pause]
type = Pause
trigger1 = time = 2
time = 10
movetime = 10

[State 414, the blow]
type = HitDef
trigger1 = time = 6
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; O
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
x = const240p(20) - camerapos x
y = 0

[State 514, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 560
time = 4

; P: forceair
[Statedef 415]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 415, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 415, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; P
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
x = const240p(20) - camerapos x
y = 0

[State 515, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 564
time = -1
forceair = 1

; Q: forceair, guarded
[Statedef 416]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 416, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 416, the blow]
type = HitDef
trigger1 = time = 10
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; Q
[Statedef 516]
type = S
movetype = I
physics = N
anim = 0
ctrl = 1
velset = 0, 0

[State 516, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 516, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 564
time = -1
forceair = 1

[State 516, free to guard]
type = ChangeState
trigger1 = time = 1
value = 0
ctrl = 1

; R: forceair, a blow of no type on the ground
[Statedef 417]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 417, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 417, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = none
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
air.type = high

; R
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
x = const240p(20) - camerapos x
y = 0

[State 517, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 564
time = -1
forceair = 1

; S: forceair, a blow of no type in the air
[Statedef 418]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 418, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 418, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
air.type = none

; S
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
x = const240p(20) - camerapos x
y = 0

[State 518, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 564
time = -1
forceair = 1

; U: a blow of no type
[Statedef 419]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 419, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 419, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = none
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; U
[Statedef 519]
type = S
movetype = I
physics = N
anim = 0
ctrl = 1
velset = 0, 0

[State 519, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 519, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 565
time = -1

; V: a trip
[Statedef 420]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 420, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 420, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = trip
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; V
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
x = const240p(20) - camerapos x
y = 0

[State 520, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 561
time = -1

; W: lying down
[Statedef 421]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 421, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 421, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; W
[Statedef 521]
type = L
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 521, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 521, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 561
time = -1

; X: crouching
[Statedef 422]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 422, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 422, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; X
[Statedef 522]
type = C
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 522, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 522, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 561
time = -1

; Y: a blow with snap, into I
[Statedef 423]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 423, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 423, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
snap = const240p(90), 0

; Y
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
x = const240p(20) - camerapos x
y = 0

[State 523, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 560
time = -1

; Z: the blow after it, without
[Statedef 424]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 424, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 424, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; Z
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
x = const240p(20) - camerapos x
y = 0

[State 524, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 561
time = -1

; AA: a blow with snap, into H
[Statedef 425]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 425, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 425, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
snap = const240p(90), 0

; AA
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
x = const240p(20) - camerapos x
y = 0

[State 525, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 561
time = -1

; AB: a slot of another attribute
[Statedef 426]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 426, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 426, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; AB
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
x = const240p(20) - camerapos x
y = 0

[State 526, the slot]
type = HitOverride
trigger1 = time = 0
attr = S, HP
stateno = 560
time = -1

; AC: control, into a state that says nothing of it
[Statedef 427]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 427, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 427, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; AC
[Statedef 527]
type = S
movetype = I
physics = N
anim = 0
ctrl = 1
velset = 0, 0

[State 527, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 527, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 565
time = -1

; run k: the blow that kills
[Statedef 440]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 440, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 440, the blow]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; run k, the first round: into H, with next to no life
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
x = const240p(20) - camerapos x
y = 0

[State 540, its life]
type = LifeSet
trigger1 = time = 0
value = 50

[State 540, the slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 561
time = -1

; run k, the second round: nothing said
[Statedef 541]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 541, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

; run k, the second round: a slot of another attribute, and next to no life
[Statedef 542]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 542, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 542, its life]
type = LifeSet
trigger1 = time = 0
value = 50

[State 542, the slot]
type = HitOverride
trigger1 = time = 0
attr = S, HP
stateno = 560
time = -1

; a p1stateno
[Statedef 470]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

; N: struck, player 1 strikes back
[Statedef 471]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 471, the blow]
type = HitDef
trigger1 = time = 3
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 8, 8
guard.pausetime = 6, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; where a slot leads: move type I
[Statedef 560]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

; where a slot leads: move type H
[Statedef 561]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 561, out of life]
type = SelfState
trigger1 = time = 5 && !alive
value = 5150

; where a slot leads: move type H
[Statedef 562]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 562, out of life]
type = SelfState
trigger1 = time = 5 && !alive
value = 5150

; where a slot leads: move type H
[Statedef 563]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 563, out of life]
type = SelfState
trigger1 = time = 5 && !alive
value = 5150

; where a slot leads: the state type it has
[Statedef 564]
type = U
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

; where a slot leads: nothing said of control
[Statedef 565]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

; a p2stateno
[Statedef 1100]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1100, back]
type = SelfState
trigger1 = time = 12
value = 550

; the win pose
[Statedef 180]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0

; what is read after the states of a tick, in a hit pause too
[Statedef +1]

[State +1, gethitvar(damage)]
type = VarSet
trigger1 = 1
var(10) = gethitvar(damage)
ignorehitpause = 1

[State +1, numtarget]
type = VarSet
trigger1 = 1
var(11) = numtarget
ignorehitpause = 1

[State +1, movehit]
type = VarSet
trigger1 = 1
var(12) = movehit
ignorehitpause = 1

[State +1, movecontact]
type = VarSet
trigger1 = 1
var(13) = movecontact
ignorehitpause = 1

[State +1, hitcount]
type = VarSet
trigger1 = 1
var(14) = hitcount
ignorehitpause = 1

[State +1, prevstateno]
type = VarSet
trigger1 = 1
var(15) = prevstateno
ignorehitpause = 1

[State +1, gethitvar(hitcount)]
type = VarSet
trigger1 = 1
var(16) = gethitvar(hitcount)
ignorehitpause = 1

[State +1, gethitvar(hitshaketime)]
type = VarSet
trigger1 = 1
var(17) = gethitvar(hitshaketime)
ignorehitpause = 1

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
trigger1 = gametime >= 196 && (gametime - 196) % 40 = 0
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, a case]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1
trigger1 = gametime >= 204 && gametime < 1324 && (gametime - 204) % 40 = 0
value = ifelse(teamside = 1, 400, 500) + (gametime - 204) / 40

[State -2, run k, before]
type = ChangeState
trigger1 = var(1) = 1 && roundno = 1 && gametime = 196
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, run k]
type = ChangeState
trigger1 = var(1) = 1 && roundno = 1 && gametime = 204
value = ifelse(teamside = 1, 440, 540)

[State -2, run k, the ticks of the second round]
type = VarAdd
trigger1 = roundno = 2 && roundstate = 2
var(4) = 1
ignorehitpause = 1

[State -2, run k, a blow]
type = ChangeState
trigger1 = roundno = 2 && roundstate = 2 && var(4) = 10
value = ifelse(teamside = 1, 440, 541)

[State -2, run k, between]
type = ChangeState
trigger1 = roundno = 2 && roundstate = 2 && var(4) = 50
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, run k, the last blow]
type = ChangeState
trigger1 = roundno = 2 && roundstate = 2 && var(4) = 58
value = ifelse(teamside = 1, 440, 542)
