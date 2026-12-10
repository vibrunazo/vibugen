; A blank [Remap] entry (c) and one that remaps (x is read as y). vgc and vgx are this fixture's commands, and a is
; the one the tracer reads for the Pause runs (the configuration's own "a" is blank, so it never completes). recovery
; is ord's own on a+b; the configuration's common command file adds a second, blank definition of it (probe 15).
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

[Command]
name = "recovery"
command = a+b
time = 1
