; The commands both of a pair have: `a` chooses run k.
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
buffer.time = 4

[Command]
name = "b"
command = b
time = 1

[Command]
name = "c"
command = c
time = 1

[Command]
name = "recovery"
command = x+y
time = 1

[Statedef -1]

[State -1, counted]
type = VarAdd
trigger1 = 1
var(7) = 1
