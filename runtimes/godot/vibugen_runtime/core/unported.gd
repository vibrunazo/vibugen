# Where the runtime meets a branch of IKEMEN GO's code it has not ported yet: it records what, the first time, and says
# so; a run checks reason after each tick and stops there, so nothing after a missing branch passes unseen. Written
# for vibugen.

static var reason := ""


static func stop(what: String) -> void:
	if reason == "":
		reason = what
	push_error("vibugen: not ported yet: " + what)
