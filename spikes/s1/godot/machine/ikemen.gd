# Translated by spikes/s1/translate (do not edit: change the translator) from IKEMEN GO v1.0.0's src/bytecode.go,
# src/common.go and src/char.go, as copied into spikes/s1/oracle, and from the oracle's stubs. A port of IKEMEN GO's
# code: under IKEMEN GO's MIT licence (spikes/s1/LICENCE-IKEMEN-GO.txt).
extends RefCounted
const S := preload("res://support.gd")
class _Anon0:
	var Pos: PackedFloat32Array = PackedFloat32Array([0.0, 0.0, 0.0])

static func _Anon0_new(p0) -> _Anon0:
	var o := _Anon0.new()
	o.Pos = p0
	return o
static func _Anon0_copy(src: _Anon0) -> _Anon0:
	var o := _Anon0.new()
	o.Pos = src.Pos.duplicate()
	return o
static func _Anon0_set(dst: _Anon0, src: _Anon0) -> void:
	dst.Pos = src.Pos.duplicate()

class _Anon1:
	var enemyNearChanged: bool = false

static func _Anon1_new(p0) -> _Anon1:
	var o := _Anon1.new()
	o.enemyNearChanged = p0
	return o
static func _Anon1_copy(src: _Anon1) -> _Anon1:
	var o := _Anon1.new()
	o.enemyNearChanged = src.enemyNearChanged
	return o
static func _Anon1_set(dst: _Anon1, src: _Anon1) -> void:
	dst.enemyNearChanged = src.enemyNearChanged




const posSet_x := 0
const posSet_y := 1
const posSet_z := 2
const posSet_redirectid := 3







const VT_None := 0
const VT_Float := 1
const VT_Int := 2
const VT_Bool := 3
const VT_Undefined := 4

class BytecodeValue:
	var vtype: int = 0
	var value: float = 0.0

static func BytecodeValue_new(p0, p1) -> BytecodeValue:
	var o := BytecodeValue.new()
	o.vtype = p0
	o.value = p1
	return o
static func BytecodeValue_copy(src: BytecodeValue) -> BytecodeValue:
	var o := BytecodeValue.new()
	o.vtype = src.vtype
	o.value = src.value
	return o
static func BytecodeValue_set(dst: BytecodeValue, src: BytecodeValue) -> void:
	dst.vtype = src.vtype
	dst.value = src.value



class UndefinedFormatter:
	pass

static func UndefinedFormatter_new() -> UndefinedFormatter:
	var o := UndefinedFormatter.new()
	return o
static func UndefinedFormatter_copy(src: UndefinedFormatter) -> UndefinedFormatter:
	var o := UndefinedFormatter.new()
	return o
static func UndefinedFormatter_set(dst: UndefinedFormatter, src: UndefinedFormatter) -> void:
	pass



const OC_range_ii := 0
const OC_range_ie := 1
const OC_range_ei := 2
const OC_range_ee := 3

class BytecodeExp:
	var f: float = 0.0

static func BytecodeExp_new(p0) -> BytecodeExp:
	var o := BytecodeExp.new()
	o.f = p0
	return o
static func BytecodeExp_copy(src: BytecodeExp) -> BytecodeExp:
	var o := BytecodeExp.new()
	o.f = src.f
	return o
static func BytecodeExp_set(dst: BytecodeExp, src: BytecodeExp) -> void:
	dst.f = src.f


class Char:
	var id: int = 0
	var localscl: float = 0.0
	var pos: PackedFloat32Array = PackedFloat32Array([0.0, 0.0, 0.0])
	var oldPos: PackedFloat32Array = PackedFloat32Array([0.0, 0.0, 0.0])
	var interPos: PackedFloat32Array = PackedFloat32Array([0.0, 0.0, 0.0])
	var vel: PackedFloat32Array = PackedFloat32Array([0.0, 0.0, 0.0])
	var facing: float = 0.0
	var groundLevel: float = 0.0
	var platformPosY: float = 0.0
	var bindToId: int = 0
	var bindPos: PackedFloat32Array = PackedFloat32Array([0.0, 0.0, 0.0])
	var bindPosAdd: PackedFloat32Array = PackedFloat32Array([0.0, 0.0, 0.0])
	var playerType: bool = false
	var nearClears: int = 0
	var redirect: Char = null
	var redirectMissing: bool = false

static func Char_new(p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, p10, p11, p12, p13, p14, p15) -> Char:
	var o := Char.new()
	o.id = p0
	o.localscl = p1
	o.pos = p2
	o.oldPos = p3
	o.interPos = p4
	o.vel = p5
	o.facing = p6
	o.groundLevel = p7
	o.platformPosY = p8
	o.bindToId = p9
	o.bindPos = p10
	o.bindPosAdd = p11
	o.playerType = p12
	o.nearClears = p13
	o.redirect = p14
	o.redirectMissing = p15
	return o
