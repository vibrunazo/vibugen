# A port by hand of IKEMEN GO v1.0.0's PosSet, PosAdd, VelSet, VelAdd and VelMul (src/bytecode.go 5777-5924) and the
# Char methods they call (src/char.go 7467-7519), for spike S1; and of the harness's synthetic vgCopies. A port of
# IKEMEN GO's code: under IKEMEN GO's MIT licence (spikes/s1/LICENCE-IKEMEN-GO.txt).
#
# Go's float32 arithmetic is rounded after each operation (S.f32); a Char's [3]float32 fields are PackedFloat32Array,
# which store float32. Go copies an array on assignment: duplicate() here.
extends RefCounted

const S := preload("res://hand-first/support.gd")
const V := preload("res://hand-first/values.gd")

const POS_X := 0
const POS_Y := 1
const POS_Z := 2


class Char:
	var id: int
	var localscl: float
	var pos := PackedFloat32Array([0, 0, 0])
	var old_pos := PackedFloat32Array([0, 0, 0])
	var inter_pos := PackedFloat32Array([0, 0, 0])
	var vel := PackedFloat32Array([0, 0, 0])
	var facing: float
	var ground_level: float
	var platform_pos_y: float
	var bind_to_id: int
	var bind_pos := PackedFloat32Array([0, 0, 0])
	var bind_pos_add := PackedFloat32Array([0, 0, 0])
	var player_type: bool
	var near_clears := 0
	var redirect: Char = null
	var redirect_missing := false

	func is_player_type() -> bool:
		return player_type

	func enemy_near_p2_clear() -> void:
		near_clears += 1


# What the stubs stand for: the camera's x, the flag setPosX raises, the players that exist.
class Sys:
	var cam_x: float
	var enemy_near_changed := false
	var players := {}

	func player_id(id: int) -> Variant:
		return players.get(id)


static func redirected(c: Char) -> Char:
	if c.redirect_missing:
		return null
	if c.redirect != null:
		return c.redirect
	return c


static func set_pos_x(sys: Sys, c: Char, x: float, all: bool) -> void:
	if c.pos[0] != x:
		if c.is_player_type():
			sys.enemy_near_changed = true
		else:
			c.enemy_near_p2_clear()
		c.pos[0] = x
	if all:
		c.old_pos[0] = x
		c.inter_pos[0] = x


static func set_pos_y(sys: Sys, c: Char, y: float, all: bool) -> void:
	c.pos[1] = y
	if all:
		c.old_pos[1] = y
		c.inter_pos[1] = y


static func set_pos_z(sys: Sys, c: Char, z: float, all: bool) -> void:
	if c.pos[2] != z:
		if c.is_player_type():
			sys.enemy_near_changed = true
		else:
			c.enemy_near_p2_clear()
		c.pos[2] = z
	if all:
		c.old_pos[2] = z
		c.inter_pos[2] = z


static func add_x(sys: Sys, c: Char, x: float) -> void:
	set_pos_x(sys, c, S.f32(c.pos[0] + S.f32(x * c.facing)), true)


static func add_y(sys: Sys, c: Char, y: float) -> void:
	set_pos_y(sys, c, S.f32(c.pos[1] + y), true)


static func add_z(sys: Sys, c: Char, z: float) -> void:
	set_pos_z(sys, c, S.f32(c.pos[2] + z), false)


static func bound(sys: Sys, crun: Char, i: int) -> bool:
	return crun.bind_to_id > 0 and not is_nan(crun.bind_pos[i]) and sys.player_id(crun.bind_to_id) != null


# params: [[id, value], ...] in stored order; each value is what its expression evaluates to (evalF)
static func pos_set(sys: Sys, c: Char, params: Array) -> void:
	var crun := redirected(c)
	if crun == null:
		return
	var redirscale := S.f32(c.localscl / crun.localscl)
	for p in params:
		match p[0]:
			POS_X:
				var x := S.f32(S.f32(sys.cam_x / crun.localscl) + S.f32(p[1] * redirscale))
				set_pos_x(sys, crun, x, true)
				if bound(sys, crun, 0):
					crun.bind_pos_add[0] = x
			POS_Y:
				var y := S.f32(S.f32(S.f32(p[1] * redirscale) + crun.ground_level) + crun.platform_pos_y)
				set_pos_y(sys, crun, y, true)
				if bound(sys, crun, 1):
					crun.bind_pos_add[1] = y
			POS_Z:
				var z := S.f32(p[1] * redirscale)
				set_pos_z(sys, crun, z, true)
				if bound(sys, crun, 2):
					crun.bind_pos_add[2] = z


static func pos_add(sys: Sys, c: Char, params: Array) -> void:
	var crun := redirected(c)
	if crun == null:
		return
	var redirscale := S.f32(c.localscl / crun.localscl)
	for p in params:
		match p[0]:
			POS_X:
				var x := S.f32(p[1] * redirscale)
				add_x(sys, crun, x)
				if bound(sys, crun, 0):
					crun.bind_pos_add[0] = x
			POS_Y:
				var y := S.f32(p[1] * redirscale)
				add_y(sys, crun, y)
				if bound(sys, crun, 1):
					crun.bind_pos_add[1] = y
			POS_Z:
				# IKEMEN GO tests and writes index 0 here, not 2: kept
				var z := S.f32(p[1] * redirscale)
				add_z(sys, crun, z)
				if bound(sys, crun, 0):
					crun.bind_pos_add[0] = z


static func vel_set(sys: Sys, c: Char, params: Array) -> void:
	var crun := redirected(c)
	if crun == null:
		return
	var redirscale := S.f32(c.localscl / crun.localscl)
	for p in params:
		crun.vel[p[0]] = S.f32(p[1] * redirscale)


static func vel_add(sys: Sys, c: Char, params: Array) -> void:
	var crun := redirected(c)
	if crun == null:
		return
	var redirscale := S.f32(c.localscl / crun.localscl)
	for p in params:
		crun.vel[p[0]] = S.f32(crun.vel[p[0]] + S.f32(p[1] * redirscale))


static func vel_mul(sys: Sys, c: Char, params: Array) -> void:
	var crun := redirected(c)
	if crun == null:
		return
	for p in params:
		crun.vel[p[0]] = S.f32(crun.vel[p[0]] * p[1])


# vgCopies (spikes/s1/oracle/stubs.go): Go copies the array and the struct
static func copies(c: Char, v: V.BV) -> V.BV:
	var saved := c.pos.duplicate()
	c.pos[0] = S.f32(c.pos[0] + 1)
	c.old_pos = saved
	var w := v.copy()
	w.set_i(7)
	bump(v.copy())
	c.vel[2] = S.f32(w.value)
	return v


static func bump(v: V.BV) -> void:
	v.set_i(99)
