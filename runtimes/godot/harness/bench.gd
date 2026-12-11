# The benchmark of plan 7.2 (docs/benchmark.md), written for vibugen. A character's players from a seed in an oracle
# trace run to the trace's last tick, written as trace_run.gd writes them, so the comparison checks the work the
# clock then times. Then warm ticks and timed ticks follow, with the last traced tick's round state, and the run
# prints one line: BENCH ticks=<timed ticks> usec=<their wall-clock microseconds> warm=<the state's hash after the
# warm ticks> hash=<the end state's>. The forms that run the same controllers must reach the same state after the warm
# ticks, and a form the same end state in every build. A stop, a non-finite store or a player leaving its state voids
# the timing (exit 1).
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/bench.gd --project <project> \
#     --config runtimes/godot/godot_kit.toml --no-import --strict --fps 0 \
#     -- <oracle trace> <character> <seed tick> <last tick> <out> <warm ticks> <timed ticks> [vm]
extends SceneTree

const TraceLib = preload("res://harness/trace_lib.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	var ticks := TraceLib.read_trace(args[0])
	var seed_tick := int(args[2])
	var warm := int(args[5])
	var timed := int(args[6])
	var world := TraceLib.world_from(ticks, args[1], seed_tick, "vm" in args.slice(7))
	var out := FileAccess.open(args[4], FileAccess.WRITE)
	var stop := TraceLib.run_traced(world, ticks, seed_tick, int(args[3]), out, true)
	if stop != "":
		out.store_line(stop)
	out.close()
	if stop != "":
		print("BENCH void: ", stop)
		world.free()
		quit(1)
		return
	var states := []
	for e in world.players:
		states.append(e.state_no)
	for i in warm:
		world.tick()
	var after_warm := _end_state(world).md5_text()
	var t0 := Time.get_ticks_usec()
	for i in timed:
		world.tick()
	var usec := Time.get_ticks_usec() - t0
	var why := Unported.reason
	if why == "":
		why = TraceLib.non_finite(world)
	for i in world.players.size():
		if why == "" and world.players[i].state_no != states[i]:
			why = "player %d left state %d for %d" % [i, states[i], world.players[i].state_no]
	if why != "":
		print("BENCH void: ", why)
		world.free()
		quit(1)
		return
	print("BENCH ticks=%d usec=%d warm=%s hash=%s" % [timed, usec, after_warm, _end_state(world).md5_text()])
	world.free()
	quit(0)


# Each player's state, position, velocity and variables, every float as its bits.
func _end_state(world) -> String:
	var parts := []
	for e in world.players:
		parts.append("%d %s %s %s %s" % [e.state_no, TraceLib.bits(e.pos.x), TraceLib.bits(e.pos.y),
			TraceLib.bits(e.vel.x), TraceLib.bits(e.vel.y)])
		for m in [e.vars, e.fvars, e.sysvars, e.sysfvars]:
			var keys: Array = m.keys()
			keys.sort()
			for k in keys:
				parts.append("%d=%s" % [k, TraceLib.bits(m[k]) if m[k] is float else str(m[k])])
	return " ".join(parts)
