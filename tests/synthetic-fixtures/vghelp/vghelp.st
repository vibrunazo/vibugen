; Probe 80 (oracle/probes/p80-helper.md): the states vghelpa and vghelpb share, each with its own copy, so that a trace's state owner says
; whose runs. Whoever is player 1 makes the helpers (400 and on, one state a case) and whoever is player 2 stands by (500 and on). A
; helper begins in 1500 or later. Lengths are given in the units of a 320 screen, with const240p. State +1 keeps, for everyone who runs it,
; what the triggers of helpers say.

; player 1 between two cases: its life and its power full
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

[State 450, its power]
type = PowerSet
trigger1 = time = 0
value = 1000

[State 450, its attack]
type = AttackMulSet
trigger1 = time = 0
value = 1

; player 2 between two cases: its life and its power full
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

[State 550, its power]
type = PowerSet
trigger1 = time = 0
value = 1000

[State 550, its attack]
type = AttackMulSet
trigger1 = time = 0
value = 1

; A: one that walks forward for 20 ticks; what its maker reads right after making it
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
stateno = 1500
name = "vg one"
postype = p1
pos = const240p(30), const240p(-10)

[State 400, how many there are at once]
type = VarSet
trigger1 = time = 0
var(41) = numhelper(7)

[State 400, whether it has control before its turn]
type = VarSet
trigger1 = time = 0
var(42) = helper(7), ctrl

[State 400, and which state it is in]
type = VarSet
trigger1 = time = 0
var(43) = helper(7), stateno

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

[Statedef 1500]
type = S
movetype = I
physics = N
anim = 0
velset = const240p(1.5), 0

[State 1500, its own time]
type = VarSet
trigger1 = 1
var(40) = time

[State 1500, gone]
type = DestroySelf
trigger1 = time >= 20

[State 1500, nothing after that]
type = VarSet
trigger1 = time >= 20
var(44) = 1

; B: every postype, facing its way and turned round, by one who faces right and then left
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

[State 401, p1, facing 1, on tick 0]
type = Helper
trigger1 = time = 0
id = 1
stateno = 1501
postype = p1
pos = const240p(10), const240p(-20)
facing = 1

[State 401, p2, facing 1, on tick 0]
type = Helper
trigger1 = time = 0
id = 2
stateno = 1501
postype = p2
pos = const240p(11), const240p(-21)
facing = 1

[State 401, front, facing 1, on tick 0]
type = Helper
trigger1 = time = 0
id = 3
stateno = 1501
postype = front
pos = const240p(12), const240p(-22)
facing = 1

[State 401, back, facing 1, on tick 0]
type = Helper
trigger1 = time = 0
id = 4
stateno = 1501
postype = back
pos = const240p(13), const240p(-23)
facing = 1

[State 401, left, facing 1, on tick 0]
type = Helper
trigger1 = time = 0
id = 5
stateno = 1501
postype = left
pos = const240p(14), const240p(-24)
facing = 1

[State 401, right, facing 1, on tick 0]
type = Helper
trigger1 = time = 0
id = 6
stateno = 1501
postype = right
pos = const240p(15), const240p(-25)
facing = 1

[State 401, p1, facing -1, on tick 6]
type = Helper
trigger1 = time = 6
id = 1
stateno = 1501
postype = p1
pos = const240p(10), const240p(-20)
facing = -1

[State 401, p2, facing -1, on tick 6]
type = Helper
trigger1 = time = 6
id = 2
stateno = 1501
postype = p2
pos = const240p(11), const240p(-21)
facing = -1

[State 401, front, facing -1, on tick 6]
type = Helper
trigger1 = time = 6
id = 3
stateno = 1501
postype = front
pos = const240p(12), const240p(-22)
facing = -1

[State 401, back, facing -1, on tick 6]
type = Helper
trigger1 = time = 6
id = 4
stateno = 1501
postype = back
pos = const240p(13), const240p(-23)
facing = -1

[State 401, left, facing -1, on tick 6]
type = Helper
trigger1 = time = 6
id = 5
stateno = 1501
postype = left
pos = const240p(14), const240p(-24)
facing = -1

[State 401, right, facing -1, on tick 6]
type = Helper
trigger1 = time = 6
id = 6
stateno = 1501
postype = right
pos = const240p(15), const240p(-25)
facing = -1

