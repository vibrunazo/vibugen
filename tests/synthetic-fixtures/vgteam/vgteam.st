; Probe 88 (oracle/probes/p88-teams.md), written for vibugen: the states its four characters share. +1 keeps, for everyone who runs it, what the triggers say.

[Statedef 600]
type = S
movetype = I
physics = N
anim = 0
velset = const240p(1.5), const240p(0.25)

[State 600, its own helper]
type = Helper
trigger1 = time = 5
id = 8
stateno = 610
pos = const240p(-15), const240p(-10)
facing = -1

[State 600, the other way]
type = Turn
trigger1 = time = 30

[State 600, gone, before its own helper]
type = DestroySelf
trigger1 = time = 60

[Statedef 610]
type = S
movetype = I
physics = N
anim = 0
velset = const240p(0.75), 0

[State 610, held]
type = BindToParent
trigger1 = time = 20
time = 15
pos = const240p(5), const240p(-7)

[State 610, gone]
type = DestroySelf
trigger1 = time = 80

[Statedef -2]

[State -2, the case]
type = ChangeState
trigger1 = !ishelper && gametime = 150
value = 400

[State -2, the one with one point of life dies (probe 91)]
type = LifeSet
trigger1 = !ishelper && life = 1 && gametime = 170
value = 0

[Statedef +1]

[State +1, numenemy]
type = VarSet
trigger1 = 1
var(10) = numenemy

[State +1, name]
type = VarSet
trigger1 = 1
var(11) = (name = "vgteama") + 2 * (name = "VGTEAMB") + 4 * (name = "vgteamc") + 8 * (name = "vgteamd")

[State +1, p2name]
type = VarSet
trigger1 = 1
var(12) = (p2name = "vgteama") + 2 * (p2name = "VGTEAMB") + 4 * (p2name = "vgteamc") + 8 * (p2name = "vgteamd")

[State +1, p3name]
type = VarSet
trigger1 = 1
var(13) = (p3name = "vgteama") + 2 * (p3name = "VGTEAMB") + 4 * (p3name = "vgteamc") + 8 * (p3name = "vgteamd")

[State +1, p4name]
type = VarSet
trigger1 = 1
var(14) = (p4name = "vgteama") + 2 * (p4name = "VGTEAMB") + 4 * (p4name = "vgteamc") + 8 * (p4name = "vgteamd")

[State +1, teammode]
type = VarSet
trigger1 = 1
var(15) = (teammode = single) + 2 * (teammode = simul) + 4 * (teammode = turns)

[State +1, the enemy's teammode]
type = VarSet
trigger1 = 1
var(16) = (enemy, teammode = single) + 2 * (enemy, teammode = simul) + 4 * (enemy, teammode = turns)

[State +1, partner, id]
type = VarSet
trigger1 = 1
var(17) = partner, id

[State +1, partner(1), id]
type = VarSet
trigger1 = 1
var(18) = partner(1), id

[State +1, (partner, name = "vgteam]
type = VarSet
trigger1 = 1
var(19) = (partner, name = "vgteamc") + 2 * (partner, name != "vgteamc")

[State +1, ifelse(partner, name = "]
type = VarSet
trigger1 = 1
var(20) = ifelse(partner, name = "vgteamc", 1, 2)

[State +1, powermax]
type = VarSet
trigger1 = 1
var(21) = powermax

[State +1, partner, powermax]
type = VarSet
trigger1 = 1
var(22) = partner, powermax

[State +1, enemy, powermax]
type = VarSet
trigger1 = 1
var(23) = enemy, powermax

[State +1, const(data.power)]
type = VarSet
trigger1 = 1
var(24) = const(data.power)

[State +1, 1000 *]
type = VarSet
trigger1 = 1
var(25) = 1000 * (enemy, const(data.liedown.time)) + const(data.liedown.time)

[State +1, ailevel]
type = VarSet
trigger1 = 1
var(26) = ailevel

[State +1, enemy, ailevel]
type = VarSet
trigger1 = 1
var(27) = enemy, ailevel

[State +1, (teammode != simul) + 2 ]
type = VarSet
trigger1 = 1
var(28) = (teammode != simul) + 2 * (p3name != "vgteamc") + 4 * (p4name != "vgteamd") + 8 * (name != "vgteama")

[State +1, ifelse(rootdist x = root]
type = VarSet
trigger1 = 1
var(29) = ifelse(rootdist x = rootdist x, 1, 2) + 10 * ifelse(parentdist y = parentdist y, 1, 2)

[State +1, helper(7), id]
type = VarSet
trigger1 = 1
var(30) = helper(7), id

[State +1, enemy, var(30)]
type = VarSet
trigger1 = 1
var(31) = enemy, var(30)

[State +1, const(velocity.runjump.back.x)]
type = VarSet
trigger1 = 1
fvar(0) = const(velocity.runjump.back.x)

[State +1, const(velocity.run.fwd.y)]
type = VarSet
trigger1 = 1
fvar(1) = const(velocity.run.fwd.y)

[State +1, const(movement.airjump.height)]
type = VarSet
trigger1 = 1
fvar(2) = const(movement.airjump.height)

[State +1, const720p(100.5)]
type = VarSet
trigger1 = 1
fvar(3) = const720p(100.5)

[State +1, enemy, const(velocity.runjump.back.x)]
type = VarSet
trigger1 = 1
fvar(4) = enemy, const(velocity.runjump.back.x)

[State +1, partner, const(movement.airjump.height)]
type = VarSet
trigger1 = 1
fvar(5) = partner, const(movement.airjump.height)

[State +1, rootdist x]
type = VarSet
trigger1 = 1
fvar(10) = rootdist x

[State +1, rootdist y]
type = VarSet
trigger1 = 1
fvar(11) = rootdist y

[State +1, parentdist x]
type = VarSet
trigger1 = 1
fvar(12) = parentdist x

[State +1, parentdist y]
type = VarSet
trigger1 = 1
fvar(13) = parentdist y

[State +1, playerid(var(31)), rootdist x]
type = VarSet
trigger1 = 1
fvar(14) = playerid(var(31)), rootdist x

[State +1, playerid(var(31)), parentdist y]
type = VarSet
trigger1 = 1
fvar(15) = playerid(var(31)), parentdist y

[State +1, one search after another in an expression (probe 91)]
type = VarSet
trigger1 = 1
fvar(16) = p2dist x - 10 * (enemy, p2dist x)

[State +1, the same of whom a helper has]
type = VarSet
trigger1 = 1
fvar(17) = rootdist x - 10 * (playerid(var(31)), rootdist x)

[State +1, and of names]
type = VarSet
trigger1 = 1
var(32) = (p3name = "vgteamc") + 2 * (partner, p3name = "vgteamc") + 4 * (p4name = "vgteamd") + 8 * (enemy, p4name = "vgteamc")

[State +1, whether the partner lives]
type = VarSet
trigger1 = 1
var(33) = 1 + (partner, alive) + 10 * (partner, life)
