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


const PIXELS := 3.0 # Godot's, to a unit
const FLOORS := 0b11 # the layers a floor may be on: 1 solid, 2 platforms passed from below
const SOLID := 0b01
const STEP := 8.0 # one who stands follows a floor this much higher or lower
const HALF_WIDTH := 10.0 # how near a wall the axis may come; a plain body has its own
const BESIDE := 0.5 # Godot leaves a body this near a floor, or nearer
const RAY_SPACE := 10.0 # between the rays for walls: a shelf thinner than this can pass between two of them
const GRID := 256.0 # a height is a whole number of these parts of the character's unit (README.md: it lands on the same tick)
const STEEP := 0.7 # a surface whose normal is more level than this is a wall

var space: PhysicsDirectSpaceState2D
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

## Whether a pause holds the tick that runs, or the last one that ran.
var holds := false
var _clock := 0 # the ticks the movers have gone
var _from := {} # by mover, where it began
## The stand-ins of the plain bodies, by entity id
var stand_ins := {}

var _places := {} # by entity id, where the level last accepted it, and whether it is under a surface it has passed
var _stands_by := {} # by a helper's id, whose place it has taken


class Place:
	var at := Vector2.ZERO
	var passed := false
	var carried := false # over a ledge in an attack that goes on in the air
	var held := false # in another's states, or bound to one: those say what it does over a ledge
	var free := false # a plain body that moves itself (stand_in.gd)
	var half_width := HALF_WIDTH
	var last := Vector2.ZERO # where he last had ground under him, and that ground
	var last_ground := 0.0
	var follows := 0 # the ticks in a row that a state has taken his place from another's, and the last of them
	var followed := -1
	var over_nothing := false # and that one is where no ground is
	var placed := false # there: his own state has set his height since


## Puts an entity on a place at once, with whatever floor is there or below.
func put(e: Entity, at: Vector2) -> void:
	var p := Place.new()
	p.at = at
	if stand_ins.has(e.id):
		p.half_width = stand_ins[e.id].half_width
	_places[e.id] = p
	e.set_pos_x(at.x / e.local_scale, true)
	e.set_pos_y(at.y / e.local_scale, true)
	var floor_y := _floor(at.x, at.y - STEP, at.y + STEP)
	if is_nan(floor_y):
		_set_ground(e, _below(at))
	else:
		_set_ground(e, floor_y)
		e.set_pos_y(e.ground_y, true)
	p.last = _place_of(e)
	p.last_ground = e.ground_y * e.local_scale


## Puts the stand-in of a body that moves itself where the body is. A body that stands on a slope does so with a corner, and its middle is
## over the floor: the stand-in is on the floor there, as a character would be. One that has nothing below its middle, half over a ledge,
## stands at its own height.
func put_free(e: Entity, at: Vector2, stands: bool) -> void:
	put(e, at)
	_places[e.id].free = true
	if stands:
		var half: float = _places[e.id].half_width
		var floor_y := _floor(at.x, at.y - BESIDE, at.y + maxf(half, BESIDE))
		_set_ground(e, at.y if is_nan(floor_y) else floor_y)
		e.set_pos_y(e.ground_y, true)
	else:
		e.set_pos_y(at.y / e.local_scale, true)
		_set_ground(e, _below(at))


## How far above its own ground the body of a stand-in lies that stands: on a slope its upper corner is on the floor, not its middle
func rise(e: Entity) -> float:
	if e.state_type == "A" or e.pos.y != e.ground_y:
		return 0.0
	var at := _place_of(e)
	var half: float = _places[e.id].half_width
	var top := at.y
	for corner: float in [at.x - half, at.x + half]:
		var floor_y := _floor(corner, at.y - half, at.y)
		if not is_nan(floor_y):
			top = minf(top, floor_y)
	return at.y - top


## From here on the level moves it.
func take(e: Entity) -> void:
	_places[e.id].free = false


## It is in the level no more, and a helper that stood by it ends.
func forget(e: Entity) -> void:
	_places.erase(e.id)
	stand_ins.erase(e.id)
	for id: int in _stands_by.keys():
		if _stands_by[id] == e.id:
			_stands_by.erase(id)
			var h: Entity = e.world.entity_by_id(id)
			if h != null:
				h.destroy_self()


## The level begins again, in a new world, which gives the same ids again.
func begin() -> void:
	_places.clear()
	stand_ins.clear()
	_stands_by.clear()


## Once at the start of each of the world's ticks. No round here: the fight goes on from the first tick, with no timer and no end. What
## moves in the level moves here, and stands still with the world in a pause; so does a body that moves itself.
func step_round(world) -> void:
	world.enemy_near_changed = true # who counts goes by height and life too (enemies), and the world drops its lists only for a move along
	holds = held(world)
	if not holds and not movers_by_frame:
		step_movers(world)


## Whether a pause holds the world's next tick, as it is known between two: in step_round that is the one that begins, for the world settles
## it right after (World.step_pauses).
static func held(world) -> bool:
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
			if p == null or p.free:
				continue
			if _rests(e):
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