[State 401, p1, facing 1, on tick 14]
type = Helper
trigger1 = time = 14
id = 1
stateno = 1501
postype = p1
pos = const240p(10), const240p(-20)
facing = 1

[State 401, p2, facing 1, on tick 14]
type = Helper
trigger1 = time = 14
id = 2
stateno = 1501
postype = p2
pos = const240p(11), const240p(-21)
facing = 1

[State 401, front, facing 1, on tick 14]
type = Helper
trigger1 = time = 14
id = 3
stateno = 1501
postype = front
pos = const240p(12), const240p(-22)
facing = 1

[State 401, back, facing 1, on tick 14]
type = Helper
trigger1 = time = 14
id = 4
stateno = 1501
postype = back
pos = const240p(13), const240p(-23)
facing = 1

[State 401, left, facing 1, on tick 14]
type = Helper
trigger1 = time = 14
id = 5
stateno = 1501
postype = left
pos = const240p(14), const240p(-24)
facing = 1

[State 401, right, facing 1, on tick 14]
type = Helper
trigger1 = time = 14
id = 6
stateno = 1501
postype = right
pos = const240p(15), const240p(-25)
facing = 1

[State 401, p1, facing -1, on tick 20]
type = Helper
trigger1 = time = 20
id = 1
stateno = 1501
postype = p1
pos = const240p(10), const240p(-20)
facing = -1

[State 401, p2, facing -1, on tick 20]
type = Helper
trigger1 = time = 20
id = 2
stateno = 1501
postype = p2
pos = const240p(11), const240p(-21)
facing = -1

[State 401, front, facing -1, on tick 20]
type = Helper
trigger1 = time = 20
id = 3
stateno = 1501
postype = front
pos = const240p(12), const240p(-22)
facing = -1

[State 401, back, facing -1, on tick 20]
type = Helper
trigger1 = time = 20
id = 4
stateno = 1501
postype = back
pos = const240p(13), const240p(-23)
facing = -1

[State 401, left, facing -1, on tick 20]
type = Helper
trigger1 = time = 20
id = 5
stateno = 1501
postype = left
pos = const240p(14), const240p(-24)
facing = -1

[State 401, right, facing -1, on tick 20]
type = Helper
trigger1 = time = 20
id = 6
stateno = 1501
postype = right
pos = const240p(15), const240p(-25)
facing = -1

[State 401, round]
type = Turn
trigger1 = time = 12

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

[Statedef 1501]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1501, gone]
type = DestroySelf
trigger1 = time >= 3

; C: sizes of its own, and what a helper of its own takes over from it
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
stateno = 1502
pos = const240p(30), 0
size.xscale = .5
size.yscale = .75
size.ground.back = 21
size.ground.front = 22
size.air.back = 23
size.air.front = 24
size.height = 25
size.proj.doscale = 1
size.head.pos = -3, -44
size.mid.pos = -4, -33
size.shadowoffset = 2

[State 402, one that changes a coordinate alone]
type = Helper
trigger1 = time = 0
id = 9
stateno = 1501
pos = const240p(50), 0
size.head.pos = -6
size.mid.pos = -7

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

[Statedef 1502]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1502, a helper of its own]
type = Helper
trigger1 = time = 2
id = 8
stateno = 1501
pos = const240p(10), 0
size.height = 26

[State 1502, gone]
type = DestroySelf
trigger1 = time >= 8

; D: a helper of a helper, whose parent goes before it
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
stateno = 1503
pos = const240p(30), 0

[State 403, for its helpers]
type = VarSet
trigger1 = 1
var(3) = 100 + time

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

[Statedef 1503]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1503, for its helpers]
type = VarSet
trigger1 = 1
var(3) = 200 + time

[State 1503, the first of its own]
type = Helper
trigger1 = time = 1
id = 8
stateno = 1504
pos = const240p(10), 0

[State 1503, the second, with the same id]
type = Helper
trigger1 = time = 3
id = 8
stateno = 1501
pos = const240p(-10), 0

[State 1503, gone]
type = DestroySelf
trigger1 = time >= 5

[Statedef 1504]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1504, for its helper]
type = VarSet
trigger1 = 1
var(3) = 300 + time

