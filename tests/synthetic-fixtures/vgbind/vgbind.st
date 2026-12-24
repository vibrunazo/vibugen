; Probe 66 (oracle/probes/p66-binds.md): the states vgbinda and vgbindb share, each with its own copy, so that a trace's state
; owner says whose runs. 310 and on are the attacks, 1010 and on the one that holds, 1100 and on the one held. Every number a
; page can give is a quarter's multiple, so that nothing is rounded.

; held: what it reads while another state holds it
[Statedef 1100]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1100, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1100, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1100, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1100, done]
type = SelfState
trigger1 = time = 40
value = 0
ctrl = 1

; a: held for one tick
[Statedef 310]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 310, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1010
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 310, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; a: time left out is 1
[Statedef 1010]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 1010, held for a tick]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)

[State 1010, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; b: held anew on every tick, by a holder that rises and turns
[Statedef 311]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 311, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1011
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 311, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; b: the place changes every tick, the holder rises on 4 and turns on 6
[Statedef 1011]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 1011, raised]
type = PosSet
trigger1 = time = 4
y = const240p(-8)

[State 1011, held]
type = TargetBind
trigger1 = time = [2, 9]
pos = const240p(30.25 + time), const240p(-20.5)

[State 1011, turned]
type = Turn
trigger1 = time = 6

[State 1011, down]
type = PosSet
trigger1 = time = 44
y = 0

[State 1011, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; c: held for good, then sent to another state, then let go
[Statedef 312]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 312, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1012
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 312, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; c: bound once with time -1
[Statedef 1012]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 1012, held for good]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = -1

[State 1012, turned]
type = Turn
trigger1 = time = 5

[State 1012, sent on]
type = TargetState
trigger1 = time = 8
value = 1101

[State 1012, still]
type = VelSet
trigger1 = time = 12
x = 0

[State 1012, let go]
type = TargetDrop
trigger1 = time = 12

[State 1012, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; c: where TargetState sends it
[Statedef 1101]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1101, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1101, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1101, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1101, done]
type = SelfState
trigger1 = time = 30
value = 0
ctrl = 1

; d: held for four ticks
[Statedef 313]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 313, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1013
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 313, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; d: bound once with time 4
[Statedef 1013]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 1013, held for four ticks]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = 4

[State 1013, still]
type = VelSet
trigger1 = time = 6
x = 0

[State 1013, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; e: a bind ended by one with time 0
[Statedef 314]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 314, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1014
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 314, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; e: time 0 lets go
[Statedef 1014]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 1014, held for good]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = -1

[State 1014, still]
type = VelSet
trigger1 = time = 6
x = 0

[State 1014, time 0]
type = TargetBind
trigger1 = time = 6
pos = const240p(10), const240p(-5)
time = 0

[State 1014, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; f: held in its own get-hit states, in its own units
[Statedef 315]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 315, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1015
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 315, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; f: held anew on every tick
[Statedef 1015]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 1015, held]
type = TargetBind
trigger1 = time = [2, 7]
pos = const240p(30.25), const240p(-20.5)

[State 1015, still]
type = VelSet
trigger1 = time = 8
x = 0

[State 1015, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; g: held in its own units, then in the holder's, then in its own again
[Statedef 316]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 316, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1016
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 316, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; g: bound once with time -1; TargetState changes the units
[Statedef 1016]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 1016, held for good]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = -1

[State 1016, sent on]
type = TargetState
trigger1 = time = 5
value = 1102

[State 1016, turned]
type = Turn
trigger1 = time = 7

[State 1016, still]
type = VelSet
trigger1 = time = 14
x = 0

[State 1016, let go]
type = TargetDrop
trigger1 = time = 14

[State 1016, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; g: the holder's state, which sends it back to its own
[Statedef 1102]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1102, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1102, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1102, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1102, back to its own]
type = SelfState
trigger1 = time = 4
value = 1103

; g: its own state, still held
[Statedef 1103]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1103, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1103, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1103, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1103, done]
type = SelfState
trigger1 = time = 25
value = 0
ctrl = 1

; h: a hit that snaps for five ticks, the attacker in its hit pause for three
[Statedef 317]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 317, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10
hitflag = MAF
pausetime = 3, 6
sparkno = -1
id = 77
snap = const240p(40), const240p(-15), 0, 5
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 317, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; i: a snap on x alone, by an attacker that moves
[Statedef 318]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 318, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
snap = const240p(40), 0, 0, 6
p2stateno = 1104
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 318, moving]
type = VelSet
trigger1 = time = 1
x = 1.5

[State 318, still]
type = VelSet
trigger1 = time = 9
x = 0

