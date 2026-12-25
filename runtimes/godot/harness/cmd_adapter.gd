# The command matcher's side of runner.gd, written for vibugen: builds the runtime's commands from a case the oracle
# wrote (oracle/cmd_cases.go), in the rows the backend writes (CommandList.add_rows), runs its input stream tick by
# tick, and writes the matcher's state after every tick as the oracle writes IKEMEN GO's (cmdState), as a digest, or
# whole when VG_CMD_FULL is set. Harness code, not part of the runtime: the order of a tick (the input update, then
# BufReset on a tick with no input, else Step) mirrors the oracle's cmdTick, from CharList.commandUpdate (char.go
# 13277-13312). A case with "other" has a second list on the same buffer, as an entity keeps one for each player's
# commands (Entity.step_commands).
extends RefCounted

const InputReader := preload("res://vibugen_runtime/input/input_reader.gd")
const InputBuffer := preload("res://vibugen_runtime/input/input_buffer.gd")
const Command := preload("res://vibugen_runtime/input/command.gd")
const CommandList := preload("res://vibugen_runtime/input/command_list.gd")
const Unported := preload("res://vibugen_runtime/core/unported.gd")

const FLIP := 1 << 14
const RESET := 1 << 15
const HIT_PAUSE := 1 << 16
const PAUSE := 1 << 17
const EXTRA := 1 << 18

var full := OS.get_environment("VG_CMD_FULL") != ""


static func _bit(v: bool) -> String:
	return "1" if v else "0"


func run_case(k: Dictionary) -> String:
	InputReader.method = int(k["socd"])
	var lists: Array[CommandList] = []
	var names: Array[PackedStringArray] = []
	for rows: Array in ([k["cmds"], k["other"]] if k.has("other") else [k["cmds"]]):
		var cl := CommandList.new(lists[0].buffer if lists else InputBuffer.new())
		cl.add_rows(rows)
		var ns := PackedStringArray()
		ns.resize(cl.commands.size())
		for n: String in cl.names:
			ns[cl.names[n]] = n
		lists.append(cl)
		names.append(ns)
	Unported.reason = ""
	var lines := PackedStringArray()
	for t in k["ticks"]:
		var held := int(t)
		lists[0].input_update(held & 0x3fff, held & FLIP != 0)
		for cl in lists:
			if held & RESET != 0:
				cl.buf_reset()
			else:
				var hold := held & (HIT_PAUSE | PAUSE) != 0
				cl.step(hold, int(hold) + int(held & EXTRA != 0))
		if Unported.reason != "":
			return "stop"
		var parts := PackedStringArray()
		for i in lists.size():
			parts.append(_state(lists[i], names[i]))
		lines.append("//".join(parts))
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
