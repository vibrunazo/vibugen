# The on-screen controls of a phone: a stick under the left thumb, the jump and the six attacks under the right one, and the pause.
# They answer the level with the same held keys as its keyboard does, so nothing of the character knows about touch. On a PC they show
# with the argument --touch.
extends CanvasLayer

const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const TouchButton = preload("res://level/touch/touch_button.gd")
const TouchStick = preload("res://level/touch/touch_stick.gd")

const NO_FINGER := -1
const STICK_SHARE := 0.45 # of the screen's width, from the left: where a thumb gets the stick
const BOTH := 14.0 # a finger this near two attacks presses both: some moves ask for two at once
const BACK_AGAIN := 250 # milliseconds in which Android's second report of the back button is the same press
const ATTACKS := ["LK", "MK", "HK", "LP", "MP", "HP"] # a b c x y z

## Asks the level to begin again.
signal restart
## Set by a person: the character keeps his side, for walking backwards and the moves that begin with "back".
var keep_facing := false

var _area := Control.new() # what must stay clear of the camera's cutout
var _stick := TouchStick.new()
var _stick_finger := NO_FINGER
var _held := {} # by finger, the buttons under it
var _fresh := 0 # keys pressed since the level last asked: a tap shorter than a tick counts too
var _play: Array[TouchButton] = [] # shown in play
var _menu: Array[TouchButton] = [] # and in the pause
var _shade := ColorRect.new()
var _last_back := -1000


## Whether the level is played by touch.
static func wanted() -> bool:
	return OS.has_feature("mobile") or "--touch" in OS.get_cmdline_user_args()


func _ready() -> void:
	layer = 7
	process_mode = Node.PROCESS_MODE_ALWAYS
	_shade.color = Color(0, 0, 0, 0.55)
	_shade.set_anchors_preset(Control.PRESET_FULL_RECT)
	add_child(_shade)
	_area.set_anchors_preset(Control.PRESET_FULL_RECT)
	add_child(_area)
	_area.add_child(_stick)
	_place(_stick, Control.PRESET_BOTTOM_LEFT, Rect2(60, -240, 180, 180))
	for i in ATTACKS.size():
		var b := _button(_play, ATTACKS[i], Control.PRESET_BOTTOM_RIGHT, Rect2(-505 + 104 * (i % 3), -128 if i < 3 else -232, 92, 92))
		b.keys = 1 << (CommandList.HELD_BUTTONS_SHIFT + i)
	var jump := _button(_play, "Jump", Control.PRESET_BOTTOM_RIGHT, Rect2(-180, -190, 132, 132))
	jump.keys = CommandList.HELD_U
	var pause := _button(_play, "II", Control.PRESET_TOP_RIGHT, Rect2(-92, 24, 64, 64))
	pause.pressed = _set_paused.bind(true)
	pause.reach = 30
	var side := _button(_play, "", Control.PRESET_TOP_RIGHT, Rect2(-340, 24, 230, 64))
	side.reach = 10
	side.label_size = 22
	side.pressed = func() -> void:
		keep_facing = not keep_facing
		side.label = "Lock facing: %s" % ["on" if keep_facing else "off"]
	side.label = "Lock facing: off"
	_button(_menu, "Go on", Control.PRESET_CENTER, Rect2(-160, -140, 320, 84)).pressed = _set_paused.bind(false)
	_button(_menu, "Start again", Control.PRESET_CENTER, Rect2(-160, -40, 320, 84)).pressed = func() -> void:
		restart.emit()
		_set_paused(false)
	_button(_menu, "Quit", Control.PRESET_CENTER, Rect2(-160, 60, 320, 84)).pressed = func() -> void: get_tree().quit()
	_clear_of_cutout()
	_set_paused(false)
	get_window().go_back_requested.connect(_back)


## The keys held now, and those pressed and let go since it was last asked.
func keys() -> int:
	var bits := _fresh
	_fresh = 0
	for buttons: Array in _held.values():
		for b: TouchButton in buttons:
			bits |= b.keys
	var way := _stick.direction
	if way != Vector2.ZERO:
		# eight ways of 45 degrees each; what points up is left out, for the jump has its button
		var part := posmod(roundi(way.angle() / (PI / 4.0)), 8) # 0 right, 2 down, 4 left, 6 up
		if part in [7, 0, 1]:
			bits |= CommandList.HELD_R
		if part in [1, 2, 3]:
			bits |= CommandList.HELD_D
		if part in [3, 4, 5]:
			bits |= CommandList.HELD_L
	return bits


