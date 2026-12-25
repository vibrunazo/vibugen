; vgnear's commands: none is read. State -1 puts every player into the probe's first state.
[Command]
name = "holdy"
command = /y
time = 1

[Statedef -1]

[State -1, the probe]
type = ChangeState
trigger1 = roundstate = 2 && stateno != 1100
value = 1100
