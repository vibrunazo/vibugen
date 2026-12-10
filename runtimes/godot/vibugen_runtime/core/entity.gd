# One entity the world runs: a player now, helpers later. It holds the fields of IKEMEN GO's Char that the tick reads
# and writes, named after the triggers that read them. Written for vibugen; hit_pause is a port of IKEMEN GO's
# Char.hitPause (char.go 9281-9283), under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of
# vibugen_runtime).
#
# The runtime names its own scripts through preload constants and never through a global class name, so that it runs
# in a project the editor has not scanned (harness/unscanned.sh). The class name is for people in the editor.
class_name VibugenEntity
extends RefCounted

const World = preload("res://vibugen_runtime/core/world.gd")

var world: World
var state_no := 0
var vel := Vector3.ZERO
var vars := {}
var fvars := {}
var hit_pause_time := 0


func hit_pause() -> bool:
	return hit_pause_time > 0
