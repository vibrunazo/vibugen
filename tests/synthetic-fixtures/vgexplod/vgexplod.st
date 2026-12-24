; Probe 69 (oracle/probes/p69-explods.md): the states vgexploda and vgexplodb share, each with its own copy, so that a trace's
; state owner says whose runs. 400 and on are the first player's, 500 and on the second's, 1100 and on the first's for the second.
; Action 30 never ends, 31 ends after 6 ticks; the first alone has an action 77, the second alone a 78.

; the second, when it has nothing to do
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

; the first, when it has nothing to do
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

; A: ids given and not, and RemoveExplod
[Statedef 400]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 400, no id]
type = Explod
trigger1 = time = 0
anim = 30
removetime = -1

[State 400, 3]
type = Explod
trigger1 = time = 0
id = 3
anim = 30
removetime = -1

[State 400, below 0]
type = Explod
trigger1 = time = 0
id = -5
anim = 30
removetime = -1

[State 400, 3]
type = RemoveExplod
trigger1 = time = 5
id = 3

[State 400, none has it]
type = RemoveExplod
trigger1 = time = 8
id = 9

[State 400, ends by itself]
type = Explod
trigger1 = time = 9
anim = 31
id = 4

[State 400, below 0]
type = RemoveExplod
trigger1 = time = 10
id = -5

[State 400, two]
type = Explod
trigger1 = time = 12
id = 0
anim = 30
removetime = -1

[State 400, two]
type = Explod
trigger1 = time = 12
id = 6
anim = 30
removetime = -1

[State 400, no id]
type = RemoveExplod
trigger1 = time = 14

[State 400, before]
type = Explod
trigger1 = time = 16
id = 6
anim = 30
removetime = -1

[State 400, on the same tick]
type = RemoveExplod
trigger1 = time = 16
id = 6

[State 400, after]
type = Explod
trigger1 = time = 16
id = 6
anim = 30
removetime = -1

[State 400, the last]
type = RemoveExplod
trigger1 = time = 18
id = 6

; B: removetime
[Statedef 401]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 401, 0]
type = Explod
trigger1 = time = 0
id = 1
anim = 31
removetime = 0

[State 401, 1]
type = Explod
trigger1 = time = 0
id = 2
anim = 31
removetime = 1

[State 401, 5]
type = Explod
trigger1 = time = 0
id = 3
anim = 31
removetime = 5

[State 401, -1]
type = Explod
trigger1 = time = 0
id = 4
anim = 31
removetime = -1

[State 401, -2]
type = Explod
trigger1 = time = 0
id = 5
anim = 31
removetime = -2

[State 401, -3]
type = Explod
trigger1 = time = 0
id = 6
anim = 31
removetime = -3

[State 401, left out, an action that never ends]
type = Explod
trigger1 = time = 0
id = 7
anim = 30

[State 401, left out]
type = Explod
trigger1 = time = 3
id = 8
anim = 31

[State 401, all]
type = RemoveExplod
trigger1 = time = 20

; C: an action that does not exist, a prefix, and what random draws
[Statedef 402]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 402, none of its own]
type = Explod
trigger1 = time = 0
id = 1
anim = 9999
removetime = -1

[State 402, beside it]
type = Explod
trigger1 = time = 0
id = 2
anim = 30
removetime = -1

[State 402, none in common]
type = Explod
trigger1 = time = 2
id = 1
anim = F9999
removetime = -1

[State 402, a common one]
type = Explod
trigger1 = time = 2
id = 3
anim = F3
removetime = 4

[State 402, its own, by prefix]
type = Explod
trigger1 = time = 2
id = 4
anim = S77
removetime = 4

[State 402, two axes]
type = Explod
trigger1 = time = 5
id = 5
anim = 30
removetime = 3
random = 40, 20

[State 402, one axis]
type = Explod
trigger1 = time = 7
id = 5
anim = 30
removetime = 3
random = 40

[State 402, none, and two axes]
type = Explod
trigger1 = time = 9
id = 1
anim = 9999
removetime = -1
random = 40, 20

[State 402, a random place too]
type = Explod
trigger1 = time = 11
id = 5
anim = 30
removetime = 3
pos = random % 10, random % 10
random = random % 40, 0

[State 402, two of no size]
type = Explod
trigger1 = time = 13
id = 5
anim = 30
removetime = 3
random = 0, 0

[State 402, all]
type = RemoveExplod
trigger1 = time = 20

; E: the first strikes the second, which has two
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

