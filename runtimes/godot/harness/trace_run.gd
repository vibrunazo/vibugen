# Runs a compiled character's players from a seed taken out of an oracle trace, tick by tick, and writes what the
# runtime computes as a trace of its own, every float as its 32-bit pattern. Written for vibugen. The comparison reads
# it beside the oracle's (compiler/backend-godot, TestOpsTrace).
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/trace_run.gd --project <project> \
#     --config runtimes/godot/godot_kit.toml --no-import --strict \
#     -- <oracle trace> <character> <seed tick> <last tick> <out> [vm] [nonfinite] [inputs=<file>]
#
# With vm, the character's states are IKEMEN GO's compiled form (chars/<character>/bytecode.json), run by the
# interpreter (vibugen_runtime/vm), not its generated states. With nonfinite, a non-finite float stored is not a stop
# (probe 28 compares what each form stores). With inputs, the players hold the replay's keys (TraceLib.read_inputs)
# and have their commands.
#
# The seed is each player's E and W lines at the seed tick: state, state type and move type, position, velocity,
# life, power, control, facing, hit pause, animation and the variables. The round state of each tick is the oracle's
# (the round's own steps are not ported). The run stops, writing STOP and why, where the runtime reaches a branch it
# has not ported, or where a non-finite float is stored to a variable, a velocity or a position.
extends SceneTree

const TraceLib = preload("res://harness/trace_lib.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	var ticks := TraceLib.read_trace(args[0])
	var seed_tick := int(args[2])
	var options := args.slice(5)
	var inputs := {}
	for o in options:
		if o.begins_with("inputs="):
			inputs = TraceLib.read_inputs(o.trim_prefix("inputs="))
	var world := TraceLib.world_from(ticks, args[1], seed_tick, "vm" in options, inputs)
	var stop := Unported.reason
	var out := FileAccess.open(args[4], FileAccess.WRITE)
	if stop != "":
		stop = "STOP %d %s" % [seed_tick, stop]
	else:
		stop = TraceLib.run_traced(world, ticks, seed_tick, int(args[3]), out, not ("nonfinite" in options), inputs)
	if stop != "":
		out.store_line(stop)
	out.close()
	world.free()
	quit(1 if stop != "" else 0)
