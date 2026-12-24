# The screen's shake: IKEMEN GO's EnvShake (system.go 6670-6708), one for the match, on the world. A port of IKEMEN GO's
# code, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). A hit, a fall and the controller
# EnvShake start it; the world counts it down. Whoever draws moves the stage, the characters and the explods on the stage by
# offset, to the left and up, in units of the 320-wide screen whatever the zoom; the bars stay.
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
var offset := Vector2.ZERO # curOffset: how far the picture is moved on this tick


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
	offset = Vector2.ZERO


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
	start()


# A fall's (fallEnvShake.Run, bytecode.go 11116-11131), ghv the get-hit values the hit left it in
func start_fall(ghv, scale: float) -> void:
	time = ghv.fall_envshake_time
	freq = ghv.fall_envshake_freq
	phase = ghv.fall_envshake_phase
	ampl = Support.f32(Support.f32(float(ghv.fall_envshake_ampl)) * scale)
	mul = ghv.fall_envshake_mul
	dir = ghv.fall_envshake_dir
	diradd = ghv.fall_envshake_diradd
	decay = ghv.fall_envshake_decay
	start()


# The controller EnvShake's ampl (envShake.Run, bytecode.go 10309-10312), whose parameters go into the fields after a clear; then start
func set_ampl(x: int, scale: float) -> void:
	ampl = Support.f32(float(Support.i32_of(Support.f32(Support.f32(float(x)) * scale))))


func start() -> void:
	if is_nan(phase): # setDefaultPhase (6700-6708)
		phase = 90.0 if freq >= 90.0 else 0.0
	if time <= 0: # restart (6692-6698)
		clear()
	else:
		cur_time = time


# EnvShake.update (6710-6752), once a tick, in a pause too: this tick's offset, then a tick less. It is counted in float64, as in Go
func update() -> void:
	if cur_time <= 0:
		if time > 0:
			clear()
		return
	var elapsed := float(time - cur_time)
	var at := Support.f32(phase + Support.f32(freq * elapsed))
	var towards := Support.f32(dir + Support.f32(diradd * elapsed))
	var factor := 1.0
	if mul != 0 and mul != 1: # once a cycle
		factor *= pow(mul, floorf(Support.f32(freq * elapsed) / 360.0))
	if decay != 0:
		factor *= pow(float(cur_time) / float(time), decay)
	var size := ampl * factor
	if size == 0:
		offset = Vector2.ZERO
	else:
		size *= sin(at * PI / 180.0)
		towards = -(towards * PI / 180.0)
		offset = Vector2(size * sin(towards), size * cos(towards))
	cur_time -= 1
