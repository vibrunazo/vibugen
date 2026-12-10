# The machine port's side of runner.gd, written for vibugen: builds the translated module's values and characters from
# a case and reads them back. Harness code, not part of the port.
extends RefCounted

const S := preload("res://support.gd")

const M := preload("res://machine/ikemen.gd")

var unary := {"neg": M.BytecodeExp_neg, "not": M.BytecodeExp_not, "blnot": M.BytecodeExp_blnot,
	"abs": M.BytecodeExp_abs, "exp": M.BytecodeExp_exp, "ln": M.BytecodeExp_ln, "cos": M.BytecodeExp_cos,
	"sin": M.BytecodeExp_sin, "tan": M.BytecodeExp_tan, "acos": M.BytecodeExp_acos, "asin": M.BytecodeExp_asin,
	"atan": M.BytecodeExp_atan, "floor": M.BytecodeExp_floor, "ceil": M.BytecodeExp_ceil}
var binary := {"mul": M.BytecodeExp_mul, "div": M.BytecodeExp_div, "mod": M.BytecodeExp_mod,
	"add": M.BytecodeExp_add, "sub": M.BytecodeExp_sub, "gt": M.BytecodeExp_gt, "ge": M.BytecodeExp_ge,
	"lt": M.BytecodeExp_lt, "le": M.BytecodeExp_le, "eq": M.BytecodeExp_eq, "ne": M.BytecodeExp_ne,
	"and": M.BytecodeExp_and, "xor": M.BytecodeExp_xor, "or": M.BytecodeExp_or, "bland": M.BytecodeExp_bland,
	"blxor": M.BytecodeExp_blxor, "blor": M.BytecodeExp_blor, "log": M.BytecodeExp_log}
var be := M.BytecodeExp.new()


# the same type and the same bits (== takes -0.0 for 0.0)
func _same(a: Array, b: Array) -> bool:
	return a[0] == b[0] and S.f64_bits(a[1]) == S.f64_bits(b[1])


func run_op(op: String, vals: Array, extra: int) -> Array:
	var v1 := M.BytecodeValue_new(vals[0][0], vals[0][1])
	# the same value on both sides: the port gets the very same object, as an interpreter that shares v2 would
	var v2: M.BytecodeValue = null
	if vals.size() >= 2:
		v2 = v1 if _same(vals[0], vals[1]) else M.BytecodeValue_new(vals[1][0], vals[1][1])
	if op == "range":
		M.BytecodeExp_rangeCheck(be, v1, v2, M.BytecodeValue_new(vals[2][0], vals[2][1]), extra)
	elif op == "pow":
		# the character's versions: MUGEN 1.0, or one older than 1.0 and not IKEMEN GO's
		M.sys.cgi[0] = M.cgiVersions_new(PackedInt64Array([0, 0, 0]), PackedInt64Array([0, 0] if extra == 1 else [1, 0]))
		M.BytecodeExp_pow(be, v1, v2, 0)
	elif vals.size() == 2:
		binary[op].call(be, v1, v2)
	else:
		unary[op].call(be, v1)
	return [v1.vtype, v1.value]


func _char(d: Dictionary) -> M.Char:
	var c := M.Char.new()
	c.id = d["id"]
	c.localscl = d["localscl"]
	c.pos = PackedFloat32Array(d["pos"])
	c.oldPos = PackedFloat32Array(d["oldpos"])
	c.interPos = PackedFloat32Array(d["interpos"])
	c.vel = PackedFloat32Array(d["vel"])
	c.facing = d["facing"]
	c.groundLevel = d["groundlevel"]
	c.platformPosY = d["platformposy"]
	c.bindToId = d["bindtoid"]
	c.bindPos = PackedFloat32Array(d["bindpos"])
	c.bindPosAdd = PackedFloat32Array(d["bindposadd"])
	c.playerType = d["playertype"]
	return c


func _dict(c: M.Char) -> Dictionary:
	return {"id": c.id, "localscl": c.localscl, "pos": Array(c.pos), "oldpos": Array(c.oldPos),
		"interpos": Array(c.interPos), "vel": Array(c.vel), "facing": c.facing, "groundlevel": c.groundLevel,
		"platformposy": c.platformPosY, "bindtoid": c.bindToId, "bindpos": Array(c.bindPos),
		"bindposadd": Array(c.bindPosAdd), "playertype": c.playerType, "nearclears": c.nearClears}


func run_family(k: Dictionary) -> Dictionary:
	M.sys = M.System.new()
	M.sys.cam.Pos[0] = k["camx"]
	for id in k["players"]:
		M.sys.players[int(id)] = M.Char.new()
	var c := _char(k["c"])
	var crun: M.Char = null
	if k["crun"] != null:
		crun = _char(k["crun"])
		c.redirect = crun
	c.redirectMissing = k["missing"]
	var sc := []
	for p in k["params"]:
		sc.append(M.scParam_new(p[0], [M.BytecodeExp_new(p[1])]))
	var r := {"c": null, "crun": null, "enemynearchanged": false, "v": null}
	match k["ctrl"]:
		"posset":
			M.posSet_Run(sc, c, [])
		"posadd":
			M.posAdd_Run(sc, c, [])
		"velset":
			M.velSet_Run(sc, c, [])
		"veladd":
			M.velAdd_Run(sc, c, [])
		"velmul":
			M.velMul_Run(sc, c, [])
		"copies":
			var v: M.BytecodeValue = M.vgCopies(c, M.BytecodeValue_new(k["v"][0], k["v"][1]))
			r["v"] = [v.vtype, v.value]
	r["c"] = _dict(c)
	if crun != null:
		r["crun"] = _dict(crun)
	r["enemynearchanged"] = M.sys.charList.enemyNearChanged
	return r
