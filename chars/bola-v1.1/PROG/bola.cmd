; BOLA.CMD
;
;
;
;
; The CMD file.
;
; Two parts: 1. Command definition and  2. State entry
; (state entry is after the commands def section)
;
; 1. Command definition
; ---------------------
; Note: The commands are CASE-SENSITIVE, and so are the command names.
; The eight directions are:
;   B, DB, D, DF, F, UF, U, UB     (all CAPS)
;   corresponding to back, down-back, down, downforward, etc.
; The six buttons are:
;   a, b, c, x, y, z               (all lower case)
;   In default key config, abc are are the bottom, and xyz are on the
;   top row. For 2 button characters, we recommend you use a and b.
;   For 6 button characters, use abc for kicks and xyz for punches.
;
; Each [Command] section defines a command that you can use for
; state entry, as well as in the CNS file.
; The command section should look like:
;
;   [Command]
;   name = some_name
;   command = the_command
;   time = time (optional -- defaults to 15 if omitted)
;
; - some_name
;   A name to give that command. You'll use this name to refer to
;   that command in the state entry, as well as the CNS. It is case-
;   sensitive (QCB_a is NOT the same as Qcb_a or QCB_A).
;
; - command
;   list of buttons or directions, separated by commas.
;   Directions and buttons can be preceded by special characters:
;   slash (/) - means the key must be held down
;          egs. command = /D       ;hold the down direction
;               command = /DB, a   ;hold down-back while you press a
;   tilde (~) - to detect key releases
;          egs. command = ~a       ;release the a button
;               command = ~D, F, a ;release down, press fwd, then a
;          If you want to detect "charge moves", you can specify
;          the time the key must be held down for (in game-ticks)
;          egs. command = ~30a     ;hold a for at least 30 ticks, then release
;   dollar ($) - Direction-only: detect as 4-way
;          egs. command = $D       ;will detect if D, DB or DF is held
;               command = $B       ;will detect if B, DB or UB is held
;   plus (+) - Buttons only: simultaneous press
;          egs. command = a+b      ;press a and b at the same time
;               command = x+y+z    ;press x, y and z at the same time
;   You can combine them:
;     eg. command = ~30$D, a+b     ;hold D, DB or DF for 30 ticks, release,
;                                  ;then press a and b together
;   It's recommended that for most "motion" commads, eg. quarter-circle-fwd,
;   you start off with a "release direction". This matches the way most
;   popular fighting games implement their command detection.
;
; - time (optional)
;   Time allowed to do the command, given in game-ticks. Defaults to 15
;   if omitted
;
; If you have two or more commands with the same name, all of them will
; work. You can use it to allow multiple motions for the same move.
;
; Some common commands examples are given below.
;
; [Command] ;Quarter circle forward + x
; name = "QCF_x"
; command = ~D, DF, F, x
;
; [Command] ;Half circle back + a
; name = "HCB_a"
; command = ~F, DF, D, DB, B, a
;
; [Command] ;Two quarter circles forward + y
; name = "2QCF_y"
; command = ~D, DF, F, D, DF, F, y
;
; [Command] ;Tap b rapidly
; name = "5b"
; command = b, b, b, b, b
; time = 30
;
; [Command] ;Charge back, then forward + z
; name = "charge_B_F_z"
; command = ~60$B, F, z
; time = 10
; 
; [Command] ;Charge down, then up + c
; name = "charge_D_U_c"
; command = ~60$D, U, c
; time = 10
; 

;- ia ---------------------------------------------- IA
[Command]
name = "ia"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia2"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia3"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia4"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia5"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia6"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia7"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia8"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia9"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia10"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia11"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia12"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia13"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia14"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia15"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia16"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia17"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia18"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia19"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia20"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia21"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia22"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia23"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia24"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia25"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia26"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia27"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia28"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia29"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia30"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia31"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia32"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia33"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia34"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia35"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia36"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia37"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia38"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia39"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia40"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia41"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia42"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia43"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia44"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia45"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia46"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia47"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia48"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia49"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1

