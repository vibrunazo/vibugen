; Probe 67 (oracle/probes/p67-pauses.md): the states vgpausea and vgpauseb share, each with its own copy, so that a trace's state
; owner says whose runs. 400 and on are the first player's, 500 and on the second's, 1100 and on the first's for the second. No state
; ends: state -2 puts both back before each case. Whoever walks does so to show on which ticks it is held.

; the second: it walks away
[Statedef 500]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = -1, 0

; the first: it walks forward
[Statedef 430]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

; a: a super pause of 20 whose caller moves for 5
[Statedef 400]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 400, 20, 5]
type = SuperPause
trigger1 = time = 3
time = 20
movetime = 5
anim = -1
p2defmul = 1

; b: a pause whose caller moves through all of it
[Statedef 401]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 401, 20, 20]
type = Pause
trigger1 = time = 3
time = 20
movetime = 20

; c: a pause with no time, and one whose move time is too long
[Statedef 402]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 402, no time]
type = Pause
trigger1 = time = 1
movetime = 3

[State 402, 12, 13]
type = Pause
trigger1 = time = 3
time = 12
movetime = 13

; d: a shorter one in place of the one that runs
[Statedef 403]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 403, 30, 10]
type = SuperPause
trigger1 = time = 3
time = 30
movetime = 10
anim = -1
p2defmul = 1

[State 403, 8, 3]
type = SuperPause
trigger1 = time = 8
time = 8
movetime = 3
anim = -1
p2defmul = 1

; e: a longer one, then one of time 0
[Statedef 404]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 404, 10, 8]
type = Pause
trigger1 = time = 3
time = 10
movetime = 8

[State 404, 20, 4]
type = Pause
trigger1 = time = 6
time = 20
movetime = 4

[State 404, 0]
type = Pause
trigger1 = time = 9
time = 0

; f: one of a negative time, in one that runs
[Statedef 405]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 405, 20, 10]
type = Pause
trigger1 = time = 3
time = 20
movetime = 10

[State 405, -5, 2]
type = Pause
trigger1 = time = 6
time = -5
movetime = 2

; g: two on one tick by one player, the shorter last
[Statedef 406]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 406, 20]
type = SuperPause
trigger1 = time = 3
time = 20
anim = -1
p2defmul = 1

[State 406, 6, 2]
type = SuperPause
trigger1 = time = 3
time = 6
movetime = 2
anim = -1
p2defmul = 1

; h: the same, the last of a negative time
[Statedef 407]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 407, 20, 5]
type = SuperPause
trigger1 = time = 3
time = 20
movetime = 5
anim = -1
p2defmul = 1

[State 407, -1]
type = SuperPause
trigger1 = time = 3
time = -1
anim = -1
p2defmul = 1

; i: both on one tick, the first runs first and asks for less
[Statedef 410]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 410, 10, 4]
type = SuperPause
trigger1 = time = 3
time = 10
movetime = 4
anim = -1
p2defmul = 1

; i, k: the second asks for more
[Statedef 510]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = -1, 0

[State 510, 16, 2]
type = SuperPause
trigger1 = time = 3
time = 16
movetime = 2
anim = -1
p2defmul = 1

; j: both on one tick, the first runs first and asks for more
[Statedef 411]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 411, 16, 2]
type = SuperPause
trigger1 = time = 3
time = 16
movetime = 2
anim = -1
p2defmul = 1

; j, l: the second asks for less
[Statedef 511]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = -1, 0

[State 511, 10, 4]
type = SuperPause
trigger1 = time = 3
time = 10
movetime = 4
anim = -1
p2defmul = 1

; k: as i, but the first runs last
[Statedef 412]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 412, 10, 4]
type = SuperPause
trigger1 = time = 3
time = 10
movetime = 4
anim = -1
p2defmul = 1

; l: as j, but the first runs last
[Statedef 413]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 413, 16, 2]
type = SuperPause
trigger1 = time = 3
time = 16
movetime = 2
anim = -1
p2defmul = 1

; m: a pause the second wipes out, and the move time that is left of it
[Statedef 414]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 414, 10, 4]
type = SuperPause
trigger1 = time = 3
time = 10
movetime = 4
anim = -1
p2defmul = 1

; m: more, then a negative time; later one of its own
[Statedef 512]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = -1, 0

[State 512, 20]
type = SuperPause
trigger1 = time = 3
time = 20
anim = -1
p2defmul = 1

[State 512, -1]
type = SuperPause
trigger1 = time = 3
time = -1
anim = -1
p2defmul = 1

[State 512, 8]
type = SuperPause
trigger1 = time = 10
time = 8
anim = -1
p2defmul = 1

; n: the throw
[Statedef 420]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 420, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 0
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 77
p1stateno = 421
p2stateno = 1120
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

