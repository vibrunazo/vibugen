# What the world asks of whoever plays its sounds (World.sound_events), in the order it asked: a sound (Char.playSound's parameters,
# sound.go's PlaySndParams), the end of some of a character's, or a move of them between the speakers. Nothing here is heard: an
# example is the arena's arena/sounds.gd. A port of IKEMEN GO's code, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the
# top of vibugen_runtime).
class_name VibugenSoundEvent
extends RefCounted

const PLAY := 0
const STOP_ON_GET_HIT := 1 ## a hit that was not guarded ends those of the character's sounds with stop_on_get_hit
const STOP := 2 ## StopSnd: the character's sounds on channel end; for -1 everybody's, for any other below 0 all of its own
const PAN := 3 ## SndPan: the character's sounds on channel, or for one below 0 all of them, move to pan

var kind := PLAY
var id := 0 # the character's
var ffx := "" # the sound's prefix: none or "s" the character's own, "f" the common ones
var group := -1 # a sound of a group below 0 is none
var number := 0
var channel := -1 # below 0: none
var freqmul := 1.0
var volume := 100 # 100: as the character's data.volume says; 0: silent
var stop_on_get_hit := false
var low_priority := false # it does not cut what sounds on its channel, nor take a place when all are taken
var loop := false
var pan := 0.0 # to the side the character faces, in its own units, from where it stands; from the middle of the screen with abs_pan
var abs_pan := false


func _init(what: int, whose: int) -> void:
	kind = what
	id = whose
