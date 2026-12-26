# The surroundings of the characters in a level made of plain Godot bodies, written for vibugen's platformer spike (README.md says
# what each rule is for). The level is asked two things, by rays from the character's axis: where a floor is under a place, and how
# far a wall or a ceiling is. A floor only gives the height the character measures itself from (Entity.ground_y); it lands by
# its own states, most of them at that height and some well below it. Walls and ceilings stop it.
#
# Places here are in the stage's units, 320 to the screen's width, as Vector2(x, y) with y down; the bodies are in Godot's pixels.
extends "res://vibugen_runtime/core/fight_environment.gd"

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")

## What the ground's height is while a character is in the air, over a surface it has not passed.
enum Rule {
	BELOW, ## the nearest surface under its feet, on every tick
	HELD, ## the last one it stood on, until it falls to that height or passes another
}
## What one without control does at a ledge, in an attack or a slide after a hit. One who has control, and walks or runs, always falls.
enum Ledge { STOP, FALL }

const PIXELS := 3.0 # Godot's, to a unit
const FLOORS := 0b11 # the layers a floor may be on: 1 solid, 2 platforms passed from below
const SOLID := 0b01
const STEP := 8.0 # one who stands follows a floor this much higher or lower
const HALF_WIDTH := 10.0 # how near a wall the axis may come
const RAY_SPACE := 10.0 # between the rays for walls: a shelf thinner than this can pass between two of them
const GRID := 256.0 # a height is a whole number of these parts of the character's unit (README.md: it lands on the same tick)
const STEEP := 0.7 # a surface whose normal is more level than this is a wall

var space: PhysicsDirectSpaceState2D
var rule := Rule.BELOW
var ledge := Ledge.STOP
## An enemy farther than this, along and up, does not count.
var reach := Vector2(320, 50)
## With nothing below, the ground is here, and whoever reaches it is out of the level.
var bottom := 300.0
## The player numbers a person moves: these turn by key, and not while keep_facing is on.
var by_key: Array[int] = [0]
var keep_facing := false
## The bodies that move: each goes from where it is by its metadata's "way" (in units) and back, in "ticks" of the world each way.
var movers: Array[Node2D] = []
## Set by a test: the level's own frames move them (level.gd)
var movers_by_frame := false
## The rays asked for since the level began, for timing.
var asked := 0

var _clock := 0 # the ticks the movers have gone
var _from := {} # by mover, where it began
var _places := {} # by entity id, where the level last accepted it, and whether it is under a surface it has passed


class Place:
	var at := Vector2.ZERO
	var passed := false


## Puts an entity on a place at once, with whatever floor is there or below.
func put(e: Entity, at: Vector2) -> void:
	var p := Place.new()
	p.at = at
	_places[e.id] = p
	e.set_pos_x(at.x / e.local_scale, true)
	e.set_pos_y(at.y / e.local_scale, true)
	var floor_y := _floor(at.x, at.y - STEP, at.y + STEP)
	if is_nan(floor_y):
		_set_ground(e, _below(at))
	else:
		_set_ground(e, floor_y)
		e.set_pos_y(e.ground_y, true)


## Once at the start of each of the world's ticks. No round here: the fight goes on from the first tick, with no timer and no end. What
## moves in the level moves here, and stands still with the world in a pause.
func step_round(world) -> void:
	world.enemy_near_changed = true # who counts goes by height and life too (enemies), and the world drops its lists only for a move along
	if not movers_by_frame and not _held(world):
		step_movers(world)


# Whether a pause holds this tick: the world settles that right after it asks for the round's step (World.step_pauses)
static func _held(world) -> bool:
	var super_left: int = maxi(world.super_time - 1, 0)
	var pause_left: int = world.pause_time - int(world.super_time <= 0)
	if world.super_time_buffer < 0:
		super_left = ~world.super_time_buffer
	if world.pause_time_buffer < 0:
		pause_left = ~world.pause_time_buffer
	return super_left > 0 or pause_left > 0


