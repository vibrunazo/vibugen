# Runs a compiled character's players from a seed taken out of an oracle trace, tick by tick, and writes what the
# runtime computes as a trace of its own, every float as its 32-bit pattern. Written for vibugen. The comparison reads
# it beside the oracle's (compiler/backend-godot, TestOpsTrace).
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/trace_run.gd --project <project> \
#     --config runtimes/godot/godot_kit.toml --no-import --strict \
#     -- <oracle trace> <character>[,<character>...] <seed tick> <last tick> <out> [vm] [nonfinite] [inputs=<file>]
#     [history] [names=<file>] [stage=<stage data>]
#
# With vm, the character's states are IKEMEN GO's compiled form (chars/<character>/bytecode.json), run by the
# interpreter (vibugen_runtime/vm), not its generated states. With nonfinite, a non-finite float stored is not a stop
# (probe 28 compares what each form stores). With inputs, the players hold the replay's keys (TraceLib.read_inputs)
# and have their commands. With several characters, one for each player number in order. With history, each player's
# time in its state and its animation's clock come from its earlier E lines (TraceLib.derive_from_history). With names,
# each tick also writes each player's state of each command named in the file (one a line), as C lines. With stage,
# the camera and the screen bounds take that stage's numbers, as compiler/stage writes them from its .def; without,
# IKEMEN GO's default stage's.
#
# A seed tick of -1 runs from the round's start (TraceLib.world_at_start), every tick from 0 compared. Otherwise the
# seed is each player's E and W lines at the seed tick: state, state type and move type, position, velocity,
# life, power, control, facing, hit pause, animation and the variables. The round's countdown is seeded from the
# trace's round states (TraceLib.seed_round), and the world steps it from there. The run stops, writing STOP and why, where the runtime reaches a branch it
# has not ported, or where a non-finite float is stored to a variable, a velocity or a position.
extends SceneTree

const TraceLib = preload("res://harness/trace_lib.gd")


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	var ticks := TraceLib.read_trace(args[0])
	var seed_tick := int(args[2])
	var options := args.slice(5)
	var inputs := {}
	var names := PackedStringArray()
	var stage_path := ""
	for o in options:
		if o.begins_with("inputs="):
			inputs = TraceLib.read_inputs(o.trim_prefix("inputs="))
		elif o.begins_with("stage="):
			stage_path = o.trim_prefix("stage=")
		elif o.begins_with("names="):
			for l in FileAccess.get_file_as_string(o.trim_prefix("names=")).split("\n", false):
				if not l.begins_with("#") and l.strip_edges() != "":
					names.append(l.strip_edges())
	var world
	if seed_tick < 0: # from the round's start
		world = TraceLib.world_at_start(args[0], ticks, args[1], "vm" in options, inputs, stage_path)
	else:
		world = TraceLib.world_from(ticks, args[1], seed_tick, "vm" in options, inputs, "history" in options,
				stage_path)
	var stop := ""
	var out := FileAccess.open(args[4], FileAccess.WRITE)
	if world.check_halt(): # a stop while the world was set up: the command replay's
		stop = "STOP %d %s" % [seed_tick, world.halt_reason]
	else:
		stop = TraceLib.run_traced(world, ticks, seed_tick, int(args[3]), out, not ("nonfinite" in options), inputs, names)
	if stop != "":
		out.store_line(stop)
	out.close()
	world.free()
	quit(1 if stop != "" else 0)
