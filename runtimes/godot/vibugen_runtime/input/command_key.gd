# One key of a command step: IKEMEN GO's CommandKey and CommandStepKey (input.go 15-38), ported for vibugen under IKEMEN
# GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). The numbers are IKEMEN GO's, so the
# backend writes a compiled key as IKEMEN GO's compiler made it.
extends RefCounted

const U := 0
const D := 1
const B := 2
const F := 3
const L := 4 # L, R, their diagonals and N are IKEMEN GO's only: the scope refuses them, and the matcher stops on them
const R := 5
const UB := 6
const UF := 7
const DB := 8
const DF := 9
const UL := 10
const UR := 11
const DL := 12
const DR := 13
const N := 14
const BUTTON_A := 15 # the ten buttons, in IKEMEN GO's order
const BUTTON_B := 16
const BUTTON_C := 17
const BUTTON_X := 18
const BUTTON_Y := 19
const BUTTON_Z := 20
const BUTTON_S := 21
const BUTTON_D := 22
const BUTTON_W := 23
const BUTTON_M := 24

var key := 0
var slash := false # "/": held
var tilde := false # "~": released
var dollar := false # "$": the direction, alone or in a diagonal
var charge_time := 0 # "~30": held at least that long before the release
var place := -1 # where the input buffer keeps what this key reads (InputBuffer.readings); -1: it is asked each time


func _init(p_key: int, p_slash: bool, p_tilde: bool, p_dollar: bool, p_charge_time: int) -> void:
	key = p_key
	slash = p_slash
	tilde = p_tilde
	dollar = p_dollar
	charge_time = p_charge_time


# L, R, their diagonals and N: IKEMEN GO's only.
static func is_ikemen_only(k: int) -> bool:
	return k == L or k == R or (k >= UL and k <= N)
