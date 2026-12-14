# The camera: a port of IKEMEN GO's Camera (camera.go 5-607) in its fighting view, each float32 operation rounded as
# Go rounds it, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). Checked against
# IKEMEN GO's own camera.go by the differential harness (harness/run.sh cam). Not ported, each a stop by name: the
# Follow and Free views (set by debug keys only), the debug pause, and a stage that zooms (take_stage). The world
# gives what IKEMEN GO reads from sys: the game's width and height, the window's height scale, the logic speed and the
# zoom switch (world.gd).
extends RefCounted

const Support = preload("res://vibugen_runtime/core/support.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")

# math.MaxFloat32, from its bits: GDScript parses the decimal literal an ulp away
static var MAX_F32 := Support.f32_from_bits(0x7F7FFFFF)

var world # the world, for sys's fields: game_width, game_height, height_scale, logic_speed, zoom_active, stage
var freeze := false # sys.gsf(GSF_camerafreeze): AssertSpecial's global flag, which no ported controller sets
var view := 0 # Fighting_View; Follow_View 1, Free_View 2

# stageCamera's keys, copied from the stage at the round's start (system.go 2500), and the fields it keeps
var startx := 0
var starty := 0
var boundleft := 0
var boundright := 0
var boundhigh := 0
var boundlow := 0
var verticalfollow := 0.0
var floortension := 0
var tensionhigh := 0
var tensionlow := 0
var lowestcap := false
var tension := 0
var tensionvel := 0.0
var overdrawlow := 0
var cuthigh := 0
var cutlow := 0
var localcoord := [320, 240]
var localscl := 1.0
var zoffset := 0
var ztopscale := 1.0
var startzoom := 1.0
var zoomin := 1.0
var zoomout := 1.0
var ytensionenable := false
var autocenter := false
var zoomanchor := false
var boundhighzoomdelta := 0.0
var verticalfollowzoomdelta := 0.0
var zoomindelay := 0.0
var zoomindelaytime := 0.0
var zoominspeed := 1.0
var zoomoutspeed := 1.0
var yscrollspeed := 1.0
var aspectcorrection := 0.0
var zoomanchorcorrection := 0.0
var ywithoutbound := 0.0
var highest := 0.0
var prev_highest := 0.0
var lowest := 0.0
var prev_lowest := 0.0
var leftest := 0.0
var prev_leftest := 0.0
var rightest := 0.0
var prev_rightest := 0.0
var leftestvel := 0.0
var rightestvel := 0.0
var snap_to_target := false
var max_right := 0.0
var min_left := 0.0
var auto_zoom := false

# Camera's own
var pos := [0.0, 0.0]
var screen_pos := [0.0, 0.0]
var offset := [0.0, 0.0]
var xmin_cam := 0.0 # XMin, XMax
var xmax_cam := 0.0
var scale := 0.0
var min_scale := 0.0
var bound_l := 0.0
var bound_r := 0.0
var bound_h := 0.0
var bound_lo := 0.0
var zoff := 0.0
var half_width := 0.0
var extra_bound_h := 0.0


# sys.cam.stageCamera = s.stageCamera (system.go 2500): the stage's camera keys
func take_stage(s) -> void:
	for key in ["startx", "starty", "boundleft", "boundright", "boundhigh", "boundlow", "verticalfollow",
			"floortension", "tensionhigh", "tensionlow", "lowestcap", "tension", "tensionvel", "overdrawlow", "cuthigh",
			"cutlow", "zoffset", "ztopscale", "startzoom", "zoomin", "zoomout", "ytensionenable", "autocenter",
			"zoomanchor", "boundhighzoomdelta", "verticalfollowzoomdelta", "zoomindelay", "zoominspeed",
			"zoomoutspeed", "yscrollspeed", "auto_zoom"]:
		set(key, s.get(key))
	localcoord = s.localcoord.duplicate()
	localscl = s.camera_localscl
	# A stage that zooms runs on the harness's word alone, which cannot see the zoom's place in the tick: it stops until
	# a probe runs one. The zoom arithmetic a stage with no zoom reaches (its edges rounding past 320) is ported.
	if zoomin != 1.0 or zoomout != 1.0 or auto_zoom or startzoom != 1.0 or ztopscale != 1.0:
		Unported.reached("a stage that zooms (zoomin, zoomout, autozoom, startzoom or the top scale not 1), which " +
				"no probe has run")


