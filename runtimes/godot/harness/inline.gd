# The inline benchmark, written for vibugen (first for spike S1): the cost of Go's float32 rounding and int32 wrap in
# the shape the plan's generated code takes (plain numbers in a tight loop, no value objects), in ns an operation.
#
#   godot --headless --path runtimes/godot -s harness/inline.gd
extends SceneTree

const S := preload("res://vibugen_runtime/core/support.gd")

const N := 2000000
const ROUNDS := 5


func _init() -> void:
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
	for shape in ["float a + b", "float S.f32(a + b)", "float into a PackedFloat32Array",
			"float through a local float32 scratch", "int a + b",
			"int S.i32(a + b)", "int ((a + b + 2^31) & mask) - 2^31 inline"]:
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
			best = minf(best, float(Time.get_ticks_usec() - t0))
		results[shape] = best * 1000.0 / N
		print("%-45s %6.1f ns an operation" % [shape, results[shape]])
	print("one float32 rounding through S.f32: %.1f ns; inline through a local scratch: %.1f ns; on a store into a PackedFloat32Array: %.1f ns" % [
		results["float S.f32(a + b)"] - results["float a + b"],
		results["float through a local float32 scratch"] - results["float a + b"],
		results["float into a PackedFloat32Array"] - results["float a + b"]])
	print("one int32 wrap through S.i32: %.1f ns; inline: %.1f ns" % [
		results["int S.i32(a + b)"] - results["int a + b"],
		results["int ((a + b + 2^31) & mask) - 2^31 inline"] - results["int a + b"]])
	quit()
