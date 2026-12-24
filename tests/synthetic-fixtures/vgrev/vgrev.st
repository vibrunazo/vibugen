; Probe 71 (oracle/probes/p71-reversaldef.md): the states vgreva and vgrevb share, each with its own copy, so that a trace's
; state owner says whose runs. Whoever is player 1 strikes (400 and on, one state a case) and whoever is player 2 reverses it (500
; and on). 570 to 575 are where a reverser goes, or where a slot leads; 1100 is a p2stateno.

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

; A: player 2 strikes, first with a blow of no type, then with nochainid = 0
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
x = const240p(-40) - camerapos x
y = 0

; A
[Statedef 500]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 500, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 500, a blow of no type]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
ground.type = none
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
air.type = none

[State 500, a blow with nochainid]
type = HitDef
trigger1 = time = 12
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
nochainid = 0

; B: a blow of priority 7 is reversed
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
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
priority = 7, Hit

; B
[Statedef 501]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 501, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 501, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 570

; C: A again, after a reversal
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
x = const240p(-40) - camerapos x
y = 0

; C
[Statedef 502]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 502, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 502, a blow of no type]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 100, 40
animtype = light
hitflag = MAFD
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
ground.type = none
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
air.type = none

[State 502, a blow with nochainid]
type = HitDef
trigger1 = time = 12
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
nochainid = 0

; D: reversal.attr has another type of attack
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
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; D
[Statedef 503]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 503, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 503, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = S, SA, HA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; E: reversal.attr has another state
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
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; E
[Statedef 504]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 504, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 504, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = C, NA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; F: a blow that calls itself crouching, by one who stands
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
trigger1 = time = 4
attr = C, NA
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; F
[Statedef 505]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 505, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 505, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = C, NA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 570

; G: the reverser has no Clsn1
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; G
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
x = const240p(20) - camerapos x
y = 0