static func Char_copy(src: Char) -> Char:
	var o := Char.new()
	o.id = src.id
	o.localscl = src.localscl
	o.pos = src.pos.duplicate()
	o.oldPos = src.oldPos.duplicate()
	o.interPos = src.interPos.duplicate()
	o.vel = src.vel.duplicate()
	o.facing = src.facing
	o.groundLevel = src.groundLevel
	o.platformPosY = src.platformPosY
	o.bindToId = src.bindToId
	o.bindPos = src.bindPos.duplicate()
	o.bindPosAdd = src.bindPosAdd.duplicate()
	o.playerType = src.playerType
	o.nearClears = src.nearClears
	o.redirect = src.redirect
	o.redirectMissing = src.redirectMissing
	return o
static func Char_set(dst: Char, src: Char) -> void:
	dst.id = src.id
	dst.localscl = src.localscl
	dst.pos = src.pos.duplicate()
	dst.oldPos = src.oldPos.duplicate()
	dst.interPos = src.interPos.duplicate()
	dst.vel = src.vel.duplicate()
	dst.facing = src.facing
	dst.groundLevel = src.groundLevel
	dst.platformPosY = src.platformPosY
	dst.bindToId = src.bindToId
	dst.bindPos = src.bindPos.duplicate()
	dst.bindPosAdd = src.bindPosAdd.duplicate()
	dst.playerType = src.playerType
	dst.nearClears = src.nearClears
	dst.redirect = src.redirect
	dst.redirectMissing = src.redirectMissing


class cgiVersions:
	var ikemenver: PackedInt64Array = PackedInt64Array([0, 0, 0])
	var mugenver: PackedInt64Array = PackedInt64Array([0, 0])

static func cgiVersions_new(p0, p1) -> cgiVersions:
	var o := cgiVersions.new()
	o.ikemenver = p0
	o.mugenver = p1
	return o
static func cgiVersions_copy(src: cgiVersions) -> cgiVersions:
	var o := cgiVersions.new()
	o.ikemenver = src.ikemenver.duplicate()
	o.mugenver = src.mugenver.duplicate()
	return o
static func cgiVersions_set(dst: cgiVersions, src: cgiVersions) -> void:
	dst.ikemenver = src.ikemenver.duplicate()
	dst.mugenver = src.mugenver.duplicate()


class System:
	var cgi: Array = [cgiVersions.new(), cgiVersions.new()]
	var cam = _Anon0.new()
	var charList = _Anon1.new()
	var players: Dictionary = {}

static func System_new(p0, p1, p2, p3) -> System:
	var o := System.new()
	o.cgi = p0
	o.cam = p1
	o.charList = p2
	o.players = p3
	return o
static func System_copy(src: System) -> System:
	var o := System.new()
	o.cgi = src.cgi.map(func(e): return cgiVersions_copy(e))
	o.cam = _Anon0_copy(src.cam)
	o.charList = _Anon1_copy(src.charList)
	o.players = src.players
	return o
static func System_set(dst: System, src: System) -> void:
	dst.cgi = src.cgi.map(func(e): return cgiVersions_copy(e))
	dst.cam = _Anon0_copy(src.cam)
	dst.charList = _Anon1_copy(src.charList)
	dst.players = src.players


static var sys: System = System.new()

class scParam:
	var id: int = 0
	var exp_: Array = []

static func scParam_new(p0, p1) -> scParam:
	var o := scParam.new()
	o.id = p0
	o.exp_ = p1
	return o
static func scParam_copy(src: scParam) -> scParam:
	var o := scParam.new()
	o.id = src.id
	o.exp_ = src.exp_
	return o
static func scParam_set(dst: scParam, src: scParam) -> void:
	dst.id = src.id
	dst.exp_ = src.exp_



