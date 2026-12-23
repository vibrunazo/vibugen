# The arena's common sparks (effects/sparks.json), written for vibugen: the set of common actions the world takes
# (World.common_anims) and, for each of its elements, the picture the scene draws. A game with art of its own changes
# this file and effects/, nothing else. A common number with no art plays the placeholder, so that a missing spark is seen;
# a number that is no common one makes no spark, as in IKEMEN GO (Bola names 200 for "none this time").
extends "res://vibugen_runtime/core/anim_set.gd"

const FOLDER := "res://effects/"
const NUMBERS := {"hit_light": 0, "hit_medium": 1, "hit_hard": 2, "hit_super": 3, "guard": 40} # as MUGEN numbers them
# every number MUGEN 1.1's and IKEMEN GO's common animations hold
const COMMON: Array[int] = [0, 1, 2, 3, 10, 11, 12, 40, 60, 61, 62, 70, 71, 72, 100, 101, 102, 120, 130]
const PLACEHOLDER := -1 # its number here
const PLACEHOLDER_TICKS := 12
const PLACEHOLDER_SIZE := 64

## The pictures' pixels to a unit of the 320x240 screen.
var pixels_per_unit := 1.0
## By element, as the set's times: its texture, the pixel of it that stands on the spark's place, and how it is blended.
var pictures: Array[Dictionary] = []


func _init() -> void:
	var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(FOLDER + "sparks.json"))
	assert(data["ticks_per_second"] == 60, "the sparks' ticks are the game's")
	pixels_per_unit = data["pixels_per_unit"]
	for key: String in NUMBERS:
		var spark: Dictionary = data["sparks"][key]
		var ticks := PackedInt32Array()
		for f: Dictionary in spark["frames"]:
			ticks.append(int(f["ticks"]))
			pictures.append({"texture": load(FOLDER + String(f["file"])), "axis": Vector2(spark["axis"][0], spark["axis"][1]),
				"add": spark["blend"] == "add"})
		_add(NUMBERS[key], ticks)
	var image := Image.create_empty(PLACEHOLDER_SIZE, PLACEHOLDER_SIZE, false, Image.FORMAT_RGBA8)
	image.fill(Color.MAGENTA)
	image.fill_rect(Rect2i(Vector2i.ONE * PLACEHOLDER_SIZE / 4, Vector2i.ONE * PLACEHOLDER_SIZE / 2), Color.BLACK)
	pictures.append({"texture": ImageTexture.create_from_image(image), "axis": Vector2.ONE * PLACEHOLDER_SIZE / 2, "add": false})
	_add(PLACEHOLDER, PackedInt32Array([PLACEHOLDER_TICKS]))
	first.append(times.size())


func index_of(no: int) -> int:
	var i := super(no)
	return super(PLACEHOLDER) if i < 0 and no in COMMON else i


## The element's picture a spark shows. One of the character's own actions has none here: Bola has no such spark.
func picture(spark) -> Dictionary:
	return pictures[spark.cur_frame] if spark.anim_ffx != "s" else pictures[-1]


func _add(no: int, ticks: PackedInt32Array) -> void:
	var total := 0
	for t in ticks:
		total += t
	numbers.append(no)
	first.append(times.size())
	times.append_array(ticks)
	loop_starts.append(0)
	total_times.append(total)
	loop_times.append(total)
	pre_loop_times.append(0)
