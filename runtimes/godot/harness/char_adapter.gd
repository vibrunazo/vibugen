# The runtime's Char ports' side of runner.gd, written for vibugen: builds the runtime's entities from a case the oracle
# wrote (oracle/char_cases.go), runs the ported function, and writes its result as the oracle writes IKEMEN GO's.
# Harness code, not part of the runtime.
extends RefCounted

const S := preload("res://vibugen_runtime/core/support.gd")
const Entity := preload("res://vibugen_runtime/core/entity.gd")
const World := preload("res://vibugen_runtime/core/world.gd")
const Redirect := preload("res://vibugen_runtime/core/redirect.gd")
const Unported := preload("res://vibugen_runtime/core/unported.gd")
const CharData := preload("res://vibugen_runtime/core/char_data.gd")
const AnimSet := preload("res://vibugen_runtime/core/anim_set.gd")


func _entity(j: Dictionary) -> Entity:
	var e := Entity.new()
	e.id = int(j.get("id", 0))
	e.team_side = int(j.get("teamside", 0)) + 1 # IKEMEN GO's teamside, plus 1
	e.player_no = maxi(e.team_side - 1, 0) # a number of that side
	e.disabled = j.get("disabled", false)
	e.standby = j.get("standby", false)
	e.move_type = j.get("move", "I")
	e.helper_index = int(j.get("helper", 0))
	e.player_type = e.helper_index == 0
	e.run_first = j.get("first", false)
	e.run_last = j.get("last", false)
	if j.has("x"):
		e.pos.x = S.f32_from_hex(j["x"])
		e.local_scale = S.f32_from_hex(j["localscl"])
		e.facing = S.f32_from_hex(j["facing"])
	return e


func _f3(v: Vector3) -> String:
	return "%s,%s,%s" % [S.f32_hex(v.x), S.f32_hex(v.y), S.f32_hex(v.z)]


# A posupdate case's corner push (the oracle's jsonCorner): the attacker's MoveHitVar velocity, PosFreeze, its state
# owner's version, the players' limits, the camera's view, and the getters after it in the run order
static func _corner(w: World, e: Entity, cp: Dictionary) -> void:
	e.id = 56
	e.mhv_cornerpush_veloff = S.f32_from_hex(cp["Veloff"])
	e.pos_freeze = cp["Posfreeze"]
	e.state_owner = e.char_data
	e.char_data.ikemen_version = [1, 0, 0] if cp["Ikemen"] != cp["Thrown"] else [0, 0, 0]
	if cp["Thrown"]:
		e.state_owner = CharData.new("owner", {}, {}, Vector2i(320, 240))
		e.state_owner.ikemen_version = [1, 0, 0] if cp["Ikemen"] else [0, 0, 0]
	w.super_time = int(cp["Super"])
	w.xmin = S.f32_from_hex(cp["Xmin"])
	w.xmax = S.f32_from_hex(cp["Xmax"])
	w.camera.view = int(cp["View"])
	var i := 0
	for gj in cp["Getters"]:
		var g := Entity.new()
		w.add_player(g)
		g.id = 57 + i
		i += 1
		g.player_type = gj["Player"]
		g.move_type = gj["Move"]
		g.state_type = gj["Type"]
		g.ghv.playerid = 56 if gj["Mine"] else 99
		g.ghv.projid = int(gj["Projid"])
		g.ghv.hitshaketime = int(gj["Shake"])
		g.pos = Vector3(S.f32_from_hex(gj["X"]), 0.0, 0.0)
		g.vel = Vector3(S.f32_from_hex(gj["Vx"]), 0.0, 0.0)
		g.facing = S.f32_from_hex(gj["Facing"])
		g.local_scale = S.f32_from_hex(gj["Localscl"])
		g.screen_bound = gj["Screenbound"]
		g.char_data = CharData.new("getter", {}, {"movement.stand.friction": S.f32_from_hex(gj["Stand"]),
			"movement.crouch.friction": S.f32_from_hex(gj["Crouch"])}, Vector2i(320, 240))
		g.state_owner = g.char_data
		g.constants = g.char_data.constants
		g.ghv.standfriction = S.f32_from_hex(gj["GhvFriction"][0])
		g.ghv.crouchfriction = S.f32_from_hex(gj["GhvFriction"][1])