; n: the first asks for 20
[Statedef 421]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 421, 20]
type = SuperPause
trigger1 = time = 3
time = 20
anim = -1
p2defmul = 1

; n: the second, in the first's state, asks for less on the same tick
[Statedef 1120]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 1, 0

[State 1120, 6, 4]
type = SuperPause
trigger1 = time = 3
time = 6
movetime = 4
anim = -1
p2defmul = 1

; o: the first asks for 20
[Statedef 422]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 422, 20]
type = SuperPause
trigger1 = time = 3
time = 20
anim = -1
p2defmul = 1

; o: the second, in a state of its own, asks for less on the same tick
[Statedef 522]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = -1, 0

[State 522, 6, 4]
type = SuperPause
trigger1 = time = 3
time = 6
movetime = 4
anim = -1
p2defmul = 1

; p: a caller in move type H
[Statedef 523]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = -1, 0

[State 523, 10, 5]
type = Pause
trigger1 = time = 3
time = 10
movetime = 5

; q: both kinds on one tick, the move time the super pause's
[Statedef 431]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 431, 12]
type = Pause
trigger1 = time = 3
time = 12

[State 431, 8, 3]
type = SuperPause
trigger1 = time = 3
time = 8
movetime = 3
anim = -1
p2defmul = 1

; r: both kinds on one tick, the move time the pause's
[Statedef 432]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 432, 12, 3]
type = Pause
trigger1 = time = 3
time = 12
movetime = 3

[State 432, 8]
type = SuperPause
trigger1 = time = 3
time = 8
anim = -1
p2defmul = 1

; s: the second is hit in a pause, and shaken for 10
[Statedef 440]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 440, 40, 25]
type = Pause
trigger1 = time = 3
time = 40
movetime = 25

[State 440, the hit]
type = HitDef
trigger1 = time = 8
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 4, 10
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

; t: hit twice in a pause, and not shaken
[Statedef 441]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 441, 40, 25]
type = Pause
trigger1 = time = 3
time = 40
movetime = 25

[State 441, the hit]
type = HitDef
trigger1 = time = 8
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 441, the second]
type = HitDef
trigger1 = time = 14
attr = S, NA
damage = 60
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 78
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

; u: hit in a pause into a state that calls a super pause
[Statedef 442]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 442, 40, 30]
type = Pause
trigger1 = time = 3
time = 40
movetime = 30

[State 442, the hit]
type = HitDef
trigger1 = time = 8
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 0, 8
sparkno = -1
guard.sparkno = -1
id = 77
p2stateno = 1121
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

; u: the second's super pause, inside the first's pause
[Statedef 1121]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 1, 0

[State 1121, 12, 6]
type = SuperPause
trigger1 = time = 3
time = 12
movetime = 6
anim = -1
p2defmul = 1

; v: p2defmul on one already hit; two on one tick
[Statedef 443]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 443, 60]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 60
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

[State 443, 1.5, not written]
type = SuperPause
trigger1 = time = 5
time = 2
anim = -1

[State 443, 60 again]
type = HitDef
trigger1 = time = 10
attr = S, NA
damage = 60
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 78
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

[State 443, 2]
type = SuperPause
trigger1 = time = 14
time = 1
anim = -1
p2defmul = 2

[State 443, 1.25]
type = SuperPause
trigger1 = time = 14
time = 1
anim = -1
p2defmul = 1.25

[State 443, 60, the third]
type = HitDef
trigger1 = time = 20
attr = S, NA
damage = 60
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 79
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

; w: p2defmul on the tick of the first hit; 0; and gone after the hit
[Statedef 444]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 444, 60]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 60
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

[State 444, not written]
type = SuperPause
trigger1 = time = 0
time = 2
anim = -1

[State 444, 60 again]
type = HitDef
trigger1 = time = 6
attr = S, NA
damage = 60
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 78
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

[State 444, 0]
type = SuperPause
trigger1 = time = 10
time = 1
anim = -1
p2defmul = 0

[State 444, 60, the third]
type = HitDef
trigger1 = time = 14
attr = S, NA
damage = 60
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 79
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

[State 444, 60, after it stood up]
type = HitDef
trigger1 = time = 90
attr = S, NA
damage = 60
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 80
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

; x, z, D: an attack that stays out
[Statedef 550]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 550, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 2, 6
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

; y: an attack that stays out, moves, and holds what it hits for 8 ticks
[Statedef 556]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 1, 0

[State 556, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 2, 6
sparkno = -1
guard.sparkno = -1
id = 77
snap = const240p(60), 0, 0, 8
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

; x: the caller walks into it, and cannot be hit
[Statedef 450]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 450, far]
type = PosSet
trigger1 = time = 0
x = const240p(-100)

[State 450, nearer]
type = VelSet
trigger1 = time = 4
x = const240p(5)

