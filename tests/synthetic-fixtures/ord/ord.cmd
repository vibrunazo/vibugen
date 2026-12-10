; A blank [Remap] entry (c) and one that remaps (x is read as y). vgc and vgx are this fixture's commands; the
; configuration's common command file gives the others the tracer reads.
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
