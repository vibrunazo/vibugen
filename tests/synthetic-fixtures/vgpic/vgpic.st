; Probes 93 and 94 (oracle/probes/p93-pictures.md, p94-modifyexplod.md), written for vibugen: what both players do. Lengths are in the units of a 320 screen, with
; const240p.

[Statedef 400]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 400, at 2]
type = AngleSet
trigger1 = time = 2
value = 30

[State 400, at 4]
type = AngleDraw
trigger1 = time = 4

[State 400, at 6]
type = AngleDraw
trigger1 = time = 6
value = 45.5
scale = 2, .5

[State 400, at 7]
type = AngleDraw
trigger1 = time = 7
scale = 1.5

[State 400, at 8]
type = AngleDraw
trigger1 = time = 8
scale = 2, 3

[State 400, at 8]
type = AngleDraw
trigger1 = time = 8
scale = .5, .5

[State 400, at 10]
type = AngleAdd
trigger1 = time = 10
value = 12.25

[State 400, at 10]
type = AngleAdd
trigger1 = time = 10
value = time + 2.25

[State 400, at 12]
type = AngleSet
trigger1 = time = 12

[State 400, at 14]
type = AngleAdd
trigger1 = time = 14
value = -400

[State 400, at 16]
type = AngleDraw
trigger1 = time = 16
value = ln(0 - time)

[State 400, at 18]
type = AngleDraw
trigger1 = time = 18
scale = -1, 0

[State 400, at 20]
type = Trans
trigger1 = time = 20
trans = add

[State 400, at 21]
type = Trans
trigger1 = time = 21
trans = addalpha
alpha = 100, 156

[State 400, at 22]
type = Trans
trigger1 = time = 22
trans = addalpha
alpha = time + 300, -5

[State 400, at 23]
type = Trans
trigger1 = time = 23
trans = sub
alpha = 5, 7

[State 400, at 24]
type = Trans
trigger1 = time = 24
trans = none

[State 400, at 25]
type = Trans
trigger1 = time = 25
trans = default

[State 400, at 26]
type = Trans
trigger1 = time = 26
trans = add1

[State 400, at 27]
type = Trans
trigger1 = time = 27
trans = addalpha

[State 400, at 28]
type = Trans
trigger1 = time = 28
trans = add
alpha = 10

[State 400, at 29]
type = Trans
trigger1 = time = 29
trans = add

[State 400, at 29]
type = Trans
trigger1 = time = 29
trans = none

[State 400, at 30]
type = Helper
trigger1 = time = 30
id = 3
stateno = 600
pos = 0, 0

[State 400, at 40]
type = AngleSet
trigger1 = time = 40
value = 15

[State 400, at 42]
type = ChangeState
trigger1 = time = 42
value = 401

[Statedef 600]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 600, at 1]
type = AngleSet
trigger1 = time = 1
value = 77

[State 600, at 2]
type = AngleDraw
trigger1 = time = 2
scale = .5, .25

[State 600, at 2]
type = Trans
trigger1 = time = 2
trans = sub

[State 600, at 5]
type = DestroySelf
trigger1 = time = 5

[Statedef 401]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 401, at 2]
type = AngleDraw
trigger1 = time = 2

[State 401, at 4]
type = AngleSet
trigger1 = time = 4

[Statedef 402]
type = S
movetype = A
physics = N
anim = 220
ctrl = 0
velset = 0, 0

[State 402, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-30) * facing - camerapos x
y = 0

[State 402, turned]
type = AngleDraw
trigger1 = 1
value = 10
scale = 2, 2

[State 402, through]
type = Trans
trigger1 = 1
trans = addalpha
alpha = 60, 200

[State 402, the blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 10, 5
animtype = light
guardflag = MA
hitflag = MAF
pausetime = 10, 14
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
ground.slidetime = 5

[State 402, straight again]
type = AngleSet
trigger1 = time = 30

[Statedef 502]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 502, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-20) * facing - camerapos x
y = 0

[State 502, turned]
type = AngleDraw
trigger1 = 1
value = -20
scale = 1, 2

[State 502, through]
type = Trans
trigger1 = 1
trans = addalpha
alpha = 60, 200

[Statedef 403]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 403, turning]
type = AngleDraw
trigger1 = time <= 30
value = time
scale = 1, 1 + time / 10.0

[State 403, at 10]
type = Pause
trigger1 = time = 10
time = 8

[State 403, at 31]
type = AngleSet
trigger1 = time = 31

[Statedef 503]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 503, turning]
type = AngleDraw
trigger1 = time <= 30
value = -time

[State 503, at 31]
type = AngleSet
trigger1 = time = 31