[State 1504, one after its parent has gone]
type = Helper
trigger1 = time = 7
id = 9
stateno = 1501
pos = const240p(20), 0

[State 1504, gone]
type = DestroySelf
trigger1 = time >= 12

; E: one that ends itself in the tick it is made; the next takes its slot and no id twice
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
trigger1 = time = 0 || time = 1 || time = 4
id = 7
stateno = 1505

[State 404, one that stays]
type = Helper
trigger1 = time = 2
id = 8
stateno = 1501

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

[Statedef 1505]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1505, before]
type = ParentVarAdd
trigger1 = 1
var(45) = 1

[State 1505, gone]
type = DestroySelf
trigger1 = 1

[State 1505, after]
type = ParentVarAdd
trigger1 = 1
var(46) = 1

; F: held to its parent, who moves and turns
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

[State 405, held anew each tick]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1506

[State 405, held for ten ticks, facing away]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1507

[State 405, held without end, by no facing]
type = Helper
trigger1 = time = 0
id = 9
stateno = 1508

[State 405, held, its y left out]
type = Helper
trigger1 = time = 0
id = 6
stateno = 1509
pos = const240p(-25), const240p(-25)

[State 405, along]
type = VelSet
trigger1 = time = 2
x = const240p(3)

[State 405, round]
type = Turn
trigger1 = time = 8

[State 405, and in one step]
type = PosAdd
trigger1 = time = 12
x = const240p(5)
y = const240p(-4)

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
x = const240p(120) - camerapos x
y = 0

[Statedef 1506]
type = S
movetype = I
physics = N
anim = 0
velset = const240p(2), const240p(1)

[State 1506, held]
type = BindToParent
trigger1 = 1
pos = const240p(20), const240p(-30)
facing = 1

[State 1506, gone]
type = DestroySelf
trigger1 = time >= 18

[Statedef 1507]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1507, held]
type = BindToParent
trigger1 = time = 0
time = 10
pos = const240p(-20), 0
facing = -1

[State 1507, gone]
type = DestroySelf
trigger1 = time >= 18

[Statedef 1508]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1508, held]
type = BindToParent
trigger1 = time = 0
time = -1
pos = const240p(8), const240p(-8)

[State 1508, a place of its own]
type = PosAdd
trigger1 = time = 6
x = const240p(3)

[State 1508, let go]
type = BindToParent
trigger1 = time = 14
time = 0

[State 1508, gone]
type = DestroySelf
trigger1 = time >= 18

[Statedef 1509]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1509, held]
type = BindToParent
trigger1 = time = 0
time = 6
pos = const240p(12)

[State 1509, gone]
type = DestroySelf
trigger1 = time >= 18

; G: a helper's helper held to the root; one held to a parent that goes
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
stateno = 1510
pos = const240p(30), 0

[State 406, along]
type = VelSet
trigger1 = time = 2
x = const240p(2)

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
x = const240p(120) - camerapos x
y = 0

[Statedef 1510]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1510, held to the root]
type = Helper
trigger1 = time = 1
id = 8
stateno = 1511

[State 1510, held to its parent]
type = Helper
trigger1 = time = 1
id = 9
stateno = 1508

[State 1510, along]
type = VelSet
trigger1 = time = 2
y = const240p(-2)

[State 1510, gone]
type = DestroySelf
trigger1 = time >= 9

[Statedef 1511]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1511, held]
type = BindToRoot
trigger1 = time = 0
time = 12
pos = const240p(6), const240p(-50)
facing = -1

[State 1511, gone]
type = DestroySelf
trigger1 = time >= 16

; H: its parent is pushed by the other; and it is pushed by nobody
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

[State 407, held]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1506

[State 407, in the way]
type = Helper
trigger1 = time = 6
id = 8
stateno = 1501
pos = const240p(20), 0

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
x = const240p(0) - camerapos x
y = 0

[State 507, into him]
type = VelSet
trigger1 = time = 1
x = const240p(4)

[State 507, and back]
type = VelSet
trigger1 = time = 12
x = 0

; I: its parent's variables; a player has no parent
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
stateno = 1512

[State 408, none]
type = ParentVarSet
trigger1 = time = 0
var(47) = 5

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

[Statedef 1512]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1512, an integer]
type = ParentVarSet
trigger1 = time = 1
var(47) = 11

