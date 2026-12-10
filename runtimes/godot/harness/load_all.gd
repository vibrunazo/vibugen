# Loads every script of vibugen_runtime and uses the types its scripts name in each other, in a project the editor
# has never scanned (harness/unscanned.sh copies it there). Written for vibugen. Exits with 1 when a script does not
# load or a typed use fails.
extends SceneTree

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const World = preload("res://vibugen_runtime/core/world.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")


func _init() -> void:
	var failed := 0
	var paths := _scripts("res://vibugen_runtime")
	for p in paths:
		if load(p) == null:
			print("did not load: ", p)
			failed += 1
	var w := World.new()
	var e := Entity.new()
	e.world = w
	w.players.append(e)
	w.round_state = 2
	var typed_ok := StateRunner.in_round_state(w.players[0], 2) and not e.hit_pause()
	if not typed_ok:
		print("a typed use across entity, world and state_runner failed")
		failed += 1
	w.free()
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
