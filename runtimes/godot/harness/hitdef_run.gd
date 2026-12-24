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
		if no >= FIRST_PAUSE:
			_before_pause(world, e)
		data.states[no][4].call(e, data)
		if Unported.reason != "":
			out.store_line("%d STOP %s" % [no, Unported.reason])
		elif no >= FIRST_PAUSE:
			for l in _pause_lines(world, e):
				out.store_line("%d %s" % [no, l])
		else:
			var lines := PackedStringArray()
			for p in e.hitdef.get_property_list():
				if p["usage"] & PROPERTY_USAGE_SCRIPT_VARIABLE:
					var v = e.hitdef.get(p["name"])
					if p["name"] == "teamside":
						v = int(v) - 1
					lines.append("%s %s" % [p["name"], _value(v)])
			lines.sort()
			for l in lines:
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
		out.append("spark%d %d \"%s\" %s,%s %d" % [i, x.anim_no, x.anim_ffx, _value(x._relative.x), _value(x._relative.y), x.priority])
	return out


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
