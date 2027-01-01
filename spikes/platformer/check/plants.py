#!/usr/bin/env python3
"""Do the level's checks catch an error in it? Each plant changes one thing in a copy of the level's scripts and is held against the scenes and
the keyboard (check.sh), the plain bodies (bodies.sh), who comes and goes (come_and_go.sh), Bola's moves by touch (moves.sh), the places taken from another's (places.sh) and the flights (flights.sh), or, where only a character of another size would tell, against scale.py's copy. build.sh and the kit's import come first; GODOT_BIN names Godot.

    python check/plants.py <work folder> [--jobs n] [--only <text of its name, or its file>]"""
import os
import re
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from queue import Queue

import scale

HERE = Path(__file__).resolve().parents[1]
REPO = HERE.parents[1]
KIT, CONFIG = 'runtimes/godot/addons/godot_kit', 'examples/godot-fighting-arena/godot_kit.toml'
CROSSED = '''func _crossed(from: Vector2, to: Vector2, slope: float) -> float:
	var y := minf(from.y, to.y) - slope
	while y < to.y:
		var hit := _ray(Vector2(to.x, y), to, '''
SIZE = 'another size'
ENVIRONMENT, LEVEL = 'level/level_environment.gd', 'level/level.gd'
WORLD, PROJECTILE = 'vibugen_runtime/core/world.gd', 'vibugen_runtime/core/projectile.gd'
STAND_IN, VICTIM, OUTLINE = 'level/bodies/stand_in.gd', 'level/bodies/victim.gd', 'level/bodies/outline.gd'
PLANTS = [ # what it is called, what is written, what the plant has; and the file if it is not the environment, or SIZE. The first eight are the review's, the fifth changed since: its key is gone
    ('a passed surface is not kept', 'p.passed = e.pos.y > e.ground_y\n\telse', 'p.passed = false\n\telse'),
    ('the lowest wall ray a step up in the air too', 'STEP if standing else 0.1', 'STEP'),
    ('walls asked from the new x', '_ray(Vector2(p.at.x, feet - up)', '_ray(Vector2(x, feet - up)'),
    ('the dead count as enemies', 'o.alive() and o.life > 0 and ', ''),
    ('one without control stays over nothing', '	elif own and not p.held:\n', '	elif own and not p.held and e.ctrl:\n'),
    ('one hit off a ledge goes to state 50', 'if e.move_type == "H":\n		StateRunner', 'if false:\n		StateRunner'),
    ('heights are not rounded', 'roundf(y / e.local_scale * GRID) / GRID', 'y / e.local_scale'),
    ('a jump-through platform is not passed', CROSSED + 'FLOORS', CROSSED + 'SOLID'),
    ('one who attacks stays over nothing', '	elif own and not p.held:\n', '	elif own and not p.held and e.move_type != "A":\n'),
    ('the enemy lists are not dropped', '	world.enemy_near_changed = true', '	pass'),
    ('an enemy counts at any distance', 'd.x <= reach.x and ', ''),
    ('an enemy counts at any height', ' and d.y <= reach.y', ''),
    ('one put where another is, is not told apart', '	if p == null or o == null:\n', '	if true:\n'),
    ('his way begins where he was', '	p.at = _place_of(other)\n', ''),
    ('he is over the surface that one has passed', '	p.passed = o.passed\n', ''),
    ('his ground stays his own', '	_set_ground(e, ground)\n	return', '	return'),
    ("that one's ground in his own units", 'var ground: float = other.ground_y * other.local_scale', 'var ground: float = other.ground_y * e.local_scale'),
    ('an underside is a floor', 'if hit["normal"].y < 0.0 and ', 'if '),
    ('one with his head in a ceiling goes through it', 'var inside := _solid(head)', 'var inside := false'),
    ('one with his head in a ceiling goes to the next one above', 'p.at.y if inside else', 'p.at.y if hit.is_empty() else'),
    ('a helper is stopped by a wall as he moves', '	if e.helper_index == 0:\n		_resolve(e, true)', '	if true:\n		_resolve(e, true)'),
    ('a helper is stopped by a wall wherever it is put', '	if e.helper_index != 0:\n		return\n', '	pass\n'),
    ("a helper keeps its ground, not that one's", '		_set_ground(e, other.ground_y * other.local_scale)\n		return e.ground_y', '		return e.ground_y'),
    ('a helper does not know whom it stands by', '		_stands_by[e.id] = other.id\n', ''),
    ('the enemies in the order of the players', '	found.sort_custom(func(a, b) -> bool: return far.call(a) < far.call(b) or far.call(a) == far.call(b) and a.id < b.id)\n', ''),
    ('whom a helper stands by is one of many', 'return -1.0 if o.id == by else absf', 'return absf'),
    ('whom a helper stands by must live and be near', 'return o.id == by or o.alive()', 'return o.alive()'),
    ('a helper counts from where it is itself', '_place_of(e.root_or_self())', '_place_of(e)'),
    ('a helper with nobody in reach finds nobody', '	if found.is_empty() and e.helper_index != 0:', '	if false:'),
    ('the level begins again and helpers stand by whom they did', '	_stands_by.clear()\n', ''),
    ('a helper stays as he leaves whom it stands by', '				h.destroy_self()', '				pass'),
    ('a plain body has the head of the character it stands for', '	data.constants["size.head.pos.y"] = -all.size.y / PIXELS / scale\n', '', STAND_IN),
    ('a ceiling is looked for from the feet', 'var hit := _ray(head, Vector2', 'var hit := _ray(Vector2(to.x, p.at.y - 0.01), Vector2'),
    ('one who follows over a pit falls as if he had gone there', 'p.follows > 1 and ground >= bottom', 'false'),
    ('one who has gone there once is taken back', 'p.follows > 1 and ground', 'ground'),
    ('a tick without it does not end the row', '		p.follows = 0\n	if p.over_nothing:', '		pass\n	if p.over_nothing:'),
    ('held in a pause he is taken back', 'if not own or p.follows > 0 and not p.placed:', 'if p.follows > 0 and not p.placed and p.followed == e.world.ticks:'),
    ('a place of his own in the same tick does not count', 'p.follows > 0 and not p.placed', 'p.follows > 0'),
    ('the following after a place of his own does not count', '	p.placed = false\n	_set_ground(e, ground)', '	_set_ground(e, ground)'),
    ("a height of his own is over the pit's bottom", '		p.placed = true\n		_set_ground(e, p.last_ground)\n', '		p.placed = true\n'),
    ('his way back begins in the pit', '		p.at = p.last\n', ''),
    ('he ends the following where the other one was', '		if not p.placed:\n', '		if false:\n'),
    ('the last ground is only that of one he followed', '		p.last = p.at\n', '		p.last = p.at if p.follows > 0 else p.last\n'),
    ('that ground is not kept', '		p.last_ground = e.ground_y * e.local_scale\n\n\nfunc _stand', '\n\nfunc _stand'),
    ('one just put somewhere has no last ground', '	p.last = _place_of(e)\n', ''),
    ('a height of his own is said after it', '	world.environment.places_itself(self)\n	_set_y(v + ground_y)\n', '	_set_y(v + ground_y)\n	world.environment.places_itself(self)\n', 'vibugen_runtime/core/entity.gd'),
    ('no ceiling', '	if to.y < p.at.y:\n', '	if false:\n'),
    ('a ceiling leaves the speed', 'e.vel.y = maxf(e.vel.y, 0.0)', 'pass'),
    ('a passed surface is kept past its edge', '		p.passed = false # past its edge\n		_set_ground(e, _below(to))\n', ''),
    ('one who stands follows no slope', 'const STEP := 8.0', 'const STEP := 0.5'),
    ('a slope is a wall', 'absf(hit["normal"].x) > STEEP', 'absf(hit["normal"].x) > 0.1'),
    ('the level moves in a pause', 'return super_left > 0 or pause_left > 0', 'return false'),
    ('the level asks whether a pause runs now', 'return super_left > 0 or pause_left > 0', 'return world.super_time > 0'),
    ('a mover does not take one along', 'e.set_pos_x(e.pos.x + by.x / e.local_scale, true)', 'pass'),
    ('a rising mover goes through one over it', '			p.at.y = minf(', '			var _unused := minf('),
    ("a mover is moved for Godot's space only after the frame", '		body.force_update_transform()', '		pass'),
    ('a lying one falls into 5040', 'e.ghv.fallflag or e.state_type == "L" or not e.alive()', 'false'),
    ('an attack falls without control', 'change_state(e, 50, -1, 1, e.char_data)', 'change_state(e, 50, -1, -1, e.char_data)'),
    ('walls under a passed surface', 'if p.passed else p.at.y', 'if false else p.at.y'),
    ('in the air the ground is held from the last floor', '\telse:\n\t\t_set_ground(e, _below(to))\n\n\nfunc _set_ground', '\telif to.y >= ground:\n\t\t_set_ground(e, _below(to))\n\n\nfunc _set_ground'),
    ('Shift does not keep him from turning', 'return not keep_facing and way', 'return way'),
    ('an attack in the air faces P2', 'if e.player_no not in by_key or e.helper_index != 0:', 'if true:'),
    ('with nothing held he turns', 'way == -int(e.facing)', 'way != int(e.facing)'),
    ('no attack goes on over a ledge', 'p.carried = e.move_type == "A" and not e.ctrl', 'p.carried = false'),
    ('one with control goes on over it', 'p.carried = e.move_type == "A" and not e.ctrl', 'p.carried = e.move_type == "A" or e.ctrl'),
    ('an attack that goes on over it does not fall', '\t\te.physics = "A"\n', ''),
    ('it goes on after its state stops attacking', 'if p.carried and e.state_type != "A":', 'if false:'),
    ('another attack begun in the air does not go on there', '\t\t\t_walk_off(e, p)\n\tp.at', '\t\t\tStateRunner.change_state(e, 50, -1, 1, e.char_data)\n\tp.at'),
    ('it is carried still when it stands', '\tp.passed = false\n\tp.carried = false\n', '\tp.passed = false\n'),
    # the review's of stop 1, but for those whose line could do nothing and is gone
    ('back over a passed surface it stays passed', '\t\t\t_set_ground(e, same)\n\t\t\tp.passed = e.pos.y > e.ground_y\n', '\t\t\t_set_ground(e, same)\n'),
    ('one who is in a wall is pushed out', 'x = maxf(p.at.x, minf(x, limit)) if way > 0 else minf(p.at.x, maxf(x, limit))', 'x = minf(x, limit) if way > 0 else maxf(x, limit)'),
    ('a surface it was never over counts as passed', '(from - at).dot(hit["normal"]) >= -0.01 and ', ''),
    ('of two surfaces in one tick only the first is looked at', '\t\ty = at.y + 0.01\n', '\t\treturn NAN\n'),
    ('a slope under a passed surface is not followed', 'var slope := absf(to.x - p.at.x) + 1.0', 'var slope := 1.0'),
    ('one put back keeps his place', '\t\t\tenvironment.put(e, start)\n', '', LEVEL),
    ('the bottom is the character\'s own number', 'e.pos.y * e.local_scale >= environment.bottom', 'e.pos.y >= environment.bottom', SIZE),
    ('another size: its place along', 'e.set_pos_x(x / e.local_scale, true)', 'e.set_pos_x(x, true)', SIZE),
    ('another size: the ground', 'roundf(y / e.local_scale * GRID) / GRID', 'roundf(y * GRID) / GRID', SIZE),
    ('another size: under a ceiling', 'e.set_pos_y(to.y / e.local_scale, true)\n			e.vel', 'e.set_pos_y(to.y, true)\n			e.vel', SIZE),
    ('another size: its height', 'absf(e.size_height[0]) * e.local_scale\n\tif', 'absf(e.size_height[0])\n\tif', SIZE),
    ('another size: with a mover', 'e.pos.x + by.x / e.local_scale', 'e.pos.x + by.x', SIZE),
    # the plain bodies
    ('one held is walked off a ledge', '	if e.state_owner != e.char_data or e.bind_to_id >= 0:', '	if e.bind_to_id >= 0:'),
    ('one held over nothing is walked off', ' and not p.held', ''),
    ('one let go over nothing stands on it', '		if e.state_type != "A" and e.pos.y < e.ground_y:\n			_walk_off(e, p)\n', ''),
    ('one held is still in his attack', '		p.held = true\n		p.carried = false\n', '		p.held = true\n'),
    ('a body stands at its own height on a slope', '_set_ground(e, at.y if is_nan(floor_y) else floor_y)', '_set_ground(e, at.y)'),
    ('a body is let go in the slope', 'return at.y - top', 'return 0.0'),
    ('a free body is moved by the level too', '	if p.free: # its body', '	if false: # its body'),
    ('a body has a character\'s width at a wall', '		p.half_width = stand_ins[e.id].half_width', '		pass'),
    ('a push does not reach the body', '		victim.body.global_position.x += (entity.pos.x - _put_at) * entity.local_scale * PIXELS', '		pass', STAND_IN),
    ('a push is told in the world\'s units', '(entity.pos.x - _put_at) * entity.local_scale * PIXELS', '(entity.pos.x - _put_at) * entity.local_scale', STAND_IN),
    ('the damage stays with the stand-in', '		victim.change_health(entity.life - was)', '		pass', STAND_IN),
    ('the stand-in is not hit in the body\'s boxes', '	anims.clsn2 = all.to_byte_array().to_int32_array()', '	pass', STAND_IN),
    ('its game is not told that it is taken', '		victim.take()', '		pass', STAND_IN),
    ('the body goes on by itself while it is hit', 'victim.moves(free and not', 'victim.moves(not', STAND_IN),
    ('it goes on in a pause', 'victim.moves(free and not environment.holds)', 'victim.moves(free)', STAND_IN),
    ('it stands still from the tick a pause is called on', 'victim.moves(free and not environment.holds)', 'victim.moves(free and not LevelEnvironment.held(entity.world))', STAND_IN),
    ('a pause lets it go a tick late', '	if environment.holds and not LevelEnvironment.held(entity.world):', '	if false:', STAND_IN),
    ('a pause lets it go before its last frame is over', 'go_on.call_deferred()', 'go_on()', STAND_IN),
    ('a pause lets go one that is held', '	if is_there() and not taken:', '	if is_there():', STAND_IN),
    ('a pause lets go one its game holds', 'body.set_physics_process(by_itself and _had)', 'body.set_physics_process(by_itself)', VICTIM),
    ('more life than it began with is lost', '		entity.life_max = maxi(entity.life_max, entity.life)', '		pass', STAND_IN),
    ('life given back does not reach it', '	if entity.life != was:', '	if entity.life < was:', STAND_IN),
    ('it counts as standing in the first tick of its fall', '			StateRunner.state_change_2(entity)', '			pass', STAND_IN),
    ('its boxes do not turn over with its stand-in', '[box.position.x, box.end.x] if _facing > 0 else', '[box.position.x, box.end.x] if true else', STAND_IN),
    ('a body that moves itself is turned', '	if not stand_ins.has(e.id):\n		super(e)', '	super(e)', ENVIRONMENT),
    ('one in the air is lifted by its corner', '	if e.state_type == "A" or e.pos.y != e.ground_y:\n		return 0.0\n', '', ENVIRONMENT),
    ('one that moves itself is pushed into a wall', '		e.set_pos_x(_past_walls(e, p, to.x, STEP) / e.local_scale, true)\n		p.at', '		p.at', ENVIRONMENT),
    ('the level begins again with who was to come', '	stand_ins.clear()\n	_to_come.clear()\n', '	stand_ins.clear()\n', LEVEL),
    ('the level begins again with the bodies it had', '		$Enemies.remove_child(body)\n		body.queue_free()\n', '		pass\n', LEVEL),
    ('the body is not told it is free', '		victim.give_back(', '		victim.set_meta(&"x", ', STAND_IN),
    ('one bound is not held', ' or e.bind_to_id >= 0:', ':'),
    ('the stand-in is in the air on the ground', 'victim.stands()', 'false', STAND_IN),
    ('the stand-in never leaves the ground', 'victim.stands()', 'true', STAND_IN),
    ('its health is not read again', '		entity.life = victim.get_health()\n', '', STAND_IN),
    ('the boxes are at the body\'s middle', 'box.position - feet', 'box.position - v.body.global_position', STAND_IN),
    ('its width is twice what it is', 'half_width = all.size.x / 2.0', 'half_width = all.size.x', STAND_IN),
    ('no signal for a hit', '		hurt.emit(-by)', '		pass', VICTIM),
    ('it goes on with no speed of its own', '		body.velocity = speed', '		pass', VICTIM),
    ('the boxes are as wide as the shape at its corners only', '[a, _at_height(a, b, from), _at_height(a, b, to)]', '[a]', OUTLINE),
    ('the world does not wait for the bodies', '			s.before(environment)\n		else', '			pass\n		else', LEVEL),
    # who comes and who goes: the level's part
    ('a body the game has freed stays', '		if s.is_there():\n			s.before', '		if true:\n			s.before', LEVEL),
    ('nobody else comes', '	_to_come.append(', '	[].append(', LEVEL),
    ('another comes on every tick', '			_to_come.erase(one)\n', '', LEVEL),
    ('the body of a dead one stays', '			s.victim.defeated()', '			pass', LEVEL),
    ('its stand-in stays with the level', '		stand_ins.erase(s)\n', '', LEVEL),
    ('the level keeps his place', '	environment.forget(e)\n	world.leave(e)', '	world.leave(e)', LEVEL),
    ('the level begins again with the places it had', '		environment.begin()\n', '', LEVEL),
    ('he is not taken out', '	world.leave(e)\n', '', LEVEL),
    ('who falls out stays', 'if e != hero and (out or _is_over(e)):', 'if e != hero and _is_over(e):', LEVEL),
    ('the dead stay', 'if e != hero and (out or _is_over(e)):', 'if e != hero and out:', LEVEL),
    ('one alive is over', 'return not e.alive() and ', 'return ', LEVEL),
    ('one is over in any state', ' and e.state_no == 5150', '', LEVEL),
    ('one is over at once', ' and e.state_time > LIES', '', LEVEL),
    ('his effects do not keep him', ' and e.explods.is_empty()', '', LEVEL),
    ('his projectiles do not keep him', ' and world.projectiles_of(e.player_no) == 0', '', LEVEL),
    ('one bound to him does not keep him', '(o.bind_to_id == e.id or o.state_owner == e.char_data)', 'o.state_owner == e.char_data', LEVEL),
    ('one in his states does not keep him', '(o.bind_to_id == e.id or o.state_owner == e.char_data)', 'o.bind_to_id == e.id', LEVEL),
    ('the side shares its power', '	world.power_share = false', '	pass', LEVEL),
    ('his palette stays', '		_remap.clear()\n	var cam', '		pass\n	var cam', 'arena/view.gd'),
    ('his sounds\' players stay', '			_places.erase(player_no)', '			pass', 'arena/sounds.gd'),
    ('they go while they sound', 'if not sounding_still and ', 'if ', 'arena/sounds.gd'),
    # and the runtime's
    ('one joins with no number of his own', '	e.player_no = _last_no[side - 1] + 2\n', '', WORLD),
    ('a number is given again', '_last_no[e.player_no & 1] = maxi(_last_no[e.player_no & 1], e.player_no)', '_last_no[e.player_no & 1] = players.size() - 2 + (players.size() + e.player_no) % 2', WORLD),
    ('one joins no side', '	e.team_side = side\n', '', WORLD),
    ('an id is given again', '	last_id += 1\n	return last_id', '	last_id = 56\n	while player_by_id(last_id) != null:\n		last_id += 1\n	return last_id', WORLD),
    ('one joins without his life', '	e.life = clampi(asked, 0, e.life_max) if asked != -1 else e.life_max\n', '', WORLD),
    ('one joins without his life\'s maximum', '	e.life_max = int(e.constants["data.life"])\n', '', WORLD),
    ('one joins with the power he brings', '	e.power = clampi(asked_power', '	var _p := clampi(asked_power', WORLD),
    ('one joins with a palette that is taken', '			taken[p.pal_no] = true', '			pass', WORLD),
    ('one joins with no palette', '	e.pal_no = palette_for(e, 0, {', '	palette_for(e, 0, {', WORLD),
    ('one joins with what he has done before', '	_start_player(e)\n	_ready_player(e)\n', '	_start_player(e)\n', WORLD),
    ('one joins in no state', '	_enter(e)\n	enemy_near_changed', '	enemy_near_changed', WORLD),
    ('nobody is told that one has joined', '	_enter(e)\n	enemy_near_changed = true\n', '	_enter(e)\n', WORLD),
    ('join inside a tick', '	if _in_frame:\n		push_error("World.join', '	if false:\n		push_error("World.join', WORLD),
    ('join on no side', '	if side != 1 and side != 2:', '	if false:', WORLD),
    ('one who has been here joins', '	if e.id != 0:\n		push_error("World.join', '	if false:\n		push_error("World.join', WORLD),
    ('a number of the other side at the start', '	if e.team_side != 0 and e.player_no & 1 != e.team_side - 1:', '	if false:', WORLD),
    ('a number for no side is refused', '	if e.team_side != 0 and e.player_no & 1', '	if e.player_no & 1', WORLD),
    ('whom a helper holds is forgotten as its player leaves', '	for h: Entity in helpers[e.player_no].duplicate():\n		_destroy(h)', '	for h: Entity in helpers[e.player_no].duplicate():\n		h.targets.clear()\n		_destroy(h)', WORLD),
    ('one who leaves leaves his helpers there', '	_destroy_helpers(e)\n	_let_go(e)\n', '	_let_go(e)\n', WORLD),
    ('leave inside a tick', '	if _in_frame:\n		push_error("World.leave', '	if false:\n		push_error("World.leave', WORLD),
    ('leave twice', '	if not players.has(e):', '	if false:', WORLD),
    ('one bound to him stays where he is held', '			StateRunner.change_state(t, 5050, -1, -1, t.char_data)\n', '', WORLD),
    ('and keeps his bind', '			t.gethit_bind_clear()\n', '', WORLD),
    ('all he has as targets fall', 'if t.bind_to_id == e.id:', 'if true:', WORLD),
    ('he stays a player', '	players.erase(e)\n', '', WORLD),
    ('he stays in the run order', '	run_order.erase(e)\n', '', WORLD),
    ('his helpers stay', '	helpers.erase(e.player_no)\n', '', WORLD),
    ('his projectiles stay', '	remove_projectiles(e)\n	for o in run_order:', '	for o in run_order:', WORLD),
    ('he stays a target', '		o.targets.erase(e.id)\n', '', WORLD),
    ('he still has who he hit', '			t.ghv.drop_player_id(e.id)\n', '', WORLD),
    ('his commands stay with the others', '		o.others_commands.erase(e.player_no)\n', '', WORLD),
    ('nobody is told that one has left', '	enemy_near_changed = true\n	e.world = null', '	e.world = null', WORLD),
    ('he stays in the world by his own account', '	e.world = null\n	return true', '	return true', WORLD),
    ('his character is not known any more to one in his states', '		if e.state_owner_player_no() == pn:', '		if false:', WORLD),
    ('power is shared whatever is asked', 'if world.power_share and ', 'if ', 'vibugen_runtime/core/entity.gd'),
    ('a projectile measures its height from 0', '	ground_y = f.call(c.ground_y * ratio)\n', '', PROJECTILE),
    ('one by a helper starts on its player\'s ground', '	ground_y = f.call(c.ground_y * ratio)\n', '	ground_y = f.call(c.root_or_self().ground_y * ratio)\n', PROJECTILE),
    ('one by a helper is the helper\'s', 'owner = c.root_or_self()', 'owner = c', PROJECTILE),
    ('one for both sides spares his own', 'hd.affectteam != 0 and (getter.team_side != hd.teamside) != (hd.affectteam > 0):', '(getter.team_side != hd.teamside) != (hd.affectteam >= 0):', WORLD),
    ('one for his own side hits the other', '(getter.team_side != hd.teamside) != (hd.affectteam > 0):', '(getter.team_side != hd.teamside) == (hd.affectteam > 0):', WORLD),
    ('one made from the screen is at 0', 'pos.y = f.call(offset.y + ground_y)', 'pos.y = offset.y', PROJECTILE),
    ('one that has hit somebody hits no other', '			HitResult.after_projectile_hit(c, p, hit_result)\n', '			HitResult.after_projectile_hit(c, p, hit_result)\n			p.hits = 0\n', WORLD),
    ('one is not drawn', 'if item.explod != null or item.projectile != null:', 'if item.projectile != null:\n\t\treturn []\n\tif item.explod != null:', 'arena/view.gd'),
    ('the camera\'s middle is a wider window\'s', 'cam.update(cam.scale, roundf(', 'cam.update(cam.scale, get_viewport_rect().size.x - 1280.0 + roundf(', LEVEL),
    ('Enemy does not ask the level', '	all = c.world.environment.enemies(c, all, false)\n', '', 'vibugen_runtime/core/redirect.gd'),
    ('put inside something, he has no ground', 'while is_nan(y) and', 'while false and'),
    ('it takes along only who stands', '			if _rests(e):', '			if _rests(e) and e.state_type != "A":'),
    ('one who walks off keeps the ground he walked off', '	_set_ground(e, _below(_place_of(e)))\n	p.carried', '	p.carried'),
    ('who rests in a state of the air keeps his old ground', '	var standing := _rests(e)', '	var standing := _rests(e) and e.state_type != "A"'),
    ('a slide ends at a gap', '		if not is_nan(here):\n			y = here', '		if is_nan(here):\n			return here\n		y = here'),
    ('a long slide is one step', 'for i in int(absf(x - from) / STEP):', 'for i in 0:'),
    ('his power comes back in the middle of a move', 'if full_power and hero.ctrl:', 'if full_power:', LEVEL),
    ('his power never comes back', 'if full_power and hero.ctrl:', 'if full_power and world.ticks == 0:', LEVEL),
    ('a check cannot turn full power off', 'if full_power and hero.ctrl:', 'if hero.ctrl:', LEVEL),
]
WORLD_FILES = ('arena/view.gd', 'arena/sounds.gd', WORLD, PROJECTILE, 'vibugen_runtime/core/entity.gd', 'vibugen_runtime/core/redirect.gd')


