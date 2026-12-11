# Where the runtime meets a branch of IKEMEN GO's code it has not ported yet, of one of two kinds (the owner's rule,
# 2026-12-11). Written: a construct the character's files write, which the compiler refuses by the same id
# (compiler/backend-godot/unported_table.go is generated from these calls), so a character that compiles never
# reaches one. Reached: a branch the engine reaches by the game's state, where the world halts (core/world.gd). Each
# records the first reason; push_error logs it, and nothing relies on that. Written for vibugen.

static var reason := ""


# A construct the character's files write. construct is its id in the compiler's table, a string literal here.
static func written(construct: String, what: String) -> void:
	_record("%s: %s" % [construct, what])


# A branch the engine reaches by the game's state.
static func reached(what: String) -> void:
	_record(what)


static func _record(what: String) -> void:
	if reason == "":
		reason = what
	push_error("vibugen: not ported yet: " + what)
