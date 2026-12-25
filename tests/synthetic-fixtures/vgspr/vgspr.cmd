; vgspr's commands: none is read. State -1 puts both players into the probe's first state.
[Command]
name = "holdy"
command = /y
time = 1

[Statedef -1]

[State -1, the probe]
type = ChangeState
trigger1 = roundstate = 2 && movetype != H && stateno != [1100, 1499]
value = 1100
