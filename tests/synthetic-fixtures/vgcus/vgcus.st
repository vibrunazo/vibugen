; Probe 63 (oracle/probes/p63-custom-states.md): the states vgcusa and vgcusb share, each with its own copy, so that a
; trace's state owner says whose runs. A thrown character runs its thrower's: what it reads there goes to var(20) to
; var(29), and what its own state -2 reads (vgcusa.cns, vgcusb.cns) to var(10) to var(19), in the same order.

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
id = id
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

; c: thrown into a state of its own
[Statedef 320]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 320, the attack]
type = HitDef
trigger1 = time = 2
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 4, 6
sparkno = -1
p2stateno = 1030
p2getp1state = 0
id = id
ground.type = high
ground.slidetime = 8
ground.hittime = 12
ground.velocity = -4
air.velocity = -2, -3

[State 320, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; d: an ordinary hit into the attacker's get-hit states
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
damage = 20
hitflag = MAF
pausetime = 4, 6
sparkno = -1
p2getp1state = 1
id = id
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

; e: the throw whose thrower hits again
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
damage = 10
hitflag = MAF
pausetime = 4, 6
sparkno = -1
p1stateno = 1040
p2stateno = 1050
id = id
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

; f: an ordinary hit that sends the attacker alone on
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
attr = S, NA
damage = 20
hitflag = MAF
pausetime = 4, 6
sparkno = -1
p1stateno = 1010
id = id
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

; g: guarded, so neither state is entered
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
attr = S, NA
damage = 20
hitflag = MAF
pausetime = 4, 6
sparkno = -1
guardflag = MA
p1stateno = 1010
p2stateno = 1020
id = id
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

; n: the throw whose thrown character hits back
[Statedef 370]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 370, the attack]
type = HitDef
trigger1 = time = 2
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 4, 6
sparkno = -1
p1stateno = 1070
p2stateno = 1080
id = id
ground.type = high
ground.slidetime = 8
ground.hittime = 12
ground.velocity = -4
air.velocity = -2, -3