# IKEMEN GO's Max, Min, Abs and Clamp (common.go), whose order of comparison decides a NaN's way, and whose Abs keeps
# a negative zero
static func gmax(a: float, b: float) -> float:
	return b if b > a else a


static func gmin(a: float, b: float) -> float:
	return b if b < a else a


static func gabs(v: float) -> float:
	return -v if v < 0 else v


static func gclamp(v: float, lo: float, hi: float) -> float:
	if v < lo:
		return lo
	if v > hi:
		return hi
	return v


static func _f(i: int) -> float: # float32(int32)
	return Support.f32(float(i))


# Ceil (common.go 137-139): int32(math.Ceil(float64(x)))
static func ceil_i32(x: float) -> int:
	return Support.i32_of(ceilf(x))


# Camera.Reset (camera.go 111-179)
func reset() -> void:
	var gw: float = world.game_width
	var gh: float = world.game_height
	var f := Support.f32
	if auto_zoom:
		bound_l = f.call(_f(Support.i32(boundleft - startx)) * localscl)
		bound_r = f.call(_f(Support.i32(boundright - startx)) * localscl)
	else:
		var widen: float = f.call(f.call(f.call(f.call(f.call(f.call(f.call(1.0 - zoomout) * 100.0) * zoomout) *
				f.call(1.0 / zoomout)) * f.call(1.0 / zoomout)) * Support.f32(1.6)) * f.call(gw / 320.0))
		bound_l = f.call(f.call(_f(Support.i32(boundleft - startx)) * localscl) - widen)
		bound_r = f.call(f.call(_f(Support.i32(boundright - startx)) * localscl) + widen)
	half_width = f.call(gw / 2.0)
	xmin_cam = f.call(bound_l - f.call(half_width / base_scale()))
	xmax_cam = f.call(bound_r + f.call(half_width / base_scale()))
	aspectcorrection = 0.0
	zoomanchorcorrection = 0.0
	zoomin = gmax(zoomin, zoomout)
	if cutlow == Support.I32_MIN:
		cutlow = Support.i32_of(f.call(_f(Support.i32(localcoord[1] - zoffset)) -
				f.call(_f(localcoord[1]) * Support.f32(0.05))))
	var stage_h: float = f.call(_f(localcoord[1]) * localscl)
	if f.call(stage_h - gh) < 0:
		aspectcorrection = gmin(0.0, f.call(f.call(stage_h - gh) + gmin(f.call(f.call(gh - stage_h) / 2.0),
				f.call(_f(overdrawlow) * localscl))))
	elif f.call(stage_h - gh) > 0:
		if Support.i32(cuthigh + cutlow) <= 0:
			aspectcorrection = f.call(_f(ceil_i32(stage_h)) - gh)
		else:
			var diff: float = f.call(_f(ceil_i32(stage_h)) - gh)
			var ch := ceil_i32(f.call(_f(cuthigh) * localscl))
			var cl := ceil_i32(f.call(_f(cutlow) * localscl))
			var tmp: float = f.call(f.call(_f(ch) * diff) / _f(Support.i32(ch + cl)))
			if f.call(diff - tmp) <= _f(cutlow):
				aspectcorrection = tmp
			else:
				aspectcorrection = f.call(diff - _f(cl))
	bound_h = f.call(_f(boundhigh) * localscl)
	bound_lo = f.call(_f(maxi(boundhigh, boundlow)) * localscl)
	boundlow = maxi(boundhigh, boundlow)
	tensionvel = gmax(gmin(tensionvel, 20.0), 0.0)
	if verticalfollow < 0:
		ytensionenable = true
	var xminscl: float = f.call(gw / f.call(f.call(gw - bound_l) + bound_r))
	if auto_zoom:
		var bh := 0.0
		if verticalfollow > 0:
			var shs: float = f.call(_f(localcoord[1]) * localscl)
			bh = gmin(0.0, f.call(f.call(f.call(f.call(_f(boundhigh) * localscl) + gh) + aspectcorrection) - shs))
		if boundhigh > 0:
			bh = f.call(bh + f.call(_f(boundhigh) * localscl))
		var yminscl: float = f.call(gh / f.call(240.0 - gmin(0.0, bh)))
		min_scale = gmax(zoomout, gmin(zoomin, gmax(xminscl, yminscl)))
		max_right = f.call(f.call(_f(boundright) * localscl) + half_width)
		min_left = f.call(f.call(_f(boundleft) * localscl) - half_width)
		zoomout = min_scale
		extra_bound_h = f.call(f.call(f.call(f.call(f.call(1.0 - zoomout) * 100.0) * f.call(1.0 / zoomout)) *
				Support.f32(2.2)) * f.call(gh / 240.0))
		boundhigh = Support.i32(boundhigh + Support.i32_of(f.call(extra_bound_h / localscl)))
	else:
		min_scale = gmax(zoomout, gmin(zoomin, xminscl))
		max_right = f.call(f.call(_f(boundright) * localscl) + f.call(half_width / zoomout))
		min_left = f.call(f.call(_f(boundleft) * localscl) - f.call(half_width / zoomout))


