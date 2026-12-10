# The world: it owns the tick (plan 7.1) and the entities it runs. Written for vibugen.
class_name VibugenWorld
extends Node

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")

var players: Array[Entity] = []
var round_state := 0