[Command]
name = "ia50"
command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z
time = 1
;--------

;-| Super Motions |--------------------------------------------------------

[Command]
name = "kamehameha xy"
command = /B,x+y
time = 25
;command = ~D, F, x

[Command]
name = "kamehameha x"
command = ~D,DB,B,D,DB,B,x
time = 25

[Command]
name = "kamehameha y"
command = ~D,DB,B,D,DB,B,y
time = 25

[Command]
name = "2QCB a"
command = ~D,DB,B,D,DB,B,a
time = 25

[Command]
name = "2QCB b"
command = ~D,DB,B,D,DB,B,b
time = 25

[Command]
name = "QCB ab"
command = ~D,DB,B,a+b
time = 25

[Command]
name = "QCF ab"
command = ~D,DF,F,a+b
time = 25

[Command] 
name = "ab"
command = a+b

;-| Special Motions |------------------------------------------------------
[Command]
name = "HCF_x"
command = ~B,DB,D, DF, F, x
time = 30

[Command]
name = "HCB_a"
command = ~F,DF,D, DB, B, a
time = 30

[Command]
name = "HCB_b"
command = ~F,DF,D, DB, B, b
time = 30

[Command]
name = "QCF_x"
command = ~D, DF, F, x

[Command]
name = "QCF_y"
command = ~D, DF, F, y

[Command]
name = "QCF_z"
command = ~D, DF, F, z

[Command]
name = "QCF_a"
command = ~D, DF, F, a

[Command]
name = "QCF_b"
command = ~D, DF, F, b

[Command]
name = "QCF_c"
command = ~D, DF, F, c

[Command]
name = "QCF_xy"
command = ~D, DF, F, x+y

[Command]
name = "QCB_a"
command = ~D, DB, B, a

[Command]
name = "QCB_b"
command = ~D, DB, B, b

[Command]
name = "QCB_c"
command = ~D, DB, B, c

[Command]
name = "QCB_x"
command = ~D, DB, B, x

[Command]
name = "QCB_y"
command = ~D, DB, B, y

[Command]
name = "QCB_z"
command = ~D, DB, B, z

[Command]
name = "FF_ab"
command = F, F, a+b

[Command]
name = "FF_a"
command = F, F, a

[Command]
name = "FF_b"
command = F, F, b

[Command]
name = "xy"
command = x+y

;-| Double Tap |-----------------------------------------------------------
[Command]
name = "FF"     ;Required (do not remove)
command = F, F
time = 10

[Command]
name = "BB"     ;Required (do not remove)
command = B, B
time = 10

;-| 2/3 Button Combination |-----------------------------------------------
[Command]
name = "recovery";Required (do not remove)
command = x+y
time = 1

[Command]
name = "xy"
command = x+y
time = 1

[Command]
name = "ab"
command = a+b
time = 1

[Command]
name = "xa"
command = x+a
time = 1

[Command]
name = "yb"
command = y+b
time = 1

;-| Dir + Button |---------------------------------------------------------
[Command]
name = "down_a"
command = /$D,a
time = 1

[Command]
name = "down_b"
command = /$D,b
time = 1

;-| Single Button |---------------------------------------------------------
[Command]
name = "a"
command = a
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
name = "holdstart"
command = /s
time = 1

[Command]
name = "start"
command = s
time = 1

[Command]
name = "holdy"
command = /y
time = 1

[Command]
name = "holdb"
command = /b
time = 1

;-| Hold Dir |--------------------------------------------------------------
[Command]
name = "holdfwd";Required (do not remove)
command = /$F
time = 1

[Command]
name = "holdback";Required (do not remove)
command = /$B
time = 1

[Command]
name = "holdup" ;Required (do not remove)
command = /$U
time = 1

[Command]
name = "holddown";Required (do not remove)
command = /$D
time = 1

