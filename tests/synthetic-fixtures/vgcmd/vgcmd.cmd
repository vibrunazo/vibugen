; vgcmd's commands, written for vibugen (Milestone 1a step 5, probe 30: oracle/probes/p30-commands.md). Each command is
; one case of the matcher; state -1 stores each one's state in a variable of its own every tick. No [Defaults]: each
; command has IKEMEN GO's own time, 15, and buffer.time, 1, unless it writes its own. The probe presses only a, b, c,
; x, y, z and the directions: s is the start button.

; v1: a single press
[Command]
name = "x"
command = x

; v2: a release of a key, which also reads 1 on the first tick after a reset
[Command]
name = "rel_a"
command = ~a

; v3: a release after a charge of 30 ticks
[Command]
name = "ch30a"
command = ~30a

; v4: a direction held
[Command]
name = "holdF"
command = /F

; v5: a charge motion
[Command]
name = "chB_F_a"
command = ~30B, F, a

; v6: a quarter circle with a window of 10 ticks
[Command]
name = "qcfx10"
command = ~D, DF, F, x
time = 10

; v7: a quarter circle with the time left at its default
[Command]
name = "qcfa"
command = ~D, DF, F, a

; v8, v9: ">" after the diagonal, and on the button after the motion (docs/ikemen-vs-mugen.md); v10 without either
[Command]
name = "gtF"
command = ~D, DF, >F, c

[Command]
name = "gtc"
command = ~D, DF, F, >c

[Command]
name = "qcfc"
command = ~D, DF, F, c

; v11: ">" kept; v12: ">" broken by a key between; v13: the same steps without ">"
[Command]
name = "gtkept"
command = a, >b

[Command]
name = "gtbroken"
command = y, >z

[Command]
name = "nogt"
command = y, z

; v14, v15: "$D" against D; v16, v17: "$F" against F
[Command]
name = "dollarD"
command = $D

[Command]
name = "plainD"
command = D

[Command]
name = "dollarF"
command = $F

[Command]
name = "plainF"
command = F

; v18: two buttons together
[Command]
name = "ab"
command = a+b

; v19, v20: the same key, with buffer.time 1 and 5
[Command]
name = "buf1"
command = z
buffer.time = 1

[Command]
name = "buf5"
command = z
buffer.time = 5

; v21: a repeated direction (the compiler expands it to F, >~F, >F); v22: a key between
[Command]
name = "FF"
command = F, F

[Command]
name = "FxF"
command = F, x, F

; v23: back and forward together
[Command]
name = "socdBF"
command = $B+$F

; v24: one name defined twice
[Command]
name = "twice"
command = b+c

[Command]
name = "twice"
command = ~D, DF, F, y

; v25: a motion whose button is already held
[Command]
name = "heldb"
command = ~D, DF, F, b

; The state each tick stores every command's state, then enters the fixture state once the round starts.
[Statedef -1]

[State -1, v1]
type = VarSet
trigger1 = 1
var(1) = command = "x"

[State -1, v2]
type = VarSet
trigger1 = 1
var(2) = command = "rel_a"

[State -1, v3]
type = VarSet
trigger1 = 1
var(3) = command = "ch30a"

[State -1, v4]
type = VarSet
trigger1 = 1
var(4) = command = "holdF"

[State -1, v5]
type = VarSet
trigger1 = 1
var(5) = command = "chB_F_a"

[State -1, v6]
type = VarSet
trigger1 = 1
var(6) = command = "qcfx10"

[State -1, v7]
type = VarSet
trigger1 = 1
var(7) = command = "qcfa"

[State -1, v8]
type = VarSet
trigger1 = 1
var(8) = command = "gtF"

[State -1, v9]
type = VarSet
trigger1 = 1
var(9) = command = "gtc"

[State -1, v10]
type = VarSet
trigger1 = 1
var(10) = command = "qcfc"

[State -1, v11]
type = VarSet
trigger1 = 1
var(11) = command = "gtkept"

[State -1, v12]
type = VarSet
trigger1 = 1
var(12) = command = "gtbroken"

[State -1, v13]
type = VarSet
trigger1 = 1
var(13) = command = "nogt"

[State -1, v14]
type = VarSet
trigger1 = 1
var(14) = command = "dollarD"

[State -1, v15]
type = VarSet
trigger1 = 1
var(15) = command = "plainD"

[State -1, v16]
type = VarSet
trigger1 = 1
var(16) = command = "dollarF"

[State -1, v17]
type = VarSet
trigger1 = 1
var(17) = command = "plainF"

[State -1, v18]
type = VarSet
trigger1 = 1
var(18) = command = "ab"

[State -1, v19]
type = VarSet
trigger1 = 1
var(19) = command = "buf1"

[State -1, v20]
type = VarSet
trigger1 = 1
var(20) = command = "buf5"

[State -1, v21]
type = VarSet
trigger1 = 1
var(21) = command = "FF"

[State -1, v22]
type = VarSet
trigger1 = 1
var(22) = command = "FxF"

[State -1, v23]
type = VarSet
trigger1 = 1
var(23) = command = "socdBF"

[State -1, v24]
type = VarSet
trigger1 = 1
var(24) = command = "twice"

[State -1, v25]
type = VarSet
trigger1 = 1
var(25) = command = "heldb"

[State -1, into the fixture state]
type = ChangeState
trigger1 = roundstate = 2 && stateno != 1000
value = 1000
