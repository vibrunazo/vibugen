# A compiled character, as the runtime reads it: its states, by number, from the generated registry
# (chars/<name>/states/index.gd), and its constants (chars/<name>/constants.gd). Written for vibugen.
class_name VibugenCharData
extends RefCounted

var name := ""
var states := {} # state number: [state type, move type, physics, enter, run]; a negative state: [run]
var constants := {} # const()'s names: the value IKEMEN GO loads, before any scale
var localcoord := Vector2i(320, 240)


func _init(char_name: String, state_table: Dictionary, constant_table: Dictionary, coord: Vector2i) -> void:
	name = char_name
	states = state_table
	constants = constant_table
	localcoord = coord
