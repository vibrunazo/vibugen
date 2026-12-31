# The character that stands in the world for a plain body (docs/damage-contract-design.md): a whole one, compiled from stand_in/, with its
# size, its boxes and its life from the body, so that it is hit, read and held as any other. While it is free the body moves itself and the
# stand-in is put where the body is; from a hit or a hold until it has control again it is the other way round. Written for vibugen's platformer spike.
extends RefCounted

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const LevelEnvironment = preload("res://level/level_environment.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Outline = preload("res://level/bodies/outline.gd")
const Victim = preload("res://level/bodies/victim.gd")
const PIXELS := LevelEnvironment.PIXELS

static var _shared: CharData

var entity := Entity.new()
var victim # Victim, untyped: the game may free it at any time
var taken := false # the world moves the body
var kind: Node # what it is another of, for the level
var half_width := 0.0 # the stage's units

var _axis := Vector2.ZERO # its feet's middle from the body's own place, in pixels
var _boxes: Array[Rect2] = [] # from its axis, in the stage's units
var _facing := 0.0 # the boxes in its actions are for
var _put_at := 0.0 # its place along as its body had it


## For a body in the scene tree, before the world has it; coord: the localcoord of the characters that will hit it, so that nothing of theirs
## has to be turned into other units
func _init(v: Victim, coord: Vector2i) -> void:
	victim = v
	var all := Rect2()
	var polygons := Outline.of(v.body)
	for box in Outline.boxes(polygons, 1):
		all = box if all.size == Vector2.ZERO else all.merge(box)
	var feet := Vector2(all.get_center().x, all.end.y)
	_axis = feet - v.body.global_position
	for box in Outline.boxes(polygons, v.rows):
		_boxes.append(Rect2((box.position - feet) / PIXELS, box.size / PIXELS))
	half_width = all.size.x / 2.0 / PIXELS
	var data: CharData = _data().for_player(-1)
	data.localcoord = coord
	data.local_scale = Support.f32(320.0 / coord.x)
	var scale := data.local_scale
	data.constants = data.constants.duplicate()
	for side: String in ["ground.front", "ground.back", "air.front", "air.back"]:
		data.constants["size." + side] = half_width / scale
	data.constants["size.height"] = all.size.y / PIXELS / scale
	data.constants["size.head.pos.x"] = 0.0
	data.constants["size.head.pos.y"] = -all.size.y / PIXELS / scale
	data.constants["data.life"] = v.get_health()
	data.anims = data.anims.duplicate()
	entity.char_data = data
	entity.state_owner = data
	entity.constants = data.constants
	entity.local_scale = scale
	entity.minus = 3
	_face()


static func _data() -> CharData:
	if _shared == null:
		var consts = load("res://chars/stand_in/constants.gd")
		_shared = CharData.new("stand_in", load("res://chars/stand_in/states/index.gd").STATES, consts.VALUES, consts.LOCALCOORD)
		_shared.table = consts.TABLE
		_shared.mugen_version = consts.MUGEN_VERSION
		_shared.name_low = consts.NAME_LOW
		_shared.author_low = consts.AUTHOR_LOW
		_shared.palette_exists = consts.PALETTE_EXISTS
		_shared.left_out = consts.LEFT_OUT
		_shared.ikemen_version = consts.IKEMEN_VERSION
		_shared.anims = load("res://chars/stand_in/data/animations.tres")
		_shared.commands = []
	return _shared


## Whether the game still has the body
func is_there() -> bool:
	return is_instance_valid(victim) and not victim.body.is_queued_for_deletion()


## Before the world's tick: where the body is, if it moves itself
func before(environment: LevelEnvironment) -> void:
	if not taken:
		var at: Vector2 = (victim.body.global_position + _axis) / PIXELS
		var stands: bool = victim.stands()
		environment.put_free(entity, at, stands)
		if entity.state_no != (0 if stands else 50):
			StateRunner.change_state(entity, 0 if stands else 50, 0, 1, entity.char_data)
			StateRunner.state_change_2(entity) # at once: whoever has his turn before it reads its type, and throws one that stands
		entity.life = victim.get_health()
		entity.life_max = maxi(entity.life_max, entity.life) # its game may give it more than it began with
		_put_at = entity.pos.x


## After it: what became of it. How long it has lain defeated is the level's to ask
func after(environment: LevelEnvironment) -> void:
	var was: int = victim.get_health()
	if entity.life != was:
		victim.change_health(entity.life - was)
	var free := _is_free()
	if taken or not free:
		victim.body.global_position = (LevelEnvironment._place_of(entity) - Vector2(0, environment.rise(entity))) * PIXELS - _axis
	elif entity.pos.x != _put_at: # somebody pushed it
		victim.body.global_position.x += (entity.pos.x - _put_at) * entity.local_scale * PIXELS
	var was_taken := taken
	taken = not free
	# In a pause it stands still on the ticks the pause holds, as the level's platforms do. What is switched off here Godot leaves out of the
	# frame that runs (measured), so it is stopped on the first of them, and let go when the last one's frame is over
	victim.moves(free and not environment.holds)
	if environment.holds and not LevelEnvironment.held(entity.world):
		go_on.call_deferred()
	if free and was_taken:
		victim.give_back(Vector2(entity.vel.x * entity.facing, entity.vel.y) * entity.local_scale * PIXELS * 60)
		entity.vel = Vector3.ZERO
	elif taken and not was_taken:
		environment.take(entity)
		victim.take()


## The frame of a pause's last tick is over. The world may have the body, since before the pause or since another tick of the same frame
func go_on() -> void:
	if is_there() and not taken:
		victim.moves(true)


# In one of the two states it has of its own (stand_in.cns). A bind to somebody has ended by then: the runtime ends it with the hit
func _is_free() -> bool:
	return entity.state_no in [0, 50]


## Its boxes the way it faces: an action's are mirrored with the character, and the body's shape is not
func turned() -> void:
	if entity.facing != _facing:
		_face()


func _face() -> void:
	_facing = entity.facing
	var anims = entity.char_data.anims
	var one := PackedFloat32Array()
	for box in _boxes:
		var x := [box.position.x, box.end.x] if _facing > 0 else [-box.end.x, -box.position.x]
		one.append_array([x[0] / entity.local_scale, box.position.y / entity.local_scale, x[1] / entity.local_scale, box.end.y / entity.local_scale])
	var all := PackedFloat32Array()
	var first := PackedInt32Array([0])
	for i in anims.times.size():
		all.append_array(one)
		first.append(first[-1] + _boxes.size())
	anims.clsn2_first = first
	anims.clsn2 = all.to_byte_array().to_int32_array()