# Camera.Init (camera.go 181-196)
func init_round() -> void:
	reset()
	view = 0
	scale = startzoom
	pos[0] = Support.f32(_f(startx) * localscl)
	pos[1] = Support.f32(_f(starty) * localscl)
	ywithoutbound = pos[1]
	zoomindelaytime = zoomindelay
	snap_to_target = true
	set_screen_pos(pos[0], pos[1], Support.f32(scale / base_scale()))


# Camera.ResetTracking (camera.go 198-205)
func reset_tracking() -> void:
	leftest = MAX_F32
	rightest = -MAX_F32
	highest = MAX_F32
	lowest = -MAX_F32
	leftestvel = 0.0
	rightestvel = 0.0


# Camera.setScreenPos (camera.go 207-215)
func set_screen_pos(x: float, y: float, scl: float) -> void:
	var f := Support.f32
	var stage = world.stage
	for i in 2:
		offset[i] = f.call(f.call(stage.bga_offset[i] * stage.localscl) * scl)
	screen_pos[0] = f.call(f.call(x - f.call(half_width / scale)) - offset[0])
	screen_pos[1] = f.call(f.call(y - f.call(f.call(ground_level() - f.call(f.call(world.game_height - 240.0) * scl)) /
			scale)) - offset[1])
	pos[0] = x
	pos[1] = y


# Camera.SaveRestoreTracking (camera.go 219-243)
func save_restore_tracking() -> void:
	if highest == MAX_F32:
		highest = prev_highest
	else:
		prev_highest = highest
	if lowest == -MAX_F32:
		lowest = prev_lowest
	else:
		prev_lowest = lowest
	if leftest == MAX_F32:
		leftest = prev_leftest
	else:
		prev_leftest = leftest
	if rightest == -MAX_F32:
		rightest = prev_rightest
	else:
		prev_rightest = rightest


# Camera.Update (camera.go 245-252)
func update(scl: float, x: float, y: float) -> void:
	var f := Support.f32
	scale = f.call(base_scale() * scl)
	zoff = f.call(_f(zoffset) * localscl)
	if world.stage.zoomanchor:
		var gh: float = world.game_height
		zoomanchorcorrection = f.call(zoff - f.call(f.call(gh + aspectcorrection) -
				f.call(f.call(f.call(gh - zoff) + aspectcorrection) * scl)))
	set_screen_pos(x, y, scl)


# Camera.BaseScale and GroundLevel (camera.go 272-278)
func base_scale() -> float:
	return ztopscale


func ground_level() -> float:
	return Support.f32(Support.f32(zoff - aspectcorrection) - zoomanchorcorrection)


# Camera.zoomEnabled (camera.go 605-607)
func zoom_enabled() -> bool:
	return world.zoom_active and (zoomin != 1.0 or zoomout != 1.0 or auto_zoom)


