# The runtime's Char ports' side of runner.gd, written for vibugen: builds the runtime's entities from a case the oracle
# wrote (oracle/char_cases.go), runs the ported function, and writes its result as the oracle writes IKEMEN GO's.
# Harness code, not part of the runtime.
extends RefCounted

const S := preload("res://vibugen_runtime/core/support.gd")
const Entity := preload("res://vibugen_runtime/core/entity.gd")
const World := preload("res://vibugen_runtime/core/world.gd")
const Redirect := preload("res://vibugen_runtime/core/redirect.gd")
const Unported := preload("res://vibugen_runtime/core/unported.gd")


func _entity(j: Dictionary) -> Entity:
	var e := Entity.new()
	e.id = int(j.get("id", 0))
	e.team_side = int(j.get("teamside", 0)) + 1 # IKEMEN GO's teamside, plus 1
	e.disabled = j.get("disabled", false)
	e.standby = j.get("standby", false)
	e.move_type = j.get("move", "I")
	e.helper_index = int(j.get("helper", 0))
	e.player_type = e.helper_index == 0
	e.run_first = j.get("first", false)
	e.run_last = j.get("last", false)
	return e


func _f3(v: Vector3) -> String:
	return "%s,%s,%s" % [S.f32_hex(v.x), S.f32_hex(v.y), S.f32_hex(v.z)]


func run_case(k: Dictionary) -> String:
	var w := World.new()
	var out := ""
	match k["kind"]:
		"posupdate":
			var e := Entity.new()
			w.add_player(e)
			e.physics = k["physics"]
			e.facing = S.f32_from_hex(k["facing"])
			e.local_scale = S.f32_from_hex(k["localscl"])
			e.pos = Vector3(S.f32_from_hex(k["pos"][0]), S.f32_from_hex(k["pos"][1]), S.f32_from_hex(k["pos"][2]))
			e.vel = Vector3(S.f32_from_hex(k["vel"][0]), S.f32_from_hex(k["vel"][1]), S.f32_from_hex(k["vel"][2]))
			Unported.reason = ""
			e.pos_update()
			if Unported.reason != "":
				out = "stop"
			else:
				out = "pos=%s old=%s vel=%s near=%s" % [_f3(e.pos), _f3(e.old_pos), _f3(e.vel),
					"true" if w.enemy_near_changed else "false"]
		"enemy":
			var es: Array[Entity] = []
			for j in k["chars"]:
				var e := _entity(j)
				es.append(e)
				w.add_player(e)
			var got := Redirect.enemy(es[int(k["c"])], int(k["n"]))
			out = "enemy=%d" % es.find(got) if got != null else "enemy=-1"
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
