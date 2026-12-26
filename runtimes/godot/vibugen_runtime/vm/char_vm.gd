# A character's states for the interpreter: chars/<name>/bytecode.json (IKEMEN GO's compiled form, as the compiler
# emitted it) read into the registry the generated states give (char_data.gd), with run and enter bound to the
# interpreter, so the same world tick and state runner run either form. Written for vibugen.

const Block = preload("res://vibugen_runtime/vm/block.gd")
const Controllers = preload("res://vibugen_runtime/vm/controllers.gd")


static func _bytes(s: String) -> PackedByteArray:
	return Marshalls.base64_to_raw(s) if s != "" else PackedByteArray()


static func _block(b: Dictionary, children: Array, file: String) -> Dictionary:
	return {"persistent": int(b["persistent"]), "persistent_index": int(b["persistent_index"]),
		"ignorehitpause": int(b["ignorehitpause"]), "ctrls_ignorehitpause": bool(b["ctrls_ignorehitpause"]),
		"trigger": _bytes(b.get("trigger", "")), "children": children, "file": file, # with the unit, for Coverage
		"unit": "%s:%d" % [file, int(b["line"])] if b.has("line") else ""} # "" for a state's own block


# The registry: state number -> [state type, move type, physics, enter, run], and for a MUGEN character its
# controllers' count and each persistence not 1 by index; a negative state -> [run]. Only the states of the files the
# character's .def names, its stcommon among them.
static func states_from(path: String) -> Dictionary:
	var j: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(path))
	# BytecodeExp.pow's oldVersion, for the character whose states these are (sys.workingState's player)
	var iv: Array = j["ikemenversion"]
	var old_pow: bool = iv[0] == 0 and iv[1] == 0 and j["mugenversion"][0] != 1
	var mugen: bool = iv[0] == 0 and iv[1] == 0
	var pool := PackedStringArray(j.get("pool", [])) # the compiled bytes' string pool, which they read names from
	var out := {}
	var who := path.get_base_dir().get_file() + "/" # two characters may give their files the same names
	for s in j["states"]:
		if s["origin"] != "character":
			continue
		var file: String = who + s["file"]
		var ctrls := []
		for c in s["controllers"] if s["controllers"] != null else []: # a state with none has null
			var children := []
			if c["type"] != "null":
				children.append({"type": c["type"], "params": Controllers.parse_params(_bytes(c["params"]))})
			ctrls.append(_block(c, children, who + c["file"]))
		var no := int(s["no"])
		var state := {"no": no, "old_pow": old_pow, "pool": pool, "block": _block(s["block"], ctrls, file), "counters": {},
			"counter_count": int(s["persist_counters"]), "file": file}
		var run := Block.run_state.bind(state)
		if no < 0:
			out[no] = [run]
		else:
			var enter := Controllers.enter.bind(Controllers.parse_params(_bytes(s["statedef"])), old_pow, pool, file)
			out[no] = [s["statetype"], s["movetype"], s["physics"], enter, run]
			if mugen: # the controllers' count and each persistence not 1 by index: a change of state inside a hit pause
				var persistent := {}
				for c in ctrls:
					if c["persistent"] != 1 and c["persistent_index"] >= 0:
						persistent[c["persistent_index"]] = c["persistent"]
				out[no].append({"count": int(s["persist_counters"]), "persistent": persistent})
	return out
