# One command, as the backend compiles it, and its progress through its steps: IKEMEN GO's Command and CommandStep
# (input.go 1939-1943, 2010-2024) with Command.Clear, Command.Step and Command.GreaterCheckFail (2420-2601, 1790-1861),
# ported for vibugen under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
#
# Not ported: what the scope refuses never reaches it ("|" stops; the settings buffer.hitpause, buffer.pauseend and
# buffer.shared are always IKEMEN GO's default, on), and the caller's part of Step: the AI's ways (its ai and isHelper
# arguments) and buffering through a hitpause or a pause (hpbuf, pausebuf, extratime), which come with the steps that
# port those (docs/port-map.md). IKEMEN GO's cursteptime is set and never read, and is not kept.
extends RefCounted

const CommandKey := preload("res://vibugen_runtime/input/command_key.gd")
const InputBuffer := preload("res://vibugen_runtime/input/input_buffer.gd")
const Unported := preload("res://vibugen_runtime/core/unported.gd")

# The keys GreaterCheckFail reads, in its order: U and D, then B, F and the diagonals, then the buttons.
const _GREATER_KEYS: Array[int] = [CommandKey.U, CommandKey.D, CommandKey.B, CommandKey.F, CommandKey.UF,
	CommandKey.UB, CommandKey.DF, CommandKey.DB, CommandKey.BUTTON_A, CommandKey.BUTTON_B, CommandKey.BUTTON_C,
	CommandKey.BUTTON_X, CommandKey.BUTTON_Y, CommandKey.BUTTON_Z, CommandKey.BUTTON_S, CommandKey.BUTTON_D,
	CommandKey.BUTTON_W, CommandKey.BUTTON_M]


class Step:
	var keys: Array[CommandKey] = []
	var greater := false # ">": no other key pressed or released since the step before
	var or_logic := false # "|", IKEMEN GO's only


var name := ""
var steps: Array[Step] = []
var loop_order := PackedInt32Array() # the order Step reads the steps in, as IKEMEN GO's compiler made it
var max_time := 1 # time: the ticks the whole command may take
var max_step_time := 1 # IKEMEN GO's steptime: the ticks a completed step counts; time, for a MUGEN character
var max_buf_time := 1 # buffer.time: the ticks the command reads true once complete
var cur_time := 0
var cur_buf_time := 0
var complete_frame := false
var completed: Array[bool] = []
var step_timers := PackedInt32Array()


func _init(p_name: String, p_steps: Array[Step], p_loop_order: PackedInt32Array, p_max_time: int,
		p_max_step_time: int, p_max_buf_time: int) -> void:
	name = p_name
	steps = p_steps
	loop_order = p_loop_order
	max_time = p_max_time
	max_step_time = p_max_step_time
	max_buf_time = p_max_buf_time
	completed.resize(steps.size())
	completed.fill(false)
	step_timers.resize(steps.size())


func clear(buf_reset: bool) -> void:
	cur_time = 0
	if buf_reset:
		cur_buf_time = 0
	completed.fill(false)
	step_timers.fill(0)


# Step: one tick of the command against the buffer. hpbuf: a hitpause holds the buffer time (input.pauseonhitpause);
# extratime, the ticks it adds to the buffer time of a command completed (1 in a hitpause, 2 for a character older
# than MUGEN 1.0). buffer.hitpause, IKEMEN GO's own (true by default), is not read: always true. A pause's buffering
# (pausebuf) is not ported: a pause stops the run first
func step(ibuf: InputBuffer, hpbuf := false, extratime := 0) -> void:
	if cur_buf_time > 0 and not hpbuf:
		cur_buf_time -= 1
	if steps.is_empty():
		return
	# count each completed step's time; a step completed longer than steptime ago is undone
	var any_done := false
	for i in steps.size():
		if completed[i]:
			step_timers[i] += 1
			if max_step_time > 0 and step_timers[i] > max_step_time:
				completed[i] = false
				step_timers[i] = 0
				continue
			any_done = true
	if any_done:
		cur_time += 1
	elif cur_time > 0:
		clear(false)
	for i in loop_order:
		if i > 0 and not completed[i - 1]:
			continue
		var s := steps[i]
		if s.or_logic:
			Unported.written("command.or", "'|' in a command (IKEMEN GO's only)")
			return
		# every key of the step: a key held reads above 0, any other reads 1 on its tick, and a charge must be long
		# enough
		var input_matched := true
		for k in s.keys:
			var t := ibuf.state(k.key, k.tilde, k.dollar)
			var key_ok := t > 0 if k.slash else t == 1
			if key_ok and k.charge_time > 1 and ibuf.state_charge(k.key, k.tilde, k.dollar) < k.charge_time:
				key_ok = false
			if not key_ok:
				input_matched = false
				break
		if s.greater and i > 0 and steps.size() >= 2 and completed[i - 1] and not completed[i]:
			if greater_check_fail(i, ibuf):
				input_matched = false
				completed[i - 1] = false
				step_timers[i - 1] = 0
		if input_matched:
			completed[i] = true
			step_timers[i] = 0
			if i > 0:
				completed[i - 1] = false
				step_timers[i - 1] = 0
			if i == 0:
				cur_time = 0
	complete_frame = completed.size() > 0 and completed[completed.size() - 1]
	if not complete_frame and cur_time < max_time:
		return
	clear(false)
	if complete_frame:
		cur_buf_time = maxi(cur_buf_time, max_buf_time + extratime)


# GreaterCheckFail: whether a key the step does not name was pressed or released this tick.
func greater_check_fail(i: int, ibuf: InputBuffer) -> bool:
	var keys := steps[i].keys
	for sk in keys:
		if CommandKey.is_ikemen_only(sk.key):
			Unported.written("command.key", "command key %d (IKEMEN GO's only)" % sk.key)
			return false
	for k in _GREATER_KEYS:
		if _check_key(keys, k, ibuf):
			return true
	return false


# GreaterCheckFail's checkKey: a press of the key the step has no press of, or else a release it has no release of.
static func _check_key(keys: Array[CommandKey], k: int, ibuf: InputBuffer) -> bool:
	if ibuf.state(k, false, false) == 1:
		for sk in keys:
			if sk.key == k and not sk.tilde:
				return false
		return true
	if ibuf.state(k, true, false) == 1:
		for sk in keys:
			if sk.key == k and sk.tilde:
				return false
		return true
	return false