[State 318, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; i: it rises on its own while x is held
[Statedef 1104]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1104, rising]
type = VelSet
trigger1 = time = 1
y = const240p(-2)

[State 1104, still]
type = VelSet
trigger1 = time = 10
x = 0
y = 0

[State 1104, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1104, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1104, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1104, done]
type = SelfState
trigger1 = time = 40
value = 0
ctrl = 1

; j: the holder hits what it holds
[Statedef 319]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 319, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1019
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 319, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; j: a second HitDef ends the bind; no bind in the hit pause
[Statedef 1019]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 1.5, 0

[State 1019, held]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = -1

[State 1019, the second hit]
type = HitDef
trigger1 = time = 5
attr = S, NA
damage = 5
hitflag = MAF
pausetime = 6, 6
sparkno = -1
id = 78
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 1019, held again after the pause]
type = TargetBind
trigger1 = time = [7, 10]
pos = const240p(35.5), const240p(-25)

[State 1019, still]
type = VelSet
trigger1 = time = 11
x = 0

[State 1019, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; k: the same, held through the hit pause
[Statedef 320]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 320, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1020
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 320, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; k: the same, with a TargetBind that ignores the hit pause
[Statedef 1020]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 1.5, 0

[State 1020, held]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = -1

[State 1020, held in the pause]
type = TargetBind
trigger1 = hitpausetime > 0
pos = const240p(20.25), const240p(-10.5)
ignorehitpause = 1

[State 1020, the second hit]
type = HitDef
trigger1 = time = 5
attr = S, NA
damage = 5
hitflag = MAF
pausetime = 6, 6
sparkno = -1
id = 78
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 1020, held again after the pause]
type = TargetBind
trigger1 = time = [7, 10]
pos = const240p(35.5), const240p(-25)

[State 1020, still]
type = VelSet
trigger1 = time = 11
x = 0

[State 1020, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; l: the one held hits the holder, a bind of 20
[Statedef 321]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 321, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1021
p2stateno = 1105
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 321, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; l: bound for 20
[Statedef 1021]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 1021, held]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = 20

[State 1021, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; l, m: it attacks while it is held
[Statedef 1105]
type = A
movetype = H
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 1105, its own hit]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 5
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 79
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 10
ground.velocity = -4
air.velocity = -2, -3

[State 1105, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1105, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1105, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1105, done]
type = SelfState
trigger1 = time = 40
value = 0
ctrl = 1

; m: the one held hits the holder, a bind of -1
[Statedef 322]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 322, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1022
p2stateno = 1105
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 322, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; m: bound for good
[Statedef 1022]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 1022, held]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = -1

[State 1022, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; n: the one held moves itself
[Statedef 323]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 323, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1023
p2stateno = 1106
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 323, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; n: bound for good
[Statedef 1023]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 1023, held]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = -1

[State 1023, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; n: PosAdd, then PosSet, of its own
[Statedef 1106]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1106, moved]
type = PosAdd
trigger1 = time = 4
x = const240p(7)
y = const240p(-3)

[State 1106, placed]
type = PosSet
trigger1 = time = 6
x = const240p(10)
y = const240p(-30)

[State 1106, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1106, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1106, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1106, done]
type = SelfState
trigger1 = time = 40
value = 0
ctrl = 1

; o: the same by a holder that runs after the one it holds
[Statedef 324]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 324, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1024
p2stateno = 1107
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 324, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; o: in move type H, and the later of the two: it runs last
[Statedef 1024]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 1024, held for a tick]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)

[State 1024, held for good]
type = TargetBind
trigger1 = time = 5
pos = const240p(30.25), const240p(-20.5)
time = -1

[State 1024, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; o: PosAdd, then PosSet, of its own
[Statedef 1107]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1107, moved]
type = PosAdd
trigger1 = time = 8
x = const240p(7)
y = const240p(-3)

[State 1107, placed]
type = PosSet
trigger1 = time = 10
x = const240p(10)
y = const240p(-30)

[State 1107, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1107, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1107, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1107, done]
type = SelfState
trigger1 = time = 40
value = 0
ctrl = 1

; p: both hit, and each binds the other from its state -2
[Statedef 325]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 325, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

[State 325, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; q: both hit, and the hit of the first snaps for eight ticks
[Statedef 326]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 326, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
snap = const240p(40), const240p(-15), 0, 8
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 326, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; r: both hit, and the second goes to a state of the first's
[Statedef 327]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 327, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p2stateno = 1108
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

[State 327, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; r: the first's state, run by the second, which has a target of its own
[Statedef 1108]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1108, sent on]
type = TargetState
trigger1 = time = 4
value = 1109

[State 1108, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1108, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1108, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1108, done]
type = SelfState
trigger1 = time = 40
value = 0
ctrl = 1

; r: where the state sends the first
[Statedef 1109]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1109, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1109, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1109, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1109, done]
type = SelfState
trigger1 = time = 30
value = 0
ctrl = 1

