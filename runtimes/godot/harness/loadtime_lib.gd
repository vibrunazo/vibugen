# Script load time (docs/load-time.md, plan 7.4), written for vibugen: in a fresh process, loads the runtime's scripts
# (the list in res://loadtime/runtime.txt), then one set of scripts (a list file), each with load(), and gives the
# LOADTIME line: the microseconds of each phase and how many scripts each loaded. Run from source by loadtime_run.gd,
# in an exported build by loadtime_main.tscn.
extends RefCounted


static func _paths(list: String) -> PackedStringArray:
	return FileAccess.get_file_as_string(list).split("\n", false)


static func measure(set_list: String) -> String:
	var runtime := _paths("res://loadtime/runtime.txt")
	var set_paths := _paths(set_list)
	var t0 := Time.get_ticks_usec()
	for p in runtime:
		if load(p) == null:
			return "LOADTIME failed %s" % p
	var t1 := Time.get_ticks_usec()
	for p in set_paths:
		if load(p) == null:
			return "LOADTIME failed %s" % p
	var t2 := Time.get_ticks_usec()
	return "LOADTIME runtime_us=%d runtime_scripts=%d set_us=%d set_scripts=%d" % [t1 - t0, runtime.size(), t2 - t1,
		set_paths.size()]
