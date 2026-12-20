# A character's states for the interpreter: chars/<name>/bytecode.json (IKEMEN GO's compiled form, as the compiler
# emitted it) read into the registry the generated states give (char_data.gd), with run and enter bound to the
# interpreter, so the same world tick and state runner run either form. Written for vibugen.

const Block = preload("res://vibugen_runtime/vm/block.gd")
const Controllers = preload("res://vibugen_runtime/vm/controllers.gd")


static func _bytes(s: String) -> PackedByteArray:
	return Marshalls.base64_to_raw(s) if s != "" else PackedByteArray()


static func _block(b: Dictionary, children: Array) -> Dictionary:
	return {"persistent": int(b["persistent"]), "persistent_index": int(b["persistent_index"]),
		"ignorehitpause": int(b["ignorehitpause"]), "ctrls_ignorehitpause": bool(b["ctrls_ignorehitpause"]),
		"trigger": _bytes(b.get("trigger", "")), "children": children}


# The compiled bytes' string pool, which OC_command reads a command's name from.
static func pool_from(path: String) -> PackedStringArray:
	var j: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(path))
	return PackedStringArray(j.get("pool", []))


# The registry: state number -> [state type, move type, physics, enter, run], and for a MUGEN character its
# controllers' count and each persistence not 1 by index; a negative state -> [run]. Only the
# character's own states: the common states come with vibugen's own.
static func states_from(path: String) -> Dictionary:
	var j: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(path))
	# BytecodeExp.pow's oldVersion, for the character whose states these are (sys.workingState's player)
	var iv: Array = j["ikemenversion"]
	var old_pow: bool = iv[0] == 0 and iv[1] == 0 and j["mugenversion"][0] != 1
	var mugen: bool = iv[0] == 0 and iv[1] == 0
	var out := {}
	for s in j["states"]:
		if s["origin"] != "character":
			continue
		var ctrls := []
		for c in s["controllers"] if s["controllers"] != null else []: # a state with none has null
			var children := []
			if c["type"] != "null":
				children.append({"type": c["type"], "params": Controllers.parse_params(_bytes(c["params"])),
					"unit": "%s:%d" % [c["file"], int(c["line"])]})
			ctrls.append(_block(c, children))
		var no := int(s["no"])
		var state := {"no": no, "old_pow": old_pow, "block": _block(s["block"], ctrls), "counters": {},
			"counter_count": int(s["persist_counters"])}
		var run := Block.run_state.bind(state)
		if no < 0:
			out[no] = [run]
		else:
			var enter := Controllers.enter.bind(Controllers.parse_params(_bytes(s["statedef"])), old_pow)
			out[no] = [s["statetype"], s["movetype"], s["physics"], enter, run]
			if mugen: # the controllers' count and each persistence not 1 by index: a change of state inside a hit pause
				var persistent := {}
				for c in ctrls:
					if c["persistent"] != 1 and c["persistent_index"] >= 0:
						persistent[c["persistent_index"]] = c["persistent"]
				out[no].append({"count": int(s["persist_counters"]), "persistent": persistent})
	return out