[State 450, near]
type = VelSet
trigger1 = time = 10
x = 0

[State 450, 20, 20]
type = SuperPause
trigger1 = time = 3
time = 20
movetime = 20
anim = -1
p2defmul = 1

; y: the same, unhittable = 0
[Statedef 451]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 451, far]
type = PosSet
trigger1 = time = 0
x = const240p(-100)

[State 451, nearer]
type = VelSet
trigger1 = time = 4
x = const240p(5)

[State 451, near]
type = VelSet
trigger1 = time = 10
x = 0

[State 451, 20, 20]
type = SuperPause
trigger1 = time = 3
time = 20
movetime = 20
anim = -1
p2defmul = 1
unhittable = 0

; z: the same as x, and a super pause of time 0 on time 8
[Statedef 452]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 452, far]
type = PosSet
trigger1 = time = 0
x = const240p(-100)

[State 452, nearer]
type = VelSet
trigger1 = time = 4
x = const240p(5)

[State 452, near]
type = VelSet
trigger1 = time = 10
x = 0

[State 452, 20, 20]
type = SuperPause
trigger1 = time = 3
time = 20
movetime = 20
anim = -1
p2defmul = 1

[State 452, 0]
type = SuperPause
trigger1 = time = 8
time = 0
anim = -1
p2defmul = 1

; A, B: a pause, and then an attack
[Statedef 453]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 453, 30, 20]
type = Pause
trigger1 = time = 3
time = 30
movetime = 20

[State 453, attacks]
type = ChangeState
trigger1 = time = 6
value = 454

; A, B: the attack
[Statedef 454]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 454, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 4, 6
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

; C, D: it guards, and cannot be hit for 8 ticks
[Statedef 460]
type = S
movetype = I
physics = N
anim = 0
ctrl = 1
velset = 0, 0

[State 460, not yet]
type = NotHitBy
trigger1 = time = 0
value = SCA
time = 8

; C: an attack that cannot be guarded, for as long as it is asserted
[Statedef 551]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 551, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 2, 6
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 551, unguardable]
type = AssertSpecial
trigger1 = 1
flag = unguardable

; G: endcmdbuftime 5
[Statedef 480]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 480, 20]
type = SuperPause
trigger1 = time = 3
time = 20
anim = -1
p2defmul = 1
endcmdbuftime = 5

; H: none
[Statedef 481]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 481, 20]
type = SuperPause
trigger1 = time = 3
time = 20
anim = -1
p2defmul = 1

; I: endcmdbuftime 5, and the second's 15
[Statedef 482]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 482, 20]
type = SuperPause
trigger1 = time = 3
time = 20
anim = -1
p2defmul = 1
endcmdbuftime = 5

; I: a shorter one, whose endcmdbuftime is longer
[Statedef 554]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 554, 10]
type = SuperPause
trigger1 = time = 3
time = 10
anim = -1
p2defmul = 1
endcmdbuftime = 15

; J: an endcmdbuftime longer than the pause
[Statedef 483]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 483, 20]
type = Pause
trigger1 = time = 3
time = 20
endcmdbuftime = 25

; K: a pause's endcmdbuftime
[Statedef 484]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 484, 20]
type = Pause
trigger1 = time = 3
time = 20
endcmdbuftime = 5

; L: the caller goes to the other side
[Statedef 485]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 485, 20, 10]
type = SuperPause
trigger1 = time = 3
time = 20
movetime = 10
anim = -1
p2defmul = 1

[State 485, behind]
type = PosSet
trigger1 = time = 6
x = const240p(120)

; M: a pause in its own hit pause
[Statedef 486]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 486, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 8, 12
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 486, 6]
type = Pause
trigger1 = hitpausetime = 5
time = 6
ignorehitpause = 1

; N: the same with a move time, which waits for the end of the hit pause
[Statedef 487]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 487, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 8, 12
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 487, 12, 3]
type = Pause
trigger1 = hitpausetime = 5
time = 12
movetime = 3
ignorehitpause = 1

; O: the throw
[Statedef 488]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 488, the throw]
type = HitDef
trigger1 = time = 0
attr = S, NT
damage = 0
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 77
p1stateno = 489
p2stateno = 1122
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

; O: held so near that the two push each other, and then a pause
[Statedef 489]
type = S
movetype = A
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 489, no push]
type = PlayerPush
trigger1 = time < 6
trigger2 = time > 11
value = 0

[State 489, held for good]
type = TargetBind
trigger1 = time = 2
time = -1
pos = const240p(5), 0

[State 489, 12]
type = Pause
trigger1 = time = 8
time = 12

; O: the one held
[Statedef 1122]
type = A
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

; Q: a super pause of 1, 1 on every tick
[Statedef 490]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 1.5, 0

[State 490, 1, 1]
type = SuperPause
trigger1 = time >= 3 && var(3) < 15
time = 1
movetime = 1
anim = -1
p2defmul = 1

