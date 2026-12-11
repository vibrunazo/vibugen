# Script load time from source (docs/load-time.md), written for vibugen: kit.py scratch harness/loadtime_run.gd -- <set
# list>; prints the LOADTIME line of loadtime_lib.gd.
extends SceneTree

const LoadTime = preload("res://harness/loadtime_lib.gd")


func _initialize() -> void:
	var line: String = LoadTime.measure(OS.get_cmdline_user_args()[0])
	print(line)
	quit(0 if not line.begins_with("LOADTIME failed") else 1)