[Statedef 404]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 404, at 2]
type = EnvColor
trigger1 = time = 2

[State 404, at 5]
type = EnvColor
trigger1 = time = 5
value = 10, 20 + var(0), 300
time = 4
under = 1

[State 404, at 12]
type = EnvColor
trigger1 = time = 12
value = 1, 2, 3
time = -1

[State 404, at 20]
type = EnvColor
trigger1 = time = 20
time = 0

[State 404, at 22]
type = EnvColor
trigger1 = time = 22
value = 200, 100, 50
time = 12

[State 404, at 25]
type = Pause
trigger1 = time = 25
time = 5

[State 404, at 36]
type = EnvColor
trigger1 = time = 36
time = 6

[State 404, at 38]
type = EnvColor
trigger1 = time = 38
value = 9, 9, 9
time = 2
under = time = 38

[Statedef 500]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[Statedef 410]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = const240p(.5), 0

[State 410, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-60) - camerapos x
y = 0

[State 410, the other way]
type = Turn
trigger1 = time = 13

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 1
removetime = -1
postype = p1
pos = const240p(10), const240p(-20)
bindtime = -1

[State 410, at 5]
type = ModifyExplod
trigger1 = time = 5
id = 1
scale = .5, 2
trans = addalpha
alpha = 100, 156
sprpriority = 5
pos = const240p(99), const240p(99)
vel = const240p(9), const240p(9)
facing = -1

[State 410, at 8]
type = ModifyExplod
trigger1 = time = 8
id = 1
scale = time / 4.0

[State 410, at 9]
type = ModifyExplod
trigger1 = time = 9
id = 1
postype = p1
pos = const240p(-10), const240p(-40)

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 2
removetime = -1
postype = p1
pos = const240p(20), const240p(-20)

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 2
removetime = -1
postype = p1
pos = const240p(40), const240p(-60)
facing = -1

[State 410, at 5]
type = ModifyExplod
trigger1 = time = 5
id = 2
postype = p1
pos = const240p(30), const240p(-30)
random = const240p(20), const240p(30)
bindtime = -1

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 3
removetime = -1
postype = left
pos = const240p(20), const240p(30)
vel = const240p(1), const240p(0)

[State 410, at 6]
type = ModifyExplod
trigger1 = time = 6
id = 3
postype = p1
pos = const240p(5), const240p(-5)

[State 410, at 10]
type = ModifyExplod
trigger1 = time = 10
id = 3
postype = back
pos = const240p(30), const240p(40)

[State 410, at 14]
type = ModifyExplod
trigger1 = time = 14
id = 3
postype = front
pos = const240p(-30), const240p(50)
vel = const240p(-1), const240p(0.5)

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 4
removetime = -1
postype = p1
pos = const240p(15), const240p(-15)
facing = -1
vfacing = -1

[State 410, at 6]
type = ModifyExplod
trigger1 = time = 6
id = 4
postype = p2
pos = const240p(25), const240p(-25)
facing = 1
vfacing = 1

[State 410, at 9]
type = ModifyExplod
trigger1 = time = 9
id = 4
postype = back
pos = const240p(30), const240p(60)
facing = 1

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 5
removetime = -1
pos = const240p(50), const240p(-50)
vel = const240p(2), const240p(-1)
accel = const240p(0.25), const240p(0.125)

[State 410, at 7]
type = ModifyExplod
trigger1 = time = 7
id = 5
accel = const240p(1), const240p(1)
ontop = 1
removetime = 20
shadow = 1, 2, 3
under = 1

[State 410, at 10]
type = ModifyExplod
trigger1 = time = 10
id = 5
ontop = 0
under = 0
sprpriority = time

[State 410, at 12]
type = ModifyExplod
trigger1 = time = 12
id = 5
postype = p2
pos = const240p(-50), const240p(-50)
accel = const240p(0.5), const240p(0)

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 6
removetime = -1
postype = p1
vfacing = 1
pos = const240p(0), const240p(-90)

[State 410, at 6]
type = ModifyExplod
trigger1 = time = 6
id = 6
postype = p1
pos = const240p(-20), const240p(-70)
facing = -2
vfacing = -1

[State 410, at 9]
type = ModifyExplod
trigger1 = time = 9
id = 6
postype = p1
pos = const240p(-20), const240p(-70)
facing = 1
vfacing = 1

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 7
removetime = -1
postype = p1
space = screen
pos = const240p(10), const240p(-10)

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 8
removetime = -1
postype = left
space = stage
pos = const240p(12), const240p(-12)

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 9
removetime = -1
space = screen
pos = const240p(14), const240p(14)

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 10
removetime = -1
postype = right
space = stage
pos = const240p(-16), const240p(-16)

