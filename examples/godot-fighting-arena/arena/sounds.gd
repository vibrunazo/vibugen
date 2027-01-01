# The arena's sounds, written for vibugen: plays what the world's characters ask for (World.sound_events) with Godot's
# own players. A common sound (the prefix F) is one of effects/sounds/sounds.json, a character's own one of its
# sounds/sounds.json, which the build writes: a game with sounds of its own changes those folders, nothing here. A sound
# no list has is silent and said once.
# Which sound cuts which follows IKEMEN GO (SoundChannels.Request, sound.go 1163-1257; Char.playSound, char.go
# 6398-6478), read and not run: each player has 32 places. A sound on a numbered channel cuts its character's older one
# there; one on no channel (-1) takes a free place, or the oldest one's when all are taken, those on no channel first. A
# hit that is not guarded ends the sounds of the character hit that a PlaySnd put on channel 0. One of low priority neither
# cuts one on its channel nor takes a place from another. A looping one goes on until something ends it, or its character leaves.
# Not here: IKEMEN GO's stereo, which moves a sound to the side its character stands on, and so PlaySnd's pan and abspan and SndPan.
# The levels: the Fight bus (default_bus_layout.tres) is 6 dB down and Master ends in a limiter, for two loud sounds at
# once pass full scale.
extends Node

const SoundEvent = preload("res://vibugen_runtime/core/sound_event.gd")
const COMMON := "res://effects/sounds/"
const OWN := "res://chars/%s/sounds/"
const BUS := &"Fight"
const PLACES := 32 # WavChannels in IKEMEN GO's default configuration
const FRAMES := 60.0 # a second, as many as the arena runs
const FULL := 256 # IKEMEN GO's volume of a sound as recorded
const LOUDEST := 512
const ENDLESS := 1 << 30 # frames of a looping sound

## Each sound asked for, for a test: its event, and the player that has just started it, or null when none has.
signal asked(event: SoundEvent, player: AudioStreamPlayer)


class Place:
	var player: AudioStreamPlayer
	var owner_id := -1
	var channel := -1
	var since := 0 # the match's tick it began on
	var left := 0 # frames until it ends; 0: free; about ENDLESS for a loop
	var stop_on_get_hit := false


var _banks := {} # by folder: each sound's stream, by its group and number
var _places := {} # by player number: its Places, made as they are needed
var _loops := {} # by stream: the same sound, which begins again at its end
var _told := {} # the missing sounds said already


## Plays the sounds of one frame of the world's, in their order. Called once a frame, so it also counts the time.
func play(world) -> void:
	for player_no: int in _places.keys():
		var sounding_still := false
		for p: Place in _places[player_no]:
			p.left = maxi(p.left - 1, 0)
			if p.left > ENDLESS / 2 and not world.helpers.has(player_no):
				_stop(p)
			sounding_still = sounding_still or p.left > 0
		if not sounding_still and not world.helpers.has(player_no): # who has left the match (World.leave)
			for p: Place in _places[player_no]:
				p.player.queue_free()
			_places.erase(player_no)
	for ev: SoundEvent in world.sound_events:
		var e = world.player_by_id(ev.id)
		match ev.kind:
			SoundEvent.PLAY when ev.group >= 0: # a negative group plays nothing
				asked.emit(ev, _start(world, e, ev))
			SoundEvent.STOP_ON_GET_HIT:
				for p: Place in _places.get(e.player_no, []):
					if p.owner_id == e.id and p.stop_on_get_hit:
						_stop(p)
			SoundEvent.STOP when ev.channel == -1:
				stop_all()
			SoundEvent.STOP:
				for p: Place in _places.get(e.player_no, []):
					if p.owner_id == e.id and (ev.channel < 0 or p.channel == ev.channel):
						_stop(p)


func _exit_tree() -> void:
	stop_all()


## Ends every sound, for a new match, or a StopSnd of channel -1.
func stop_all() -> void:
	for places: Array in _places.values():
		for p: Place in places:
			_stop(p)