;---------------------------------------------------------------------------
; 2. State entry
; --------------
; This is where you define what commands bring you to what states.
;
; Each state entry block looks like:
;   [State -1, Label]           ;Change Label to any name you want to use to
;                               ;identify the state with.
;   type = ChangeState          ;Don't change this
;   value = new_state_number
;   trigger1 = command = command_name
;   . . .  (any additional triggers)
;
; - new_state_number is the number of the state to change to
; - command_name is the name of the command (from the section above)
; - Useful triggers to know:
;   - statetype
;       S, C or A : current state-type of player (stand, crouch, air)
;   - ctrl
;       0 or 1 : 1 if player has control. Unless "interrupting" another
;                move, you'll want ctrl = 1
;   - stateno
;       number of state player is in - useful for "move interrupts"
;   - movecontact
;       0 or 1 : 1 if player's last attack touched the opponent
;                useful for "move interrupts"
;
; Note: The order of state entry is important.
;   State entry with a certain command must come before another state
;   entry with a command that is the subset of the first.  
;   For example, command "fwd_a" must be listed before "a", and
;   "fwd_ab" should come before both of the others.
;
; For reference on triggers, see CNS documentation.
;
; Just for your information (skip if you're not interested):
; This part is an extension of the CNS. "State -1" is a special state
; that is executed once every game-tick, regardless of what other state
; you are in.


; Don't remove the following line. It's required by the CMD standard.
[Statedef -1]

;===========================================================================
;---------------------------------------------------------------------------
;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; hipers
; kamehameehaaaaaaaaaaa !!
[State -1, KAMEHAMEHA]
type = ChangeState
value = 3000
triggerall = !var(55) || var(2) = 3000
;triggerall = command = "kamehameha xy"  || var(2) = 3000
triggerall = command = "xy"  || var(2) = 3000
triggerall = command = "holdfwd"  || var(2) = 3000
triggerall = power >= 2000
triggerall = statetype = S
triggerall = !(var(55) && var(2) != 3000)
triggerall = pos y = 0
triggerall = roundstate = 2
;triggerall = palno = 1 || palno = 4
trigger1 = ctrl
trigger2 = stateno = [150,151]
trigger3 = (stateno = [1000,1500]) && movecontact

; pause
[State -1, pause]
type = NULL;ChangeState
value = 3100
triggerall = !var(55) || var(2) = 3100
triggerall = command = "ab" || var(2) = 3100
triggerall = command = "holdback" || var(2) = 3100
triggerall = power >= 1000
triggerall = statetype = S
triggerall = !(var(55) && var(2) != 3100)
triggerall = var(20)>0
triggerall = !var(51)
triggerall = pos y = 0
triggerall = roundstate = 2
;triggerall = palno = 1
trigger1 = ctrl
trigger2 = stateno = [150,151]
trigger3 = (stateno = [1000,1500]) && movecontact

; NIGHT SHADE
[State -1, NIGHT SHADE]
type = ChangeState
value = 3010
triggerall = !var(55) || var(2) = 3010
triggerall = command = "ab" || var(2) = 3010
triggerall = command = "holdfwd" || var(2) = 3010
triggerall = power >= 200
triggerall = statetype = S
triggerall = !(var(55) && var(2) != 3010)
triggerall = pos y = 0
triggerall = roundstate = 2
;triggerall = palno = 2
trigger1 = ctrl
trigger2 = stateno = [150,151]
trigger3 = (stateno = [1000,1500]) && movecontact

; DEMI
[State -1, DEMI]
type = ChangeState
value = 3020
triggerall = !var(55) || var(2) = 3020
triggerall = command = "ab" || var(2) = 3020
triggerall = command = "holddown" || var(2) = 3020
triggerall = power >= 2000
triggerall = statetype != A
triggerall = !(var(55) && var(2) != 3020)
triggerall = pos y = 0
;triggerall = palno = 2
trigger1 = ctrl
trigger2 = stateno = [150,151]
trigger3 = (stateno = [1000,1500]) && movecontact

;bola atomica
[State -1, bola atomica]
type = ChangeState
value = 3200
triggerall = !var(55) || var(2) = 3200
triggerall = command = "ab" || var(2) = 3200
triggerall = power >= (1000 + 1000*var(20))
triggerall = var(20) < 3
triggerall = !var(51)
triggerall = pos y = 0
triggerall = roundstate = 2
trigger1 = statetype = S
trigger1 = ctrl

;===========================================================================
;---------------------------------------------------------------------------
;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; items


;;;;;BOLA ｬｬ ;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, item bola]
triggerall = command = "z" || var(2) = 9010
triggerall = !numhelper(9010)
triggerall = NumHelper(9000)
triggerall = helper(9000), var(0) = 1
triggerall = helper(9000), var(1)
trigger1 = ctrl
type = null;Helper
name = "bola"
ID = 9010
pos = -30,-80
postype = back
facing = 1
stateno = 9010
keyctrl = 0
ownpal = 1
supermovetime = 0
pausemovetime = 0