[State 403, a light one]
type = HitDef
trigger1 = time = 6
attr = S, NA
damage = 10, 10
animtype = light
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = 0
air.velocity = -2, -3
guard.sparkno = -1

; E: hit on T + 6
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

[State 501, goes]
type = Explod
trigger1 = time = 0
id = 1
removeongethit = 1
anim = 30
removetime = -1

[State 501, stays]
type = Explod
trigger1 = time = 0
id = 2
anim = 30
removetime = -1

[State 501, stays, said]
type = Explod
trigger1 = time = 0
id = 3
removeongethit = 0
anim = 30
removetime = -1

; G: it guards the hit
[Statedef 502]
type = S
movetype = I
physics = N
anim = 0
ctrl = 1
velset = 0, 0

[State 502, its place]
type = PosSet
trigger1 = time = 0
x = const240p(20) - camerapos x

[State 502, stays, for it guards]
type = Explod
trigger1 = time = 0
id = 1
removeongethit = 1
anim = 30
removetime = -1

[State 502, stays]
type = Explod
trigger1 = time = 0
id = 2
anim = 30
removetime = -1

[State 502, free]
type = ChangeState
trigger1 = time = 1
value = 0
ctrl = 1

; D: the first throws the second into 1100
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

[State 404, a throw]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 10, 10
animtype = light
hitflag = MAF
guardflag = MA
pausetime = 4, 8
sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = 0
air.velocity = -2, -3
guard.sparkno = -1
p2stateno = 1100
id = 78

; D: the second in a state of the first's: whose action, and one that is made in the shake
[Statedef 1100]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1100, the first's]
type = Explod
trigger1 = time = 0
id = 1
anim = 77
removetime = 30

[State 1100, its own]
type = Explod
trigger1 = time = 0
id = 2
anim = 78
removetime = 30

[State 1100, in the shake]
type = Explod
trigger1 = time = 0
id = 3
anim = 30
removeongethit = 1
removetime = 30
ignorehitpause = 1
persistent = 0

[State 1100, after it]
type = Explod
trigger1 = time = 3
id = 4
anim = 30
removeongethit = 1
removetime = 20

[State 1100, back]
type = SelfState
trigger1 = time = 30
value = 500

; P: a super pause of 10 on T + 3, over ones made on T
[Statedef 405]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 405, nothing said]
type = Explod
trigger1 = time = 0
id = 1
anim = 30
removetime = 12

[State 405, supermovetime 5]
type = Explod
trigger1 = time = 0
id = 2
anim = 30
removetime = 12
supermovetime = 5

[State 405, supermovetime -1]
type = Explod
trigger1 = time = 0
id = 3
anim = 30
removetime = 12
supermovetime = -1

[State 405, supermovetime -2]
type = Explod
trigger1 = time = 0
id = 4
anim = 30
removetime = 12
supermovetime = -2

[State 405, supermovetime -3]
type = Explod
trigger1 = time = 0
id = 5
anim = 30
removetime = 12
supermovetime = -3

[State 405, supermove 1]
type = Explod
trigger1 = time = 0
id = 6
anim = 30
removetime = 12
supermove = 1

[State 405, pausemovetime -1]
type = Explod
trigger1 = time = 0
id = 7
anim = 30
removetime = 12
pausemovetime = -1

[State 405, 10]
type = SuperPause
trigger1 = time = 3
time = 10
anim = -1
p2defmul = 1

; Q: the same with a pause
[Statedef 406]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 406, nothing said]
type = Explod
trigger1 = time = 0
id = 1
anim = 30
removetime = 12

[State 406, pausemovetime 5]
type = Explod
trigger1 = time = 0
id = 2
anim = 30
removetime = 12
pausemovetime = 5

[State 406, pausemovetime -1]
type = Explod
trigger1 = time = 0
id = 3
anim = 30
removetime = 12
pausemovetime = -1

[State 406, pausemovetime -3]
type = Explod
trigger1 = time = 0
id = 4
anim = 30
removetime = 12
pausemovetime = -3

[State 406, supermovetime -1]
type = Explod
trigger1 = time = 0
id = 5
anim = 30
removetime = 12
supermovetime = -1

[State 406, 10]
type = Pause
trigger1 = time = 3
time = 10

; R: made on the tick a super pause of 12 is asked for, and in it by its caller, who moves for 8
[Statedef 407]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 407, on the tick]
type = Explod
trigger1 = time = 3
id = 1
anim = 30
removetime = 6

[State 407, 12, 8]
type = SuperPause
trigger1 = time = 3
time = 12
movetime = 8
anim = -1
p2defmul = 1

