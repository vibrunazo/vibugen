# The trace runner's parts, written for vibugen and shared by harness/trace_run.gd and harness/bench.gd: an oracle
# trace read by tick, a world of players seeded from one of its ticks, and the runtime's ticks run and written in the
# trace's own terms (TestOpsTrace's comparison reads them).
extends RefCounted

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const World = preload("res://vibugen_runtime/core/world.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const AnimClock = preload("res://vibugen_runtime/core/anim_clock.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const CharVM = preload("res://vibugen_runtime/vm/char_vm.gd")
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const InputBuffer = preload("res://vibugen_runtime/input/input_buffer.gd")
const InputReader = preload("res://vibugen_runtime/input/input_reader.gd")


# The world of the character's players at the seed tick: its generated states, or with vm its compiled bytes run by
# the interpreter (vibugen_runtime/vm). Given the replay's inputs (read_inputs), each player gets its commands, as they
# stand at the seed tick (_replay_commands); without them, none.
static func world_from(ticks: Dictionary, char_name: String, seed_tick: int, vm: bool, inputs := {}) -> World:
	InputReader.method = 0 # the pin's SOCDResolution (oracle/config/config.ini), not the runtime's shipped 4
	var consts = load("res://chars/%s/constants.gd" % char_name)
	var states: Dictionary
	if vm:
		states = CharVM.states_from("res://chars/%s/bytecode.json" % char_name)
	else:
		states = load("res://chars/%s/states/index.gd" % char_name).STATES
	var data := CharData.new(char_name, states, consts.VALUES, consts.LOCALCOORD)
	data.table = consts.TABLE
	data.mugen_version = consts.MUGEN_VERSION
	data.ikemen_version = consts.IKEMEN_VERSION
	var anims := "res://chars/%s/data/animations.tres" % char_name
	if ResourceLoader.exists(anims):
		data.anims = load(anims)
	if vm:
		data.pool = CharVM.pool_from("res://chars/%s/bytecode.json" % char_name)
	var world := World.new()
	for e_line in ticks[seed_tick]["E"]:
		world.add_player(seed_player(e_line, ticks[seed_tick]["W"], data))
	# the match time from the T line's GameTime (the prematch time is 0), and the widths and heights the seed tick's
	# actionRun left, from each player's state type as the trace has it
	world.match_time = int(ticks[seed_tick]["T"][5])
	for e in world.players:
		e.reset_size()
	if not inputs.is_empty():
		data.commands = load("res://chars/%s/data/commands.tres" % char_name).commands
		for e in world.players:
			e.commands = CommandList.new(InputBuffer.new())
			e.commands.add_rows(data.commands)
			_replay_commands(e, ticks, inputs, seed_tick)
	return world


# A player's commands at the seed tick: IKEMEN GO resets them before the round's first frame (system.go 2525), and
# commandUpdate gives each frame's input to the input update and Step, with back and forward by the facing the frame
# starts with. The engine's frames before the trace's tick 0 (its T line's frame; probe 30) hold no key; from tick 0,
# each tick has the replay's. It stops where those ticks hold what it does not replay: a turn, a hit pause, or the
# round's end.
static func _replay_commands(e: Entity, ticks: Dictionary, inputs: Dictionary, seed_tick: int) -> void:
	var facing := f32_of(_e_line(ticks[0], e.id)[19])
	for f in int(ticks[0]["T"][2]):
		e.commands.input_update(0, facing < 0)
		e.commands.step()
	for t in range(0, seed_tick + 1):
		var line := _e_line(ticks[t], e.id)
		if t > 0 and f32_of(line[19]) != facing:
			Unported.reached("the replayed ticks: player %d turns on tick %d" % [e.id, t])
		if int(line[20]) > 0 or int(ticks[t]["T"][3]) > 2:
			Unported.reached("the replayed ticks: a hit pause or the round's end on tick %d" % t)
		e.commands.input_update(inputs[t][e.player_no], facing < 0)
		e.commands.step()


static func _e_line(tick: Dictionary, id: int) -> PackedStringArray:
	for f in tick["E"]:
		if int(f[3]) == id:
			return f
	return PackedStringArray()


# The replay's keys by tick: each line "<tick> <controller 1> .. <controller 8>", each controller's keys as IKEMEN GO's
# input bits (U, D, L, R, then the buttons a to m), which are CommandList.input_update's.
static func read_inputs(path: String) -> Dictionary:
	var out := {}
	for l in FileAccess.get_file_as_string(path).split("\n", false):
		var f := l.strip_edges().split(" ")
		var keys := []
		for k in range(1, f.size()):
			keys.append(int(f[k]))
		out[int(f[0])] = keys
	return out


# Runs the ticks after from up to last, each with the oracle's round state, and writes each to out. Gives the stop
# line, "STOP <tick> <why>", where the world halts (World.check_halt: the runtime reached a branch it has not ported)
# or, with check_non_finite, a non-finite float is stored; "" when it ran them all.
static func run_traced(world: World, ticks: Dictionary, from: int, last: int, out: FileAccess,
		check_non_finite: bool, inputs := {}) -> String:
	for t in range(from + 1, last + 1):
		world.round_state = int(ticks[t]["T"][3])
		for e in world.players:
			e.input_held = inputs[t][e.player_no] if inputs.has(t) else 0
		world.tick()
		var why := world.halt_reason
		if why == "" and check_non_finite:
			why = non_finite(world)
		if why != "":
			return "STOP %d %s" % [t, why]
		write_tick(out, t, world, ticks[t]["V"])
	return ""


# The benchmark's run (docs/benchmark.md), for harness/bench.gd and the export bench's main scene: the traced ticks
# from the seed to last, written to out_path (so the comparison checks the work the clock then times), then warm
# ticks, then timed ticks, all with the last traced tick's round state. Gives the line to print: "BENCH
# ticks=<timed ticks> usec=<their wall-clock microseconds> traced=<the md5 of what was written> warm=<the state's hash
# after the warm ticks> hash=<the end state's>", or "BENCH void: <why>" when the runtime stopped, stored a non-finite
# float or a player left its state.
static func bench(trace_path: String, char_name: String, seed_tick: int, last: int, out_path: String, warm: int,
		timed: int, vm: bool) -> String:
	var ticks := read_trace(trace_path)
	var world := world_from(ticks, char_name, seed_tick, vm)
	var out := FileAccess.open(out_path, FileAccess.WRITE)
	var stop := run_traced(world, ticks, seed_tick, last, out, true)
	if stop != "":
		out.store_line(stop)
	out.close()
	if stop != "":
		world.free()
		return "BENCH void: " + stop
	var states := []
	for e in world.players:
		states.append(e.state_no)
	for i in warm:
		world.tick()
	var after_warm := state_hash(world)
	var t0 := Time.get_ticks_usec()
	for i in timed:
		world.tick()
	var usec := Time.get_ticks_usec() - t0
	var why := world.halt_reason
	if why == "":
		why = non_finite(world)
	for i in world.players.size():
		if why == "" and world.players[i].state_no != states[i]:
			why = "player %d left state %d for %d" % [i, states[i], world.players[i].state_no]
	var line := "BENCH void: " + why
	if why == "":
		line = "BENCH ticks=%d usec=%d traced=%s warm=%s hash=%s" % [timed, usec, FileAccess.get_md5(out_path), after_warm,
			state_hash(world)]
	world.free()
	return line


# The md5 of each player's state, position, velocity and variables, every float as its bits.
static func state_hash(world: World) -> String:
	var parts := []
	for e in world.players:
		parts.append("%d %s %s %s %s" % [e.state_no, bits(e.pos.x), bits(e.pos.y), bits(e.vel.x), bits(e.vel.y)])
		for m in [e.vars, e.fvars, e.sysvars, e.sysfvars]:
			var keys: Array = m.keys()
			keys.sort()
			for k in keys:
				parts.append("%d=%s" % [k, bits(m[k]) if m[k] is float else str(m[k])])
	return " ".join(parts).md5_text()


# The trace's lines by tick: "T" its T line, "E", "W" and "V" lists of theirs, each split into fields.
static func read_trace(path: String) -> Dictionary:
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
static func f32_of(s: String) -> float:
	return Support.f32(s.to_float())


static func map_of(s: String, floats: bool) -> Dictionary:
	var m := {}
	for kv in s.trim_prefix("{").trim_suffix("}").split(",", false):
		var p := kv.split("=")
		m[int(p[0])] = f32_of(p[1]) if floats else int(p[1])
	return m


# One player from its E line (tick-spec.md section 9: tick, slot, id, player number, helper, state owner's id, state,
# state type, move type, x, y, x velocity, y velocity, animation, element, life, power, control, facing, hit pause, ...)
# and its W line (id, world x and y, the variable maps).
static func seed_player(f: PackedStringArray, w_lines: Array, data: CharData) -> Entity:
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
	e.vel = Vector3(f32_of(f[12]), f32_of(f[13]), 0.0)
	e.anim_no = int(f[14])
	if data.anims != null and data.anims.index_of(e.anim_no) >= 0:
		e.anim = AnimClock.new(data.anims, data.anims.index_of(e.anim_no))
		e.anim.known = false # the trace holds the action, not its clock
	e.life = int(f[16])
	e.power = int(f[17])
	e.ctrl = f[18] == "1"
	e.facing = f32_of(f[19])
	e.hit_pause_time = int(f[20])
	e.local_scale = Support.f32(320.0 / data.localcoord.x)
	e.minus = 3
	for w in w_lines:
		if int(w[1]) == e.id:
			e.pos = Vector3(f32_of(w[3]), f32_of(w[5]), 0.0)
			e.vars = map_of(w[7], false)
			e.fvars = map_of(w[9], true)
			e.sysvars = map_of(w[11], false)
			e.sysfvars = map_of(w[13], true)
	e.old_pos = e.pos
	return e


static func non_finite(world: World) -> String:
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
static func bits(x: float) -> String:
	if Support.f32(x) != x and not is_nan(x):
		return "notf32:%s" % String.num(x, 17)
	return "f:%08x" % Support.f32_bits(x)


# The trace's element field: the tracer's animElemNo(0) is IKEMEN GO's Lua function, which asks for the character's
# animElemNo(-1) (script.go 8015-8018, "animations step before scripts run"), undefined written as 0 (probe 35)
static func elem(e: Entity) -> int:
	return e.anim_elem_no(-1) if e.anim_elem_no_defined(-1) else 0


static func write_tick(out: FileAccess, t: int, world: World, v_lines: Array) -> void:
	out.store_line("T %d" % t)
	for slot in world.players.size():
		var e: Entity = world.players[slot]
		out.store_line("E t=%d slot=%d id=%d state=%d statetype=%s movetype=%s vx=%s vy=%s anim=%d elem=%d life=%d power=%d ctrl=%d facing=%s hitpause=%d" % [
			t, slot, e.id, e.state_no, e.state_type, e.move_type, bits(e.vel.x), bits(e.vel.y), e.anim_no, elem(e),
			e.life, e.power, int(e.ctrl), bits(e.facing), e.hit_pause_time])
		var maps := []
		for m in [e.vars, e.fvars, e.sysvars, e.sysfvars]:
			var keys: Array = m.keys()
			keys.sort()
			var kv := []
			for k in keys:
				kv.append("%d=%s" % [k, bits(m[k]) if m[k] is float else str(m[k])])
			maps.append("{" + ",".join(kv) + "}")
		out.store_line("W t=%d slot=%d id=%d x=%s y=%s vars=%s fvars=%s sysvars=%s sysfvars=%s" % [t, slot, e.id,
			bits(e.pos.x), bits(e.pos.y), maps[0], maps[1], maps[2], maps[3]])
	for v in v_lines:
		var e: Entity = world.players[int(v[2])]
		var kv := []
		for i in range(3, v.size()):
			var key: String = v[i].split("=")[0]
			if key.begins_with("f"):
				# Lua's fvar() reads fvarGet(i).ToF(): a stored NaN is undefined, which ToF reads as 0
				var f: float = e.fvars.get(int(key.substr(1)), 0.0)
				kv.append("%s=%s" % [key, bits(0.0 if is_nan(f) else f)])
			else:
				kv.append("%s=%d" % [key, e.vars.get(int(key), 0)])
		out.store_line("V t=%d slot=%s %s" % [t, v[2], " ".join(kv)])
