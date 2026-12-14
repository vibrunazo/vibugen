# The camera's side of runner.gd, written for vibugen: runs a case the oracle wrote (oracle/camera_cases.go) through
# the runtime's camera (core/camera.gd), the world's x limits and camera step (core/world.gd) and the entity's screen
# bound, tracking and interpolation (core/entity.gd), and writes the result as the oracle writes IKEMEN GO's.
extends RefCounted

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const Stage = preload("res://vibugen_runtime/core/stage.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const S := preload("res://vibugen_runtime/core/support.gd")


static func _f(h) -> float:
	return S.f32_from_hex(String(h))


static func _h(f: float) -> String:
	return S.f32_hex(f)


# The world, its stage and its camera as setStage leaves IKEMEN GO's sys
static func _world(k: Dictionary) -> World:
	var w := World.new()
	w.game_width = _f(k["GameWidth"])
	w.game_height = _f(k["GameHeight"])
	w.height_scale = _f(k["HeightScale"])
	w.logic_speed = int(k["LogicSpeed"])
	w.zoom_active = k["ZoomActive"]
	var s := Stage.new()
	for key in ["Startx", "Starty", "Boundleft", "Boundright", "Boundhigh", "Boundlow", "Floortension", "Tensionhigh",
			"Tensionlow", "Tension", "Overdrawlow", "Cuthigh", "Cutlow", "Zoffset", "Screenleft", "Screenright"]:
		s.set(key.to_lower(), int(k[key]))
	for key in ["Verticalfollow", "Tensionvel", "Ztopscale", "Startzoom", "Zoomin", "Zoomout", "Boundhighzoomdelta",
			"Verticalfollowzoomdelta", "Zoomindelay", "Zoominspeed", "Zoomoutspeed", "Yscrollspeed"]:
		s.set(key.to_lower(), _f(k[key]))
	for key in ["Lowestcap", "Ytensionenable", "Autocenter", "Zoomanchor"]:
		s.set(key.to_lower(), k[key])
	s.auto_zoom = k["AutoZoom"]
	s.localcoord = [int(k["Localcoord"][0]), int(k["Localcoord"][1])]
	s.camera_localscl = _f(k["Localscl"])
	s.localscl = _f(k["StageLocalscl"])
	s.bga_offset = [_f(k["Offset"][0]), _f(k["Offset"][1])]
	w.stage = s
	w.camera.take_stage(s)
	w.camera.freeze = k["Freeze"]
	w.camera.view = int(k["View"])
	return w


static func _cam_state(w: World) -> String:
	var c = w.camera
	var fs := [c.pos[0], c.pos[1], c.screen_pos[0], c.screen_pos[1], c.offset[0], c.offset[1], c.scale,
		c.ywithoutbound, c.zoomindelaytime, c.prev_leftest, c.prev_rightest, c.prev_highest, c.prev_lowest,
		c.zoomanchorcorrection, c.zoff, w.xmin, w.xmax]
	var out := PackedStringArray()
	for f in fs:
		out.append(_h(f))
	out.append(str(int(c.snap_to_target)))
	return " ".join(out)


static func _reset_state(w: World) -> String:
	var c = w.camera
	var fs := [c.bound_l, c.bound_r, c.half_width, c.xmin_cam, c.xmax_cam, c.aspectcorrection, c.zoomin, c.zoomout,
		S.f32(float(c.cutlow)), c.bound_h, c.bound_lo, S.f32(float(c.boundlow)), S.f32(float(c.boundhigh)),
		c.tensionvel, c.min_scale, c.max_right, c.min_left, c.extra_bound_h]
	var out := PackedStringArray()
	for f in fs:
		out.append(_h(f))
	out.append(str(int(c.ytensionenable)))
	out.append(_cam_state(w))
	return " ".join(out)


static func _entity(w: World, j: Dictionary, id: int) -> Entity:
	var e := Entity.new()
	e.world = w
	e.id = id
	e.facing = _f(j["Facing"])
	e.local_scale = _f(j["Localscl"])
	e.act_tmp = int(j["Acttmp"])
	e.pushed = j["Pushed"]
	for i in 3:
		e.pos[i] = _f(j["Pos"][i])
		e.old_pos[i] = _f(j["OldPos"][i])
		e.inter_pos[i] = _f(j["InterPos"][i])
		e.vel[i] = _f(j["Vel"][i])
	e.edge_width = [_f(j["Edge"][0]), _f(j["Edge"][1])]
	e.screen_bound = j["Screenbound"]
	e.stage_bound = j["Stagebound"]
	e.move_camera_x = j["MoveX"]
	e.move_camera_y = j["MoveY"]
	e.pos_freeze = j["Posfreeze"]
	e.standby = j["Standby"]
	return e


static func _char_state(e: Entity) -> String:
	var fs := [e.pos.x, e.pos.y, e.pos.z, e.old_pos.x, e.old_pos.y, e.old_pos.z, e.inter_pos.x, e.inter_pos.y,
		e.inter_pos.z]
	var out := PackedStringArray()
	for f in fs:
		out.append(_h(f))
	out.append(str(int(e.pushed)))
	return " ".join(out)


func run_case(k: Dictionary) -> String:
	var w := _world(k["stage"]) # a new world clears Unported's reason
	var out := _run(w, k)
	if Unported.reason != "":
		out = "stop"
	w.free()
	return out


func _run(w: World, k: Dictionary) -> String:
	var cam = w.camera
	match k["kind"]:
		"reset":
			cam.init_round()
			w.x_limits()
			return _reset_state(w)
		"seq":
			if cam.view != 0:
				return "stop"
			cam.init_round()
			cam.pos[0] = _f(k["cam"][0])
			cam.pos[1] = _f(k["cam"][1])
			cam.scale = _f(k["cam"][2])
			cam.ywithoutbound = _f(k["cam"][3])
			cam.zoomindelaytime = _f(k["cam"][4])
			cam.snap_to_target = k["cam"][5] == "1"
			cam.prev_leftest = _f(k["prev"][0])
			cam.prev_rightest = _f(k["prev"][1])
			cam.prev_highest = _f(k["prev"][2])
			cam.prev_lowest = _f(k["prev"][3])
			var lines := PackedStringArray()
			for t in k["ticks"]:
				var x: float = cam.pos[0]
				var y: float = cam.pos[1]
				var scl := S.f32(cam.scale / cam.base_scale())
				cam.reset_tracking()
				cam.leftest = _f(t["Leftest"])
				cam.rightest = _f(t["Rightest"])
				cam.highest = _f(t["Highest"])
				cam.lowest = _f(t["Lowest"])
				cam.leftestvel = _f(t["Leftvel"])
				cam.rightestvel = _f(t["Rightvel"])
				w.run_camera(x, y, scl)
				lines.append(_cam_state(w))
			return " | ".join(lines)
		"bound":
			if cam.view != 0:
				return "stop"
			w.xmin = _f(k["xmin"])
			w.xmax = _f(k["xmax"])
			w.stage.leftbound = _f(k["leftright"][0])
			w.stage.rightbound = _f(k["leftright"][1])
			var e := _entity(w, k["chars"][0], 0)
			e.x_screen_bound()
			return _char_state(e)
		"track":
			if cam.view != 0 or int(k["chars"][0]["BindTime"]) > 0:
				return "stop"
			var e := _entity(w, k["chars"][0], 0)
			var tr: Array = k["tracking"]
			cam.leftest = _f(tr[0])
			cam.rightest = _f(tr[1])
			cam.highest = _f(tr[2])
			cam.lowest = _f(tr[3])
			cam.leftestvel = _f(tr[4])
			cam.rightestvel = _f(tr[5])
			e.track()
			var out := PackedStringArray()
			for f in [cam.leftest, cam.rightest, cam.highest, cam.lowest, cam.leftestvel, cam.rightestvel]:
				out.append(_h(f))
			return " ".join(out)
		"interp":
			var e := _entity(w, k["chars"][0], 0)
			e.interpolate()
			return _char_state(e)
	return "unknown kind"