# Go: ikemen_family.go posSet.Run
static func posSet_Run(sc: Array, c: Char, _p2: Array) -> bool:
	var crun: Char = getRedirectedChar(c, sc, posSet_redirectid, "PosSet")
	if (crun == null):
		return false
	var redirscale: float = (S.f32(c.localscl / crun.localscl))
	StateControllerBase_run(sc, c, func(paramID: int, exp_: Array) -> bool:
		var _sw1 = paramID
		if _sw1 == posSet_x:
			var x: float = (S.f32((S.f32(sys.cam.Pos[0] / crun.localscl)) + (S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale))))
			Char_setPosX(crun, x, true)
			if (((crun.bindToId > 0) and not is_nan(crun.bindPos[0])) and (System_playerID(sys, crun.bindToId) != null)):
				crun.bindPosAdd[0] = x
		elif _sw1 == posSet_y:
			var y: float = (S.f32((S.f32((S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale)) + crun.groundLevel)) + crun.platformPosY))
			Char_setPosY(crun, y, true)
			if (((crun.bindToId > 0) and not is_nan(crun.bindPos[1])) and (System_playerID(sys, crun.bindToId) != null)):
				crun.bindPosAdd[1] = y
		elif _sw1 == posSet_z:
			var z: float = (S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale))
			Char_setPosZ(crun, z, true)
			if (((crun.bindToId > 0) and not is_nan(crun.bindPos[2])) and (System_playerID(sys, crun.bindToId) != null)):
				crun.bindPosAdd[2] = z
		return true
	)
	return false

# Go: ikemen_family.go posAdd.Run
static func posAdd_Run(sc: Array, c: Char, _p2: Array) -> bool:
	var crun: Char = getRedirectedChar(c, sc, posSet_redirectid, "PosAdd")
	if (crun == null):
		return false
	var redirscale: float = (S.f32(c.localscl / crun.localscl))
	StateControllerBase_run(sc, c, func(paramID: int, exp_: Array) -> bool:
		var _sw1 = paramID
		if _sw1 == posSet_x:
			var x: float = (S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale))
			Char_addX(crun, x)
			if (((crun.bindToId > 0) and not is_nan(crun.bindPos[0])) and (System_playerID(sys, crun.bindToId) != null)):
				crun.bindPosAdd[0] = x
		elif _sw1 == posSet_y:
			var y: float = (S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale))
			Char_addY(crun, y)
			if (((crun.bindToId > 0) and not is_nan(crun.bindPos[1])) and (System_playerID(sys, crun.bindToId) != null)):
				crun.bindPosAdd[1] = y
		elif _sw1 == posSet_z:
			var z: float = (S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale))
			Char_addZ(crun, z)
			if (((crun.bindToId > 0) and not is_nan(crun.bindPos[0])) and (System_playerID(sys, crun.bindToId) != null)):
				crun.bindPosAdd[0] = z
		return true
	)
	return false

# Go: ikemen_family.go velSet.Run
static func velSet_Run(sc: Array, c: Char, _p2: Array) -> bool:
	var crun: Char = getRedirectedChar(c, sc, posSet_redirectid, "VelSet")
	if (crun == null):
		return false
	var redirscale: float = (S.f32(c.localscl / crun.localscl))
	StateControllerBase_run(sc, c, func(paramID: int, exp_: Array) -> bool:
		var _sw1 = paramID
		if _sw1 == posSet_x:
			crun.vel[0] = (S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale))
		elif _sw1 == posSet_y:
			crun.vel[1] = (S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale))
		elif _sw1 == posSet_z:
			crun.vel[2] = (S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale))
		return true
	)
	return false

# Go: ikemen_family.go velAdd.Run
static func velAdd_Run(sc: Array, c: Char, _p2: Array) -> bool:
	var crun: Char = getRedirectedChar(c, sc, posSet_redirectid, "VelAdd")
	if (crun == null):
		return false
	var redirscale: float = (S.f32(c.localscl / crun.localscl))
	StateControllerBase_run(sc, c, func(paramID: int, exp_: Array) -> bool:
		var _sw1 = paramID
		if _sw1 == posSet_x:
			crun.vel[0] = S.f32(crun.vel[0] + (S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale)))
		elif _sw1 == posSet_y:
			crun.vel[1] = S.f32(crun.vel[1] + (S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale)))
		elif _sw1 == posSet_z:
			crun.vel[2] = S.f32(crun.vel[2] + (S.f32(BytecodeExp_evalF(exp_[0], c) * redirscale)))
		return true
	)
	return false

# Go: ikemen_family.go velMul.Run
static func velMul_Run(sc: Array, c: Char, _p2: Array) -> bool:
	var crun: Char = getRedirectedChar(c, sc, posSet_redirectid, "VelMul")
	if (crun == null):
		return false
	StateControllerBase_run(sc, c, func(paramID: int, exp_: Array) -> bool:
		var _sw1 = paramID
		if _sw1 == posSet_x:
			crun.vel[0] = S.f32(crun.vel[0] * BytecodeExp_evalF(exp_[0], c))
		elif _sw1 == posSet_y:
			crun.vel[1] = S.f32(crun.vel[1] * BytecodeExp_evalF(exp_[0], c))
		elif _sw1 == posSet_z:
			crun.vel[2] = S.f32(crun.vel[2] * BytecodeExp_evalF(exp_[0], c))
		return true
	)
	return false

