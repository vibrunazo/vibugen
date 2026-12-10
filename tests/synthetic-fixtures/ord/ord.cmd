; A blank [Remap] entry (c) and one that remaps (x is read as y). vgc and vgx are this fixture's commands, and a is
; the one the tracer reads for the Pause runs (the configuration's own "a" is blank, so it never completes).
[Remap]
c =
x = y

[Command]
name = "vgc"
command = c
time = 1

[Command]
name = "vgx"
command = x
time = 1

[Command]
name = "a"
command = a
time = 1