## A helper is a part of a move, or is held to somebody: it goes through everything, and its ground is that of whoever it is made by, held to or
## placed by.
func moved(e) -> void:
	if e.helper_index == 0:
		_resolve(e, true)


func bound(e) -> void:
	if e.helper_index != 0:
		return
	_resolve(e, false)
	if stand_ins.has(e.id):
		stand_ins[e.id].turned()


## A state takes his place from another's: he is first where that one is, on its ground, and under the surface it has passed if it is. From there
## he goes to the place the state gives as in any move, so what stands between the two of them stops nobody.
## Over nothing, one who follows that one tick after tick goes with it, and goes on from the last ground he had (places_itself, _resolve).
func placed_by(e, other) -> float:
	if e.helper_index != 0:
		_stands_by[e.id] = other.id
		_set_ground(e, other.ground_y * other.local_scale)
		return e.ground_y
	var p: Place = _places.get(e.id)
	var o: Place = _places.get(other.id)
	if p == null or o == null:
		return super(e, other)
	var ground: float = other.ground_y * other.local_scale
	if p.followed != e.world.ticks:
		p.followed = e.world.ticks
		p.follows += 1
	p.at = _place_of(other)
	p.passed = o.passed
	p.over_nothing = p.follows > 1 and ground >= bottom
	p.placed = false
	_set_ground(e, ground)
	return e.ground_y


## A height of his own, for one who has followed another over nothing, is over the last ground he had.
func places_itself(e) -> void:
	var p: Place = _places.get(e.id)
	if p != null and p.over_nothing:
		p.placed = true
		_set_ground(e, p.last_ground)


## A plain body turns by itself, or not at all
func turn(e) -> void:
	if not stand_ins.has(e.id):
		super(e)


## One whom a person moves faces the side that is held, not P2: on the ground, and in an attack in the air that begins with facep2.
func faces_away(e) -> bool:
	if e.player_no not in by_key or e.helper_index != 0:
		return super(e)
	var held: int = e.input_held
	var way := int(held & CommandList.HELD_R != 0) - int(held & CommandList.HELD_L != 0)
	return not keep_facing and way == -int(e.facing)


## The nearest first, by its place along the level alone, so one on another floor, or far off, must not be among them. A helper counts from where
## its player stands, so both find the same one; with nobody in reach it takes the nearest that is not, for a move may hit him; and one that
## stands by somebody finds him first, wherever he is and dead too.
func enemies(e, all: Array, _for_p2: bool) -> Array:
	var at := _place_of(e.root_or_self())
	var by: int = _stands_by.get(e.id, -1)
	var found := all.filter(func(o) -> bool:
		var d: Vector2 = (_place_of(o) - at).abs()
		return o.id == by or o.alive() and o.life > 0 and d.x <= reach.x and d.y <= reach.y)
	if found.is_empty() and e.helper_index != 0:
		found = all.filter(func(o) -> bool: return o.alive() and o.life > 0)
	var far := func(o) -> float: return -1.0 if o.id == by else absf(_place_of(o).x - at.x)
	found.sort_custom(func(a, b) -> bool: return far.call(a) < far.call(b) or far.call(a) == far.call(b) and a.id < b.id)
	return found


# On the ground: a move that comes down on it and ends there, as Bola's stamp, may be of the air to its last tick
static func _rests(e) -> bool:
	return e.pos.y == e.ground_y and (e.state_type != "A" or e.vel.y == 0.0)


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
	if p.free: # its body moves it: pushed by somebody, it is stopped by a wall as they are
		e.set_pos_x(_past_walls(e, p, to.x, STEP) / e.local_scale, true)
		p.at = _place_of(e)
		return
	if e.state_owner != e.char_data or e.bind_to_id >= 0:
		p.held = true
		p.carried = false
	elif own and p.held: # let go, in a state of its own: one that stands where no floor is would stand there for ever
		p.held = false
		if e.state_type != "A" and e.pos.y < e.ground_y:
			_walk_off(e, p)
	if own and p.followed != e.world.ticks:
		p.follows = 0
	if p.over_nothing:
		if not own or p.follows > 0 and not p.placed:
			return
		p.follows = 0
		p.over_nothing = false # he goes on from the last ground he had: to where his state puts him, else he is there
		p.passed = false
		p.at = p.last
		_set_ground(e, p.last_ground)
		if not p.placed:
			to = p.last
			e.set_pos_x(to.x / e.local_scale, true)
			e.set_pos_y(to.y / e.local_scale, true)
	var standing := _rests(e)
	var x := _past_walls(e, p, to.x, STEP if standing else 0.1)
	if x != to.x:
		to.x = x
		e.set_pos_x(x / e.local_scale, true)
	if standing:
		_stand(e, p, to, own)
	else:
		_fly(e, p, to)
		if p.carried and e.state_type != "A": # its state, or the next one, is of the ground: another attack goes on, else it falls
			_walk_off(e, p)
	p.at = _place_of(e)
	if e.ground_y * e.local_scale < bottom:
		p.last = p.at
		p.last_ground = e.ground_y * e.local_scale