[State 410, at 7]
type = ModifyExplod
trigger1 = time = 7
id = 7
postype = right
space = stage
pos = const240p(-20), const240p(-20)

[State 410, at 8]
type = ModifyExplod
trigger1 = time = 8
id = 8
postype = p1
space = screen
pos = const240p(22), const240p(-22)

[State 410, at 9]
type = ModifyExplod
trigger1 = time = 9
id = 9
space = stage

[State 410, at 10]
type = ModifyExplod
trigger1 = time = 10
id = 10
postype = right
pos = const240p(-24), const240p(24)

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 11
removetime = -1
postype = p1
pos = const240p(-40), const240p(-10)
bindtime = 0

[State 410, at 6]
type = ModifyExplod
trigger1 = time = 6
id = 11
bindtime = 4

[State 410, at 12]
type = ModifyExplod
trigger1 = time = 12
id = 11
postype = p1

[State 410, at 16]
type = ModifyExplod
trigger1 = time = 16
id = 11
removeongethit = 1
ignorehitpause = 0
supermovetime = 7
pausemovetime = 8
trans = sub

[State 410, at 18]
type = ModifyExplod
trigger1 = time = 18
id = 11
supermove = 1
trans = none

[State 410, at 20]
type = ModifyExplod
trigger1 = time = 20
id = 11
supermove = 0
removetime = -2
trans = default

[State 410, at 22]
type = ModifyExplod
trigger1 = time = 22
id = 77
pos = const240p(1), const240p(1)
postype = p1
random = 50, 50
sprpriority = random

[State 410, at 24]
type = ModifyExplod
trigger1 = time = 24
sprpriority = 9

[State 410, at 26]
type = ModifyExplod
trigger1 = time = 26
id = 2
sprpriority = random % 100
scale = (random % 10) / 10.0, 1

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 12
removetime = -1
postype = p1
pos = const240p(0), const240p(-60)
vel = const240p(1), const240p(-1)
accel = const240p(0.5), const240p(0.25)
bindtime = 0