size.xscale = 0.4
size.yscale = 0.4
size.ground.back = 1
size.ground.front = 1
size.air.back = 1
size.air.front = 1
size.height = 1
size.proj.doscale = 1
size.head.pos = 1, 1
size.mid.pos = 1, 1
size.shadowoffset = 0

;;;;;POﾇﾃO;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, item po鈬o]
triggerall = command = "z" || var(2) = 9020
triggerall = !numhelper(9020)
triggerall = NumHelper(9000)
triggerall = helper(9000), var(0) = 2
triggerall = helper(9000), var(2)
trigger1 = ctrl
type = LifeAdd
value = 200

;;;;;SUPER POﾇﾃO;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, item super po鈬o]
triggerall = command = "z" || var(2) = 9030
triggerall = !numhelper(9030)
triggerall = NumHelper(9000)
triggerall = helper(9000), var(0) = 3
triggerall = helper(9000), var(3)
trigger1 = ctrl
type = LifeAdd
value = 500

;;;;;POﾇﾃO MﾁXIMA;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, item po鈬o m痊ima]
triggerall = command = "z" || var(2) = 9040
triggerall = !numhelper(9040)
triggerall = NumHelper(9000)
triggerall = helper(9000), var(0) = 4
triggerall = helper(9000), var(4)
trigger1 = ctrl
type = LifeAdd
value = 1000

;;;;;ﾉTER;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, item 騁er]
triggerall = command = "z" || var(2) = 9050
triggerall = !numhelper(9050)
triggerall = NumHelper(9000)
triggerall = helper(9000), var(0) = 5
triggerall = helper(9000), var(5)
trigger1 = ctrl
type = PowerAdd
value = 500

;;;;;ELIXIR;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, item elixir]
triggerall = command = "z" || var(2) = 9060
triggerall = !numhelper(9060)
triggerall = NumHelper(9000)
triggerall = helper(9000), var(0) = 6
triggerall = helper(9000), var(6)
trigger1 = ctrl
type = PowerAdd
value = 3000


;===========================================================================
;---------------------------------------------------------------------------
;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; supers


;;;;;FLASH;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, Flash]
type = ChangeState
value = 1210
triggerall = !var(55) || var(2) = 1210
triggerall = command = "xy" || var(2) = 1210
triggerall = command = "holdback" || var(2) = 1210
triggerall = !var(17) ;cooldown
triggerall = pos y = 0
triggerall = statetype = S
triggerall = !numpartner
;triggerall = palno = 1 || palno = 3
trigger1 = ctrl

;;;;;QUICK ATTACK;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, Quick Attack]
type = ChangeState
value = 1220
triggerall = !var(55) || var(2) = 1220 || var(2) = 1221
triggerall = command = "QCF_a" || command = "QCF_b" || var(2) = 1220  || var(2) = 1221
triggerall = command != "holddown" || var(2) = 1220
triggerall = pos y = 0
triggerall = statetype = S
triggerall = ( var(30) := ( command = "QCF_b"  || var(2) = 1221 ) ) + 1
;triggerall = palno = 3 || palno = 4
trigger1 = ctrl
trigger2 = stateno = [150,152]
trigger2 = var(20)

;;;;;Double TEAM;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, Double Team]
type = ChangeState
value = 1700
triggerall = !var(55) || var(2) = 1700
triggerall = command = "xy" || var(2) = 1700
triggerall = !var(16) ;cooldown
triggerall = pos y = 0
triggerall = statetype != A
;triggerall = palno = 3
trigger1 = ctrl
trigger2 = stateno = [150,152]
trigger2 = var(20)

