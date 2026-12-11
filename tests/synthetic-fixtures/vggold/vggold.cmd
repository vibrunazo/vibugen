; vggold's commands and state -1, written for vibugen.
[Command]
name = "holdx"
command = /x
time = 1

[Statedef -1]

[State -1, into the fixture state]
type = ChangeState
trigger1 = roundstate = 2 && stateno != 1000
value = 1000
