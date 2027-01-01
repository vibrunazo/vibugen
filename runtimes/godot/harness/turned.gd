# The Godot side of probe 95 (oracle/probes/p95-turned.md), written for vibugen: the probe's fight, run by the runtime from the round's start,
# and the middle tick of each of its cases drawn by the arena's view, then by the platformer level's, one picture after another so that one
# launch of the kit's capture takes them all. golden/turned.json gives "base" and "every" as golden.gd's, "ticks", and "stage", the stage's data.
# The pictures are what a game shows: the views are the arena's and the level's own files, unchanged, and the world is the runtime's.
extends Node2D

const World = preload("res://vibugen_runtime/core/world.gd")
const Stage = preload("res://vibugen_runtime/core/stage.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const View = preload("res://arena/view.gd")
const LevelView = preload("res://level/level_view.gd")
const NAME := "vgangle"
const BODY := Rect2(180, 0, 50, 720) # of the level, in the window: p95-check.py's

var _views: Array[Node2D] = []
var _base := 0
var _every := 1
var _frame := 0


func _ready() -> void:
	var file: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://golden/turned.json"))
	_base = int(file["base"])
	_every = int(file["every"])
	RenderingServer.set_default_clear_color(Color.BLACK)
	var bodies := _bodies()
	for of_the_level in [false, true]:
		var world := _world(file["stage"])
		for tick: int in file["ticks"]:
			while world.match_time <= tick and world.halt_reason == "":
				world.frame()
			if world.halt_reason != "":
				push_error("turned: stopped by name: " + world.halt_reason)
			var view: View = LevelView.new(NAME, [bodies] as Array[Node]) if of_the_level else View.new(NAME)
			view.visible = false
			add_child(view)
			view.begin(world)
			view.show_world()
			_views.append(view)
	_show(0)


func _process(_delta: float) -> void:
	_frame += 1
	_show(clampi((_frame - _base) / _every, 0, _views.size() - 1) if _frame >= _base else 0)


func _show(k: int) -> void:
	for i in _views.size():
		_views[i].visible = i == k


# One wall of the level, seen only by what is drawn of it
func _bodies() -> Node:
	var parent := Node2D.new()
	parent.visible = false
	var body := StaticBody2D.new()
	body.set_meta("color", Color.WHITE)
	var shape := CollisionShape2D.new()
	shape.shape = RectangleShape2D.new()
	shape.shape.size = BODY.size
	shape.position = BODY.get_center() - Vector2(View.FIELD.get_center().x, View.GROUND)
	body.add_child(shape)
	parent.add_child(body)
	add_child(parent)
	return parent


func _world(stage: Dictionary) -> World:
	var consts = load("res://chars/%s/constants.gd" % NAME)
	var data := CharData.new(NAME, load("res://chars/%s/states/index.gd" % NAME).STATES, consts.VALUES, consts.LOCALCOORD)
	data.table = consts.TABLE
	data.mugen_version = consts.MUGEN_VERSION
	data.palette_exists = consts.PALETTE_EXISTS
	data.left_out = consts.LEFT_OUT
	data.ikemen_version = consts.IKEMEN_VERSION
	data.anims = load("res://chars/%s/data/animations.tres" % NAME)
	var world := World.new()
	world.stage = Stage.from_data(stage)
	for n in 2:
		var e := Entity.new()
		e.char_data = data
		e.state_owner = data
		e.constants = data.constants
		e.player_no = n
		e.team_side = n + 1
		e.local_scale = Support.f32(320.0 / data.localcoord.x)
		e.minus = 3
		world.add_player(e)
	world.asked_palettes = [1, 2]
	world.start_match()
	return world