def slot(work, n):
    root = work / f's{n}'
    shutil.rmtree(root, ignore_errors=True)
    shutil.copytree(REPO / KIT, root / KIT)
    (root / CONFIG).parent.mkdir(parents=True)
    shutil.copy(REPO / CONFIG, root / CONFIG)
    shutil.copytree(HERE, root / 'spikes/platformer', ignore=shutil.ignore_patterns('movies', '.scratch', 'addons'))
    return root / 'spikes/platformer'


def scenes_command(out):
    return [shutil.which('bash'), 'check/check.sh', str(out)]


def comings(project, out):
    """What fails of who comes and who goes: the scenes by name, or a refusal not said or said too much"""
    lines = subprocess.run([shutil.which('bash'), 'check/come_and_go.sh', str(out / 'come_and_go.log')], cwd=project, capture_output=True, text=True).stdout.splitlines()
    return [line.split(':')[0] for line in lines if line.startswith('GO ')] + [line for line in lines if line.startswith(('not said', 'ERROR', 'SCRIPT'))][:2]


NOTHING = 'nothing written'
FAILED = ' (its run failed)' # it ended with neither a result nor an error: the plant's work, or a time limit on a busy machine


def failing(line):
    """A check's name out of the line that says it failed; one that never came to a result is told apart"""
    return line.split(':')[0] + (FAILED if 'the run failed' in line else '')


