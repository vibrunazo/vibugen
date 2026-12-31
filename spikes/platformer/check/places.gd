# A place taken from another's (README.md, "A place taken from another's"), asked of the level directly: he is given the two values and the one they
# come from, as a PosSet gives them, and then moves. Places in units, 3 of Godot's pixels each. Through the kit's scratch runner:
#   check/places.gd        prints "PLACE <case>: as expected", or what is not, for each
extends SceneTree

const Support = preload("res://vibugen_runtime/core/support.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const LEDGE := -181 / 3.0 # the lower ledge's height
const FAR := -20.0 # the far floor's
const PLATFORM := -200 / 3.0 # and the platform's
# each: where he is, where the other one is, what the state adds to its place, and what is expected: where he ends, and his ground. above: something solid put there, over the ceiling; falls: the other
# one has come down to there from above in one tick, through a surface; half: its units are half the size
const CASES := {
	"higher ground, a wall between": {"he": Vector2(0, 0), "other": Vector2(150, LEDGE), "ends": Vector2(150, LEDGE), "ground": LEDGE},
	"a wall in the way": {"he": Vector2(150, LEDGE), "other": Vector2(60, 0), "add": Vector2(60, 0), "ends": Vector2(90, 0), "ground": 0.0},
	"a ceiling in the way": {"he": Vector2(650, FAR), "other": Vector2(715, FAR), "add": Vector2(0, -60), "ends": Vector2(715, -50), "ground": FAR},
	"the ceiling in his head": {"he": Vector2(650, FAR), "other": Vector2(715, -70), "ends": Vector2(715, -70), "ground": FAR},
	"and further up": {"he": Vector2(650, FAR), "other": Vector2(715, -70), "add": Vector2(0, -30), "ends": Vector2(715, -70), "ground": FAR},
	"and past it": {"he": Vector2(650, FAR), "other": Vector2(715, -70), "add": Vector2(0, -100), "ends": Vector2(715, -70), "ground": FAR},
	"and past it into another": {"above": Rect2(690, -175, 50, 20), "he": Vector2(650, FAR), "other": Vector2(715, -70), "add": Vector2(0, -100), "ends": Vector2(715, -70), "ground": FAR},
	"off the ledge": {"he": Vector2(0, 0), "other": Vector2(110, LEDGE), "add": Vector2(-40, -10), "ends": Vector2(70, LEDGE - 10), "ground": 0.0},
	"landing on a platform": {"he": Vector2(360, 0), "other": Vector2(420, PLATFORM + 2), "falls": 4.0, "ends": Vector2(420, PLATFORM + 2), "ground": PLATFORM},
	"landing on a ledge": {"he": Vector2(0, 0), "other": Vector2(150, LEDGE + 2), "falls": 4.0, "ends": Vector2(150, LEDGE + 2), "ground": LEDGE},
	"in other units": {"he": Vector2(0, 0), "other": Vector2(150, LEDGE), "half": true, "ends": Vector2(150, LEDGE), "ground": LEDGE},
	"over a gap": {"he": Vector2(400, 0), "other": Vector2(540, -40), "ends": Vector2(540, -40), "ground": 300.0},
}

# He follows, tick after tick, to 490, -40 over the floor and then to two places over the pit; then what a tick by hand does, 3 along with his speed.
# same, before: his own state's place in the last of those ticks, after the following or before it, and stops, where that tick leaves him if not there; walks: how far he goes by himself first; next: in the tick after, when he does not follow
const FOLLOWS := {
	"then nothing": {"ends": Vector2(490, -40)},
	"then his own place in the same tick": {"same": Vector2(450, -30), "ends": Vector2(453, -30)},
	"his own place before it": {"before": Vector2(450, -30), "ends": Vector2(490, -40)},
	"then his own place in the next": {"next": Vector2(450, -30), "ends": Vector2(453, -30)},
	"held in a pause": {"held": "pause_bool", "ends": Vector2(490, -40)},
	"held by a hit": {"held": "hit_pause_time", "ends": Vector2(490, -40)},
	"from the first tick on": {"follows": [Vector2(540, 100), Vector2(540, 200)], "ends": Vector2(480, 0)},
	"once": {"follows": [Vector2(540, 200)], "ends": Vector2(543, 200), "ground": 300.0},
	"then his own place in the same tick, past a wall": {"same": Vector2(90, -30), "stops": Vector2(1030 / 3.0, -30), "ends": Vector2(1039 / 3.0, -30)},
	"from the first tick on, after a walk": {"walks": 6.0, "follows": [Vector2(540, 100), Vector2(540, 200)], "ends": Vector2(486, 0)},
	"from over a ledge": {"follows": [Vector2(150, LEDGE - 20), Vector2(540, 100), Vector2(540, 200)], "ends": Vector2(150, LEDGE - 20), "ground": LEDGE},
	"from over a ledge, then his own place in the same tick": {"follows": [Vector2(150, LEDGE - 20), Vector2(540, 100), Vector2(540, 200)], "same": Vector2(150, -30),
			"stops": Vector2(150, LEDGE - 30), "ends": Vector2(153, LEDGE - 30), "ground": LEDGE},
}

var he
var other
var _said := 0
var _wrong := 0


func _initialize() -> void:
	_play.call_deferred()


func _says(what: String, good: bool, wrong := "") -> void:
	_said += 1
	_wrong += int(not good)
	print("PLACE %s: %s" % [what, "as expected" if good else "WRONG: " + wrong])


func _tick(level) -> void:
	level.world.ticks += 1


func _follow() -> void:
	he.pos_set_x(other.pos_x_of(he))
	he.pos_set_y_by(Support.f32((other.pos.y - other.ground_y) * other.local_scale / he.local_scale), other)


func _goes(to: Vector2) -> void: # his state's own PosSet, its height from the ground he has
	he.set_pos_x(to.x / he.local_scale, true)
	he.pos_set_y(to.y / he.local_scale)


func _moves(around) -> void:
	around.moved(he)
	around.bound(he)


func _at(e) -> Vector2:
	return Vector2(e.pos.x, e.pos.y) * e.local_scale


func _play() -> void:
	var level = load("res://level/level.tscn").instantiate()
	level.still = true # and so without its lift, which would be in the pit
	level.empty = true
	root.add_child(level)
	for i in 3:
		await physics_frame
	level.set_physics_process(false)
	var around = level.environment
	he = level.hero
	other = level.world.players[1]
	for name: String in CASES:
		var case: Dictionary = CASES[name]
		for e in [he, other]:
			e.state_type = "A"
			e.vel = Vector3.ZERO
		var above := StaticBody2D.new()
		if case.has("above"):
			var shape := CollisionShape2D.new()
			shape.shape = RectangleShape2D.new()
			shape.shape.size = case["above"].size * 3
			above.position = case["above"].get_center() * 3
			above.add_child(shape)
			level.add_child(above)
			await physics_frame
			await physics_frame
		other.local_scale = he.local_scale * (0.5 if case.has("half") else 1.0)
		around.put(he, case["he"])
		around.put(other, case["other"] - Vector2(0, case.get("falls", 0.0)))
		if case.has("falls"):
			other.set_pos_y(case["other"].y / other.local_scale, true)
			around.moved(other)
		var add: Vector2 = case.get("add", Vector2.ZERO)
		he.pos_set_x(Support.f32(other.pos_x_of(he) + add.x))
		he.pos_set_y_by(Support.f32((other.pos.y - other.ground_y) * other.local_scale / he.local_scale + add.y), other)
		around.moved(he)
		var ends := _at(he)
		var ground: float = he.ground_y * he.local_scale
		var good: bool = ends.distance_to(case["ends"]) < 0.02 and absf(ground - case["ground"]) < 0.02 and he.state_no == 0
		_says(name, good, "at %s on %s, not %s on %s" % [ends, ground, case["ends"], case["ground"]])
		above.free()
	# And with nobody else in it: an attack that goes on in the air over a ledge comes under the floor in the tick its state is of the ground again.
	# The ground is that floor's top, which nothing sees from inside it
	around.put(he, Vector2(90, 0))
	he.set_pos_y(-2.5 / he.local_scale, true)
	around.moved(he)
	around._places[he.id].carried = true
	he.state_type = "S"
	he.set_pos_y(2.5 / he.local_scale, true)
	around.moved(he)
	var good: bool = he.ground_y == 0.0 and he.state_no == 50
	_says("under the floor as he falls", good, "on %s in state %d, not on 0 in state 50" % [he.ground_y * he.local_scale, he.state_no])
	var under := Vector2(715, -99) # the look for a floor begins 1 above his feet: on the ceiling's underside
	_says("just under a ceiling", is_nan(around._crossed(under, under, 1.0)), "he has come down on %s" % around._crossed(under, under, 1.0))
	# A jump with something between his feet and his head: a platform he passes from below, and a ledge beside him
	for from: Vector2 in [Vector2(420, -50), Vector2(90, -30)]:
		around.put(he, from)
		he.state_type = "A"
		he.vel = Vector3(0, -10 / he.local_scale, 0)
		he.set_pos_y((from.y - 10) / he.local_scale, true)
		around.moved(he)
		_says("a jump at %d" % int(from.x), _at(he).distance_to(from - Vector2(0, 10)) < 0.02 and he.vel.y < 0 and he.ground_y == 0.0)
	he.vel = Vector3.ZERO
	# He follows another over nothing, two ticks and more. The last place he followed to with ground under it is at 490, -40
	for name: String in FOLLOWS:
		var case: Dictionary = FOLLOWS[name]
		he.state_type = "A"
		around.put(he, Vector2(480, 0))
		if case.has("walks"):
			_tick(level)
			he.set_pos_x((480 + case["walks"]) / he.local_scale)
			_moves(around)
		var ticks: Array = case.get("follows", [Vector2(490, -40), Vector2(540, 100), Vector2(540, 200)])
		for place: Vector2 in ticks:
			_tick(level)
			around.put(other, place)
			_follow()
			if place != ticks[-1]:
				_moves(around)
		var right := _at(he).distance_to(ticks[-1]) < 0.02
		if case.has("same"): # his own state puts him somewhere after it, in the same tick; or before it, which changes nothing
			_goes(case["same"])
		elif case.has("before"):
			_goes(case["before"])
			_follow()
		_moves(around)
		right = right and _at(he).distance_to(case.get("stops", case["same"]) if case.has("same") else ticks[-1]) < 0.02
		right = right and absf((he.pos.y - he.ground_y) * he.local_scale - (case["same"].y if case.has("same") else ticks[-1].y - 300)) < 0.02 # what his Pos y says
		if case.has("held"): # nothing of his state runs, and the level is asked where he is all the same
			for i in 5:
				_tick(level)
				he.set(case["held"], true if case["held"] == "pause_bool" else 9)
				StateRunner.action_run(he)
				right = right and _at(he).distance_to(ticks[-1]) < 0.02
				he.set(case["held"], false if case["held"] == "pause_bool" else 0)
			_tick(level) # and he follows on, by the first tick he runs in
			around.put(other, Vector2(540, 220))
			_follow()
			_moves(around)
			right = right and _at(he).distance_to(Vector2(540, 220)) < 0.02
		_tick(level)
		if case.has("next"):
			_goes(case["next"])
		he.set_pos_x(he.pos.x + 3 / he.local_scale) # what his speed does in a tick
		around.moved(he)
		around.bound(he)
		var ground: float = he.ground_y * he.local_scale
		right = right and _at(he).distance_to(case["ends"]) < 0.02 and absf(ground - case.get("ground", 0.0)) < 0.02
		_says("over nothing, %s" % name, right, "at %s on %s, not %s on %s" % [_at(he), ground, case["ends"], case.get("ground", 0.0)])
	print("%d of %d places as expected" % [_said - _wrong, _said])
	quit(int(_wrong > 0))
