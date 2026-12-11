# The inline benchmark, written for vibugen (first for spike S1): the cost of Go's float32 rounding and int32 wrap in
# the shape the plan's generated code takes (plain numbers in a tight loop, no value objects), in ns an operation.
# First it checks that a store into a PackedInt32Array wraps as Go's int32 arithmetic does, on edge cases and on
# every random pair, for +, - and *; it exits with 1 if one does not.
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/inline.gd --project runtimes/godot --strict --fps 0 \
#     --timeout 600
extends SceneTree

const S := preload("res://vibugen_runtime/core/support.gd")

const N := 2000000
const ROUNDS := 5


func _initialize() -> void:
	var rng := RandomNumberGenerator.new()
	rng.seed = 20261213
	var fa := PackedFloat64Array()
	var fb := PackedFloat64Array()
	var ia := PackedInt64Array()
	var ib := PackedInt64Array()
	for i in N:
		fa.append(S.f32(rng.randf_range(-1000, 1000)))
		fb.append(S.f32(rng.randf_range(-1000, 1000)))
		ia.append(rng.randi_range(-2147483648, 2147483647))
		ib.append(rng.randi_range(-2147483648, 2147483647))
	var out32 := PackedFloat32Array()
	out32.resize(N)
	var out64 := PackedFloat64Array()
	out64.resize(N)
	var outi := PackedInt64Array()
	outi.resize(N)
	var results := {}
	var scratch := PackedFloat32Array([0.0])
	var iscratch := PackedInt32Array([0])
	if not _int32_store_wraps(ia, ib, iscratch):
		quit(1)
		return
	for shape in ["float a + b", "float S.f32(a + b)", "float into a PackedFloat32Array",
			"float through a local float32 scratch", "int a + b",
			"int S.i32(a + b)", "int ((a + b + 2^31) & mask) - 2^31 inline",
			"int through a local int32 scratch"]:
		var best := INF
		for r in ROUNDS:
			var t0 := Time.get_ticks_usec()
			match shape:
				"float a + b":
					for i in N:
						var x: float = fa[i] + fb[i]
						out64[i] = x
				"float S.f32(a + b)":
					for i in N:
						var x: float = S.f32(fa[i] + fb[i])
						out64[i] = x
				"float into a PackedFloat32Array":
					for i in N:
						out32[i] = fa[i] + fb[i]
				"float through a local float32 scratch":
					for i in N:
						scratch[0] = fa[i] + fb[i]
						var x: float = scratch[0]
						out64[i] = x
				"int a + b":
					for i in N:
						var x: int = ia[i] + ib[i]
						outi[i] = x
				"int S.i32(a + b)":
					for i in N:
						var x: int = S.i32(ia[i] + ib[i])
						outi[i] = x
				"int ((a + b + 2^31) & mask) - 2^31 inline":
					for i in N:
						var x: int = ((ia[i] + ib[i] + 0x80000000) & 0xFFFFFFFF) - 0x80000000
						outi[i] = x
				"int through a local int32 scratch":
					for i in N:
						iscratch[0] = ia[i] + ib[i]
						var x: int = iscratch[0]
						outi[i] = x
			best = minf(best, float(Time.get_ticks_usec() - t0))
		results[shape] = best * 1000.0 / N
		print("%-45s %6.1f ns an operation" % [shape, results[shape]])
	print("one float32 rounding through S.f32: %.1f ns; inline through a local scratch: %.1f ns; on a store into a PackedFloat32Array: %.1f ns" % [
		results["float S.f32(a + b)"] - results["float a + b"],
		results["float through a local float32 scratch"] - results["float a + b"],
		results["float into a PackedFloat32Array"] - results["float a + b"]])
	print("one int32 wrap through S.i32: %.1f ns; inline: %.1f ns; through a local int32 scratch: %.1f ns" % [
		results["int S.i32(a + b)"] - results["int a + b"],
		results["int ((a + b + 2^31) & mask) - 2^31 inline"] - results["int a + b"],
		results["int through a local int32 scratch"] - results["int a + b"]])
	quit()


# Whether a store into a PackedInt32Array gives what Go's int32 arithmetic gives (S.i32, the mask form, checked against
# Go by the harness): the edge cases one by one, then a + b, a - b and a * b on every random pair.
func _int32_store_wraps(ia: PackedInt64Array, ib: PackedInt64Array, s: PackedInt32Array) -> bool:
	var edges := [[2147483647 + 1, -2147483648], [-2147483648 - 1, 2147483647], [-2147483648, -2147483648],
		[4294967296 + 5, 5], [-4294967296 - 5, -5], [65536 * 65536, 0], [46341 * 46341, -2147479015],
		[2147483647 * 2147483647, 1], [-2147483648 * -1, -2147483648]]
	var ok := true
	for e in edges:
		s[0] = e[0]
		var got: int = s[0]
		print("int32 store of %d: %d (expected %d)%s" % [e[0], got, e[1], "" if got == e[1] else "  DIFFERS"])
		ok = ok and got == e[1]
	var differ := 0
	for i in ia.size():
		for n in [ia[i] + ib[i], ia[i] - ib[i], ia[i] * ib[i]]:
			s[0] = n
			if s[0] != S.i32(n):
				differ += 1
	print("int32 store against S.i32 on %d random pairs, +, - and *: %d differ" % [ia.size(), differ])
	return ok and differ == 0