[State 410, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 13
removetime = -1
postype = p1
pos = const240p(5), const240p(-65)
bindtime = -1

[State 410, at 28]
type = ModifyExplod
trigger1 = time = 28
id = 12
postype = p1
pos = const240p(5), const240p(-65)

[State 410, at 28]
type = ModifyExplod
trigger1 = time = 28
id = 13
under = 0
bindtime = 0
trans = addalpha
alpha = time + 300, -5

[State 410, at 28]
type = GameMakeAnim
trigger1 = time = 28
value = S60
pos = const240p(7), const240p(-7)

[State 410, at 28]
type = Helper
trigger1 = time = 28
id = 4
stateno = 610
pos = 0, 0

[State 410, at 30]
type = ModifyExplod
trigger1 = time = 30
id = 0
ontop = 0
sprpriority = 3

[State 410, at 32]
type = MakeDust
trigger1 = time = 32
pos = 0, 0
spacing = 1

[State 410, at 32]
type = ModifyExplod
trigger1 = time = 32
sprpriority = 11

[State 410, at 36]
type = ModifyExplod
trigger1 = time = 36
id = 13
sprpriority = 8

[State 410, at 40]
type = RemoveExplod
trigger1 = time = 40

[Statedef 510]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = const240p(.5), 0

[State 510, his place]
type = PosSet
trigger1 = time = 0
x = const240p(70) - camerapos x
y = 0

[State 510, the other way]
type = Turn
trigger1 = time = 13

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 1
removetime = -1
postype = p1
pos = const240p(10), const240p(-20)
bindtime = -1

[State 510, at 5]
type = ModifyExplod
trigger1 = time = 5
id = 1
scale = .5, 2
trans = addalpha
alpha = 100, 156
sprpriority = 5
pos = const240p(99), const240p(99)
vel = const240p(9), const240p(9)
facing = -1

[State 510, at 8]
type = ModifyExplod
trigger1 = time = 8
id = 1
scale = time / 4.0

[State 510, at 9]
type = ModifyExplod
trigger1 = time = 9
id = 1
postype = p1
pos = const240p(-10), const240p(-40)

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 2
removetime = -1
postype = p1
pos = const240p(20), const240p(-20)

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 2
removetime = -1
postype = p1
pos = const240p(40), const240p(-60)
facing = -1

[State 510, at 5]
type = ModifyExplod
trigger1 = time = 5
id = 2
postype = p1
pos = const240p(30), const240p(-30)
random = const240p(20), const240p(30)
bindtime = -1

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 3
removetime = -1
postype = left
pos = const240p(20), const240p(30)
vel = const240p(1), const240p(0)

[State 510, at 6]
type = ModifyExplod
trigger1 = time = 6
id = 3
postype = p1
pos = const240p(5), const240p(-5)

[State 510, at 10]
type = ModifyExplod
trigger1 = time = 10
id = 3
postype = back
pos = const240p(30), const240p(40)

[State 510, at 14]
type = ModifyExplod
trigger1 = time = 14
id = 3
postype = front
pos = const240p(-30), const240p(50)
vel = const240p(-1), const240p(0.5)

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 4
removetime = -1
postype = p1
pos = const240p(15), const240p(-15)
facing = -1
vfacing = -1

[State 510, at 6]
type = ModifyExplod
trigger1 = time = 6
id = 4
postype = p2
pos = const240p(25), const240p(-25)
facing = 1
vfacing = 1

[State 510, at 9]
type = ModifyExplod
trigger1 = time = 9
id = 4
postype = back
pos = const240p(30), const240p(60)
facing = 1

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 5
removetime = -1
pos = const240p(50), const240p(-50)
vel = const240p(2), const240p(-1)
accel = const240p(0.25), const240p(0.125)

[State 510, at 7]
type = ModifyExplod
trigger1 = time = 7
id = 5
accel = const240p(1), const240p(1)
ontop = 1
removetime = 20
shadow = 1, 2, 3
under = 1

[State 510, at 10]
type = ModifyExplod
trigger1 = time = 10
id = 5
ontop = 0
under = 0
sprpriority = time

[State 510, at 12]
type = ModifyExplod
trigger1 = time = 12
id = 5
postype = p2
pos = const240p(-50), const240p(-50)
accel = const240p(0.5), const240p(0)

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 6
removetime = -1
postype = p1
vfacing = 1
pos = const240p(0), const240p(-90)

[State 510, at 6]
type = ModifyExplod
trigger1 = time = 6
id = 6
postype = p1
pos = const240p(-20), const240p(-70)
facing = -2
vfacing = -1

[State 510, at 9]
type = ModifyExplod
trigger1 = time = 9
id = 6
postype = p1
pos = const240p(-20), const240p(-70)
facing = 1
vfacing = 1

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 7
removetime = -1
postype = p1
space = screen
pos = const240p(10), const240p(-10)

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 8
removetime = -1
postype = left
space = stage
pos = const240p(12), const240p(-12)

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 9
removetime = -1
space = screen
pos = const240p(14), const240p(14)

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 10
removetime = -1
postype = right
space = stage
pos = const240p(-16), const240p(-16)

[State 510, at 7]
type = ModifyExplod
trigger1 = time = 7
id = 7
postype = right
space = stage
pos = const240p(-20), const240p(-20)

[State 510, at 8]
type = ModifyExplod
trigger1 = time = 8
id = 8
postype = p1
space = screen
pos = const240p(22), const240p(-22)

[State 510, at 9]
type = ModifyExplod
trigger1 = time = 9
id = 9
space = stage

[State 510, at 10]
type = ModifyExplod
trigger1 = time = 10
id = 10
postype = right
pos = const240p(-24), const240p(24)

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 11
removetime = -1
postype = p1
pos = const240p(-40), const240p(-10)
bindtime = 0

[State 510, at 6]
type = ModifyExplod
trigger1 = time = 6
id = 11
bindtime = 4

[State 510, at 12]
type = ModifyExplod
trigger1 = time = 12
id = 11
postype = p1

[State 510, at 16]
type = ModifyExplod
trigger1 = time = 16
id = 11
removeongethit = 1
ignorehitpause = 0
supermovetime = 7
pausemovetime = 8
trans = sub

[State 510, at 18]
type = ModifyExplod
trigger1 = time = 18
id = 11
supermove = 1
trans = none

[State 510, at 20]
type = ModifyExplod
trigger1 = time = 20
id = 11
supermove = 0
removetime = -2
trans = default

[State 510, at 22]
type = ModifyExplod
trigger1 = time = 22
id = 77
pos = const240p(1), const240p(1)
postype = p1
random = 50, 50
sprpriority = random

[State 510, at 24]
type = ModifyExplod
trigger1 = time = 24
sprpriority = 9

[State 510, at 26]
type = ModifyExplod
trigger1 = time = 26
id = 2
sprpriority = random % 100
scale = (random % 10) / 10.0, 1

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 12
removetime = -1
postype = p1
pos = const240p(0), const240p(-60)
vel = const240p(1), const240p(-1)
accel = const240p(0.5), const240p(0.25)
bindtime = 0

[State 510, at 2]
type = Explod
trigger1 = time = 2
anim = 60
id = 13
removetime = -1
postype = p1
pos = const240p(5), const240p(-65)
bindtime = -1

[State 510, at 28]
type = ModifyExplod
trigger1 = time = 28
id = 12
postype = p1
pos = const240p(5), const240p(-65)

[State 510, at 28]
type = ModifyExplod
trigger1 = time = 28
id = 13
under = 0
bindtime = 0
trans = addalpha
alpha = time + 300, -5

[State 510, at 28]
type = GameMakeAnim
trigger1 = time = 28
value = S60
pos = const240p(7), const240p(-7)

[State 510, at 28]
type = Helper
trigger1 = time = 28
id = 4
stateno = 610
pos = 0, 0

[State 510, at 30]
type = ModifyExplod
trigger1 = time = 30
id = 0
ontop = 0
sprpriority = 3

[State 510, at 32]
type = MakeDust
trigger1 = time = 32
pos = 0, 0
spacing = 1

[State 510, at 32]
type = ModifyExplod
trigger1 = time = 32
sprpriority = 11

[State 510, at 36]
type = ModifyExplod
trigger1 = time = 36
id = 13
sprpriority = 8

[State 510, at 40]
type = RemoveExplod
trigger1 = time = 40

[Statedef 610]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 610, his own]
type = Explod
trigger1 = time = 1
anim = 60
id = 13
postype = p1
pos = 0, 0
sprpriority = 2
bindtime = -1
removetime = 12

