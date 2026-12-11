# The palette effects' side of runner.gd, written for vibugen: runs a case the oracle wrote (oracle/palfx_cases.go)
# through the runtime's PalFX.get_final, and writes the result as the oracle writes IKEMEN GO's: the shader's PalFX
# (each float as float32 bits), then the character's PalFX as the call leaves it, or "none" when it has none.
extends RefCounted

const PalFX := preload("res://vibugen_runtime/rendering/palfx.gd")
const S := preload("res://vibugen_runtime/core/support.gd")


static func _palfx(j: Dictionary):
	var p = PalFX.new()
	p.enable = j["enable"]
	p.ignore_all_palfx = j["ignore"]
	p.e_allow_neg = j["eallowneg"]
	p.e_invertall = j["einvertall"]
	p.e_invertblend = int(j["einvertblend"])
	p.e_add = PackedInt32Array([int(j["eadd"][0]), int(j["eadd"][1]), int(j["eadd"][2])])
	p.e_mul = PackedInt32Array([int(j["emul"][0]), int(j["emul"][1]), int(j["emul"][2])])
	p.e_color = S.f32_from_bits(int(j["ecolor"]))
	p.e_hue = S.f32_from_bits(int(j["ehue"]))
	p.invertall = j["invertall"]
	p.invertblend = int(j["invertblend"])
	p.allow_neg = j["allowneg"]
	p.add = PackedInt32Array([int(j["add"][0]), int(j["add"][1]), int(j["add"][2])])
	p.mul = PackedInt32Array([int(j["mul"][0]), int(j["mul"][1]), int(j["mul"][2])])
	p.color = S.f32_from_bits(int(j["color"]))
	p.hue = S.f32_from_bits(int(j["hue"]))
	return p


static func _b(v: bool) -> String:
	return "true" if v else "false"


static func _state(p) -> String:
	return "%s %s %s %s %d [%d %d %d] [%d %d %d] %s %s %s %d" % [_b(p.enable), _b(p.allow_neg), _b(p.e_allow_neg),
		_b(p.e_invertall), p.e_invertblend, p.e_add[0], p.e_add[1], p.e_add[2], p.e_mul[0], p.e_mul[1], p.e_mul[2],
		S.f32_hex(p.e_color), S.f32_hex(p.e_hue), _b(p.invertall), p.invertblend]


func run_case(k: Dictionary) -> String:
	var all = _palfx(k["all"])
	var pf = null if k["none"] else _palfx(k["pf"])
	var s: Dictionary = PalFX.get_final(pf, all, int(k["mode"]), [int(k["alpha"][0]), int(k["alpha"][1])])
	var out := "%s %s %s %s %s %s %s %s %s %d|" % [_b(s["neg"]), S.f32_hex(s["gray"]), S.f32_hex(s["add"][0]),
		S.f32_hex(s["add"][1]), S.f32_hex(s["add"][2]), S.f32_hex(s["mult"][0]), S.f32_hex(s["mult"][1]),
		S.f32_hex(s["mult"][2]), S.f32_hex(s["hue"]), s["invblend"]]
	if pf == null:
		return out + "none"
	return out + _state(pf)
