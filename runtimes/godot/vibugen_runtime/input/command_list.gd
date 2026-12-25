# A character's commands and its input buffer: IKEMEN GO's CommandList (input.go 2605-2630, 2873-2967: Add, Step,
# ClearName, BufReset, At and GetState) and the end of CommandList.InputUpdate for a character (2801-2825), ported for
# vibugen under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
#
# Not ported: the rest of InputUpdate, where the input comes from (the AI, a replay, the network, a local pad) and
# AssertInput and ShiftInput, IKEMEN GO's only; Step's AI argument (command.gd says why).
extends RefCounted

const Command := preload("res://vibugen_runtime/input/command.gd")
const CommandKey := preload("res://vibugen_runtime/input/command_key.gd")
const InputBuffer := preload("res://vibugen_runtime/input/input_buffer.gd")

# A tick's input as input_update takes it: up, down, left and right as held on the pad, then the ten buttons.
const HELD_U := 1
const HELD_D := 2
const HELD_L := 4
const HELD_R := 8
const HELD_BUTTONS_SHIFT := 4 # a is bit 4, m bit 13

var buffer: InputBuffer
var names := {} # a command's name to its index in commands
var commands: Array[Array] = [] # each name's commands, in the order they were added


func _init(p_buffer: InputBuffer) -> void:
	buffer = p_buffer


# InputUpdate's end: back and forward from left and right by the facing flag, SOCD resolution, then the buffer.
func input_update(held: int, fb_flip: bool) -> void:
	var left := held & HELD_L != 0
	var right := held & HELD_R != 0
	var b := right if fb_flip else left
	var f := left if fb_flip else right
	var v := buffer.reader.socd_resolution(held & HELD_U != 0, held & HELD_D != 0, b, f)
	buffer.update_input_time(v[0], v[1], v[2], v[3], (held >> HELD_BUTTONS_SHIFT) & 0x3ff)


# Adds a character's commands from its command data (chars/<name>/data/commands.tres, which the backend writes), in order:
# each row [name, time, steptime, buffer.time, the order Step reads its steps in, its steps], each step [">", "|", its
# keys], and each key [key, "/", "~", "$", charge].
func add_rows(rows: Array) -> void:
	for row: Array in rows:
		add(command_of(row))


static func command_of(row: Array) -> Command:
	var steps: Array[Command.Step] = []
	for sr: Array in row[5]:
		var s := Command.Step.new()
		s.greater = sr[0]
		s.or_logic = sr[1]
		for kr: Array in sr[2]:
			s.keys.append(CommandKey.new(int(kr[0]), kr[1], kr[2], kr[3], int(kr[4])))
		steps.append(s)
	var order := PackedInt32Array()
	for i in row[4]:
		order.append(int(i))
	return Command.new(row[0], steps, order, int(row[1]), int(row[2]), int(row[3]))


func add(c: Command) -> void:
	for s in c.steps:
		for k in s.keys:
			k.place = buffer.place_of(k)
	var i: int = names.get(c.name, -1)
	if i < 0 or i >= commands.size():
		i = commands.size()
		commands.append([])
	commands[i].append(c)
	names[c.name] = i


# Step: one tick of every command; a command that completes clears the others of its name, so that pressing a
# button for each of them does not complete the same move again.
func step(hold := false, extratime := 0) -> void:
	var completed := {}
	for group in commands:
		for c: Command in group:
			c.step(buffer, hold, extratime)
			if c.complete_frame:
				c.clear(false)
				completed[c.name] = true
				c.complete_frame = false
	for n: String in completed:
		clear_name(n)


# ClearName: the commands of a name not completed this tick lose their progress and keep their buffer time.
func clear_name(n: String) -> void:
	if not names.has(n):
		return
	for c: Command in commands[names[n]]:
		if not c.complete_frame and c.name == n:
			c.clear(false)


func buf_reset() -> void:
	buffer.reset()
	for group in commands:
		for c: Command in group:
			c.clear(true)


# At, as the command trigger reads it (Char.command, char.go 5343-5376, its loop over At): whether a command of the
# name at index i is buffered.
func at(i: int) -> bool:
	if i < 0 or i >= commands.size():
		return false
	for c: Command in commands[i]:
		if c.cur_buf_time > 0:
			return true
	return false


func get_state(n: String) -> bool:
	return at(names.get(n, -1))