# Camera.action (camera.go 280-508), the fighting view: the camera's next x, y and scale, as [x, y, scale]
func action(x: float, y: float, scl: float) -> Array:
	var f := Support.f32
	var new_x := x
	var new_y := y
	var new_scale := scl
	if freeze:
		return [new_x, new_y, new_scale]
	new_y = f.call(y / scl)
	if view != 0:
		Unported.reached("the camera's Follow and Free views (debug keys)")
		return [new_x, new_y, new_scale]
	var gw: float = world.game_width
	var gh: float = world.game_height
	var sl: float = f.call(_f(world.stage.screenleft) * localscl)
	var sr: float = f.call(_f(world.stage.screenright) * localscl)
	save_restore_tracking()
	if lowestcap:
		lowest = gmax(lowest, f.call(f.call(_f(boundhigh) * localscl) -
				f.call(f.call(f.call(gh - ground_level()) - _f(tensionlow)) / zoomout)))
	var ten := gmax(0.0, f.call(_f(tension) * localscl))
	var old_left: float = f.call(x - f.call(half_width / scl))
	var old_right: float = f.call(x + f.call(half_width / scl))
	var tl := old_left
	var tr := old_right
	if autocenter:
		tl = gmin(gmax(f.call(f.call(f.call(leftest + rightest) / 2.0) - f.call(half_width / scl)), min_left),
				f.call(max_right - f.call(f.call(2.0 * half_width) / scl)))
		tr = f.call(tl + f.call(f.call(2.0 * half_width) / scl))
	# the target edges, when a player passes a tension zone
	if leftest < f.call(tl + ten):
		var diff: float = f.call(tl - gmax(f.call(leftest - ten), min_left))
		tl = gmax(f.call(leftest - ten), min_left)
		tr = gmax(f.call(old_right - diff), gmin(f.call(rightest + ten), max_right))
	elif rightest > f.call(tr - ten):
		var diff: float = f.call(tr - gmin(f.call(rightest + ten), max_right))
		tr = gmin(f.call(rightest + ten), max_right)
		tl = gmin(f.call(old_left - diff), gmax(f.call(leftest - ten), min_left))
	if f.call(f.call(half_width * 2.0) / f.call(tr - tl)) < zoomout:
		var r_left := gmax(f.call(f.call(tl + ten) - leftest), 0.0)
		var r_right := gmax(f.call(rightest - f.call(tr - ten)), 0.0)
		var diff: float = f.call(2.0 * f.call(f.call(f.call(tr - tl) / 2.0) - f.call(half_width / zoomout)))
		if r_left > r_right:
			var diff2: float = f.call(r_left - r_right)
			tr = f.call(tr - gmin(diff2, diff))
			diff = f.call(diff - gmin(diff2, diff))
		elif r_right > r_left:
			var diff2: float = f.call(r_right - r_left)
			tl = f.call(tl + gmin(diff2, diff))
			diff = f.call(diff - gmin(diff2, diff))
		tl = f.call(tl + f.call(diff / 2.0))
		tr = f.call(tr - f.call(diff / 2.0))
		if f.call(leftest - tl) < sl:
			var d := gmin(f.call(sl - f.call(leftest - tl)), f.call(tl - min_left))
			if f.call(tr - rightest) < sr:
				var d2 := gmin(f.call(sr - f.call(tr - rightest)), f.call(max_right - tr))
				d = f.call(d - d2)
			tl = f.call(tl - d)
			tr = f.call(tr - d)
		elif f.call(tr - rightest) < sr:
			var d := gmin(f.call(sr - f.call(tr - rightest)), f.call(max_right - tr))
			tl = f.call(tl + d)
			tr = f.call(tr + d)
	var max_scale := zoomin
	if ytensionenable:
		max_scale = gmin(gmax(f.call(gh / f.call(f.call(lowest + f.call(_f(tensionlow) * localscl)) -
				f.call(highest - f.call(_f(tensionhigh) * localscl)))), zoomout), max_scale)
	if f.call(f.call(half_width * 2.0) / f.call(tr - tl)) < max_scale:
		if zoomindelaytime > 0:
			zoomindelaytime = f.call(zoomindelaytime - 1.0)
		else:
			var diff_left := gmax(f.call(f.call(leftest - ten) - tl), 0.0)
			if diff_left < 0:
				diff_left = 0.0
			var diff_right := gmin(f.call(f.call(rightest + ten) - tr), 0.0)
			if diff_right > 0:
				diff_right = 0.0
			var span: float = f.call(f.call(tr + diff_right) - f.call(tl + diff_left))
			if f.call(f.call(half_width * 2.0) / span) > max_scale:
				var excess: float = f.call(span - f.call(f.call(half_width * 2.0) / max_scale))
				var tmp: float = f.call(f.call(diff_left / f.call(diff_left - diff_right)) * excess)
				var tmp2: float = f.call(f.call(diff_right / f.call(diff_left - diff_right)) * excess)
				diff_left = f.call(diff_left + tmp)
				diff_right = f.call(diff_right + tmp2)
			if f.call(f.call(half_width * 2.0) / f.call(f.call(tr + diff_right) - f.call(tl + diff_left))) > scl:
				tl = f.call(tl + diff_left)
				tr = f.call(tr + diff_right)
			else:
				zoomindelaytime = zoomindelay
	else:
		zoomindelaytime = zoomindelay
	var target_x: float = f.call(f.call(tl + tr) / 2.0)
	var target_scale := gmin(f.call(f.call(half_width * 2.0) / f.call(tr - tl)), max_scale)
	if not ytensionenable:
		var ywb := ywithoutbound
		var vf: float = f.call(gmax(verticalfollow, 0.0) + f.call(f.call(target_scale - zoomout) *
				gmax(verticalfollowzoomdelta, 0.0)))
		var target_y: float = f.call(f.call(highest + f.call(_f(floortension) * localscl)) * vf)
		if snap_to_target:
			ywb = target_y
			new_y = ywb
		else:
			var unit: float = f.call(gw / 320.0)
			for i in 3:
				ywb = f.call(f.call(ywb * Support.f32(0.85)) + f.call(target_y * Support.f32(0.15)))
				if f.call(gabs(f.call(target_y - ywb)) * world.height_scale) < 1:
					ywb = target_y
				if gabs(f.call(new_y - ywb)) < f.call(unit * 5.5):
					new_y = ywb
				elif new_y > ywb:
					new_y = f.call(new_y - f.call(unit * 0.5))
					new_y = f.call(new_y - f.call(f.call(f.call(new_y - ywb) * vf) / 10.0))
				else:
					new_y = f.call(new_y + f.call(unit * 0.5))
					new_y = f.call(new_y + f.call(f.call(f.call(ywb - new_y) * vf) / 10.0))
		ywithoutbound = ywb
	else:
		target_scale = gmin(gmin(gmax(f.call(gh / f.call(f.call(lowest + f.call(_f(tensionlow) * localscl)) -
				f.call(highest - f.call(_f(tensionhigh) * localscl)))), zoomout), zoomin), target_scale)
		var reach: float = f.call(half_width * f.call(f.call(1.0 / zoomout) - f.call(1.0 / target_scale)))
		target_x = gmin(gmax(target_x, f.call(f.call(_f(boundleft) * localscl) - reach)),
				f.call(f.call(_f(boundright) * localscl) + reach))
		tl = f.call(target_x - f.call(half_width / target_scale))
		tr = f.call(target_x + f.call(half_width / target_scale))
		new_y = ywithoutbound
		var target_y: float = f.call(f.call(ground_level() / target_scale) +
				f.call(highest - f.call(_f(tensionhigh) * localscl)))
		if snap_to_target:
			new_y = target_y
		else:
			var diff: float = f.call(f.call(gw / 320.0) * 2.5)
			for i in 3:
				new_y = f.call(f.call(new_y + target_y) * 0.5)
				if gabs(f.call(target_y - new_y)) < diff:
					new_y = target_y
					break
				elif f.call(target_y - new_y) > diff:
					new_y = f.call(new_y + diff)
				else:
					new_y = f.call(new_y - diff)
		ywithoutbound = new_y
	# the tension's smoothing of x
	var new_left := old_left
	var new_right := old_right
	var logic_scale: float = f.call(60.0 / _f(world.logic_speed))
	if snap_to_target:
		new_left = tl
		new_right = tr
	else:
		var diff: float = f.call(gw / 3200.0)
		var step: float = f.call(f.call(diff * logic_scale) * tensionvel)
		for i in 3:
			new_left = f.call(new_left + f.call(f.call(f.call(f.call(tl - new_left) * Support.f32(0.05)) *
					logic_scale) * tensionvel))
			new_right = f.call(new_right + f.call(f.call(f.call(f.call(tr - new_right) * Support.f32(0.05)) *
					logic_scale) * tensionvel))
			var diff_left: float = f.call(tl - new_left)
			var diff_right: float = f.call(tr - new_right)
			if gabs(diff_left) <= step:
				new_left = tl
			elif diff_left > 0:
				new_left = f.call(new_left + step)
			else:
				new_left = f.call(new_left - step)
			if f.call(new_left - old_left) > 0 and f.call(new_left - old_left) < rightestvel:
				new_left = gmin(f.call(old_left + rightestvel), tl)
			elif f.call(new_left - old_left) < 0 and f.call(new_left - old_left) > leftestvel:
				new_left = gmax(f.call(old_left + leftestvel), tl)
			if gabs(diff_right) <= step:
				new_right = tr
			elif diff_right > 0:
				new_right = f.call(new_right + step)
			else:
				new_right = f.call(new_right - step)
			if f.call(new_right - old_right) > 0 and f.call(new_right - old_right) < rightestvel:
				new_right = gmin(f.call(old_right + rightestvel), tr)
			elif f.call(new_right - old_right) < 0 and f.call(new_right - old_right) > leftestvel:
				new_right = gmax(f.call(old_right + leftestvel), tr)
	new_scale = gmin(f.call(f.call(half_width * 2.0) / f.call(new_right - new_left)), zoomin)
	var z := reduce_zoom_speed(new_left, new_right, new_scale, old_left, old_right, scl)
	new_left = z[0]
	new_right = z[1]
	new_scale = z[2]
	new_x = f.call(f.call(new_left + new_right) / 2.0)
	new_y = reduce_y_scroll_speed(new_y, y)
	new_y = bound_y(new_y, new_scale)
	snap_to_target = false
	return [new_x, new_y, new_scale]