;;;;;EARTHQUAKE;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, EarthQuake]
type = ChangeState
value = 1600
triggerall = !var(55) || var(2) = 1600
triggerall = command = "b" || var(2) = 1600
triggerall = command = "holddown" || var(2) = 1600
triggerall = pos y < -20
triggerall = statetype = A
;triggerall = palno = 4 || palno = 6
trigger1 = ctrl
trigger2 = stateno = [150,152]
trigger2 = var(20)

;;;;;RECOVERY;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, Recovery]
type = ChangeState
value = 1500
triggerall = !var(55) || var(2) = 1500
triggerall = ( command = "holdy" && command = "holdb" ) || var(2) = 1500
triggerall = pos y = 0
triggerall = statetype = S
triggerall = power > 100
triggerall = life < 999
;triggerall = palno = 5
trigger1 = ctrl

[State -1, Recovery hold]
type = ChangeAnim
value = 195
elem = 3
triggerall = !var(55) || var(2) = 1501
triggerall = ( command = "holdy" && command = "holdb" ) || var(2) = 1501
triggerall = pos y = 0
triggerall = statetype = S
triggerall = power > 100
triggerall = life < 999
trigger1 = stateno = 1500
trigger1 = animelemtime(7) = 0
trigger1 = anim = 195


;;;;;TELEPORT;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, Teleport]
type = ChangeState
value = 1200
triggerall = !var(55) || var(2) = 1200
triggerall = command = "xa" || var(2) = 1200
triggerall = power >= 1000
triggerall = var(20)
;triggerall = palno = 1 || palno = 3
trigger1 = ctrl
trigger1 = pos y > -180

;;;;;PUFT;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, PUFT x]
type = ChangeState
value = 1000
triggerall = !var(55) || var(2) = 1000
triggerall = command = "QCF_x" || var(2) = 1000
triggerall = (var(30):=0)+1
triggerall = pos y = 0
trigger1 = statetype != A
trigger1 = ctrl
trigger2 = stateno = [150,152]
trigger2 = var(20)
trigger3 = (stateno = 220 || stateno = 250 ) && movecontact

[State -1, PUFT y]
type = ChangeState
value = 1000
triggerall = !var(55) || var(2) = 1001
triggerall = command = "QCF_y" || var(2) = 1001
triggerall = (var(30):=1)
triggerall = pos y = 0
trigger1 = statetype != A
trigger1 = ctrl
trigger2 = stateno = [150,152]
trigger2 = var(20)
trigger3 = (stateno = 220 || stateno = 250 ) && movecontact

[State -1, PUFT z]
type = null;ChangeState
value = 1000
triggerall = !var(55) || var(2) = 1002
triggerall = command = "QCF_z" || var(2) = 1002
triggerall = (var(30):=2)
triggerall = pos y = 0
trigger1 = statetype != A
trigger1 = ctrl
trigger2 = stateno = [150,151]
trigger3 = (stateno = 220 || stateno = 250 ) && movecontact

;;;;;ESPINHO;;;;;;;;;;;;;;;;;;;;;;;;;;;;
[State -1, espinho a]
type = ChangeState
value = 1100
triggerall = !var(55) || var(2) = 1100
triggerall = command = "QCB_a"  || var(2) = 1100
triggerall = (var(30):=0) + 1
triggerall = pos y = 0 || pos y < -30
trigger1 = ctrl
trigger2 = stateno = [150,152]
trigger2 = var(20)
trigger3 = (stateno = 220 || stateno = 250 || stateno = 610 || stateno = 640) && movecontact

[State -1, espinho b]
type = ChangeState
value = 1100
triggerall = !var(55) || var(2) = 1101
triggerall = command = "QCB_b" || var(2) = 1101
triggerall = (var(30):=1)
triggerall = pos y = 0 || pos y < -30
trigger1 = ctrl
trigger2 = stateno = [150,152]
trigger2 = var(20)
trigger3 = (stateno = 220 || stateno = 250 || stateno = 610 || stateno = 640) && movecontact