; r: where the second's state -2 sends the first
[Statedef 1110]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1110, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1110, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1110, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1110, done]
type = SelfState
trigger1 = time = 20
value = 0
ctrl = 1

; s: facing, power and life
[Statedef 328]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 328, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1025
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 328, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; s: the other target controllers
[Statedef 1025]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1025, faces with the holder]
type = TargetFacing
trigger1 = time = 2
value = 1

[State 1025, faces the holder]
type = TargetFacing
trigger1 = time = 4
value = -1

[State 1025, nothing]
type = TargetFacing
trigger1 = time = 5
value = 0

[State 1025, power]
type = TargetPowerAdd
trigger1 = time = 6
value = 123

[State 1025, power taken]
type = TargetPowerAdd
trigger1 = time = 7
value = -23

[State 1025, life taken]
type = TargetLifeAdd
trigger1 = time = 8
id = 77
value = -78

[State 1025, life given]
type = TargetLifeAdd
trigger1 = time = 9
value = 30

[State 1025, whatever its defence]
type = TargetLifeAdd
trigger1 = time = 10
value = -78
absolute = 1

[State 1025, all but one]
type = TargetLifeAdd
trigger1 = time = 11
value = -5000
kill = 0

[State 1025, none]
type = TargetLifeAdd
trigger1 = time = 12
value = 0

[State 1025, life back]
type = TargetLifeAdd
trigger1 = time = 13
value = 500

[State 1025, no such target]
type = TargetLifeAdd
trigger1 = time = 14
id = 55
value = -100

[State 1025, no such target's power]
type = TargetPowerAdd
trigger1 = time = 15
id = 55
value = 50

[State 1025, no such target's facing]
type = TargetFacing
trigger1 = time = 16
id = 55
value = 1

[State 1025, no such target's state]
type = TargetState
trigger1 = time = 17
id = 55
value = 1101

[State 1025, no such target's place]
type = TargetBind
trigger1 = time = 18
pos = const240p(30.25), const240p(-20.5)
id = 55

[State 1025, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; t: held past the screen's edge
[Statedef 329]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 329, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1026
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 329, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; t: at the edge
[Statedef 1026]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1026, at the edge]
type = PosSet
trigger1 = time = 1
x = const240p(140)

[State 1026, held]
type = TargetBind
trigger1 = time = [2, 14]
pos = const240p(40), const240p(-20.5)

[State 1026, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; u: held so near that the two push each other
[Statedef 330]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 330, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1027
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 330, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; u: no push for four ticks, then a push
[Statedef 1027]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1027, no push]
type = PlayerPush
trigger1 = time < 6
value = 0

[State 1027, held]
type = TargetBind
trigger1 = time = [2, 9]
pos = const240p(5), 0

[State 1027, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; run k: the throw that kills in the hold
[Statedef 340]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 340, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1040
p2stateno = 1111
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 340, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; run k: all but one of its life, then the last, and held for good
[Statedef 1040]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1040, held for good]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = -1

[State 1040, all but one]
type = TargetLifeAdd
trigger1 = time = 5
value = -5000
kill = 0

[State 1040, the last]
type = TargetLifeAdd
trigger1 = time = 8
value = -78

[State 1040, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; run k: it never leaves this state
[Statedef 1111]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1111, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1111, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1111, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

; run t: held while the time runs out
[Statedef 341]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 341, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1041
p2stateno = 1112
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 341, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; run t: held for good
[Statedef 1041]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1041, held for good]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = -1

[State 1041, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; run t: 90 ticks
[Statedef 1112]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1112, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1112, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1112, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1112, done]
type = SelfState
trigger1 = time = 90
value = 0
ctrl = 1

; run e, v: the one held moves itself while the hit shakes it
[Statedef 342]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 342, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 8
sparkno = -1
id = 77
p1stateno = 1042
p2stateno = 1113
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 342, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; run e, v: held anew on every tick, past the end of the shake
[Statedef 1042]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1042, held]
type = TargetBind
trigger1 = time = [2, 12]
pos = const240p(30.25), const240p(-20.5)

[State 1042, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; run e, v: PosAdd of its own on every tick
[Statedef 1113]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1113, moved]
type = PosAdd
trigger1 = gethitvar(isbound)
x = const240p(7)
y = const240p(-3)
ignorehitpause = 1

[State 1113, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1113, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1113, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1113, done]
type = SelfState
trigger1 = time = 40
value = 0
ctrl = 1

; run e, w: held behind one that the screen's edge stops
[Statedef 343]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 343, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1043
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 343, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; run e, w: past the edge on every tick; the offset has a third number
[Statedef 1043]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1043, past the edge]
type = PosSet
trigger1 = time = [1, 9]
x = const240p(200)

[State 1043, held]
type = TargetBind
trigger1 = time = [2, 9]
pos = const240p(-40), const240p(-20.5), const240p(4)

[State 1043, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; run e, x: the one held hits the holder, and moves itself in the pause of its own hit
[Statedef 344]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 344, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1044
p2stateno = 1114
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 344, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; run e, x: held for good
[Statedef 1044]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1044, held for good]
type = TargetBind
trigger1 = time = 2
pos = const240p(30.25), const240p(-20.5)
time = -1

[State 1044, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; run e, x: its own hit, and PosAdd in the pause of it
[Statedef 1114]
type = A
movetype = H
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 1114, its own hit]
type = HitDef
trigger1 = time = 4
attr = S, NA
damage = 5
hitflag = MAF
pausetime = 8, 0
sparkno = -1
id = 79
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 10
ground.velocity = 0
air.velocity = -2, -3

[State 1114, moved]
type = PosAdd
trigger1 = hitpausetime > 0
x = const240p(7)
y = const240p(-3)
ignorehitpause = 1

[State 1114, bound]
type = VarSet
trigger1 = 1
var(30) = gethitvar(isbound)

[State 1114, P2Dist x]
type = VarSet
trigger1 = 1
var(31) = floor(p2dist x * 100)

[State 1114, P2Dist y]
type = VarSet
trigger1 = 1
var(32) = floor(p2dist y * 100)

[State 1114, done]
type = SelfState
trigger1 = time = 40
value = 0
ctrl = 1

; run e, y: an offset left out, and one of one number, after one with two
[Statedef 345]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 345, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 10
hitflag = MAF
pausetime = 0, 0
sparkno = -1
id = 77
p1stateno = 1045
p2stateno = 1100
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 345, done]
type = ChangeState
trigger1 = time = 40
value = 0
ctrl = 1

; run e, y: neither pushes the other
[Statedef 1045]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1045, no push]
type = PlayerPush
trigger1 = 1
value = 0