[State 610, changed]
type = ModifyExplod
trigger1 = time = 3
id = 13
sprpriority = 6

[State 610, gone]
type = DestroySelf
trigger1 = time = 14

[Statedef 412]
type = S
movetype = A
physics = N
anim = 220
ctrl = 0
velset = 0, 0

[State 412, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-30) * facing - camerapos x
y = 0

[State 412, the blow]
type = HitDef
trigger1 = time = 2
attr = S, NA
damage = 10, 5
animtype = light
hitflag = MAF
pausetime = 0, 0
sparkno = -1
hitsound = -1
ground.type = High
ground.hittime = 12
p2stateno = 420

[Statedef 512]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 512, his place]
type = PosSet
trigger1 = time = 0
x = const240p(-20) * facing - camerapos x
y = 0

[Statedef 420]
type = S
movetype = H
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 420, back]
type = SelfState
trigger1 = time = 30
value = 0
ctrl = 1

[Statedef -2]

[State -2, from 150 on]
type = ChangeState
trigger1 = !ishelper && gametime = 150
value = ifelse(teamside = 1, 400, 400)

[State -2, from 210 on]
type = ChangeState
trigger1 = !ishelper && gametime = 210
value = ifelse(teamside = 1, 402, 502)

[State -2, from 280 on]
type = ChangeState
trigger1 = !ishelper && gametime = 280
value = ifelse(teamside = 1, 502, 402)

[State -2, from 350 on]
type = ChangeState
trigger1 = !ishelper && gametime = 350
value = ifelse(teamside = 1, 403, 503)

[State -2, from 400 on]
type = ChangeState
trigger1 = !ishelper && gametime = 400
value = ifelse(teamside = 1, 404, 500)

[State -2, from 450 on]
type = ChangeState
trigger1 = !ishelper && gametime = 450
value = ifelse(teamside = 1, 410, 510)

[State -2, from 500 on]
type = ChangeState
trigger1 = !ishelper && gametime = 500
value = ifelse(teamside = 1, 412, 512)

[State -2, at 502]
type = Explod
trigger1 = !ishelper && gametime = 502
anim = 60
id = 20
postype = p1
pos = const240p(3), const240p(-3)
bindtime = -1
removetime = -1

[State -2, at 503]
type = ModifyExplod
trigger1 = !ishelper && gametime = 503
id = 20
pos = const240p(7), const240p(-7)
facing = -1
removetime = 90

[State -2, at 520]
type = ModifyExplod
trigger1 = !ishelper && gametime = 520
id = 20
pos = const240p(9), const240p(-9)
facing = 1
vfacing = -1
removetime = 80

[State -2, at 522]
type = ModifyExplod
trigger1 = !ishelper && gametime = 522
id = 20
postype = p1
pos = const240p(11), const240p(-11)
facing = -1
vfacing = 1
pausemovetime = 5

[Statedef +1]

[State +1, time]
type = VarSet
trigger1 = 1
var(20) = time

[State +1, explods]
type = VarSet
trigger1 = 1
var(21) = numexplod