;===========================================================================
;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; corre
;---------------------------------------------------------------------------
;Run Fwd
;ダッシュ
[State -1, Run Fwd]
type = ChangeState
value = 100
triggerall = !var(55) || var(2) = 100
triggerall = pos y = 0
triggerall = stateno != 100
triggerall = !var(36)
trigger1 = command = "FF" || var(2) = 100
trigger1 = statetype = S
trigger1 = ctrl

;---------------------------------------------------------------------------
;Run Back
;後退ダッシュ
[State -1, Run Back]
type = ChangeState
value = 105
triggerall = !var(55) || var(2) = 105
triggerall = pos y = 0
trigger1 = command = "BB" || var(2) = 105
trigger1 = statetype = S
trigger1 = ctrl

;---------------------------------------------------------------------------
;Anda
[State -1, Anda]
type = ChangeState
value = 20
triggerall = !var(55) || var(2) = [20,21]
triggerall = pos y = 0
triggerall = stateno = 0
trigger1 = command = "holdfwd" || command = "holdback" || var(2) = [20,21]
trigger1 = statetype = S
trigger1 = ctrl

;---------------------------------------------------------------------------
;ﾑ Anda
[State -1, non Anda]
type = ChangeState
value = 0
triggerall = var(55) && var(2) != [20,21]
triggerall = pos y = 0
triggerall = stateno = 20
;trigger1 = command != "holdfwd" && command != "holdback" || (var(2) != 20 && var(55))
trigger1 = statetype = S
trigger1 = ctrl

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; throw
;---------------------------------------------------------------------------
;Throw
[State -1, Throw!]
type = ChangeState
value = 800
triggerall = !var(55) || var(2) = 800
triggerall = command != "holddown" || var(2) = 800
triggerall = command != "holdup" || var(2) = 800
triggerall = command = "holdfwd" || var(2) = 800
triggerall = statetype = S
triggerall = p2statetype = S || p2statetype = C
triggerall = p2movetype != H
triggerall = p2bodydist x = [-5,5]
triggerall = p2dist y = 0
triggerall = pos y = 0
trigger1 = ctrl

[State -1, Throw xy]
type = ChangeState
value = 814
triggerall = !var(55) || var(2) = 814
triggerall = command = "xy" ||  var(2) = 814
triggerall = power >= 1000
triggerall = pos y = 0
trigger1 = stateno = 810
trigger1 = time > 1
trigger2 = stateno = [811,812]
trigger2 = movecontact

[State -1, Throw xy, baxoxy hyper]
type = ChangeState
value = 817
triggerall = !var(55) || var(2) = 817 || (var(19) = 3 && var(12) = 1)
triggerall = command = "xy" ||  var(2) = 817 || (var(19) = 3 && var(12) = 1)
triggerall = command = "holddown" ||  var(2) = 817 || (var(19) = 3 && var(12) = 1)
triggerall = power >= 1000
triggerall = pos y < 0
triggerall = numtarget
triggerall = stateno = 816
trigger1 = target, time > 10

[State -1, Throw ab]
type = ChangeState
value = 815
triggerall = !var(55) || var(2) = 815
triggerall = command = "ab" ||  var(2) = 815
triggerall = power >= 1000
triggerall = pos y = 0
trigger1 = stateno = 810
trigger1 = time > 1
trigger2 = stateno = [811,812]
trigger2 = movecontact

[State -1, Throw x]
type = ChangeState
value = 811
triggerall = !var(55) || var(2) = 811
triggerall = command = "x" ||  var(2) = 811
triggerall = pos y = 0
trigger1 = stateno = 810
trigger1 = time > 1
trigger2 = stateno = 811
trigger2 = movecontact

[State -1, Throw a]
type = ChangeState
value = 811
triggerall = !var(55) || var(2) = 811
triggerall = command = "a" ||  var(2) = 811
triggerall = pos y = 0
trigger1 = stateno = 810
trigger1 = time > 1
trigger2 = stateno = 811
trigger2 = movecontact

[State -1, Throw y]
type = ChangeState
value = 812
triggerall = !var(55) || var(2) = 812
triggerall = command = "y" ||  var(2) = 812
triggerall = pos y = 0
trigger1 = stateno = 810
trigger1 = time > 1
trigger2 = stateno = 811
trigger2 = movecontact

