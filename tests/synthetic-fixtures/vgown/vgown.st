; Probe 64 (oracle/probes/p64-thrown.md): the states vgowna and vgownb share, each with its own copy, so that a trace's state
; owner says whose runs.

; a, b: the throw
[Statedef 310]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 310, the attack]
type = HitDef
trigger1 = time = 2
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 4, 6
sparkno = -1
p1stateno = 1010
p2stateno = 1020
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 8
ground.hittime = 12
ground.velocity = -4
air.velocity = -2, -3

[State 310, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; c, d: an ordinary hit
[Statedef 330]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 330, the attack]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 10
hitflag = MAF
pausetime = 4, 6
sparkno = -1
id = 55
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 8
ground.hittime = 12
ground.velocity = -4
air.velocity = -2, -3

[State 330, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; k: the throw that kills
[Statedef 340]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 340, the attack]
type = HitDef
trigger1 = time = 2
attr = S, NT
damage = 2000
hitflag = MAF
pausetime = 4, 6
sparkno = -1
p1stateno = 1010
p2stateno = 1060
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 8
ground.hittime = 12
ground.velocity = -4
air.velocity = -2, -3

[State 340, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; k: the throw into a state that is no get-hit state
[Statedef 350]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 350, the attack]
type = HitDef
trigger1 = time = 2
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 4, 6
sparkno = -1
p1stateno = 1010
p2stateno = 1070
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 8
ground.hittime = 12
ground.velocity = -4
air.velocity = -2, -3

[State 350, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; e: a throw with no pause into a state that is no get-hit state
[Statedef 360]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 360, the attack]
type = HitDef
trigger1 = time = 2
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
p2stateno = 1090
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 8
ground.hittime = 12
ground.velocity = -4
air.velocity = -2, -3

[State 360, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; the thrower: what it reads of its target, and the target let go
[Statedef 1010]
type = S
movetype = I
physics = N
anim = 202
ctrl = 0
velset = 0, 0

[State 1010, the target of the hit]
type = VarSet
trigger1 = numtarget
var(30) = target(77), stateno

[State 1010, a target of another hit]
type = VarSet
trigger1 = numtarget
var(31) = target(55), stateno

[State 1010, a target of the hit 0]
type = VarSet
trigger1 = numtarget
var(35) = target(0), stateno

[State 1010, its command recovery]
type = VarSet
trigger1 = numtarget
var(32) = target, command = "recovery"

[State 1010, its command lp]
type = VarSet
trigger1 = numtarget
var(33) = target, command = "lp"

[State 1010, its P2Dist y]
type = VarSet
trigger1 = numtarget
var(34) = floor((target, p2dist y) * 100)

[State 1010, kept, with no draw]
type = TargetDrop
trigger1 = time = 20
excludeid = 77
keepone = 0

[State 1010, kept, with a draw]
type = TargetDrop
trigger1 = time = 22
excludeid = 77

[State 1010, all let go]
type = TargetDrop
trigger1 = time = 24

[State 1010, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; the thrown character
[Statedef 1020]
type = A
movetype = H
physics = N
ctrl = 0
velset = 0, 0
poweradd = ifelse(p2name = "vgowna", 30, 70)

[State 1020, its power]
type = VarSet
trigger1 = 1
var(20) = power

[State 1020, the command recovery]
type = VarSet
trigger1 = 1
var(21) = command = "recovery"

[State 1020, the command lp]
type = VarSet
trigger1 = 1
var(22) = command = "lp"

[State 1020, P2Dist y]
type = VarSet
trigger1 = 1
var(23) = floor(p2dist y * 100)

[State 1020, P2Name]
type = VarSet
trigger1 = 1
var(24) = (p2name = "vgowna") + 2 * (p2name = "vgownb")

[State 1020, raised]
type = PosSet
trigger1 = time = 4
y = -10.25

[State 1020, its defence]
type = DefenceMulSet
trigger1 = time = 8
value = 2

[State 1020, life taken]
type = LifeAdd
trigger1 = time = 12
value = -100

[State 1020, life given]
type = LifeAdd
trigger1 = time = 14
value = 30

[State 1020, life taken again]
type = LifeAdd
trigger1 = time = 24
value = -40

[State 1020, its defence back]
type = DefenceMulSet
trigger1 = time = 26
value = 1

[State 1020, down]
type = PosSet
trigger1 = time = 29
y = 0

[State 1020, done]
type = SelfState
trigger1 = time = 30
value = 0
ctrl = 1

; k: the thrown character killed by the throw lies defeated in the thrower's own 5150
[Statedef 1060]
type = A
movetype = H
physics = N
ctrl = 0
velset = 0, 0

[State 1060, defeated]
type = ChangeState
trigger1 = time = 20
value = 5150

; k: killed in the thrower's state, and in no get-hit state
[Statedef 1070]
type = S
movetype = I
physics = N
ctrl = 0
velset = 0, 0

[State 1070, life taken]
type = LifeAdd
trigger1 = time = 5
value = -2000

; e: thrown, and at once in no get-hit state
[Statedef 1090]
type = S
movetype = I
physics = N
ctrl = 0
velset = 0, 0

[State 1090, done]
type = SelfState
trigger1 = time = 15
value = 0
ctrl = 1

; the win pose
[Statedef 180]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0
