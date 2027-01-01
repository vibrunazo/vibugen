# The arena's sounds, written for vibugen, run by smoke/smoke.sh through the kit's scratch runner: events given to
# arena/sounds.gd by hand, and what it does with them. The files expected are written here, from the list in
# effects/sounds/README.md, not read from the list the arena reads. It checks each common sound's file; that each of
# Bola's own decodes to the length and rate the compiler's reader found; the level and pitch; that a sound cuts, or
# does not cut, another; that a hit and a StopSnd end what they should; that a loop goes on; and that a missing sound is silent. Whether each attack asks
# for the right sound is smoke/attacks.gd's. It prints one SOUND line for each check and "SOUNDS ..." at the end, and
# quits 0, or 1 when a check failed.
extends SceneTree

const Quiet = preload("res://smoke/quiet.gd")
const SoundEvent = preload("res://vibugen_runtime/core/sound_event.gd")
const COMMON := {[5, 0]: "hit_light.wav", [5, 1]: "hit_medium.wav", [5, 2]: "hit_hard.wav", [5, 3]: "hit_heavy.wav",
	[5, 4]: "hit_slam.wav", [6, 0]: "guard.wav", [7, 0]: "land_light.wav", [7, 1]: "land_medium.wav",
	[7, 2]: "land_hard.wav", [20, 0]: "super.wav"}
const OWN := [[0, 0], [0, 1], [0, 2], [0, 3], [0, 4], [1, 1], [5, 0], [6, 0], [7, 0], [7, 1], [40, 0], [800, 0]]

var _arena
var _sounds
var _started: Array = [] # the player each event started, or null
var _bad := 0
var _checks := 0
var _done := false


func _initialize() -> void:
	_arena = load("res://arena/arena.tscn").instantiate()
	_arena.first_seed = 1220211399 # the smoke test's (smoke.gd)
	root.add_child(_arena)


