# A compiled character, as the runtime reads it: its states, by number, from the generated registry
# (chars/<name>/states/index.gd), its constants (chars/<name>/constants.gd) and its commands
# (chars/<name>/data/commands.tres). Written for vibugen.
class_name VibugenCharData
extends RefCounted

var name := ""
var states := {} # state number: [state type, move type, physics, enter, run]; a negative state: [run]
var constants := {} # const()'s names: the value IKEMEN GO loads, before any scale
var localcoord := Vector2i(320, 240)
var table := {} # IKEMEN GO's constants table: the engine's defaults and the configuration's common constant files
var commands := [] # its commands' rows, as CommandList.add_rows reads them
var pool := PackedStringArray() # the compiled bytes' string pool, which the interpreter reads names from
# A negative state's persistence counters in the generated forms, by state number, then player number: IKEMEN GO's
# sys.cgi[pn].states share one slice a player and its helpers use (vm/block.gd keeps the interpreter's alike)
var counters := {}


func _init(char_name: String, state_table: Dictionary, constant_table: Dictionary, coord: Vector2i) -> void:
	name = char_name
	states = state_table
	constants = constant_table
	localcoord = coord
