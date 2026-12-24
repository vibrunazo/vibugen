# What a frame draws on the stage, from the back to the front: the characters, their afterimages and the explods, in the order IKEMEN GO
# draws them (CharList.cueDraw, char.go 14224-14228; System.explodCueDraw and draw, system.go 3070-3119, 3684-3781; DrawList.draw, anim.go
# 1331-1391), ported under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). Whoever draws asks for it once a
# frame, after World.frame, and draws each item where it says; the stage goes behind them all, the bars in front.
extends RefCounted

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const AfterImage = preload("res://vibugen_runtime/rendering/after_image.gd")
const PalFx = preload("res://vibugen_runtime/rendering/palfx.gd")


## One picture: an explod's, a character's, or one of a character's afterimages.
class Item:
	var explod: Object = null # core/explod.gd; null for a character's
	var entity: Entity # the character, or the explod's owner
	var image: AfterImage.Picture = null # the afterimage's; null for the character's own
	var step := -1 # which step of the afterimages' colours
	var priority := 0

	## The palette effect it is drawn in, for PalFx.get_final with the world's all_palfx; null for none of its own.
	func palfx() -> PalFx:
		if image != null:
			return entity.after_image.steps[step]
		if explod != null and explod.own_pal:
			return null
		return entity.palfx

	## Whether a SuperPause that darkens the stage leaves it as it is.
	func undarkened() -> bool:
		if image != null:
			return image.undarkened
		return entity.ignore_darken_time > 0


static func of(world: Object) -> Array[Item]:
	var of_characters: Array[Item] = []
	for e: Entity in world.run_order: # the later turn's behind, at one priority, and the older afterimage
		if e.anim == null:
			continue
		if e.after_image != null:
			for pair: Array in e.after_image.drawn:
				var item := Item.new()
				item.entity = e
				item.image = pair[0]
				item.step = pair[1]
				item.priority = item.image.priority
				_insert(of_characters, item)
		if not e.invisible:
			var item := Item.new()
			item.entity = e
			item.priority = e.spr_priority
			_insert(of_characters, item)
	var owners := {}
	for e: Entity in world.players:
		owners[e.id] = e
	var out: Array[Item] = []
	var next := 0
	for x in world.explod_draw_order(): # which is in order: at one priority they are all behind the characters
		var item := Item.new()
		item.explod = x
		item.entity = owners[x.owner_id]
		item.priority = x.draw_priority()
		while next < of_characters.size() and (x.layer > 0 or not x.under and of_characters[next].priority < item.priority):
			out.append(of_characters[next])
			next += 1
		out.append(item)
	out.append_array(of_characters.slice(next))
	return out


# Puts an item before all those of its priority
static func _insert(items: Array[Item], item: Item) -> void:
	var at := items.size()
	while at > 0 and items[at - 1].priority >= item.priority:
		at -= 1
	items.insert(at, item)
