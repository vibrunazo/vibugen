# A compiled character, as the runtime reads it: its states, by number, from the generated registry
# (chars/<name>/states/index.gd), its constants (chars/<name>/constants.gd), its commands
# (chars/<name>/data/commands.tres) and its animations (chars/<name>/data/animations.tres). Written for vibugen.
class_name VibugenCharData
extends RefCounted

const AnimSet = preload("res://vibugen_runtime/core/anim_set.gd")

var name := ""
# The .def's name lowercased (gi().nameLow, char.go 3851), which P2Name compares: lowercased by the compiler with Go's
# strings.ToLower, as IKEMEN GO does (constants.gd's NAME_LOW)
var name_low := ""
var author_low := "" # its author, lowercased in the same way (gi().authorLow), which AuthorName compares
# For palette number n+1, whether the character has it (gi().palInfo's exists, after Char.loadPalettes): the palette
# a match asks for falls back on it (World.start_match). Empty: none, so palette 1
var palette_exists: Array = []
# The states a comparison's build left units out of because its run does not enter them (constants.gd's LEFT_OUT), by
# number, with why: entering one is a branch not ported, so the world halts by name. A real build leaves out nothing
var left_out := {}
var states := {} # state number: [state type, move type, physics, enter, run]; a negative state: [run]
var constants := {} # const()'s names: the value IKEMEN GO loads, before any scale
var localcoord := Vector2i(320, 240)
var table := {} # IKEMEN GO's constants table: the engine's defaults and the configuration's common constant files
var commands := [] # its commands' rows, as CommandList.add_rows reads them
var pool := PackedStringArray() # the compiled bytes' string pool, which the interpreter reads names from
var anims: AnimSet = null # its animations, null for a character with no animation file
var mugen_version := [1, 0] # the .def's mugenversion (gi().mugenver): [0, 0] for a character written before MUGEN 1.0
var ikemen_version := [0, 0, 0] # its ikemenversion (gi().ikemenver), [0, 0, 0] for a MUGEN character


# Whether the character is a MUGEN character written before MUGEN 1.0 (IKEMEN GO's ikemenver 0.0 and mugenver[0] not
# 1): distances it reads are truncated to whole numbers (rdDistX).
func before_mugen_1() -> bool:
	return ikemen_version[0] == 0 and ikemen_version[1] == 0 and mugen_version[0] != 1


# Whether the character is a MUGEN character, not an IKEMEN GO one (ikemenver 0.0).
func mugen_character() -> bool:
	return ikemen_version[0] == 0 and ikemen_version[1] == 0


func _init(char_name: String, state_table: Dictionary, constant_table: Dictionary, coord: Vector2i) -> void:
	name = char_name
	states = state_table
	constants = constant_table
	localcoord = coord
