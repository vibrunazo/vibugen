# What each smoke script does before it quits, written for vibugen: the arena stops, and Godot's audio thread gets a
# moment to let go of the sounds that were playing, which it would otherwise report as leaked.
const WAIT_MSEC := 100


static func silence(tree: SceneTree, arena: Node) -> void:
	arena.set_physics_process(false)
	arena._sounds.stop_all()
	var start := Time.get_ticks_msec()
	while Time.get_ticks_msec() - start < WAIT_MSEC:
		await tree.process_frame