func _stand(e: Entity, p: Place, to: Vector2, own: bool) -> void:
	p.passed = false
	p.carried = false
	var ground := e.ground_y * e.local_scale
	var here := _along(p.at.x, to.x, ground)
	if not is_nan(here):
		_set_ground(e, here)
		if e.pos.y != e.ground_y:
			e.set_pos_y(e.ground_y, true)
	elif own and not p.held:
		_walk_off(e, p)
	# else it was pushed off, and stands on nothing until its own turn, which walks it off; or it is held, and stands on nothing until it is let go


# The floor under one who stands, after a move along, NAN for none. A long slide follows it in steps, for it goes up or down a slope by more than
# one; over a gap it stays as high as it was, and only where he ends counts
func _along(from: float, x: float, ground: float) -> float:
	var y := ground
	for i in int(absf(x - from) / STEP):
		var here := _floor(move_toward(from, x, (i + 1) * STEP), y - STEP, y + STEP)
		if not is_nan(here):
			y = here
	return _floor(x, y - STEP, y + STEP)


# Off a ledge: an attack goes on, in the air; hit, into its own fall; else into the falling half of its own jump. The ground is the one below at once,
# or it would still rest on the old one
func _walk_off(e: Entity, p: Place) -> void:
	_set_ground(e, _below(_place_of(e)))
	p.carried = e.move_type == "A" and not e.ctrl
	if p.carried:
		e.state_type = "A" # as StateTypeSet does: it falls, it is hit as one in the air, and it lands as an attack in the air does
		e.physics = "A"
	elif e.move_type == "H":
		StateRunner.change_state(e, 5050 if e.ghv.fallflag or e.state_type == "L" or not e.alive() else 5040, -1, 0, e.char_data)
	else:
		StateRunner.change_state(e, 50, -1, 1, e.char_data)


func _fly(e: Entity, p: Place, to: Vector2) -> void:
	var height := absf(e.size_height[0]) * e.local_scale
	if to.y < p.at.y:
		var head := Vector2(to.x, p.at.y - height)
		var inside := _solid(head) # put where another is, he may have his head in it already, and then goes no higher
		var hit := _ray(head, Vector2(to.x, to.y - height), SOLID)
		if inside or not hit.is_empty():
			to.y = p.at.y if inside else hit["position"].y / PIXELS + height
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
	else:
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
		var hit := _ray(Vector2(p.at.x, feet - up), Vector2(x + way * p.half_width, feet - up), SOLID)
		if not hit.is_empty() and absf(hit["normal"].x) > STEEP:
			var limit: float = hit["position"].x / PIXELS - way * p.half_width
			x = maxf(p.at.x, minf(x, limit)) if way > 0 else minf(p.at.x, maxf(x, limit))
		if up >= height:
			return x
		up = minf(up + RAY_SPACE, height)
	return x


# The highest surface from one height down to another at x, NAN for none. A shape the ray starts inside of gives none.
func _floor(x: float, from_y: float, to_y: float) -> float:
	var hit := _ray(Vector2(x, from_y), Vector2(x, to_y), FLOORS)
	return NAN if hit.is_empty() else hit["position"].y / PIXELS


# The nearest surface at or under the feet, else the level's bottom. A state may have put them inside something solid, which a ray from there does
# not see: then its top
func _below(feet: Vector2) -> float:
	var y := _floor(feet.x, feet.y - 0.01, bottom)
	var top := feet.y
	while is_nan(y) and top > feet.y - 1000.0 and _solid(Vector2(feet.x, top)):
		top -= STEP
	if top < feet.y:
		y = _floor(feet.x, top, feet.y)
	return bottom if is_nan(y) else y


func _solid(at: Vector2) -> bool:
	var q := PhysicsPointQueryParameters2D.new()
	q.collision_mask = SOLID
	q.position = at * PIXELS
	return not space.intersect_point(q, 1).is_empty()


# The highest surface that the feet were above at from and are under at to, NAN for none
func _crossed(from: Vector2, to: Vector2, slope: float) -> float:
	var y := minf(from.y, to.y) - slope
	while y < to.y:
		var hit := _ray(Vector2(to.x, y), to, FLOORS)
		if hit.is_empty():
			return NAN
		var at: Vector2 = hit["position"] / PIXELS
		if hit["normal"].y < 0.0 and (from - at).dot(hit["normal"]) >= -0.01 and at.y < to.y: # a ray that begins on an underside finds that, with no normal
			return at.y
		y = at.y + 0.01
	return NAN


func _ray(from: Vector2, to: Vector2, layers: int) -> Dictionary:
	asked += 1
	return space.intersect_ray(PhysicsRayQueryParameters2D.create(from * PIXELS, to * PIXELS, layers))
