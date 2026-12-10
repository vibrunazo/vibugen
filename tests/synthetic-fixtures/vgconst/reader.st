; Written by vg_constants_test.go (probe 27): change the test, not this file. Every tick, each constant
; const() reads from a character, of the character itself and of its enemy, in var() for an int and fvar() for a float.
[Statedef -2]

[State -2, data.airjuggle]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 100
value = const(data.airjuggle)

[State -2, enemy, data.airjuggle]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1000
value = enemy, const(data.airjuggle)

[State -2, data.attack]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 101
value = const(data.attack)

[State -2, enemy, data.attack]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1001
value = enemy, const(data.attack)

[State -2, data.defence]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 102
value = const(data.defence)

[State -2, enemy, data.defence]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1002
value = enemy, const(data.defence)

[State -2, data.dizzypoints]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 103
value = const(data.dizzypoints)

[State -2, enemy, data.dizzypoints]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1003
value = enemy, const(data.dizzypoints)

[State -2, data.fall.defence_mul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 100
value = const(data.fall.defence_mul)

[State -2, enemy, data.fall.defence_mul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1000
value = enemy, const(data.fall.defence_mul)

[State -2, data.fall.defence_up]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 104
value = const(data.fall.defence_up)

[State -2, enemy, data.fall.defence_up]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1004
value = enemy, const(data.fall.defence_up)

[State -2, data.floatpersistindex]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 105
value = const(data.floatpersistindex)

[State -2, enemy, data.floatpersistindex]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1005
value = enemy, const(data.floatpersistindex)

[State -2, data.guard.sparkno]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 106
value = const(data.guard.sparkno)

[State -2, enemy, data.guard.sparkno]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1006
value = enemy, const(data.guard.sparkno)

[State -2, data.guardpoints]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 107
value = const(data.guardpoints)

[State -2, enemy, data.guardpoints]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1007
value = enemy, const(data.guardpoints)

[State -2, data.guardsound.channel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 108
value = const(data.guardsound.channel)

[State -2, enemy, data.guardsound.channel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1008
value = enemy, const(data.guardsound.channel)

[State -2, data.hitsound.channel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 109
value = const(data.hitsound.channel)

[State -2, enemy, data.hitsound.channel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1009
value = enemy, const(data.hitsound.channel)

[State -2, data.intpersistindex]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 110
value = const(data.intpersistindex)

[State -2, enemy, data.intpersistindex]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1010
value = enemy, const(data.intpersistindex)

[State -2, data.ko.echo]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 111
value = const(data.ko.echo)

[State -2, enemy, data.ko.echo]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1011
value = enemy, const(data.ko.echo)

[State -2, data.liedown.time]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 112
value = const(data.liedown.time)

[State -2, enemy, data.liedown.time]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1012
value = enemy, const(data.liedown.time)

[State -2, data.life]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 113
value = const(data.life)

[State -2, enemy, data.life]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1013
value = enemy, const(data.life)

[State -2, data.power]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 114
value = const(data.power)

[State -2, enemy, data.power]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1014
value = enemy, const(data.power)

[State -2, data.sparkno]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 115
value = const(data.sparkno)

[State -2, enemy, data.sparkno]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1015
value = enemy, const(data.sparkno)

[State -2, data.volume]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 116
value = const(data.volume)

[State -2, enemy, data.volume]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1016
value = enemy, const(data.volume)

[State -2, movement.air.gethit.airrecover.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 101
value = const(movement.air.gethit.airrecover.threshold)

[State -2, enemy, movement.air.gethit.airrecover.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1001
value = enemy, const(movement.air.gethit.airrecover.threshold)

[State -2, movement.air.gethit.airrecover.yaccel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 102
value = const(movement.air.gethit.airrecover.yaccel)

[State -2, enemy, movement.air.gethit.airrecover.yaccel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1002
value = enemy, const(movement.air.gethit.airrecover.yaccel)

[State -2, movement.air.gethit.groundlevel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 103
value = const(movement.air.gethit.groundlevel)

[State -2, enemy, movement.air.gethit.groundlevel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1003
value = enemy, const(movement.air.gethit.groundlevel)

[State -2, movement.air.gethit.groundrecover.ground.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 104
value = const(movement.air.gethit.groundrecover.ground.threshold)

[State -2, enemy, movement.air.gethit.groundrecover.ground.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1004
value = enemy, const(movement.air.gethit.groundrecover.ground.threshold)

[State -2, movement.air.gethit.groundrecover.groundlevel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 105
value = const(movement.air.gethit.groundrecover.groundlevel)

[State -2, enemy, movement.air.gethit.groundrecover.groundlevel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1005
value = enemy, const(movement.air.gethit.groundrecover.groundlevel)

[State -2, movement.air.gethit.trip.groundlevel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 106
value = const(movement.air.gethit.trip.groundlevel)

[State -2, enemy, movement.air.gethit.trip.groundlevel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1006
value = enemy, const(movement.air.gethit.trip.groundlevel)

[State -2, movement.airjump.height]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 107
value = const(movement.airjump.height)

[State -2, enemy, movement.airjump.height]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1007
value = enemy, const(movement.airjump.height)

[State -2, movement.airjump.num]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 117
value = const(movement.airjump.num)

[State -2, enemy, movement.airjump.num]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1017
value = enemy, const(movement.airjump.num)

[State -2, movement.crouch.friction]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 108
value = const(movement.crouch.friction)

[State -2, enemy, movement.crouch.friction]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1008
value = enemy, const(movement.crouch.friction)

[State -2, movement.crouch.friction.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 109
value = const(movement.crouch.friction.threshold)

[State -2, enemy, movement.crouch.friction.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1009
value = enemy, const(movement.crouch.friction.threshold)

[State -2, movement.down.bounce.groundlevel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 110
value = const(movement.down.bounce.groundlevel)

[State -2, enemy, movement.down.bounce.groundlevel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1010
value = enemy, const(movement.down.bounce.groundlevel)

[State -2, movement.down.bounce.offset.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 111
value = const(movement.down.bounce.offset.x)

[State -2, enemy, movement.down.bounce.offset.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1011
value = enemy, const(movement.down.bounce.offset.x)

[State -2, movement.down.bounce.offset.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 112
value = const(movement.down.bounce.offset.y)

[State -2, enemy, movement.down.bounce.offset.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1012
value = enemy, const(movement.down.bounce.offset.y)

[State -2, movement.down.bounce.yaccel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 113
value = const(movement.down.bounce.yaccel)

[State -2, enemy, movement.down.bounce.yaccel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1013
value = enemy, const(movement.down.bounce.yaccel)

[State -2, movement.down.friction.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 114
value = const(movement.down.friction.threshold)

[State -2, enemy, movement.down.friction.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1014
value = enemy, const(movement.down.friction.threshold)

[State -2, movement.down.gethit.offset.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 115
value = const(movement.down.gethit.offset.x)

[State -2, enemy, movement.down.gethit.offset.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1015
value = enemy, const(movement.down.gethit.offset.x)

[State -2, movement.down.gethit.offset.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 116
value = const(movement.down.gethit.offset.y)

[State -2, enemy, movement.down.gethit.offset.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1016
value = enemy, const(movement.down.gethit.offset.y)

[State -2, movement.stand.friction]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 117
value = const(movement.stand.friction)

[State -2, enemy, movement.stand.friction]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1017
value = enemy, const(movement.stand.friction)

[State -2, movement.stand.friction.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 118
value = const(movement.stand.friction.threshold)

[State -2, enemy, movement.stand.friction.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1018
value = enemy, const(movement.stand.friction.threshold)

[State -2, movement.yaccel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 119
value = const(movement.yaccel)

[State -2, enemy, movement.yaccel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1019
value = enemy, const(movement.yaccel)

[State -2, size.air.back]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 120
value = const(size.air.back)

[State -2, enemy, size.air.back]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1020
value = enemy, const(size.air.back)

[State -2, size.air.front]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 121
value = const(size.air.front)

[State -2, enemy, size.air.front]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1021
value = enemy, const(size.air.front)

[State -2, size.attack.depth.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 122
value = const(size.attack.depth.bottom)

[State -2, enemy, size.attack.depth.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1022
value = enemy, const(size.attack.depth.bottom)

[State -2, size.attack.depth.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 123
value = const(size.attack.depth.top)

[State -2, enemy, size.attack.depth.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1023
value = enemy, const(size.attack.depth.top)

[State -2, size.attack.dist]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 124
value = const(size.attack.dist)

[State -2, enemy, size.attack.dist]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1024
value = enemy, const(size.attack.dist)

[State -2, size.attack.dist.depth.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 125
value = const(size.attack.dist.depth.bottom)

[State -2, enemy, size.attack.dist.depth.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1025
value = enemy, const(size.attack.dist.depth.bottom)

[State -2, size.attack.dist.depth.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 126
value = const(size.attack.dist.depth.top)

[State -2, enemy, size.attack.dist.depth.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1026
value = enemy, const(size.attack.dist.depth.top)

[State -2, size.attack.dist.height.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 127
value = const(size.attack.dist.height.bottom)

[State -2, enemy, size.attack.dist.height.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1027
value = enemy, const(size.attack.dist.height.bottom)

[State -2, size.attack.dist.height.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 128
value = const(size.attack.dist.height.top)

[State -2, enemy, size.attack.dist.height.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1028
value = enemy, const(size.attack.dist.height.top)

[State -2, size.attack.dist.width.back]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 129
value = const(size.attack.dist.width.back)

[State -2, enemy, size.attack.dist.width.back]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1029
value = enemy, const(size.attack.dist.width.back)

[State -2, size.depth.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 130
value = const(size.depth.bottom)

[State -2, enemy, size.depth.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1030
value = enemy, const(size.depth.bottom)

[State -2, size.depth.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 131
value = const(size.depth.top)

[State -2, enemy, size.depth.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1031
value = enemy, const(size.depth.top)

[State -2, size.draw.offset.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 132
value = const(size.draw.offset.x)

[State -2, enemy, size.draw.offset.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1032
value = enemy, const(size.draw.offset.x)

[State -2, size.draw.offset.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 133
value = const(size.draw.offset.y)

[State -2, enemy, size.draw.offset.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1033
value = enemy, const(size.draw.offset.y)

[State -2, size.ground.back]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 134
value = const(size.ground.back)

[State -2, enemy, size.ground.back]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1034
value = enemy, const(size.ground.back)

[State -2, size.ground.front]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 135
value = const(size.ground.front)

[State -2, enemy, size.ground.front]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1035
value = enemy, const(size.ground.front)

[State -2, size.head.pos.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 136
value = const(size.head.pos.x)

[State -2, enemy, size.head.pos.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1036
value = enemy, const(size.head.pos.x)

[State -2, size.head.pos.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 137
value = const(size.head.pos.y)

[State -2, enemy, size.head.pos.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1037
value = enemy, const(size.head.pos.y)

[State -2, size.height]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 138
value = const(size.height)

[State -2, enemy, size.height]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1038
value = enemy, const(size.height)

[State -2, size.mid.pos.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 139
value = const(size.mid.pos.x)

[State -2, enemy, size.mid.pos.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1039
value = enemy, const(size.mid.pos.x)

[State -2, size.mid.pos.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 140
value = const(size.mid.pos.y)

[State -2, enemy, size.mid.pos.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1040
value = enemy, const(size.mid.pos.y)

[State -2, size.proj.attack.dist]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 141
value = const(size.proj.attack.dist)

[State -2, enemy, size.proj.attack.dist]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1041
value = enemy, const(size.proj.attack.dist)

[State -2, size.proj.attack.dist.depth.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 142
value = const(size.proj.attack.dist.depth.bottom)

[State -2, enemy, size.proj.attack.dist.depth.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1042
value = enemy, const(size.proj.attack.dist.depth.bottom)

[State -2, size.proj.attack.dist.depth.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 143
value = const(size.proj.attack.dist.depth.top)

[State -2, enemy, size.proj.attack.dist.depth.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1043
value = enemy, const(size.proj.attack.dist.depth.top)

[State -2, size.proj.attack.dist.height.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 144
value = const(size.proj.attack.dist.height.bottom)

[State -2, enemy, size.proj.attack.dist.height.bottom]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1044
value = enemy, const(size.proj.attack.dist.height.bottom)

[State -2, size.proj.attack.dist.height.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 145
value = const(size.proj.attack.dist.height.top)

[State -2, enemy, size.proj.attack.dist.height.top]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1045
value = enemy, const(size.proj.attack.dist.height.top)

[State -2, size.proj.attack.dist.width.back]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 146
value = const(size.proj.attack.dist.width.back)

[State -2, enemy, size.proj.attack.dist.width.back]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1046
value = enemy, const(size.proj.attack.dist.width.back)

[State -2, size.proj.doscale]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 118
value = const(size.proj.doscale)

[State -2, enemy, size.proj.doscale]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1018
value = enemy, const(size.proj.doscale)

[State -2, size.pushfactor]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 147
value = const(size.pushfactor)

[State -2, enemy, size.pushfactor]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1047
value = enemy, const(size.pushfactor)

[State -2, size.shadowoffset]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 148
value = const(size.shadowoffset)

[State -2, enemy, size.shadowoffset]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1048
value = enemy, const(size.shadowoffset)

[State -2, size.weight]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 119
value = const(size.weight)

[State -2, enemy, size.weight]
type = VarSet
trigger1 = 1
ignorehitpause = 1
v = 1019
value = enemy, const(size.weight)

[State -2, size.xscale]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 149
value = const(size.xscale)

[State -2, enemy, size.xscale]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1049
value = enemy, const(size.xscale)

[State -2, size.yscale]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 150
value = const(size.yscale)

[State -2, enemy, size.yscale]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1050
value = enemy, const(size.yscale)

[State -2, velocity.air.gethit.airrecover.add.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 151
value = const(velocity.air.gethit.airrecover.add.x)

[State -2, enemy, velocity.air.gethit.airrecover.add.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1051
value = enemy, const(velocity.air.gethit.airrecover.add.x)

[State -2, velocity.air.gethit.airrecover.add.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 152
value = const(velocity.air.gethit.airrecover.add.y)

[State -2, enemy, velocity.air.gethit.airrecover.add.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1052
value = enemy, const(velocity.air.gethit.airrecover.add.y)

[State -2, velocity.air.gethit.airrecover.back]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 153
value = const(velocity.air.gethit.airrecover.back)

[State -2, enemy, velocity.air.gethit.airrecover.back]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1053
value = enemy, const(velocity.air.gethit.airrecover.back)

[State -2, velocity.air.gethit.airrecover.down]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 154
value = const(velocity.air.gethit.airrecover.down)

[State -2, enemy, velocity.air.gethit.airrecover.down]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1054
value = enemy, const(velocity.air.gethit.airrecover.down)

[State -2, velocity.air.gethit.airrecover.fwd]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 155
value = const(velocity.air.gethit.airrecover.fwd)

[State -2, enemy, velocity.air.gethit.airrecover.fwd]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1055
value = enemy, const(velocity.air.gethit.airrecover.fwd)

[State -2, velocity.air.gethit.airrecover.mul.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 156
value = const(velocity.air.gethit.airrecover.mul.x)

[State -2, enemy, velocity.air.gethit.airrecover.mul.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1056
value = enemy, const(velocity.air.gethit.airrecover.mul.x)

[State -2, velocity.air.gethit.airrecover.mul.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 157
value = const(velocity.air.gethit.airrecover.mul.y)

[State -2, enemy, velocity.air.gethit.airrecover.mul.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1057
value = enemy, const(velocity.air.gethit.airrecover.mul.y)

[State -2, velocity.air.gethit.airrecover.up]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 158
value = const(velocity.air.gethit.airrecover.up)

[State -2, enemy, velocity.air.gethit.airrecover.up]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1058
value = enemy, const(velocity.air.gethit.airrecover.up)

[State -2, velocity.air.gethit.groundrecover.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 159
value = const(velocity.air.gethit.groundrecover.x)

[State -2, enemy, velocity.air.gethit.groundrecover.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1059
value = enemy, const(velocity.air.gethit.groundrecover.x)

[State -2, velocity.air.gethit.groundrecover.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 160
value = const(velocity.air.gethit.groundrecover.y)

[State -2, enemy, velocity.air.gethit.groundrecover.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1060
value = enemy, const(velocity.air.gethit.groundrecover.y)

[State -2, velocity.air.gethit.ko.add.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 161
value = const(velocity.air.gethit.ko.add.x)

[State -2, enemy, velocity.air.gethit.ko.add.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1061
value = enemy, const(velocity.air.gethit.ko.add.x)

[State -2, velocity.air.gethit.ko.add.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 162
value = const(velocity.air.gethit.ko.add.y)

[State -2, enemy, velocity.air.gethit.ko.add.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1062
value = enemy, const(velocity.air.gethit.ko.add.y)

[State -2, velocity.air.gethit.ko.ymin]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 163
value = const(velocity.air.gethit.ko.ymin)

[State -2, enemy, velocity.air.gethit.ko.ymin]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1063
value = enemy, const(velocity.air.gethit.ko.ymin)

[State -2, velocity.airjump.back.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 164
value = const(velocity.airjump.back.x)

[State -2, enemy, velocity.airjump.back.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1064
value = enemy, const(velocity.airjump.back.x)

[State -2, velocity.airjump.down.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 165
value = const(velocity.airjump.down.x)

[State -2, enemy, velocity.airjump.down.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1065
value = enemy, const(velocity.airjump.down.x)

[State -2, velocity.airjump.down.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 166
value = const(velocity.airjump.down.y)

[State -2, enemy, velocity.airjump.down.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1066
value = enemy, const(velocity.airjump.down.y)

[State -2, velocity.airjump.down.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 167
value = const(velocity.airjump.down.z)

[State -2, enemy, velocity.airjump.down.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1067
value = enemy, const(velocity.airjump.down.z)

[State -2, velocity.airjump.fwd.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 168
value = const(velocity.airjump.fwd.x)

[State -2, enemy, velocity.airjump.fwd.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1068
value = enemy, const(velocity.airjump.fwd.x)

[State -2, velocity.airjump.neu.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 169
value = const(velocity.airjump.neu.x)

[State -2, enemy, velocity.airjump.neu.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1069
value = enemy, const(velocity.airjump.neu.x)

[State -2, velocity.airjump.up.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 170
value = const(velocity.airjump.up.x)

[State -2, enemy, velocity.airjump.up.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1070
value = enemy, const(velocity.airjump.up.x)

[State -2, velocity.airjump.up.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 171
value = const(velocity.airjump.up.y)

[State -2, enemy, velocity.airjump.up.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1071
value = enemy, const(velocity.airjump.up.y)

[State -2, velocity.airjump.up.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 172
value = const(velocity.airjump.up.z)

[State -2, enemy, velocity.airjump.up.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1072
value = enemy, const(velocity.airjump.up.z)

[State -2, velocity.airjump.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 173
value = const(velocity.airjump.y)

[State -2, enemy, velocity.airjump.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1073
value = enemy, const(velocity.airjump.y)

[State -2, velocity.ground.gethit.ko.add.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 174
value = const(velocity.ground.gethit.ko.add.x)

[State -2, enemy, velocity.ground.gethit.ko.add.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1074
value = enemy, const(velocity.ground.gethit.ko.add.x)

[State -2, velocity.ground.gethit.ko.add.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 175
value = const(velocity.ground.gethit.ko.add.y)

[State -2, enemy, velocity.ground.gethit.ko.add.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1075
value = enemy, const(velocity.ground.gethit.ko.add.y)

[State -2, velocity.ground.gethit.ko.xmul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 176
value = const(velocity.ground.gethit.ko.xmul)

[State -2, enemy, velocity.ground.gethit.ko.xmul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1076
value = enemy, const(velocity.ground.gethit.ko.xmul)

[State -2, velocity.ground.gethit.ko.ymin]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 177
value = const(velocity.ground.gethit.ko.ymin)

[State -2, enemy, velocity.ground.gethit.ko.ymin]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1077
value = enemy, const(velocity.ground.gethit.ko.ymin)

[State -2, velocity.jump.back.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 178
value = const(velocity.jump.back.x)

[State -2, enemy, velocity.jump.back.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1078
value = enemy, const(velocity.jump.back.x)

[State -2, velocity.jump.down.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 179
value = const(velocity.jump.down.x)

[State -2, enemy, velocity.jump.down.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1079
value = enemy, const(velocity.jump.down.x)

[State -2, velocity.jump.down.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 180
value = const(velocity.jump.down.y)

[State -2, enemy, velocity.jump.down.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1080
value = enemy, const(velocity.jump.down.y)

[State -2, velocity.jump.down.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 181
value = const(velocity.jump.down.z)

[State -2, enemy, velocity.jump.down.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1081
value = enemy, const(velocity.jump.down.z)

[State -2, velocity.jump.fwd.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 182
value = const(velocity.jump.fwd.x)

[State -2, enemy, velocity.jump.fwd.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1082
value = enemy, const(velocity.jump.fwd.x)

[State -2, velocity.jump.neu.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 183
value = const(velocity.jump.neu.x)

[State -2, enemy, velocity.jump.neu.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1083
value = enemy, const(velocity.jump.neu.x)

[State -2, velocity.jump.up.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 184
value = const(velocity.jump.up.x)

[State -2, enemy, velocity.jump.up.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1084
value = enemy, const(velocity.jump.up.x)

[State -2, velocity.jump.up.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 185
value = const(velocity.jump.up.y)

[State -2, enemy, velocity.jump.up.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1085
value = enemy, const(velocity.jump.up.y)

[State -2, velocity.jump.up.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 186
value = const(velocity.jump.up.z)

[State -2, enemy, velocity.jump.up.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1086
value = enemy, const(velocity.jump.up.z)

[State -2, velocity.jump.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 187
value = const(velocity.jump.y)

[State -2, enemy, velocity.jump.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1087
value = enemy, const(velocity.jump.y)

[State -2, velocity.run.back.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 188
value = const(velocity.run.back.x)

[State -2, enemy, velocity.run.back.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1088
value = enemy, const(velocity.run.back.x)

[State -2, velocity.run.back.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 189
value = const(velocity.run.back.y)

[State -2, enemy, velocity.run.back.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1089
value = enemy, const(velocity.run.back.y)

[State -2, velocity.run.down.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 190
value = const(velocity.run.down.x)

[State -2, enemy, velocity.run.down.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1090
value = enemy, const(velocity.run.down.x)

[State -2, velocity.run.down.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 191
value = const(velocity.run.down.y)

[State -2, enemy, velocity.run.down.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1091
value = enemy, const(velocity.run.down.y)

[State -2, velocity.run.down.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 192
value = const(velocity.run.down.z)

[State -2, enemy, velocity.run.down.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1092
value = enemy, const(velocity.run.down.z)

[State -2, velocity.run.fwd.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 193
value = const(velocity.run.fwd.x)

[State -2, enemy, velocity.run.fwd.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1093
value = enemy, const(velocity.run.fwd.x)

[State -2, velocity.run.fwd.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 194
value = const(velocity.run.fwd.y)

[State -2, enemy, velocity.run.fwd.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1094
value = enemy, const(velocity.run.fwd.y)

[State -2, velocity.run.up.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 195
value = const(velocity.run.up.x)

[State -2, enemy, velocity.run.up.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1095
value = enemy, const(velocity.run.up.x)

[State -2, velocity.run.up.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 196
value = const(velocity.run.up.y)

[State -2, enemy, velocity.run.up.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1096
value = enemy, const(velocity.run.up.y)

[State -2, velocity.run.up.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 197
value = const(velocity.run.up.z)

[State -2, enemy, velocity.run.up.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1097
value = enemy, const(velocity.run.up.z)

[State -2, velocity.runjump.back.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 198
value = const(velocity.runjump.back.x)

[State -2, enemy, velocity.runjump.back.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1098
value = enemy, const(velocity.runjump.back.x)

[State -2, velocity.runjump.back.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 199
value = const(velocity.runjump.back.y)

[State -2, enemy, velocity.runjump.back.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1099
value = enemy, const(velocity.runjump.back.y)

[State -2, velocity.runjump.down.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 200
value = const(velocity.runjump.down.x)

[State -2, enemy, velocity.runjump.down.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1100
value = enemy, const(velocity.runjump.down.x)

[State -2, velocity.runjump.down.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 201
value = const(velocity.runjump.down.y)

[State -2, enemy, velocity.runjump.down.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1101
value = enemy, const(velocity.runjump.down.y)

[State -2, velocity.runjump.down.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 202
value = const(velocity.runjump.down.z)

[State -2, enemy, velocity.runjump.down.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1102
value = enemy, const(velocity.runjump.down.z)

[State -2, velocity.runjump.fwd.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 203
value = const(velocity.runjump.fwd.x)

[State -2, enemy, velocity.runjump.fwd.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1103
value = enemy, const(velocity.runjump.fwd.x)

[State -2, velocity.runjump.up.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 204
value = const(velocity.runjump.up.x)

[State -2, enemy, velocity.runjump.up.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1104
value = enemy, const(velocity.runjump.up.x)

[State -2, velocity.runjump.up.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 205
value = const(velocity.runjump.up.y)

[State -2, enemy, velocity.runjump.up.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1105
value = enemy, const(velocity.runjump.up.y)

[State -2, velocity.runjump.up.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 206
value = const(velocity.runjump.up.z)

[State -2, enemy, velocity.runjump.up.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1106
value = enemy, const(velocity.runjump.up.z)

[State -2, velocity.runjump.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 207
value = const(velocity.runjump.y)

[State -2, enemy, velocity.runjump.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1107
value = enemy, const(velocity.runjump.y)

[State -2, velocity.walk.back.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 208
value = const(velocity.walk.back.x)

[State -2, enemy, velocity.walk.back.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1108
value = enemy, const(velocity.walk.back.x)

[State -2, velocity.walk.down.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 209
value = const(velocity.walk.down.x)

[State -2, enemy, velocity.walk.down.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1109
value = enemy, const(velocity.walk.down.x)

[State -2, velocity.walk.down.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 210
value = const(velocity.walk.down.y)

[State -2, enemy, velocity.walk.down.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1110
value = enemy, const(velocity.walk.down.y)

[State -2, velocity.walk.down.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 211
value = const(velocity.walk.down.z)

[State -2, enemy, velocity.walk.down.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1111
value = enemy, const(velocity.walk.down.z)

[State -2, velocity.walk.fwd.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 212
value = const(velocity.walk.fwd.x)

[State -2, enemy, velocity.walk.fwd.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1112
value = enemy, const(velocity.walk.fwd.x)

[State -2, velocity.walk.up.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 213
value = const(velocity.walk.up.x)

[State -2, enemy, velocity.walk.up.x]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1113
value = enemy, const(velocity.walk.up.x)

[State -2, velocity.walk.up.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 214
value = const(velocity.walk.up.y)

[State -2, enemy, velocity.walk.up.y]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1114
value = enemy, const(velocity.walk.up.y)

[State -2, velocity.walk.up.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 215
value = const(velocity.walk.up.z)

[State -2, enemy, velocity.walk.up.z]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1115
value = enemy, const(velocity.walk.up.z)

[State -2, default.attack.lifetopowermul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 216
value = const(default.attack.lifetopowermul)

[State -2, enemy, default.attack.lifetopowermul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1116
value = enemy, const(default.attack.lifetopowermul)

[State -2, super.attack.lifetopowermul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 217
value = const(super.attack.lifetopowermul)

[State -2, enemy, super.attack.lifetopowermul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1117
value = enemy, const(super.attack.lifetopowermul)

[State -2, default.gethit.lifetopowermul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 218
value = const(default.gethit.lifetopowermul)

[State -2, enemy, default.gethit.lifetopowermul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1118
value = enemy, const(default.gethit.lifetopowermul)

[State -2, super.gethit.lifetopowermul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 219
value = const(super.gethit.lifetopowermul)

[State -2, enemy, super.gethit.lifetopowermul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1119
value = enemy, const(super.gethit.lifetopowermul)

[State -2, super.targetdefencemul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 220
value = const(super.targetdefencemul)

[State -2, enemy, super.targetdefencemul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1120
value = enemy, const(super.targetdefencemul)

[State -2, default.lifetoguardpointsmul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 221
value = const(default.lifetoguardpointsmul)

[State -2, enemy, default.lifetoguardpointsmul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1121
value = enemy, const(default.lifetoguardpointsmul)

[State -2, super.lifetoguardpointsmul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 222
value = const(super.lifetoguardpointsmul)

[State -2, enemy, super.lifetoguardpointsmul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1122
value = enemy, const(super.lifetoguardpointsmul)

[State -2, default.lifetodizzypointsmul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 223
value = const(default.lifetodizzypointsmul)

[State -2, enemy, default.lifetodizzypointsmul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1123
value = enemy, const(default.lifetodizzypointsmul)

[State -2, super.lifetodizzypointsmul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 224
value = const(super.lifetodizzypointsmul)

[State -2, enemy, super.lifetodizzypointsmul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1124
value = enemy, const(super.lifetodizzypointsmul)

[State -2, default.lifetoredlifemul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 225
value = const(default.lifetoredlifemul)

[State -2, enemy, default.lifetoredlifemul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1125
value = enemy, const(default.lifetoredlifemul)

[State -2, super.lifetoredlifemul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 226
value = const(super.lifetoredlifemul)

[State -2, enemy, super.lifetoredlifemul]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1126
value = enemy, const(super.lifetoredlifemul)

[State -2, default.legacygamedistancespec]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 227
value = const(default.legacygamedistancespec)

[State -2, enemy, default.legacygamedistancespec]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1127
value = enemy, const(default.legacygamedistancespec)

[State -2, default.legacyfallyvelyaccel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 228
value = const(default.legacyfallyvelyaccel)

[State -2, enemy, default.legacyfallyvelyaccel]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1128
value = enemy, const(default.legacyfallyvelyaccel)

[State -2, input.pauseonhitpause]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 229
value = const(input.pauseonhitpause)

[State -2, enemy, input.pauseonhitpause]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1129
value = enemy, const(input.pauseonhitpause)

[State -2, input.fbflipenemydistance]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 230
value = const(input.fbflipenemydistance)

[State -2, enemy, input.fbflipenemydistance]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1130
value = enemy, const(input.fbflipenemydistance)

[State -2, vg.pin.common]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 231
value = const(vg.pin.common)

[State -2, enemy, vg.pin.common]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1131
value = enemy, const(vg.pin.common)

[State -2, vg.own]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 232
value = const(vg.own)

[State -2, enemy, vg.own]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1132
value = enemy, const(vg.own)

[State -2, movement.jump.changeanim.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 233
value = const(movement.jump.changeanim.threshold)

[State -2, enemy, movement.jump.changeanim.threshold]
type = VarSet
trigger1 = 1
ignorehitpause = 1
fv = 1133
value = enemy, const(movement.jump.changeanim.threshold)
