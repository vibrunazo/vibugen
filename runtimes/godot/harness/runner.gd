# The differential harness's runner, written for vibugen (first for spike S1): reads the oracle's cases, runs them through one port's adapter and writes
# one result line per case, in the oracle's own format, so the oracle compares them bit for bit.
#
#   godot --headless --path runtimes/godot -s harness/runner.gd -- <adapter.gd> <ops|family> <cases> <results>
extends SceneTree

const S := preload("res://vibugen_runtime/core/support.gd")


func _init() -> void:
	var args := OS.get_cmdline_user_args()
	var adapter = load(args[0]).new()
	var kind := args[1]
	var lines := FileAccess.get_file_as_string(args[2]).split("\n", false)
	var out := PackedStringArray()
	out.resize(lines.size())
	var t0 := Time.get_ticks_usec()
	if kind == "ops":
		for i in lines.size():
			var f := lines[i].split(" ")
			var vals := []
			for k in range(1, f.size() - 1):
				var tv := f[k].split(":")
				vals.append([tv[0].to_int(), S.f64_from_hex(tv[1])])
			var r: Array = adapter.run_op(f[0], vals, f[f.size() - 1].to_int())
			out[i] = "%d:%s" % [r[0], S.f64_bits_hex(r[1])]
	else:
		for i in lines.size():
			var j: Dictionary = JSON.parse_string(lines[i])
			var k := {"ctrl": j["ctrl"], "c": _char_in(j["c"]), "crun": null, "missing": j.get("missing", false),
				"camx": S.f32_from_hex(j["camx"]), "players": [], "params": [], "v": null}
			if j.get("players") != null:  # Go writes an empty list as null
				k["players"] = j["players"]
			if j.has("crun"):
				k["crun"] = _char_in(j["crun"])
			for p in (j["params"] if j.get("params") != null else []):
				k["params"].append([int(p[0]), S.f32_from_hex(p[1])])
			if j.has("v"):
				var tv: PackedStringArray = j["v"].split(":")
				k["v"] = [tv[0].to_int(), S.f64_from_hex(tv[1])]
			var r: Dictionary = adapter.run_family(k)
			var s := '{"c":' + _char_out(r["c"])
			if r["crun"] != null:
				s += ',"crun":' + _char_out(r["crun"])
			s += ',"enemynearchanged":' + ("true" if r["enemynearchanged"] else "false")
			if r["v"] != null:
				s += ',"v":"%d:%s"' % [r["v"][0], S.f64_bits_hex(r["v"][1])]
			out[i] = s + "}"
	var t1 := Time.get_ticks_usec()
	var fo := FileAccess.open(args[3], FileAccess.WRITE)
	fo.store_string("\n".join(out) + "\n")
	fo.close()
	print("%s %s: %d cases in %.3f s, %.0f ns a case" % [args[0], kind, lines.size(), (t1 - t0) / 1e6,
		(t1 - t0) * 1000.0 / lines.size()])
	quit()


# A character as the oracle writes it: floats as their float32 bits.
func _char_in(j: Dictionary) -> Dictionary:
	var d := {}
	for key in ["localscl", "facing", "groundlevel", "platformposy"]:
		d[key] = S.f32_from_hex(j[key])
	for key in ["pos", "oldpos", "interpos", "vel", "bindpos", "bindposadd"]:
		d[key] = [S.f32_from_hex(j[key][0]), S.f32_from_hex(j[key][1]), S.f32_from_hex(j[key][2])]
	d["id"] = int(j["id"])
	d["bindtoid"] = int(j["bindtoid"])
	d["playertype"] = j["playertype"]
	return d


func _f3(a: Array) -> String:
	return '["%s","%s","%s"]' % [S.f32_hex(a[0]), S.f32_hex(a[1]), S.f32_hex(a[2])]


func _char_out(d: Dictionary) -> String:
	return ('{"id":%d,"localscl":"%s","pos":%s,"oldpos":%s,"interpos":%s,"vel":%s,"facing":"%s","groundlevel":"%s",' +
		'"platformposy":"%s","bindtoid":%d,"bindpos":%s,"bindposadd":%s,"playertype":%s,"nearclears":%d}') % [
		d["id"], S.f32_hex(d["localscl"]), _f3(d["pos"]), _f3(d["oldpos"]), _f3(d["interpos"]), _f3(d["vel"]),
		S.f32_hex(d["facing"]), S.f32_hex(d["groundlevel"]), S.f32_hex(d["platformposy"]), d["bindtoid"],
		_f3(d["bindpos"]), _f3(d["bindposadd"]), "true" if d["playertype"] else "false", d["nearclears"]]
