# The math sample, written for vibugen (first for spike S1): Godot's built-in sin, cos, tan, atan, exp and log, and the support
# file's Go sine and cosine, against Go's math package on 11 million seeded float32 arguments (oracle -math): how many
# float64 results differ in their bits, how many still differ once rounded to float32 as IKEMEN GO keeps them, and
# the cost of each route (the loop that stores a float64 subtracted). The built-in routes are measured only; the Go
# routes are the runtime's, and the script exits 1 when one of their float64 results differs from Go's.
#
#   godot --headless --path runtimes/godot -s harness/mathcheck.gd -- <folder oracle -math wrote>
extends SceneTree

const S := preload("res://vibugen_runtime/core/support.gd")


func _init() -> void:
	var dir: String = OS.get_cmdline_user_args()[0]
	var a := FileAccess.get_file_as_bytes(dir.path_join("args.bin")).to_float32_array()
	var n := a.size()
	var res := PackedFloat32Array()
	res.resize(n)
	var res64 := PackedFloat64Array()
	res64.resize(n)
	# the loop alone
	var t0 := Time.get_ticks_usec()
	for i in n:
		res[i] = a[i]
	var base := float(Time.get_ticks_usec() - t0)
	var failed := false
	print("%d arguments (8M in ±1e4, 1M in ±2π, 1M in ±1e-3, 1M from ±2^29 to the largest float32); Godot %s, %s %s" % [n,
		Engine.get_version_info()["string"], OS.get_name(), Engine.get_architecture_name()])
	print("function  route        float64  float32  float32 by more than 1 ulp  ns a call  first float32 difference (x: Go, got)")
	for route in ["sin built-in", "sin go_sin", "cos built-in", "cos go_cos", "tan built-in", "atan built-in",
			"exp built-in", "ln built-in"]:
		var fn: String = route.split(" ")[0]
		t0 = Time.get_ticks_usec()
		match route:
			"sin built-in":
				for i in n:
					res64[i] = sin(a[i])
			"sin go_sin":
				for i in n:
					res64[i] = S.go_sin(a[i])
			"cos built-in":
				for i in n:
					res64[i] = cos(a[i])
			"cos go_cos":
				for i in n:
					res64[i] = S.go_cos(a[i])
			"tan built-in":
				for i in n:
					res64[i] = tan(a[i])
			"atan built-in":
				for i in n:
					res64[i] = atan(a[i])
			"exp built-in":
				for i in n:
					res64[i] = exp(a[i])
			"ln built-in":
				for i in n:
					res64[i] = log(absf(a[i]))
		var ns := (float(Time.get_ticks_usec() - t0) - base) * 1000.0 / n
		# the float64 results first, then rounded to float32 as IKEMEN GO keeps them
		var want64 := FileAccess.get_file_as_bytes(dir.path_join(fn + "64.bin")).to_int64_array()
		var got64 := res64.to_byte_array().to_int64_array()
		var differ64 := 0
		if got64 != want64:
			for i in n:
				if got64[i] != want64[i]:
					differ64 += 1
		for i in n:
			res[i] = res64[i]
		var want := FileAccess.get_file_as_bytes(dir.path_join(fn + ".bin")).to_int32_array()
		var got := res.to_byte_array().to_int32_array()
		var differ := 0
		var far := 0
		var first := ""
		if got != want:
			for i in n:
				if got[i] != want[i]:
					differ += 1
					if absi(got[i] - want[i]) > 1:
						far += 1
					if first == "":
						first = "%s: %s, %s" % [String.num_scientific(a[i]),
							String.num_scientific(S.f32_from_bits(want[i] & 0xFFFFFFFF)),
							String.num_scientific(S.f32_from_bits(got[i] & 0xFFFFFFFF))]
		print("%-9s %-12s %9d %7d %25d %10.0f  %s" % [fn, route.split(" ")[1], differ64, differ, far, ns, first])
		if route.ends_with(" go_" + fn) and (differ64 > 0 or differ > 0):
			failed = true
	if failed:
		printerr("a Go route differs from Go's math package")
	quit(1 if failed else 0)