[State 407, on the tick, moving 4]
type = Explod
trigger1 = time = 3
id = 2
anim = 30
removetime = 6
supermovetime = 4

[State 407, in it]
type = Explod
trigger1 = time = 5
id = 3
anim = 30
removetime = 6

[State 407, in it, moving 4]
type = Explod
trigger1 = time = 5
id = 4
anim = 30
removetime = 6
supermovetime = 4

[State 407, in it, no time]
type = Explod
trigger1 = time = 5
id = 5
anim = 30
removetime = 0

[State 407, in it, ends by itself]
type = Explod
trigger1 = time = 5
id = 6
anim = 31

; S: the same with a pause
[Statedef 408]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 408, on the tick]
type = Explod
trigger1 = time = 3
id = 1
anim = 30
removetime = 6

[State 408, 12, 8]
type = Pause
trigger1 = time = 3
time = 12
movetime = 8

[State 408, on the tick, moving 4]
type = Explod
trigger1 = time = 3
id = 2
anim = 30
removetime = 6
pausemovetime = 4

[State 408, in it]
type = Explod
trigger1 = time = 5
id = 3
anim = 30
removetime = 6

[State 408, in it, moving 4]
type = Explod
trigger1 = time = 5
id = 4
anim = 30
removetime = 6
pausemovetime = 4

; H: its own hit pause of 8, on T + 5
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

[State 409, nothing said]
type = Explod
trigger1 = time = 0
id = 1
anim = 30
removetime = 10

[State 409, ignorehitpause 0]
type = Explod
trigger1 = time = 0
id = 2
anim = 30
removetime = 10
ignorehitpause = 0

[State 409, ignorehitpause 1]
type = Explod
trigger1 = time = 0
id = 3
anim = 30
removetime = 10
ignorehitpause = 1

[State 409, 8]
type = HitDef
trigger1 = time = 5
attr = S, NA
damage = 10, 10
animtype = light
hitflag = MAF
guardflag = MA
pausetime = 8, 8
sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = 0
air.velocity = -2, -3
guard.sparkno = -1

; L: as many as there can be, 512, 16 a tick; the first of each 16 draws one
[Statedef 410]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 410, 1]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1
random = 10

[State 410, 2]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 3]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 4]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 5]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 6]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 7]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 8]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 9]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 10]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 11]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 12]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 13]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 14]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 15]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, 16]
type = Explod
trigger1 = time <= 33
id = 9
anim = 30
removetime = -1

[State 410, all]
type = RemoveExplod
trigger1 = time = 34
id = 9

[State 410, room again]
type = Explod
trigger1 = time = 34
id = 1
anim = 30
removetime = 2
random = 10

; M: MakeDust
[Statedef 411]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 411, every tick]
type = MakeDust
trigger1 = time <= 7
spacing = 3

[State 411, two places]
type = MakeDust
trigger1 = time = 12
spacing = 1
pos = 10, 0
pos2 = -10, 0

[State 411, no spacing]
type = MakeDust
trigger1 = time = 20 || time = 21 || time = 24 || time = 26

; N: the first throws the second into 1101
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

[State 412, a throw]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 10, 10
animtype = light
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = 0
air.velocity = -2, -3
guard.sparkno = -1
p2stateno = 1101
id = 78

; N: the second slides, in move type H on the ground, and makes dust of its own
[Statedef 1101]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = -4, 0

[State 1101, every 2]
type = MakeDust
trigger1 = time >= 8 && time <= 15
spacing = 2

[State 1101, every 5]
type = MakeDust
trigger1 = time >= 16 && time <= 24
spacing = 5

[State 1101, more than one of its units, less than one of the world's]
type = VelSet
trigger1 = time = 25
x = -1.5

[State 1101, less than one]
type = VelSet
trigger1 = time = 31
x = -0.75

[State 1101, back]
type = SelfState
trigger1 = time = 36
value = 500

; K: the first throws the second into 1102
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

[State 413, a throw]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 10, 10
animtype = light
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = 0
air.velocity = -2, -3
guard.sparkno = -1
p2stateno = 1102
id = 78
fall.envshake.time = 15
fall.envshake.freq = 70
fall.envshake.ampl = -6
fall.envshake.phase = 45

; K: a fall's shake
[Statedef 1102]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1102, the shake]
type = FallEnvShake
trigger1 = time = 6 || time = 9

[State 1102, time]
type = VarSet
trigger1 = 1
var(5) = gethitvar(fall.envshake.time)

[State 1102, freq]
type = VarSet
trigger1 = 1
fvar(6) = gethitvar(fall.envshake.freq)

