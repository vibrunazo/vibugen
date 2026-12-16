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

; the release's two tag commands, copied from IKEMEN GO v1.0.0's data/common.cmd lines 14-28 under IKEMEN GO's MIT
; licence (compiler/cns/LICENCE-IKEMEN-GO.txt): with them a character built in the tests has all the names a build
; with the release's configuration has
[Command]
name = "TagShiftBack"
command = d
time = 1
buffer.time = 1
buffer.hitpause = 1
buffer.pauseend = 1

[Command]
name = "TagShiftFwd"
command = w
time = 1
buffer.time = 1
buffer.hitpause = 1
buffer.pauseend = 1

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

; blank, as the release defines them after its button names, the three of those no benchmark character defines itself
[Command]
name = "d"
command =
time = 1
buffer.time = 1
buffer.hitpause = 1
buffer.pauseend = 1

[Command]
name = "w"
command =
time = 1
buffer.time = 1
buffer.hitpause = 1
buffer.pauseend = 1

[Command]
name = "m"
command =
time = 1
buffer.time = 1
buffer.hitpause = 1
buffer.pauseend = 1
