# The blending's side of runner.gd, written for vibugen: runs a case the oracle wrote (oracle/blend_cases.go) through
# the runtime's Blend.alpha_to_blend and Blend.passes, and writes the result as the oracle writes IKEMEN GO's: the mode
# and alphas, then each pass's blend, alpha (float32 bits) and, but for the darkening one, palette effect, or "stop" where the runtime
# stops by name.
extends RefCounted

const Blend := preload("res://vibugen_runtime/rendering/blend.gd")
const S := preload("res://vibugen_runtime/core/support.gd")
const Unported := preload("res://vibugen_runtime/core/unported.gd")

const NAMES := {Blend.PASS_MIX: "mix", Blend.PASS_ADD: "add", Blend.PASS_SUB: "sub", Blend.PASS_DIM: "dim"}


func run_case(k: Dictionary) -> String:
	var b: Array = Blend.alpha_to_blend(int(k["trans"]), int(k["cur"]), int(k["src"]), int(k["dst"]),
		S.f32_from_bits(int(k["isrc"])), S.f32_from_bits(int(k["idst"])), S.f32_from_bits(int(k["bright"])))
	var head := "%d %d %d|" % b
	Unported.reason = ""
	var effect: Dictionary = Blend.NO_EFFECT.duplicate(true)
	effect["neg"] = k["neg"]
	effect["invblend"] = int(k["invblend"])
	for i in 3:
		effect["add"][i] = S.f32_from_bits(int(k["add"][i]))
		effect["mult"][i] = S.f32_from_bits(int(k["mult"][i]))
	var ps: Array = Blend.passes(b[0], b[1], b[2], effect)
	if Unported.reason != "":
		return head + "stop"
	var out := PackedStringArray()
	for p: Array in ps:
		var one := "%s:%s" % [NAMES[p[0]], S.f32_hex(p[1])]
		if p[0] != Blend.PASS_DIM:
			one += ":%d" % int(p[2]["neg"])
			for i in 3:
				one += ":%s:%s" % [S.f32_hex(p[2]["add"][i] + 0.0), S.f32_hex(p[2]["mult"][i])]
		out.append(one)
	return head + ",".join(out)
