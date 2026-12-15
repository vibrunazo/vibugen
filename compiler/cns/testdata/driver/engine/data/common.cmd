; A synthetic fixture for the driver's checks (vg_driver_test.go), written for vibugen. It stands where the IKEMEN GO
; release keeps a file of the same name, so that the oracle's pinned configuration finds it.
[Command]
name = "vg common"
command = /F
time = 1

; blank, as the release defines these names: they then exist for the command trigger (probe 15)
[Command]
name = "recovery"
command =
time = 1

[Command]
name = "menu"
command =
time = 1

; IKEMEN GO's own button and setting, as the release's tag commands use: the configuration's, never a scope failure
[Command]
name = "vg tag"
command = d
time = 1
buffer.hitpause = 0

; blank, as the release defines them after its tag commands, for the common states' walking and crouching: a character
; that has none of its own still compiles state 20 and its like, and they never hold
[Command]
name = "holdfwd"
command =
time = 1
buffer.time = 1
buffer.hitpause = 1
buffer.pauseend = 1

[Command]
name = "holdback"
command =
time = 1
buffer.time = 1
buffer.hitpause = 1
buffer.pauseend = 1

[Command]
name = "holdup"
command =
time = 1
buffer.time = 1
buffer.hitpause = 1
buffer.pauseend = 1

[Command]
name = "holddown"
command =
time = 1
buffer.time = 1
buffer.hitpause = 1
buffer.pauseend = 1