func run_case(k: Dictionary) -> String:
	var w := World.new()
	var out := ""
	match k["kind"]:
		"posupdate":
			var e := Entity.new()
			w.add_player(e)
			w.game_width = float(k["width"])
			e.char_data = CharData.new("case", {}, {"movement.stand.friction": S.f32_from_hex(k["stand"]),
				"movement.crouch.friction": S.f32_from_hex(k["crouch"]), "movement.yaccel": S.f32_from_hex(k["yaccel"])},
				Vector2i(int(k["coord"]), int(k["coord"]) * 3 / 4))
			e.move_type = k["move"]
			e.physics = k["physics"]
			e.facing = S.f32_from_hex(k["facing"])
			e.local_scale = S.f32_from_hex(k["localscl"])
			e.pos = Vector3(S.f32_from_hex(k["pos"][0]), S.f32_from_hex(k["pos"][1]), S.f32_from_hex(k["pos"][2]))
			e.vel = Vector3(S.f32_from_hex(k["vel"][0]), S.f32_from_hex(k["vel"][1]), S.f32_from_hex(k["vel"][2]))
			e.ghv.standfriction = S.f32_from_hex(k["ghvfriction"][0])
			e.ghv.crouchfriction = S.f32_from_hex(k["ghvfriction"][1])
			var cp = k.get("corner")
			if cp != null:
				_corner(w, e, cp)
			Unported.reason = ""
			e.pos_update()
			if Unported.reason != "":
				out = "stop"
			else:
				out = "pos=%s old=%s vel=%s near=%s" % [_f3(e.pos), _f3(e.old_pos), _f3(e.vel),
					"true" if w.enemy_near_changed else "false"]
				if cp != null:
					out += " cp=" + S.f32_hex(e.mhv_cornerpush_veloff)
		"enemy":
			var es: Array[Entity] = []
			for j in k["chars"]:
				var e := _entity(j)
				es.append(e)
				w.add_player(e)
			var got := Redirect.enemy(es[int(k["c"])], int(k["n"]))
			out = "enemy=%d" % es.find(got) if got != null else "enemy=-1"
		"near":
			var es: Array[Entity] = []
			for j in k["chars"]:
				var e := _entity(j)
				es.append(e)
				w.add_player(e)
			var c := es[int(k["c"])]
			c.state_owner = CharData.new("case", {}, {}, Vector2i(320, 240))
			c.state_owner.mugen_version = [int(k["mugen"][0]), int(k["mugen"][1])]
			c.state_owner.ikemen_version = [int(k["ikemen"][0]), int(k["ikemen"][1]), int(k["ikemen"][2])]
			c.p2_enemy_backup = int(k.get("backup", 0))
			w.enemy_near_changed = true
			var first := w.enemy_near(c, int(k["n1"]), k.get("p2list", false))
			for i in es.size():
				if k["chars"][i].has("x2"):
					es[i].pos.x = S.f32_from_hex(k["chars"][i]["x2"])
			if k.get("changed", false): # otherwise the flag is as the first call left it
				w.enemy_near_changed = true
			var near := w.enemy_near(c, int(k["n"]), k.get("p2list", false))
			var face := c.should_face_p2()
			var rd := c.rd_dist_x(es[int(k.get("target", 0))], c)
			# actions 0, 5 and 6, one tick each, for the turn's animation
			var anims := AnimSet.new()
			anims.numbers = PackedInt32Array([0, 5, 6])
			anims.first = PackedInt32Array([0, 1, 2, 3])
			anims.times = PackedInt32Array([1, 1, 1])
			anims.loop_starts = PackedInt32Array([0, 0, 0])
			anims.total_times = PackedInt32Array([1, 1, 1])
			anims.loop_times = PackedInt32Array([1, 1, 1])
			anims.pre_loop_times = PackedInt32Array([0, 0, 0])
			c.char_data = c.state_owner
			c.char_data.anims = anims
			c.state_type = k["type"]
			c.anim_no = int(k.get("anim", 0))
			c.vel.x = S.f32_from_hex(k["vel"][0])
			c.auto_turn()
			out = "first=%d near=%d face=%s rd=%s backup=%d anim=%d facing=%s velx=%s" % [
				es.find(first) if first != null else -1, es.find(near) if near != null else -1,
				"true" if face else "false", S.f32_hex(rd), c.p2_enemy_backup, c.anim_no, S.f32_hex(c.facing),
				S.f32_hex(c.vel.x)]
		"setpos":
			var e := Entity.new()
			w.add_player(e)
			e.helper_index = int(k.get("helper", 0))
			e.player_type = e.helper_index == 0
			e.pos = Vector3(S.f32_from_hex(k["pos"][0]), S.f32_from_hex(k["pos"][1]), S.f32_from_hex(k["pos"][2]))
			e.old_pos = Vector3(S.f32_from_hex(k["old"][0]), S.f32_from_hex(k["old"][1]), S.f32_from_hex(k["old"][2]))
			e.p2_enemy_list = [1, 2] as Array[int]
			e.enemy_near_list = [3] as Array[int]
			w.enemy_near_changed = false
			var v := S.f32_from_hex(k["value"])
			match int(k.get("axis", 0)):
				0:
					e.set_pos_x(v, k.get("all", false))
				1:
					e.set_pos_y(v, k.get("all", false))
				2:
					e.set_pos_z(v, k.get("all", false))
			out = "pos=%s old=%s near=%s lists=%d,%d" % [_f3(e.pos), _f3(e.old_pos),
				"true" if w.enemy_near_changed else "false", e.p2_enemy_list.size(), e.enemy_near_list.size()]
		"power":
			if int(k.get("intro", 0)) < 0:
				out = "stop" # the oracle's: power after the round ends, round flow
			else:
				var got := []
				for op in ["add", "set", "get"]:
					var ww := World.new() # a round under way: round state 2
					ww.power_share = not k.get("own", false)
					var es: Array[Entity] = []
					for i in k["powers"].size():
						var e := Entity.new()
						e.player_no = i
						e.team_side = int(k["sides"][i]) + 1
						e.char_data = CharData.new("case", {}, {"data.power": int(k["maxes"][i])}, Vector2i(320, 240))
						e.power = int(k["powers"][i])
						ww.add_player(e)
						es.append(e)
					var c := es[int(k.get("c", 0))]
					var r := 0
					match op:
						"add":
							c.power_add(int(k.get("add", 0)))
						"set":
							c.power_set(int(k.get("set", 0)))
						"get":
							r = c.get_power()
					var ps := []
					for e in es:
						ps.append(str(e.power))
					got.append("%d:%s" % [r, ",".join(ps)])
					ww.free()
				out = "add=%s set=%s get=%s" % got
		"body":
			var es: Array[Entity] = []
			for i in 2:
				var j: Dictionary = k["bodies"][i]
				var e := Entity.new()
				e.id = 56 + i
				e.team_side = i + 1
				e.player_no = i
				e.local_scale = S.f32_from_hex(j["Localscl"])
				e.facing = S.f32_from_hex(j["Facing"])
				e.pos = Vector3(S.f32_from_hex(j["X"]), S.f32_from_hex(j["Y"]), 0.0)
				e.state_type = j["Type"]
				var b: Array = j["Size"]
				e.char_data = CharData.new("case", {}, {"size.ground.back": S.f32_from_hex(b[0]),
					"size.ground.front": S.f32_from_hex(b[1]), "size.height": S.f32_from_hex(b[2]),
					"size.air.back": S.f32_from_hex(b[3]), "size.air.front": S.f32_from_hex(b[4])},
					Vector2i(int(320.0 / e.local_scale), 240))
				e.char_data.mugen_version = [int(j["Mugen"][0]), int(j["Mugen"][1])]
				e.char_data.ikemen_version = [int(j["Ikemen"][0]), int(j["Ikemen"][1]), int(j["Ikemen"][2])]
				e.state_owner = e.char_data
				w.add_player(e)
				e.reset_size()
				es.append(e)
			w.enemy_near_changed = true
			var c := es[0]
			var opp := es[1]
			var oc := es[int(k.get("c", 0))]
			var by := "stop"
			if oc.state_owner.mugen_character():
				var p = c.p2()
				by = S.f32_hex(c.p2_body_dist_y(p, oc)) if p != null else "undefined"
			var p2 = c.p2()
			out = "dy=%s rdy=%s bx=%s p2bx=%s p2by=%s" % [S.f32_hex(c.dist_y(opp, oc)), S.f32_hex(c.rd_dist_y(opp, oc)),
				S.f32_hex(c.body_dist_x(opp, oc)), S.f32_hex(c.p2_body_dist_x(p2, oc)) if p2 != null else "undefined", by]
		"guardstate":
			var e := Entity.new()
			e.state_no = int(k.get("state", 0))
			out = "guard=%s" % ("true" if e.in_guard_state() else "false")
		"isenemy":
			out = "enemy=%s" % ("true" if Redirect.is_enemy_of(_entity(k["chars"][0]), _entity(k["chars"][1])) else "false")
		"runorder":
			for j in k["chars"]:
				w.add_player(_entity(j))
			w.update_run_order()
			var ids := []
			var set := 0
			for e in w.run_order:
				ids.append(str(e.id))
				if e.run_first or e.run_last:
					set += 1
			out = "order=%s flags=%d" % [",".join(ids), set]
	w.free()
	return out