; R: HitAdd, with a target and with none
[Statedef 491]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 491, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

[State 491, 3]
type = HitAdd
trigger1 = time = 3
value = 3

[State 491, -1]
type = HitAdd
trigger1 = time = 5
value = -1

[State 491, 0]
type = HitAdd
trigger1 = time = 7
value = 0

[State 491, 4]
type = HitAdd
trigger1 = time = 70
value = 4

; S: what a super pause shows and plays
[Statedef 492]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 492, as it is when little is written]
type = SuperPause
trigger1 = time = 3
pos = const240p(40), const240p(-50)
sound = S1, 1
poweradd = 250

[State 492, an action of its own, a common sound]
type = SuperPause
trigger1 = time = 4
time = 4
anim = S5
p2defmul = 1
sound = 20, 0
poweradd = -50

; T: the attack comes late in the pause
[Statedef 493]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 493, 30, 28]
type = Pause
trigger1 = time = 3
time = 30
movetime = 28

[State 493, the hit]
type = HitDef
trigger1 = time = 20
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

; T: it cannot be hit for 10 ticks
[Statedef 555]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 555, not yet]
type = NotHitBy
trigger1 = time = 2
value = SCA
time = 10

; E, F: at the edge
[Statedef 552]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 552, at the edge of the stage]
type = PosSet
trigger1 = time < 60
x = const240p(300)

; E: a super pause while the corner pushes it back
[Statedef 470]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 470, at the edge of the stage]
type = PosSet
trigger1 = time < 60
x = const240p(72)

[State 470, the hit]
type = HitDef
trigger1 = time = 62
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 77
ground.cornerpush.veloff = -6
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 470, 10, 10]
type = SuperPause
trigger1 = time = 64
time = 10
movetime = 10
anim = -1
p2defmul = 1

; F: a pause while the corner pushes it back
[Statedef 471]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 471, at the edge of the stage]
type = PosSet
trigger1 = time < 60
x = const240p(72)

[State 471, the hit]
type = HitDef
trigger1 = time = 62
attr = S, NA
damage = 40
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 77
ground.cornerpush.veloff = -6
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 471, 10, 10]
type = Pause
trigger1 = time = 64
time = 10
movetime = 10

; run t: the first round, a pause with p2defmul between two hits
[Statedef 495]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 495, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 10
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

[State 495, p2defmul 4]
type = SuperPause
trigger1 = time = 5
time = 2
anim = -1
p2defmul = 4

[State 495, the last]
type = HitDef
trigger1 = time = 10
attr = S, NA
damage = 9000
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 78
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 495, back]
type = ChangeState
trigger1 = time = 60
value = 0
ctrl = 1

; run t: the second round, the last hit in a pause
[Statedef 496]
type = S
movetype = A
physics = N
anim = 201
ctrl = 0
velset = 0, 0

[State 496, the hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 60
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 77
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = 0
air.velocity = -2, -3

[State 496, 20, 20]
type = Pause
trigger1 = time = 5
time = 20
movetime = 20

[State 496, the last]
type = HitDef
trigger1 = time = 8
attr = S, NA
damage = 9000
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
guard.sparkno = -1
id = 78
getpower = 0, 0
givepower = 0, 0
ground.type = high
ground.slidetime = 40
ground.hittime = 30
ground.velocity = -4
air.velocity = -2, -3

[State 496, back]
type = ChangeState
trigger1 = time = 60
value = 0
ctrl = 1

; run u, U: a pause called on the last tick of the second's first picture
[Statedef 497]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 497, 10 apart]
type = PosSet
trigger1 = time = 0
x = ifelse(teamside = 1, const240p(-5), const240p(5)) - camerapos x

[State 497, 12]
type = Pause
trigger1 = time = 9
time = 12

; run u, V: the same a tick later
[Statedef 498]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 498, 10 apart]
type = PosSet
trigger1 = time = 0
x = ifelse(teamside = 1, const240p(-5), const240p(5)) - camerapos x

[State 498, 12]
type = Pause
trigger1 = time = 10
time = 12

; run u: the second, whose first picture has its box out of reach
[Statedef 560]
type = S
movetype = I
physics = N
anim = 7
ctrl = 0
velset = 0, 0

[State 560, 10 apart]
type = PosSet
trigger1 = time = 0
x = ifelse(teamside = 1, const240p(-5), const240p(5)) - camerapos x

; run v, W: a pause whose caller moves, and comes near the held one in the middle of it
[Statedef 499]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 499, far]
type = PosSet
trigger1 = time = 0
x = const240p(-100) - camerapos x

[State 499, 12, moving]
type = Pause
trigger1 = time = 9
time = 12
movetime = 12

