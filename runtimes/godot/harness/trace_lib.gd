# The trace runner's parts, written for vibugen and shared by harness/trace_run.gd and harness/bench.gd: an oracle
# trace read by tick, a world of players seeded from one of its ticks, and the runtime's ticks run and written in the
# trace's own terms (TestOpsTrace's comparison reads them).
extends RefCounted

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const World = preload("res://vibugen_runtime/core/world.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const AnimClock = preload("res://vibugen_runtime/core/anim_clock.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const SoundEvent = preload("res://vibugen_runtime/core/sound_event.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const Stage = preload("res://vibugen_runtime/core/stage.gd")
const CharVM = preload("res://vibugen_runtime/vm/char_vm.gd")
const KINDS := ["none", "add", "sub", "subadd", "default"] # the kinds of transparency as IKEMEN GO numbers them
const POSTYPES := ["P1", "P2", "Front", "Back", "Left", "Right", "None"] # and the places an explod goes by
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const InputBuffer = preload("res://vibugen_runtime/input/input_buffer.gd")
const InputReader = preload("res://vibugen_runtime/input/input_reader.gd")
const DrawOrder = preload("res://vibugen_runtime/rendering/draw_order.gd")


# How far below the stage's own ground a run takes place, every player's ground there with it, in the stage's units: a check
# of what reads a character's own height (compiler/backend-godot, TestGroundShift)
static var ground := 0.0


# The world of the character's players at the seed tick: its generated states, or with vm its compiled bytes run by
# the interpreter (vibugen_runtime/vm). Given the replay's inputs (read_inputs), each player gets its commands, as they
# stand at the seed tick (_replay_commands); without them, none.
# char_names is one character's name, or several separated by commas, one for each player number in order (the last
# for any player after). With history, each player's time in its state and its animation's clock come from its earlier
# E lines (derive_from_history); without, the time is 0 and the clock unknown.
static func world_from(ticks: Dictionary, char_names: String, seed_tick: int, vm: bool, inputs := {},
		history := false, stage_path := "") -> World:
	InputReader.method = 0 # the pin's SOCDResolution (oracle/config/config.ini), not the runtime's shipped 4
	var names := char_names.split(",")
	var datas := {}
	for char_name in names:
		datas[char_name] = _char_data(char_name, vm)
	var world := World.new()
	for e_line in ticks[seed_tick]["E"]:
		var data: CharData = datas[names[mini(int(e_line[4]) - 1, names.size() - 1)]]
		var e := seed_player(e_line, ticks[seed_tick]["W"], data)
		e.ground_y = Support.f32(ground / e.local_scale)
		e.set_pos_y(Support.f32(e.pos.y + e.ground_y), true)
		if not inputs.is_empty():
			e.commands = CommandList.new(InputBuffer.new())
			e.commands.add_rows(data.commands)
		world.add_player(e)
	for t in range(0, seed_tick + 1): # the ids given so far
		for e_line in ticks[t]["E"] if ticks.has(t) else []:
			world.last_id = maxi(world.last_id, int(e_line[3]))
	seed_inputs(world, ticks)
	world.choose_palettes()
	# the generator, from the seed tick's G line, which the headless observer writes at the tick's end
	if not ticks[seed_tick]["G"].is_empty():
		world.randseed = int(ticks[seed_tick]["G"][0][1])
	if history:
		for e in world.players:
			derive_from_history(e, ticks, seed_tick)
	# the match time from the T line's GameTime (the prematch time is 0), and the widths and heights the seed tick's
	# actionRun left, from each player's state type as the trace has it
	world.match_time = int(ticks[seed_tick]["T"][5])
	world.start_clock(seed_tick)
	for e in world.players:
		e.reset_size()
	seed_camera(world, ticks, seed_tick, stage_path)
	if not inputs.is_empty():
		for e in world.players:
			_replay_commands(e, ticks, inputs, seed_tick)
	return world


# A world at the round's start, for a run from tick 0: a new player for each player of the trace's tick 0, the
# characters named in player order, with what IKEMEN GO's Char.init and loading give it (its player number, team side
# by parity, local scale and minus 3); the stage; the generator from the trace's seed line, the replay's seed; the
# players' commands; each player's start life, the run's; then World.start_match, and the engine's frames before
# tick 0, which hold no key (probe 30), given to the commands with the facing the reset left.
static func world_at_start(trace_path: String, ticks: Dictionary, char_names: String, vm: bool, inputs := {},
		stage_path := "", start_life := [-1, -1],
		start_power := [-1, -1], modes := [0, 0]) -> World:
	InputReader.method = 0 # the pin's SOCDResolution (oracle/config/config.ini), not the runtime's shipped 4
	var names := char_names.split(",")
	var datas := {}
	for char_name in names:
		datas[char_name] = _char_data(char_name, vm)
	var world := World.new()
	if stage_path != "":
		world.stage = Stage.from_data(JSON.parse_string(FileAccess.get_file_as_string(stage_path)))
	for e_line in ticks[0]["E"]:
		if int(e_line[5]) != 0:
			continue
		var data: CharData = datas[names[mini(int(e_line[4]) - 1, names.size() - 1)]]
		var e := Entity.new()
		e.char_data = data
		e.state_owner = data
		e.constants = data.constants
		e.player_no = int(e_line[4]) - 1
		e.team_side = e.player_no % 2 + 1
		e.local_scale = Support.f32(320.0 / data.localcoord.x)
		e.minus = 3
		if not inputs.is_empty():
			e.commands = CommandList.new(InputBuffer.new())
			e.commands.add_rows(data.commands)
		e.ground_y = Support.f32(ground / e.local_scale)
		world.add_player(e)
	if ground != 0.0:
		for p in world.stage.player_starts:
			p[1] += ground / world.stage.localscl
	world.randseed = read_seed(trace_path)
	seed_inputs(world, ticks)
	world.start_life = start_life
	world.start_power = start_power
	world.team_mode = modes
	world.start_match()
	if not inputs.is_empty():
		for e in world.players:
			for f in int(ticks[0]["T"][2]):
				e.commands.input_update(0, e.facing < 0)
				e.step_commands()
	return world


# The run's settings, which the World takes as inputs: from the trace's first O line (the headless observer's) its
# round time, the wins and draws each side may reach, and the palette each player was asked for; a trace with no O
# line keeps the World's settings, the pin's, and the palettes oracle/run.sh asks for on every run, 1 and 2. Nothing
# right of the O line's bar is compared: the runtime writes these back from here.
static func seed_inputs(world: World, ticks: Dictionary) -> void:
	world.asked_palettes = [1, 2]
	var keys := ticks.keys()
	keys.sort()
	for t in keys:
		if ticks[t]["O"].is_empty():
			continue
		var o: PackedStringArray = ticks[t]["O"][0]
		var at := func(name: String) -> int: return o.find(name)
		world.max_round_time = int(o[at.call("maxtime") + 1])
		world.match_wins = [int(o[at.call("matchwins") + 1]), int(o[at.call("matchwins") + 2])]
		world.max_draws = [int(o[at.call("maxdraws") + 1]), int(o[at.call("maxdraws") + 2])]
		world.asked_palettes = [int(o[at.call("asked") + 1]), int(o[at.call("asked") + 2])]
		return


# Every common action of the release's, which the runs' traces come from, and how many ticks it lasts. All of them: an Explod that names one that
# is not here is made by IKEMEN GO and not by the runtime, as one that names none that exists
const RELEASE_COMMON := "0:14,1:14,2:14,3:17,10:20,11:18,12:18,40:12,60:10,61:10,62:17,70:15,71:15,72:15,100:30,101:31,102:31,120:27,130:22"


# A list's common actions, "<number>:<ticks>,...": each of one element, for the explods' numbers and lengths
static func common_set(list: String) -> AnimClock.AnimSet:
	var set := AnimClock.AnimSet.new()
	for item in list.split(","):
		var v := item.split(":")
		set.numbers.append(int(v[0]))
		set.first.append(set.times.size())
		set.times.append(int(v[1]))
		set.loop_starts.append(0)
		set.total_times.append(int(v[1]))
		set.loop_times.append(int(v[1]))
		set.pre_loop_times.append(0)
	set.first.append(set.times.size())
	return set


# The replay's seed, from the trace's "# seed" line.
static func read_seed(path: String) -> int:
	for l in FileAccess.get_file_as_string(path).split("\n", false):
		if l.begins_with("# seed "):
			return int(l.trim_prefix("# seed "))
		if not l.begins_with("#"):
			break
	Unported.reached("the trace's seed line")
	return 0


# The camera at the seed tick (oracle/probes/p45-camera.md, "What the camera carries"): the stage's numbers and
# Reset, then the position from the seed tick's T line, and from its K line (the headless observer's) the scale, the y
# target, the zoom-in delay, the snap and the previous tracking; then the players' x limits from it. A trace with no K
# line (one made before the observer wrote it) gives the scale 1, the y target the camera's y, no snap and the delay
# at its start, which hold only while the camera has not moved since the round's start (its edges 320 apart, as Init
# put them) and both players are on the ground: a seed otherwise stops.
static func seed_camera(world: World, ticks: Dictionary, seed_tick: int, stage_path: String) -> void:
	var stage = world.stage # the world's default stage, IKEMEN GO's newStage, when no stage is given
	if stage_path != "":
		stage = Stage.from_data(JSON.parse_string(FileAccess.get_file_as_string(stage_path)))
	world.stage = stage
	var cam = world.camera
	cam.take_stage(stage)
	cam.reset()
	cam.view = 0
	var t: PackedStringArray = ticks[seed_tick]["T"]
	var x := f32_of(t[6])
	var y := f32_of(t[7])
	if not ticks[seed_tick]["K"].is_empty():
		var k: PackedStringArray = ticks[seed_tick]["K"][0] # K scale s ywb y zidt z snap n prev l r h lo
		cam.update(Support.f32(f32_of(k[2]) / cam.base_scale()), x, y)
		cam.ywithoutbound = f32_of(k[4])
		cam.zoomindelaytime = f32_of(k[6])
		cam.snap_to_target = k[8] == "1"
		cam.prev_leftest = f32_of(k[10])
		cam.prev_rightest = f32_of(k[11])
		cam.prev_highest = f32_of(k[12])
		cam.prev_lowest = f32_of(k[13])
		world.x_limits()
		return
	for e in world.players:
		if e.pos.y != e.ground_y:
			Unported.reached("a seed with a player off the ground: the camera's y target is not known")
	var start := [] # the camera at the earliest tick the trace holds: the round's start, tick 0, in a stored slice
	for n in range(0, seed_tick + 1):
		if not ticks.has(n):
			continue
		var at := [f32_of(ticks[n]["T"][6]), f32_of(ticks[n]["T"][7])]
		if start.is_empty():
			start = at
		elif at != start:
			Unported.reached("a seed after the camera moved (tick %d): its scale is not in the trace" % n)
			break
	cam.ywithoutbound = y
	cam.zoomindelaytime = cam.zoomindelay
	cam.snap_to_target = false
	cam.update(1.0, x, y)
	world.x_limits()


static func _char_data(char_name: String, vm: bool) -> CharData:
	var consts = load("res://chars/%s/constants.gd" % char_name)
	var states: Dictionary
	if vm:
		states = CharVM.states_from("res://chars/%s/bytecode.json" % char_name)
	else:
		states = load("res://chars/%s/states/index.gd" % char_name).STATES
	var data := CharData.new(char_name, states, consts.VALUES, consts.LOCALCOORD)
	data.table = consts.TABLE
	data.mugen_version = consts.MUGEN_VERSION
	data.name_low = consts.NAME_LOW
	data.author_low = consts.AUTHOR_LOW
	data.palette_exists = consts.PALETTE_EXISTS
	data.left_out = consts.LEFT_OUT
	data.ikemen_version = consts.IKEMEN_VERSION
	var anims := "res://chars/%s/data/animations.tres" % char_name
	if ResourceLoader.exists(anims):
		data.anims = load(anims)
	var commands := "res://chars/%s/data/commands.tres" % char_name
	if ResourceLoader.exists(commands):
		data.commands = load(commands).commands
	return data


# A seeded player's time in its state and its animation's clock, from its E lines before the seed: the state entered
# on the first tick of the run of ticks whose E line shows its state number (the time then 1 at that tick's end, as
# actionRun counts it after the state runs); the action set on the first tick of the run that shows its number, or,
# when that does not agree with the trace, on the state's first tick (a Statedef that sets the action the entity is in
# restarts it, and no E line shows it). The clock is stepped once at each tick's end (Char.tick) and its element
# checked against each tick's E line; a start that agrees with none stops. A time that does not agree shows in what
# reads it.
static func derive_from_history(e: Entity, ticks: Dictionary, seed_tick: int) -> void:
	var first_state := seed_tick
	while first_state > 0 and int(_e_line(ticks[first_state - 1], e.id)[7]) == e.state_no:
		first_state -= 1
	e.state_time = seed_tick - first_state + 1
	if e.anim == null:
		return
	var first_anim := seed_tick
	while first_anim > 0 and int(_e_line(ticks[first_anim - 1], e.id)[14]) == e.anim_no:
		first_anim -= 1
	var starts := [first_anim]
	if first_state > first_anim:
		starts.append(first_state)
	var why := ""
	for start in starts:
		e.anim = AnimClock.new(e.char_data.anims, e.char_data.anims.index_of(e.anim_no))
		why = ""
		for t in range(start, seed_tick + 1):
			e.anim.action()
			var want := int(_e_line(ticks[t], e.id)[15])
			if elem(e) != want:
				why = "element %d on tick %d, the trace's %d" % [elem(e), t, want]
				break
		if why == "":
			return
	Unported.reached("the derived clock of player %d's action %d, from any start: %s" % [e.id, e.anim_no, why])


# A player's commands at the seed tick: IKEMEN GO resets them before the round's first frame (system.go 2525), and
# commandUpdate gives each frame's input to the input update and Step, with back and forward by the facing the frame
# starts with. The engine's frames before the trace's tick 0 (its T line's frame; probe 30) hold no key; from tick 0,
# each tick has the replay's. It stops where those ticks hold what it does not replay: a turn, a hit pause, or the
# round's end.
static func _replay_commands(e: Entity, ticks: Dictionary, inputs: Dictionary, seed_tick: int) -> void:
	var facing := f32_of(_e_line(ticks[0], e.id)[19])
	for f in int(ticks[0]["T"][2]):
		e.commands.input_update(0, facing < 0)
		e.step_commands()
	for t in range(0, seed_tick + 1):
		var line := _e_line(ticks[t], e.id)
		if t > 0 and f32_of(line[19]) != facing:
			Unported.reached("the replayed ticks: player %d turns on tick %d" % [e.id, t])
		if int(line[20]) > 0 or int(ticks[t]["T"][3]) > 2:
			Unported.reached("the replayed ticks: a hit pause or the round's end on tick %d" % t)
		e.commands.input_update(inputs[t][e.player_no], facing < 0)
		e.step_commands()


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


# The round's countdown and timer at the seed tick, from the trace's round states (the T line's fourth field), which
# hold no counter: round state 2 is the countdown at 0, and round state 1 with 2 on the next tick is it at 1, the fight
# call made in both; the timer has stepped once for each tick of round state 2 the trace holds up to the seed. Any other
# seed stops the run, as the countdown's value cannot be known from it.
static func seed_round(world: World, ticks: Dictionary, seed_tick: int) -> void:
	world.all_palfx.clear() # as the round began
	world.bg_palfx.clear()
	var rs := int(ticks[seed_tick]["T"][3])
	if rs == 2:
		world.intro = 0
	elif rs == 1 and ticks.has(seed_tick + 1) and int(ticks[seed_tick + 1]["T"][3]) == 2:
		world.intro = 1
	else:
		Unported.reached("the round's countdown at the seed tick %d: round state %d" % [seed_tick, rs])
	world.fight_display_phase = 1
	var stepped := 0
	for t in ticks:
		if t <= seed_tick and int(ticks[t]["T"][3]) == 2:
			stepped += 1
	world.cur_round_time = world.max_round_time - stepped


# The countdown standing for a round state, for a harness that sets the round from a trace on every tick and runs no
# tick of the world (cmd_trace): above ctrl.time + 1 for round state 0, 1 for 1, 0 for 2; the round's end is not
# ported, so a later state stops the run.
static func countdown_for(world: World, rs: int) -> void:
	match rs:
		0:
			world.intro = world.ctrl_time + 2
		1:
			world.intro = 1
		2:
			world.intro = 0
		_:
			Unported.reached("the round's end: round state %d" % rs)


# Runs the ticks after from up to last, the world stepping its own round from the countdown at from (seed_round), and
# writes each to out. Gives the stop line, "STOP <tick> <why>", where the world halts (World.check_halt: the runtime reached a branch it has not ported)
# or, with check_non_finite, a non-finite float is stored; "" when it ran them all.
static func run_traced(world: World, ticks: Dictionary, from: int, last: int, out: FileAccess,
		check_non_finite: bool, inputs := {}, names: PackedStringArray = PackedStringArray()) -> String:
	if from >= 0: # from -1, the world is at the round's start (world_at_start)
		seed_round(world, ticks, from)
	if world.check_halt():
		return "STOP %d %s" % [from, world.halt_reason]
	for t in range(from + 1, last + 1):
		for e in world.players:
			e.input_held = inputs[t][e.player_no] if inputs.has(t) else 0
		world.tick()
		if world.post_match: # the match ended in place of tick t
			return "STOP %d the match is over" % t
		var why := world.halt_reason
		if why == "" and check_non_finite:
			why = non_finite(world)
		if why != "":
			return "STOP %d %s" % [t, why]
		write_tick(out, t, world, ticks[t]["V"], names)
	return ""


# The benchmark's run (docs/benchmark.md), for harness/bench.gd and the export bench's main scene: the traced ticks
# from the seed to last, written to out_path (so the comparison checks the work the clock then times), then warm
# ticks, then timed ticks, all with the last traced tick's round state. Gives the line to print: "BENCH
# ticks=<timed ticks> usec=<their wall-clock microseconds> traced=<the md5 of what was written> warm=<the state's hash
# after the warm ticks> hash=<the end state's>", or "BENCH void: <why>" when the runtime stopped, stored a non-finite
# float or a player left its state.
static func bench(trace_path: String, char_name: String, seed_tick: int, last: int, out_path: String, warm: int,
		timed: int, stage_path: String, vm: bool) -> String:
	var ticks := read_trace(trace_path)
	var world := world_from(ticks, char_name, seed_tick, vm, {}, false, stage_path)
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
	world.max_round_time = 0 # the timer stopped: its end would send the players to a time over in the middle of a timing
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


# The trace's lines by tick: "T" its T line, "E", "W" and "V" lists of theirs, each split into fields. A round after the
# first starts its ticks at 0 again: they are numbered on from the last round's.
static func read_trace(path: String) -> Dictionary:
	var ticks := {}
	var cur := -1
	var base := 0
	for l in FileAccess.get_file_as_string(path).split("\n", false):
		if l.begins_with("#"):
			continue
		var f := l.strip_edges().split(" ")
		if f[0] == "T":
			if base + int(f[1]) <= cur:
				base = cur + 1
			cur = base + int(f[1])
			ticks[cur] = {"T": f, "E": [], "W": [], "V": [], "G": [], "K": [], "O": []}
		elif cur >= 0 and f[0] in ["E", "W", "V", "G", "K", "O"]:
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
	e.physics = known[2] if known.size() >= 5 else "U" # a common state's physics is not in the registry
	e.vel = Vector3(f32_of(f[12]), f32_of(f[13]), 0.0)
	e.anim_no = int(f[14])
	if data.anims != null and data.anims.index_of(e.anim_no) >= 0:
		e.anim = AnimClock.new(data.anims, data.anims.index_of(e.anim_no))
		e.anim.known = false # the trace holds the action, not its clock
	e.life_max = int(data.constants["data.life"])
	e.life = int(f[16])
	e.power = int(f[17])
	# after a tick's update: data.defence / 100 in float32 (Char.update), the multipliers being 1
	e.final_defense = Support.f32(Support.f32(float(data.constants["data.defence"])) / 100.0)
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
	e.inter_pos = e.pos
	return e


# The players by their number, then the helpers in the order they were made, which is IKEMEN GO's creationOrder and the trace's slots
static func everyone(world: World) -> Array[Entity]:
	var helpers := world.run_order.filter(func(e: Entity) -> bool: return e.helper_index != 0)
	helpers.sort_custom(func(a: Entity, b: Entity) -> bool: return a.id < b.id)
	var all: Array[Entity] = []
	all.assign(world.players + helpers)
	return all


static func non_finite(world: World) -> String:
	for e in world.run_order:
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


# The first two numbers of a place or a size
static func pair(v) -> String:
	return bits(v.x) + "," + bits(v.y)


# A transparency, its kind as IKEMEN GO numbers it
static func blend(trans: String, alpha: Vector2i) -> String:
	return "%d,%d,%d" % [KINDS.find(trans), alpha.x, alpha.y]


# The trace's element field: the tracer's animElemNo(0) is IKEMEN GO's Lua function, which asks for the character's
# animElemNo(-1) (script.go 8015-8018, "animations step before scripts run"), undefined written as 0 (probe 35)
static func elem(e: Entity) -> int:
	return e.anim_elem_no(-1) if e.anim_elem_no_defined(-1) else 0


# A palette effect as the observer's L and F lines name its parts: what was asked for, and what it comes to on this tick
static func palette_effect(p) -> String:
	var three := func(v: Vector3i) -> String: return "%d,%d,%d" % [v.x, v.y, v.z]
	return "enable=%s time=%d cycle=%d sintime=%d add=%s mul=%s sinadd=%s color=%s invertall=%s eadd=%s emul=%s ecolor=%s einvertall=%s" % [
		p.enable, p.time, p.sin_period, p.sin_time, three.call(p.add), three.call(p.mul), three.call(p.sinadd), bits(p.color), p.invertall,
		three.call(p.e_add), three.call(p.e_mul), bits(p.e_color), p.e_invertall]


# One tick of the runtime's trace: E, W and V lines for the comparison, the generator at the tick's end (G), each sound
# played in it (Z, emptying the world's list), each player's palette effect and the match's two (L and F), each explod (X, as
# the headless observer's, with its place, facing and element) and, of two or more, the owners in drawing order (DRAWN), each projectile
# (J, as the headless observer's, and P for the live ones, as the stock trace's), and, given names, each player's command states as
# the command overlay writes them (C: 1 or 0 for each name, in order).
static func write_tick(out: FileAccess, t: int, world: World, v_lines: Array,
		names: PackedStringArray = PackedStringArray()) -> void:
	out.store_line("T %d" % t)
	out.store_line("R t=%d rs=%d frame=%d" % [t, world.round_state(), world.frames])
	# the round's state, as the headless observer's O line has it, from the world's own fields (the settings after its
	# bar come from the trace and are not compared)
	var pal := [0, 0]
	for e in world.players:
		if e.player_no < 2:
			pal[e.player_no] = e.pal_no
	out.store_line("O t=%d intro=%d time=%d finish=%d winteam=%d wintype=%d,%d winpose=%d winwait=%d wins=%d,%d draws=%d effloss=%d,%d fade=%d pal=%d,%d" % [
		t, world.intro, world.cur_round_time, world.finish_type, world.win_team, world.win_type[0], world.win_type[1],
		world.winpose_time, world.winwait_time, world.wins[0], world.wins[1], world.draws, int(world.effective_loss[0]),
		int(world.effective_loss[1]), int(world.fade_out), pal[0], pal[1]])
	var c = world.camera
	out.store_line("K t=%d camx=%s camy=%s scale=%s ywb=%s zidt=%s snap=%d prevl=%s prevr=%s prevh=%s prevlo=%s" % [t,
		bits(c.pos[0]), bits(c.pos[1]), bits(c.scale), bits(c.ywithoutbound), bits(c.zoomindelaytime),
		int(c.snap_to_target), bits(c.prev_leftest), bits(c.prev_rightest), bits(c.prev_highest), bits(c.prev_lowest)])
	out.store_line("G t=%d seed=%d" % [t, world.randseed])
	for s in world.sound_events:
		match s.kind: # a hit that stopped the entity's flagged sounds has no Z line: the observer writes none
			SoundEvent.PLAY:
				out.store_line("Z t=%d snd id=%d ffx=%s group=%d number=%d channel=%d freqmul=%s vol=%d low=%d loop=%d pan=%s abs=%d" % [t,
					s.id, s.ffx, s.group, s.number, s.channel, bits(s.freqmul), s.volume, int(s.low_priority), -int(s.loop), bits(s.pan),
					int(s.abs_pan)])
			SoundEvent.STOP:
				out.store_line("Z t=%d stop id=%d channel=%d" % [t, s.id, s.channel])
			SoundEvent.PAN:
				out.store_line("Z t=%d pan id=%d channel=%d pan=%s abs=%d" % [t, s.id, s.channel, bits(s.pan), int(s.abs_pan)])
	world.sound_events.clear()
	var all := everyone(world)
	for e in all:
		out.store_line("L t=%d id=%d %s" % [t, e.id, palette_effect(e.palfx)])
		if e.angle_draw or e.angle != 0.0 or e.angle_draw_scale != Vector2.ONE or e.trans != "default":
			out.store_line("D t=%d id=%d angle=%d,%s scale=%s trans=%s" % [t, e.id, int(e.angle_draw), bits(e.angle), pair(e.angle_draw_scale),
				blend(e.trans, e.alpha)])
	if world.env_color.time != 0:
		var over = world.env_color
		out.store_line("N t=%d color=%d,%d,%d time=%d under=%d" % [t, over.value.x, over.value.y, over.value.z, over.time, int(over.under)])
	for name in ["all", "bg"]:
		out.store_line("F t=%d of=%s %s" % [t, name, palette_effect(world.all_palfx if name == "all" else world.bg_palfx)])
	for e in world.players:
		for x in e.explods:
			out.store_line("X t=%d slot=%d id=%d owner=%d anim=%d x=%s y=%s facing=%s elem=%d" % [t, e.player_no, x.id, x.owner_id,
				x.anim_no, bits(x.inter_pos.x), bits(x.inter_pos.y), bits(x.true_facing()), x.cur_frame - x.anim.base + 1])
			out.store_line(("Q t=%d of=%d,%d,%d at=%s rel=%s off=%s vel=%s acc=%s face=%s,%s,%s scale=%s trans=%s post=%d space=%d bind=%d,%d time=%d " +
				"rem=%d super=%d pause=%d pri=%d layer=%d top=%d under=%d hit=%d hold=%d shadow=%d,%d,%d") % [t, e.player_no, x.id, x.owner_id,
				pair(x.inter_pos), pair(x.relative), pair(x.offset), pair(x.velocity), pair(x.accel), bits(x.facing), bits(x.relative_facing),
				bits(x.vfacing), pair(x.scale), blend(x.trans, x.alpha), POSTYPES.find(x.postype), ["", "stage", "screen"].find(x.space),
				x.bind_id, x.bind_time, x.time, x.remove_time, x.super_move_time, x.pause_move_time, x.sprpriority, x.layer, int(x.ontop),
				int(x.under), int(x.remove_on_get_hit), int(not x.ignore_hit_pause), x.shadow.x, x.shadow.y, x.shadow.z])
	for e in world.players:
		var index := 0
		for p in world.projectiles:
			if p.player_no != e.player_no:
				continue
			out.store_line("J t=%d slot=%d id=%d owner=%d status=%s hitpause=%d x=%s y=%s" % [t, p.player_no, p.id, p.owner.id,
				["active", "hit", "cancel", "removing"][p.status], p.hit_pause, bits(p.pos.x), bits(p.pos.y)])
			if p.active():
				out.store_line("P t=%d owner=%d index=%d id=%d vx=%s vy=%s anim=%d" % [t, p.owner.id, index, p.id, bits(p.velocity.x),
					bits(p.velocity.y), p.anim_no])
				index += 1
	var order := PackedStringArray()
	for x in world.explod_draw_order():
		order.append(str(x.owner_id))
	if order.size() > 1:
		out.store_line("DRAWN t=%d back_to_front=%s" % [t, ",".join(order)])
	if not names.is_empty():
		for e in world.players:
			var b := ""
			for n in names:
				b += "1" if e.command(n) else "0"
			out.store_line("C t=%d player=%d bits=%s" % [t, e.player_no + 1, b])
	for slot in all.size():
		var e := all[slot]
		out.store_line("E t=%d slot=%d id=%d state=%d statetype=%s movetype=%s vx=%s vy=%s anim=%d elem=%d life=%d power=%d ctrl=%d facing=%s hitpause=%d pausetime=%d shake=%d targets=%d" % [
			t, slot, e.id, e.state_no, e.state_type, e.move_type, bits(e.vel.x), bits(e.vel.y), e.anim_no, elem(e),
			e.life, e.get_power(), int(e.ctrl), bits(e.facing), e.hit_pause_time, e.pause_time_left(), e.ghv.hitshaketime,
			e.num_target(-1)])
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
		out.store_line("S t=%d slot=%d sprpriority=%d" % [t, slot, e.spr_priority])
	var in_front := PackedStringArray() # the players' own pictures, from the back to the front
	for item in DrawOrder.of(world):
		if item.explod == null and item.projectile == null and item.image == null and item.entity.helper_index == 0:
			in_front.append(str(item.entity.player_no + 1))
	out.store_line("FRONT t=%d back_to_front=%s" % [t, ",".join(in_front)])
	for v in v_lines:
		if int(v[2]) >= all.size():
			continue # one the trace has and the runtime has not: its E line is missing
		var e := all[int(v[2])]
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