func _button(to: Array[TouchButton], label: String, corner: Control.LayoutPreset, rect: Rect2) -> TouchButton:
	var b := TouchButton.new()
	b.label = label
	b.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_area.add_child(b)
	_place(b, corner, rect)
	to.append(b)
	return b


func _place(c: Control, corner: Control.LayoutPreset, rect: Rect2) -> void:
	c.set_anchors_preset(corner)
	c.offset_left = rect.position.x
	c.offset_top = rect.position.y
	c.offset_right = rect.end.x
	c.offset_bottom = rect.end.y


# Off the camera's cutout, the same on both sides: the phone can be turned around.
func _clear_of_cutout() -> void:
	if not OS.has_feature("mobile"):
		return
	var screen := DisplayServer.screen_get_size()
	var safe := DisplayServer.get_display_safe_area()
	var margin := maxi(safe.position.x, screen.x - safe.end.x) * _area.get_viewport_rect().size.x / maxf(screen.x, 1.0)
	_area.offset_left = margin
	_area.offset_right = -margin


func _notification(what: int) -> void:
	if what == NOTIFICATION_APPLICATION_PAUSED and is_node_ready():
		_set_paused.call_deferred(true)


# Android's back button pauses, and quits from the pause.
func _back() -> void:
	var now := Time.get_ticks_msec()
	if now - _last_back < BACK_AGAIN:
		return
	_last_back = now
	if get_tree().paused:
		get_tree().quit()
	else:
		_set_paused(true)


func _set_paused(on: bool) -> void:
	for finger: int in _held.keys() + [_stick_finger]:
		_release(finger)
	_fresh = 0
	get_tree().paused = on
	_shade.visible = on
	_stick.visible = not on
	for b in _play:
		b.visible = not on
	for b in _menu:
		b.visible = on


func _input(event: InputEvent) -> void:
	if event is InputEventScreenTouch:
		if event.pressed:
			_press(event.index, event.position)
		else:
			_release(event.index)
	elif event is InputEventScreenDrag:
		_drag(event.index, event.position)


func _press(finger: int, point: Vector2) -> void:
	_release(finger)
	var under := _under(point)
	if under.is_empty():
		_take_stick(finger, point)
		return
	_hold(finger, under)
	if under[0].pressed.is_valid():
		under[0].pressed.call()


func _drag(finger: int, point: Vector2) -> void:
	if finger == _stick_finger:
		_stick.pull(point)
	elif not _held.has(finger):
		_take_stick(finger, point) # a thumb that stayed down through a pause takes the stick again
	elif _held[finger][0].keys != 0: # a thumb slides from one attack to the next
		var under := _under(point)
		if not under.is_empty() and under[0].keys != 0:
			_hold(finger, under)


func _hold(finger: int, under: Array[TouchButton]) -> void:
	var before: Array = _held.get(finger, [])
	for b in under:
		if b not in before:
			b.fingers += 1
			_fresh |= b.keys
	for b: TouchButton in before:
		if b not in under:
			b.fingers -= 1
	_held[finger] = under


func _release(finger: int) -> void:
	if finger == NO_FINGER:
		return
	if finger == _stick_finger:
		_stick_finger = NO_FINGER
		_stick.release()
	for b: TouchButton in _held.get(finger, []):
		b.fingers -= 1
	_held.erase(finger)


# The button a touch means: the nearest that reaches it, and with an attack a second one if the finger lies between the two.
func _under(point: Vector2) -> Array[TouchButton]:
	var near: Array[TouchButton] = []
	for b in _play + _menu:
		if b.visible and b.miss(point) <= b.reach:
			near.append(b)
	near.sort_custom(func(a: TouchButton, b: TouchButton) -> bool: return a.miss(point) < b.miss(point))
	var attacks := near.filter(func(b: TouchButton) -> bool: return b.keys >= 1 << CommandList.HELD_BUTTONS_SHIFT and b.miss(point) <= BOTH)
	return near.slice(0, 2 if attacks.size() > 1 and near[0] in attacks and near[1] in attacks else 1)


func _take_stick(finger: int, point: Vector2) -> void:
	if _stick_finger == NO_FINGER and _stick.visible and point.x < _area.get_viewport_rect().size.x * STICK_SHARE:
		_stick_finger = finger
		_stick.grab(point)
