; vggold's commands and state -1, written for vibugen.
[Command]
name = "holdx"
command = /x
time = 1

[Command]
name = "holdy"
command = /y
time = 1

[Statedef -1]

[State -1, into the golden state]
type = ChangeState
trigger1 = roundstate = 2 && command = "holdy" && stateno != 1100
value = 1100

[State -1, into the fixture state]
type = ChangeState
trigger1 = roundstate = 2 && stateno != 1000 && stateno != 1100
value = 1000
