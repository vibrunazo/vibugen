# What the interpreter ran of a character's own states, for a test's coverage line (plan section 11: states entered,
# and controllers and triggers exercised): each controller, by its unit ("file:line" of its [State] header), whose
# trigger the interpreter evaluated, and each it ran. Off unless a harness run asks for it (harness/trace_run.gd's coverage);
# the runtime itself never reads it. Written for vibugen.

static var on := false
static var evaluated := {}
static var ran := {}


static func clear() -> void:
	evaluated.clear()
	ran.clear()
