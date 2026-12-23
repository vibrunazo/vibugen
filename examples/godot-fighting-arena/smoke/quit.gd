# How each smoke script ends, written for vibugen: the arena stops, and Godot's audio thread gets a moment to let go of
# the sounds that were playing, which it would otherwise report as leaked. The script goes on returning false until then.
const WAIT_MSEC := 100


static func after_sounds(tree: SceneTree, arena: Node, code: int) -> void:
	arena.set_physics_process(false)
	arena._sounds.stop_all()
	var start := Time.get_ticks_msec()
	while Time.get_ticks_msec() - start < WAIT_MSEC:
		await tree.process_frame
	tree.quit(code)