[State 1512, and one more]
type = ParentVarAdd
trigger1 = time = 2 || time = 3
v = 47
value = 4

[State 1512, a float]
type = ParentVarSet
trigger1 = time = 1
fvar(5) = 1.5

[State 1512, and one more]
type = ParentVarAdd
trigger1 = time = 2
fv = 5
value = .25

[State 1512, a helper of its own]
type = Helper
trigger1 = time = 1
id = 8
stateno = 1513

[State 1512, gone]
type = DestroySelf
trigger1 = time >= 6

[Statedef 1513]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1513, its parent's, not the root's]
type = ParentVarAdd
trigger1 = 1
var(48) = 1

[State 1513, gone]
type = DestroySelf
trigger1 = time >= 8

; J: whose keys and which of the negative states each runs; player 1 presses a on tick 6 and holds forward from 10 to 20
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

[State 409, keyctrl 0]
type = Helper
trigger1 = time = 0
id = 5
stateno = 1514
pos = const240p(0), 0
keyctrl = 0

[State 409, keyctrl 1]
type = Helper
trigger1 = time = 0
id = 6
stateno = 1514
pos = const240p(-10), 0
keyctrl = 1

[State 409, keyctrl 2]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1514
pos = const240p(-20), 0
keyctrl = 2

[State 409, keyctrl 3]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1514
pos = const240p(-30), 0
keyctrl = 3

[State 409, keyctrl 1, 2, 3]
type = Helper
trigger1 = time = 0
id = 9
stateno = 1514
pos = const240p(-40), 0
keyctrl = 1, 2, 3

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
x = const240p(120) - camerapos x
y = 0

[Statedef 1514]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1514, the command]
type = VarSet
trigger1 = command = "a"
var(49) = time

[State 1514, held]
type = VarAdd
trigger1 = command = "holdfwd"
var(50) = 1

; K: a pause; one that may move in it for five ticks, and one made in it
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

[State 410, held]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1515
pos = const240p(10), 0

[State 410, free for five ticks]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1516
pos = const240p(20), 0
pausemovetime = 5

[State 410, it]
type = Pause
trigger1 = time = 3
time = 12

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

[Statedef 1515]
type = S
movetype = I
physics = N
anim = 0
velset = const240p(1), 0

[State 1515, its own time]
type = VarSet
trigger1 = 1
var(40) = time

[State 1515, gone]
type = DestroySelf
trigger1 = time >= 14

[Statedef 1516]
type = S
movetype = I
physics = N
anim = 0
velset = const240p(1), 0

[State 1516, its own time]
type = VarSet
trigger1 = 1
var(40) = time

[State 1516, one made in it]
type = Helper
trigger1 = time = 6
id = 9
stateno = 1515
pos = const240p(10), 0

[State 1516, and one that may move]
type = Helper
trigger1 = time = 6
id = 6
stateno = 1515
pos = const240p(15), 0
pausemovetime = 3

[State 1516, gone]
type = DestroySelf
trigger1 = time >= 14

; L: the same with a super pause, which is drawn dark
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

[State 411, held]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1515
pos = const240p(10), 0

[State 411, free for five ticks]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1517
pos = const240p(20), 0
supermovetime = 5

[State 411, it]
type = SuperPause
trigger1 = time = 3
time = 12
anim = -1
poweradd = 0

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

[Statedef 1517]
type = S
movetype = I
physics = N
anim = 0
velset = const240p(1), 0

[State 1517, its own time]
type = VarSet
trigger1 = 1
var(40) = time

[State 1517, one made in it]
type = Helper
trigger1 = time = 6
id = 9
stateno = 1515
pos = const240p(10), 0

[State 1517, and one that may move]
type = Helper
trigger1 = time = 6
id = 6
stateno = 1515
pos = const240p(15), 0
supermovetime = 3

[State 1517, gone]
type = DestroySelf
trigger1 = time >= 14

; M: four a tick until no more fit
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

[State 412, one more]
type = Helper
trigger1 = time < 16
id = 1
stateno = 1518
pos = const240p(0), const240p(-60)

[State 412, one more]
type = Helper
trigger1 = time < 16
id = 2
stateno = 1518
pos = const240p(5), const240p(-60)

[State 412, one more]
type = Helper
trigger1 = time < 16
id = 3
stateno = 1518
pos = const240p(10), const240p(-60)