[State 1102, ampl]
type = VarSet
trigger1 = 1
var(7) = gethitvar(fall.envshake.ampl)

[State 1102, phase]
type = VarSet
trigger1 = 1
fvar(8) = gethitvar(fall.envshake.phase)

[State 1102, back]
type = SelfState
trigger1 = time = 14
value = 500

; run r: ones that never end, and a blow that ends the round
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

[State 414, for ever]
type = Explod
trigger1 = time = 0
id = 1
anim = 30
removetime = -1

[State 414, for ever]
type = Explod
trigger1 = time = 0
id = 2
supermovetime = -1
pausemovetime = -1
anim = 30
removetime = -1

[State 414, the last]
type = HitDef
trigger1 = time = 6
attr = S, NA
damage = 2000, 0
animtype = light
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = 0
air.velocity = -2, -3
guard.sparkno = -1
fall = 1

; V: a hit with a palette effect, and one without after it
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

[State 415, in colours]
type = HitDef
trigger1 = time = 6
attr = S, NA
damage = 10, 10
animtype = light
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = 0
air.velocity = -2, -3
guard.sparkno = -1
palfx.time = 6
palfx.add = 64, -32, 8
palfx.mul = 200, 128, 256

[State 415, without]
type = HitDef
trigger1 = time = 26
attr = S, NA
damage = 10, 10
animtype = light
hitflag = MAF
guardflag = MA
pausetime = 0, 0
sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = 0
air.velocity = -2, -3
guard.sparkno = -1

; V and Y: hit where it stands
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

; W: the palette effects through a super pause, its caller moving for a part of it
[Statedef 416]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 416, AllPalFX]
type = AllPalFX
trigger1 = time = 0
time = 14
add = 10, 0, 0

[State 416, BGPalFX]
type = BGPalFX
trigger1 = time = 0
time = 14
add = 0, 10, 0

[State 416, PalFX]
type = PalFX
trigger1 = time = 0
time = 14
add = 0, 0, 10

[State 416, 10, 4]
type = SuperPause
trigger1 = time = 3
time = 10
movetime = 4
anim = -1
p2defmul = 1

[Statedef 504]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 504, PalFX]
type = PalFX
trigger1 = time = 0
time = 14
add = 0, 0, 20

; X: through a pause of the other's, and the dust's count too
[Statedef 417]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 417, AllPalFX]
type = AllPalFX
trigger1 = time = 0
time = 14
add = 10, 0, 0

[State 417, BGPalFX]
type = BGPalFX
trigger1 = time = 0
time = 14
add = 0, 10, 0

[State 417, PalFX]
type = PalFX
trigger1 = time = 0
time = 14
add = 0, 0, 10

[State 417, the count begins]
type = MakeDust
trigger1 = time = 0
spacing = 1

[State 417, 9 of its turns]
type = MakeDust
trigger1 = time > 0
spacing = 9

[Statedef 505]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 505, 8]
type = Pause
trigger1 = time = 3
time = 8

; Y: the dust's count through a hit pause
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

[State 418, the count begins]
type = MakeDust
trigger1 = time = 0
spacing = 1

[State 418, 9 ticks]
type = MakeDust
trigger1 = time > 0
spacing = 9

[State 418, 8]
type = HitDef
trigger1 = time = 5
attr = S, NA
damage = 10, 10
animtype = light
hitflag = MAF
guardflag = MA
pausetime = 8, 8
sparkno = -1
ground.type = high
ground.slidetime = 5
ground.hittime = 10
ground.velocity = 0
air.velocity = -2, -3
guard.sparkno = -1

; the win pose
[Statedef 180]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0

; What is counted before the states of a tick and after them, by one a pause holds too: these two run on every tick

[Statedef -4]

[State -4, numexplod]
type = VarSet
trigger1 = 1
var(10) = numexplod
ignorehitpause = 1

[State -4, numexplod(0)]
type = VarSet
trigger1 = 1
var(11) = numexplod(0)
ignorehitpause = 1

[State -4, numexplod(-1)]
type = VarSet
trigger1 = 1
var(12) = numexplod(-1)
ignorehitpause = 1

[State -4, numexplod(3)]
type = VarSet
trigger1 = 1
var(13) = numexplod(3)
ignorehitpause = 1

[State -4, numexplod(9)]
type = VarSet
trigger1 = 1
var(14) = numexplod(9)
ignorehitpause = 1

[State -4, enemynear, numexplod(1)]
type = VarSet
trigger1 = 1
var(15) = enemynear, numexplod(1)
ignorehitpause = 1

