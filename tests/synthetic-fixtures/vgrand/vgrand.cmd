; The commands vgrand's states and the common states read (vgcommon's), the tracer's, and state -1: vgcommon's,
; and x into state 1100.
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

; While a is held: noautoturn alone, so that a walk past P2 does not turn until a is let go.
[State -1, no automatic turn while a is held]
type = AssertSpecial
trigger1 = command = "holda"
flag = noautoturn

; x, standing with control: state 1100 (the draws).
[State -1, the draws]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "x"
value = 1100
