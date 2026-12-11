# The command matcher's side of runner.gd, written for vibugen: builds the runtime's commands from a case the oracle
# wrote (oracle/cmd_cases.go), runs its input stream tick by tick, and writes the matcher's state after every tick as
# the oracle writes IKEMEN GO's (cmdState), as a digest, or whole when VG_CMD_FULL is set. Harness code, not part of
# the runtime: the order of a tick (the input update, then BufReset on a tick with no input, else Step) is
# CharList.commandUpdate's (char.go 13277-13312), which is not ported yet, and mirrors the oracle's cmdTick.
extends RefCounted

const CommandKey := preload("res://vibugen_runtime/input/command_key.gd")
const InputReader := preload("res://vibugen_runtime/input/input_reader.gd")
const InputBuffer := preload("res://vibugen_runtime/input/input_buffer.gd")
const Command := preload("res://vibugen_runtime/input/command.gd")
const CommandList := preload("res://vibugen_runtime/input/command_list.gd")
const Unported := preload("res://vibugen_runtime/core/unported.gd")

const FLIP := 1 << 14
const RESET := 1 << 15

var full := OS.get_environment("VG_CMD_FULL") != ""


static func _command(j: Dictionary) -> Command:
	var steps: Array[Command.Step] = []
	for sj: Dictionary in j["steps"]:
		var s := Command.Step.new()
		s.greater = sj.get("greater", false)
		s.or_logic = sj.get("or", false)
		for kj: Array in sj["keys"]:
			s.keys.append(CommandKey.new(int(kj[0]), kj[1] != 0, kj[2] != 0, kj[3] != 0, int(kj[4])))
		steps.append(s)
	var order := PackedInt32Array()
	for i in j["order"]:
		order.append(int(i))
	return Command.new(j["name"], steps, order, int(j["time"]), int(j["steptime"]), int(j["buftime"]))


static func _bit(v: bool) -> String:
	return "1" if v else "0"


func run_case(k: Dictionary) -> String:
	InputReader.method = int(k["socd"])
	var cl := CommandList.new(InputBuffer.new())
	for j: Dictionary in k["cmds"]:
		cl.add(_command(j))
	var names := PackedStringArray()
	names.resize(cl.commands.size())
	for n: String in cl.names:
		names[cl.names[n]] = n
	Unported.reason = ""
	var lines := PackedStringArray()
	for t in k["ticks"]:
		var held := int(t)
		cl.input_update(held & 0x3fff, held & FLIP != 0)
		if held & RESET != 0:
			cl.buf_reset()
		else:
			cl.step()
		if Unported.reason != "":
			return "stop"
		lines.append(_state(cl, names))
	var text := "\n".join(lines)
	if full:
		return text.replace("\n", ";")
	return text.md5_text()


func _state(cl: CommandList, names: PackedStringArray) -> String:
	var ib := cl.buffer
	var p := PackedStringArray([str(ib.u_buf), str(ib.d_buf), str(ib.b_buf), str(ib.f_buf), str(ib.n_buf)])
	for v in ib.button_buf:
		p.append(str(v))
	var out := " ".join(p) + "/"
	p = PackedStringArray([str(ib.u_prev), str(ib.d_prev), str(ib.b_prev), str(ib.f_prev), str(ib.n_prev)])
	for v in ib.button_prev:
		p.append(str(v))
	out += " ".join(p) + "/"
	for v in ib.reader.socd_first:
		out += _bit(v)
	for v in ib.reader.socd_allow:
		out += _bit(v)
	for group in cl.commands:
		for c: Command in group:
			out += "/%d %d " % [c.cur_time, c.cur_buf_time]
			for v in c.completed:
				out += _bit(v)
			for v in c.step_timers:
				out += " %d" % v
	out += "/"
	for n in names:
		out += _bit(cl.get_state(n))
	return out
