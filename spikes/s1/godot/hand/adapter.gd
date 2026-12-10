# The hand port's side of runner.gd, written for vibugen: builds the port's own values and characters from a case and
# reads them back. Harness code, not part of the port.
extends RefCounted

const S := preload("res://support.gd")

const V := preload("res://hand/values.gd")
const F := preload("res://hand/family.gd")

var unary := {"neg": V.neg, "not": V.bit_not, "blnot": V.blnot, "abs": V.abs_, "exp": V.exp_, "ln": V.ln,
	"cos": V.cos_, "sin": V.sin_, "tan": V.tan_, "acos": V.acos_, "asin": V.asin_, "atan": V.atan_,
	"floor": V.floor_, "ceil": V.ceil_}
var binary := {"mul": V.mul, "div": V.div, "mod": V.mod, "add": V.add, "sub": V.sub, "gt": V.gt, "ge": V.ge,
	"lt": V.lt, "le": V.le, "eq": V.eq, "ne": V.ne, "and": V.bit_and, "xor": V.bit_xor, "or": V.bit_or,
	"bland": V.bland, "blxor": V.blxor, "blor": V.blor, "log": V.log_}


# the same type and the same bits (== takes -0.0 for 0.0)
func _same(a: Array, b: Array) -> bool:
	return a[0] == b[0] and S.f64_bits(a[1]) == S.f64_bits(b[1])


func run_op(op: String, vals: Array, extra: int) -> Array:
	var v1 := V.BV.new(vals[0][0], vals[0][1])
	# the same value on both sides: the port gets the very same object, as an interpreter that shares v2 would
	var v2: V.BV = null
	if vals.size() >= 2:
		v2 = v1 if _same(vals[0], vals[1]) else V.BV.new(vals[1][0], vals[1][1])
	if op == "range":
		V.range_check(v1, v2, V.BV.new(vals[2][0], vals[2][1]), extra)
	elif op == "pow":
		V.pow_(v1, v2, extra == 1)
	elif vals.size() == 2:
		binary[op].call(v1, v2)
	else:
		unary[op].call(v1)
	return [v1.vtype, v1.value]


func _char(d: Dictionary) -> F.Char:
	var c := F.Char.new()
	c.id = d["id"]
	c.localscl = d["localscl"]
	c.pos = PackedFloat32Array(d["pos"])
	c.old_pos = PackedFloat32Array(d["oldpos"])
	c.inter_pos = PackedFloat32Array(d["interpos"])
	c.vel = PackedFloat32Array(d["vel"])
	c.facing = d["facing"]
	c.ground_level = d["groundlevel"]
	c.platform_pos_y = d["platformposy"]
	c.bind_to_id = d["bindtoid"]
	c.bind_pos = PackedFloat32Array(d["bindpos"])
	c.bind_pos_add = PackedFloat32Array(d["bindposadd"])
	c.player_type = d["playertype"]
	return c


func _dict(c: F.Char) -> Dictionary:
	return {"id": c.id, "localscl": c.localscl, "pos": Array(c.pos), "oldpos": Array(c.old_pos),
		"interpos": Array(c.inter_pos), "vel": Array(c.vel), "facing": c.facing, "groundlevel": c.ground_level,
		"platformposy": c.platform_pos_y, "bindtoid": c.bind_to_id, "bindpos": Array(c.bind_pos),
		"bindposadd": Array(c.bind_pos_add), "playertype": c.player_type, "nearclears": c.near_clears}


func run_family(k: Dictionary) -> Dictionary:
	var sys := F.Sys.new()
	sys.cam_x = k["camx"]
	for id in k["players"]:
		sys.players[int(id)] = true
	var c := _char(k["c"])
	var crun: F.Char = null
	if k["crun"] != null:
		crun = _char(k["crun"])
		c.redirect = crun
	c.redirect_missing = k["missing"]
	var r := {"c": null, "crun": null, "enemynearchanged": false, "v": null}
	match k["ctrl"]:
		"posset":
			F.pos_set(sys, c, k["params"])
		"posadd":
			F.pos_add(sys, c, k["params"])
		"velset":
			F.vel_set(sys, c, k["params"])
		"veladd":
			F.vel_add(sys, c, k["params"])
		"velmul":
			F.vel_mul(sys, c, k["params"])
		"copies":
			var v: V.BV = F.copies(c, V.BV.new(k["v"][0], k["v"][1]))
			r["v"] = [v.vtype, v.value]
	r["c"] = _dict(c)
	if crun != null:
		r["crun"] = _dict(crun)
	r["enemynearchanged"] = sys.enemy_near_changed
	return r
