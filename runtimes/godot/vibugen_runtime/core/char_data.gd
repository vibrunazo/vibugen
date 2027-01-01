# A compiled character, as the runtime reads it: its states, by number, from the generated registry
# (chars/<name>/states/index.gd), its constants (chars/<name>/constants.gd), its commands
# (chars/<name>/data/commands.tres) and its animations (chars/<name>/data/animations.tres). Written for vibugen.
class_name VibugenCharData
extends RefCounted

const AnimSet = preload("res://vibugen_runtime/core/anim_set.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
# The constants const() gives in the units of whoever's state runs: IKEMEN GO multiplies each by (320 / the character's
# localcoord) / the local scale when it is read (bytecode.go 2487-2690). The backend's list is the same
# (compiler/backend-godot/triggers.go, and TestScaledConstants holds the two together); any other constant is read as it is
const SCALED: Array[String] = [
	"velocity.walk.fwd.x", "velocity.walk.back.x", "velocity.run.fwd.x", "velocity.run.back.x",
	"velocity.run.back.y", "velocity.run.fwd.y", "velocity.runjump.fwd.x", "velocity.runjump.back.x", "velocity.jump.neu.x", "velocity.jump.fwd.x",
	"velocity.jump.back.x", "velocity.jump.y", "velocity.airjump.neu.x", "velocity.airjump.fwd.x",
	"velocity.airjump.back.x", "velocity.airjump.y", "velocity.air.gethit.airrecover.add.x",
	"velocity.air.gethit.airrecover.add.y", "velocity.air.gethit.airrecover.back",
	"velocity.air.gethit.airrecover.down", "velocity.air.gethit.airrecover.fwd",
	"velocity.air.gethit.airrecover.up", "velocity.air.gethit.groundrecover.x",
	"velocity.air.gethit.groundrecover.y", "movement.airjump.height", "movement.yaccel", "movement.stand.friction.threshold",
	"movement.crouch.friction.threshold", "movement.air.gethit.groundlevel",
	"movement.air.gethit.groundrecover.ground.threshold", "movement.air.gethit.groundrecover.groundlevel",
	"movement.air.gethit.airrecover.threshold", "movement.air.gethit.airrecover.yaccel",
	"movement.air.gethit.trip.groundlevel", "movement.down.bounce.offset.x", "movement.down.bounce.offset.y",
	"movement.down.bounce.yaccel", "movement.down.bounce.groundlevel", "movement.down.friction.threshold",
	"size.attack.dist", "size.ground.back", "size.ground.front", "size.air.back", "size.air.front", "size.height",
	"size.head.pos.x", "size.head.pos.y", "size.mid.pos.x", "size.mid.pos.y", "size.shadowoffset"]

# The player whose character this is: each player has its own, two of one character included, as IKEMEN GO keeps one per
# player (sys.cgi[pn]); World.add_player sees to it. -1 before that
var player_no := -1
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
var local_scale := 1.0 # 320 over the localcoord's width, the scale of its own states
var table := {} # IKEMEN GO's constants table: the engine's defaults and the configuration's common constant files
var commands := [] # its commands' rows, as CommandList.add_rows reads them
var anims: AnimSet = null # its animations, null for a character with no animation file
var mugen_version := [1, 0] # the .def's mugenversion (gi().mugenver): [0, 0] for a character written before MUGEN 1.0
var ikemen_version := [0, 0, 0] # its ikemenversion (gi().ikemenver), [0, 0, 0] for a MUGEN character
var _constants_at := {} # constants_at's results, by scale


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
	local_scale = Support.f32(320.0 / coord.x)


# This character for another player: the same data, whose tables are shared.
func for_player(n: int):
	var d = (get_script() as GDScript).new(name, states, constants, localcoord)
	d.name_low = name_low
	d.author_low = author_low
	d.palette_exists = palette_exists
	d.left_out = left_out
	d.table = table
	d.commands = commands
	d.anims = anims
	d.mugen_version = mugen_version
	d.ikemen_version = ikemen_version
	d.player_no = n
	return d


# The constants as const() gives them at a local scale: the character's own, but those of SCALED times its local scale
# over that one, in float32. At its own scale they are constants itself.
func constants_at(scale: float) -> Dictionary:
	if scale == local_scale:
		return constants
	if not _constants_at.has(scale):
		var ratio := Support.f32(local_scale / scale)
		var k := constants.duplicate()
		for key in SCALED:
			if k.has(key):
				k[key] = Support.f32(constants[key] * ratio)
		_constants_at[scale] = k
	return _constants_at[scale]
