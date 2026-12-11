# Script load time in an exported build (docs/load-time.md), written for vibugen: the main scene of the load-time
# export; its argument, after -- on the command line, is the set list; prints the LOADTIME line and quits.
extends Node

const LoadTime = preload("res://harness/loadtime_lib.gd")


func _ready() -> void:
	var line: String = LoadTime.measure(OS.get_cmdline_user_args()[0])
	print(line)
	get_tree().quit(0 if not line.begins_with("LOADTIME failed") else 1)
