# The part of IKEMEN GO's InputReader that a character's input passes through: SOCD resolution, which says what a held
# direction becomes while its opposite is held too (input.go 426-438, 497-631). Ported for vibugen under IKEMEN GO's
# MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
extends RefCounted

# IKEMEN GO's Input.SOCDResolution, a setting of the game, not of a character, which a game may set here
# (InputReader.method = 0) before its first tick: 0 keeps both directions, 1 the one held last, 2 up and forward, 3
# the one held first, anything else neither. vibugen ships IKEMEN GO's own default, 4, neither (the owner's decision,
# 2026-12-11). The configuration the oracle runs with sets 0, and the harness's trace runs set 0 to match it
# (harness/trace_lib.gd, cmd_trace.gd).
static var method := 4

var socd_allow: Array[bool] = [false, false, false, false] # up, down, back, forward
var socd_first: Array[bool] = [false, false, false, false]


func reset() -> void:
	socd_allow.fill(false)
	socd_first.fill(false)


# SocdResolution: up, down, back and forward as they reach the buffer.
func socd_resolution(u: bool, d: bool, b: bool, f: bool) -> Array[bool]:
	_resolve(u, d, 0, 1)
	_resolve(f, b, 3, 2)
	return [u and socd_allow[0], d and socd_allow[1], b and socd_allow[2], f and socd_allow[3]]


# SocdResolution's resolveUD and resolveBF, which differ only in which side is which: called with up as p and down as
# q, and with forward as p and back as q.
func _resolve(p_held: bool, q_held: bool, p: int, q: int) -> void:
	# which of the two was held first
	if method == 1 or method == 3:
		if p_held or q_held:
			if not p_held:
				socd_first[p] = false
			if not q_held:
				socd_first[q] = false
			if not socd_first[p] and not socd_first[q]:
				if q_held:
					socd_first[q] = true
				else:
					socd_first[p] = true
		else:
			socd_first[p] = false
			socd_first[q] = false
	if p_held and q_held:
		match method:
			0:
				socd_allow[p] = true
				socd_allow[q] = true
			1: # the one held last
				socd_allow[p] = not socd_first[p]
				socd_allow[q] = socd_first[p]
			2: # up over down, forward over back
				socd_allow[p] = true
				socd_allow[q] = false
			3: # the one held first
				socd_allow[p] = socd_first[p]
				socd_allow[q] = not socd_first[p]
			_:
				socd_allow[p] = false
				socd_allow[q] = false
	else:
		socd_allow[p] = true
		socd_allow[q] = true