## Moves the level by a tick: a mover takes with it who stands on it, in a hit pause too, and takes up who is over it in the air.
func step_movers(world) -> void:
	_clock += 1
	for body in movers:
		if not _from.has(body):
			_from[body] = body.position / PIXELS
		var ticks: int = body.get_meta("ticks")
		var part := float(ticks - absi(_clock % (2 * ticks) - ticks)) / ticks
		var by: Vector2 = _from[body] + Vector2(body.get_meta("way")) * part - body.position / PIXELS
		var on := []
		var over := []
		for e in world.run_order:
			var p: Place = _places.get(e.id)
			if p == null:
				continue
			if e.state_type != "A" and e.pos.y == e.ground_y:
				if _floor_is(body, _place_of(e), 0.5):
					on.append(e)
			elif by.y < 0 and not p.passed and _floor_is(body, p.at, 0.5 - by.y):
				over.append(e)
		body.position = (_from[body] + Vector2(body.get_meta("way")) * part) * PIXELS
		body.force_update_transform() # else Godot's space has it only after the frame
		for e in on:
			e.set_pos_x(e.pos.x + by.x / e.local_scale, true) # walls are met by its next bound
			_set_ground(e, _floor(e.pos.x * e.local_scale, _place_of(e).y - STEP, _place_of(e).y + STEP))
			e.set_pos_y(e.ground_y, true)
		for e in over: # or it would be under it without having come through it
			var p: Place = _places[e.id]
			p.at.y = minf(p.at.y, _floor(p.at.x, p.at.y + by.y - 1.0, p.at.y + 1.0))


func _floor_is(body: Node2D, at: Vector2, within: float) -> bool:
	var hit := _ray(at - Vector2(0, 0.5), at + Vector2(0, within), FLOORS)
	return not hit.is_empty() and hit["collider"] == body


func moved(e) -> void:
	_resolve(e, true)


func bound(e) -> void:
	_resolve(e, false)


func turn(e) -> void:
	if e.player_no not in by_key:
		super(e)
		return
	var held: int = e.input_held
	var way := int(held & CommandList.HELD_R != 0) - int(held & CommandList.HELD_L != 0)
	if keep_facing or way == 0 or way == int(e.facing) or e.no_auto_turn or e.helper_index != 0:
		return
	if e.state_type == "S" and e.anim_no != 5: # as Entity.auto_turn does
		e.change_anim(5)
	elif e.state_type == "C" and e.anim_no != 6:
		e.change_anim(6)
	e.set_facing(float(way))


## The nearest is chosen by its place along the level alone, so one on another floor, or far off, must not be asked.
func enemies(e, all: Array, _for_p2: bool) -> Array:
	return all.filter(func(o) -> bool:
		var d: Vector2 = (_place_of(o) - _place_of(e)).abs()
		return o.alive() and o.life > 0 and d.x <= reach.x and d.y <= reach.y)


static func _place_of(e) -> Vector2:
	return Vector2(e.pos.x, e.pos.y) * e.local_scale


# Takes an entity from where the level last accepted it to where it is now: along, stopped by a wall; up, stopped by a
# ceiling; then the ground's height there. own: at the end of its own move, the one time it may change state here.
func _resolve(e: Entity, own: bool) -> void:
	var p: Place = _places.get(e.id)
	if p == null:
		put(e, _place_of(e))
		return
	var to := _place_of(e)
	var standing := e.state_type != "A" and e.pos.y == e.ground_y
	var x := _past_walls(e, p, to.x, STEP if standing else 0.1)
	if x != to.x:
		to.x = x
		e.set_pos_x(x / e.local_scale, true)
	if standing:
		_stand(e, p, to, own)
	else:
		_fly(e, p, to)
	p.at = _place_of(e)


func _stand(e: Entity, p: Place, to: Vector2, own: bool) -> void:
	p.passed = false
	var ground := e.ground_y * e.local_scale
	var here := _floor(to.x, ground - STEP, ground + STEP)
	if is_nan(here) and ledge == Ledge.STOP and not e.ctrl:
		var x := _last_floor(p.at.x, to.x, ground)
		if not is_nan(x):
			e.set_pos_x(x / e.local_scale, true)
			e.vel.x = 0.0 # or what is left of it takes him over as soon as he has control
			here = _floor(e.pos.x * e.local_scale, ground - STEP, ground + STEP)
	if not is_nan(here):
		_set_ground(e, here)
		if e.pos.y != e.ground_y:
			e.set_pos_y(e.ground_y, true)
	elif own:
		_walk_off(e)
		_set_ground(e, _below(to))
	# else it was pushed off: it stands on nothing until its own turn, which walks it off


# Off a ledge: into the falling half of its own jump, or, hit, into its own fall
func _walk_off(e: Entity) -> void:
	if e.move_type == "H":
		StateRunner.change_state(e, 5050 if e.ghv.fallflag or e.state_type == "L" or not e.alive() else 5040, -1, 0, e.char_data)
	else:
		StateRunner.change_state(e, 50, -1, 1, e.char_data)