func _process(_delta: float) -> bool:
	if _done:
		return false
	_done = true
	_arena.set_physics_process(false)
	_sounds = _arena._sounds
	_sounds.asked.connect(func(_ev, player): _started.append(player))
	var p1: int = _arena.world.players[0].id
	var p2: int = _arena.world.players[1].id

	for key: Array in COMMON:
		_fresh()
		_play([_ask(p1, "f", key[0], key[1])])
		_check("common %d,%d is %s" % [key[0], key[1], COMMON[key]], _file(0) == "res://effects/sounds/" + COMMON[key] and
			_started[0].playing and _started[0].bus == &"Fight" and _level(0, 1.0))
	var list: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://chars/bola/sounds/sounds.json"))["sounds"]
	_check("Bola has %d sounds" % OWN.size(), list.size() == OWN.size())
	for key: Array in OWN:
		_fresh()
		_play([_ask(p1, "" if key[0] != 5 else "s", key[0], key[1])])
		var name := "%d_%d" % [key[0], key[1]]
		var s: AudioStreamWAV = _started[0].stream if _started[0] != null else null
		_check("own %s decodes as the compiler read it" % name, s != null and _file(0) == "res://chars/bola/sounds/%s.wav" % name and
			s.mix_rate == int(list[name]["rate"]) and absf(s.get_length() * s.mix_rate - list[name]["samples"]) < 1.0)
	_check("Fight goes to Master, which ends in a limiter", AudioServer.get_bus_send(AudioServer.get_bus_index("Fight")) == &"Master"
		and AudioServer.get_bus_effect(0, 0) is AudioEffectHardLimiter)

	_fresh()
	_play([_ask(p1, "f", 5, 0, 1, 1.5, 109), _ask(p1, "", 7, 0, 2, 0.5, 50), _ask(p1, "f", 5, 1, 3, 1.0, 900),
		_ask(p1, "f", 5, 1, 4, 1.0, -20)])
	_check("level and pitch", _level(0, 279.0 / 256.0) and _level(1, 0.5) and _level(2, 2.0) and _level(3, 0.0) and
		_started[0].pitch_scale == 1.5 and _started[1].pitch_scale == 0.5)
	_fresh()
	_play([_ask(p1, "f", 7, 2, 1), _ask(p2, "f", 7, 2, 1), _ask(p1, "f", 7, 1, 1)])
	_check("a channel's new sound cuts that player's older one", _on(0, 1) == ["land_medium.wav"] and _on(1, 1) == ["land_hard.wav"]
		and _started[1].playing)
	_fresh()
	_play([_ask(p1, "f", 7, 2), _ask(p1, "f", 7, 1), _ask(p1, "f", 7, 0, 3)])
	_check("no channel cuts nothing", _on(0) == ["land_hard.wav", "land_medium.wav", "land_light.wav"])
	_fresh()
	_play([_ask(p1, "f", 7, 2, 0, 1.0, 100, true), _ask(p1, "f", 7, 1, 1), _ask(p2, "f", 7, 2, 0, 1.0, 100, true),
		SoundEvent.new(SoundEvent.STOP_ON_GET_HIT, p1)])
	_check("a hit ends the marked sounds of the player hit", _on(0) == ["land_medium.wav"] and _on(1) == ["land_hard.wav"] and
		not _started[0].playing)
	var any_order := func(names: Array) -> Array: # a place whose sound has ended is taken again, so they are in no order
		names.sort()
		return names
	for stop: Array in [[3, ["land_light.wav", "land_medium.wav"], ["land_hard.wav"]], [-2, [], ["land_hard.wav"]], [-1, [], []],
			[4, ["land_hard.wav", "land_light.wav", "land_medium.wav"], ["land_hard.wav"]]]:
		_fresh()
		_play([_ask(p1, "f", 7, 2, 3), _ask(p1, "f", 7, 1, 2), _ask(p1, "f", 7, 0), _ask(p2, "f", 7, 2, 3), _stop(p1, stop[0])])
		_check("StopSnd of channel %d" % stop[0], any_order.call(_on(0)) == stop[1] and _on(1) == stop[2])
	_fresh()
	_play([_ask(p1, "f", 7, 2, 3), _low(_ask(p1, "f", 7, 1, 3)), _low(_ask(p1, "f", 7, 0, 2))])
	_check("lowpriority leaves the sound on its channel", any_order.call(_on(0)) == ["land_hard.wav", "land_light.wav"] and _started[1] == null)
	_fresh()
	var looped := _ask(p1, "f", 5, 0, 1)
	looped.loop = true
	_play([looped])
	for i in 60:
		_play([])
	var s: AudioStreamWAV = _started[0].stream
	_check("a loop goes on, all of it", _on(0).size() == 1 and s.loop_mode == AudioStreamWAV.LOOP_FORWARD and s.loop_begin == 0 and
		absf(s.loop_end - s.get_length() * s.mix_rate) < 1.0 and load("res://effects/sounds/hit_light.wav").loop_mode == AudioStreamWAV.LOOP_DISABLED)
	_play([_stop(p1, 1)])
	_check("until it is stopped", _on(0) == [] and not _started[0].playing)
	_fresh()
	_play([_ask(p1, "f", 5, 0, 1)])
	for i in 17:
		_play([])
	var before := _on(0)
	_play([])
	_check("hit_light, 300 ms, ends after 18 frames", before == ["hit_light.wav"] and _on(0) == [])
	_fresh()
	_play([_ask(p1, "f", 7, 1, 5)])
	for i in 33: # each a tick later than the one before: 31 fill the places, then two more
		_arena.world.match_time += 1
		_play([_ask(p1, "f", 7, 2 if i < 31 else 0)])
	_check("with 32 sounding, the oldest on no channel goes", _on(0) == ["land_medium.wav", "land_light.wav",
		"land_light.wav"] + range(29).map(func(_i): return "land_hard.wav"))
	_play([_low(_ask(p1, "f", 7, 1))])
	_check("and lowpriority takes no place", _started[-1] == null and _on(0).count("land_medium.wav") == 1)
	_fresh()
	_play([_ask(p1, "f", 7, 2, 32), _ask(p1, "f", 7, 1, 32), _ask(p1, "f", 7, 2, 31), _ask(p1, "f", 7, 0, 31)])
	_check("a channel of 32 or more is no channel", _on(0) == ["land_hard.wav", "land_medium.wav", "land_light.wav"])
	_fresh()
	_play([_ask(p1, "f", 5, 9), _ask(p1, "", 11, 0), _ask(p1, "gx", 5, 0), _ask(p1, "f", -1, 0)])
	_check("a sound no list has is silent", _started == [null, null, null] and _on(0) == [])
	_play([_ask(p1, "f", 5, 0)])
	_arena._new_world()
	_check("a new match ends every sound", _on(0) == [])

	var e = _arena.world.players[0]
	e.snd_begin()
	e.snd_set_channel(1)
	e.play_sound()
	e.snd_set_channel(0)
	e.play_sound()
	_check("PlaySnd marks a sound on channel 0 and no other", _arena.world.sound_events.map(func(ev): return [ev.id, ev.channel,
		ev.stop_on_get_hit]) == [[e.id, 1, false], [e.id, 0, true]])

	print("SOUNDS %d checks, %d failed: %s" % [_checks, _bad, "PASS" if _bad == 0 else "FAIL"])
	_finish(1 if _bad > 0 else 0)
	return false


# Ends the run, once the sounds have gone; the callback that called it goes on returning false until then
func _finish(code: int) -> void:
	await Quiet.silence(self, _arena)
	quit(code)


func _ask(id: int, prefix: String, group: int, number: int, channel := -1, freqmul := 1.0, volume := 100, stops := false) -> SoundEvent:
	var ev := SoundEvent.new(SoundEvent.PLAY, id)
	ev.ffx = prefix
	ev.group = group
	ev.number = number
	ev.channel = channel
	ev.freqmul = freqmul
	ev.volume = volume
	ev.stop_on_get_hit = stops
	return ev


func _low(ev: SoundEvent) -> SoundEvent:
	ev.low_priority = true
	return ev


func _stop(id: int, channel: int) -> SoundEvent:
	var ev := SoundEvent.new(SoundEvent.STOP, id)
	ev.channel = channel
	return ev


func _fresh() -> void:
	_sounds.stop_all()
	_started.clear()


func _play(events: Array) -> void:
	_arena.world.sound_events.assign(events)
	_sounds.play(_arena.world)
	_arena.world.sound_events.clear()


func _file(i: int) -> String:
	return "" if _started[i] == null else _started[i].stream.resource_path


func _level(i: int, linear: float) -> bool:
	return absf(db_to_linear(_started[i].volume_db) - linear) < 0.001


func _on(player_no: int, channel := -2) -> Array:
	return _sounds.sounding(player_no, channel).map(func(p): return p.stream.resource_path.get_file())


func _check(what: String, ok: bool) -> void:
	_checks += 1
	_bad += int(not ok)
	print("SOUND %s: %s" % [what, "ok" if ok else "FAILED: started %s, sounding %s and %s" % [str(range(_started.size()).map(_file)),
		str(_on(0)), str(_on(1))]])
