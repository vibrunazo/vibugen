# Runs a character's commands, and nothing else of it, through the runtime's commandUpdate (World.command_update) on a
# probe's replay, for a probe whose states the runtime cannot run yet (probe 15's ord, which acts in its intro). Each
# tick the players hold the replay's keys and the facing, state, control and hit pause the oracle's trace gives them as
# the tick starts (the previous tick's E line), and the run writes each named command's state: "C t=<tick>
# id=<entity id> <name>=<0 or 1> ...". The players' commands start from the round's reset, with the engine's frames
# before tick 0 as updates with no key (TraceLib._replay_commands). Written for vibugen.
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/cmd_trace.gd --project <project> \
#     --config runtimes/godot/godot_kit.toml --no-import --strict -- <oracle trace> <character> <keys> <out> <name>...
extends SceneTree

const TraceLib = preload("res://harness/trace_lib.gd")
const World = preload("res://vibugen_runtime/core/world.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const InputBuffer = preload("res://vibugen_runtime/input/input_buffer.gd")
const InputReader = preload("res://vibugen_runtime/input/input_reader.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")


func _initialize() -> void:
	InputReader.method = 0 # the pin's SOCDResolution (oracle/config/config.ini), not the runtime's shipped 4
	var args := OS.get_cmdline_user_args()
	var ticks := TraceLib.read_trace(args[0])
	var inputs := TraceLib.read_inputs(args[2])
	var names := args.slice(4)
	var consts = load("res://chars/%s/constants.gd" % args[1])
	var data := CharData.new(args[1], {}, consts.VALUES, consts.LOCALCOORD)
	data.table = consts.TABLE
	data.commands = load("res://chars/%s/data/commands.tres" % args[1]).commands
	var order: Array = ticks.keys()
	order.sort()
	var world := World.new()
	for f in ticks[order[0]]["E"]:
		if int(f[5]) == 0: # a player, not a helper
			var e := TraceLib.seed_player(f, ticks[order[0]]["W"], data)
			e.commands = CommandList.new(InputBuffer.new())
			e.commands.add_rows(data.commands)
			for k in int(ticks[order[0]]["T"][2]):
				e.commands.input_update(0, e.facing < 0)
				e.commands.step()
			world.add_player(e)
	var out := FileAccess.open(args[3], FileAccess.WRITE)
	for t in order:
		world.round_state = int(ticks[t]["T"][3])
		var start: Dictionary = ticks[t - 1] if ticks.has(t - 1) else ticks[t]
		for e in world.players:
			var f := TraceLib._e_line(start, e.id)
			e.state_no = int(f[7])
			e.ctrl = f[18] == "1"
			e.facing = TraceLib.f32_of(f[19])
			e.hit_pause_time = int(f[20])
			e.input_held = inputs[t][e.player_no]
		world.command_update()
		if Unported.reason != "":
			out.store_line("STOP %d %s" % [t, Unported.reason])
			break
		for slot in world.players.size():
			var line := "C t=%d id=%d" % [t, world.players[slot].id]
			for n in names:
				line += " %s=%d" % [n, int(world.players[slot].commands.get_state(n))]
			out.store_line(line)
	out.close()
	world.free()
	quit(1 if Unported.reason != "" else 0)
