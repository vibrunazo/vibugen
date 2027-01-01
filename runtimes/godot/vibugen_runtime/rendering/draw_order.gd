# What a frame draws on the stage, from the back to the front: the projectiles, the characters, their afterimages and the explods, in the
# order IKEMEN GO draws them (System.cueDraw, system.go 2765-2771; CharList.cueDraw, char.go 14224-14228; System.explodCueDraw and draw,
# system.go 3070-3119, 3684-3781; DrawList.draw, anim.go 1331-1391), ported under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). Whoever draws asks for it once a
# frame, after World.frame, and draws each item where it says; the stage goes behind them all, the bars in front.
extends RefCounted

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const AfterImage = preload("res://vibugen_runtime/rendering/after_image.gd")
const PalFx = preload("res://vibugen_runtime/rendering/palfx.gd")
const Projectile = preload("res://vibugen_runtime/core/projectile.gd")


## One picture: a projectile's, an explod's, a character's, or one of a character's afterimages.
class Item:
	var projectile: Projectile = null # a projectile's
	var explod: Object = null # an explod's: core/explod.gd
	var entity: Entity # the character, or the projectile's owner, or the player whose an explod is
	var image: AfterImage.Picture = null # the afterimage's; null for the character's own
	var step := -1 # which step of the afterimages' colours
	var priority := 0

	## The palette effect it is drawn in, for PalFx.get_final with the world's all_palfx; null for none of its own.
	func palfx() -> PalFx:
		if image != null:
			return entity.after_image.steps[step]
		if explod != null:
			return null if explod.own_pal else explod.palfx
		return entity.palfx if projectile == null else projectile.palfx

	## How far it is turned to the left about its axis, as it is seen, in degrees: a Sprite2D's rotation_degrees is the same below 0.
	func angle() -> float:
		if image != null:
			return image.angle
		return entity.draw_angle() if explod == null and projectile == null else 0.0

	## Its transparency: none, add or sub, by alpha; default the action's own.
	func trans() -> String:
		if image != null:
			return entity.after_image.trans
		if explod != null:
			return explod.trans
		return entity.trans if projectile == null else "default"

	func alpha() -> Vector2i:
		if image != null:
			return entity.after_image.alpha
		if explod != null:
			return explod.alpha
		return entity.alpha if projectile == null else Vector2i(-1, 0)

	## Whether the colour of an EnvColor hides it (system.go 3649, 3757-3776): all but what is in front of the characters, and with under
	## only what is behind them whatever its priority. Nobody draws it then.
	func covered() -> bool:
		var over = entity.world.env_color
		if over.time == 0 or explod != null and explod.layer > 0:
			return false
		return not over.under or explod != null and explod.under

	## Whether a SuperPause that darkens the stage leaves it as it is.
	func undarkened() -> bool:
		if image != null:
			return image.undarkened
		var whose: Entity = entity if explod == null else entity.world.player_by_id(explod.owner_id)
		return whose != null and whose.ignore_darken_time > 0


static func of(world: Object) -> Array[Item]:
	var items: Array[Item] = [] # all but the explods
	for p: Projectile in world.projectiles: # in front of the characters, at one priority, and the older in front
		if p.anim == null or p.owner.disabled:
			continue
		var item := Item.new()
		item.projectile = p
		item.entity = p.owner
		item.priority = p.draw_priority()
		_insert(items, item)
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
				_insert(items, item)
		if not e.invisible:
			var item := Item.new()
			item.entity = e
			item.priority = e.spr_priority
			_insert(items, item)
	var owners := {}
	for e: Entity in world.players:
		owners[e.player_no] = e
	var out: Array[Item] = []
	var next := 0
	for x in world.explod_draw_order(): # which is in order: at one priority they are all behind the others
		var item := Item.new()
		item.explod = x
		item.entity = owners[x.player_no]
		item.priority = x.draw_priority()
		while next < items.size() and (x.layer > 0 or not x.under and items[next].priority < item.priority):
			out.append(items[next])
			next += 1
		out.append(item)
	out.append_array(items.slice(next))
	return out


# Puts an item before all those of its priority
static func _insert(items: Array[Item], item: Item) -> void:
	var at := items.size()
	while at > 0 and items[at - 1].priority >= item.priority:
		at -= 1
	items.insert(at, item)