# Go: ikemen_family.go Char.setPosX
static func Char_setPosX(c: Char, x: float, all: bool) -> void:
	if (c.pos[0] != x):
		if Char_isPlayerType(c):
			sys.charList.enemyNearChanged = true
		else:
			Char_enemyNearP2Clear(c)
		c.pos[0] = x
	if all:
		var _t1 = x
		var _t2 = x
		c.oldPos[0] = _t1
		c.interPos[0] = _t2

# Go: ikemen_family.go Char.setPosY
static func Char_setPosY(c: Char, y: float, all: bool) -> void:
	c.pos[1] = y
	if all:
		var _t1 = y
		var _t2 = y
		c.oldPos[1] = _t1
		c.interPos[1] = _t2

# Go: ikemen_family.go Char.setPosZ
static func Char_setPosZ(c: Char, z: float, all: bool) -> void:
	if (c.pos[2] != z):
		if Char_isPlayerType(c):
			sys.charList.enemyNearChanged = true
		else:
			Char_enemyNearP2Clear(c)
		c.pos[2] = z
	if all:
		var _t1 = z
		var _t2 = z
		c.oldPos[2] = _t1
		c.interPos[2] = _t2

# Go: ikemen_family.go Char.addX
static func Char_addX(c: Char, x: float) -> void:
	Char_setPosX(c, (S.f32(c.pos[0] + (S.f32(x * c.facing)))), true)

# Go: ikemen_family.go Char.addY
static func Char_addY(c: Char, y: float) -> void:
	Char_setPosY(c, (S.f32(c.pos[1] + y)), true)

# Go: ikemen_family.go Char.addZ
static func Char_addZ(c: Char, z: float) -> void:
	Char_setPosZ(c, (S.f32(c.pos[2] + z)), false)

# Go: ikemen_ops.go BytecodeValue.IsNone
static func BytecodeValue_IsNone(bv: BytecodeValue) -> bool:
	return (bv.vtype == VT_None)

# Go: ikemen_ops.go BytecodeValue.IsUndefined
static func BytecodeValue_IsUndefined(bv: BytecodeValue) -> bool:
	return ((bv.vtype == VT_Undefined) or is_nan(bv.value))

# Go: ikemen_ops.go BytecodeValue.ToF
static func BytecodeValue_ToF(bv: BytecodeValue) -> float:
	if BytecodeValue_IsUndefined(bv):
		return 0.0
	return S.f32(bv.value)

# Go: ikemen_ops.go BytecodeValue.ToI
static func BytecodeValue_ToI(bv: BytecodeValue) -> int:
	if BytecodeValue_IsUndefined(bv):
		return 0
	return S.i32_of(bv.value)

# Go: ikemen_ops.go BytecodeValue.ToI64
static func BytecodeValue_ToI64(bv: BytecodeValue) -> int:
	if BytecodeValue_IsUndefined(bv):
		return 0
	return S.i64_of(bv.value)

# Go: ikemen_ops.go BytecodeValue.ToB
static func BytecodeValue_ToB(bv: BytecodeValue) -> bool:
	if (BytecodeValue_IsUndefined(bv) or (bv.value == 0.0)):
		return false
	return true

# Go: ikemen_ops.go BytecodeValue.ToAny
static func BytecodeValue_ToAny(bv: BytecodeValue):
	if BytecodeValue_IsUndefined(bv):
		return UndefinedFormatter_new()
	if (bv.vtype == VT_Float):
		return BytecodeValue_ToF(bv)
	return BytecodeValue_ToI(bv)

# Go: ikemen_ops.go BytecodeValue.SetF
static func BytecodeValue_SetF(bv: BytecodeValue, f: float) -> void:
	if is_nan(f):
		BytecodeValue_set(bv, BytecodeUndefined())
	else:
		bv.vtype = VT_Float
		bv.value = f

# Go: ikemen_ops.go BytecodeValue.SetI
static func BytecodeValue_SetI(bv: BytecodeValue, i: int) -> void:
	var _t1 = float(i)
	bv.vtype = VT_Int
	bv.value = _t1

# Go: ikemen_ops.go BytecodeValue.SetI64
static func BytecodeValue_SetI64(bv: BytecodeValue, i: int) -> void:
	var _t1 = float(i)
	bv.vtype = VT_Int
	bv.value = _t1

# Go: ikemen_ops.go BytecodeValue.SetB
static func BytecodeValue_SetB(bv: BytecodeValue, b: bool) -> void:
	bv.vtype = VT_Bool
	bv.value = float(Btoi(b))

# Go: ikemen_ops.go bvNone
static func bvNone() -> BytecodeValue:
	return BytecodeValue_new(VT_None, 0.0)

