# The math sample, written for vibugen (first for spike S1): Godot's built-in sin, cos, tan, atan, exp and log, which
# the runtime and the generated code call, against Go's math package on 11 million seeded float32 arguments (oracle
# -math). IKEMEN GO rounds each result to float32 at once, so a result is compared as float32; the float64 count says
# only how often the libraries differ underneath. On the ten million ordinary arguments (within ±1e4) a float32
# difference fails the check: the plan uses a built-in only while it gives Go's result (7.4, "Math functions"). The
# million from 2^29 up are measured and do not fail: there Go reduces the argument another way, and no character
# reaches it (docs/vibugen-vs-ikemen.md). Two NaNs count as equal: every use makes a NaN undefined.
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/mathcheck.gd --project runtimes/godot --strict \
#     --timeout 600 -- <folder oracle -math wrote>
extends SceneTree

const S := preload("res://vibugen_runtime/core/support.gd")
const ORDINARY := 10000000 # oracle -math writes the ordinary arguments first, then the million from 2^29 up


func _initialize() -> void:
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
	var ordinary_lines: Array[String] = []
	var far_lines: Array[String] = []
	var failed := false
	for fn in ["sin", "cos", "tan", "atan", "exp", "ln"]:
		t0 = Time.get_ticks_usec()
		match fn:
			"sin":
				for i in n:
					res64[i] = sin(a[i])
			"cos":
				for i in n:
					res64[i] = cos(a[i])
			"tan":
				for i in n:
					res64[i] = tan(a[i])
			"atan":
				for i in n:
					res64[i] = atan(a[i])
			"exp":
				for i in n:
					res64[i] = exp(a[i])
			"ln":
				for i in n:
					res64[i] = log(absf(a[i]))
		var ns := (float(Time.get_ticks_usec() - t0) - base) * 1000.0 / n
		var want64 := FileAccess.get_file_as_bytes(dir.path_join(fn + "64.bin")).to_int64_array()
		var got64 := res64.to_byte_array().to_int64_array()
		var differ64 := 0
		for i in ORDINARY:
			if got64[i] != want64[i]:
				differ64 += 1
		for i in n:
			res[i] = res64[i]
		var want := FileAccess.get_file_as_bytes(dir.path_join(fn + ".bin")).to_int32_array()
		var got := res.to_byte_array().to_int32_array()
		var o := _compare(a, want, got, 0, ORDINARY)
		var f := _compare(a, want, got, ORDINARY, n)
		if o["differ"] > 0:
			failed = true
		ordinary_lines.append("%-9s %9d %7d %18d %10.0f  %s" % [fn, differ64, o["differ"], o["far"], ns, o["first"]])
		far_lines.append("%-9s %7d %9d %7d %14d  %s" % [fn, f["differ"], f["differ"] - f["far"], f["far"], f["ulps"],
			f["largest"]])
	print("%d arguments: %d ordinary (8M in ±1e4, 1M in ±2π, 1M in ±1e-3), %d from ±2^29 to the largest float32;" % [n,
		ORDINARY, n - ORDINARY] + " Godot %s, %s %s" % [Engine.get_version_info()["string"], OS.get_name(),
		Engine.get_architecture_name()])
	print("The ordinary arguments: a float32 difference fails the check")
	print("function    float64  float32  by more than 1 ulp  ns a call  first float32 difference (x: Go, Godot)")
	for l in ordinary_lines:
		print(l)
	print("From 2^29 up: measured, not a failure")
	print("function  float32  by 1 ulp  by more  largest (ulps)  largest absolute difference (x: Go, Godot)")
	for l in far_lines:
		print(l)
	if failed:
		printerr("a built-in's float32 result differs from Go's on an ordinary argument")
	quit(1 if failed else 0)


# The float32 results in [from, to) that differ (two NaNs are equal), those more than 1 ulp apart, the largest
# distance in ulps, the first difference and the largest absolute one.
static func _compare(a: PackedFloat32Array, want: PackedInt32Array, got: PackedInt32Array, from: int, to: int) -> Dictionary:
	var r := {"differ": 0, "far": 0, "ulps": 0, "first": "", "largest": ""}
	var largest := -1.0
	for i in range(from, to):
		if got[i] == want[i]:
			continue
		var w := S.f32_from_bits(want[i] & 0xFFFFFFFF)
		var g := S.f32_from_bits(got[i] & 0xFFFFFFFF)
		if is_nan(w) and is_nan(g):
			continue
		r["differ"] += 1
		var ulps := absi(_ordered(got[i]) - _ordered(want[i]))
		if ulps > 1:
			r["far"] += 1
		r["ulps"] = maxi(r["ulps"], ulps)
		var line := "%s: %s, %s" % [String.num_scientific(a[i]), String.num_scientific(w), String.num_scientific(g)]
		if r["first"] == "":
			r["first"] = line
		var d := absf(g - w) if not (is_nan(w) or is_nan(g)) else INF
		if d > largest:
			largest = d
			r["largest"] = "%s (%s)" % [String.num_scientific(d), line]
	return r


# A float32's bits as an int that orders as the floats do, so two of them are as many ulps apart as their difference.
static func _ordered(bits: int) -> int:
	return bits if bits >= 0 else -(bits & 0x7FFFFFFF)
