# The entities a redirect names. A port of IKEMEN GO's Char.enemy and Char.isEnemyOf (docs/port-map.md), under IKEMEN
# GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).

const Entity = preload("res://vibugen_runtime/core/entity.gd")


# Char.enemy (char.go 5100-5120): the nth player, in player order, that is c's enemy; null if there is none
static func enemy(c: Entity, n: int) -> Entity:
	var all := enemies(c)
	return all[n] if n >= 0 and n < all.size() else null


# The players that are c's enemies, in player order, which NumEnemy counts (Char.numEnemy, char.go 5674-5684). Which of them count the
# environment says, as it does for EnemyNear: in a fight all of them, the dead too
static func enemies(c: Entity) -> Array:
	var all: Array = c.world.players.filter(func(e: Entity) -> bool: return e != null and is_enemy_of(c, e))
	return c.world.environment.enemies(c, all, false)


# Char.isEnemyOf (char.go 5178-5198). team_side is IKEMEN GO's teamside + 1, so its "teamside < 0" is team_side < 1.
static func is_enemy_of(c: Entity, e: Entity) -> bool:
	if e.disabled:
		return false
	if e.team_side < 1 or e.team_side == c.team_side:
		return false
	if e.standby:
		return false
	return true
