# A stage's data as the world reads it: the fields of IKEMEN GO's Stage that the camera and the screen bounds read, and
# its camera keys (stageCamera), as loading the stage leaves them. Written for vibugen. The loading itself is IKEMEN
# GO's code, run in Go when the stage is built (compiler/stage), which writes these numbers; the runtime holds no
# reader of a stage's .def. A new stage here has IKEMEN GO's defaults (newStage, newStageCamera).
extends RefCounted

const Support = preload("res://vibugen_runtime/core/support.gd")

# Stage
var screenleft := 15
var screenright := 15
var leftbound := -1000.0
var rightbound := 1000.0
var localscl := 1.0
var autoturn := true
var bga_offset := [0.0, 0.0] # the whole stage's offset, moved only by background controllers (refused by the build)
var player_starts := [[-70, 0, 0, 0], [70, 0, 0, 0], [0, 0, 0, 0], [0, 0, 0, 0], [0, 0, 0, 0], [0, 0, 0, 0],
		[0, 0, 0, 0], [0, 0, 0, 0]] # sys.stage.p: each player's [startx, starty, startz, facing] (posReset)

# stageCamera (camera.go 5-65), the keys Reset, Init and action read
var startx := 0
var starty := 0
var boundleft := 0
var boundright := 0
var boundhigh := 0
var boundlow := 0
var verticalfollow := Support.f32(0.2)
var floortension := 0
var tensionhigh := 0
var tensionlow := 0
var lowestcap := false
var tension := 50
var tensionvel := 1.0
var overdrawlow := 0
var cuthigh := 0
var cutlow := Support.I32_MIN
var localcoord := [320, 240]
var camera_localscl := 1.0 # stageCamera.localscl: the stage's localscl (updateLocalScale)
var zoffset := 0
var ztopscale := 1.0
var startzoom := 1.0
var zoomin := 1.0
var zoomout := 1.0
var ytensionenable := false
var autocenter := false
var zoomanchor := false
var boundhighzoomdelta := 0.0
var verticalfollowzoomdelta := 0.0
var zoomindelay := 0.0
var zoominspeed := 1.0
var zoomoutspeed := 1.0
var yscrollspeed := 1.0
var auto_zoom := false


# The stage as compiler/stage writes it: each key by the field's name, ints as numbers, floats as their float32 bits
# in hexadecimal, so that no decimal is read back.
static func from_data(d: Dictionary) -> RefCounted:
	var s = load("res://vibugen_runtime/core/stage.gd").new()
	for key in d:
		var v = d[key]
		if key == "localcoord":
			s.localcoord = [int(v[0]), int(v[1])]
		elif key == "player_starts":
			s.player_starts = v.map(func(p: Array) -> Array: return p.map(func(n) -> int: return int(n)))
		elif v is String:
			s.set(key, Support.f32_from_hex(v))
		elif v is bool:
			s.set(key, v)
		else:
			s.set(key, int(v))
	return s