# Go: ikemen_ops.go BytecodeUndefined
static func BytecodeUndefined() -> BytecodeValue:
	return BytecodeValue_new(VT_Undefined, S.GO_NAN)

# Go: ikemen_ops.go BytecodeFloat
static func BytecodeFloat(f: float) -> BytecodeValue:
	if is_nan(f):
		return BytecodeUndefined()
	return BytecodeValue_new(VT_Float, f)

# Go: ikemen_ops.go BytecodeInt
static func BytecodeInt(i: int) -> BytecodeValue:
	return BytecodeValue_new(VT_Int, float(i))

# Go: ikemen_ops.go BytecodeInt64
static func BytecodeInt64(i: int) -> BytecodeValue:
	return BytecodeValue_new(VT_Int, float(i))

# Go: ikemen_ops.go BytecodeBool
static func BytecodeBool(b: bool) -> BytecodeValue:
	return BytecodeValue_new(VT_Bool, float(Btoi(b)))

# Go: ikemen_ops.go BytecodeExp.neg
static func BytecodeExp_neg(_p0: BytecodeExp, v: BytecodeValue) -> void:
	if (v.vtype == VT_Float):
		v.value = v.value * -1.0
	else:
		BytecodeValue_SetI(v, S.i32(-BytecodeValue_ToI(v)))

# Go: ikemen_ops.go BytecodeExp.not
static func BytecodeExp_not(_p0: BytecodeExp, v: BytecodeValue) -> void:
	BytecodeValue_SetI(v, S.i32(~BytecodeValue_ToI(v)))

# Go: ikemen_ops.go BytecodeExp.blnot
static func BytecodeExp_blnot(_p0: BytecodeExp, v: BytecodeValue) -> void:
	if BytecodeValue_IsUndefined(v):
		return
	BytecodeValue_SetB(v, not BytecodeValue_ToB(v))

# Go: ikemen_ops.go BytecodeExp.pow
static func BytecodeExp_pow(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue, pn: int) -> void:
	if ((mini(S.i32(v1.vtype), S.i32(v2.vtype)) == VT_Float) or (BytecodeValue_ToF(v2) < 0.0)):
		BytecodeValue_SetF(v1, Pow(BytecodeValue_ToF(v1), BytecodeValue_ToF(v2)))
	else:
		var _t1 = BytecodeValue_ToI(v1)
		var _t2 = BytecodeValue_ToI(v2)
		var _t3 = -1
		var i1: int = _t1
		var i2: int = _t2
		var hb: int = _t3
		while ((S.shr((i2) & 0xFFFFFFFF, (S.i32(hb + 1)), 32)) != 0):
			hb = S.i32(hb + 1)
		var i: int = 1
		var bit: int = 0
		var tmp: int = i1
		var oldVersion: bool = (((sys.cgi[pn].ikemenver[0] == 0) and (sys.cgi[pn].ikemenver[1] == 0)) and (sys.cgi[pn].mugenver[0] != 1))
		while (bit <= hb):
			var shift: int = bit
			if (oldVersion and (bit != hb)):
				shift = (S.i32(((S.i32(hb - 1))) - bit))
			if (((i2 & ((S.i32(S.shl(1, shift, 32)))))) != 0):
				i = S.i32(i * tmp)
			tmp = S.i32(tmp * tmp)
			bit = S.i32(bit + 1)
		BytecodeValue_SetI(v1, i)
	var result: float = BytecodeValue_ToF(v1)
	if (is_nan(result) or is_inf(result)):
		System_printBytecodeError(sys, "Invalid exponentiation")

