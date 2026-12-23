# An action's clock: IKEMEN GO's Animation (anim.go), ported by hand under IKEMEN GO's MIT licence
# (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime), its clock only: no sprite, no interpolation, no drawing.
# A change of animation makes a new one with its clock at 0, as AnimationTable.get copies the table's
# (anim.go 1227-1235). A clock the runtime was not given (a world seeded from a trace, which does not hold it) is
# unknown: reading or stepping it is a stop, and the next change replaces it.

const AnimSet = preload("res://vibugen_runtime/core/anim_set.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")

var set: AnimSet
var base := 0 # where its elements begin in set.times
var count := 0 # how many elements
var loop_start := 0
var total_time := 0
var loop_time := 0
var pre_loop_time := 0
var cur_elem := 0 # curelem, from 0
var cur_elem_time := 0 # curelemtime
var cur_time := 0 # curtime
var known := true
var loop_end := false # loopend: the action has played through once; an explod ends by it


func _init(s: AnimSet, index: int) -> void:
	set = s
	base = s.first[index]
	count = s.first[index + 1] - base
	loop_start = s.loop_starts[index]
	total_time = s.total_times[index]
	loop_time = s.loop_times[index]
	pre_loop_time = s.pre_loop_times[index]


func _time(i: int) -> int:
	return set.times[base + i]


func _check() -> void:
	if not known:
		Unported.reached("the animation clock of a seeded world, which the trace does not hold, before a change")


# Animation.AnimTime (anim.go 485-487)
func anim_time() -> int:
	_check()
	return cur_time - total_time


# Animation.AnimElemTime (anim.go 489-503)
func elem_time(elem: int) -> int:
	_check()
	if elem > count:
		return mini(anim_time(), 0)
	var t := cur_time
	for i in maxi(0, elem) - 1:
		t -= maxi(0, _time(i))
	return t


# Animation.AnimElemNo (anim.go 504-548): the element, from 1, at time ticks from now
func elem_no(time: int) -> int:
	_check()
	if count == 0:
		return 0
	var i := cur_elem
	var oldt := 0
	if time <= 0:
		time += cur_elem_time
		var looped := false
		while true:
			if time >= 0:
				return i + 1
			i -= 1
			if i < 0 or (cur_elem >= loop_start and i < loop_start):
				if time == oldt:
					break
				oldt = time
				looped = true
				i = count - 1
			time += maxi(0, _time(i))
			if looped and i == count - 1 and _time(i) == -1:
				return i + 1
	else:
		time += cur_elem_time
		while true:
			time -= maxi(0, _time(i))
			if time < 0 or (i == count - 1 and _time(i) == -1):
				return i + 1
			i += 1
			if i >= count:
				if time == oldt:
					break
				oldt = time
				i = loop_start
	return count


# Animation.animSeek (anim.go 620-648): from elem, past the elements of 0 ticks or less (but a last one of -1)
func _seek(elem: int) -> void:
	elem = maxi(elem, 0)
	var foo := true
	while true:
		cur_elem = elem
		while cur_elem < count and _time(cur_elem) <= 0:
			if cur_elem == count - 1 and _time(cur_elem) == -1:
				break
			cur_elem += 1
		if cur_elem < count:
			break
		foo = not foo
		if foo:
			cur_elem = count - 1
			break
	cur_elem = clampi(cur_elem, 0, count - 1)


# The clock in Animation.UpdateSprite (anim.go 654-672): back to the loop start once the time has reached the total,
# then past the elements of 0 ticks. Its sprite, transparency, scale and angle are drawing, not the clock.
func _update_clock() -> void:
	if total_time > 0:
		if cur_time >= total_time:
			cur_elem_time = 0
			cur_elem = loop_start
		_seek(cur_elem)
		if pre_loop_time < 0:
			Unported.reached("an action whose time before its loop start is negative (UpdateSprite)")


# Animation.UpdateSprite (anim.go 654-672): the element whose sprite is shown, as an index into the set's arrays
func update_sprite() -> int:
	_update_clock()
	return base + cur_elem


# Animation.SetAnimElem (anim.go 587-619), with element time 0: elem from 1, which Char.setAnimElem has checked
func set_elem(elem: int) -> void:
	_check()
	cur_elem = maxi(0, elem - 1)
	if cur_elem >= count:
		cur_elem = 0
	cur_elem_time = 0
	_update_clock()
	loop_end = false
	cur_time = 0 # elem_time reads it: 0 first
	cur_time = -elem_time(cur_elem + 1) + cur_elem_time


# Animation.Action (anim.go 784-830), its clock: one tick's step
func action() -> void:
	_check()
	if count == 0:
		return
	_update_clock()
	if _time(cur_elem) <= 0:
		_next()
	if cur_elem < count:
		cur_elem_time += 1
		if cur_elem_time >= _time(cur_elem):
			_next()
			if cur_elem >= count:
				cur_elem = loop_start
	else:
		cur_elem = loop_start
	if total_time != -1 and cur_time >= total_time:
		cur_time = total_time - loop_time
	cur_time += 1
	if total_time != -1 and cur_time >= total_time:
		loop_end = true


# Action's next: the element after this one, past those of 0 ticks or less, unless the action holds on its last
func _next() -> void:
	if total_time != -1 or cur_elem < count - 1:
		cur_elem_time = 0
		while true:
			cur_elem += 1
			if (total_time == -1 and cur_elem == count - 1) or cur_elem >= count or _time(cur_elem) > 0:
				break