[State -4, numexplod(1 / 0)]
type = VarSet
trigger1 = 1
var(16) = numexplod(1 / 0)
ignorehitpause = 1

[Statedef +1]

[State +1, numexplod]
type = VarSet
trigger1 = 1
var(20) = numexplod
ignorehitpause = 1

[State +1, numexplod(0)]
type = VarSet
trigger1 = 1
var(21) = numexplod(0)
ignorehitpause = 1

[State +1, numexplod(-1)]
type = VarSet
trigger1 = 1
var(22) = numexplod(-1)
ignorehitpause = 1

[State +1, numexplod(3)]
type = VarSet
trigger1 = 1
var(23) = numexplod(3)
ignorehitpause = 1

[State +1, numexplod(9)]
type = VarSet
trigger1 = 1
var(24) = numexplod(9)
ignorehitpause = 1

[State +1, enemynear, numexplod(1)]
type = VarSet
trigger1 = 1
var(25) = enemynear, numexplod(1)
ignorehitpause = 1

[State +1, numexplod(1 / 0)]
type = VarSet
trigger1 = 1
var(26) = numexplod(1 / 0)
ignorehitpause = 1

[Statedef -2]

[State -2, no bars]
type = AssertSpecial
trigger1 = 1
flag = nobardisplay

[State -2, run r]
type = VarSet
trigger1 = gametime < 20 && command = "a"
var(1) = 1

[State -2, none left before A]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 194

[State -2, before A]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 194
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, A]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 204
value = ifelse(teamside = 1, 400, 500)

[State -2, none left before B]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 234

[State -2, before B]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 234
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, B]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 244
value = ifelse(teamside = 1, 401, 500)

[State -2, none left before C]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 274

[State -2, before C]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 274
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, C]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 284
value = ifelse(teamside = 1, 402, 500)

[State -2, none left before E]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 314

[State -2, before E]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 314
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, E]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 324
value = ifelse(teamside = 1, 403, 501)

[State -2, none left before G]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 354

[State -2, before G]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 354
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, G]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 364
value = ifelse(teamside = 1, 403, 502)

[State -2, none left before D]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 404

[State -2, before D]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 404
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, D]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 414
value = ifelse(teamside = 1, 404, 500)

[State -2, none left before P]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 464

[State -2, before P]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 464
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, P]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 474
value = ifelse(teamside = 1, 405, 500)

[State -2, none left before Q]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 504

[State -2, before Q]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 504
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, Q]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 514
value = ifelse(teamside = 1, 406, 500)

[State -2, none left before R]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 544

[State -2, before R]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 544
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, R]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 554
value = ifelse(teamside = 1, 407, 500)

[State -2, none left before S]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 584

[State -2, before S]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 584
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, S]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 594
value = ifelse(teamside = 1, 408, 500)

[State -2, none left before H]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 624

[State -2, before H]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 624
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, H]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 634
value = ifelse(teamside = 1, 409, 500)

[State -2, none left before L]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 664

[State -2, before L]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 664
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, L]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 674
value = ifelse(teamside = 1, 410, 500)

[State -2, none left before M]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 714

[State -2, before M]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 714
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, M]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 724
value = ifelse(teamside = 1, 411, 500)

[State -2, none left before N]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 754

[State -2, before N]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 754
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, N]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 764
value = ifelse(teamside = 1, 412, 500)

[State -2, none left before K]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 804

[State -2, before K]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 804
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, K]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 814
value = ifelse(teamside = 1, 413, 500)

[State -2, none left before V]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 864

[State -2, before V]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 864
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, V]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 874
value = ifelse(teamside = 1, 415, 503)

[State -2, none left before W]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 914

[State -2, before W]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 914
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, W]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 924
value = ifelse(teamside = 1, 416, 504)

[State -2, none left before X]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 954

[State -2, before X]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 954
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, X]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 964
value = ifelse(teamside = 1, 417, 505)

[State -2, none left before Y]
type = RemoveExplod
trigger1 = var(1) = 0 && roundno = 1 && gametime = 994

[State -2, before Y]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 994
value = ifelse(teamside = 1, 450, 500)
ctrl = 0

[State -2, Y]
type = ChangeState
trigger1 = var(1) = 0 && roundno = 1 && gametime = 1004
value = ifelse(teamside = 1, 418, 503)

[State -2, run r]
type = ChangeState
trigger1 = var(1) = 1 && roundno = 1 && gametime = 204
value = ifelse(teamside = 1, 414, 500)
