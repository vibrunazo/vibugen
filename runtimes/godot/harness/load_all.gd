# Loads every script of vibugen_runtime and uses the types its scripts name in each other, in a project the editor
# has never scanned (harness/unscanned.sh copies it there). Written for vibugen. Exits with 1 when a script does not
# load or a typed use fails.
extends SceneTree

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const World = preload("res://vibugen_runtime/core/world.gd")
const Redirect = preload("res://vibugen_runtime/core/redirect.gd")
const CommandKey = preload("res://vibugen_runtime/input/command_key.gd")
const Command = preload("res://vibugen_runtime/input/command.gd")
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const InputBuffer = preload("res://vibugen_runtime/input/input_buffer.gd")


func _initialize() -> void:
	var failed := 0
	var paths := _scripts("res://vibugen_runtime")
	for p in paths:
		if load(p) == null:
			print("did not load: ", p)
			failed += 1
	var w := World.new()
	var e := Entity.new()
	var f := Entity.new()
	e.team_side = 1
	f.team_side = 2
	f.player_no = 1
	f.id = 1
	w.add_player(f)
	w.add_player(e)
	w.update_run_order()
	var typed_ok := Redirect.enemy(e, 0) == f and Redirect.enemy(f, 0) == e and w.run_order[0] == e and not e.hit_pause()
	if not typed_ok:
		print("a typed use across entity, world and state_runner failed")
		failed += 1
	w.free()
	# the input scripts' types: a command "a", pressed on the first tick
	var s := Command.Step.new()
	s.keys.append(CommandKey.new(CommandKey.BUTTON_A, false, false, false, 0))
	var steps: Array[Command.Step] = [s]
	var cl := CommandList.new(InputBuffer.new())
	cl.add(Command.new("a", steps, PackedInt32Array([0]), 15, 15, 1))
	cl.input_update(1 << CommandList.HELD_BUTTONS_SHIFT, false)
	cl.step()
	if not cl.get_state("a"):
		print("a typed use across the input scripts failed")
		typed_ok = false
		failed += 1
	var scanned := DirAccess.dir_exists_absolute("res://.godot")
	print("%d scripts loaded, %d failed; typed uses across the cycle: %s; .godot folder present: %s" % [
		paths.size(), failed, "ok" if typed_ok else "FAILED", scanned])
	quit(1 if failed > 0 or scanned else 0)


func _scripts(dir: String) -> PackedStringArray:
	var out := PackedStringArray()
	for f in DirAccess.get_files_at(dir):
		if f.ends_with(".gd"):
			out.append(dir.path_join(f))
	for d in DirAccess.get_directories_at(dir):
		out.append_array(_scripts(dir.path_join(d)))
	return out