[State 1045, both numbers]
type = TargetBind
trigger1 = time = [2, 4]
pos = const240p(30.25), const240p(-20.5)

[State 1045, none]
type = TargetBind
trigger1 = time = [5, 7]

[State 1045, x alone]
type = TargetBind
trigger1 = time = [8, 10]
pos = const240p(20)

[State 1045, done]
type = ChangeState
trigger1 = time = 45
value = 0
ctrl = 1

; the win pose
[Statedef 180]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0

; What both read and do on every tick, held or not
[Statedef -2]

[State -2, no bars]
type = AssertSpecial
trigger1 = 1
flag = nobardisplay

[State -2, run k]
type = VarSet
trigger1 = gametime < 20 && command = "a"
var(1) = 1

[State -2, run t]
type = VarSet
trigger1 = gametime < 20 && command = "b"
var(1) = 2

[State -2, run e]
type = VarSet
trigger1 = gametime < 20 && command = "c"
var(1) = 4

[State -2, bound]
type = VarSet
trigger1 = 1
var(20) = gethitvar(isbound)

[State -2, P2Dist x]
type = VarSet
trigger1 = 1
var(21) = floor(p2dist x * 100)

[State -2, P2Dist y]
type = VarSet
trigger1 = 1
var(22) = floor(p2dist y * 100)

[State -2, its targets]
type = VarSet
trigger1 = 1
var(23) = numtarget

[State -2, the state before]
type = VarSet
trigger1 = 1
var(24) = prevstateno

[State -2, the rounds after the first]
type = VarSet
trigger1 = roundno > 1
var(1) = 3

[State -2, the ticks of the fight]
type = VarSet
trigger1 = 1
var(50) = ifelse(roundstate = 2, var(50) + 1, 0)

