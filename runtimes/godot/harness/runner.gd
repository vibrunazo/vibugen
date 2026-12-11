# The differential harness's runner, written for vibugen (first for spike S1): reads the oracle's cases, runs them
# through one port's adapter and writes one result line per case, in the oracle's own format, so the oracle compares
# them bit for bit.
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/runner.gd --project runtimes/godot --strict \
#     -- <adapter.gd> <ops|char|cmd> <cases> <results>
extends SceneTree

const S := preload("res://vibugen_runtime/core/support.gd")


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	var adapter = load(args[0]).new()
	var kind := args[1]
	var lines := FileAccess.get_file_as_string(args[2]).split("\n", false)
	var out := PackedStringArray()
	out.resize(lines.size())
	var t0 := Time.get_ticks_usec()
	for i in lines.size():
		if kind != "ops":
			out[i] = adapter.run_case(JSON.parse_string(lines[i]))
			continue
		var f := lines[i].split(" ")
		var vals := []
		for k in range(1, f.size() - 1):
			var tv := f[k].split(":")
			vals.append([tv[0].to_int(), S.f64_from_hex(tv[1])])
		var r: Array = adapter.run_op(f[0], vals, f[f.size() - 1].to_int())
		out[i] = "%d:%s" % [r[0], S.f64_bits_hex(r[1])]
	var t1 := Time.get_ticks_usec()
	var fo := FileAccess.open(args[3], FileAccess.WRITE)
	fo.store_string("\n".join(out) + "\n")
	fo.close()
	print("%s %s: %d cases in %.3f s, %.0f ns a case" % [args[0], kind, lines.size(), (t1 - t0) / 1e6,
		(t1 - t0) * 1000.0 / lines.size()])
	quit()

