# A helper being made: IKEMEN GO's helper.Run (bytecode.go 5612-5745) with Char.newHelper, helperInit and helperPos (char.go 6856-7008). A port of
# IKEMEN GO's code, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
#
# A helper is an Entity as a player is: in World.run_order, and in World.helpers under its player's number, in the order they were made. The
# parameters of the controller Helper go into this one, and place puts it where it begins.
#
# Not ported, and refused by the build by name: helpertype player and what is IKEMEN GO's own.
class_name VibugenHelper
extends RefCounted

const Projectile = preload("res://vibugen_runtime/core/projectile.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")

var entity # what is made: there from the first parameter on, so one that counts helpers counts it
var postype := "P1"
var pos := Vector3.ZERO
var facing := 1
var state_no := 0


func _init(e) -> void:
	entity = e


# A size of its own, by const()'s name, size.proj.doscale an int and the rest floats; its own helpers take it over
func size(what: String, value) -> void:
	entity.own_sizes[what] = value


# keyctrl: 1 its own state -1, its commands and the engine's keys; 2 its state -2; 3 its state -3
func key_control(which: int) -> void:
	match which:
		1:
			entity.key_ctrl = true
		2:
			entity.runs_minus_2 = true
		3:
			entity.runs_minus_3 = true


# Char.helperPos for a helper, c its maker: at P1 and P2 it faces as they do and stands on their ground, at front and back as its maker does, at
# left and right to the right; a facing below 0 turns it round. With no P2 it is at 0, 0
func place(c) -> void:
	var f := Support.f32
	var ratio: float = f.call(c.local_scale / entity.local_scale)
	var at := Vector3.ZERO
	var turned := -1.0 if facing < 0 else 1.0
	entity.ground_y = f.call(c.ground_y * ratio)
	match postype:
		"P1", "P2":
			var by = c if postype == "P1" else c.p2()
			if by != null:
				at = Projectile.from_axis(by, pos, entity.local_scale)
				entity.ground_y = f.call(by.ground_y * f.call(by.local_scale / entity.local_scale))
				turned *= by.facing
		_:
			var right: bool = postype == "Right" or postype == ("Front" if c.facing > 0 else "Back")
			var edge: float = c.right_edge() if right else c.left_edge()
			var forward: bool = c.facing > 0 or postype == "Left" or postype == "Right"
			at = Vector3(f.call(f.call(edge * ratio) + (pos.x if forward else -pos.x)), f.call(pos.y + entity.ground_y), pos.z)
			if postype == "Front" or postype == "Back":
				turned *= c.facing
	entity.facing = turned
	entity.set_pos_x(at.x, true)
	entity.set_pos_y(at.y, true)
	entity.set_pos_z(at.z, true)
