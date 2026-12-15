; The commands vgedge's states and the common states read (the configuration's are blank), the tracer's, and state
; -1.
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

[Command]
name = "z"
command = z
time = 1

[Command]
name = "b"
command = b
time = 1

[Command]
name = "c"
command = c
time = 1

[Command]
name = "s"
command = s
time = 1

[Command]
name = "w"
command = w
time = 1

[Command]
name = "d"
command = d
time = 1

[Command]
name = "m"
command = m
time = 1

[Statedef -1]

; At round state 2, into the set-up state once (it sets var(0)).
[State -1, into the set-up state]
type = ChangeState
trigger1 = roundstate = 2 && var(0) = 0
value = 1000

; While a is held: noautoturn alone, so that a player that has turned to face the screen's edge stays turned.
[State -1, no automatic turn while a is held]
type = AssertSpecial
trigger1 = command = "holda"
flag = noautoturn

; Standing or walking with control: x turns (1100); y sets Width's edge part (1200); z its player part (1300); b
; jumps (1400); c lies down (1500, state type L); s writes Width's value with one value (1600); w jumps high
; (1700); d writes Width's player part and changes the state type (1800); m jumps high with a Clsn2 box that
; reaches below the feet (1710).
[State -1, turn]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "x"
value = 1100

[State -1, edge width]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "y"
value = 1200

[State -1, player width]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "z"
value = 1300

[State -1, jump]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "b"
value = 1400

[State -1, lie down]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "c"
value = 1500

[State -1, one width value]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "s"
value = 1600

[State -1, high jump]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "w"
value = 1700

; Added for probe 48j, before its run: d with down held goes to 1810. It comes before d's own entry, and no earlier
; run holds down with d.
[State -1, a state type change, then width]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "d" && command = "holddown"
value = 1810

[State -1, width and a state type change]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "d"
value = 1800

[State -1, high jump with a long box]
type = ChangeState
triggerall = statetype = S && ctrl
trigger1 = command = "m"
value = 1710
