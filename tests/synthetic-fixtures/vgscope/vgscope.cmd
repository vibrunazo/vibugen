; One IKEMEN GO command key and one IKEMEN GO command setting, which the scope check fails on, and MUGEN's charge,
; which it does not.
[Command]
name = "ikemen key"
command = d
time = 1

[Command]
name = "ikemen setting"
command = a
time = 1
buffer.hitpause = 0

[Command]
name = "mugen charge"
command = ~30a
time = 15

; [Remap] and [Defaults]: MUGEN's keys, which the check leaves be, and IKEMEN GO's: its button d remapped (to itself,
; so the command above still writes d), a button remapped to its button w, its button m remapped to a (so the command
; below that writes m compiles to a and is reported at the remap line only), and a default only IKEMEN GO has. The
; second [Defaults] is not applied (the compiler applies the first), so it is not checked.
[Remap]
x = x
d = d
y = w
m = a

[Defaults]
command.time = 15
command.buffer.time = 1
command.steptime = 2

[Defaults]
command.buffer.shared = 1

[Command]
name = "remapped m"
command = m
time = 1
