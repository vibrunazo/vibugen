; The commands IKEMEN GO's common states read for walking and jumping (the configuration's are blank), and the ones
; the tracer reads.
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

[Command]
name = "b"
command = b
time = 1

[Command]
name = "c"
command = c
time = 1

[Command]
name = "z"
command = z
time = 1

[Command]
name = "s"
command = s
time = 1

; Probe 55's run h2: a change of state from state -1 inside a hitpause (this controller's index is 0)
[Statedef -1]

[State -1, into 243 inside 242's hitpause]
type = ChangeState
trigger1 = stateno = 242 && movecontact = 1
ignorehitpause = 1
value = 243
