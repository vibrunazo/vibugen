# The camera's side of runner.gd, written for vibugen: runs a case the oracle wrote (oracle/camera_cases.go) through
# the runtime's camera (core/camera.gd), the world's x limits and camera step (core/world.gd) and the entity's screen
# bound, tracking and interpolation (core/entity.gd), and writes the result as the oracle writes IKEMEN GO's.
extends RefCounted

const World = preload("res://vibugen_runtime/core/world.gd")
const SoundEvent = preload("res://vibugen_runtime/core/sound_event.gd")
const DrawOrder = preload("res://vibugen_runtime/rendering/draw_order.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const Stage = preload("res://vibugen_runtime/core/stage.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const AnimClock = preload("res://vibugen_runtime/core/anim_clock.gd")
const TraceLib = preload("res://harness/trace_lib.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const S := preload("res://vibugen_runtime/core/support.gd")
const KO_VELOCITY := ["velocity.ground.gethit.ko.xmul", "velocity.ground.gethit.ko.add.x", "velocity.ground.gethit.ko.add.y",
	"velocity.ground.gethit.ko.ymin", "velocity.air.gethit.ko.add.x", "velocity.air.gethit.ko.add.y",
	"velocity.air.gethit.ko.ymin"]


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
	e.bind_time = int(j["BindTime"])
	for i in 3:
		e.bind_pos[i] = _f(j["BindPos"][i])
		e.bind_pos_add[i] = _f(j["BindAdd"][i])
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
	if Unported.reason != "" and k["kind"] != "hit": # the hit kind names its stop itself (_hit_stop)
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
			if cam.view != 0:
				return "stop"
			var e := _entity(w, k["chars"][0], 0)
			w.players = [e, _entity(w, k["chars"][1], 1)] as Array[Entity]
			w.run_order = w.players
			if int(k["chars"][0]["BindTo"]) >= 0:
				e.bind_to_id = 1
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
			e.interpolate(_f(k["spd"]))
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
				if int(k["chars"][i]["BindTo"]) >= 0:
					es[i].bind_to_id = 56 + int(k["chars"][i]["BindTo"])
			w.players = es
			w.run_order = es
			w.push_all(w.sorted_order())
			var out := PackedStringArray()
			for e in es:
				out.append(_char_state(e))
			return " | ".join(out)
		"hit": # player hit detection, in sortedOrder, for every getter, the hit's result included; a stop by name
			# becomes the token of the case's parameter outside the domain (_hit_stop)
			var es: Array[Entity] = []
			w.super_time = int(k["Pauses"][0])
			w.pause_time = int(k["Pauses"][1])
			for i in k["chars"].size():
				es.append(_hit_entity(w, k["chars"][i], 56 + i))
			w.players = es
			w.run_order = es
			for i in es.size():
				_set_own(w, es[i], k["chars"][i])
			for i in k.get("Fx", []).size():
				es[i].hitdef.palfx = Entity.PalFx.new()
				es[i].hitdef.palfx.clear(true)
				_ask_effect(es[i].hitdef.palfx, k["Fx"][i])
				es[i].hitdef.palfx.invertblend = int(k["Fx"][i]["Blend"])
				es[i].palfx.time = 9
				es[i].palfx.add = Vector3i(1, 2, 3)
				es[i].palfx.sin_time = 4
			_swap_anims(k["chars"], es)
			w.common_anims = TraceLib.common_set("0:5,2:5") # the common sparks the cases name
			w.randseed = 12345 # the new world's Unported reason is clear
			for g in w.sorted_order():
				w.hit_detection_player(g)
				if Unported.reason != "":
					return "stop " + _hit_stop(Unported.reason)
			var out := PackedStringArray([str(w.randseed)])
			for e in es:
				out.append("%d %d %s%s" % [int(e.in_guard_dist), e.atk_tmp, _hit_state(w, e), _own_state(e)])
			var es2 = w.env_shake
			out.append("shake %d %s %s %s %s %s %s %s %d" % [es2.time, _h(es2.freq), _h(es2.ampl), _h(es2.phase), _h(es2.mul),
					_h(es2.dir), _h(es2.diradd), _h(es2.decay), es2.cur_time])
			for i in k.get("Fx", []).size():
				var p = es[i].palfx
				out.append("palfx %d %d add %s mul %s sinadd %s %d color %s invert %d %d neg %d" % [p.time, p.sin_time, _colours(p.add), _colours(p.mul),
						_colours(p.sinadd), p.sin_period, _h(p.color), int(p.invertall), p.invertblend, int(p.allow_neg)])
			for e in es: # and what the tick after makes of it
				StateRunner.tick_contact(e)
				out.append("tick %d %d %d %d hdtb %s hdt %s mc %d %d hits %d %d" % [int(e.hitdef_contact), e.hitdef.attr, e.hitdef.reversal_attr,
						int(e.hitdef.ltypehit), _ints(e.hitdef_targets_buffer), _ints(e.hitdef_targets), e.move_contact_type, e.move_contact_time,
						e.hit_count, e.guard_count])
			return " | ".join(out)
		"ko":
			return _run_ko(w, k)
		"change", "gethit", "targets", "version", "bind", "pause", "explods", "effects", "shots":
			return _run_own(w, k)
		"clsn": # a HitDef's box check: the attacker's Clsn1 against the getter's Clsn2
			var a := _push_entity(w, k["chars"][0], 56)
			var g := _push_entity(w, k["chars"][1], 57)
			return "1" if w.clsn_check(a, g, 1, 2) else "0"
	return "unknown kind"


# A case's hitMore (the oracle's setHitMore): each field by its name in hit_def.gd; an index after the name of an array
static func _set_hit_more(hd, m: Dictionary) -> void:
	var ints = m.get("Ints")
	var floats = m.get("Floats")
	var bools = m.get("Bools")
	for n in (ints if ints != null else {}):
		var at := String(n).right(1)
		if at.is_valid_int():
			var list: Array = hd.get(String(n).left(-1))
			list[int(at)] = int(ints[n])
		else:
			assert(n in hd, "hitMore int " + n)
			hd.set(n, int(ints[n]))
	for n in (floats if floats != null else {}):
		var v := _f(floats[n])
		var i := String(n).right(1)
		if i.is_valid_int():
			var arr: Array = hd.get(String(n).left(-1))
			arr[int(i)] = v
		else:
			assert(n in hd, "hitMore float " + n)
			hd.set(n, v)
	for n in (bools if bools != null else {}):
		assert(n in hd, "hitMore bool " + n)
		hd.set(n, bools[n])


# The token of a stop by name in a hit case, as the oracle names the case's parameter outside the domain
static func _hit_stop(reason: String) -> String:
	for pair in [["a HitDef's score", "score"]]:
		if reason.contains(pair[0]):
			return pair[1]
	return "? " + reason


static func _ints(a) -> String:
	var parts := PackedStringArray()
	for v in a:
		parts.append(str(v))
	return "[" + " ".join(parts) + "]"


# The sounds an entity played, and where a hit stopped its earlier ones, as the oracle's playSound and SoundChannel
# record them
static func _sounds(w: World, e: Entity) -> String:
	var out := ""
	for ev in w.sound_events:
		if ev.id != e.id:
			continue
		if ev.stop_on_get_hit:
			out += "a hit's sound that a hit stops,"
		out += "stop," if ev.kind == SoundEvent.STOP_ON_GET_HIT else "%d:%d:%d:%d:%d:%s," % [ev.group, ev.number, ev.channel,
			ev.ffx.length(), ev.volume, _h(ev.freqmul)]
	return out


# What a hit's result leaves on an entity, as the oracle's hitState writes it
static func _hit_state(w: World, e: Entity) -> String:
	var g = e.ghv
	var tb := ""
	for v in g.targeted_by:
		tb += "%d:%d," % [v[0], v[1]]
	var snd := _sounds(w, e)
	for x in e.explods:
		snd += " spark %d:%d:%s:%s:%s:%s:%d:%d:%d:%d:%d:%d:%s:%s" % [x.owner_id, x.anim_no, x.anim_ffx, _h(x.relative.x), _h(x.relative.y), _h(x.facing),
			x.sprpriority, x.layer, int(x.own_pal), x.super_move_time, x.pause_move_time, x.bind_id, _h(x.pos.x), _h(x.pos.y)]
	var f := [e.move_contact_type, e.move_contact_time, e.hit_pause_time, _ints(e.targets), _ints(e.hitdef_targets_buffer),
		_ints(e.hitdef_targets), e.juggle, e.mhv_power, g.power, e.unique_hit_count, e.received_hits, int(e.counter_hit),
		e.unhittable_time, int(e.hitdef_contact), _h(e.p1_facing), e.spr_priority, int(e.get_hit), int(e.changing_state),
		snd, e.hitdef.hitonce, e.hitdef.attr, e.hitdef.hitflag, e.hitdef.reversal_attr,
		g.hitshaketime, g.hittime, g.slidetime, g.ctrltime, _h(g.xvel), _h(g.yvel), g.groundtype, g.airtype, g.animtype,
		g.damage, g.hitcount, g.hitid, g.playerid, g.playerno, g.teamside, g.attr, int(g.guarded), int(g.fallflag),
		int(g.kill), g.hitpower, g.hitdamage, g.facing, g.priority, g.hit_type, tb, _h(g.xoff), _h(e.mhv_cornerpush_veloff),
		_h(g.ground_velocity[0])]
	return ("mc %d %d hp %d tg %s hdtb %s hdt %s jg %d pw %d %d uhc %d rh %d ch %d ut %d hc %d p1f %s spr %d gh %d st %d snd %s " +
		"hd %d %d %d %d ghv %d %d %d %d %s %s %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %s %s %s %s") % f + \
		_hit_state_fall(e) + _bind(e) + " mt %d %d" % [e.super_move_time, e.pause_move_time] + \
		_over(e) + " %d %d ht %d" % [int(e.mhv_overridden), {"S": 1, "C": 2, "A": 4, "L": 8}[e.state_type], e.hit_tmp]


# An entity's HitOverride slots and the one that took the hit, as camera_cases.go's overOf writes them
static func _over(e: Entity) -> String:
	var out := " over %d" % e.hover_idx
	for i in e.hover.size():
		if e.hover[i] != [0, -1, 0, false]:
			out += " %d:%d:%d:%d:%d" % [i, e.hover[i][0], e.hover[i][1], e.hover[i][2], int(e.hover[i][3])]
	return out


# An entity's bind, as camera_cases.go's bindOf writes it
static func _bind(e: Entity) -> String:
	var out := " bind %d %d" % [e.bind_to_id, e.bind_time]
	for i in 3:
		out += " " + _h(e.bind_pos[i]) + "+" + _h(e.bind_pos_add[i])
	return out


# The rest of what a hit's result writes, as the oracle's hitStateFall writes it
static func _hit_state_fall(e: Entity) -> String:
	var g = e.ghv
	var f := [g.projid, g.guardflag, int(g.keepstate), int(g.forcestand), int(g.forcecrouch), int(g.p2getp1state),
		int(g.frame), int(g.down_recover), _h(g.xaccel), _h(g.yaccel), _h(g.zaccel), _h(g.zvel), _h(g.yoff),
		_h(g.zoff), _h(g.standfriction), _h(g.crouchfriction), _h(g.fall_xvelocity), _h(g.fall_yvelocity),
		_h(g.fall_zvelocity), int(g.fall_recover), g.fall_recovertime, g.fall_damage, int(g.fall_kill),
		g.fall_envshake_time, g.fall_envshake_ampl, _h(g.fall_envshake_freq), _h(g.fall_envshake_phase),
		_h(g.fall_envshake_mul), _h(g.fall_envshake_dir), g.down_recovertime, g.airanimtype, g.fall_animtype,
		g.redlife, g.dizzypoints, g.guardpower, g.guarddamage, g.hitredlife, g.guardredlife, g.fallcount,
		int(e.mhv_frame), e.mhv_playerid, e.mhv_playerno, _h(e.mhv_sparkxy[0]), _h(e.mhv_sparkxy[1]), e.fall_time,
		_h(g.xveladd), _h(g.yveladd), g.guardcount, g.guardpoints, int(g.guardko)]
	return (" ghf %d %d %d %d %d %d %d %d %s %s %s %s %s %s %s %s %s %s %s %d %d %d %d %d %d %s %s %s %s %d %d %d %d %d %d %d " +
		"%d %d %d mhv %d %d %d %s %s ft %d ko %s %s gd %d %d %d") % f


# A case's HitDef (its hitProps), a character's or a projectile's, over what HitDef.reset leaves (the oracle's setHitDef)
static func _set_hit_def(hd: Entity.HitDef, h: Dictionary) -> void:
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
	hd.p2clsncheck = 2
	hd.guard_dist_x = [_f(h["GuardDistX"][0]), _f(h["GuardDistX"][1])]
	hd.guard_dist_y = [_f(h["GuardDistY"][0]), _f(h["GuardDistY"][1])]
	var x: Dictionary = h["Res"]
	hd.ground_type = int(x["GroundType"])
	hd.animtype = int(x["Animtype"])
	hd.hitdamage = int(x["Damage"])
	hd.ground_hittime = int(x["Hittime"])
	hd.ground_slidetime = int(x["Slidetime"])
	hd.pausetime = [int(x["Pausetime"][0]), int(x["Pausetime"][1])]
	hd.hitsound = [int(x["Hitsound"][0]), int(x["Hitsound"][1])]
	hd.ground_velocity = [_f(x["GroundVelocity"][0]), _f(x["GroundVelocity"][1]), 0.0]
	hd.p1facing = int(x["P1facing"])
	hd.p2facing = int(x["P2facing"])
	hd.p1getp2facing = int(x["P1getp2facing"])
	hd.forcestand = int(x["Forcestand"])
	hd.forcecrouch = int(x["Forcecrouch"])
	hd.numhits = int(x["Numhits"])
	hd.sparkno = int(x["Sparkno"])
	hd.sparkno_ffx = "s" if x["SparkOwn"] else "f"
	hd.hitsound_ffx = String(x["SoundFfx"][0])
	hd.guardsound_ffx = String(x["SoundFfx"][1])
	hd.id = int(x["Id"])
	hd.hitgetpower = int(x["Getpower"])
	hd.hitgivepower = int(x["Givepower"])
	hd.p1sprpriority = int(x["P1sprpriority"])
	hd.p2sprpriority = int(x["P2sprpriority"])
	hd.guardflag = int(x["Guardflag"])
	hd.snaptime = int(x["Snaptime"])
	hd.p1stateno = int(x["P1stateno"])
	hd.unhittabletime[1] = int(x["Unhittable1"])
	hd.ground_cornerpush_veloff = _f(x["Cornerpush"])
	hd.mindist[0] = _f(x["Mindist"])
	hd.kill = x["Kill"]
	hd.ground_fall = x["GroundFall"]
	hd.reversal_attr = int(x.get("RevAttr", 0))
	_set_hit_more(hd, x["More"])


# A player for the hit kind: the push's, then what hit detection reads (the case's hitProps)
static func _hit_entity(w: World, j: Dictionary, id: int) -> Entity:
	var e := _push_entity(w, j, id)
	var h: Dictionary = j["Hit"]
	e.constants = e.char_data.constants # one dictionary, as a player's (trace_lib.gd)
	e.char_data.constants["data.airjuggle"] = int(h["Airjuggle"])
	if h["Ikemen"]:
		e.char_data.ikemen_version = [1, 0, 0]
	e.state_owner = e.char_data
	e.player_no = id - 56
	e.team_side = int(h["Teamside"])
	for key in ["data.sparkno", "data.guard.sparkno", "data.hitsound.channel", "data.guardsound.channel",
			"size.attack.depth.top", "size.attack.depth.bottom"]:
		e.char_data.constants[key] = 0 # as the oracle's character holds them (zero), for HitDef.reset
	var hd = e.hitdef
	hd.reset(e)
	_set_hit_def(hd, h)
	hd.playerid = id
	e.atk_tmp = int(h["Atktmp"])
	e.hit_tmp = int(h["Hittmp"])
	e.juggle = int(h["Juggle"])
	e.unhittable_time = int(h["UnhittableTime"])
	e.super_move_time = int(h["MoveTimes"][0])
	e.pause_move_time = int(h["MoveTimes"][1])
	e.state_type = String(h["StateType"])
	e.state_no = int(h["StateNo"])
	var slots: Array = h["Hitby"] if h["Hitby"] != null else []
	for i in slots.size():
		var hb: Dictionary = slots[i]
		e.hitby[i] = [int(hb["Flag"]), int(hb["Time"]), hb["Not"], -1, -2, hb["Stack"]]
	e.hitdef_targets.clear()
	for v in (h["HitdefTargets"] if h["HitdefTargets"] != null else []):
		e.hitdef_targets.append(int(v))
	e.move_contact_type = int(h["Contact"][0])
	e.move_contact_time = int(h["Contact"][1])
	e.targets = PackedInt32Array(h["Targets"] if h["Targets"] != null else [])
	var x: Dictionary = h["Res"]
	e.snd_volume = 109 # what a PlaySnd before the hit left: none of it is the hit's
	e.snd_freqmul = 1.5
	e.snd_stop_on_get_hit = true
	e.fall_time = int(x.get("FallTime", 0))
	hd.playerno = e.player_no
	hd.state_pn = e.player_no
	if x["Score"]:
		hd.score[0] = 1.0
	e.life = int(x["Life"])
	e.char_data.constants["data.attack"] = int(x["Attack"])
	e.char_data.constants["data.liedown.time"] = 60
	e.final_defense = S.f32(float(int(x["Defence"])) / 100.0)
	e.char_data.mugen_version = [1, 0] if x["Mugen10"] else [0, 0]
	e.guard_flag = x["Guarding"]
	e.unguardable = x["Unguardable"]
	if x["GetHit"]:
		e.get_hit = true
	e.ko = x["Ko"]
	for i in KO_VELOCITY.size():
		e.char_data.constants[KO_VELOCITY[i]] = _f(x["KoVel"][i])
	e.changing_state = x["Changing"]
	for s in x.get("Over", []):
		e.hover[int(s["Slot"])] = [int(s["Attr"]), int(s["State"]), int(s["Time"]), s["Air"]]
	e.hover_idx = int(x.get("OverTook", 0)) - 1
	e.mhv_overridden = e.hover_idx >= 0
	if int(j["BindTo"]) >= 0:
		e.bind_to_id = 56 + int(j["BindTo"])
	e.ghv.reset(e)
	e.ghv.guarded = x["GhvGuarded"]
	e.ghv.damage = int(x["GhvDamage"])
	e.ghv.hitcount = int(x["GhvHitcount"])
	e.ghv.fallflag = x["GhvFallflag"]
	e.ghv.hitid = int(h["GhvHitid"])
	e.ghv.playerid = int(h["GhvPlayerid"])
	e.ghv.hitshaketime = int(h["GhvShake"])
	e.ghv.targeted_by = []
	for v in (h["GhvTargetedBy"] if h["GhvTargetedBy"] != null else []):
		e.ghv.targeted_by.append([int(v[0]), int(v[1])])
	return e


# What a change of state reads and writes beyond the hit's fields (the case's ownProps), as own_cases.go's setOwn: once both
# players are in the world, since a state's owner is found there
static func _set_own(w: World, e: Entity, j: Dictionary) -> void:
	var x = j.get("Own")
	e.char_data.player_no = e.player_no
	if x == null:
		e.char_data.states = _states({"300": []})
		return
	e.char_data.states = _states(x["States"])
	e.state_owner = w.char_data_of(int(x["Owner"]))
	e.constants = e.char_data.constants_at(e.local_scale)
	e.hitdef.state_pn = int(x["StatePN"])
	e.state_no = int(x["No"])
	e.prev_state_no = int(x["Prevno"])
	e.state_time = int(x["Time"])
	e.ctrl = x["Ctrl"]
	e.hitdef.p2stateno = int(x["P2stateno"])
	e.hitdef.p2getp1state = x["P2getp1state"]
	e.hit_pause_time = int(x["HitPauseTime"])
	for i in OWN_GHV.size():
		e.ghv.set(OWN_GHV[i], _f(x["Ghv"][i]))
	e.persist_counters = []
	for v in (x["Counters"] if x["Counters"] != null else []):
		e.persist_counters.append(int(v))
	e.current_sctrl_index = int(x["CurIdx"])
	e.hit_state_change_idx = int(x["ChangeIdx"])
	e.minus = int(x["Minus"])


const OWN_GHV := ["xvel", "yvel", "zvel", "fall_xvelocity", "fall_yvelocity", "fall_zvelocity", "xaccel", "yaccel", "zaccel"]


# A player's states as a change of state reads them: each one's controllers by their persistence where it is not 1
static func _states(table: Dictionary) -> Dictionary:
	var out := {}
	for no in table:
		var persistent := {}
		var ps: Array = table[no] if table[no] != null else []
		for i in ps.size():
			if int(ps[i]) != 1:
				persistent[i] = int(ps[i])
		out[int(no)] = ["S", "I", "N", Callable(), Callable(), {"count": ps.size(), "persistent": persistent}]
	return out


# Each entity shows its action's owner's one action, as ChangeAnim2 leaves it (own_cases.go's swapAnims)
static func _swap_anims(js: Array, es: Array[Entity]) -> void:
	for i in es.size():
		if js[i].get("Own") != null:
			es[i].anim_owner = es[int(js[i]["Own"]["AnimOwner"])].char_data
			es[i].anim = AnimClock.new(es[i].anim_owner.anims, 0)
			es[i].update_cur_frame()


# What a change of state leaves on an entity, as own_cases.go's ownState writes it
static func _own_state(e: Entity) -> String:
	var fs := [e.local_scale, e.pos.x, e.pos.y, e.pos.z, e.old_pos.x, e.old_pos.y, e.old_pos.z, e.inter_pos.x, e.inter_pos.y,
		e.inter_pos.z, e.vel.x, e.vel.y, e.vel.z, e.size_width[0], e.size_width[1], e.size_height[0], e.size_height[1],
		e.edge_width[0], e.edge_width[1]]
	for key in OWN_GHV:
		fs.append(e.ghv.get(key))
	var out := PackedStringArray()
	for f in fs:
		out.append(_h(f))
	var ps := e.persist_counters.duplicate() # without its last zeros: the forms grow an emptied list with them
	while not ps.is_empty() and ps.back() == 0:
		ps.pop_back()
	return " own %d %d %d of %d ctl %d mt %s ps %s ci %d %s" % [e.state_no, e.prev_state_no, e.state_time,
		e.state_owner_player_no(), int(e.ctrl), e.move_type, _ints(ps), e.hit_state_change_idx, " ".join(out)]


# The change, gethit and targets kinds, as own_cases.go's runOwn: the change of state alone, the change a hit makes on the
# tick after it, through the whole tick (an entity with no pause, contact or key does nothing else in it that is
# compared), and the targets let go
static func _run_own(w: World, k: Dictionary) -> String:
	var es: Array[Entity] = []
	for i in k["chars"].size():
		es.append(_hit_entity(w, k["chars"][i], 56 + i))
	w.players = es
	w.run_order = es.duplicate()
	w.randseed = 12345
	for i in es.size():
		_set_own(w, es[i], k["chars"][i])
		w.helpers[es[i].player_no] = [] # nobody has one
	var e := es[0]
	var op = k.get("Op")
	match k["kind"]:
		"change":
			var ok := StateRunner.state_change_1(e, int(op["No"]), w.char_data_of(int(op["Pn"])))
			return "%d %d%s" % [int(ok), int(e.changing_state), _own_state(e)]
		"gethit":
			var x: Dictionary = k["chars"][0]["Own"]
			e.ghv.hit_type = int(x["GhvType"])
			e.ghv.playerno = int(x["GhvPlayerno"])
			e.ghv.p2getp1state = x["P2getp1state"]
			e.ghv.forcestand = x["Forcestand"]
			e.ghv.forcecrouch = x["Forcecrouch"]
			e.pause_bool = true # the hit pause's count down is after the part compared
			StateRunner.tick(e)
			return "%d %d %s %d%s" % [int(e.changing_state), e.hit_pause_time, e.state_type, int(e.down_hit_offset),
				_own_state(e)]
		"version":
			return _run_version(w, e, op)
		"bind":
			return _run_bind(w, es, op["Steps"])
		"pause":
			return _run_pause(w, es, op["Pause"])
		"explods":
			return _run_explods(w, es, op["Explods"])
		"effects":
			return _run_effects(w, es, op["Effects"])
		"shots":
			return _run_shots(w, k["chars"], es, op["Shots"])
	var targets: Array = op["Targets"] if op["Targets"] != null else []
	for i in targets.size():
		var t: Dictionary = targets[i]
		var g := Entity.new()
		g.world = w
		g.id = 60 + i
		g.move_type = t["MoveType"]
		g.changing_state = t["Changing"]
		g.ghv.hitid = int(t["Hitid"])
		g.ghv.hit_type = int(t["HitType"])
		g.char_data = e.char_data
		g.state_owner = e.char_data
		g.local_scale = e.local_scale
		g.minus = 3
		g.bind_to_id = int(t["Bound"])
		g.bind_time = int(t["BoundTime"])
		g.ghv.targeted_by = []
		for v in (t["TargetedBy"] if t["TargetedBy"] != null else []):
			g.ghv.targeted_by.append([int(v[0]), int(v[1])])
		w.run_order.append(g)
	e.targets = PackedInt32Array(op["List"] if op["List"] != null else [])
	if op["Drop"]:
		e.drop_targets()
	else:
		e.td_begin()
		e.td_exclude_id = int(op["Exclude"])
		e.td_keep_one = op["Keepone"]
		e.target_drop()
	var out := PackedStringArray(["%d %s" % [w.randseed, _ints(e.targets)]])
	for i in targets.size():
		var g: Entity = w.run_order[es.size() + i]
		var tb := ""
		for v in g.ghv.targeted_by:
			tb += "%d:%d," % [v[0], v[1]]
		out.append("%d %s to %d %d st %d %d %d" % [g.ghv.hitid, tb, g.bind_to_id, g.bind_time, g.state_no, g.prev_state_no,
			int(g.changing_state)])
	return " | ".join(out)


# All that a bind step may change of an entity, as bind_cases.go's bindChar writes it
static func _bind_char(e: Entity) -> String:
	var tb := ""
	for v in e.ghv.targeted_by:
		tb += "%d:%d," % [v[0], v[1]]
	return "%d f %s off %s %s %s pushed %d life %d pow %d kill %d gh %d ch %d dh %d hid %d tb %s tg %s%s%s" % [e.id, _h(e.facing),
		_h(e.ghv.xoff), _h(e.ghv.yoff), _h(e.ghv.zoff), int(e.pushed), e.life, e.power, int(e.ghv.kill), int(e.get_hit),
		int(e.changing_state), int(e.down_hit_offset), e.ghv.hitid, tb, _ints(e.targets), _bind(e), _own_state(e)]


static func _dist(f: float) -> String:
	return "nan" if is_nan(f) else _h(f)


# The binds' steps, as bind_cases.go's runBind takes them: each through the call the generated code or the tick makes
static func _run_bind(w: World, es: Array[Entity], steps: Array) -> String:
	w.intro = 0
	w.game_width = 320.0
	var last := []
	for e in es:
		e.life_max = 1000
		e.char_data.constants["data.power"] = 3000
		e.power = 500
		e.physics = "N"
		e.ghv.xoff = 3.0
		e.ghv.yoff = 5.0
		e.ghv.zoff = 7.0
		e.char_data.constants["movement.down.gethit.offset.x"] = 0.0
		e.char_data.constants["movement.down.gethit.offset.y"] = 15.0
		e.char_data.constants["size.head.pos.x"] = 7.0 * last.size() - 5.0
		e.char_data.constants["size.head.pos.y"] = -90.5
		e.char_data.constants["size.mid.pos.x"] = 3.0 - 4.0 * last.size()
		e.char_data.constants["size.mid.pos.y"] = S.f32(-60.3)
		last.append(_bind_char(e))
	var out := PackedStringArray()
	for s in steps:
		var e := es[int(s["C"])]
		for g in es:
			g.minus = 3
		e.minus = int(s["Minus"])
		var at := [_f(s["At"][0]), _f(s["At"][1]), _f(s["At"][2])]
		var line: String = s["What"]
		e.tg_begin()
		e.tg_id = int(s["Id"])
		e.tg_value = int(s["Value"])
		match s["What"]:
			"bind":
				e.tg_time = int(s["Time"])
				e.tg_pos = Vector3(at[0], at[1], at[2])
				e.target_bind()
			"state":
				e.target_state()
			"facing":
				e.target_facing()
			"to":
				e.bt_begin()
				e.tg_id = int(s["Id"])
				e.tg_time = int(s["Time"])
				e.tg_pos = Vector3(at[0], at[1], at[2])
				e.tg_part = ["H", "M", ""][int(s["Value"])]
				e.bind_to_target()
			"vel":
				e.tg_pos = Vector3(at[0], at[1], at[2])
				e.target_vel_set(int(s["Axis"]))
			"life":
				e.tg_kill = s["Kill"]
				e.tg_absolute = s["On"]
				e.target_life_add()
			"power":
				e.target_power_add()
			"set":
				w.camera.pos[0] = _f(s["Cam"])
				e.call(["pos_set_x", "pos_set_y", "pos_set_z"][int(s["Axis"])], at[int(s["Axis"])])
			"add":
				e.call(["pos_add_x", "pos_add_y", "pos_add_z"][int(s["Axis"])], at[int(s["Axis"])])
			"place":
				StateRunner.place_held(e)
			"tick":
				if e.bind_time > 0:
					StateRunner.tick_bind(e)
			"move":
				e.down_hit_offset = s["On"]
				e.pos_update()
			"drop":
				e.td_begin()
				e.td_exclude_id = int(s["Id"])
				e.td_keep_one = s["On"]
				e.target_drop()
			"exit":
				w.exit_target(e)
			"gethit":
				e.get_hit = s["On"]
			"dist":
				var o := es[int(s["Other"])]
				line += " " + _dist(e.dist_x(o, e)) + " " + _dist(e.dist_y(o, o))
		for i in es.size():
			var now := _bind_char(es[i])
			if now != last[i]:
				last[i] = now
				line += " / " + now
		out.append(line)
	return " | ".join(out)


# All that a pause step may change of an entity, as pause_cases.go's pauseChar writes it
static func _pause_char(e: Entity) -> String:
	var snd := ""
	for x in e.explods:
		snd += " spark %d:%d:%s:%s:%s:%s:%d" % [x.owner_id, x.anim_no, x.anim_ffx, _h(x.relative.x), _h(x.relative.y), _h(x.facing),
			x.sprpriority]
	return "%d mt %d %d prev %d %d dark %d ut %d pb %d at %d super %s %s fall %s def %s hits %d %d %d ht %d ak %d fc %d dr %d hb %d %d tg %s pt %d pos %s %s %s%s" % [
		e.id, e.super_move_time, e.pause_move_time, e.prev_super_move_time, e.prev_pause_move_time, e.ignore_darken_time,
		e.unhittable_time, int(e.pause_bool), e.act_tmp, _h(e.super_defense_mul), _h(e.super_defense_mul_buffer),
		_h(e.fall_defense_mul), _h(e.final_defense), e.hit_count, e.unique_hit_count, e.received_hits, e.hit_tmp, e.atk_tmp,
		e.ghv.fallcount, e.ghv.down_recovertime, e.hitby[0][0], e.hitby[0][1], _ints(e.targets), e.pause_time_left(),
		_h(e.pos.x), _h(e.pos.y), _h(e.pos.z), snd] + _over(e)


# A character's commands that only say how they were stepped (World.command_update)
class SaidCommands extends CommandList:
	var said := ""

	func _init() -> void:
		super(null)

	func input_update(_held: int, _fb_flip: bool) -> void:
		pass

	func step(hold := false, extratime := 0) -> void:
		said = "%d %d" % [int(hold), extratime]


# The two pauses and the global flags, as pause_cases.go's pauseWorld writes them
static func _pause_world(w: World) -> String:
	return "%d %d %d %d / %d %d %d %d / %d %d %d %d" % [w.super_time, w.super_time_buffer, w.super_player_no, w.super_end_cmd_buf_time,
		w.pause_time, w.pause_time_buffer, w.pause_player_no, w.pause_end_cmd_buf_time, int(w.assert_no_ko_slow),
		int(w.assert_timer_freeze), int(w.assert_intro), int(w.assert_round_not_over)]


# The pauses' steps, as pause_cases.go's runPause takes them: each through the call the generated code or the tick makes
static func _run_pause(w: World, es: Array[Entity], op: Dictionary) -> String:
	w.intro = 0
	w.super_time = int(op["Super"][0])
	w.super_time_buffer = int(op["Super"][1])
	w.super_player_no = int(op["Super"][2])
	w.super_end_cmd_buf_time = int(op["Super"][3])
	w.pause_time = int(op["Pause"][0])
	w.pause_time_buffer = int(op["Pause"][1])
	w.pause_player_no = int(op["Pause"][2])
	w.pause_end_cmd_buf_time = int(op["Pause"][3])
	w.common_anims = TraceLib.common_set("0:5,100:5") # a common action 7 does not exist
	var last := []
	for i in es.size():
		var e := es[i]
		var x: Dictionary = op["Chars"][i]
		e.super_move_time = int(x["Move"][0])
		e.pause_move_time = int(x["Move"][1])
		e.prev_super_move_time = int(x["Prev"][0])
		e.prev_pause_move_time = int(x["Prev"][1])
		e.ignore_darken_time = int(x["Dark"])
		e.hit_pause_time = int(x["HitPause"])
		e.super_defense_mul = _f(x["Mul"][0])
		e.super_defense_mul_buffer = _f(x["Mul"][1])
		e.fall_defense_mul = _f(x["Mul"][2])
		e.custom_defense = _f(x["Mul"][3])
		e.defense_mul_delay = x["Delay"]
		e.char_data.constants["data.defence"] = int(x["Defence"])
		e.char_data.constants["data.fall.defence_up"] = int(x["DefenceUp"])
		e.state_no = int(x["StateNo"])
		e.state_time = int(x["StateTime"])
		e.hit_count = int(x["Hits"][0])
		e.unique_hit_count = int(x["Hits"][1])
		e.received_hits = int(x["Hits"][2])
		e.ghv.fallcount = int(x["Fallcount"])
		e.ghv.down_recovertime = int(x["Recover"])
		e.ghv.xoff = _f(x["Offset"][0])
		e.ghv.yoff = _f(x["Offset"][1])
		e.ghv.zoff = _f(x["Offset"][2])
		e.key_ctrl = false # its keys change its state, which the traces see
		e.commands = SaidCommands.new()
		e.char_data.table["input.pauseonhitpause"] = 1.0 if x["Buffers"] else 0.0
		e.char_data.table["input.fbflipenemydistance"] = -1.0 # the engine's default
		last.append(_pause_char(e))
	var world_last := _pause_world(w)
	var out := PackedStringArray()
	for s in op["Steps"]:
		var e := es[int(s["C"])]
		var line: String = s["What"]
		match s["What"]:
			"pause":
				w.pause_end_cmd_buf_time = int(s["End"])
				e.set_pause_time(int(s["Time"]), int(s["Move"]))
			"super":
				w.super_end_cmd_buf_time = int(s["End"])
				e.sp_time = int(s["Time"])
				e.sp_move_time = int(s["Move"])
				e.sp_unhittable = s["On"]
				e.sp_p2_def_mul = _f(s["F"])
				e.sp_anim = int(s["Anim"])
				e.sp_ffx = s["Ffx"]
				e.sp_pos = Vector3(_f(s["At"][0]), _f(s["At"][1]), 0.0)
				e.super_pause()
			"flags":
				w.assert_no_ko_slow = true
				w.assert_timer_freeze = true
				w.assert_intro = true
				w.assert_round_not_over = true
			"timers":
				w.step_pauses()
			"prepare":
				e.minus = 3
				StateRunner.action_prepare(e)
			"update":
				w.update_tick(e)
			"hitadd":
				e.hit_add(int(s["Time"]))
			"state":
				e.move_type = s["Ffx"]
				e.state_no = int(s["Time"])
				e.state_time = int(s["Move"])
				e.hit_pause_time = int(s["End"])
		for i in es.size():
			var now := _pause_char(es[i])
			if now != last[i]:
				last[i] = now
				line += " / " + now
		var now_world := _pause_world(w)
		if now_world != world_last:
			world_last = now_world
			line += " / world " + now_world
		if s["What"] == "commands":
			for g in es:
				g.no_auto_turn = true # the turn itself is the char cases'; what lets it happen is what buffers no command
			w.command_update()
			for g in es:
				line += " / " + (g.commands as SaidCommands).said
		out.append(line)
	return " | ".join(out)


# A set of a case's actions, their totals as IKEMEN GO's reader computes them (anim.go 413-435), with their boxes where it gives any
static func _actions(j: Dictionary) -> AnimClock.AnimSet:
	var set := AnimClock.AnimSet.new()
	var starts := [PackedInt32Array([0]), PackedInt32Array([0])]
	var bits := [PackedInt32Array(), PackedInt32Array()]
	for no in j:
		var times := PackedInt32Array(j[no]["Times"])
		var loop := int(j[no]["Loop"])
		var total := -1
		var looping := 0
		var before := 0
		if times[-1] != -1:
			total = 0
			for i in times.size():
				total += times[i]
				if i < loop:
					before += times[i]
				else:
					looping += times[i]
		set.numbers.append(int(no))
		set.first.append(set.times.size())
		set.times.append_array(times)
		set.loop_starts.append(loop)
		set.total_times.append(total)
		set.loop_times.append(looping)
		set.pre_loop_times.append(before)
		for elem in times.size():
			for group in 2:
				var boxes = j[no]["Boxes"][elem][group] if j[no].get("Boxes") != null else null
				for box in (boxes if boxes != null else []):
					for v in box:
						bits[group].append(("0x" + String(v)).hex_to_int())
				starts[group].append(bits[group].size() / 4)
	set.first.append(set.times.size())
	set.clsn1_first = starts[0]
	set.clsn2_first = starts[1]
	set.clsn1 = bits[0]
	set.clsn2 = bits[1]
	return set


static func _v3(v) -> Vector3:
	return Vector3(_f(v[0]), _f(v[1]), _f(v[2]))


static func _h3(v: Vector3) -> String:
	return "%s,%s,%s" % [_h(v.x), _h(v.y), _h(v.z)]


# All that the runtime keeps of an explod but its look, as explod_cases.go's explodState writes it
static func _explod_state(x) -> String:
	return "%d of %d %d%s t %d at %d to %d %d %s %s rm %d pos %s %s %s in %s rel %s off %s v %s f %s %s %s pr %d %d held %d an %d %d %d %d" % [
		x.id, x.owner_id, x.anim_no, x.anim_ffx, x.time, x.timestamp, x.bind_id, x.bind_time, x.postype, x.space,
		x.remove_time, _h3(x.pos), _h3(x.old_pos), _h3(x.new_pos), _h3(x.inter_pos), _h3(x.relative), _h3(x.offset), _h3(x.velocity),
		_h(x.facing), _h(x.relative_facing), _h(x.vfacing), x.sprpriority, x.layer, int(x.held), x.anim.cur_elem, x.anim.cur_elem_time,
		x.anim.cur_time, int(x.anim.loop_end)]


# The explods' steps, as explod_cases.go's runExplods takes them: each through the call the generated code or the tick makes
static func _run_explods(w: World, es: Array[Entity], op: Dictionary) -> String:
	w.game_width = _f(op["Width"])
	w.camera.screen_pos[0] = _f(op["Cam"][0])
	w.camera.scale = _f(op["Cam"][1])
	w.camera.zoff = _f(op["Cam"][2])
	w.camera.aspectcorrection = 0.0
	w.camera.zoomanchorcorrection = 0.0
	w.match_time = int(op["Tick"])
	w.common_anims = _actions(op["Common"])
	w.tick_count_f = 0.0
	w.last_tick = 0.0
	for i in es.size():
		es[i].char_data.mugen_version = [int(op["Mugen"][i][0]), int(op["Mugen"][i][1])]
		es[i].char_data.anims = _actions(op["Actions"][i])
		es[i].anim = Entity.AnimClock.new(_actions({"0": {"Times": [-1], "Loop": 0}}), 0)
		es[i].palfx.e_add.x = 11 + i
		if op["Images"][i]:
			es[i].after_image = Entity.AfterImage.new(es[i].char_data)
			es[i].after_image.time = -1
			es[i].after_image.length = 3
			es[i].after_image.framegap = 1
			es[i].after_image.setup()
	w.run_order.clear()
	for i in op["Order"]:
		w.run_order.append(es[int(i)])
	var last := {}
	var out := PackedStringArray()
	for s in op["Steps"]:
		var e := es[int(s["C"])]
		var line: String = s["What"]
		match s["What"]:
			"make":
				if e.explod_begin():
					var x = e.explod
					var j: Dictionary = s["Made"]
					x.id = int(j["Id"])
					x.anim_no = int(j["Anim"])
					x.anim_ffx = j["Ffx"]
					x.sprpriority = int(j["Prio"])
					x.layer = int(j["Layer"])
					x.ontop = j["Ontop"]
					x.under = j["Under"]
					x.bind_time = int(j["Bind"])
					x.remove_time = int(j["Remove"])
					x.super_move_time = int(j["Supermove"])
					x.pause_move_time = int(j["Pausemove"])
					x.relative = _v3(j["Pos"])
					x.velocity = _v3(j["Vel"])
					x.accel = _v3(j["Accel"])
					x.scale = Vector2(_f(j["Scale"][0]), _f(j["Scale"][1]))
					x.relative_facing = _f(j["Facing"])
					x.vfacing = _f(j["Vfacing"])
					x.remove_on_get_hit = j["OnHit"]
					x.ignore_hit_pause = j["Hitpause"]
					x.own_pal = j["OwnPal"]
					x.postype = j["Postype"]
					x.space = j["Space"]
					e.explod_end()
			"game":
				if e.game_anim_begin():
					var j: Dictionary = s["Made"]
					e.explod.relative = _v3(j["Pos"])
					if j["Under"]:
						e.explod.layer = 0
					e.explod.anim_ffx = j["Ffx"]
					e.explod.anim_no = int(j["Anim"])
					e.char_data.constants["size.draw.offset.x"] = _f(j["Scale"][0])
					e.char_data.constants["size.draw.offset.y"] = _f(j["Scale"][1])
					e.game_anim_end()
					e.char_data.constants["size.draw.offset.x"] = 0.0
					e.char_data.constants["size.draw.offset.y"] = 0.0
			"frame":
				w.next_add_time = _f(s["Spd"])
				for g in es:
					g.update_explods(s["Begins"], s["Ends"])
				if s["Ends"]:
					w.match_time += 1
			"pauses":
				w.super_time = int(s["Super"])
				w.pause_time = int(s["Pause"])
			"char":
				e.pos = _v3(s["Places"][0])
				e.inter_pos = _v3(s["Places"][1])
				e.offset = Vector2(_f(s["Places"][2][0]), _f(s["Places"][2][1]))
				e.act_tmp = int(s["Acttmp"])
				e.state_no = int(s["State"])
				e.get_hit = s["Hit"]
				e.spr_priority = int(s["Prio"])
				e.ignore_darken_time = int(s["Dark"])
				e.invisible = s["Invisible"]
			"remove":
				e.remove_explods(int(s["Id"]))
			"dust":
				e.dust_count = int(s["Acttmp"])
				var at := _v3(s["Places"][0])
				e.make_dust(at.x, at.y, at.z, int(s["Id"]))
			"fall":
				var g = e.ghv
				g.fall_envshake_time = int(s["Shake"][0])
				g.fall_envshake_ampl = int(s["Shake"][1])
				g.fall_envshake_freq = _f(s["Wave"][0])
				g.fall_envshake_phase = _f(s["Wave"][1])
				g.fall_envshake_mul = _f(s["Wave"][2])
				g.fall_envshake_dir = _f(s["Wave"][3])
				g.fall_envshake_diradd = _f(s["Wave"][4])
				g.fall_envshake_decay = _f(s["Wave"][5])
				var shake = w.env_shake
				shake.clear()
				shake.time = 77
				e.fall_env_shake()
				e.fall_env_shake()
				line += " %d %d %s %s %s %s %s %s %s left %d" % [shake.time, shake.cur_time, _h(shake.ampl), _h(shake.freq), _h(shake.phase),
						_h(shake.mul), _h(shake.dir), _h(shake.diradd), _h(shake.decay), g.fall_envshake_time]
				for oc in es:
					line += " %d" % e.fall_shake_ampl(oc)
		var names := {}
		for p in es.size():
			var l := es[p].explods
			for i in l.size():
				names[l[i]] = "%d.%d" % [p, i]
				var now := _explod_state(l[i])
				if now != last.get(l[i], ""):
					last[l[i]] = now
					line += " / %d.%d %s" % [p, i, now]
			line += " / %d: %d" % [p, l.size()]
			for id in [-1, 0, 1]:
				line += " %d" % es[p].num_explod(id)
		if s["What"] == "frame":
			var drawn := PackedStringArray()
			for g in w.run_order:
				g.cue_after_images(s["Ends"])
			for item in DrawOrder.of(w):
				if item.image != null:
					drawn.append("P%d~%d %d" % [es.find(item.entity), item.step, int(item.undarkened())])
					continue
				var fx = item.palfx()
				var whose: int = 0 if fx == null else fx.e_add.x
				if item.explod == null:
					drawn.append("P%d %d %d" % [es.find(item.entity), int(item.undarkened()), whose])
					continue
				var x = item.explod
				var at: Vector2 = x.draw_pos()
				var size: Vector2 = x.draw_scale()
				drawn.append("%s %s %s %s %s %s %d %d %d" % [names[x], _h(at.x), _h(at.y), _h(size.x), _h(size.y), _h(x.action_scale()),
						int(x.space == "screen"), int(item.undarkened()), whose])
			line += " / drawn " + "; ".join(drawn)
		out.append(line)
	return " | ".join(out)


# All that the runtime keeps of a projectile, as proj_cases.go's shotState writes it
static func _shot_state(p) -> String:
	var h = p.hitdef
	var an := "none" if p.anim == null else "%d %d %d %d shows %d" % [p.anim.cur_elem, p.anim.cur_elem_time, p.anim.cur_time, int(p.anim.loop_end),
		p.cur_frame - p.anim.base]
	return ("%d of %d st %d %d pos %s %s %s v %s f %s sc %s %s cs %s %s rm %d %d hits %d miss %d %d pr %d %d b %d %d %d %d hp %d fz %d ct %d " +
		"held %d an %s hd %d chain %d %s by %d %d %d %d gd %s %s %s %s jg %d ho %d mul %s") % [p.id, p.owner.id, p.status, p.anim_no,
		_h3(p.pos), _h3(p.old_pos), _h3(p.inter_pos), _h3(p.velocity), _h(p.facing), _h(p.scale.x), _h(p.scale.y), _h(p.clsn_scale.x),
		_h(p.clsn_scale.y), int(p.remove), p.remove_time, p.hits, p.miss_time, p.miss_left, p.priority, p.sprpriority, p.edge_bound, p.stage_bound,
		p.height_bound.x, p.height_bound.y, p.hit_pause, int(p.frozen), int(p.contact), int(p.held), an, h.attr, h.chainid, _ints(h.nochainid),
		h.state_pn, h.playerno, h.playerid, h.projid, _h(h.guard_dist_x[0]), _h(h.guard_dist_x[1]), _h(h.guard_dist_y[0]), _h(h.guard_dist_y[1]),
		h.air_juggle, h.hitonce, _h(p.attack_mul[0])]


static func _shot_char(w: World, e: Entity) -> String:
	var p := e.palfx
	return "%d %d lt %d a %d fx %d %d %d %d %s%s" % [int(e.in_guard_dist), e.atk_tmp, int(e.hitdef.ltypehit), {"S": 1, "C": 2, "A": 4, "L": 8}[e.state_type],
		p.time, p.add.x, p.mul.y, p.sinadd.z, _hit_state(w, e), _own_state(e)]


static func _shot_triggers(e: Entity) -> String:
	var out := str(e.num_proj())
	for id in [-1, 0, 1, 2]:
		out += " %d:%d:%d:%d:%d" % [e.num_proj_id(id), e.proj_hit_time(id), e.proj_guarded_time(id), e.proj_contact_time_of(id), e.proj_cancel_time(id)]
	return out


# A projectile, with the case's parameters, as the generated code makes one
static func _make_shot(e: Entity, j: Dictionary) -> void:
	var was := e.minus
	var number := e.player_no
	var players := e.world.players
	var of := e.char_data
	var states := e.state_owner
	var plays := e.anim_owner
	e.minus = int(j["Minus"])
	if j.has("Helper"): # it is one of that player's as it makes it, of his character (proj_cases.go's asHelper)
		e.char_data = players[int(j["Helper"]) - 1].char_data
		if states == of:
			e.state_owner = e.char_data
		if plays == of:
			e.anim_owner = e.char_data
		e.helper_index = 1
		e.player_no = int(j["Helper"]) - 1
		if j.has("Size"):
			e.own_sizes = {"size.xscale": _f(j["Size"][0]), "size.yscale": _f(j["Size"][1]), "size.proj.doscale": _f(j["Size"][2])}
		e.world.players = players.filter(func(p: Entity) -> bool: return p != e)
	if e.proj_begin():
		var p := e.projectile
		var hd := p.hitdef
		var dist := [hd.guard_dist_x, hd.guard_dist_y]
		_set_hit_def(hd, j["Hit"])
		if not j["Dist"]:
			hd.guard_dist_x = dist[0]
			hd.guard_dist_y = dist[1]
		hd.air_juggle = int(j["Juggle"])
		hd.p2stateno = int(j["P2stateno"])
		hd.p2getp1state = j["P2getp1state"]
		if j.get("Fx") != null:
			hd.palfx = Entity.PalFx.new()
			hd.palfx.clear(true)
			_ask_effect(hd.palfx, j["Fx"])
			hd.palfx.invertblend = int(j["Fx"]["Blend"])
		p.id = int(j["Id"])
		p.remove = j["Goes"]
		p.remove_time = int(j["Remove"])
		p.miss_time = int(j["Miss"])
		p.hits = int(j["Hits"])
		p.priority = int(j["Priority"])
		p.sprpriority = int(j["Prio"])
		p.scale = Vector2(_f(j["Scale"][0]), _f(j["Scale"][1]))
		p.velocity = _v3(j["Vel"])
		p.offset = _v3(j["Off"])
		p.postype = j["Postype"]
		if j["Bounds"] != null:
			p.edge_bound = int(j["Bounds"][0])
			p.stage_bound = int(j["Bounds"][1])
			p.height_bound = Vector2i(int(j["Bounds"][2]), int(j["Bounds"][3]))
		p.set_anim(j["Ffx"], int(j["Anim"]))
		e.proj_end()
	e.minus = was
	e.own_sizes = {}
	e.helper_index = 0
	e.player_no = number
	e.char_data = of
	e.state_owner = states
	e.anim_owner = plays
	e.world.players = players


# proj_cases.go's shotMuls
const SHOT_MULS := {"attack.lifetopowermul": 0.7, "gethit.lifetopowermul": 0.6, "lifetodizzypointsmul": 1.8, "lifetoguardpointsmul": 1.5,
	"lifetoredlifemul": 0.75}


# The projectiles' steps, as proj_cases.go's runShots takes them: each through the calls the generated code and the tick make
static func _run_shots(w: World, js: Array, es: Array[Entity], op: Dictionary) -> String:
	w.game_width = _f(op["Width"])
	w.camera.screen_pos[0] = _f(op["CamX"])
	w.camera.scale = _f(op["CamScale"])
	w.camera.xmin_cam = _f(op["CamEnds"][0])
	w.camera.xmax_cam = _f(op["CamEnds"][1])
	w.xmin = _f(op["Ends"][0])
	w.xmax = _f(op["Ends"][1])
	w.common_anims = _actions(op["Common"])
	w.tick_count_f = 0.0
	w.last_tick = 0.0
	for i in es.size():
		var e := es[i]
		e.char_data.mugen_version = [int(op["Mugen"][i][0]), int(op["Mugen"][i][1])]
		e.char_data.anims = _actions(op["Actions"][i])
		e.palfx.e_add.x = 11 + i
		var d: Array = op["Dist"][i]
		var given := {"size.proj.doscale": int(op["Doscale"][i]), "size.proj.attack.dist": _f(d[0]), "size.proj.attack.dist.width.back": _f(d[1]),
			"size.proj.attack.dist.height.top": _f(d[2]), "size.proj.attack.dist.height.bottom": _f(d[3]), "size.proj.attack.dist.depth.top": _f(d[4]),
			"size.proj.attack.dist.depth.bottom": _f(d[5])}
		e.char_data.constants.merge(given, true)
		for key in SHOT_MULS:
			e.char_data.table["default." + key] = S.f32(SHOT_MULS[key])
			e.char_data.table["super." + key] = S.f32(S.f32(SHOT_MULS[key]) / 4.0)
	_swap_anims(js, es)
	for e in es:
		e.hitdef.finalize(e)
	w.run_order.clear()
	for i in op["Order"]:
		w.run_order.append(es[int(i)])
	var last := {}
	var out := PackedStringArray()
	for s in op["Steps"]:
		var e := es[int(s["C"])]
		var line: String = s["What"]
		match s["What"]:
			"make":
				_make_shot(e, s["Made"])
			"frame":
				w.next_add_time = _f(s["Spd"])
				w.update_projectiles(s["Begins"], s["Ends"])
				if s["Ends"]:
					w.trade_projectiles()
					for g in w.sorted_order():
						w.hit_detection_player(g)
					for g in w.run_order:
						w.hit_detection_projectile(g)
					for g in es:
						StateRunner.tick_contact(g)
					for p in w.projectiles:
						p.tick()
				for p in w.projectiles:
					p.cue(s["Next"][0], s["Next"][1])
			"pauses":
				w.super_time = int(s["Super"])
				w.pause_time = int(s["Pause"])
			"char":
				var x: Dictionary = s["Char"]
				e.pos.x = _f(x["Pos"][0])
				e.pos.y = _f(x["Pos"][1])
				e.facing = _f(x["Facing"])
				e.attack_mul[0] = _f(x["Attack"])
				e.act_tmp = int(x["Acttmp"])
				e.hit_tmp = int(x["Hittmp"])
				e.changing_state = x["Changing"]
				e.prev_fall_flag = x["FellBack"]
				e.state_type = x["StateType"]
				e.move_type = x["MoveType"]
				e.state_no = int(x["StateNo"])
				e.life = int(x["Life"])
				e.ignore_darken_time = int(x["Dark"])
				e.get_hit = x["GetHit"]
				e.guard_flag = x["Guarding"]
				e.disabled = x["Out"] == 1
				e.standby = x["Out"] == 2
				e.ko = false
				e.ghv.targeted_by = []
				for v in (x["TargetedBy"] if x["TargetedBy"] != null else []):
					e.ghv.targeted_by.append([int(v[0]), int(v[1])])
				e.ghv.hitshaketime = 0
				e.ghv.damage = 0
				e.in_guard_dist = false
				e.unhittable_time = 0
		if Unported.reason != "":
			if not Unported.reason.contains("a blow with P in its hitflag"):
				push_error("shots: " + Unported.reason)
			return "stop" if Unported.reason.contains("a blow with P in its hitflag") else "? " + Unported.reason
		var names := {}
		var count := PackedInt32Array()
		count.resize(es.size())
		for p in w.projectiles:
			names[p] = "%d.%d" % [p.player_no, count[p.player_no]]
			count[p.player_no] += 1
		for i in es.size():
			for p in w.projectiles:
				if p.player_no == i:
					var now := _shot_state(p)
					if now != last.get(p, ""):
						last[p] = now
						line += " / %s %s" % [names[p], now]
			line += " / %d: %d" % [i, w.projectiles_of(i)]
		for i in es.size():
			var now := _shot_char(w, es[i])
			if now != last.get(i, ""):
				last[i] = now
				line += " / P%d %s" % [i, now]
			line += " / %d says %s" % [i, _shot_triggers(es[i])]
		if s["What"] == "frame":
			var drawn := PackedStringArray()
			for item in DrawOrder.of(w):
				var whose: int = 0 if item.palfx() == null else item.palfx().e_add.x
				if item.projectile == null and item.explod == null:
					drawn.append("P%d %d %d" % [es.find(item.entity), int(item.undarkened()), whose])
					continue
				var x = item.projectile if item.projectile != null else item.explod
				var name: String = "shot " + names[x] if item.projectile != null else "%d.%d" % [es.find(item.entity), item.entity.explods.find(x)]
				var at: Vector2 = x.draw_pos()
				var size: Vector2 = x.draw_scale()
				drawn.append("%s %s %s %s %s %s %d %d %d" % [name, _h(at.x), _h(at.y), _h(size.x), _h(size.y), _h(x.action_scale()),
						int(item.explod != null and x.space == "screen"), int(item.undarkened()), whose])
			line += " / rand %d shake %d %s / drawn %s" % [w.randseed, w.env_shake.time, _h(w.env_shake.ampl), "; ".join(drawn)]
		out.append(line)
	return " | ".join(out)


static func _i3(v) -> Vector3i:
	return Vector3i(int(v[0]), int(v[1]), int(v[2]))


static func _colours(v: Vector3i) -> String:
	return "[%d %d %d]" % [v.x, v.y, v.z]


static func _effect_state(p) -> String:
	return "%d %d %d add %s mul %s color %s invert %d %d neg %d" % [int(p.enable), p.time, p.sin_time, _colours(p.e_add), _colours(p.e_mul),
			_h(p.e_color), int(p.e_invertall), p.e_invertblend, int(p.e_allow_neg)]


static func _ask_effect(p, j: Dictionary) -> void:
	if not j["NoTime"]:
		p.time = int(j["Time"])
	p.color = _f(j["Color"])
	p.add = _i3(j["Add"])
	p.mul = _i3(j["Mul"])
	p.sinadd = _i3(j["Sinadd"])
	p.sin_period = int(j["Period"])
	p.invertall = j["Invert"]


# The palette effects', the afterimages' and the shake's steps, as effect_cases.go's runEffects takes them
static func _run_effects(w: World, es: Array[Entity], op: Dictionary) -> String:
	const KINDS := ["none", "add", "sub", "subadd", "default"]
	for i in es.size():
		var e := es[i]
		e.char_data.mugen_version = [int(op["Mugen"][i][0]), int(op["Mugen"][i][1])]
		e.local_scale = _f(op["Localscl"][i])
		e.constants["size.xscale"] = _f(op["Xscale"][i][0])
		e.constants["size.yscale"] = _f(op["Xscale"][i][1])
		e.anim = Entity.AnimClock.new(_actions({"0": {"Times": [-1], "Loop": 0}}), 0)
	var out := PackedStringArray()
	for s in op["Steps"]:
		var e := es[int(s["C"])]
		var line: String = s["What"]
		match s["What"]:
			"palfx":
				var j: Dictionary = s["Fx"]
				var p = [e.palfx, w.all_palfx, w.bg_palfx][int(s["On"])]
				match int(s["On"]):
					0:
						p.begin(e.char_data)
					1:
						p.clear()
					2:
						p.begin_stage()
				_ask_effect(p, j)
			"images":
				var j: Dictionary = s["Images"]
				e.after_image = Entity.AfterImage.new(e.char_data)
				var ai := e.after_image
				ai.time = int(j["Time"])
				ai.length = int(j["Length"])
				ai.timegap = int(j["Timegap"])
				ai.framegap = int(j["Framegap"])
				ai.trans = KINDS[int(j["Trans"])]
				ai.alpha = Vector2i(int(j["Alpha"][0]), int(j["Alpha"][1]))
				ai.set_color(int(j["Color"]))
				ai.pal_invert = j["Invert"]
				ai.pal_bright = _i3(j["Bright"])
				ai.pal_contrast = _i3(j["Contrast"])
				ai.pal_postbright = _i3(j["Postbright"])
				ai.pal_add = _i3(j["Add"])
				ai.pal_mul = _v3(j["Mul"])
				ai.ignore_hit_pause = j["Hitpause"]
				ai.setup()
			"imagetime":
				if e.has_after_image():
					e.after_image.time = int(s["Time"])
					e.after_image.clock = 0
			"shake":
				var shake = w.env_shake
				shake.clear()
				shake.time = int(s["Time"])
				shake.ampl = _f(s["Wave"][0])
				shake.freq = _f(s["Wave"][1])
				shake.phase = _f(s["Wave"][2])
				shake.mul = _f(s["Pos"][0])
				shake.dir = _f(s["Pos"][1])
				shake.diradd = _f(s["Offset"][0])
				shake.decay = _f(s["Offset"][1])
				shake.start()
			"char":
				e.inter_pos = Vector3(_f(s["Pos"][0]), _f(s["Pos"][1]), 0)
				e.offset = Vector2(_f(s["Offset"][0]), _f(s["Offset"][1]))
				e.facing = _f(s["Facing"])
				e.spr_priority = int(s["Prio"])
				e.cur_frame = int(s["Elem"])
				e.act_tmp = int(s["Acttmp"])
				e.hit_pause_time = int(s["Hitpause"])
				e.ghv.hitshaketime = int(s["Shaken"])
				e.state_time = int(s["StateTime"])
				e.ignore_darken_time = int(s["Darken"])
				e.invisible = s["Invisible"]
				e.pause_bool = s["Paused"]
				e.angle_draw = s["Turned"]
				e.angle = _f(s["Angle"])
				e.angle_draw_scale = Vector2(_f(s["Scale"][0]), _f(s["Scale"][1]))
				e.trans = KINDS[int(s["Trans"])]
				e.alpha = Vector2i(int(s["Alpha"][0]), int(s["Alpha"][1]))
			"tick":
				for x in es:
					if not x.pause_bool:
						x.palfx.step()
					line += " / " + _effect_state(x.palfx)
				w.all_palfx.step()
				w.bg_palfx.step()
				w.env_shake.update()
				var shake = w.env_shake
				line += " / %s / %s / shake %d %d %s %s" % [_effect_state(w.all_palfx), _effect_state(w.bg_palfx), shake.time, shake.cur_time,
						_h(0.0 if absf(shake.offset.x) < 1e-12 else shake.offset.x), _h(0.0 if absf(shake.offset.y) < 1e-12 else shake.offset.y)]
			"cue":
				for i in es.size():
					var x := es[i]
					x.cue_after_images(s["Ends"])
					line += " / %d %d" % [i, int(x.after_image != null)]
					if x.after_image != null:
						for pair in x.after_image.drawn:
							var d = pair[0]
							var p = x.after_image.steps[pair[1]]
							line += " ; %d at %s %s f %s pr %d dark %d of it t %d [%d %d] add %s mul %s color %s invert %d %d size %s %s turned %s" % [d.element,
									_h(d.place.x), _h(d.place.y), _h(d.facing), d.priority, int(d.undarkened), KINDS.find(x.after_image.trans),
									x.after_image.alpha.x, x.after_image.alpha.y, _colours(p.e_add), _colours(p.e_mul), _h(p.e_color),
									int(p.e_invertall), p.e_invertblend, _h(d.size.x), _h(d.size.y), _h(d.angle)]
					if not x.invisible:
						var at := x.draw_pos()
						var size := x.draw_scale()
						line += " ; %d at %s %s f %s pr %d dark %d t %d [%d %d] size %s %s turned %s" % [x.cur_frame, _h(at.x), _h(at.y), _h(x.facing), x.spr_priority,
								int(x.ignore_darken_time > 0), KINDS.find(x.trans), x.alpha.x, x.alpha.y, _h(size.x), _h(size.y), _h(x.draw_angle())]
		out.append(line)
	return " | ".join(out)


# What goes by the character's version, or by its state's owner's while a state's own code runs, as the generated code calls it
static func _run_version(w: World, e: Entity, op: Dictionary) -> String:
	match op["What"]:
		"lifeadd":
			w.intro = 0
			e.life_max = 1000
			e.la_begin()
			e.la_kill = op["Kill"]
			e.la_absolute = op["Absolute"]
			e.life_add_value(int(op["Value"]))
			return str(e.life)
		"defence":
			e.dm_value = _f(op["F"])
			e.defence_mul_set()
			return "%s %d" % [_h(e.custom_defense), int(e.defense_mul_delay)]
	var hd = e.hitdef
	hd.attr = int(op["Value"])
	hd.ground_hittime = 11
	hd.ground_slidetime = 7
	hd.guard_hittime = -2147483648 # IErr: not given
	hd.air_juggle = 4
	hd.ground_velocity[0] = -5.0
	hd.guard_velocity[0] = _f(op["F"])
	hd.ground_cornerpush_veloff = NAN
	e.juggle = 9
	for key in ["attack.lifetopowermul", "gethit.lifetopowermul", "lifetodizzypointsmul", "lifetoguardpointsmul", "lifetoredlifemul"]:
		e.char_data.table["default." + key] = 0.0 # as the oracle's character reads them: it has none
	hd.finalize(e)
	return "%d %s %d %d" % [hd.guard_hittime, _h(hd.ground_cornerpush_veloff), e.juggle, hd.state_pn]


# A player for the push and clsn kinds: the camera's fields, and its size box as actionRun leaves it, its constants, and
# an animation of one element whose Clsn1 and Clsn2 boxes are the case's, its clock known and its frame committed
# (minus 3: after its turn), or none when the case says so
static func _push_entity(w: World, j: Dictionary, id: int) -> Entity:
	var e := _entity(w, j, id)
	var p: Dictionary = j["Push"]
	e.player_type = true
	e.minus = 3
	e.offset = Vector2(_f(p["Offset"][0]), _f(p["Offset"][1]))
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


# The ko kind, as oracle/ko_cases.go's runKo: each player's life set (Char.lifeSet), then the end of its action
# (actionFinish), then the round's decision (roundEndDecision)
static func _run_ko(w: World, k: Dictionary) -> String:
	var r: Dictionary = k["Round"]
	w.intro = int(r["Intro"])
	w.cur_round_time = int(r["Time"])
	w.clutch_threshold = int(r["Clutch"])
	w.draws = int(r["Draws"])
	w.max_draws = [int(r["MaxDraws"][0]), int(r["MaxDraws"][1])]
	w.finish_type = int(r["Finish"])
	w.win_team = int(r["WinTeam"])
	w.win_type = [int(r["WinType"][0]), int(r["WinType"][1])]
	w.assert_no_ko_snd = r["NoKoSnd"]
	var es: Array[Entity] = []
	for i in k["chars"].size():
		var e := _entity(w, k["chars"][i], 56 + i)
		var p: Dictionary = k["chars"][i]["Ko"]
		e.local_scale = 1.0
		e.char_data = CharData.new("ko", {5030: ["A", "H", "N", null, null]}, {"data.ko.echo": int(p["Echo"])},
			Vector2i(320, 240))
		e.constants = e.char_data.constants
		e.state_owner = e.char_data
		e.minus = 1
		e.player_no = i
		e.team_side = int(p["Teamside"]) + 1
		e.life = int(p["Life"])
		e.life_max = int(p["LifeMax"])
		e.ko = p["Ko"]
		e.over_ko = p["OverKo"]
		e.over_alive = p["OverAlive"]
		e.ctrl = p["Ctrl"]
		e.state_no = int(p["StateNo"])
		e.state_time = 7
		e.move_type = String(p["MoveType"])
		e.changing_state = p["Changing"]
		e.pause_bool = p["Pause"]
		e.hit_pause_time = 1 if p["HitPause"] else 0
		e.ghv.playerno = int(p["GhvPlayerno"])
		e.ghv.attr = int(p["GhvAttr"])
		e.ghv.guardko = p["GuardKo"]
		e.ghv.fallflag = p["Fall"]
		e.ghv.frame = true
		e.mhv_frame = true
		e.in_guard_dist = true
		es.append(e)
	w.players = es
	w.run_order = es
	w.enemy_near_changed = false
	for i in es.size():
		if k["chars"][i]["Ko"]["Set"]:
			es[i].life_set(int(k["chars"][i]["Ko"]["To"]))
	for e in es:
		w.action_finish(e)
	var out := PackedStringArray()
	for e in es:
		var snd := _sounds(w, e)
		out.append("%d %d %d %d %d %d %d %d %d %d %d %d %d %s" % [e.life, int(e.ko), int(e.over_ko), int(e.over_alive),
			int(e.ctrl), e.state_no, e.state_time, e.ko_echo_timer, int(e.ghv.fallflag), int(e.prev_fall_flag),
			int(e.ghv.frame), int(e.mhv_frame), int(e.in_guard_dist), snd])
	var near := int(w.enemy_near_changed)
	var ended := int(w.round_end_decision())
	out.append("%d %d %d %d %d %d %d %d" % [near, ended, w.finish_type, w.win_team, w.win_type[0], w.win_type[1],
		int(w.effective_loss[0]), int(w.effective_loss[1])])
	return " | ".join(out)