[State -1, Throw b]
type = ChangeState
value = 813
triggerall = !var(55) || var(2) = 813
triggerall = command = "b" ||  var(2) = 813
triggerall = pos y = 0
trigger1 = stateno = 810
trigger1 = time > 1
trigger2 = stateno = 811
trigger2 = movecontact

[State -1, Throw sai]
type = ChangeState
value = 801
triggerall = !var(55) || var(2) = 801
triggerall = command = "holdback" ||  var(2) = 801
triggerall = pos y = 0
trigger1 = stateno = 810
trigger1 = time > 1

;===========================================================================
;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; soco
;---------------------------------------------------------------------------
;Stand Light Punch
;立ち弱パンチ
[State -1, Stand Light Punch]
type = ChangeState
value = 200
triggerall = !var(55) || var(2) = 200
triggerall = command = "x" ||  var(2) = 200
triggerall = command != "holddown" || var(2) = 200
triggerall = statetype = S
triggerall = pos y = 0
trigger1 = ctrl
trigger2 = stateno = 230
trigger2 = movecontact
trigger3 = stateno = 1220
trigger3 = movecontact

;---------------------------------------------------------------------------
;Stand Strong Punch
;立ち強パンチ
[State -1, Stand Strong Punch]
type = ChangeState
value = 210
triggerall = !var(55) || var(2) = 210 
triggerall = command = "y" || var(2) = 210
triggerall = command != "holdfwd" || var(2) = 210
triggerall = command != "holddown" || var(2) = 210
triggerall = statetype = S
triggerall = pos y = 0
trigger1 = ctrl
trigger2 = stateno = 200
trigger2 = movecontact
trigger3 = stateno = 240
trigger3 = movecontact

;---------------------------------------------------------------------------
;Stand Muito Strong Punch
[State -1, Stand Muito Strong Punch]
type = ChangeState
value = 220
triggerall = !var(55) || var(2) = 220
triggerall = command = "y" || var(2) = 220
triggerall = command = "holdfwd" || var(2) = 220
triggerall = command != "holddown" || var(2) = 220
triggerall = statetype = S
triggerall = pos y = 0
trigger1 = ctrl
trigger2 = stateno = 240
trigger2 = movecontact

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; xute
;---------------------------------------------------------------------------
;Stand Light Kick
;立ち弱キック
[State -1, Stand Light Kick]
type = ChangeState
value = 230
triggerall = !var(55) || var(2) = 230
triggerall = command = "a" || var(2) = 230
triggerall = command != "holddown" || var(2) = 230
triggerall = statetype = S
triggerall = pos y = 0
trigger1 = ctrl
trigger2 = stateno = 200
trigger2 = movecontact
trigger3 = stateno = 1220
trigger3 = movecontact

;---------------------------------------------------------------------------
;Stand Strong Kick
;立ち強パンチ
[State -1, Stand Strong Kick]
type = ChangeState
value = 240
triggerall = !var(55) || var(2) = 240
triggerall = command = "b" || var(2) = 240
triggerall = command != "holdfwd" || var(2) = 240
triggerall = command != "holddown" || var(2) = 240
triggerall = statetype = S
triggerall = pos y = 0
trigger1 = ctrl
trigger2 = stateno = 230
trigger2 = movecontact
trigger3 = stateno = 210
trigger3 = movecontact
;---------------------------------------------------------------------------
;Standing Muito Strong Kick
[State -1, Standing Muito Strong Kick]
type = ChangeState
value = 250
triggerall = !var(55) || var(2) = 250
triggerall = command = "b" || var(2) = 250
triggerall = command = "holdfwd" || var(2) = 250
triggerall = command != "holddown" || var(2) = 250
triggerall = pos y = 0
trigger1 = statetype = S
trigger1 = ctrl
trigger2 = stateno = 210
trigger2 = movecontact

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; taunt
;---------------------------------------------------------------------------
;Taunt
;挑発
[State -1, Taunt]
type = ChangeState
value = 195
triggerall = !var(55) || var(2) = 195
triggerall = command = "holdstart" || var(2) = 195
triggerall = pos y = 0
trigger1 = statetype != A
trigger1 = ctrl