func _fly(e: Entity, p: Place, to: Vector2) -> void:
	var height := absf(e.size_height[0]) * e.local_scale
	if to.y < p.at.y:
		var hit := _ray(Vector2(to.x, p.at.y - height), Vector2(to.x, to.y - height), SOLID)
		if not hit.is_empty():
			to.y = hit["position"].y / PIXELS + height
			e.set_pos_y(to.y / e.local_scale, true)
			e.vel.y = maxf(e.vel.y, 0.0)
	var ground := e.ground_y * e.local_scale
	var slope := absf(to.x - p.at.x) + 1.0
	if p.passed:
		var same := _floor(to.x, ground - slope, ground + slope)
		if not is_nan(same): # still under it, or back at it
			_set_ground(e, same)
			p.passed = e.pos.y > e.ground_y
			return
		p.passed = false # past its edge
		_set_ground(e, _below(to))
		return
	var crossed := _crossed(p.at, to, slope)
	if not is_nan(crossed):
		_set_ground(e, crossed)
		p.passed = e.pos.y > e.ground_y
	elif rule == Rule.BELOW or to.y >= ground:
		_set_ground(e, _below(to))


func _set_ground(e: Entity, y: float) -> void:
	e.ground_y = roundf(y / e.local_scale * GRID) / GRID + 0.0 # no -0, which a ray gives for a floor at 0


# How far along it may go: rays from its axis to the side it moves to, from its feet to its head, or from a step above them for one
# who stands; under a surface it has passed, from that surface up, for the next block of the same floor is no wall. It is never pushed
# out of anything. In the air the first ray must be at the feet: one a step higher goes over the corner of a ledge it falls beside.
func _past_walls(e: Entity, p: Place, x: float, lowest: float) -> float:
	var way := signf(x - p.at.x)
	if way == 0.0:
		return x
	var feet := minf(p.at.y, e.ground_y * e.local_scale) if p.passed else p.at.y
	var height := absf(e.size_height[0]) * e.local_scale
	var up := lowest
	while true:
		var hit := _ray(Vector2(p.at.x, feet - up), Vector2(x + way * HALF_WIDTH, feet - up), SOLID)
		if not hit.is_empty() and absf(hit["normal"].x) > STEEP:
			var limit: float = hit["position"].x / PIXELS - way * HALF_WIDTH
			x = maxf(p.at.x, minf(x, limit)) if way > 0 else minf(p.at.x, maxf(x, limit))
		if up >= height:
			return x
		up = minf(up + RAY_SPACE, height)
	return x


# The highest surface from one height down to another at x, NAN for none. A shape the ray starts inside of gives none.
func _floor(x: float, from_y: float, to_y: float) -> float:
	var hit := _ray(Vector2(x, from_y), Vector2(x, to_y), FLOORS)
	return NAN if hit.is_empty() else hit["position"].y / PIXELS


# The nearest surface at or under the feet, else the level's bottom
func _below(feet: Vector2) -> float:
	var y := _floor(feet.x, feet.y - 0.01, bottom)
	return bottom if is_nan(y) else y


# The highest surface that the feet were above at from and are under at to, NAN for none
func _crossed(from: Vector2, to: Vector2, slope: float) -> float:
	var y := minf(from.y, to.y) - slope
	while y < to.y:
		var hit := _ray(Vector2(to.x, y), to, FLOORS)
		if hit.is_empty():
			return NAN
		var at: Vector2 = hit["position"] / PIXELS
		if (from - at).dot(hit["normal"]) >= -0.01 and at.y < to.y:
			return at.y
		y = at.y + 0.01
	return NAN


# The place nearest to x, coming from one that has a floor, that still has it; NAN when it starts with none
func _last_floor(from_x: float, x: float, ground: float) -> float:
	if is_nan(_floor(from_x, ground - STEP, ground + STEP)):
		return NAN
	for i in 6:
		var middle := (from_x + x) / 2.0
		if is_nan(_floor(middle, ground - STEP, ground + STEP)):
			x = middle
		else:
			from_x = middle
	return from_x


func _ray(from: Vector2, to: Vector2, layers: int) -> Dictionary:
	asked += 1
	return space.intersect_ray(PhysicsRayQueryParameters2D.create(from * PIXELS, to * PIXELS, layers))