[State 499, 10 apart]
type = PosSet
trigger1 = time = 14
x = const240p(-5) - camerapos x

[State 499, the other's way to its edge, less the width it has there]
type = VarSet
trigger1 = 1
var(26) = enemynear, backedgebodydist

; run v, W: the second, wider by 20 each way on each of its turns
[Statedef 561]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 561, its place]
type = PosSet
trigger1 = time = 0
x = const240p(5) - camerapos x

[State 561, wider]
type = Width
trigger1 = 1
value = const240p(20), const240p(20)

; the win pose
[Statedef 180]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0

; run v: the two states that run on a tick a character is held too, IKEMEN GO's own
[Statedef -4]

[State -4, run v]
type = VarAdd
trigger1 = var(1) = 4
var(27) = 1

[Statedef +1]

[State +1, run v]
type = VarAdd
trigger1 = var(1) = 4
var(28) = 1

; What both read and do on every tick they are not held
[Statedef -2]

[State -2, no bars]
type = AssertSpecial
trigger1 = 1
flag = nobardisplay

[State -2, run u]
type = VarSet
trigger1 = gametime < 20 && command = "a"
var(1) = 3

[State -2, run v]
type = VarSet
trigger1 = gametime < 20 && command = "c"
var(1) = 4

[State -2, run t]
type = VarSet
trigger1 = gametime < 20 && command = "b"
trigger2 = roundno = 2
var(1) = 2

[State -2, its turns]
type = VarSet
trigger1 = 1
var(50) = var(50) + 1
ignorehitpause = 1

[State -2, a]
type = VarSet
trigger1 = 1
var(20) = command = "a"
ignorehitpause = 1

[State -2, HitCount]
type = VarSet
trigger1 = 1
var(21) = hitcount
ignorehitpause = 1

[State -2, UniqHitCount]
type = VarSet
trigger1 = 1
var(22) = uniqhitcount
ignorehitpause = 1

[State -2, its explods]
type = VarSet
trigger1 = 1
var(23) = numexplod
ignorehitpause = 1

[State -2, the state before]
type = VarSet
trigger1 = 1
var(24) = prevstateno
ignorehitpause = 1

[State -2, is it held]
type = VarSet
trigger1 = 1
var(25) = gethitvar(isbound)
ignorehitpause = 1

