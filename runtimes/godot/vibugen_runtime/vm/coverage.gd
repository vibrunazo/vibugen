# What the interpreter ran of the states, for a test's coverage page (plan section 11: states entered, and controllers and
# triggers exercised): each controller, by its unit ("character/file:line" of its [State] header), whose trigger the interpreter
# evaluated, and each it ran; and each opcode it evaluated, by the source file whose state asked for it. Off unless a
# harness run asks for it (harness/trace_run.gd's coverage); the runtime itself never reads it. Written for vibugen.

const Op = preload("res://vibugen_runtime/vm/opcodes.gd")

static var on := false
static var file := "" # the source file of the state whose code runs, "character/file"
static var evaluated := {}
static var ran := {}
static var opcodes := {} # file -> the opcodes evaluated, each as the opcode * 256 + what follows it (opcode)


static func clear() -> void:
	evaluated.clear()
	ran.clear()
	opcodes.clear()


# The opcode at be[i - 1] is evaluated: with the member after a family's prefix, and with the first opcode of the block
# that a redirect to p2 holds, by which P2Life and the like are told from p2's own.
static func opcode(be: PackedByteArray, i: int) -> void:
	var opc := be[i - 1]
	var with := 0
	match opc:
		Op.OC_const_, Op.OC_st_, Op.OC_ex_, Op.OC_ex2_, Op.OC_ex3_:
			with = be[i]
		Op.OC_p2:
			with = be[i + 4] # past the block's length
		Op.OC_jmp8:
			with = mini(be[i], 1) # 0, to the end, joins a controller's triggers; any other is Cond's
	opcodes.get_or_add(file, {})[opc * 256 + with] = true
