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
		data.states[no][4].call(e, data)
		if Unported.reason != "":
			out.store_line("%d STOP %s" % [no, Unported.reason])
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