def groups(project, out, runtime):
    """The groups of checks, those that cost least first, each giving what of it fails: the places taken from another's, who comes and who goes, the moves by touch in one window, the scenes by name, keys and touch,
    the scenes with plain bodies, the flights, and the moves in windows of three shapes. Where the runtime itself is changed, only the places, the comings and the moves"""
    def run(script, folder, **env):
        return subprocess.run([shutil.which('bash'), f'check/{script}.sh', str(out / folder)], cwd=project, capture_output=True, text=True, env={**os.environ, **env})

    def places():
        return [failing(line) for line in run('places', 'places.log').stdout.splitlines() if line.startswith('PLACE')]

    def moves(**env):
        lines = run('moves', 'moves', **env).stdout.splitlines()
        fails = sorted({failing(line.split(' ', 1)[1]) for line in lines if ' MOVES ' in line or 'the run failed' in line})
        if not fails and (not lines or not re.match(r'(\d+) of \1 scenes', lines[-1])): # traces that differ from window to window
            fails = ['moves: ' + (lines or [NOTHING])[-1]]
        return fails

    def scenes():
        ran = run('check', 'scenes')
        lines = ran.stdout.splitlines()
        fails = [failing(line) for line in lines if ' wrong: ' in line or 'the run failed' in line]
        return fails or ['scenes: ' + (lines[-1] if lines else NOTHING)] * bool(ran.returncode)

    def bodies():
        ran = run('bodies', 'bodies')
        lines = ran.stdout.splitlines()
        fails = [failing(line) for line in lines if ': WRONG' in line or 'the run failed' in line]
        return fails or ['bodies: ' + (lines or [NOTHING])[0][:80]] * bool(ran.returncode) # a script error, say, beside results that are as expected

    def flights():
        said = run('flights', 'flights').stdout
        return ['flights'] if said != EXPECTED.setdefault('flights', said) else []

    first = [places, lambda: comings(project, out), lambda: moves(WINDOWS='1280x720')]
    return first + ([] if runtime else [scenes, bodies, flights]) + [moves]


