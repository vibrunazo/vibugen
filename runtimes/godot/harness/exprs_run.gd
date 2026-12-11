# The Godot arms of the four-way expression check (Milestone 1a step 4): every expression, on each of its character's
# scenarios, run by the interpreter on IKEMEN GO's compiled bytes and by the generated plain and fallback functions
# (exprs/c<char>_plain.gd, exprs/c<char>_fallback.gd, from compiler/backend-godot's ExprFuncs). Written for vibugen.
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/exprs_run.gd --project <project> \
#     --config runtimes/godot/godot_kit.toml --no-import --strict -- <exprs.json> <scenarios.json> <out>
#
# It writes <out>.interpreter, <out>.plain and <out>.fallback, a line a run, as oracle/exprs/vg_exprs.go writes
# IKEMEN GO's: the expression's index, the scenario's, the value's tag and its 64 bits, then each variable the run
# stored. A run that reaches a branch the runtime has not ported writes STOP and why.
extends SceneTree

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const World = preload("res://vibugen_runtime/core/world.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const Exp = preload("res://vibugen_runtime/vm/exp.gd")


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	var xf: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
	var scs: Array = JSON.parse_string(FileAccess.get_file_as_string(args[1]))
	var world := World.new()
	for arm in ["interpreter", "plain", "fallback"]:
		var out := FileAccess.open(args[2] + "." + arm, FileAccess.WRITE)
		var scripts := {}
		var exprs: Array = xf["exprs"]
		for ei in exprs.size():
			var x: Dictionary = exprs[ei]
			var ci := int(x["char"])
			var ch: Dictionary = xf["chars"][ci]
			var be := Marshalls.base64_to_raw(x["bytes"])
			var fn_name := "x_%d" % int(x["fn"])
			var script: GDScript = null
			if arm != "interpreter":
				var path := "res://exprs/c%d_%s.gd" % [ci, arm]
				if not scripts.has(path):
					scripts[path] = load(path)
				script = scripts[path]
			# BytecodeExp.pow's oldVersion, for the character whose expression it is
			var old_pow: bool = ch["ikemenversion"][0] == 0 and ch["ikemenversion"][1] == 0 and ch["mugenversion"][0] != 1
			var char_scs: Array = scs[ci]
			for si in char_scs.size():
				var sc: Dictionary = char_scs[si]
				var e := _set_up(world, sc)
				Unported.reason = ""
				Exp.stack.clear()
				var tag := 0
				var value := 0.0
				var line := ""
				if arm == "interpreter":
					Exp.old_pow = old_pow
					var v = Exp.run(be, e)
					if not Exp.stack.is_empty():
						line = "STACK %d" % Exp.stack.size()
					tag = v.vtype
					value = v.value
				else:
					var r: Array = script.call(fn_name, e)
					tag = int(r[0])
					value = float(r[1])
				if Unported.reason != "":
					line = "STOP " + Unported.reason
				elif line == "":
					line = "%d %s%s" % [tag, _bits64(value), _stores(world, sc)]
				out.store_line("%d %d %s" % [ei, si, line])
		out.close()
	world.free()
	quit(0)


func _f32(bits: int) -> float:
	var b := PackedByteArray()
	b.resize(4)
	b.encode_u32(0, bits)
	return b.decode_float(0)


func _bits32(f: float) -> int:
	return PackedFloat32Array([f]).to_byte_array().decode_u32(0)


func _bits64(f: float) -> String:
	var b := PackedFloat64Array([f]).to_byte_array()
	return "%08x%08x" % [b.decode_u32(4), b.decode_u32(0)]


# The scenario's players, from IKEMEN GO's terms (vg_exprs.go): teamside + 1, 320 / localcoord, and the constant
# data.fall.defence_mul as the trigger reads it, 1 / IKEMEN GO's.
func _set_up(world: World, sc: Dictionary) -> Entity:
	world.players.clear()
	world.run_order.clear()
	world.helpers.clear()
	world.projectiles.clear()
	world.round_state = int(sc["roundstate"])
	var runner: Entity = null
	for p in sc["players"]:
		var e := Entity.new()
		e.world = world
		# vg_exprs.go's newChar: no animation (anim nil, animNo 0) and an empty animation table
		e.char_data = CharData.new("scenario", {}, {}, Vector2i(320, 240))
		e.id = int(p["slot"])
		e.player_no = int(p["slot"])
		e.team_side = int(p["teamside"]) + 1
		e.life = int(p["life"])
		e.vel.x = _f32(int(p["vel_x"]))
		e.state_no = int(p["stateno"])
		e.state_time = int(p["time"])
		e.local_scale = Support.f32(320.0 / float(int(p["localcoord"])))
		for k in p["vars"]:
			e.vars[int(k)] = int(p["vars"][k])
		for k in p["fvars"]:
			e.fvars[int(k)] = _f32(int(p["fvars"][k]))
		for k in p["sysvars"]:
			e.sysvars[int(k)] = int(p["sysvars"][k])
		for k in p["sysfvars"]:
			e.sysfvars[int(k)] = _f32(int(p["sysfvars"][k]))
		e.constants = {"data.life": int(p["data_life"]),
			"data.fall.defence_mul": Support.f32(1.0 / _f32(int(p["defence_mul"])))}
		for k in p["velocity"]:
			e.constants[k] = _f32(int(p["velocity"][k]))
		world.add_player(e)
		if int(p["slot"]) == int(sc["runner"]):
			runner = e
	return runner


# The variables whose value differs from the scenario's, in slot, map and index order (vg_exprs.go's vgXStores).
func _stores(world: World, sc: Dictionary) -> String:
	var s := ""
	var players: Array = sc["players"]
	for i in players.size():
		var p: Dictionary = players[i]
		var e: Entity = world.players[i]
		var slot := int(p["slot"])
		for which in ["vars", "fvars", "sysvars", "sysfvars"]:
			var now: Dictionary = e.get(which)
			var was: Dictionary = p[which]
			var keys := now.keys()
			keys.sort()
			for k in keys:
				var floats: bool = which == "fvars" or which == "sysfvars"
				var v: int = _bits32(now[k]) if floats else int(now[k])
				if not was.has(str(k)) or int(was[str(k)]) != v:
					s += (" %d.%s[%d]=f:%08x" % [slot, which, k, v]) if floats else (" %d.%s[%d]=%d" % [slot, which, k, v])
	return s