[State 412, one more]
type = Helper
trigger1 = time < 16
id = 4
stateno = 1518
pos = const240p(15), const240p(-60)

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

[Statedef 1518]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1518, gone]
type = DestroySelf
trigger1 = time >= 18

; N: the palette effect: a helper has its parent's, one with ownpal its own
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
stateno = 1519
pos = const240p(30), 0
ownpal = 0

[State 413, one with its own]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1520
pos = const240p(50), 0
ownpal = 1

[State 413, his]
type = PalFX
trigger1 = time = 2
time = 6
add = 40, 50, 60
mul = 200, 210, 220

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

[Statedef 1519]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1519, its own, which is its parent's]
type = PalFX
trigger1 = time = 10
time = 5
add = 10, 20, 30

[State 1519, gone]
type = DestroySelf
trigger1 = time >= 18

[Statedef 1520]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1520, its own]
type = PalFX
trigger1 = time = 4
time = 8
add = 70, 80, 90

[State 1520, gone]
type = DestroySelf
trigger1 = time >= 18

; O: explods are of the one that makes them; they stay when it goes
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
stateno = 1521
pos = const240p(30), 0

[State 414, his own]
type = Explod
trigger1 = time = 1
id = 3
anim = 201
postype = p1
removetime = 25

[State 414, his own away]
type = RemoveExplod
trigger1 = time = 6
id = 3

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

[Statedef 1521]
type = S
movetype = I
physics = N
anim = 0
velset = const240p(1), 0

[State 1521, one with the same id]
type = Explod
trigger1 = time = 1
id = 3
anim = 202
postype = p1
bindtime = -1
removetime = 25

[State 1521, one that goes when it is hit]
type = Explod
trigger1 = time = 2
id = 4
anim = 202
postype = p1
pos = const240p(5), const240p(-20)
removetime = 25
removeongethit = 1

[State 1521, gone]
type = DestroySelf
trigger1 = time >= 10

; P: who runs first: one that attacks, its maker, one that is idle, one that is hurt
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

[State 415, idle]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1522
pos = const240p(-30), 0

[State 415, that attacks]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1523
pos = const240p(-40), 0

[State 415, that is hurt]
type = Helper
trigger1 = time = 0
id = 9
stateno = 1524
pos = const240p(-50), 0

[State 415, idle, the second]
type = Helper
trigger1 = time = 0
id = 6
stateno = 1522
pos = const240p(-60), 0

[State 415, his turn]
type = VarAdd
trigger1 = 1
var(51) = 1

[State 415, and what he reads of it]
type = VarSet
trigger1 = numhelper(8) > 0
var(52) = helper(8), var(51)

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

[Statedef 1522]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1522, its turn]
type = VarAdd
trigger1 = 1
var(51) = 1

