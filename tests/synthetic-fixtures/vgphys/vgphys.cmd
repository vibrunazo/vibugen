; The commands vgphys's walking state reads (the configuration's are blank), and the tracer's.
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

; At round state 2, into the set-up state once (it sets var(0)): its Statedef's anim sets the animation clock on the
; first tick of the comparison.
[State -1, into the set-up state]
type = ChangeState
trigger1 = roundstate = 2 && var(0) = 0
value = 1000

; 220 ticks after the set-up, P1 only into the controllers' state, with ChangeState's ctrl: P2 stays standing
[State -1, into the controllers' state, 3b]
type = ChangeState
trigger1 = var(1) = 220 && teamside = 1 && var(46) = 0
value = 2000
ctrl = 0