[State -2, the fight's turns]
type = VarSet
trigger1 = 1
var(51) = ifelse(roundstate = 2, var(51) + 1, 0)

[State -2, a case's ticks, for Q]
type = VarSet
trigger1 = 1
var(3) = gametime - 2864

[State -2, both back to their places]
type = PosSet
trigger1 = var(1) = 0 && gametime = 190
trigger2 = var(1) = 0 && gametime = 250
trigger3 = var(1) = 0 && gametime = 310
trigger4 = var(1) = 0 && gametime = 360
trigger5 = var(1) = 0 && gametime = 410
trigger6 = var(1) = 0 && gametime = 460
trigger7 = var(1) = 0 && gametime = 510
trigger8 = var(1) = 0 && gametime = 550
trigger9 = var(1) = 0 && gametime = 590
trigger10 = var(1) = 0 && gametime = 640
trigger11 = var(1) = 0 && gametime = 690
trigger12 = var(1) = 0 && gametime = 740
trigger13 = var(1) = 0 && gametime = 790
trigger14 = var(1) = 0 && gametime = 840
trigger15 = var(1) = 0 && gametime = 890
trigger16 = var(1) = 0 && gametime = 940
trigger17 = var(1) = 0 && gametime = 990
trigger18 = var(1) = 0 && gametime = 1050
trigger19 = var(1) = 0 && gametime = 1110
trigger20 = var(1) = 0 && gametime = 1220
trigger21 = var(1) = 0 && gametime = 1330
trigger22 = var(1) = 0 && gametime = 1450
trigger23 = var(1) = 0 && gametime = 1560
trigger24 = var(1) = 0 && gametime = 1690
trigger25 = var(1) = 0 && gametime = 1770
trigger26 = var(1) = 0 && gametime = 1860
trigger27 = var(1) = 0 && gametime = 1940
trigger28 = var(1) = 0 && gametime = 2020
trigger29 = var(1) = 0 && gametime = 2100
trigger30 = var(1) = 0 && gametime = 2180
trigger31 = var(1) = 0 && gametime = 2260
trigger32 = var(1) = 0 && gametime = 2310
trigger33 = var(1) = 0 && gametime = 2360
trigger34 = var(1) = 0 && gametime = 2410
trigger35 = var(1) = 0 && gametime = 2460
trigger36 = var(1) = 0 && gametime = 2510
trigger37 = var(1) = 0 && gametime = 2570
trigger38 = var(1) = 0 && gametime = 2650
trigger39 = var(1) = 0 && gametime = 2740
trigger40 = var(1) = 0 && gametime = 2800
trigger41 = var(1) = 0 && gametime = 2850
trigger42 = var(1) = 0 && gametime = 2900
trigger43 = var(1) = 0 && gametime = 3000
trigger44 = var(1) = 0 && gametime = 3080
trigger45 = var(1) = 0 && gametime = 3170
trigger46 = var(1) = 0 && gametime = 3300
x = ifelse(teamside = 1, const240p(-60), const240p(60)) - camerapos x
y = 0

[State -2, their life back]
type = LifeSet
trigger1 = var(1) = 0 && gametime = 190
trigger2 = var(1) = 0 && gametime = 250
trigger3 = var(1) = 0 && gametime = 310
trigger4 = var(1) = 0 && gametime = 360
trigger5 = var(1) = 0 && gametime = 410
trigger6 = var(1) = 0 && gametime = 460
trigger7 = var(1) = 0 && gametime = 510
trigger8 = var(1) = 0 && gametime = 550
trigger9 = var(1) = 0 && gametime = 590
trigger10 = var(1) = 0 && gametime = 640
trigger11 = var(1) = 0 && gametime = 690
trigger12 = var(1) = 0 && gametime = 740
trigger13 = var(1) = 0 && gametime = 790
trigger14 = var(1) = 0 && gametime = 840
trigger15 = var(1) = 0 && gametime = 890
trigger16 = var(1) = 0 && gametime = 940
trigger17 = var(1) = 0 && gametime = 990
trigger18 = var(1) = 0 && gametime = 1050
trigger19 = var(1) = 0 && gametime = 1110
trigger20 = var(1) = 0 && gametime = 1220
trigger21 = var(1) = 0 && gametime = 1330
trigger22 = var(1) = 0 && gametime = 1450
trigger23 = var(1) = 0 && gametime = 1560
trigger24 = var(1) = 0 && gametime = 1690
trigger25 = var(1) = 0 && gametime = 1770
trigger26 = var(1) = 0 && gametime = 1860
trigger27 = var(1) = 0 && gametime = 1940
trigger28 = var(1) = 0 && gametime = 2020
trigger29 = var(1) = 0 && gametime = 2100
trigger30 = var(1) = 0 && gametime = 2180
trigger31 = var(1) = 0 && gametime = 2260
trigger32 = var(1) = 0 && gametime = 2310
trigger33 = var(1) = 0 && gametime = 2360
trigger34 = var(1) = 0 && gametime = 2410
trigger35 = var(1) = 0 && gametime = 2460
trigger36 = var(1) = 0 && gametime = 2510
trigger37 = var(1) = 0 && gametime = 2570
trigger38 = var(1) = 0 && gametime = 2650
trigger39 = var(1) = 0 && gametime = 2740
trigger40 = var(1) = 0 && gametime = 2800
trigger41 = var(1) = 0 && gametime = 2850
trigger42 = var(1) = 0 && gametime = 2900
trigger43 = var(1) = 0 && gametime = 3000
trigger44 = var(1) = 0 && gametime = 3080
trigger45 = var(1) = 0 && gametime = 3170
trigger46 = var(1) = 0 && gametime = 3300
value = 1000

[State -2, both back to state 0]
type = SelfState
trigger1 = var(1) = 0 && gametime = 190
trigger2 = var(1) = 0 && gametime = 250
trigger3 = var(1) = 0 && gametime = 310
trigger4 = var(1) = 0 && gametime = 360
trigger5 = var(1) = 0 && gametime = 410
trigger6 = var(1) = 0 && gametime = 460
trigger7 = var(1) = 0 && gametime = 510
trigger8 = var(1) = 0 && gametime = 550
trigger9 = var(1) = 0 && gametime = 590
trigger10 = var(1) = 0 && gametime = 640
trigger11 = var(1) = 0 && gametime = 690
trigger12 = var(1) = 0 && gametime = 740
trigger13 = var(1) = 0 && gametime = 790
trigger14 = var(1) = 0 && gametime = 840
trigger15 = var(1) = 0 && gametime = 890
trigger16 = var(1) = 0 && gametime = 940
trigger17 = var(1) = 0 && gametime = 990
trigger18 = var(1) = 0 && gametime = 1050
trigger19 = var(1) = 0 && gametime = 1110
trigger20 = var(1) = 0 && gametime = 1220
trigger21 = var(1) = 0 && gametime = 1330
trigger22 = var(1) = 0 && gametime = 1450
trigger23 = var(1) = 0 && gametime = 1560
trigger24 = var(1) = 0 && gametime = 1690
trigger25 = var(1) = 0 && gametime = 1770
trigger26 = var(1) = 0 && gametime = 1860
trigger27 = var(1) = 0 && gametime = 1940
trigger28 = var(1) = 0 && gametime = 2020
trigger29 = var(1) = 0 && gametime = 2100
trigger30 = var(1) = 0 && gametime = 2180
trigger31 = var(1) = 0 && gametime = 2260
trigger32 = var(1) = 0 && gametime = 2310
trigger33 = var(1) = 0 && gametime = 2360
trigger34 = var(1) = 0 && gametime = 2410
trigger35 = var(1) = 0 && gametime = 2460
trigger36 = var(1) = 0 && gametime = 2510
trigger37 = var(1) = 0 && gametime = 2570
trigger38 = var(1) = 0 && gametime = 2650
trigger39 = var(1) = 0 && gametime = 2740
trigger40 = var(1) = 0 && gametime = 2800
trigger41 = var(1) = 0 && gametime = 2850
trigger42 = var(1) = 0 && gametime = 2900
trigger43 = var(1) = 0 && gametime = 3000
trigger44 = var(1) = 0 && gametime = 3080
trigger45 = var(1) = 0 && gametime = 3170
trigger46 = var(1) = 0 && gametime = 3300
value = 0
ctrl = 1

[State -2, both back to their places]
type = PosSet
trigger1 = var(1) = 0 && gametime = 199
trigger2 = var(1) = 0 && gametime = 259
trigger3 = var(1) = 0 && gametime = 319
trigger4 = var(1) = 0 && gametime = 369
trigger5 = var(1) = 0 && gametime = 419
trigger6 = var(1) = 0 && gametime = 469
trigger7 = var(1) = 0 && gametime = 519
trigger8 = var(1) = 0 && gametime = 559
trigger9 = var(1) = 0 && gametime = 599
trigger10 = var(1) = 0 && gametime = 649
trigger11 = var(1) = 0 && gametime = 699
trigger12 = var(1) = 0 && gametime = 749
trigger13 = var(1) = 0 && gametime = 799
trigger14 = var(1) = 0 && gametime = 849
trigger15 = var(1) = 0 && gametime = 899
trigger16 = var(1) = 0 && gametime = 949
trigger17 = var(1) = 0 && gametime = 999
trigger18 = var(1) = 0 && gametime = 1059
trigger19 = var(1) = 0 && gametime = 1119
trigger20 = var(1) = 0 && gametime = 1229
trigger21 = var(1) = 0 && gametime = 1339
trigger22 = var(1) = 0 && gametime = 1459
trigger23 = var(1) = 0 && gametime = 1569
trigger24 = var(1) = 0 && gametime = 1699
trigger25 = var(1) = 0 && gametime = 1779
trigger26 = var(1) = 0 && gametime = 1869
trigger27 = var(1) = 0 && gametime = 1949
trigger28 = var(1) = 0 && gametime = 2029
trigger29 = var(1) = 0 && gametime = 2109
trigger30 = var(1) = 0 && gametime = 2189
trigger31 = var(1) = 0 && gametime = 2269
trigger32 = var(1) = 0 && gametime = 2319
trigger33 = var(1) = 0 && gametime = 2369
trigger34 = var(1) = 0 && gametime = 2419
trigger35 = var(1) = 0 && gametime = 2469
trigger36 = var(1) = 0 && gametime = 2519
trigger37 = var(1) = 0 && gametime = 2579
trigger38 = var(1) = 0 && gametime = 2659
trigger39 = var(1) = 0 && gametime = 2749
trigger40 = var(1) = 0 && gametime = 2809
trigger41 = var(1) = 0 && gametime = 2859
trigger42 = var(1) = 0 && gametime = 2909
trigger43 = var(1) = 0 && gametime = 3009
trigger44 = var(1) = 0 && gametime = 3089
trigger45 = var(1) = 0 && gametime = 3179
trigger46 = var(1) = 0 && gametime = 3309
x = ifelse(teamside = 1, const240p(-60), const240p(60)) - camerapos x
y = 0

[State -2, a]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 204
value = ifelse(teamside = 1, 400, 500)

[State -2, b]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 264
value = ifelse(teamside = 1, 401, 500)

[State -2, c]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 324
value = ifelse(teamside = 1, 402, 500)

[State -2, d]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 374
value = ifelse(teamside = 1, 403, 500)

[State -2, e]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 424
value = ifelse(teamside = 1, 404, 500)

[State -2, f]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 474
value = ifelse(teamside = 1, 405, 500)

[State -2, g]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 524
value = ifelse(teamside = 1, 406, 500)

[State -2, h]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 564
value = ifelse(teamside = 1, 407, 500)

[State -2, i]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 604
value = ifelse(teamside = 1, 410, 510)

[State -2, j]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 654
value = ifelse(teamside = 1, 411, 511)

[State -2, k]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 704
value = ifelse(teamside = 1, 412, 510)

[State -2, l]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 754
value = ifelse(teamside = 1, 413, 511)

[State -2, m]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 804
value = ifelse(teamside = 1, 414, 512)

[State -2, n]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 854
value = ifelse(teamside = 1, 420, 500)

[State -2, o]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 904
value = ifelse(teamside = 1, 422, 522)

[State -2, p]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 954
value = ifelse(teamside = 1, 430, 523)

[State -2, q]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1004
value = ifelse(teamside = 1, 431, 500)

[State -2, r]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1064
value = ifelse(teamside = 1, 432, 500)

[State -2, s]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1124
value = ifelse(teamside = 1, 440, 500)

[State -2, t]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1234
value = ifelse(teamside = 1, 441, 500)

[State -2, u]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1344
value = ifelse(teamside = 1, 442, 500)

[State -2, v]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1464
value = ifelse(teamside = 1, 443, 500)

[State -2, w]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1574
value = ifelse(teamside = 1, 444, 500)

[State -2, x]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1704
value = ifelse(teamside = 1, 450, 550)

[State -2, y]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1784
value = ifelse(teamside = 1, 451, 556)

[State -2, z]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 1874
value = ifelse(teamside = 1, 452, 550)

[State -2, A]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 1954
value = 453

[State -2, B]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 2034
value = 453

[State -2, C]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 2114
value = ifelse(teamside = 1, 460, 551)

[State -2, D]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 2194
value = ifelse(teamside = 1, 460, 550)

[State -2, G]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 2274
value = 480

[State -2, H]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 2324
value = 481

[State -2, I]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 2374
value = ifelse(teamside = 1, 482, 554)

[State -2, J]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 2424
value = 483

[State -2, K]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 2474
value = 484

[State -2, L]
type = ChangeState
trigger1 = var(1) = 0 && teamside = 1 && gametime = 2524
value = 485

[State -2, M]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 2584
value = ifelse(teamside = 1, 486, 500)

[State -2, N]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 2664
value = ifelse(teamside = 1, 487, 500)

[State -2, O]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 2754
value = ifelse(teamside = 1, 488, 500)

[State -2, P]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 2814
value = ifelse(teamside = 1, 430, 500)

[State -2, Q]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 2864
value = ifelse(teamside = 1, 490, 500)

[State -2, R]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 2914
value = ifelse(teamside = 1, 491, 500)

[State -2, S]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 3014
value = ifelse(teamside = 1, 492, 500)

[State -2, T]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 3094
value = ifelse(teamside = 1, 493, 555)

[State -2, E]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 3184
value = ifelse(teamside = 1, 470, 552)

[State -2, F]
type = ChangeState
trigger1 = var(1) = 0 && gametime = 3314
value = ifelse(teamside = 1, 471, 552)

[State -2, B: no guard]
type = AssertSpecial
trigger1 = var(1) = 0 && teamside = 2 && gametime = [2031, 2037]
flag = nostandguard

[State -2, C: the pause]
type = Pause
trigger1 = var(1) = 0 && teamside = 1 && gametime = 2117
time = 20
movetime = 20

[State -2, D: the pause]
type = Pause
trigger1 = var(1) = 0 && teamside = 1 && gametime = 2197
time = 20
movetime = 20

[State -2, P: a pause of 1, over and over]
type = Pause
trigger1 = var(1) = 0 && teamside = 2 && gametime = [2817, 2834]
time = 1
ignorehitpause = 1

[State -2, run t: the first round]
type = ChangeState
trigger1 = var(1) = 2 && teamside = 1 && roundno = 1 && var(51) = 30
value = 495

[State -2, run t: after the last hit]
type = VarSet
trigger1 = var(1) = 2
var(52) = ifelse(roundno = 1 && (roundstate = [3, 4]), var(52) + 1, 0)

[State -2, run t: the round is held]
type = AssertSpecial
trigger1 = var(1) = 2 && teamside = 1 && var(52) > 0
flag = roundnotover

[State -2, run t: the one that holds it is held]
type = SuperPause
trigger1 = var(1) = 2 && teamside = 1 && var(52) = 400
time = 600
anim = -1
p2defmul = 1

[State -2, run t: the second round]
type = ChangeState
trigger1 = var(1) = 2 && teamside = 1 && roundno = 2 && var(51) = 30
value = 496

[State -2, run u, U]
type = ChangeState
trigger1 = var(1) = 3 && gametime = 204
value = ifelse(teamside = 1, 497, 560)

[State -2, run u, V]
type = ChangeState
trigger1 = var(1) = 3 && gametime = 264
value = ifelse(teamside = 1, 498, 560)

[State -2, run v, W]
type = ChangeState
trigger1 = var(1) = 4 && gametime = 204
value = ifelse(teamside = 1, 499, 561)

[State -2, run v, N]
type = ChangeState
trigger1 = var(1) = 4 && gametime = 264
value = ifelse(teamside = 1, 498, 560)
