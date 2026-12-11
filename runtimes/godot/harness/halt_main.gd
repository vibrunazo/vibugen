# The halt check's main scene, written for vibugen (compiler/backend-godot/halt_test.go): two players of the fixture
# vghalt, entities 56 and 57, each set in its state 1000, so that 56 acts first in each tick (the run order's ties go
# by id). The world ticks until it halts (World.check_halt), then ten ticks more, and prints one line about 56:
# "HALT tick=<the world's tick the halt came on> reason=<why> signals=<how many times the world emitted halted>
# state=<state> var0=<var(0)> pos=<x> time=<the state's time> moved=<whether any of those or the world's tick count
# changed over the ten ticks after> after=<the halt's tick then> minus=<the entity's minus at the halt: 1 where its
# action turn ended, 3 had the tick gone on to charUpdate> other=<57's var(0) at the halt: one less than 56's when
# its turn in the halted tick did not run>". It quits with 0, or 1 when the world never halts.
extends Node

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")

var signals := 0


func _ready() -> void:
	var consts = load("res://chars/vghalt/constants.gd")
	var data := CharData.new("vghalt", load("res://chars/vghalt/states/index.gd").STATES, consts.VALUES,
		consts.LOCALCOORD)
	data.table = consts.TABLE
	var world := World.new()
	var e := _player(data, 0)
	var other := _player(data, 1)
	world.add_player(e)
	world.add_player(other)
	world.round_state = 2
	world.halted.connect(func(_why: String, _at: int) -> void: signals += 1)
	var n := 0
	while world.halt_reason == "" and n < 100:
		world.tick()
		n += 1
	var tick_at := world.halt_tick
	var at := [e.state_no, e.vars.get(0, 0), e.pos.x, e.state_time, world.ticks, e.minus, other.vars.get(0, 0),
		other.state_no]
	for i in 10:
		world.tick()
	var later := [e.state_no, e.vars.get(0, 0), e.pos.x, e.state_time, world.ticks, e.minus, other.vars.get(0, 0),
		other.state_no]
	print("HALT tick=%d reason=%s signals=%d state=%d var0=%d pos=%.1f time=%d moved=%s after=%d minus=%d other=%d" % [tick_at,
		world.halt_reason, signals, at[0], at[1], at[2], at[3], str(at != later), world.halt_tick, at[5], at[6]])
	var code := 0 if world.halt_reason != "" else 1
	world.free()
	get_tree().quit(code)


# A player of the fixture in its state 1000: the n-th, entity 56 + n, standing, with life and no control.
func _player(data: CharData, n: int) -> Entity:
	var e := Entity.new()
	e.char_data = data
	e.state_owner = data
	e.constants = data.constants
	e.id = 56 + n
	e.player_no = n
	e.team_side = n % 2 + 1
	e.state_no = 1000
	e.physics = "N"
	e.life = 1000
	e.local_scale = Support.f32(320.0 / data.localcoord.x)
	e.minus = 3
	return e
