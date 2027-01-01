# A character's afterimages: IKEMEN GO's AfterImage (char.go 1299-1596), ported under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the
# top of vibugen_runtime). Every timegap ticks the character's picture is kept, length of them at most, and of those kept every framegap-th
# is drawn behind the character, each further back in the colours of the next step of a palette effect. Drawing only: nothing a character
# reads comes from here. The world has each character's cue run at the end of a frame (Entity.cue_after_images), and whoever draws takes
# drawn. Left out: IKEMEN GO's most a player may show on a frame, 512 in the release's settings (AfterImageMax), which 60 of one character do not reach.
extends RefCounted

const Support = preload("res://vibugen_runtime/core/support.gd")
const PalFx = preload("res://vibugen_runtime/rendering/palfx.gd")

const MAX_LENGTH := 60 # MaxAimgLength

## One kept picture of a character: which element, where and which way it looked.
class Picture:
	var element := -1 # Entity.cur_frame
	var owner # whose action the element is of (Entity.anim_char)
	var place := Vector2.ZERO # Entity.draw_pos, without a hit's shake
	var size := Vector2.ONE # Entity.draw_scale
	var angle := 0.0 # Entity.draw_angle
	var facing := 1.0
	var priority := 0
	var undarkened := false # not darkened by a SuperPause (Entity.ignore_darken_time)

	func copy() -> Picture:
		var p := Picture.new()
		p.element = element
		p.owner = owner
		p.place = place
		p.size = size
		p.angle = angle
		p.facing = facing
		p.priority = priority
		p.undarkened = undarkened
		return p


# the controller's parameters, with AfterImage.Run's defaults (newAfterImage, char.go 1320-1361; bytecode.go 7401)
var time := 1 # ticks it goes on keeping pictures; below 0: until another AfterImage
var length := 20
var timegap := 1
var framegap := 4
var trans := "default" # as Explod.trans
var alpha := Vector2i(-1, 0)
var pal_color := 1.0
var pal_invert := false
var invertblend := 0
var pal_bright := Vector3i(30, 30, 30)
var pal_contrast := Vector3i(120, 120, 220)
var pal_postbright := Vector3i.ZERO
var pal_add := Vector3i(10, 10, 25)
var pal_mul := Vector3(0.65, 0.65, 0.75)
var ignore_hit_pause := true # it keeps pictures in a hit pause too
# the rest
var steps: Array[PalFx] = [] # each step's palette effect
var kept: Array[Picture] = []
var next := 0 # the place in kept of the next one (imgidx)
var wait := 0 # ticks to the next one (restgap)
var count := 0 # pictures kept so far (reccount)
var clock := 0 # ticks since the start (timecount)
## This frame's afterimages, the nearest first: each a Picture and the number of its step.
var drawn: Array = []


# newAfterImage for a state of owner's (AfterImage.Run, bytecode.go 7391-7401)
func _init(owner = null) -> void:
	if owner != null:
		invertblend = PalFx.default_blend(owner)


# afterImageTime.Run (bytecode.go 7432-7444): so many ticks more from now, 1 for none
func set_time(ticks: int) -> void:
	time = 0 if ticks == 1 else ticks
	clock = 0


# palcolor (setPalColor, char.go 1363-1367): 256 is the picture's own colours, 0 grey
func set_color(x: int) -> void:
	pal_color = clampi(x, 0, 256) / 256.0


# AfterImage.setup (1424-1486): the palette effect of every step
func setup() -> void:
	length = clampi(length, 0, MAX_LENGTH)
	kept.resize(maxi(1, length))
	var bright := pal_bright
	var contrast := pal_contrast
	for i in length:
		if i > 0:
			for j in 3:
				bright[j] += pal_add[j] + (pal_postbright[j] if i == 1 else 0)
				contrast[j] = Support.i32_of(Support.f32(Support.f32(float(contrast[j])) * pal_mul[j]))
		var fx := PalFx.new()
		fx.enable = true
		fx.e_color = pal_color
		fx.e_invertall = pal_invert
		fx.invertblend = invertblend
		fx.e_invertblend = 3 if invertblend <= -2 and pal_invert else invertblend
		fx.e_add = bright
		fx.e_mul = contrast
		steps.append(fx)


# AfterImage.isActive (1538-1545)
func active() -> bool:
	return time != 0 and (time < 0 or clock < timegap * length + time - 1) and timegap >= 1 and timegap <= 32767 \
			and framegap >= 1 and framegap <= 32767


# AfterImage.recAndCue (1547-1595) with the character's picture now: which ones are drawn on this frame; then, when keep, that one is kept
func cue(now: Picture, keep: bool) -> void:
	drawn = []
	var last := mini(mini(count, kept.size()), length) / framegap * framegap
	for i in range(framegap, last + 1, framegap):
		var p := kept[(next - i + kept.size()) % kept.size()]
		if p.priority >= now.priority: # never before the character
			p.priority = now.priority - 2
		if time < 0 or clock / timegap - i < (time - 2) / timegap + 1:
			var step := i / framegap - 1
			var one := p.copy()
			one.priority -= step
			drawn.append([one, step])
	if keep:
		_keep(now)


# AfterImage.recAfterImg (1488-1536)
func _keep(now: Picture) -> void:
	if wait <= 0:
		var p := now.copy()
		p.priority -= 2
		kept[next] = p
		next = (next + 1) % kept.size()
		count += 1
		wait = timegap
	wait -= 1
	clock += 1
