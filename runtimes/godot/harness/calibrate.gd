# The Godot side of probe 31's calibration (oracle/probes/p31-calibration.md), written for vibugen: a background in
# vggold's fill colour, and a 4x2 pattern of known colours drawn from a texture made in code (nothing imported), with
# nearest sampling, at scale 3 and an integer position. What kit.py capture --full-res gives back is measured against
# it (oracle/probes/p31-check.py godot).
extends Node2D

const FILL := Color8(64, 96, 128)
const PATTERN := [[Color8(60, 120, 220), Color8(20, 20, 40), Color8(230, 140, 40), Color8(40, 20, 20)],
	[Color8(255, 255, 255), Color8(1, 2, 3), Color8(254, 253, 252), Color8(128, 128, 128)]]
const AT := Vector2(850, 408)


func _ready() -> void:
	RenderingServer.set_default_clear_color(FILL)
	var bg := ColorRect.new()
	bg.color = FILL
	bg.size = Vector2(1280, 720)
	add_child(bg)
	var img := Image.create(4, 2, false, Image.FORMAT_RGBA8)
	for y in 2:
		for x in 4:
			img.set_pixel(x, y, PATTERN[y][x])
	var s := Sprite2D.new()
	s.texture = ImageTexture.create_from_image(img)
	s.centered = false
	s.texture_filter = CanvasItem.TEXTURE_FILTER_NEAREST
	s.scale = Vector2(3, 3)
	s.position = AT
	add_child(s)
