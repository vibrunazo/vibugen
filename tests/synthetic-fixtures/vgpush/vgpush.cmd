; The commands vgpush's states and the common states read (the configuration's are blank), the tracer's, and state
; -1.
[Command]
name = "FF"
command = F, F
time = 10

[Command]
name = "BB"
command = B, B
time = 10

[Command]
name = "holdfwd"
command = /$F
time = 1

[Command]
name = "holdback"
command = /$B
time = 1

[Command]
name = "holdup"
command = /$U
time = 1

[Command]
name = "holddown"
command = /$D
time = 1

[Command]
name = "holda"
command = /a
time = 1

[Command]
name = "a"
command = a
time = 1

[Command]
name = "x"
command = x
time = 1

[Command]
name = "y"
command = y
time = 1

[Command]
name = "z"
command = z
time = 1

[Command]
name = "b"
command = b
time = 1

[Command]
name = "c"
command = c
time = 1

[Statedef -1]

; At round state 2, into the set-up state once (it sets var(0)).
[State -1, into the set-up state]
type = ChangeState
trigger1 = roundstate = 2 && var(0) = 0
value = 1000

; Forward twice, standing with control: the run. Its value holds two assignments to one variable, each := giving the
; value it stored (100, then 0), with constant operands; its ctrl the same with computed ones (var(6) stays 0): 1.
[State -1, run]
type = ChangeState
triggerall = statetype = S && ctrl && stateno != 100
trigger1 = command = "FF"
value = (var(3) := 100) + (var(3) := 0)
ctrl = (var(5) := 2 + var(6)) - (var(5) := 1 + var(6))

; Back twice, standing with control: the hop back, its value the same with computed operands: 105.
[State -1, hop back]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "BB"
value = (var(7) := 105 + var(6)) + (var(7) := var(6))

; x, standing with control: state 1100 (PlayerPush 0); y: state 1200 (the long step).
[State -1, no push]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "x"
value = 1100

[State -1, the long step]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "y"
value = 1200

; z: state 1300 (back by PosAdd); b: state 1400 (a jump with one movecamera value); c: state 1500 (value, then
; movecamera, left out).
[State -1, back by PosAdd]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "z"
value = 1300

[State -1, jump]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "b"
value = 1400

[State -1, off the screen]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "c"
value = 1500
