# The screen's shake: IKEMEN GO's EnvShake (system.go 6670-6708), one for the match, on the world. A port of IKEMEN GO's
# code, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). What a hit sets
# (hit_result.gd) is here; the shake's tick (update, 6710-6752) and the offset the drawing takes from it (getOffset) are
# 1d's step 2b, so nothing moves the picture yet.
const Support = preload("res://vibugen_runtime/core/support.gd")

var time := 0
var freq := 60.0
var ampl := -4.0
var phase := NAN
var mul := 1.0
var dir := 0.0
var diradd := 0.0
var decay := 0.0
var cur_time := 0 # the ticks left


func clear() -> void:
	time = 0
	freq = 60.0
	ampl = -4.0
	phase = NAN
	mul = 1.0
	dir = 0.0
	diradd = 0.0
	decay = 0.0
	cur_time = 0


# The end of a hit that shakes the screen (hitResultCheck, char.go 11677-11688), hd the HitDef and scale its owner's
# local scale: what the HitDef says takes the place of any shake under way
func start_hit(hd, scale: float) -> void:
	time = hd.envshake_time
	freq = hd.envshake_freq
	phase = hd.envshake_phase
	ampl = Support.f32(float(Support.i32_of(Support.f32(Support.f32(float(hd.envshake_ampl)) * scale)))) # truncated
	mul = hd.envshake_mul
	dir = hd.envshake_dir
	diradd = 0.0
	decay = 1.0
	if is_nan(phase): # setDefaultPhase (6700-6708)
		phase = 90.0 if freq >= 90.0 else 0.0
	cur_time = time # restart (6692-6698): a hit's time is above 0
