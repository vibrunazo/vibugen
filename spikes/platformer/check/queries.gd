# The three ways to ask the level (README.md, "Three ways to ask the level"): the same questions by a ray, by a box that is moved, and by a body's own
# move, against bodies made here. Places in units, 3 pixels each. "cost" as an argument times them too. Through the kit's scratch runner.
extends SceneTree

const PIXELS := 3.0
const HALF := 10.0
const HEIGHT := 50.0

var _space: PhysicsDirectSpaceState2D
var _body := CharacterBody2D.new()
var _box := RectangleShape2D.new()
var _frames := 0


func _initialize() -> void:
	_box.size = Vector2(2 * HALF, HEIGHT) * PIXELS
	var shape := CollisionShape2D.new()
	shape.shape = _box
	shape.position.y = -HEIGHT / 2 * PIXELS
	_body.add_child(shape)
	_body.collision_layer = 0
	root.add_child(_body)
	_block(Rect2(0, -181 / 3.0, 100, 60)) # the ledge
	_block(Rect2(1000, -16, 30, 4)) # the shelf: 12 to 16 over the feet
	_block(Rect2(2000, -30, 100, 5), true) # the platform one passes from below
	_block(Rect2(3000, -100, 50, 100)) # the wall he starts in
	var slope := CollisionPolygon2D.new()
	slope.polygon = PackedVector2Array([Vector2(4000, 0) * PIXELS, Vector2(4200, -80) * PIXELS, Vector2(4200, 0) * PIXELS])
	var under := StaticBody2D.new()
	under.add_child(slope)
	root.add_child(under)


func _block(r: Rect2, one_way := false) -> void:
	var shape := CollisionShape2D.new()
	shape.shape = RectangleShape2D.new()
	shape.shape.size = r.size * PIXELS
	shape.one_way_collision = one_way
	var body := StaticBody2D.new()
	body.position = r.get_center() * PIXELS
	body.add_child(shape)
	root.add_child(body)


func _physics_process(_delta: float) -> bool:
	_frames += 1
	if _frames < 3:
		return false
	_space = root.world_2d.direct_space_state
	_all("the ledge's height, at 50 from 20 over it", Vector2(50, -181 / 3.0 - 20), Vector2(0, 40), Vector2(0, 20))
	_all("the slope's height, at 4100 from 20 over it", Vector2(4100, -60), Vector2(0, 40), Vector2(0, 20))
	_all("under his axis 1 past the ledge", Vector2(101, -181 / 3.0 - 20), Vector2(0, 40), Vector2(0, 40))
	_all("along into the shelf, from 30 before it", Vector2(970, 0), Vector2(40, 0), Vector2(20, 0))
	_all("up through the platform", Vector2(2050, 30), Vector2(0, -70), Vector2(0, -70))
	_all("along from inside the wall", Vector2(3005, -10), Vector2(-20, 0), Vector2(-20, 0))
	_all("back at the ledge, his axis 5 beside it", Vector2(105, -20), Vector2(-20, 0), Vector2(0, 0))
	if "cost" in OS.get_cmdline_user_args():
		_cost()
	quit(0)
	return false


# What each way says of a move from a place: how far it may go
func _all(what: String, at: Vector2, by: Vector2, right: Vector2) -> void:
	var ray := by
	if by.y != 0: # floors: one ray at the axis; the feet's way
		ray = _ray(at, by)
	else: # walls: the level's rays, from the feet to the head
		for up in [0.1, 10.1, 20.1, 30.1, 40.1, 50.0]:
			var way := signf(by.x) * HALF
			var r := _ray(at - Vector2(0, up), by + Vector2(way, 0)) - Vector2(way, 0)
			if r.x * way < 0: # nearer than his half width already
				r.x = 0
			if absf(r.x) < absf(ray.x):
				ray = r
	print("%s: right %s, ray %s, box %s, body %s" % [what, _far(right), _far(ray), _far(_cast(at, by)), _far(_test(at, by))])


static func _far(v: Vector2) -> String:
	return "%.4f" % (v.y if v.x == 0 else v.x) if v.x == 0 or v.y == 0 else "(%.4f, %.4f)" % [v.x, v.y]


func _ray(at: Vector2, by: Vector2) -> Vector2:
	var hit := _space.intersect_ray(PhysicsRayQueryParameters2D.create(at * PIXELS, (at + by) * PIXELS, 1))
	return by if hit.is_empty() else hit["position"] / PIXELS - at


func _cast(at: Vector2, by: Vector2) -> Vector2:
	var q := PhysicsShapeQueryParameters2D.new()
	q.shape = _box
	q.transform = Transform2D(0, (at - Vector2(0, HEIGHT / 2)) * PIXELS)
	q.motion = by * PIXELS
	return by * _space.cast_motion(q)[0]


func _test(at: Vector2, by: Vector2) -> Vector2:
	var q := PhysicsTestMotionParameters2D.new()
	q.from = Transform2D(0, at * PIXELS)
	q.motion = by * PIXELS
	var result := PhysicsTestMotionResult2D.new()
	PhysicsServer2D.body_test_motion(_body.get_rid(), q, result)
	return result.get_travel() / PIXELS


func _cost() -> void:
	const N := 50000
	for way: Array in [["ray", _ray], ["box", _cast], ["body", _test]]:
		var best := INF
		for i in 5:
			var start := Time.get_ticks_usec()
			for j in N:
				way[1].call(Vector2(50, -181 / 3.0 - 20), Vector2(0, 40))
			best = minf(best, float(Time.get_ticks_usec() - start) / N)
		print("cost of one %s: %.3f us" % [way[0], best])
