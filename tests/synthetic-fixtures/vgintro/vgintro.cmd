; The commands vgintro's states and the common states read (vgcommon's) and the tracer's; state -1 runs nothing
; that changes a state, so that what the round's start does to a player shows (Milestone 1b step 7, probe 49).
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
[State -1, no automatic turn while a is held]
type = AssertSpecial
trigger1 = command = "holda"
flag = noautoturn