# Go: ikemen_ops.go BytecodeExp.mul
static func BytecodeExp_mul(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if (mini(S.i32(v1.vtype), S.i32(v2.vtype)) == VT_Float):
		BytecodeValue_SetF(v1, (S.f32(BytecodeValue_ToF(v1) * BytecodeValue_ToF(v2))))
	else:
		BytecodeValue_SetI(v1, (S.i32(BytecodeValue_ToI(v1) * BytecodeValue_ToI(v2))))

# Go: ikemen_ops.go BytecodeExp.div
static func BytecodeExp_div(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if (BytecodeValue_ToF(v2) == 0.0):
		BytecodeValue_set(v1, BytecodeUndefined())
		System_printBytecodeError(sys, "Division by 0")
	elif (mini(S.i32(v1.vtype), S.i32(v2.vtype)) == VT_Float):
		BytecodeValue_SetF(v1, (S.f32(BytecodeValue_ToF(v1) / BytecodeValue_ToF(v2))))
	else:
		BytecodeValue_SetI(v1, (S.i32(BytecodeValue_ToI(v1) / BytecodeValue_ToI(v2))))

# Go: ikemen_ops.go BytecodeExp.mod
static func BytecodeExp_mod(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if (BytecodeValue_ToI(v2) == 0):
		BytecodeValue_set(v1, BytecodeUndefined())
		System_printBytecodeError(sys, "Modulus by 0")
	else:
		BytecodeValue_SetI(v1, (S.i32(BytecodeValue_ToI(v1) % BytecodeValue_ToI(v2))))

# Go: ikemen_ops.go BytecodeExp.add
static func BytecodeExp_add(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if (mini(S.i32(v1.vtype), S.i32(v2.vtype)) == VT_Float):
		BytecodeValue_SetF(v1, (S.f32(BytecodeValue_ToF(v1) + BytecodeValue_ToF(v2))))
	else:
		BytecodeValue_SetI(v1, (S.i32(BytecodeValue_ToI(v1) + BytecodeValue_ToI(v2))))

# Go: ikemen_ops.go BytecodeExp.sub
static func BytecodeExp_sub(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if (mini(S.i32(v1.vtype), S.i32(v2.vtype)) == VT_Float):
		BytecodeValue_SetF(v1, (S.f32(BytecodeValue_ToF(v1) - BytecodeValue_ToF(v2))))
	else:
		BytecodeValue_SetI(v1, (S.i32(BytecodeValue_ToI(v1) - BytecodeValue_ToI(v2))))

# Go: ikemen_ops.go BytecodeExp.gt
static func BytecodeExp_gt(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if (mini(S.i32(v1.vtype), S.i32(v2.vtype)) == VT_Float):
		BytecodeValue_SetB(v1, (BytecodeValue_ToF(v1) > BytecodeValue_ToF(v2)))
	else:
		BytecodeValue_SetB(v1, (BytecodeValue_ToI(v1) > BytecodeValue_ToI(v2)))

# Go: ikemen_ops.go BytecodeExp.ge
static func BytecodeExp_ge(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if (mini(S.i32(v1.vtype), S.i32(v2.vtype)) == VT_Float):
		BytecodeValue_SetB(v1, (BytecodeValue_ToF(v1) >= BytecodeValue_ToF(v2)))
	else:
		BytecodeValue_SetB(v1, (BytecodeValue_ToI(v1) >= BytecodeValue_ToI(v2)))

# Go: ikemen_ops.go BytecodeExp.lt
static func BytecodeExp_lt(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if (mini(S.i32(v1.vtype), S.i32(v2.vtype)) == VT_Float):
		BytecodeValue_SetB(v1, (BytecodeValue_ToF(v1) < BytecodeValue_ToF(v2)))
	else:
		BytecodeValue_SetB(v1, (BytecodeValue_ToI(v1) < BytecodeValue_ToI(v2)))

# Go: ikemen_ops.go BytecodeExp.le
static func BytecodeExp_le(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if (mini(S.i32(v1.vtype), S.i32(v2.vtype)) == VT_Float):
		BytecodeValue_SetB(v1, (BytecodeValue_ToF(v1) <= BytecodeValue_ToF(v2)))
	else:
		BytecodeValue_SetB(v1, (BytecodeValue_ToI(v1) <= BytecodeValue_ToI(v2)))

# Go: ikemen_ops.go BytecodeExp.rangeCheck
static func BytecodeExp_rangeCheck(_p0: BytecodeExp, v1: BytecodeValue, min_: BytecodeValue, max_: BytecodeValue, op: int) -> void:
	if ((BytecodeValue_IsUndefined(v1) or BytecodeValue_IsUndefined(min_)) or BytecodeValue_IsUndefined(max_)):
		BytecodeValue_set(v1, BytecodeUndefined())
		return
	var minPass: bool = false
	var maxPass: bool = false
	if (mini(S.i32(v1.vtype), mini(S.i32(min_.vtype), S.i32(max_.vtype))) == VT_Float):
		var vF: float = BytecodeValue_ToF(v1)
		var minF: float = BytecodeValue_ToF(min_)
		var maxF: float = BytecodeValue_ToF(max_)
		if ((op == OC_range_ii) or (op == OC_range_ie)):
			minPass = (vF >= minF)
		else:
			minPass = (vF > minF)
		if ((op == OC_range_ii) or (op == OC_range_ei)):
			maxPass = (vF <= maxF)
		else:
			maxPass = (vF < maxF)
	else:
		var vI: int = BytecodeValue_ToI(v1)
		var minI: int = BytecodeValue_ToI(min_)
		var maxI: int = BytecodeValue_ToI(max_)
		if ((op == OC_range_ii) or (op == OC_range_ie)):
			minPass = (vI >= minI)
		else:
			minPass = (vI > minI)
		if ((op == OC_range_ii) or (op == OC_range_ei)):
			maxPass = (vI <= maxI)
		else:
			maxPass = (vI < maxI)
	BytecodeValue_SetB(v1, (minPass and maxPass))

# Go: ikemen_ops.go BytecodeExp.eq
static func BytecodeExp_eq(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if (mini(S.i32(v1.vtype), S.i32(v2.vtype)) == VT_Float):
		BytecodeValue_SetB(v1, (BytecodeValue_ToF(v1) == BytecodeValue_ToF(v2)))
	else:
		BytecodeValue_SetB(v1, (BytecodeValue_ToI(v1) == BytecodeValue_ToI(v2)))

# Go: ikemen_ops.go BytecodeExp.ne
static func BytecodeExp_ne(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if (mini(S.i32(v1.vtype), S.i32(v2.vtype)) == VT_Float):
		BytecodeValue_SetB(v1, (BytecodeValue_ToF(v1) != BytecodeValue_ToF(v2)))
	else:
		BytecodeValue_SetB(v1, (BytecodeValue_ToI(v1) != BytecodeValue_ToI(v2)))

# Go: ikemen_ops.go BytecodeExp.and
static func BytecodeExp_and(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	BytecodeValue_SetI(v1, ((BytecodeValue_ToI(v1) & BytecodeValue_ToI(v2))))

# Go: ikemen_ops.go BytecodeExp.xor
static func BytecodeExp_xor(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	BytecodeValue_SetI(v1, ((BytecodeValue_ToI(v1) ^ BytecodeValue_ToI(v2))))

# Go: ikemen_ops.go BytecodeExp.or
static func BytecodeExp_or(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	BytecodeValue_SetI(v1, ((BytecodeValue_ToI(v1) | BytecodeValue_ToI(v2))))

# Go: ikemen_ops.go BytecodeExp.bland
static func BytecodeExp_bland(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	BytecodeValue_SetB(v1, (BytecodeValue_ToB(v1) and BytecodeValue_ToB(v2)))

# Go: ikemen_ops.go BytecodeExp.blxor
static func BytecodeExp_blxor(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	BytecodeValue_SetB(v1, (BytecodeValue_ToB(v1) != BytecodeValue_ToB(v2)))

# Go: ikemen_ops.go BytecodeExp.blor
static func BytecodeExp_blor(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	BytecodeValue_SetB(v1, (BytecodeValue_ToB(v1) or BytecodeValue_ToB(v2)))

# Go: ikemen_ops.go BytecodeExp.abs
static func BytecodeExp_abs(_p0: BytecodeExp, v1: BytecodeValue) -> void:
	if BytecodeValue_IsUndefined(v1):
		return
	if (v1.vtype == VT_Float):
		v1.value = absf(v1.value)
	else:
		BytecodeValue_SetI(v1, Abs__int32(BytecodeValue_ToI(v1)))

# Go: ikemen_ops.go BytecodeExp.exp
static func BytecodeExp_exp(_p0: BytecodeExp, v1: BytecodeValue) -> void:
	BytecodeValue_SetF(v1, S.f32(exp(v1.value)))

# Go: ikemen_ops.go BytecodeExp.ln
static func BytecodeExp_ln(_p0: BytecodeExp, v1: BytecodeValue) -> void:
	if (v1.value <= 0.0):
		BytecodeValue_set(v1, BytecodeUndefined())
		System_printBytecodeError(sys, "Invalid logarithm")
	else:
		BytecodeValue_SetF(v1, S.f32(log(v1.value)))

# Go: ikemen_ops.go BytecodeExp.log
static func BytecodeExp_log(_p0: BytecodeExp, v1: BytecodeValue, v2: BytecodeValue) -> void:
	if ((v1.value <= 0.0) or (v2.value <= 0.0)):
		BytecodeValue_set(v1, BytecodeUndefined())
		System_printBytecodeError(sys, "Invalid logarithm")
	else:
		BytecodeValue_SetF(v1, S.f32((log(v2.value) / log(v1.value))))

# Go: ikemen_ops.go BytecodeExp.cos
static func BytecodeExp_cos(_p0: BytecodeExp, v1: BytecodeValue) -> void:
	if BytecodeValue_IsUndefined(v1):
		return
	BytecodeValue_SetF(v1, S.f32(S.go_cos(v1.value)))

# Go: ikemen_ops.go BytecodeExp.sin
static func BytecodeExp_sin(_p0: BytecodeExp, v1: BytecodeValue) -> void:
	if BytecodeValue_IsUndefined(v1):
		return
	BytecodeValue_SetF(v1, S.f32(S.go_sin(v1.value)))

# Go: ikemen_ops.go BytecodeExp.tan
static func BytecodeExp_tan(_p0: BytecodeExp, v1: BytecodeValue) -> void:
	if BytecodeValue_IsUndefined(v1):
		return
	BytecodeValue_SetF(v1, S.f32(tan(v1.value)))

# Go: ikemen_ops.go BytecodeExp.acos
static func BytecodeExp_acos(_p0: BytecodeExp, v1: BytecodeValue) -> void:
	if BytecodeValue_IsUndefined(v1):
		return
	BytecodeValue_SetF(v1, S.f32(S.go_acos(v1.value)))

# Go: ikemen_ops.go BytecodeExp.asin
static func BytecodeExp_asin(_p0: BytecodeExp, v1: BytecodeValue) -> void:
	if BytecodeValue_IsUndefined(v1):
		return
	BytecodeValue_SetF(v1, S.f32(S.go_asin(v1.value)))

# Go: ikemen_ops.go BytecodeExp.atan
static func BytecodeExp_atan(_p0: BytecodeExp, v1: BytecodeValue) -> void:
	if BytecodeValue_IsUndefined(v1):
		return
	BytecodeValue_SetF(v1, S.f32(atan(v1.value)))

# Go: ikemen_ops.go BytecodeExp.floor
static func BytecodeExp_floor(_p0: BytecodeExp, v1: BytecodeValue) -> void:
	if BytecodeValue_IsUndefined(v1):
		return
	if (v1.vtype == VT_Float):
		var f: float = floor(v1.value)
		if is_nan(f):
			BytecodeValue_set(v1, BytecodeUndefined())
		else:
			BytecodeValue_SetI(v1, S.i32_of(f))

# Go: ikemen_ops.go BytecodeExp.ceil
static func BytecodeExp_ceil(_p0: BytecodeExp, v1: BytecodeValue) -> void:
	if BytecodeValue_IsUndefined(v1):
		return
	if (v1.vtype == VT_Float):
		var f: float = ceil(v1.value)
		if is_nan(f):
			BytecodeValue_set(v1, BytecodeUndefined())
		else:
			BytecodeValue_SetI(v1, S.i32_of(f))

# Go: ikemen_ops.go Min
static func Min__int32(args: Array) -> int:
	var min_ = 0
	var _r1 = args
	for i in _r1.size():
		var x: int = _r1[i]
		if ((i == 0) or (x < min_)):
			min_ = x
	return min_

# Go: ikemen_ops.go Abs
static func Abs__int32(val: int) -> int:
	var res = 0
	if (val < 0):
		return S.i32(-val)
	return val

# Go: ikemen_ops.go Pow
static func Pow(x: float, y: float) -> float:
	return S.f32(pow(x, y))

# Go: ikemen_ops.go Btoi
static func Btoi(b: bool) -> int:
	if b:
		return 1
	return 0

# Go: stubs.go BytecodeExp.evalF
static func BytecodeExp_evalF(be: BytecodeExp, c: Char) -> float:
	return be.f

# Go: stubs.go Char.isPlayerType
static func Char_isPlayerType(c: Char) -> bool:
	return c.playerType

# Go: stubs.go Char.enemyNearP2Clear
static func Char_enemyNearP2Clear(c: Char) -> void:
	c.nearClears = c.nearClears + 1

# Go: stubs.go System.printBytecodeError
static func System_printBytecodeError(s: System, _p1: String) -> void:
	pass

# Go: stubs.go System.playerID
static func System_playerID(s: System, id: int) -> Char:
	return s.players.get(id, null)

# Go: stubs.go StateControllerBase.run
static func StateControllerBase_run(scb: Array, c: Char, f: Callable) -> void:
	var _r1 = scb
	for _i in _r1.size():
		var p: scParam = _r1[_i]
		if not f.call(p.id, p.exp_):
			return

# Go: stubs.go getRedirectedChar
static func getRedirectedChar(c: Char, sc: Array, rid: int, name: String) -> Char:
	if c.redirectMissing:
		return null
	if (c.redirect != null):
		return c.redirect
	return c

# Go: stubs.go vgCopies
static func vgCopies(c: Char, v: BytecodeValue) -> BytecodeValue:
	var saved: PackedFloat32Array = c.pos.duplicate()
	c.pos[0] = S.f32(c.pos[0] + 1.0)
	c.oldPos = saved.duplicate()
	var w: BytecodeValue = BytecodeValue_copy(v)
	BytecodeValue_SetI(w, 7)
	vgBump(BytecodeValue_copy(v))
	c.vel[2] = S.f32(w.value)
	return v

# Go: stubs.go vgBump
static func vgBump(v: BytecodeValue) -> void:
	BytecodeValue_SetI(v, 99)

