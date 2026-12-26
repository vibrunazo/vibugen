# The entities a redirect names. A port of IKEMEN GO's Char.enemy and Char.isEnemyOf (docs/port-map.md), under IKEMEN
# GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).

const Entity = preload("res://vibugen_runtime/core/entity.gd")


# Char.enemy (char.go 5100-5120): the nth player, in player order, that is c's enemy; null if there is none. Which of them count
# the environment says, as it does for EnemyNear: in a fight all of them. NumEnemy is not ported; it must count the same ones.
static func enemy(c: Entity, n: int) -> Entity:
	if n < 0:
		return null
	var all: Array = c.world.players.filter(func(e: Entity) -> bool: return e != null and is_enemy_of(c, e))
	all = c.world.environment.enemies(c, all, false)
	return all[n] if n < all.size() else null


# Char.isEnemyOf (char.go 5178-5198). team_side is IKEMEN GO's teamside + 1, so its "teamside < 0" is team_side < 1.
static func is_enemy_of(c: Entity, e: Entity) -> bool:
	if e.disabled:
		return false
	if e.team_side < 1 or e.team_side == c.team_side:
		return false
	if e.standby:
		return false
	return true
