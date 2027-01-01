# The Godot arms of the four-way expression check (Milestone 1a step 4): every expression, on each of its character's
# scenarios, run by the interpreter on IKEMEN GO's compiled bytes and by the generated plain and fallback functions, and
# by the one that writes it as a controller's trigger (exprs/c<char>_plain.gd, _fallback.gd and _trigger.gd, from
# compiler/backend-godot's ExprFuncs). Written for vibugen.
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/exprs_run.gd --project <project> \
#     --config runtimes/godot/godot_kit.toml --no-import --strict -- <exprs.json> <scenarios.json> <out>
#
# It writes <out>.interpreter, <out>.plain, <out>.fallback and <out>.trigger, a line a run, as oracle/exprs/vg_exprs.go writes
# IKEMEN GO's: the expression's index, the scenario's, the value's tag and its 64 bits, then each variable the run
# stored, the generator's state and the lists of the nearest enemies it left. A run that reaches a branch the runtime has not ported writes STOP and why.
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
	var exprs: Array = xf["exprs"]
	var by_char := {} # each character's expressions, by index
	for ei in exprs.size():
		by_char.get_or_add(int(exprs[ei]["char"]), []).append(ei)
	for arm in ["interpreter", "plain", "fallback", "trigger"]:
		var out := FileAccess.open(args[2] + "." + arm, FileAccess.WRITE)
		for ci: int in by_char:
			var ch: Dictionary = xf["chars"][ci]
			var script: GDScript = load("res://exprs/c%d_%s.gd" % [ci, arm]) if arm != "interpreter" else null
			# BytecodeExp.pow's oldVersion, for the character whose expressions they are
			Exp.old_pow = ch["ikemenversion"][0] == 0 and ch["ikemenversion"][1] == 0 and ch["mugenversion"][0] != 1
			Exp.pool = PackedStringArray(ch["pool"] if ch["pool"] != null else [])
			var code := {}
			for ei: int in by_char[ci]:
				code[ei] = Marshalls.base64_to_raw(exprs[ei]["bytes"])
			for si in (scs[ci] as Array).size():
				var sc: Dictionary = scs[ci][si]
				# the players serve every expression that stores nothing: what else a run moves, the generator and the
				# enemy lists' staleness, is set again before each
				var e: Entity = null
				for ei: int in by_char[ci]:
					if e == null:
						e = _set_up(world, sc, ch)
					world.randseed = int(sc["randseed"])
					world.enemy_near_changed = true
					for p in world.players:
						p.p2_enemy_backup = 0
					Unported.reason = ""
					Exp.stack.clear()
					var tag := 0
					var value := 0.0
					var line := ""
					if arm == "interpreter":
						var v = Exp.run(code[ei], e)
						if not Exp.stack.is_empty():
							line = "STACK %d" % Exp.stack.size()
						tag = v.vtype
						value = v.value
					else:
						var r: Array = script.call("x_%d" % int(exprs[ei]["fn"]), e)
						tag = int(r[0])
						value = float(r[1])
					var stores := _stores(world, sc)
					if Unported.reason != "":
						line = "STOP " + Unported.reason
					elif line == "":
						line = "%d %s%s seed=%d near=%s" % [tag, _bits64(value), stores, world.randseed, _near(world, sc)]
					out.store_line("%d %d %s" % [ei, si, line])
					if stores != "" or line.begins_with("STOP"):
						e = null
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
func _set_up(world: World, sc: Dictionary, ch: Dictionary) -> Entity:
	world.players.clear()
	world.run_order.clear()
	world.helpers.clear()
	world.projectiles.clear()
	# the scenario's round state as vg_exprs.go sets it up in IKEMEN GO: its ctrl.time and over.waittime, then the
	# countdown, the finish and the match's end (roundState)
	world.ctrl_time = 30
	world.over_waittime = 45
	world.round_no = 0 # vg_exprs.go leaves sys.roundNo and sys.roundsExisted at Go's zero values
	# and sys.winTeam, sys.winType, sys.wins and sys.matchWins: side 1 has won, with WT_Normal, and no side has a win
	# (so a KO scenario's WinKO is true for side 1's players, and MatchOver false)
	world.win_team = 0
	world.win_type = [0, 0]
	world.wins = [0, 0]
	world.match_wins = [0, 0]
	world.post_match = false
	world.finish_type = 0
	world.intro = 0
	match int(sc["roundstate"]):
		0:
			world.post_match = true
		1:
			world.intro = 1
		3:
			world.intro = -1
			world.finish_type = 1 # FT_KO
		4:
			world.intro = -100
			world.finish_type = 1
	assert(world.round_state() == int(sc["roundstate"]))
	world.match_time = int(sc["gametime"])
	world.enemy_near_changed = true
	for side in 2:
		world.team_mode[side] = int(sc["tmode"][side])
		world.num_simul[side] = int(sc["numsimul"][side])
	world.randseed = int(sc["randseed"])
	# step 6's stop C: the x limits and the camera's screen position and scale
	world.xmin = _f32(int(sc["xmin"]))
	world.xmax = _f32(int(sc["xmax"]))
	world.camera.screen_pos = [_f32(int(sc["screenpos"][0])), _f32(int(sc["screenpos"][1]))]
	world.camera.scale = _f32(int(sc["camscale"]))
	var runner: Entity = null
	for p in sc["players"]:
		var e := Entity.new()
		e.world = world
		# vg_exprs.go's newChar: no animation (anim nil, animNo 0) and an empty animation table
		e.char_data = CharData.new("scenario", {}, {}, Vector2i(int(p["localcoord"]), 240))
		e.char_data.mugen_version = [int(ch["mugenversion"][0]), int(ch["mugenversion"][1])]
		e.char_data.ikemen_version = [int(ch["ikemenversion"][0]), int(ch["ikemenversion"][1]), int(ch["ikemenversion"][2])]
		if p["mugenversion"] != null: # another character than the expressions'
			e.char_data.mugen_version = [int(p["mugenversion"][0]), int(p["mugenversion"][1])]
			e.char_data.ikemen_version = [int(p["ikemenversion"][0]), int(p["ikemenversion"][1]), int(p["ikemenversion"][2])]
		e.state_owner = e.char_data
		e.id = int(p["slot"])
		e.player_no = int(p["slot"])
		e.team_side = int(p["teamside"]) + 1
		e.life = int(p["life"])
		e.vel.x = _f32(int(p["vel_x"]))
		e.state_no = int(p["stateno"])
		e.state_time = int(p["time"])
		for k in p["vars"]:
			e.vars[int(k)] = int(p["vars"][k])
		for k in p["fvars"]:
			e.fvars[int(k)] = _f32(int(p["fvars"][k]))
		for k in p["sysvars"]:
			e.sysvars[int(k)] = int(p["sysvars"][k])
		for k in p["sysfvars"]:
			e.sysfvars[int(k)] = _f32(int(p["sysfvars"][k]))
		world.ai_level[e.player_no] = _f32(int(p["ai_level"]))
		e.constants = {"data.life": int(p["data_life"]), "data.power": int(p["data_power"]), "data.liedown.time": int(p["liedown_time"]),
			"data.fall.defence_mul": Support.f32(1.0 / _f32(int(p["defence_mul"])))}
		for k in p["scaled"]:
			e.constants[k] = _f32(int(p["scaled"][k]))
		# step 3's second part: position, y velocity, control, the previous state, power, facing, the types, [Size],
		# the widths and heights of actionRun's reset come last
		e.pos = Vector3(_f32(int(p["pos_x"])), _f32(int(p["pos_y"])), 0.0)
		e.vel.y = _f32(int(p["vel_y"]))
		e.ctrl = p["ctrl"]
		e.prev_state_no = int(p["prevstateno"])
		e.power = int(p["power"])
		e.move_contact_type = int(p["mctype"])
		e.char_data.name_low = String(p["namelow"]) # Go's strings.ToLower, as the scenario gives it
		e.move_contact_time = int(p["mctime"])
		e.hitdef.attr = int(p["hitdefattr"])
		e.in_guard_dist = p["inguarddist"]
		e.facing = float(int(p["facing"]))
		e.state_type = p["statetype"]
		e.move_type = p["movetype"]
		var size_keys := ["size.ground.back", "size.ground.front", "size.height", "size.air.back", "size.air.front"]
		for i in 5:
			e.constants[size_keys[i]] = _f32(int(p["size"][i]))
		e.constants["size.xscale"] = _f32(int(p["xscale"]))
		e.constants["size.proj.doscale"] = int(p["doscale"])
		e.life_max = int(p["lifemax"])
		e.char_data.constants = e.constants
		e.char_data.table = {"default.legacygamedistancespec": 1.0 if p["legacy"] else 0.0}
		e.ghv.reset(e) # newChar's clearState (char.go 3548), which the world does for a player that enters it
		world.add_player(e)
		if int(p["slot"]) == int(sc["runner"]):
			runner = e
	# each in its state's owner's units and with its constants in them, as stateChange1 leaves it; the sizes after, as
	# actionRun's reset gives them
	for i in world.players.size():
		var e: Entity = world.players[i]
		var p: Dictionary = sc["players"][i]
		e.minus = int(p["minus"])
		e.state_owner = world.char_data_of(int(p["owner"]))
		e.local_scale = e.state_owner.local_scale
		e.constants = e.char_data.constants_at(e.local_scale)
		e.reset_size()
		e.edge_width = [_f32(int(p["edge_width"][0])), _f32(int(p["edge_width"][1]))]
	return runner


# The lists of the nearest enemies as the run left them: each player's for P2, its for enemynear and the last P2 it found; or
# stale, when no read has made one (vg_exprs.go's vgXNear).
func _near(world: World, sc: Dictionary) -> String:
	if world.enemy_near_changed:
		return "stale"
	var out := PackedStringArray()
	for i in (sc["players"] as Array).size():
		var e: Entity = world.players[i]
		out.append("%d:%s/%s/%d" % [int(sc["players"][i]["slot"]), ",".join(e.p2_enemy_list.map(str)),
				",".join(e.enemy_near_list.map(str)), e.p2_enemy_backup])
	return ";".join(out)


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
