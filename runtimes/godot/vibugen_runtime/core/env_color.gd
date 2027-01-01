# The colour the controller EnvColor lays over the screen: IKEMEN GO's envcol (bytecode.go 10801-10829; system.go 2263, 2832), one for the
# match, on the world. A port of IKEMEN GO's code, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
# The controller sets it and the world counts it down. Drawing only: nothing a character reads comes from here. While it lasts whoever
# draws fills the screen with color() in place of the stage, and leaves out every picture that says it is covered (DrawOrder.Item.covered).

var value := Vector3i(255, 255, 255) # as the controller gave it
var time := 0 # the ticks left, this one counted; below 0 it lasts until another EnvColor
var under := false # whether the characters are drawn over it


func clear() -> void:
	time = 0


# envColor.Run's start: white, for a tick, over the characters
func begin() -> void:
	value = Vector3i(255, 255, 255)
	time = 1
	under = false


# A tick less, as each begins, in a pause too
func step() -> void:
	if time > 0:
		time -= 1


func color() -> Color:
	return Color8(value.x & 0xff, value.y & 0xff, value.z & 0xff)
