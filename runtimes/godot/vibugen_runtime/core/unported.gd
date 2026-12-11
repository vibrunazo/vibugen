# Where the runtime meets a branch of IKEMEN GO's code it has not ported yet, of one of two kinds (the owner's rule,
# 2026-12-11). Written: a construct the character's files write, which the compiler refuses by the same id
# (compiler/backend-godot/unported_table.go is generated from these calls), so a character that compiles never
# reaches one. Reached: a branch the engine reaches by the game's state, where the world halts (core/world.gd). Each
# records the first reason; push_error logs it, and nothing relies on that. Written for vibugen.

static var reason := ""
# Who was acting when the first reason came, "entity <id>, player <n>, state <no>", or "" when no entity was (the
# world's set-up, a draw): for a bug report (World.halt_reason).
static var acting_text := ""
# The entity whose part of the tick is running, which the world sets around it; null outside one.
static var acting = null


# Forgets every reason: a new world starts with none.
static func clear() -> void:
	reason = ""
	acting_text = ""
	acting = null


# A construct the character's files write. construct is its id in the compiler's table, a string literal here.
static func written(construct: String, what: String) -> void:
	_record("%s: %s" % [construct, what])


# A branch the engine reaches by the game's state.
static func reached(what: String) -> void:
	_record(what)


static func _record(what: String) -> void:
	if reason == "":
		reason = what
		if acting != null:
			acting_text = "entity %d, player %d, state %d" % [acting.id, acting.player_no + 1, acting.state_no]
	push_error("vibugen: not ported yet: " + what)
