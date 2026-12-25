; vghdp's commands: none is read. State -1 puts both players into the probe's first states, P2 again after each hit.
[Command]
name = "holdy"
command = /y
time = 1

[Statedef -1]

[State -1, P1]
type = ChangeState
trigger1 = roundstate = 2 && teamside = 1 && stateno = 0
value = 1000

[State -1, P2]
type = ChangeState
trigger1 = roundstate = 2 && teamside = 2 && stateno = 0
value = 2000
