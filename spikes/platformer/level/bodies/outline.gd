# A plain body's shape as a polygon, and as the upright boxes a character's attack is checked against. Written for vibugen's platformer spike.

const ROUND := 24 # the corners a round shape gets


## A body's shapes as polygons, in the body's place: to draw them
static func of(body: Node2D) -> Array[PackedVector2Array]:
	var out: Array[PackedVector2Array] = []
	for node: Node in body.get_children():
		var points := PackedVector2Array()
		if node is CollisionPolygon2D:
			points = node.polygon
		elif node is CollisionShape2D:
			points = _corners(node.shape)
		if not points.is_empty():
			out.append(node.global_transform * points)
	return out


static func _corners(shape: Shape2D) -> PackedVector2Array:
	var points := PackedVector2Array()
	if shape is RectangleShape2D:
		var half: Vector2 = shape.size / 2.0
		return [-half, Vector2(half.x, -half.y), half, Vector2(-half.x, half.y)]
	if shape is ConvexPolygonShape2D:
		return shape.points
	var up := 0.0 # a capsule's middle part
	if shape is CapsuleShape2D:
		up = shape.height / 2.0 - shape.radius
	elif not shape is CircleShape2D:
		push_error("outline: no polygon for a %s" % shape.get_class())
		return points
	for i in ROUND + 2 * int(up > 0): # the ends' two corners twice, once up and once down
		var turn := i - int(up > 0 and i > ROUND / 2)
		var at: Vector2 = Vector2.RIGHT.rotated(TAU * turn / ROUND) * shape.radius
		points.append(at + Vector2(0, up if i <= ROUND / 2 else -up))
	return points


## The upright boxes that cover the polygons, in so many rows of one height, each as wide as the widest place in its row: nothing of the
## body is missed, and its corners are hit a little outside it
static func boxes(polygons: Array[PackedVector2Array], rows: int) -> Array[Rect2]:
	var top := INF
	var bottom := -INF
	for polygon in polygons:
		for at in polygon:
			top = minf(top, at.y)
			bottom = maxf(bottom, at.y)
	var out: Array[Rect2] = []
	for polygon in polygons:
		for row in rows:
			var from := lerpf(top, bottom, float(row) / rows)
			var to := lerpf(top, bottom, float(row + 1) / rows)
			var left := INF
			var right := -INF
			for i in polygon.size():
				var a := polygon[i]
				var b := polygon[(i + 1) % polygon.size()]
				for at: Vector2 in [a, _at_height(a, b, from), _at_height(a, b, to)]:
					if at.y >= from - 1e-6 and at.y <= to + 1e-6:
						left = minf(left, at.x)
						right = maxf(right, at.x)
			if left < right:
				out.append(Rect2(left, from, right - left, to - from))
	return out


# Where the side from a to b is at a height, or a if it does not get there
static func _at_height(a: Vector2, b: Vector2, y: float) -> Vector2:
	if a.y == b.y or (y - a.y) * (y - b.y) > 0:
		return a
	return Vector2(lerpf(a.x, b.x, (y - a.y) / (b.y - a.y)), y)
