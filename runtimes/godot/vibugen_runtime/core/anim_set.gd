# A character's animations as IKEMEN GO's reader decodes them (anim.go, ReadAnimation): each action's element times,
# its loop start, the total, loop and pre-loop times the reader computes from them, and each element's Clsn2 boxes. The baker writes it
# (chars/<name>/data/animations.tres, compiler/backend-godot/assets.go); the clock that steps an action is
# anim_clock.gd. Written for vibugen.
class_name VibugenAnimSet
extends Resource

const Support = preload("res://vibugen_runtime/core/support.gd")

## Each action's number, in number order.
@export var numbers := PackedInt32Array()
## Where each action's elements begin in times, and one more entry: where the last action's end.
@export var first := PackedInt32Array()
## Every element's time in ticks, action after action: -1 holds for ever, 0 or less is passed over.
@export var times := PackedInt32Array()
## Each action's loop start: the element it goes back to after its last.
@export var loop_starts := PackedInt32Array()
## Each action's total time (-1 when its last element holds for ever), loop time and pre-loop time.
@export var total_times := PackedInt32Array()
@export var loop_times := PackedInt32Array()
@export var pre_loop_times := PackedInt32Array()
## Where each element's Clsn1 boxes (attack) begin in clsn1, in boxes, and one more entry: where the last element's end.
@export var clsn1_first := PackedInt32Array()
## Every Clsn1 box as four float32s' bits (left, top, right, bottom), element after element.
@export var clsn1 := PackedInt32Array()
## Where each element's Clsn2 boxes (hurt) begin in clsn2, in boxes, and one more entry: where the last element's end.
@export var clsn2_first := PackedInt32Array()
## Every Clsn2 box as four float32s' bits (left, top, right, bottom), element after element.
@export var clsn2 := PackedInt32Array()

var _index := {}


# The index of action no in the arrays, or -1 if the character has no such action.
func index_of(no: int) -> int:
	if _index.is_empty():
		for i in numbers.size():
			_index[numbers[i]] = i
	return _index.get(no, -1)


# The boxes of an element, as an index into the set's arrays: group 1 its Clsn1, 2 its Clsn2, each left, top, right, bottom
static func boxes(set: Resource, elem: int, group: int) -> Array:
	var starts: PackedInt32Array = set.clsn1_first if group == 1 else set.clsn2_first
	var bits: PackedInt32Array = set.clsn1 if group == 1 else set.clsn2
	var out := []
	for k in range(starts[elem], starts[elem + 1]):
		var box := []
		for c in 4:
			box.append(Support.f32_from_bits(bits[4 * k + c] & 0xFFFFFFFF))
		out.append(box)
	return out
