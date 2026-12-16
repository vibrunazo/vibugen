# The camera's side of runner.gd, written for vibugen: runs a case the oracle wrote (oracle/camera_cases.go) through
# the runtime's camera (core/camera.gd), the world's x limits and camera step (core/world.gd) and the entity's screen
# bound, tracking and interpolation (core/entity.gd), and writes the result as the oracle writes IKEMEN GO's.
extends RefCounted

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const Stage = preload("res://vibugen_runtime/core/stage.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const AnimClock = preload("res://vibugen_runtime/core/anim_clock.gd")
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
	if Unported.reason != "" and k["kind"] != "hit": # the hit kind reads the reason itself (the hit's result reached)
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
		"edge":
			return _run_edge(w, k)
		"push":
			if cam.view != 0:
				return "stop"
			w.xmin = _f(k["xmin"])
			w.xmax = _f(k["xmax"])
			w.stage.leftbound = _f(k["leftright"][0])
			w.stage.rightbound = _f(k["leftright"][1])
			var es: Array[Entity] = []
			for i in k["chars"].size():
				es.append(_push_entity(w, k["chars"][i], 56 + i))
			w.run_order = es
			w.push_all(w.sorted_order())
			var out := PackedStringArray()
			for e in es:
				out.append(_char_state(e))
			return " | ".join(out)
		"hit": # player hit detection, in sortedOrder, up to the first hit reached (hitResultCheck stops by name)
			var es: Array[Entity] = []
			for i in k["chars"].size():
				es.append(_hit_entity(w, k["chars"][i], 56 + i))
			w.run_order = es
			w.randseed = 12345 # the new world's Unported reason is clear
			var reached := -1
			for g in w.sorted_order():
				w.hit_detection_player(g)
				if Unported.reason != "":
					if not Unported.reason.begins_with("hitResultCheck"):
						return "stop " + Unported.reason
					reached = int(Unported.acting_text.split(",")[0].trim_prefix("entity "))
					break
			var out := PackedStringArray([str(reached), str(w.randseed)])
			for e in es:
				out.append("%d %d" % [int(e.in_guard_dist), e.atk_tmp])
			return " | ".join(out)
		"clsn": # a HitDef's box check: the attacker's Clsn1 against the getter's Clsn2
			var a := _push_entity(w, k["chars"][0], 56)
			var g := _push_entity(w, k["chars"][1], 57)
			return "1" if w.clsn_check(a, g, 1, 2) else "0"
	return "unknown kind"


# A player for the hit kind: the push's, then what hit detection reads (the case's hitProps)
static func _hit_entity(w: World, j: Dictionary, id: int) -> Entity:
	var e := _push_entity(w, j, id)
	var h: Dictionary = j["Hit"]
	e.char_data.constants["data.airjuggle"] = int(h["Airjuggle"])
	if h["Ikemen"]:
		e.char_data.ikemen_version = [1, 0, 0]
	e.state_owner = e.char_data
	e.player_no = id - 56
	e.team_side = int(h["Teamside"])
	var hd = e.hitdef
	hd.attr = int(h["Attr"])
	hd.hitflag = int(h["Hitflag"])
	hd.affectteam = int(h["Affectteam"])
	hd.hitonce = int(h["Hitonce"])
	hd.priority = int(h["Priority"])
	hd.prioritytype = int(h["Prioritytype"])
	hd.chainid = int(h["Chainid"])
	hd.teamside = int(h["Teamside"])
	hd.nochainid = []
	for v in h["Nochainid"]:
		hd.nochainid.append(int(v))
	hd.unhittabletime = [int(h["Unhittabletime"][0]), int(h["Unhittabletime"][1])]
	hd.playerid = id
	hd.p2clsncheck = 2
	hd.guard_dist_x = [_f(h["GuardDistX"][0]), _f(h["GuardDistX"][1])]
	hd.guard_dist_y = [_f(h["GuardDistY"][0]), _f(h["GuardDistY"][1])]
	e.atk_tmp = int(h["Atktmp"])
	e.hit_tmp = int(h["Hittmp"])
	e.juggle = int(h["Juggle"])
	e.unhittable_time = int(h["UnhittableTime"])
	e.state_type = String(h["StateType"])
	e.state_no = int(h["StateNo"])
	var slots: Array = h["Hitby"] if h["Hitby"] != null else []
	for i in slots.size():
		var hb: Dictionary = slots[i]
		e.hitby[i] = [int(hb["Flag"]), int(hb["Time"]), hb["Not"], -1, -2, hb["Stack"]]
	e.hitdef_targets.clear()
	for v in (h["HitdefTargets"] if h["HitdefTargets"] != null else []):
		e.hitdef_targets.append(int(v))
	e.targets = PackedInt32Array(h["Targets"] if h["Targets"] != null else [])
	e.ghv_hitid = int(h["GhvHitid"])
	e.ghv_playerid = int(h["GhvPlayerid"])
	e.ghv_hitshaketime = int(h["GhvShake"])
	e.ghv_targeted_by = []
	for v in (h["GhvTargetedBy"] if h["GhvTargetedBy"] != null else []):
		e.ghv_targeted_by.append([int(v[0]), int(v[1])])
	return e


# A player for the push and clsn kinds: the camera's fields, and its size box as actionRun leaves it, its constants, and
# an animation of one element whose Clsn1 and Clsn2 boxes are the case's, its clock known and its frame committed
# (minus 3: after its turn), or none when the case says so
static func _push_entity(w: World, j: Dictionary, id: int) -> Entity:
	var e := _entity(w, j, id)
	var p: Dictionary = j["Push"]
	e.player_type = true
	e.minus = 3
	e.size_width = [_f(p["Size"][0]), _f(p["Size"][1])]
	e.size_height = [_f(p["Size"][2]), _f(p["Size"][3])]
	var d := CharData.new("push", {}, {"size.xscale": _f(p["Xscale"]), "size.yscale": _f(p["Yscale"]),
		"size.draw.offset.x": _f(p["DrawOffset"][0]), "size.draw.offset.y": _f(p["DrawOffset"][1]),
		"size.weight": int(p["Weight"]), "size.pushfactor": _f(p["Pushfactor"])},
		Vector2i(int(p["Localcoord"]), int(p["Localcoord"]) * 3 / 4))
	var set := AnimClock.AnimSet.new()
	set.numbers = PackedInt32Array([0])
	set.first = PackedInt32Array([0, 1])
	set.times = PackedInt32Array([-1])
	set.loop_starts = PackedInt32Array([0])
	set.total_times = PackedInt32Array([-1])
	set.loop_times = PackedInt32Array([0])
	set.pre_loop_times = PackedInt32Array([0])
	for group in [1, 2]:
		var boxes := PackedInt32Array()
		var list: Array = p["Clsn%d" % group] if p.get("Clsn%d" % group) != null else []
		for b in list:
			for v in b:
				boxes.append(("0x" + String(v)).hex_to_int())
		if group == 1:
			set.clsn1_first = PackedInt32Array([0, list.size()])
			set.clsn1 = boxes
		else:
			set.clsn2_first = PackedInt32Array([0, list.size()])
			set.clsn2 = boxes
	d.anims = set
	e.char_data = d
	e.anim = null if p.get("NoAnim", false) else AnimClock.new(set, 0)
	e.update_cur_frame()
	e.player_push = p["PlayerPush"]
	e.disabled = p["Disabled"]
	e.push_priority = int(p["Priority"])
	e.push_affect_team = int(p["AffectTeam"])
	e.team_side = int(p["Teamside"])
	e.move_type = String(p["MoveType"])
	return e


# A character for the edge kind, at localcoord lc: the camera's fields, its [Size] widths and height, its state type,
# its versions and default.legacygamedistancespec, running its own states (minus -2: its own information)
static func _edge_entity(w: World, j: Dictionary, lc: int, id: int) -> Entity:
	var e := _entity(w, j, id)
	var p: Dictionary = j["EdgeP"]
	e.local_scale = S.f32(320.0 / float(lc))
	var d := CharData.new("edge", {}, {"size.ground.front": _f(p["GroundFront"]), "size.ground.back": _f(p["GroundBack"]),
		"size.height": _f(p["Height"]), "size.air.front": _f(p["AirFront"]), "size.air.back": _f(p["AirBack"])},
		Vector2i(lc, lc * 3 / 4))
	d.table = {"default.legacygamedistancespec": 1.0 if p["Legacy"] else 0.0}
	d.ikemen_version = [1, 0, 0] if p["Ikemen"] else [0, 0, 0]
	d.mugen_version = [1, 0] if p["Mugen10"] else [1, 1]
	e.char_data = d
	e.state_owner = d
	e.minus = -2
	e.state_type = String(p["StateType"])
	return e


static func _edge_triggers(e: Entity, oc: Entity) -> String:
	var out := PackedStringArray()
	for v in [e.edge_trigger(e.front_edge_dist(), oc), e.edge_trigger(e.back_edge_dist(), oc),
			e.edge_trigger(e.front_edge_body_dist(), oc), e.edge_trigger(e.back_edge_body_dist(), oc)]:
		out.append(str(v))
	for f in [e.screen_pos_x_of(oc), e.screen_pos_y_of(oc), e.game_width()]:
		out.append(_h(f))
	return " ".join(out)


static func _widths(e: Entity) -> String:
	return " ".join(PackedStringArray([_h(e.size_width[0]), _h(e.size_width[1]), _h(e.edge_width[0]),
		_h(e.edge_width[1])]))


# The edge kind, as oracle/camera_cases.go's runEdge: the triggers; the Width controllers (set_width, set_width_edge,
# as controllers.gd's _width calls them with no redirect); the reset with their flags, then without
static func _run_edge(w: World, k: Dictionary) -> String:
	var j: Dictionary = k["chars"][0]
	var p: Dictionary = j["EdgeP"]
	var e := _edge_entity(w, j, int(p["Localcoord"]), 56)
	var oc := _edge_entity(w, j, int(p["OcLocalcoord"]), 57)
	w.xmin = _f(k["xmin"])
	w.xmax = _f(k["xmax"])
	w.camera.screen_pos = [_f(k["cam"][0]), _f(k["cam"][1])]
	w.camera.scale = _f(k["cam"][2])
	e.reset_size() # the widths as the tick before left them
	e.edge_width = [_f(j["Edge"][0]), _f(j["Edge"][1])]
	if p["HitPause"]:
		e.hit_pause_time = 1
	var out := PackedStringArray([_edge_triggers(e, oc)])
	var ops: Array = p["Ops"] if p["Ops"] != null else []
	for op in ops:
		var v1 := _f(op["V"][0])
		var v2 := _f(op["V"][1]) if op["V"].size() > 1 else 0.0
		if op["Kind"] != "edge":
			e.set_width(v1, v2)
		if op["Kind"] != "player":
			e.set_width_edge(v1, v2)
	out.append(_widths(e))
	out.append(_edge_triggers(e, oc))
	e.reset_size()
	out.append(_widths(e))
	e.width_set = false
	e.width_edge_set = false
	e.reset_size()
	out.append(_widths(e))
	return " | ".join(out)