[State 506, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 570

; H: the striker has no Clsn1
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
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; H
[Statedef 507]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 507, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 507, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 570

; I: the striker has no HitDef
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

[State 408, no blow]
type = Null
trigger1 = 0

; I
[Statedef 508]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 508, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 508, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 570

; J: with p2stateno, and a fall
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
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; J
[Statedef 509]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 509, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 509, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 570
p2stateno = 1100
fall = 1

; K: one ReversalDef, two blows, pauses of 0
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

[State 410, the second blow]
type = HitDef
trigger1 = time = 16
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

[State 410, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; K
[Statedef 510]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 510, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 510, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 0, 0
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; L: a ReversalDef on every tick, two blows, pauses of 0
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

[State 411, the second blow]
type = HitDef
trigger1 = time = 16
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

[State 411, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; L
[Statedef 511]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 511, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 511, the reversal]
type = ReversalDef
trigger1 = 1
reversal.attr = SCA, AA
damage = 100
pausetime = 0, 0
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; M: a ReversalDef ended by an empty one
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
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; M
[Statedef 512]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 512, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 512, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

[State 512, the empty one]
type = ReversalDef
trigger1 = time = 3
reversal.attr =

; N: the reverser strikes back in its own pause of 4
[Statedef 413]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 413, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 413, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; N
[Statedef 513]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 513, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 513, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 4, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 571

; O: the reverser strikes back, pauses of 0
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

[State 414, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; O
[Statedef 514]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 514, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 514, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 0, 0
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 571

; P: a ReversalDef with the attr of a throw; a blow on every tick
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

[State 415, a blow on every tick]
type = HitDef
trigger1 = time >= 5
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

[State 415, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; P
[Statedef 515]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 515, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 515, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 4, 0
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
attr = S, NT

; Q: the same without attr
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

[State 416, a blow on every tick]
type = HitDef
trigger1 = time >= 5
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

[State 416, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; Q
[Statedef 516]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 516, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 516, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 4, 0
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; R: a ReversalDef in the state where a slot led the one struck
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
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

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
stateno = 573
time = -1

; S: two ReversalDefs, player 1's with an attr
[Statedef 418]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 418, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 418, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
attr = S, NA

; S
[Statedef 518]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 518, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 518, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; T: two ReversalDefs, both with an attr
[Statedef 419]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 419, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 419, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
attr = S, NA

; T
[Statedef 519]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 519, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 519, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
attr = S, NA

; U: two ReversalDefs, neither with an attr
[Statedef 420]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 420, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 420, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; U
[Statedef 520]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 520, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 520, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; V: the striker is in NotHitBy, and hitflag has the air alone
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

[State 421, nothing hits it]
type = NotHitBy
trigger1 = 1
value = SCA, AA
time = 1

[State 421, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; V
[Statedef 521]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 521, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 521, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 570
hitflag = A

; W: a ReversalDef of ground.type None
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
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; W
[Statedef 522]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 522, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 522, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = none
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; X: the striker has a slot of HitOverride, the ReversalDef an attr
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

[State 423, its slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 574
time = -1

[State 423, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; X
[Statedef 523]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 523, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 523, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
attr = S, NA

; Y: the same with p1stateno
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

[State 424, its slot]
type = HitOverride
trigger1 = time = 0
attr = SCA, AA
stateno = 574
time = -1

[State 424, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; Y
[Statedef 524]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 524, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 524, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
attr = S, NA
p1stateno = 570

; Z: p1facing = -1, p2facing = 1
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
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; Z
[Statedef 525]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 525, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 525, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = 1
palfx.time = 4
palfx.add = 64, 0, 0
p1facing = -1

; AA: the reverser binds the striker for 5 ticks and goes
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
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; AA
[Statedef 526]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 526, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 526, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 0, 0
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 572

; AB: the reverser binds the striker for 20 ticks, who strikes it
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

[State 427, the second blow]
type = HitDef
trigger1 = time = 12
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

[State 427, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; AB
[Statedef 527]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 527, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 527, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 0, 0
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 575

; AC: the striker is of move type I
[Statedef 428]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 428, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-40) - camerapos x
y = 0

[State 428, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; AC
[Statedef 528]
type = S
movetype = I
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 528, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x
y = 0

[State 528, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0
p1stateno = 570

; run k, the first round: the blow that kills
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
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5

; run k, the first round: with next to no life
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

; where a reverser goes
[Statedef 570]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

; where a reverser strikes back, in its own pause too
[Statedef 571]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 571, the blow]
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
ground.velocity = -2
air.velocity = -2, -3
getpower = 30, 20
givepower = 10, 5
ignorehitpause = 1
persistent = 0

; where a reverser binds the other for 5 ticks and goes
[Statedef 572]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 572, the bind]
type = TargetBind
trigger1 = time = 0
time = 5
pos = const240p(45), 0

[State 572, away]
type = VelSet
trigger1 = time = 0
x = const240p(-3)

; where a slot leads: a ReversalDef
[Statedef 573]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 573, the reversal]
type = ReversalDef
trigger1 = time = 0
reversal.attr = SCA, AA
damage = 100
pausetime = 8, 12
numhits = 2
sparkno = -1
ground.type = high
getpower = 30
givepower = 10
p2facing = -1
palfx.time = 4
palfx.add = 64, 0, 0

; where the striker's own slot leads
[Statedef 574]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

; where a reverser binds the other for 20 ticks
[Statedef 575]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 575, the bind]
type = TargetBind
trigger1 = time = 0
time = 20
pos = const240p(45), 0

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
value = ifelse(teamside = 1, 450, 550)

; the win pose
[Statedef 180]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0

; what is read after the states of a tick, in a hit pause too
[Statedef +1]

[State +1, movereversed]
type = VarSet
trigger1 = 1
var(10) = movereversed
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

[State +1, hitdefattr S NA]
type = VarSet
trigger1 = 1
var(16) = hitdefattr = S, NA
ignorehitpause = 1

[State +1, gethitvar(isbound)]
type = VarSet
trigger1 = 1
var(17) = gethitvar(isbound)
ignorehitpause = 1

[State +1, gethitvar(fall)]
type = VarSet
trigger1 = 1
var(18) = gethitvar(fall)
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
trigger1 = gametime >= 204 && gametime < 1364 && (gametime - 204) % 40 = 0
value = ifelse(teamside = 1, 400, 500) + (gametime - 204) / 40

[State -2, run k, between]
type = ChangeState
trigger1 = var(1) = 1 && roundno = 1 && gametime = 196
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, run k, the reversal]
type = ChangeState
trigger1 = var(1) = 1 && roundno = 1 && gametime = 204
value = ifelse(teamside = 1, 401, 501)
ctrl = 0

[State -2, run k, between, once more]
type = ChangeState
trigger1 = var(1) = 1 && roundno = 1 && gametime = 236
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, run k, the last blow]
type = ChangeState
trigger1 = var(1) = 1 && roundno = 1 && gametime = 244
value = ifelse(teamside = 1, 440, 540)
ctrl = 0

[State -2, run k, the ticks of the second round]
type = VarAdd
trigger1 = roundno = 2 && roundstate = 2
var(4) = 1
ignorehitpause = 1

[State -2, run k, A again]
type = ChangeState
trigger1 = roundno = 2 && roundstate = 2 && var(4) = 10
value = ifelse(teamside = 1, 402, 502)
