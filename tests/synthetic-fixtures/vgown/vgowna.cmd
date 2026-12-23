; vgowna's commands: "lp" is the key a and comes fifth, "recovery" the key x and sixth.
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
name = "lp"
command = /a
time = 1

[Command]
name = "recovery"
command = /x
time = 1

[Command]
name = "kill"
command = z+s
time = 1

[Command]
name = "throw"
command = z
time = 1

[Command]
name = "hit"
command = s
time = 1

[Command]
name = "two"
command = /b
time = 1

; How often its own state -1 runs
[Statedef -1]

[State -1, counted]
type = VarAdd
trigger1 = 1
var(3) = 1