def checks(project, out, runtime=False, every=False):
    """What of the checks fails, up to the first group that has something: that is enough to say it is caught. With every, of all of them"""
    fails = []
    for group in groups(project, out, runtime):
        fails += group()
        if fails and not every:
            break
    return fails


EXPECTED = {}


def main():
    work = Path(sys.argv[1]).resolve()
    jobs = int(sys.argv[sys.argv.index('--jobs') + 1]) if '--jobs' in sys.argv else 1
    only = sys.argv[sys.argv.index('--only') + 1] if '--only' in sys.argv else ''
    source = {f: (HERE / f).read_text(encoding='utf-8') for f in (ENVIRONMENT, LEVEL, STAND_IN, VICTIM, OUTLINE, *WORLD_FILES)}
    plants = []
    for label, old, new, *where in (p for p in PLANTS if any(only in text for text in (p[0], *p[3:]))):
        size = where == [SIZE]
        found = [f for f in ([ENVIRONMENT] if not where else [f for f in source if f not in WORLD_FILES] if size else where) if old in source[f]]
        assert len(found) == 1 and source[found[0]].count(old) == 1, (label, found)
        plants.append((label, old, new, found[0], size))
    slots = Queue()
    for n in range(jobs):
        slots.put(slot(work, n))
    project = slots.get()
    clean = checks(project, work / 'clean', every=True)
    slots.put(project)
    assert clean == [], f'without a plant: {clean}'
    print('without a plant every check passes', flush=True)

    fine = slot(work, 'fine')
    scale.twice_as_fine(fine)
    finer = Queue()
    finer.put(fine)

    def one(plant):
        label, old, new, name, size = plant
        queue = finer if size else slots
        project = queue.get()
        script, out = project / name, work / 'out' / project.parents[1].name
        before = script.read_text(encoding='utf-8')
        try:
            assert before.count(old) == 1, label
            script.write_text(before.replace(old, new), encoding='utf-8', newline='\n')
            if not size:
                fails = checks(project, out, name in WORLD_FILES)
                if any(NOTHING in f for f in fails): # no plant does that: the checks did not run, as when the machine shuts down
                    raise RuntimeError(f'not judged: {label}: {", ".join(fails[:5])}')
                return label, fails
            subprocess.run(scenes_command(out), cwd=project, stdout=subprocess.DEVNULL)
            return label, scale.differ(work / 'clean/scenes', out)
        finally:
            script.write_text(before, encoding='utf-8', newline='\n')
            queue.put(project)

    if any(p[4] for p in plants):
        subprocess.run(scenes_command(work / 'fine'), cwd=fine, stdout=subprocess.DEVNULL)
        assert scale.differ(work / 'clean/scenes', work / 'fine') == [], 'twice as fine, without a plant'

    missed = 0
    with ThreadPoolExecutor(jobs) as pool:
        for label, fails in pool.map(one, plants):
            missed += not fails
            fails = sorted(fails, key=lambda f: f.endswith(FAILED)) # what came to a wrong result first
            print(f"{'caught' if fails else 'NOT CAUGHT'}: {label}" + (f": {', '.join(fails[:5])}" + (f' and {len(fails) - 5} more' if len(fails) > 5 else '') if fails else ''), flush=True)
    print(f'{len(plants) - missed} of {len(plants)} plants caught')
    return missed


if __name__ == '__main__':
    os.environ['PYTHONDONTWRITEBYTECODE'] = '1'
    sys.exit(min(main(), 1))