[State -1, TauntHold]
type = ChangeAnim
value = 195
triggerall = !var(55) || var(2) = 196
triggerall = command = "holdstart" || var(2) = 196
triggerall = pos y = 0
trigger1 = statetype != A
trigger1 = StateNo = 195
trigger1 = AnimElemNo(0) >= 4 
trigger1 = AnimElemNo(0) <= 7
value = 195
elem = floor( 5 + sin(Time*pi/2)*1.5+0.6 )

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; c soco
;---------------------------------------------------------------------------
;Crouching Light Punch
;しゃがみ弱パンチ
[State -1, Crouching Light Punch]
type = ChangeState
value = 400
triggerall = !var(55) || var(2) = 400
triggerall = command = "x" || var(2) = 400
triggerall = command = "holddown" || var(2) = 400
triggerall = pos y = 0
trigger1 = statetype = C
trigger1 = ctrl
trigger2 = stateno = 230
trigger2 = movecontact
trigger3 = stateno = 430
trigger3 = movecontact

;---------------------------------------------------------------------------
;Crouching Strong Punch
;しゃがみ強パンチ
[State -1, Crouching Strong Punch]
type = ChangeState
value = 410
triggerall = !var(55) || var(2) = 410
triggerall = command = "y" || var(2) = 410
triggerall = command = "holddown" || var(2) = 410
triggerall = pos y = 0
trigger1 = statetype = C
trigger1 = ctrl
trigger2 = stateno = 400
trigger2 = movecontact

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; c chute
;---------------------------------------------------------------------------
;Crouching Light Kick
;しゃがみ弱キック
[State -1, Crouching Light Kick]
type = ChangeState
value = 430
triggerall = !var(55) || var(2) = 430
triggerall = command = "a" || var(2) = 430
triggerall = command = "holddown" || var(2) = 430
triggerall = pos y = 0
trigger1 = statetype = C
trigger1 = ctrl
trigger2 = stateno = 230
trigger2 = movecontact
trigger3 = stateno = 400
trigger3 = movecontact

;---------------------------------------------------------------------------
;Crouching Strong Kick
;しゃがみ強キック
[State -1, Crouching Strong Kick]
type = ChangeState
value = 440 + (stateno = 210)
triggerall = !var(55) || var(2) = 440
triggerall = command = "b" || var(2) = 440
triggerall = pos y = 0
trigger1 = command = "holddown" || var(2) = 440
trigger1 = statetype = C
trigger1 = ctrl
trigger2 = stateno = 220
trigger2 = animelemno(0) > 7
trigger3 = stateno = 430
trigger3 = movecontact

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; a soco
;---------------------------------------------------------------------------
;Jump Light Punch
;空中弱パンチ
[State -1, Jump Light Punch]
type = ChangeState
value = 600
triggerall = !var(55) || var(2) = 600
triggerall = command = "x" || var(2) = 600
triggerall = statetype = A
trigger1 = ctrl
trigger2 = stateno = 630
trigger2 = movecontact


;---------------------------------------------------------------------------
;Jump Strong Punch
[State -1, Jump Strong Punch]
type = ChangeState
value = 610
triggerall = !var(55) || var(2) = 610
triggerall = command = "y" || var(2) = 610
triggerall = statetype = A
trigger1 = ctrl
trigger2 = stateno = 600
trigger2 = movecontact

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;; a chute
;---------------------------------------------------------------------------
;Jump Light Kick
[State -1, Jump Light Kick]
type = ChangeState
value = 630
triggerall = !var(55) || var(2) = 630
triggerall = command = "a" || var(2) = 630
triggerall = statetype = A
trigger1 = ctrl
trigger2 = stateno = 600
trigger2 = movecontact


;---------------------------------------------------------------------------
;Jump Strong Kick
;空中強キック
[State -1, Jump Strong Kick]
type = ChangeState
value = 640
triggerall = !var(55) || var(2) = 640
triggerall = command = "b" || var(2) = 640
triggerall = statetype = A
trigger1 = ctrl
trigger2 = stateno = 630
trigger2 = movecontact

;---------------------------------------------------------------------------


