# A stage's data as the world reads it: the fields of IKEMEN GO's Stage that the camera and the screen bounds read,
# and its camera keys (stageCamera), with IKEMEN GO's defaults (newStage, stage.go 980-1010; newStageCamera,
# camera.go 67-78). Written for vibugen; from_sections ports the part of loadStage that reads them (stage.go 1123-1155,
# 1176-1265), under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
extends RefCounted

const Support = preload("res://vibugen_runtime/core/support.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")

# Stage
var screenleft := 15
var screenright := 15
var leftbound := -1000.0
var rightbound := 1000.0
var localscl := 1.0
var autoturn := true
var bga_offset := [0.0, 0.0] # the whole stage's offset, moved only by background controllers (not ported: refused)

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


# loadStage's reading of the groups the camera and the bounds read, from a stage's sections (each a dictionary of its
# keys, names in lower case, values as written), for a game of the given width. Not ported, each a stop by name: a
# background controller (it moves bga_offset), the Scaling group's z
# keys (the z axis), and the debug options that force a zoom (off under the pin). The drawing's scale, hires, xscale
# and yscale, stops when it is not 1.
static func from_sections(sections: Dictionary, game_width: float) -> RefCounted:
	var s = load("res://vibugen_runtime/core/stage.gd").new()
	for name in sections:
		if String(name).begins_with("bgctrldef"):
			Unported.reached("the stage's background controllers (%s), which move its offset" % name)
	var info: Dictionary = sections.get("stageinfo", {})
	s.zoffset = _i32(info, "zoffset", s.zoffset)
	s.autoturn = _bool(info, "autoturn", s.autoturn)
	if info.has("localcoord"):
		var lc := String(info["localcoord"]).split(",")
		s.localcoord = [int(lc[0].strip_edges()), int(lc[1].strip_edges()) if lc.size() > 1 else s.localcoord[1]]
	if _bool(info, "hires", false) or _f32(info, "xscale", 1.0) != 1.0 or _f32(info, "yscale", 1.0) != 1.0:
		Unported.reached("the stage's hires, xscale or yscale, the drawing's scale")
	# updateLocalScale (stage.go 1581-1587)
	if s.localcoord[0] > 0:
		s.localscl = Support.f32(game_width / Support.f32(float(s.localcoord[0])))
		s.camera_localscl = s.localscl
	if s.localcoord[0] != 320:
		var ratio := Support.f32(Support.f32(float(s.localcoord[0])) / 320.0)
		s.leftbound = Support.f32(s.leftbound * ratio)
		s.rightbound = Support.f32(s.rightbound * ratio)
		s.screenleft = Support.i32_of(Support.f32(Support.f32(float(s.screenleft)) * ratio))
		s.screenright = Support.i32_of(Support.f32(Support.f32(float(s.screenright)) * ratio))
	if sections.has("scaling"):
		Unported.reached("the stage's Scaling group (the z axis)")
	var bound: Dictionary = sections.get("bound", {})
	s.screenleft = _i32(bound, "screenleft", s.screenleft)
	s.screenright = _i32(bound, "screenright", s.screenright)
	var pinfo: Dictionary = sections.get("playerinfo", {})
	s.leftbound = _f32(pinfo, "leftbound", s.leftbound)
	s.rightbound = _f32(pinfo, "rightbound", s.rightbound)
	if sections.has("camera"):
		var c: Dictionary = sections["camera"]
		s.startx = _i32(c, "startx", s.startx)
		s.starty = _i32(c, "starty", s.starty)
		s.boundleft = _i32(c, "boundleft", s.boundleft)
		s.boundright = _i32(c, "boundright", s.boundright)
		s.boundhigh = _i32(c, "boundhigh", s.boundhigh)
		s.boundlow = _i32(c, "boundlow", s.boundlow)
		s.verticalfollow = _f32(c, "verticalfollow", s.verticalfollow)
		s.floortension = _i32(c, "floortension", s.floortension)
		s.tension = _i32(c, "tension", s.tension)
		s.tensionvel = _f32(c, "tensionvel", s.tensionvel)
		s.overdrawlow = _i32(c, "overdrawlow", s.overdrawlow)
		s.cuthigh = _i32(c, "cuthigh", s.cuthigh)
		s.cutlow = _i32(c, "cutlow", s.cutlow)
		s.startzoom = _f32(c, "startzoom", s.startzoom)
		s.autocenter = _bool(c, "autocenter", s.autocenter)
		s.yscrollspeed = _f32(c, "yscrollspeed", s.yscrollspeed)
		s.verticalfollowzoomdelta = _f32(c, "verticalfollowzoomdelta", s.verticalfollowzoomdelta)
		s.lowestcap = _bool(c, "lowestcap", s.lowestcap)
		s.zoomin = _f32(c, "zoomin", s.zoomin)
		s.zoomout = _f32(c, "zoomout", s.zoomout)
		var anchor_ok: bool = c.has("zoomanchor")
		if String(c.get("zoomanchor", "")).to_lower() == "bottom":
			s.zoomanchor = true
		s.auto_zoom = _bool(c, "autozoom", s.auto_zoom)
		if s.auto_zoom:
			if s.zoomin == 1.0:
				s.zoomin = 1.0 # LegacyZoomMax
			if s.zoomout == 1.0:
				s.zoomout = Support.f32(5.0 / 8.0) # LegacyZoomMin
			if not anchor_ok:
				s.zoomanchor = true
			s.zoomindelay = 25.0
			s.zoominspeed = Support.f32(0.4)
			s.zoomoutspeed = Support.f32(0.4)
			s.boundhighzoomdelta = 1.0
		s.zoomindelay = _f32(c, "zoomindelay", s.zoomindelay)
		s.zoominspeed = _f32(c, "zoominspeed", s.zoominspeed)
		s.zoomoutspeed = _f32(c, "zoomoutspeed", s.zoomoutspeed)
		s.boundhighzoomdelta = _f32(c, "boundhighzoomdelta", s.boundhighzoomdelta)
		if c.has("tensionlow"):
			s.tensionlow = _i32(c, "tensionlow", s.tensionlow)
			s.ytensionenable = true
			s.tensionhigh = _i32(c, "tensionhigh", s.tensionhigh)
	return s


# IniSection's ReadI32, ReadF32 and ReadBool, for the plain numbers a stage writes: the value's first field. A value
# they would read differently (an expression, a unit) is outside what the port reads, and stops.
static func _i32(sec: Dictionary, key: String, default: int) -> int:
	if not sec.has(key):
		return default
	var v := String(sec[key]).split(",")[0].strip_edges()
	if not v.is_valid_int() and not v.is_valid_float():
		Unported.reached("the stage's %s = %s, not a plain number" % [key, sec[key]])
		return default
	return Support.i32_of(float(v)) if not v.is_valid_int() else Support.i32(int(v))


static func _f32(sec: Dictionary, key: String, default: float) -> float:
	if not sec.has(key):
		return default
	var v := String(sec[key]).split(",")[0].strip_edges()
	if not v.is_valid_float():
		Unported.reached("the stage's %s = %s, not a plain number" % [key, sec[key]])
		return default
	return Support.f32(float(v))


static func _bool(sec: Dictionary, key: String, default: bool) -> bool:
	if not sec.has(key):
		return default
	var v := String(sec[key]).split(",")[0].strip_edges()
	if not v.is_valid_int():
		Unported.reached("the stage's %s = %s, not 0 or 1" % [key, sec[key]])
		return default
	return int(v) != 0
