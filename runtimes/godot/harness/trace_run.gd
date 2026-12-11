# Runs a compiled character's players from a seed taken out of an oracle trace, tick by tick, and writes what the
# runtime computes as a trace of its own, every float as its 32-bit pattern. Written for vibugen. The comparison reads
# it beside the oracle's (compiler/backend-godot, TestOpsTrace).
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/trace_run.gd --project <project> \
#     --config runtimes/godot/godot_kit.toml --no-import --strict \
#     -- <oracle trace> <character> <seed tick> <last tick> <out> [vm] [nonfinite]
#
# With vm, the character's states are IKEMEN GO's compiled form (chars/<character>/bytecode.json), run by the
# interpreter (vibugen_runtime/vm), not its generated states. With nonfinite, a non-finite float stored is not a stop
# (probe 28 compares what each form stores).
#
# The seed is each player's E and W lines at the seed tick: state, state type and move type, position, velocity,
# life, power, control, facing, hit pause, animation and the variables. The round state of each tick is the oracle's
# (the round's own steps are not ported). The run stops, writing STOP and why, where the runtime reaches a branch it
# has not ported, or where a non-finite float is stored to a variable, a velocity or a position.
extends SceneTree

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const World = preload("res://vibugen_runtime/core/world.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const CharVM = preload("res://vibugen_runtime/vm/char_vm.gd")


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	var ticks := _read_trace(args[0])
	var char_name := args[1]
	var seed_tick := int(args[2])
	var last := int(args[3])
	var out := FileAccess.open(args[4], FileAccess.WRITE)
	var consts = load("res://chars/%s/constants.gd" % char_name)
	var options := args.slice(5)
	var states: Dictionary
	if "vm" in options:
		states = CharVM.states_from("res://chars/%s/bytecode.json" % char_name)
	else:
		states = load("res://chars/%s/states/index.gd" % char_name).STATES
	var data := CharData.new(char_name, states, consts.VALUES, consts.LOCALCOORD)
	var world := World.new()
	for e_line in ticks[seed_tick]["E"]:
		world.add_player(_seed(e_line, ticks[seed_tick]["W"], data))
	for t in range(seed_tick + 1, last + 1):
		world.round_state = int(ticks[t]["T"][3])
		world.tick()
		var why := Unported.reason
		if why == "" and not ("nonfinite" in options):
			why = _non_finite(world)
		if why != "":
			out.store_line("STOP %d %s" % [t, why])
			out.close()
			world.free()
			quit(1)
			return
		_write(out, t, world, ticks[t]["V"])
	out.close()
	world.free()
	quit(0)


# The trace's lines by tick: "T" its T line, "E", "W" and "V" lists of theirs, each split into fields.
func _read_trace(path: String) -> Dictionary:
	var ticks := {}
	var cur := -1
	for l in FileAccess.get_file_as_string(path).split("\n", false):
		if l.begins_with("#"):
			continue
		var f := l.strip_edges().split(" ")
		if f[0] == "T":
			cur = int(f[1])
			ticks[cur] = {"T": f, "E": [], "W": [], "V": []}
		elif cur >= 0 and f[0] in ["E", "W", "V"]:
			ticks[cur][f[0]].append(f)
	return ticks


# A float of the oracle's, written with 9 significant digits: the float32 it names.
func _f32(s: String) -> float:
	return Support.f32(s.to_float())


func _map(s: String, floats: bool) -> Dictionary:
	var m := {}
	for kv in s.trim_prefix("{").trim_suffix("}").split(",", false):
		var p := kv.split("=")
		m[int(p[0])] = _f32(p[1]) if floats else int(p[1])
	return m


# One player from its E line (tick-spec.md section 9: tick, slot, id, player number, helper, state owner's id, state,
# state type, move type, x, y, x velocity, y velocity, animation, element, life, power, control, facing, hit pause, ...)
# and its W line (id, world x and y, the variable maps).
func _seed(f: PackedStringArray, w_lines: Array, data: CharData) -> Entity:
	var e := Entity.new()
	e.char_data = data
	e.state_owner = data
	e.constants = data.constants
	e.id = int(f[3])
	e.player_no = int(f[4]) - 1
	e.helper_index = int(f[5])
	e.team_side = e.player_no % 2 + 1 # a player's teamside is its player number's parity
	e.state_no = int(f[7])
	e.state_type = f[8]
	e.move_type = f[9]
	var known: Array = data.states.get(e.state_no, [])
	e.physics = known[2] if known.size() == 5 else "U" # a common state's physics is not in the registry
	e.vel = Vector3(_f32(f[12]), _f32(f[13]), 0.0)
	e.anim_no = int(f[14])
	e.anim_elem = int(f[15])
	e.life = int(f[16])
	e.power = int(f[17])
	e.ctrl = f[18] == "1"
	e.facing = _f32(f[19])
	e.hit_pause_time = int(f[20])
	e.local_scale = Support.f32(320.0 / data.localcoord.x)
	e.minus = 3
	for w in w_lines:
		if int(w[1]) == e.id:
			e.pos = Vector3(_f32(w[3]), _f32(w[5]), 0.0)
			e.vars = _map(w[7], false)
			e.fvars = _map(w[9], true)
			e.sysvars = _map(w[11], false)
			e.sysfvars = _map(w[13], true)
	e.old_pos = e.pos
	return e


func _non_finite(world: World) -> String:
	for e in world.players:
		for m in [["fvars", e.fvars], ["sysfvars", e.sysfvars]]:
			for k in m[1]:
				if not is_finite(m[1][k]):
					return "a non-finite float stored to %s[%d] of entity %d" % [m[0], k, e.id]
		for v in [["pos", e.pos], ["vel", e.vel]]:
			if not (is_finite(v[1].x) and is_finite(v[1].y) and is_finite(v[1].z)):
				return "a non-finite float stored to the %s of entity %d" % [v[0], e.id]
	return ""


# A float as its 32-bit pattern, after checking it is exactly a float32: one that is not fails the comparison.
func _bits(x: float) -> String:
	if Support.f32(x) != x and not is_nan(x):
		return "notf32:%s" % String.num(x, 17)
	return "f:%08x" % Support.f32_bits(x)


func _write(out: FileAccess, t: int, world: World, v_lines: Array) -> void:
	out.store_line("T %d" % t)
	for slot in world.players.size():
		var e: Entity = world.players[slot]
		out.store_line("E t=%d slot=%d id=%d state=%d statetype=%s movetype=%s vx=%s vy=%s life=%d power=%d ctrl=%d facing=%s hitpause=%d" % [
			t, slot, e.id, e.state_no, e.state_type, e.move_type, _bits(e.vel.x), _bits(e.vel.y), e.life, e.power,
			int(e.ctrl), _bits(e.facing), e.hit_pause_time])
		var maps := []
		for m in [e.vars, e.fvars, e.sysvars, e.sysfvars]:
			var keys: Array = m.keys()
			keys.sort()
			var kv := []
			for k in keys:
				kv.append("%d=%s" % [k, _bits(m[k]) if m[k] is float else str(m[k])])
			maps.append("{" + ",".join(kv) + "}")
		out.store_line("W t=%d slot=%d id=%d x=%s y=%s vars=%s fvars=%s sysvars=%s sysfvars=%s" % [t, slot, e.id,
			_bits(e.pos.x), _bits(e.pos.y), maps[0], maps[1], maps[2], maps[3]])
	for v in v_lines:
		var e: Entity = world.players[int(v[2])]
		var kv := []
		for i in range(3, v.size()):
			var key: String = v[i].split("=")[0]
			if key.begins_with("f"):
				# Lua's fvar() reads fvarGet(i).ToF(): a stored NaN is undefined, which ToF reads as 0
				var f: float = e.fvars.get(int(key.substr(1)), 0.0)
				kv.append("%s=%s" % [key, _bits(0.0 if is_nan(f) else f)])
			else:
				kv.append("%s=%d" % [key, e.vars.get(int(key), 0)])
		out.store_line("V t=%d slot=%s %s" % [t, v[2], " ".join(kv)])