## The players sounding now for a player number, on a channel or (-2) on any.
func sounding(player_no: int, channel := -2) -> Array[AudioStreamPlayer]:
	var out: Array[AudioStreamPlayer] = []
	for p: Place in _places.get(player_no, []):
		if p.left > 0 and (channel == -2 or p.channel == channel):
			out.append(p.player)
	return out


func _start(world, e, ev: SoundEvent) -> AudioStreamPlayer:
	var own := ev.ffx == "" or ev.ffx == "s"
	var stream: AudioStream = null
	if own:
		stream = _bank(OWN % e.char_data.name).get(Vector2i(ev.group, ev.number))
	elif ev.ffx == "f":
		stream = _bank(COMMON).get(Vector2i(ev.group, ev.number))
	if stream == null:
		var what := "%s %d,%d" % [e.char_data.name + "'s own" if own else "the common " + ev.ffx.to_upper(), ev.group, ev.number]
		if not _told.has(what):
			_told[what] = true
			print("arena: no sound for %s: silent" % what)
		return null
	var p := _take(e.player_no, e.id, ev.channel if ev.channel < PLACES else -1, ev.low_priority)
	if p == null:
		return null
	p.since = world.match_time
	p.left = ENDLESS if ev.loop else ceili(stream.get_length() / ev.freqmul * FRAMES - 0.001)
	p.stop_on_get_hit = ev.stop_on_get_hit
	var volume := clampi(ev.volume, -25600, 25600)
	if own:
		volume = int(e.char_data.constants["data.volume"]) * volume / 100
	else:
		volume = volume * 64 / 25
	p.player.stream = _looping(stream) if ev.loop else stream # this ends what it was playing
	p.player.pitch_scale = ev.freqmul
	p.player.volume_db = linear_to_db(clampi(volume, 0, LOUDEST) / float(FULL))
	p.player.play()
	return p.player


# A sound that begins again at its end
func _looping(stream: AudioStream) -> AudioStream:
	if not _loops.has(stream):
		var again := stream.duplicate()
		if again is AudioStreamWAV:
			again.loop_mode = AudioStreamWAV.LOOP_FORWARD
			again.loop_end = roundi(again.get_length() * again.mix_rate)
		else: # an Ogg or an MP3
			again.loop = true
		_loops[stream] = again
	return _loops[stream]


# The place a new sound of an entity's goes to, or null when one of low priority has none. What still sounds there ends when its
# player gets the new stream
func _take(player_no: int, id: int, channel: int, low_priority: bool) -> Place:
	var places: Array = _places.get_or_add(player_no, [])
	var found: Place = null
	if channel >= 0:
		for p: Place in places:
			if p.owner_id == id and p.channel == channel:
				if low_priority and p.left > 0:
					return null
				found = p
				break
	if found == null:
		for p: Place in places:
			if p.left == 0:
				found = p
				break
	if found == null and places.size() < PLACES:
		found = Place.new()
		found.player = AudioStreamPlayer.new()
		found.player.bus = BUS
		add_child(found.player)
		places.append(found)
	if found == null and low_priority:
		return null
	if found == null:
		for p: Place in places:
			if found == null or (p.channel < 0) and (found.channel >= 0) or \
					(p.channel < 0) == (found.channel < 0) and p.since < found.since:
				found = p
	found.owner_id = id
	found.channel = channel
	return found


func _stop(p: Place) -> void:
	p.player.stop()
	p.left = 0


func _bank(folder: String) -> Dictionary:
	if not _banks.has(folder):
		var bank := {}
		if FileAccess.file_exists(folder + "sounds.json"): # a character may have none
			var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(folder + "sounds.json"))
			for s: Dictionary in data["sounds"].values():
				bank[Vector2i(int(s["group"]), int(s["number"]))] = load(folder + String(s["file"]))
		_banks[folder] = bank
	return _banks[folder]