[State 1522, its parent's]
type = VarSet
trigger1 = 1
var(52) = parent, var(51)

[State 1522, the idle one's]
type = VarSet
trigger1 = parent, numhelper(7) > 0
var(53) = helper(7), var(51)

[State 1522, gone]
type = DestroySelf
trigger1 = time >= 12

[Statedef 1523]
type = S
movetype = A
physics = N
anim = 0
velset = 0, 0

[State 1523, its turn]
type = VarAdd
trigger1 = 1
var(51) = 1

[State 1523, its parent's]
type = VarSet
trigger1 = 1
var(52) = parent, var(51)

[State 1523, the idle one's]
type = VarSet
trigger1 = parent, numhelper(7) > 0
var(53) = helper(7), var(51)

[State 1523, gone]
type = DestroySelf
trigger1 = time >= 12

[Statedef 1524]
type = S
movetype = H
physics = N
anim = 0
velset = 0, 0

[State 1524, its turn]
type = VarAdd
trigger1 = 1
var(51) = 1

[State 1524, its parent's]
type = VarSet
trigger1 = 1
var(52) = parent, var(51)

[State 1524, the idle one's]
type = VarSet
trigger1 = parent, numhelper(7) > 0
var(53) = helper(7), var(51)

[State 1524, gone]
type = DestroySelf
trigger1 = time >= 12

; Q: life of its own, the root's power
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

[State 416, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1525
pos = const240p(-30), 0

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

[Statedef 1525]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1525, more power]
type = PowerAdd
trigger1 = time = 1
value = 150

[State 1525, a helper of its own]
type = Helper
trigger1 = time = 2
id = 8
stateno = 1526

[State 1525, less life]
type = LifeAdd
trigger1 = time = 3
value = -300

[State 1525, none]
type = LifeSet
trigger1 = time = 5
value = 0

[State 1525, whether it lives]
type = VarSet
trigger1 = 1
var(54) = alive

[State 1525, gone]
type = DestroySelf
trigger1 = time >= 10

[Statedef 1526]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1526, less power]
type = PowerAdd
trigger1 = time = 1
value = -40

[State 1526, what it reads]
type = VarSet
trigger1 = 1
var(55) = power

[State 1526, gone]
type = DestroySelf
trigger1 = time >= 6

; R: a blow of 40 by one whose attack is one and a half; his helper does not take it over
[Statedef 417]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 417, its place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 417, half as much again]
type = AttackMulSet
trigger1 = time = 0
value = 1.5

[State 417, it]
type = Helper
trigger1 = time = 0
id = 7
stateno = 1501
pos = const240p(-30), 0

[State 417, a blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 40, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 4, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)

[State 417, its picture]
type = ChangeAnim
trigger1 = time = 2
value = 201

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
x = const240p(-20) - camerapos x
y = 0

[State 517, towards him]
type = Turn
trigger1 = time = 0
trigger1 = facing = 1

; run k, player 1: two helpers as the round ends, one of them with an explod and one held to him; in the second round case A
[Statedef 440]
type = S
movetype = A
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
stateno = 1527
pos = const240p(-30), 0

[State 440, held]
type = Helper
trigger1 = time = 0
id = 8
stateno = 1528

[State 440, a blow that ends the round]
type = HitDef
trigger1 = time = 5
attr = S, NA
damage = 2000, 0
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 4, 6
sparkno = -1
guard.sparkno = -1
ground.type = high
ground.slidetime = 6
ground.hittime = 10
ground.velocity = const240p(-3)

[State 440, its picture]
type = ChangeAnim
trigger1 = time = 5
value = 201

[State 440, back to standing]
type = ChangeState
trigger1 = time = 60
value = 0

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
x = const240p(-20) - camerapos x
y = 0

[Statedef 1527]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1527, one that stays]
type = Explod
trigger1 = time = 1
id = 3
anim = 202
postype = p1
removetime = -1

[Statedef 1528]
type = S
movetype = I
physics = N
anim = 0
velset = 0, 0

[State 1528, held]
type = BindToParent
trigger1 = 1
pos = const240p(20), const240p(-30)

; What each reads on every tick, a hit pause and a pause of its own included. A redirect that finds nobody gives nothing, which a variable
; takes as 0

[Statedef +1]

[State +1, numhelper]
type = VarSet
trigger1 = 1
var(10) = numhelper
ignorehitpause = 1

[State +1, numhelper(7)]
type = VarSet
trigger1 = 1
var(11) = numhelper(7)
ignorehitpause = 1

[State +1, numhelper(8)]
type = VarSet
trigger1 = 1
var(12) = numhelper(8)
ignorehitpause = 1

[State +1, ishelper]
type = VarSet
trigger1 = 1
var(13) = ishelper
ignorehitpause = 1

[State +1, ishelper(7)]
type = VarSet
trigger1 = 1
var(14) = ishelper(7)
ignorehitpause = 1

[State +1, ishelper(8)]
type = VarSet
trigger1 = 1
var(15) = ishelper(8)
ignorehitpause = 1

[State +1, (parent, id)]
type = VarSet
trigger1 = 1
var(16) = (parent, id)
ignorehitpause = 1

[State +1, (root, id)]
type = VarSet
trigger1 = 1
var(17) = (root, id)
ignorehitpause = 1

[State +1, (helper, id)]
type = VarSet
trigger1 = 1
var(18) = (helper, id)
ignorehitpause = 1

[State +1, (helper(7), id)]
type = VarSet
trigger1 = 1
var(19) = (helper(7), id)
ignorehitpause = 1

[State +1, (helper(8), id)]
type = VarSet
trigger1 = 1
var(20) = (helper(8), id)
ignorehitpause = 1

[State +1, (enemy, numhelper)]
type = VarSet
trigger1 = 1
var(21) = (enemy, numhelper)
ignorehitpause = 1

[State +1, (enemynear, id)]
type = VarSet
trigger1 = 1
var(22) = (enemynear, id)
ignorehitpause = 1

[State +1, id]
type = VarSet
trigger1 = 1
var(23) = id
ignorehitpause = 1

[State +1, ceil(const(size.xscale) * 1000)]
type = VarSet
trigger1 = 1
var(24) = ceil(const(size.xscale) * 1000)
ignorehitpause = 1

[State +1, ceil(const(size.yscale) * 1000)]
type = VarSet
trigger1 = 1
var(25) = ceil(const(size.yscale) * 1000)
ignorehitpause = 1

[State +1, const(size.height)]
type = VarSet
trigger1 = 1
var(26) = const(size.height)
ignorehitpause = 1

[State +1, const(size.head.pos.x)]
type = VarSet
trigger1 = 1
var(27) = const(size.head.pos.x)
ignorehitpause = 1

[State +1, const(size.head.pos.y)]
type = VarSet
trigger1 = 1
var(28) = const(size.head.pos.y)
ignorehitpause = 1

[State +1, const(size.mid.pos.x)]
type = VarSet
trigger1 = 1
var(29) = const(size.mid.pos.x)
ignorehitpause = 1

[State +1, const(size.mid.pos.y)]
type = VarSet
trigger1 = 1
var(30) = const(size.mid.pos.y)
ignorehitpause = 1

[State +1, const(size.ground.front)]
type = VarSet
trigger1 = 1
var(31) = const(size.ground.front)
ignorehitpause = 1

[State +1, const(size.shadowoffset)]
type = VarSet
trigger1 = 1
var(32) = const(size.shadowoffset)
ignorehitpause = 1

[State +1, const(size.proj.doscale)]
type = VarSet
trigger1 = 1
var(33) = const(size.proj.doscale)
ignorehitpause = 1

[State +1, numexplod]
type = VarSet
trigger1 = 1
var(34) = numexplod
ignorehitpause = 1

[State +1, numexplod(3)]
type = VarSet
trigger1 = 1
var(35) = numexplod(3)
ignorehitpause = 1

[State +1, (parent, var(3))]
type = VarSet
trigger1 = 1
var(36) = (parent, var(3))
ignorehitpause = 1

[State +1, (root, var(3))]
type = VarSet
trigger1 = 1
var(37) = (root, var(3))
ignorehitpause = 1

[State +1, lifemax]
type = VarSet
trigger1 = 1
var(38) = lifemax
ignorehitpause = 1

[State +1, power]
type = VarSet
trigger1 = 1
var(39) = power
ignorehitpause = 1

[State +1, the ticks a helper is there]
type = VarAdd
trigger1 = ishelper
var(9) = 1
ignorehitpause = 1

[State +1, none outlasts its case]
type = DestroySelf
trigger1 = ishelper && roundno = 1 && gametime < 1164
trigger1 = root, var(1) = 0
trigger1 = gametime > 0 && (gametime - 196) % 50 = 48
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

[State -2, run k]
type = VarSet
trigger1 = gametime < 20 && command = "a"
var(1) = 1

[State -2, before a case]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1
trigger1 = gametime >= 196 && (gametime - 196) % 50 = 0
value = ifelse(teamside = 1, 450, 550)
ctrl = 0

[State -2, a case]
type = ChangeState
trigger1 = !ishelper && var(1) = 0 && roundno = 1
trigger1 = gametime >= 204 && gametime < 1104 && (gametime - 204) % 50 = 0
value = ifelse(teamside = 1, 400, 500) + (gametime - 204) / 50

[State -2, run k, the KO]
type = ChangeState
trigger1 = !ishelper && var(1) = 1 && roundno = 1 && gametime = 204
value = ifelse(teamside = 1, 440, 540)
ctrl = 0

[State -2, run k, the ticks of the second round]
type = VarAdd
trigger1 = roundno = 2 && roundstate = 2
var(4) = 1
ignorehitpause = 1

[State -2, run k, A]
type = ChangeState
trigger1 = !ishelper && roundno = 2 && roundstate = 2 && var(4) = 10
value = ifelse(teamside = 1, 400, 500)