# Camera.reduceZoomSpeed (camera.go 510-547)
func reduce_zoom_speed(nl: float, nr: float, ns: float, ol: float, orr: float, os: float) -> Array:
	var f := Support.f32
	var speed := zoominspeed if ns > os else zoomoutspeed
	if speed < 0.0 or speed >= 1.0:
		return [nl, nr, ns]
	var scale_diff: float = f.call(ns - os)
	var left_abs := gabs(f.call(nl - ol))
	var right_abs := gabs(f.call(nr - orr))
	if gabs(scale_diff) < Support.f32(5e-4) or (left_abs < Support.f32(5e-5) and right_abs < Support.f32(5e-5)):
		return [nl, nr, ns]
	var adjusted_scale: float = f.call(os + f.call(speed * scale_diff))
	var scale_factor: float = f.call(adjusted_scale / ns)
	var width: float = f.call(nr - nl)
	var width_factor: float = f.call(1.0 / scale_factor)
	var width_diff: float = f.call(f.call(width * width_factor) - width)
	var total: float = f.call(left_abs + right_abs)
	var al: float = f.call(nl - f.call(f.call(width_diff * left_abs) / total))
	var ar: float = f.call(nr + f.call(f.call(width_diff * right_abs) / total))
	var e := keep_screen_edge(al, ar)
	e = keep_stage_edge(e[0], e[1])
	return hard_limit(e[0], e[1])