[State 370, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; the thrower: what it reads of its target, and the target let go: not by its own hit's id, then by another
[Statedef 1010]
type = S
movetype = I
physics = N
anim = 202
ctrl = 0
velset = 0, 0

[State 1010, the target's command]
type = VarSet
trigger1 = numtarget
var(30) = target, command = "swap"

[State 1010, its state]
type = VarSet
trigger1 = numtarget
var(31) = target, stateno

[State 1010, the targets]
type = VarSet
trigger1 = 1
var(32) = numtarget + 10 * numtarget(id)

[State 1010, its P2Dist x]
type = VarSet
trigger1 = numtarget
var(33) = floor((target, p2dist x) * 100)

[State 1010, its GameWidth]
type = VarSet
trigger1 = numtarget
var(34) = floor((target, gamewidth))

[State 1010, its Const240p]
type = VarSet
trigger1 = numtarget
var(35) = floor((target, const240p(100)))

[State 1010, kept]
type = TargetDrop
trigger1 = time = 20
excludeid = id

[State 1010, let go]
type = TargetDrop
trigger1 = time = 26
excludeid = 999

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

[State 1020, an action of the thrower's]
type = ChangeAnim2
trigger1 = time = 0
value = 1020

[State 1020, the command]
type = VarSet
trigger1 = 1
var(20) = command = "swap"

[State 1020, P2Dist x]
type = VarSet
trigger1 = 1
var(21) = floor(p2dist x * 100)

[State 1020, GameWidth]
type = VarSet
trigger1 = 1
var(22) = floor(gamewidth)

[State 1020, Const240p]
type = VarSet
trigger1 = 1
var(23) = floor(const240p(100))

[State 1020, a whole power]
type = VarSet
trigger1 = 1
var(24) = 2 ** var(0)

[State 1020, P2BodyDist x]
type = VarSet
trigger1 = 1
var(25) = floor(p2bodydist x * 100)

[State 1020, the actions there are]
type = VarSet
trigger1 = 1
var(26) = animexist(700) + 2 * selfanimexist(700) + 4 * animexist(701) + 8 * selfanimexist(701)

[State 1020, P2Name]
type = VarSet
trigger1 = 1
var(27) = (p2name = "vgcusa") + 2 * (p2name = "vgcusb")

[State 1020, its own walk]
type = VarSet
trigger1 = 1
var(28) = floor(const(velocity.walk.fwd.x) * 100)

[State 1020, Vel x]
type = VarSet
trigger1 = 1
var(29) = floor(vel x * 100)

[State 1020, its thrower, by the hit's id]
type = VarSet
trigger1 = 1
var(9) = playerid(gethitvar(chainid)), stateno

[State 1020, moved]
type = VelSet
trigger1 = time = 4
x = -2
y = -1

[State 1020, moved at once]
type = PosAdd
trigger1 = time = 8
x = 4
y = -10

[State 1020, an action of its own]
type = ChangeAnim
trigger1 = time = 10
value = 1021

[State 1020, one only vgcusa has]
type = ChangeAnim2
trigger1 = time = 14
value = 1022

[State 1020, one only vgcusb has]
type = ChangeAnim2
trigger1 = time = 18
value = 1023

[State 1020, on, still the thrower's]
type = ChangeState
trigger1 = time = 22
value = 1024

[Statedef 1024]
type = A
movetype = H
physics = N
anim = 1021
velset = 0, 0

[State 1024, the command]
type = VarSet
trigger1 = 1
var(20) = command = "swap"

[State 1024, P2Dist x]
type = VarSet
trigger1 = 1
var(21) = floor(p2dist x * 100)

[State 1024, GameWidth]
type = VarSet
trigger1 = 1
var(22) = floor(gamewidth)

[State 1024, Const240p]
type = VarSet
trigger1 = 1
var(23) = floor(const240p(100))

[State 1024, a whole power]
type = VarSet
trigger1 = 1
var(24) = 2 ** var(0)

[State 1024, P2BodyDist x]
type = VarSet
trigger1 = 1
var(25) = floor(p2bodydist x * 100)

[State 1024, the actions there are]
type = VarSet
trigger1 = 1
var(26) = animexist(700) + 2 * selfanimexist(700) + 4 * animexist(701) + 8 * selfanimexist(701)

[State 1024, P2Name]
type = VarSet
trigger1 = 1
var(27) = (p2name = "vgcusa") + 2 * (p2name = "vgcusb")

[State 1024, its own walk]
type = VarSet
trigger1 = 1
var(28) = floor(const(velocity.walk.fwd.x) * 100)

[State 1024, Vel x]
type = VarSet
trigger1 = 1
var(29) = floor(vel x * 100)

[State 1024, its thrower, by the hit's id]
type = VarSet
trigger1 = 1
var(9) = playerid(gethitvar(chainid)), stateno

[State 1024, down]
type = PosSet
trigger1 = time = 7
y = 0

[State 1024, done]
type = SelfState
trigger1 = time = 8
value = 0
ctrl = 1

; c: a state of the thrown character's own
[Statedef 1030]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1030, the command]
type = VarSet
trigger1 = 1
var(20) = command = "swap"

[State 1030, P2Dist x]
type = VarSet
trigger1 = 1
var(21) = floor(p2dist x * 100)

[State 1030, GameWidth]
type = VarSet
trigger1 = 1
var(22) = floor(gamewidth)

[State 1030, Const240p]
type = VarSet
trigger1 = 1
var(23) = floor(const240p(100))

[State 1030, a whole power]
type = VarSet
trigger1 = 1
var(24) = 2 ** var(0)

[State 1030, P2BodyDist x]
type = VarSet
trigger1 = 1
var(25) = floor(p2bodydist x * 100)

[State 1030, the actions there are]
type = VarSet
trigger1 = 1
var(26) = animexist(700) + 2 * selfanimexist(700) + 4 * animexist(701) + 8 * selfanimexist(701)

[State 1030, P2Name]
type = VarSet
trigger1 = 1
var(27) = (p2name = "vgcusa") + 2 * (p2name = "vgcusb")

[State 1030, its own walk]
type = VarSet
trigger1 = 1
var(28) = floor(const(velocity.walk.fwd.x) * 100)

[State 1030, Vel x]
type = VarSet
trigger1 = 1
var(29) = floor(vel x * 100)

[State 1030, done]
type = ChangeState
trigger1 = time = 20
value = 0
ctrl = 1

; e: the thrower hits again. Its box reaches the target only with the size of the action's owner
[Statedef 1040]
type = S
movetype = A
physics = N
anim = 203
ctrl = 0
velset = 0, 0

[State 1040, the attack]
type = HitDef
trigger1 = time = 10
attr = S, NA
damage = 20
hitflag = MAF
pausetime = 4, 6
sparkno = -1
id = id
ground.type = high
ground.slidetime = 8
ground.hittime = 12
ground.velocity = -4
air.velocity = -2, -3

[State 1040, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

[Statedef 1050]
type = S
movetype = H
physics = N
ctrl = 0
velset = 0, 0

[State 1050, an action of the thrower's]
type = ChangeAnim2
trigger1 = time = 0
value = 1020

[State 1050, the command]
type = VarSet
trigger1 = 1
var(20) = command = "swap"

[State 1050, P2Dist x]
type = VarSet
trigger1 = 1
var(21) = floor(p2dist x * 100)

[State 1050, GameWidth]
type = VarSet
trigger1 = 1
var(22) = floor(gamewidth)

[State 1050, Const240p]
type = VarSet
trigger1 = 1
var(23) = floor(const240p(100))

[State 1050, a whole power]
type = VarSet
trigger1 = 1
var(24) = 2 ** var(0)

[State 1050, P2BodyDist x]
type = VarSet
trigger1 = 1
var(25) = floor(p2bodydist x * 100)

[State 1050, the actions there are]
type = VarSet
trigger1 = 1
var(26) = animexist(700) + 2 * selfanimexist(700) + 4 * animexist(701) + 8 * selfanimexist(701)

[State 1050, P2Name]
type = VarSet
trigger1 = 1
var(27) = (p2name = "vgcusa") + 2 * (p2name = "vgcusb")

[State 1050, its own walk]
type = VarSet
trigger1 = 1
var(28) = floor(const(velocity.walk.fwd.x) * 100)

[State 1050, Vel x]
type = VarSet
trigger1 = 1
var(29) = floor(vel x * 100)

[State 1050, done]
type = SelfState
trigger1 = time = 60
value = 0
ctrl = 1

; n: the thrown character hits from the thrower's state: both states it names are of that state's owner
[Statedef 1070]
type = S
movetype = I
physics = N
anim = 202
ctrl = 0
velset = 0, 0

[State 1070, done]
type = ChangeState
trigger1 = time = 60
value = 0
ctrl = 1

[Statedef 1080]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 1080, the command]
type = VarSet
trigger1 = 1
var(20) = command = "swap"

[State 1080, P2Dist x]
type = VarSet
trigger1 = 1
var(21) = floor(p2dist x * 100)

[State 1080, GameWidth]
type = VarSet
trigger1 = 1
var(22) = floor(gamewidth)

[State 1080, Const240p]
type = VarSet
trigger1 = 1
var(23) = floor(const240p(100))

[State 1080, a whole power]
type = VarSet
trigger1 = 1
var(24) = 2 ** var(0)

[State 1080, P2BodyDist x]
type = VarSet
trigger1 = 1
var(25) = floor(p2bodydist x * 100)

[State 1080, the actions there are]
type = VarSet
trigger1 = 1
var(26) = animexist(700) + 2 * selfanimexist(700) + 4 * animexist(701) + 8 * selfanimexist(701)

[State 1080, P2Name]
type = VarSet
trigger1 = 1
var(27) = (p2name = "vgcusa") + 2 * (p2name = "vgcusb")

[State 1080, its own walk]
type = VarSet
trigger1 = 1
var(28) = floor(const(velocity.walk.fwd.x) * 100)

[State 1080, Vel x]
type = VarSet
trigger1 = 1
var(29) = floor(vel x * 100)

[State 1080, the attack]
type = HitDef
trigger1 = time = 6
attr = S, NA
damage = 5
hitflag = MAF
pausetime = 4, 6
sparkno = -1
p1stateno = 1081
p2stateno = 1082
id = id
ground.type = high
ground.slidetime = 8
ground.hittime = 12
ground.velocity = -4
air.velocity = -2, -3

[State 1080, done]
type = SelfState
trigger1 = time = 60
value = 0
ctrl = 1

[Statedef 1081]
type = S
movetype = I
physics = N
anim = 202
ctrl = 0
velset = 0, 0

[State 1081, the command]
type = VarSet
trigger1 = 1
var(20) = command = "swap"

[State 1081, P2Dist x]
type = VarSet
trigger1 = 1
var(21) = floor(p2dist x * 100)

[State 1081, GameWidth]
type = VarSet
trigger1 = 1
var(22) = floor(gamewidth)

[State 1081, Const240p]
type = VarSet
trigger1 = 1
var(23) = floor(const240p(100))

[State 1081, a whole power]
type = VarSet
trigger1 = 1
var(24) = 2 ** var(0)

[State 1081, P2BodyDist x]
type = VarSet
trigger1 = 1
var(25) = floor(p2bodydist x * 100)

[State 1081, the actions there are]
type = VarSet
trigger1 = 1
var(26) = animexist(700) + 2 * selfanimexist(700) + 4 * animexist(701) + 8 * selfanimexist(701)

[State 1081, P2Name]
type = VarSet
trigger1 = 1
var(27) = (p2name = "vgcusa") + 2 * (p2name = "vgcusb")

[State 1081, its own walk]
type = VarSet
trigger1 = 1
var(28) = floor(const(velocity.walk.fwd.x) * 100)

[State 1081, Vel x]
type = VarSet
trigger1 = 1
var(29) = floor(vel x * 100)

[State 1081, done]
type = SelfState
trigger1 = time = 15
value = 0
ctrl = 1

[Statedef 1082]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1082, done]
type = SelfState
trigger1 = time = 15
value = 0
ctrl = 1
