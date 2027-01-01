# The runtime's arm of the HitDef storage check (Milestone 1c step 1, compiler/backend-godot's TestHitDefStorage): each
# state named, run once on a fresh P1 of the character, and the HitDef the entity then holds, field by field, as
# oracle/exprs/vg_hitdef.go writes IKEMEN GO's. Written for vibugen.
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/hitdef_run.gd --project <project> \
#     --config runtimes/godot/godot_kit.toml --no-import --strict -- <character> <vm|plain> <out> <state>...
#
# Each line: the state number, the field's name and its value (an int in decimal, a bool as true or false, a float as
# its float32 bits in 8 hex digits or nan, a string quoted, an array its elements joined by commas). teamside is written
# as IKEMEN GO holds it, 0 for side 1: the runtime's team_side counts sides from 1. A run that reaches a branch the
# runtime has not ported writes STOP and why.
extends SceneTree

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const World = preload("res://vibugen_runtime/core/world.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const TraceLib = preload("res://harness/trace_lib.gd")
const FIRST_PAUSE := 214 # vghd's first state with a SuperPause or a Pause instead of a HitDef
const FIRST_EXPLOD := 221 # and its first with an Explod or a MakeDust
const FIRST_EFFECT := 230 # and with a palette effect, an afterimage or a shake
const FIRST_OVERRIDE := 248 # and with a HitOverride
const FIRST_REVERSAL := 256 # and with a ReversalDef, which leaves a HitDef as the first ones do
const IMAGE_TIMES := [238, 239] # those with an AfterImageTime
const PalFx = preload("res://vibugen_runtime/rendering/palfx.gd")


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	var data = TraceLib._char_data(args[0], args[1] == "vm")
	var out := FileAccess.open(args[2], FileAccess.WRITE)
	for s in args.slice(3):
		if not s.is_valid_int(): # the kit may add arguments of its own after ours
			continue
		var no := int(s)
		var world := World.new()
		var e := Entity.new()
		e.char_data = data
		e.state_owner = data
		e.constants = data.constants
		e.player_no = 0
		e.team_side = 1
		e.id = 56
		e.local_scale = Support.f32(320.0 / data.localcoord.x)
		world.add_player(e)
		# as vg_hitdef.go sets them: what an earlier HitDef of the state may have left
		e.hitdef.guard_dist_x = [160.0, 30.0]
		e.hitdef.guard_dist_y = [1000.0, 900.0]
		e.hitdef.guard_dist_z = [4.0, 5.0]
		Unported.reason = ""
		var leaves_hitdef := no < FIRST_PAUSE or no >= FIRST_REVERSAL
		if not leaves_hitdef:
			_before_pause(world, e)
		if no < FIRST_PAUSE or no >= FIRST_EXPLOD: # in a state of a character of the version asked for, as vgInAnothers: its own is the other
			e.char_data = TraceLib._char_data(args[0], args[1] == "vm")
			e.char_data.mugen_version = [1, 1 - int(data.mugen_version[1])]
		if leaves_hitdef: # the other, whose state it is
			var other := Entity.new()
			other.char_data = data
			other.state_owner = data
			other.constants = data.constants
			other.player_no = 1
			other.id = 57
			world.add_player(other)
			e.state_owner = other.char_data
		elif no >= FIRST_OVERRIDE: # as vg_hitdef.go's vgOverrideLines sets them
			for i in 8:
				e.hover[i] = [9, 8, 7, true]
			e.ho_slot = 5 # what another HitOverride left behind it
			e.ho_attr = 4
			e.ho_state = 3
			e.ho_time = 2
			e.ho_force_air = true
			world.randseed = 12345
		elif no >= FIRST_EFFECT:
			_before_effect(world, e)
		elif no >= FIRST_EXPLOD:
			_before_explod(world, e)
		if data.states[no][4].call(e, data): # a change of state: the rest of the state would not run
			out.store_line("%d STOP the controller ended its state" % no)
		if Unported.reason != "":
			out.store_line("%d STOP %s" % [no, Unported.reason])
		elif leaves_hitdef:
			var lines := PackedStringArray()
			for p in e.hitdef.get_property_list():
				if p["usage"] & PROPERTY_USAGE_SCRIPT_VARIABLE:
					var v = e.hitdef.get(p["name"])
					if p["name"] == "teamside":
						v = int(v) - 1
					if p["name"] == "palfx":
						lines.append("palfx " + ("none" if v == null else _palfx_def(v)))
						continue
					lines.append("%s %s" % [p["name"], _value(v)])
			lines.sort()
			for l in lines:
				out.store_line("%d %s" % [no, l])
		elif no >= FIRST_OVERRIDE:
			out.store_line("%d randseed %d" % [no, world.randseed])
			for i in 8:
				out.store_line("%d slot%d %d %d %d %s" % ([no, i] + e.hover[i]))
		elif no >= FIRST_EFFECT:
			var lines := _effect_lines(world, e)
			if no in IMAGE_TIMES: # without afterimages its value is not even worked out
				e.after_image = null
				data.states[no][4].call(e, data)
				lines.append("without %s %d" % [e.after_image == null, world.randseed])
			for l in lines:
				out.store_line("%d %s" % [no, l])
		elif no >= FIRST_EXPLOD:
			for l in _explod_lines(world, e):
				out.store_line("%d %s" % [no, l])
		else:
			for l in _pause_lines(world, e):
				out.store_line("%d %s" % [no, l])
		world.free()
	out.close()
	quit(0)


# As vg_hitdef.go's vgPauseLines sets them: an enemy beside the character, and what a Pause or a SuperPause is to set again
# when it is not given holds another value
static func _before_pause(world, e) -> void:
	var enemy := Entity.new()
	enemy.char_data = e.char_data
	enemy.state_owner = e.char_data
	enemy.constants = e.constants
	enemy.player_no = 1
	enemy.team_side = 2
	enemy.id = 57
	world.add_player(enemy)
	world.common_anims = TraceLib.common_set("2:5,100:5")
	world.super_player_no = 1
	world.super_end_cmd_buf_time = 3
	world.super_brightness = 0.25
	world.pause_player_no = 1
	world.pause_end_cmd_buf_time = 3
	e.sp_time = 77
	e.sp_move_time = 66
	e.sp_unhittable = false
	e.sp_p2_def_mul = 5.0
	e.sp_anim = 5
	e.sp_ffx = "s"
	e.sp_pos = Vector3(8, 9, 10)


# What the controller wrote, as vgPauseLines writes IKEMEN GO's
static func _pause_lines(world, e) -> PackedStringArray:
	var out := PackedStringArray(["super.time %d" % world.super_time_buffer, "super.player %d" % world.super_player_no,
			"super.endcmdbuftime %d" % world.super_end_cmd_buf_time, "super.bg %s" % world.super_pause_bg,
			"super.brightness " + _value(world.super_brightness), "pause.time %d" % world.pause_time_buffer,
			"pause.player %d" % world.pause_player_no, "pause.endcmdbuftime %d" % world.pause_end_cmd_buf_time,
			"pause.bg %s" % world.pause_bg, "movetime %d,%d" % [e.super_move_time, e.pause_move_time],
			"unhittable %d" % e.unhittable_time, "power %d" % e.power,
			"p2defmul " + _value(world.players[1].super_defense_mul_buffer)])
	for i in e.explods.size():
		var x = e.explods[i]
		out.append("spark%d %d \"%s\" %s,%s %d" % [i, x.anim_no, x.anim_ffx, _value(x.relative.x), _value(x.relative.y), x.sprpriority])
	return out


# As vg_hitdef.go's vgEffectLines sets them
static func _before_effect(world, e) -> void:
	e.local_scale = 0.75
	for fx in [e.palfx, world.all_palfx, world.bg_palfx]:
		fx.time = 7
		fx.color = 0.5
		fx.add = Vector3i(1, 2, 3)
		fx.mul = Vector3i(4, 5, 6)
		fx.sinadd = Vector3i(7, 8, 9)
		fx.sin_period = 10
		fx.sin_time = 3
	var shake = world.env_shake
	shake.time = 5
	shake.freq = 6.0
	shake.ampl = 7.0
	shake.phase = 8.0
	shake.mul = 9.0
	shake.dir = 10.0
	shake.diradd = 11.0
	shake.decay = 12.0
	shake.cur_time = 4
	shake.offset = Vector2(13, 14)
	e.after_image = Entity.AfterImage.new()
	e.after_image.time = 5
	e.after_image.length = 2
	e.after_image.clock = 4
	e.after_image.setup()
	world.randseed = 12345


# All that the six controllers write, as vgEffectLines writes IKEMEN GO's
static func _effect_lines(world, e) -> PackedStringArray:
	var ai = e.after_image
	var es = world.env_shake
	var out := PackedStringArray(["randseed %d" % world.randseed, "invisible %s" % e.invisible, "palfx " + _palfx(e.palfx), "all_palfx " + _palfx(world.all_palfx),
			"bg_palfx " + _palfx(world.bg_palfx), "image.times %d %d" % [ai.time, ai.clock],
			"image.length %d gaps %d %d" % [ai.length, ai.timegap, ai.framegap], "image.trans %s %d,%d" % [ai.trans, ai.alpha.x, ai.alpha.y],
			"image.ignorehitpause %s" % ai.ignore_hit_pause, "image.places %d" % ai.kept.size(),
			"shake.time %d %d" % [es.time, es.cur_time], "shake.wave " + _value([es.freq, es.ampl, es.phase]),
			"shake.more " + _value([es.mul, es.dir, es.diradd, es.decay]), "shake.offset " + _value([es.offset.x, es.offset.y])])
	for i in ai.steps.size():
		var p = ai.steps[i]
		out.append("image.step%d %s add %s mul %s invert %s %d %d neg %s" % [i, _value(p.e_color), _colour(p.e_add), _colour(p.e_mul),
				p.e_invertall, p.e_invertblend, p.invertblend, p.e_allow_neg])
	return out


static func _palfx(p) -> String:
	return "%s neg %s sintime %d" % [_palfx_def(p), p.allow_neg, p.sin_time]


static func _palfx_def(p) -> String:
	if p.time == 0:
		return "none"
	return "%d color %s add %s mul %s sinadd %s %d invert %s %d" % [p.time, _value(p.color), _colour(p.add), _colour(p.mul), _colour(p.sinadd),
			p.sin_period, p.invertall, p.invertblend]


static func _colour(v: Vector3i) -> String:
	return "[%d %d %d]" % [v.x, v.y, v.z]


# As vg_hitdef.go's vgExplodLines sets them
static func _before_explod(world, e) -> void:
	world.game_width = 320.0
	world.match_time = 9
	world.randseed = 12345
	e.pos = Vector3(10.1, 0.3, 0)
	e.facing = 1.0
	e.offset = Vector2(2, 3)
	e.constants["size.draw.offset.x"] = 1.5
	e.constants["size.draw.offset.y"] = 2.25
	e.dust_count = 2 + e.st_wgi().mugen_version[1]
	e.dust_pos = Vector3(7, 8, 0) # an earlier MakeDust's
	e.dust_every = 9
	world.common_anims = TraceLib.common_set("2:5,120:5")
	world.players[1].pos = Vector3(60.7, -5.2, 0)
	world.players[1].facing = -1.0
	world.players[1].local_scale = 0.5
	world.players[1].ghv.fall_envshake_ampl = 9


# The explod it made, as vgExplodLines writes IKEMEN GO's
static func _explod_lines(world, e) -> PackedStringArray:
	var out := PackedStringArray(["explods %d" % e.explods.size(), "dust %d" % e.dust_count, "palfx.invertblend %d" % e.palfx.invertblend])
	if e.explods.is_empty():
		return out
	out.append("randseed %d" % world.randseed)
	var x = e.explods[0]
	out.append_array(["explod.id %d" % x.id, "explod.of %d at %d" % [x.owner_id, x.timestamp],
			"explod.anim \"%s\" %d" % [x.anim_ffx, x.anim_no], "explod.postype " + x.postype, "explod.on_screen %s" % (x.space == "screen"),
			"explod.relative " + _values(x.relative), "explod.offset " + _values(x.offset),
			"explod.pos %s %s %s" % [_values(x.pos), _values(x.old_pos), _values(x.new_pos)], "explod.velocity " + _values(x.velocity),
			"explod.accel " + _values(x.accel), "explod.scale %s,%s" % [_value(x.scale.x), _value(x.scale.y)],
			"explod.facing %s %s %s" % [_value(x.facing), _value(x.relative_facing), _value(x.vfacing)],
			"explod.bind %d %d" % [x.bind_id, x.bind_time],
			"explod.times %d %d %d" % [x.remove_time, x.super_move_time, x.pause_move_time], "explod.sprpriority %d" % x.sprpriority,
			"explod.layer %d" % x.layer, "explod.ontop %s" % x.ontop, "explod.under %s" % x.under,
			"explod.trans %s %d,%d" % [x.trans, x.alpha.x, x.alpha.y], "explod.ownpal %s" % x.own_pal,
			"explod.shadow %d,%d,%d" % [x.shadow.x, x.shadow.y, x.shadow.z], "explod.removeongethit %s" % x.remove_on_get_hit,
			"explod.ignorehitpause %s" % x.ignore_hit_pause])
	return out


static func _values(v: Vector3) -> String:
	return "%s,%s,%s" % [_value(v.x), _value(v.y), _value(v.z)]


static func _value(v) -> String:
	match typeof(v):
		TYPE_BOOL:
			return "true" if v else "false"
		TYPE_INT:
			return str(v)
		TYPE_FLOAT:
			if is_nan(v):
				return "nan"
			var b := PackedByteArray()
			b.resize(4)
			b.encode_float(0, v)
			return "%08x" % b.decode_u32(0)
		TYPE_STRING:
			return "\"%s\"" % v
		TYPE_ARRAY:
			var parts := PackedStringArray()
			for x in v:
				parts.append(_value(x))
			return ",".join(parts)
	return "?"