# Camera.keepScreenEdge, keepStageEdge and hardLimit (camera.go 549-582)
func keep_screen_edge(left: float, right: float) -> Array:
	var f := Support.f32
	var screen_leftest: float = f.call(leftest - f.call(_f(world.stage.screenleft) * localscl))
	if left > screen_leftest:
		right = f.call(right + f.call(screen_leftest - left))
		left = screen_leftest
	var screen_rightest: float = f.call(rightest + f.call(_f(world.stage.screenright) * localscl))
	if right < screen_rightest:
		left = f.call(left + f.call(screen_rightest - right))
		right = screen_rightest
	return [left, right]


func keep_stage_edge(left: float, right: float) -> Array:
	var f := Support.f32
	if left < min_left:
		right = f.call(right + f.call(min_left - left))
		left = min_left
	if right > max_right:
		left = f.call(left + f.call(max_right - right))
		right = max_right
	return [left, right]


func hard_limit(left: float, right: float) -> Array:
	left = gmax(left, min_left)
	right = gmin(right, max_right)
	var s := gmax(gmin(Support.f32(Support.f32(half_width * 2.0) / Support.f32(right - left)), zoomin), zoomout)
	return [left, right, s]


# Camera.reduceYScrollSpeed (camera.go 584-593)
func reduce_y_scroll_speed(new_y: float, old_y: float) -> float:
	var y_diff := Support.f32(new_y - old_y)
	if gabs(y_diff) < Support.f32(5e-5) or yscrollspeed < 0.0 or yscrollspeed >= 1.0:
		return new_y
	return Support.f32(old_y + Support.f32(y_diff * yscrollspeed))


# Camera.boundY (camera.go 595-603)
func bound_y(y: float, scl: float) -> float:
	var f := Support.f32
	if boundhighzoomdelta > 0:
		var top_bound: float = f.call(f.call(_f(boundhigh) * localscl) - f.call(ground_level() / zoomout))
		var bh: float = f.call(_f(boundhigh) * localscl)
		var bound_high: float = f.call(bh + f.call(f.call(f.call(f.call(top_bound + f.call(ground_level() / scl)) - bh) -
				f.call(zoomanchorcorrection / scl)) / boundhighzoomdelta))
		return f.call(gmin(gmax(y, bound_high), f.call(_f(boundlow) * localscl)) * scl)
	return f.call(gmin(gmax(y, f.call(_f(boundhigh) * localscl)), f.call(_f(boundlow) * localscl)) * scl)