[State -2, both back to their places]
type = PosSet
trigger1 = var(1) = 0 && gametime = 190
trigger2 = var(1) = 0 && gametime = 280
trigger3 = var(1) = 0 && gametime = 370
trigger4 = var(1) = 0 && gametime = 460
trigger5 = var(1) = 0 && gametime = 550
trigger6 = var(1) = 0 && gametime = 640
trigger7 = var(1) = 0 && gametime = 730
trigger8 = var(1) = 0 && gametime = 820
trigger9 = var(1) = 0 && gametime = 910
trigger10 = var(1) = 0 && gametime = 1000
trigger11 = var(1) = 0 && gametime = 1090
trigger12 = var(1) = 0 && gametime = 1180
trigger13 = var(1) = 0 && gametime = 1360
trigger14 = var(1) = 0 && gametime = 1450
trigger15 = var(1) = 0 && gametime = 1540
trigger16 = var(1) = 0 && gametime = 1630
trigger17 = var(1) = 0 && gametime = 1720
trigger18 = var(1) = 0 && gametime = 1900
trigger19 = var(1) = 0 && gametime = 1990
trigger20 = var(1) = 0 && gametime = 2080
trigger21 = var(1) = 0 && gametime = 2170
trigger22 = var(1) > 0 && var(50) = 16
trigger23 = var(1) = 4 && (var(50) = 106 || var(50) = 196 || var(50) = 286)
x = ifelse(teamside = 1, const240p(-60), const240p(60))
y = 0

[State -2, their life back]
type = LifeSet
trigger1 = var(1) = 0 && gametime = 190
trigger2 = var(1) = 0 && gametime = 280
trigger3 = var(1) = 0 && gametime = 370
trigger4 = var(1) = 0 && gametime = 460
trigger5 = var(1) = 0 && gametime = 550
trigger6 = var(1) = 0 && gametime = 640
trigger7 = var(1) = 0 && gametime = 730
trigger8 = var(1) = 0 && gametime = 820
trigger9 = var(1) = 0 && gametime = 910
trigger10 = var(1) = 0 && gametime = 1000
trigger11 = var(1) = 0 && gametime = 1090
trigger12 = var(1) = 0 && gametime = 1180
trigger13 = var(1) = 0 && gametime = 1360
trigger14 = var(1) = 0 && gametime = 1450
trigger15 = var(1) = 0 && gametime = 1540
trigger16 = var(1) = 0 && gametime = 1630
trigger17 = var(1) = 0 && gametime = 1720
trigger18 = var(1) = 0 && gametime = 1900
trigger19 = var(1) = 0 && gametime = 1990
trigger20 = var(1) = 0 && gametime = 2080
trigger21 = var(1) = 0 && gametime = 2170
value = 1000

[State -2, a]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 204
value = 310

[State -2, b]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 294
value = 311

[State -2, c]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 384
value = 312

[State -2, d]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 474
value = 313

[State -2, e]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 564
value = 314

[State -2, f]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 654
value = 315

[State -2, g]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 744
value = 316

[State -2, h]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 834
value = 317

[State -2, i]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 924
value = 318

[State -2, j]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 1014
value = 319

[State -2, k]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 1104
value = 320

[State -2, l]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 1194
value = 321

[State -2, m]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 1374
value = 322

[State -2, n]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 1464
value = 323

[State -2, o]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 2 && gametime = 1554
value = 324

[State -2, p]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1644
value = 325

[State -2, p: each binds the other]
type = TargetBind
trigger1 = var(1) = 0 && gametime = 1649
pos = const240p(30.25), const240p(-20.5)
time = -1

[State -2, q]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1734
value = ifelse(teamside = 1, 326, 325)

[State -2, r]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1914
value = ifelse(teamside = 1, 327, 325)

[State -2, r: the second sends the first on]
type = TargetState
trigger1 = var(1) = 0 && teamside = 2 && gametime = 1924
value = 1110

[State -2, s]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 2004
value = 328

[State -2, t]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 2094
value = 329

[State -2, u]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 2184
value = 330

[State -2, run k]
type = ChangeState
trigger1 = var(1) = 1 && teamside = 1 && roundno = 1 && var(50) = 30
value = 340

[State -2, run t]
type = ChangeState
trigger1 = var(1) = 2 && teamside = 1 && roundno = 1 && var(50) = 90
value = 341

[State -2, run e, v]
type = ChangeState
trigger1 = var(1) = 4 && teamside = 1 && var(50) = 30
value = 342

[State -2, run e, w]
type = ChangeState
trigger1 = var(1) = 4 && teamside = 1 && var(50) = 120
value = 343

[State -2, run e, x]
type = ChangeState
trigger1 = var(1) = 4 && teamside = 1 && var(50) = 210
value = 344

[State -2, run e, y]
type = ChangeState
trigger1 = var(1) = 4 && teamside = 1 && var(50) = 300
value = 345

[State -2, the second round]
type = ChangeState
trigger1 = var(1) > 0 && teamside = 1 && roundno = 2 && var(50) = 30
value = 313
