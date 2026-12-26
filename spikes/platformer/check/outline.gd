# How much of what is around a round or a turned body its upright boxes add to it (README.md, "Plain bodies"): the area, the farthest place outside the
# shape that is still in a box, and, of every place in whole units along the floor from which one of Bola's attacks reaches the boxes, those from which it does
# not reach the shape. Through the kit's scratch runner.
extends SceneTree

const Outline = preload("res://level/bodies/outline.gd")


func _process(_delta: float) -> bool:
	var anims = load("res://chars/bola/data/animations.tres")
	var bytes: PackedByteArray = anims.clsn1.to_byte_array()
	var bits := bytes.to_float32_array()
	var attacks := {}
	for i in anims.numbers.size():
		if anims.numbers[i] >= 200 and anims.numbers[i] < 700:
			for k in range(anims.clsn1_first[anims.first[i]], anims.clsn1_first[anims.first[i + 1]]):
				attacks[Rect2(bits[4 * k], bits[4 * k + 1], bits[4 * k + 2] - bits[4 * k], bits[4 * k + 3] - bits[4 * k + 1])] = true
	print("%d different attack boxes" % attacks.size())
	for kind: String in ["ball", "turned"]:
		var body: Node2D = load("res://level/bodies/%s.tscn" % kind).instantiate()
		root.add_child(body)
		var shape: PackedVector2Array = Transform2D().scaled(Vector2.ONE / 3.0) * Outline.of(body)[0]
		var half := 0.0
		for at in shape:
			half = maxf(half, at.y)
		for rows: int in [1, 2, 4, 8]:
			var boxes := Outline.boxes([shape], rows)
			var area := 0.0
			var gap := 0.0
			for box in boxes:
				area += box.get_area()
				for corner: Vector2 in [box.position, box.end, Vector2(box.position.x, box.end.y), Vector2(box.end.x, box.position.y)]:
					if not Geometry2D.is_point_in_polygon(corner, shape):
						gap = maxf(gap, _away(corner, shape))
			var reached := 0
			var wrong := 0
			for attack: Rect2 in attacks:
				for along in range(-200, 201):
					var at := Rect2(attack.position + Vector2(-along, half), attack.size)
					var in_boxes := boxes.any(func(box: Rect2) -> bool: return box.intersects(at))
					var corners := PackedVector2Array([at.position, Vector2(at.end.x, at.position.y), at.end, Vector2(at.position.x, at.end.y)])
					var in_shape := not Geometry2D.intersect_polygons(shape, corners).is_empty()
					if in_shape and not in_boxes:
						print("MISSED: %s at %d" % [attack, along])
					reached += int(in_shape)
					wrong += int(in_boxes and not in_shape)
			print("OUTLINE %s, %d rows: area %+.1f %%, gap %.2f, reached from %d places, wrongly from %d (%.1f %%)" % [kind, rows, 100 * (area / _area(shape) - 1), gap,
				reached, wrong, 100.0 * wrong / reached])
	quit(0)
	return true


func _away(at: Vector2, shape: PackedVector2Array) -> float:
	var nearest := INF
	for i in shape.size():
		nearest = minf(nearest, at.distance_to(Geometry2D.get_closest_point_to_segment(at, shape[i], shape[(i + 1) % shape.size()])))
	return nearest


func _area(shape: PackedVector2Array) -> float:
	var sum := 0.0
	for i in shape.size():
		sum += shape[i].cross(shape[(i + 1) % shape.size()])
	return absf(sum) / 2.0
