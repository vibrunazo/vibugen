# The world: it owns the tick (plan 7.1) and the entities it runs. Written for vibugen; tick, action, char_update and
# update_run_order are ports of IKEMEN GO's System.action, CharList.action, CharList.update and
# CharList.updateRunOrder, as far as step 3 runs them (docs/port-map.md), under IKEMEN GO's MIT licence
# (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
class_name VibugenWorld
extends Node

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const FightEnvironment = preload("res://vibugen_runtime/core/fight_environment.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Redirect = preload("res://vibugen_runtime/core/redirect.gd")
const Camera = preload("res://vibugen_runtime/core/camera.gd")
const Stage = preload("res://vibugen_runtime/core/stage.gd")
const HitResult = preload("res://vibugen_runtime/core/hit_result.gd")
const HitDef = preload("res://vibugen_runtime/core/hit_def.gd")
const AnimSet = preload("res://vibugen_runtime/core/anim_set.gd")
const Explod = preload("res://vibugen_runtime/core/explod.gd")
const Projectile = preload("res://vibugen_runtime/core/projectile.gd")
const EnvColor = preload("res://vibugen_runtime/core/env_color.gd")
const EnvShake = preload("res://vibugen_runtime/core/env_shake.gd")
const PalFx = preload("res://vibugen_runtime/rendering/palfx.gd")
const ANY_BUTTON := 0x3FF0 # IB_anybutton (input.go 374): the buttons a to m, no direction
const FT_KO := 1 # FinishType (fightscreen.go 15-20): a KO, a double KO, time over, and a draw by it
const FT_DKO := 2
const FT_TO := 3
const FT_TODRAW := 4
# WinType (fightscreen.go 24-52); SetPerfect adds WT_PNormal to one below WT_Perfect, SetClutch WT_CNormal
const WT_NORMAL := 0
const WT_SPECIAL := 1
const WT_HYPER := 2
const WT_CHEESE := 3
const WT_TIME := 4
const WT_THROW := 5
const WT_SUICIDE := 6
const WT_TEAMMATE := 7
const WT_PERFECT := 8
const WT_PERFECT_ADD := 11
const WT_CLUTCH_ADD := 19

var players: Array[Entity] = [] # IKEMEN GO's sys.chars[i][0], in player order
var helpers := {} # IKEMEN GO's sys.chars[i][1:], each player's helpers by player number, in the order they were made
var projectiles: Array[Projectile] = [] # IKEMEN GO's sys.projs: every player's, in the players' numbers' order and each one's by age
var run_order: Array[Entity] = [] # CharList.runOrder
var _last_no := [-2, -1] # the highest number each side has had, there or gone (join)
var _in_frame := false # a frame runs: nobody joins or leaves
# The round's timings: the release's data/fight.def [Round] values (oracle/config/release.sha256 pins it), World
# settings at the pin's values rather than read from a screenpack (docs/vibugen-vs-ikemen.md)
var start_waittime := 30 # start.waittime
var round_time := 0 # round.time: when the round call begins, in the fight screen's own ticks
var callfight_time := 60 # callfight.time: how long the fight call waits after the round call begins
var ctrl_time := 50 # ctrl.time
var over_waittime := 45 # over.waittime: round state 4 below it (roundState), the state the round's end waits for
var over_hittime := 10 # over.hittime: the round's end is decided until the countdown passes it; the wins count at it
var over_wintime := 45 # over.wintime: the win poses, this long into round state 4
var over_forcewintime := 900 # over.forcewintime: how long round state 4 waits for a player not ready (fixed in IKEMEN GO)
var over_time := 300 # over.time: how long after round state 4 the round's fade-out may begin
var fadeout_time := 30 # fadeout.time: the round's fade-out, which has no animation under the pin: its duration
var clutch_threshold := 10 # clutch.threshold: IKEMEN GO's default, which the release does not change
# sys.matchWins and sys.maxDraws, by side: the wins a side needs and the draws it may reach (config.ini under the pin;
# a run's -rounds and -draws change them, main.lua 1022-1031)
var match_wins := [2, 2]
var max_draws := [1, 1]
# The palette each player was asked for (a run's -pN.color or -pN.pal, main.lua 975-989), 0 for none: then palette 1,
# or for a character already on the other side the next palette not taken. A match falls back from a palette the
# character does not have (start_match)
var asked_palettes := [0, 0]
# Each player's start life (a run's -pN.life, IKEMEN GO's ocd().life, main.go 281), -1 for none: the life maximum then
var start_life := [-1, -1]
# The power each player starts the match with (IKEMEN GO's -p1.power, system.go 4335-4336); -1 for none
var start_power := [-1, -1]
# sys.maxRoundTime: config.ini's Time 99 counts of fight.def's time.framespercount 60 (main.lua 1064), LegacyTime off
var max_round_time := 5940
# A new world is a round under way: its countdown at 0, the fight call made, the timer full. Whoever runs a world from a
# round's start sets the countdown (reset_round); a trace's seed sets it from the trace's round states
var intro := 0 # sys.intro: the round's countdown, which step_round_state steps
var cur_round_time := 5940 # sys.curRoundTime: the round's timer, which steps once the countdown reaches 0
var round_no := 1 # sys.roundNo: the match's round
var home_side := 1 # sys.home + 1: the side IsHomeTeam is true for, the first unless whoever starts the match says otherwise
var match_no := 1 # sys.matchNo: the match, counted from 1; only a first match is ported
var rounds_existed := [0, 0] # sys.roundsExisted, by side: the rounds a side has finished, 0 in round 1
var helper_max := 56 # config.ini's HelperMax: the players' ids follow it (sys.lastCharId, system.go 2204)
var last_id := 0 # sys.lastCharId: the last id given
# Team.PowerShare (config.ini, on under the pin): a side's players share the power of its first one (Entity.power_owner)
var power_share := true
var finish_type := 0 # sys.finishType: FT_NotYet 0, FT_KO 1, FT_DKO 2, FT_TO 3, FT_TODraw 4
# The round's end (System.roundEndDecision and stepRoundState): the side that won (-1 for none), each side's win type
# (the WT_ constants, plus 11 for a perfect, 19 for a clutch), each side's effective loss, the wins and draws, the
# win-pose and forced-win timers, whether the win poses were skipped, and whether the round's fade-out has begun
var win_team := -1
var win_type := [0, 0]
var effective_loss := [false, false]
var wins := [0, 0]
var draws := 0
var winpose_time := 45
var winwait_time := 900
var win_skipped := false
var fade_out := false
var post_match := false # sys.postMatchFlg: the match is over, and the world runs no more
# The KO's slow motion (FightScreenRound's slow.time, slow.speed and slow.fadetime, fight.def under the pin), and
# sys.slowtime, the ticks of it left, which counts down from the KO on
var slow_time := 60
var slow_speed := 0.25
var slow_fadetime := 45
var slowtime := 60
# The frame clock (sys.tickCount, oldTickCount, tickCountF, lastTick, nextAddTime, turbo; addFrameTime, system.go
# 2626): a frame adds the speed to the clock, and a tick begins on the frame after it passes a whole number. At speed 1
# each frame is a tick; in the slow motion a tick takes several, and the camera, the screen's bounds and the KO's echo
# step on each. turbo is the speed for whoever draws (1 but in the slow motion)
var tick_count := 0
var old_tick_count := -1
var tick_count_f := 0.0
var last_tick := 0.0
var next_add_time := 1.0
var turbo := 1.0
# sys.specialFlag, the global AssertSpecial flags round flow reads (GSF_intro, GSF_timerfreeze, GSF_roundnotover): set
# by AssertSpecial, cleared each tick before the characters run, so the countdown reads the ones asserted on the tick
# before
var assert_intro := false
var assert_timer_freeze := false
var assert_round_not_over := false
# The drawing's global flags (GSF_nobardisplay, GSF_nobg, GSF_nofg, GSF_nomusic), set and cleared as the two above, for
# whatever draws to read: the bars, the stage's background and foreground, the music. Nothing in vibugen draws them or
# plays music yet (docs/vibugen-vs-ikemen.md)
var assert_no_bar_display := false
var assert_no_bg := false
var assert_no_fg := false
var assert_no_music := false
# The KO's two (GSF_nokosnd, which the KO's sound and its echo read, and GSF_nokoslow, which the slow motion's speed
# reads), set and cleared as the others
var assert_no_ko_snd := false
var assert_no_ko_slow := false
# The match's two pauses, SuperPause's and Pause's (step_pauses): the ticks left of each; what was asked for on this tick,
# its time's complement while it waits for the next, 0 or above when nothing does; the player who asked last; how many of
# its last ticks keep a held player's commands; whether the stage's animation stands still (stage.go 1808) and how bright the
# stage is (system.go 3639), for whatever draws them
var super_time := 0
var super_time_buffer := 0
var super_player_no := 0
var super_end_cmd_buf_time := 0
var super_pause_bg := false
var super_brightness := 0.0
var pause_time := 0
var pause_time_buffer := 0
var pause_player_no := 0
var pause_end_cmd_buf_time := 0
var pause_bg := false
var env_shake := EnvShake.new() # the screen's shake (sys.envShake)
var env_color := EnvColor.new() # the colour over the screen (sys.envcol)
var all_palfx := PalFx.new() # the palette effect over everything (sys.allPalFX), the controller AllPalFX's
var bg_palfx := PalFx.new() # and over the stage (sys.bgPalFX), BGPalFX's
# FightScreenRound's two calls (fightscreen.go 3436-3674), as far as they gate the countdown: their phases and timers.
# Their animations, sounds and drawing are not ported; a phase never reaches 2 here, which only the round call's and
# the fight call's animations end, and which nothing in the countdown reads
var round_display_phase := 0
var round_display_timer := 0
var fight_display_phase := 1
var fight_display_timer := 0
var enemy_near_changed := false # CharList.enemyNearChanged: a player moved, so every entity's enemy lists are stale
# sys.gameWidth: the game's width, 240 times the fight's aspect, which under the pin is the stage's 4:3 (vibugen's
# stage, localcoord 320, 240: getFightAspect, system.go 585-603); read, and run on probe 39's stand friction
var game_width := 320.0
# sys.gameHeight: 240 for the 4:3 fight (applyFightAspect, system.go 649-684)
var game_height := 240.0
# sys.heightScale: the window's height over the game's (system.go 686), which IKEMEN GO's camera reads in its y
# smoothing (camera.go 401): 720 / 240 under the pin, whose configuration keeps the default GameHeight of 720. A
# display setting in the game's logic: docs/vibugen-vs-ikemen.md
var height_scale := 3.0
# sys.gameLogicSpeed(): 60 plus GameSpeed times GameSpeedStep (system.go 4424-4428), 60 under the pin
var logic_speed := 60
# sys.cfg.Config.ZoomActive: on, IKEMEN GO's default, which the pin keeps
var zoom_active := true
## What the characters' surroundings answer: the fight's, unless a game gives its own before the match starts
var environment := FightEnvironment.new()
var stage = Stage.new() # sys.stage, the parts the camera and the bounds read
var camera = Camera.new() # sys.cam
var xmin := 0.0 # sys.xmin, sys.xmax: the players' x limits, from the camera (x_limits)
var xmax := 0.0
var match_time := 0 # sys.matchTime: counted in globalTick; GameTime adds the prematch time, 0 under the pin and replays
# sys.tmode and sys.numSimul, by side: the team mode (TM_Single 0, TM_Simul 1, TM_Turns 2, TM_Tag 3) and how many
# players a simul or tag side has, 2 as IKEMEN GO's System starts (system.go 196). The pin runs single against
# single, which nothing in the world changes, and which reads no numSimul
var team_mode := [0, 0]
var num_simul := [2, 2]
var simul_lose_on_ko := true # config.ini's Simul.LoseOnKO, as the release has it: a simul side loses when a person's player on it does
# sys.aiLevel, by player number: how well the one played by the computer is to play, 0 to 8, which AILevel reads; 0, or not there, for a person.
# Whoever makes the player sets it. It makes nobody press a key
var ai_level := {}
# sys.randseed: the generator's state, which IKEMEN GO seeds from the clock or a replay's seed; whoever runs the world
# sets it (the trace runner, from the seed tick's G line)
var randseed := 0
const IMAX := 2147483647 # IKEMEN GO's IMax
# What was asked of the sounds since whoever runs the world last emptied the list, in order, each a SoundEvent. Playing them is the
# game's: the example arena's arena/sounds.gd does
var sound_events: Array = []
## The common actions (the fight screen's, IKEMEN GO's prefix f): a HitDef's sparkno with no S names one of these. The
## game gives its own, for it draws them; a hit whose number is not here makes no spark.
var common_anims: AnimSet = null

# Random (common.go 30-37): the next state of the generator (Park and Miller's, by Schrage's method), which is also
# the draw. Each product stays inside int32 for any state, as in Go; integer division truncates toward zero in both.
func random() -> int:
	var w := randseed / 127773
	randseed = Support.i32((randseed - w * 127773) * 16807 - w * 2836)
	if randseed <= 0:
		randseed = Support.i32(randseed + IMAX - (1 if randseed == 0 else 0))
	return randseed


# Rand (common.go 43-45): a draw from min to max, both in. A range whose size wraps to 0 divides by zero, which panics
# in Go: a branch not ported (no character reaches it with constant bounds).
func rand(lo: int, hi: int) -> int:
	var size := Support.i32(hi - lo + 1)
	if size == 0:
		Unported.reached("Rand(%d, %d): a range of 2^32 values" % [lo, hi])
		return lo
	return Support.i32(lo + random() / Support.i32(IMAX / size + 1))


# RandF (common.go 64-66): x plus the draw's part of y - x, every step a float32
func rand_f(x: float, y: float) -> float:
	var part := Support.f32(Support.f32(float(random())) * Support.f32(y - x))
	return Support.f32(x + Support.f32(part / Support.f32(float(IMAX))))


# RandI (common.go 51-63): Rand with its bounds in either order, and through 64 bits where their distance passes
# IMax (Go's uint32(x - y) > uint32(IMax): the distance wrapped negative)
func rand_i(x: int, y: int) -> int:
	if y < x:
		if Support.i32(x - y) < 0:
			return Support.i32(y + random() * (x - y) / IMAX)
		return rand(y, x)
	if Support.i32(y - x) < 0:
		return Support.i32(x + random() * (y - x) / IMAX)
	return rand(x, y)


## Emitted once, on the tick the world halts: where the runtime reached a branch it has not ported (core/unported.gd),
## with why and the world's tick it came on. The world runs no tick after it; a game may show the reason.
signal halted(reason: String, at_tick: int)
## Emitted once, when the match is over and its last round has ended. The world runs no tick after it.
signal match_ended()

var ticks := 0 # the ticks this world has begun, the one it halted on included
var frames := 0 # and the frames: more than the ticks once a KO's slow motion has run
var halt_reason := "" # why the world halted, and which entity was acting if one was; "" while it runs
var halt_tick := -1 # the tick it halted on: 0 when the stop came before its first tick


# The halt is vibugen's own (docs/vibugen-vs-ikemen.md): IKEMEN GO has every branch. Unported.reason is the process's,
# so a new world starts with none, and one world at a time halts by it.
# A new world's camera starts on the default stage (IKEMEN GO's newStage keys); whoever runs a round gives it its
# own (start_camera).
func _init() -> void:
	Unported.clear()
	camera.world = self
	start_camera(stage)


# The match's first round, for the players added: each player's id (newCharId from lastCharId, HelperMax - 1, system.go
# 2176 and 2204-2252), its palette (palette_for), its life (its start life clamped to its maximum, or with none its
# maximum) and its power (its start power clamped to its maximum, or 0; round 1, system.go 4320-4340, single mode and the pin's life ratio of 1), then the
# round's reset.
func start_match() -> void:
	last_id = maxi(0, helper_max - 1)
	choose_palettes()
	for side in 2: # the ids go to the left side's first, by player number (System.initPlayerID, system.go 2160-2199)
		for e in players:
			if e.player_no & 1 == side:
				_start_player(e)
	reset_round()


func _start_player(e: Entity) -> void:
	e.id = new_id()
	e.life_max = int(e.constants["data.life"])
	var asked: int = start_life[e.player_no] if e.player_no < start_life.size() else -1
	e.life = clampi(asked, 0, e.life_max) if asked != -1 else e.life_max
	var asked_power: int = start_power[e.player_no] if e.player_no < start_power.size() else -1
	e.power = clampi(asked_power, 0, e.power_max()) if asked_power != -1 else 0


# System.newCharId (system.go 2216-2252): the next id. IKEMEN GO passes over one in use, by a helper kept from the round
# before; here none is given twice, so none is in use
func new_id() -> int:
	last_id += 1
	return last_id


# Each player's palette, in player order (palette_for)
func choose_palettes() -> void:
	var assigned := {} # main.lua's t_assignedPals: by character, the palettes given so far, before the fallback
	for e in players:
		e.pal_no = palette_for(e, asked_palettes[e.player_no] if e.player_no < asked_palettes.size() else 0, assigned)


# The palette a player gets (main.lua 975-989, then Char.loadPalettes, char.go 4530-4551): the one asked for, or with
# none asked palette 1, or the next not taken by an earlier player of the same character; then, if the character does
# not have it, the first palette it has, else 1. main.lua takes the command line's players in pairs() order, which is
# not fixed, so with none asked two copies of one character get 1 and 2 either way round; vibugen goes in player order.
func palette_for(e, asked: int, assigned: Dictionary) -> int:
	var pal := asked
	var taken: Dictionary = assigned.get(e.char_data.name_low, {}) # main.lua keys by the .def; its name stands for it
	if pal <= 0:
		pal = 1
		if not taken.is_empty():
			for i in range(1, 13):
				if not taken.has(i):
					pal = i
					break
	taken[pal] = true
	assigned[e.char_data.name_low] = taken
	var exists: Array = e.char_data.palette_exists
	var idx := maxi(pal - 1, 0)
	if idx < exists.size() and exists[idx]:
		return pal
	for i in exists.size():
		if exists[i]:
			return i + 1
	return 1


# System.resetRound (system.go 2452-2560), for the match's first round and each after it: the frame clock and the
# round's values (the finish, the slow motion, the countdown at start.waittime + ctrl.time + 1, the timer full), the
# fight screen's calls reset (FightScreenRound.reset), the camera's Init, then each player made ready
# (Entity.prepare_round), its variables below intpersistindex and floatpersistindex cleared and its command buffers
# reset, and in state 5900 with its first animation (action 0, else the lowest it has), control 0. A player's minus is
# 3 here, as Char.init and the tick before leave it, so 5900 runs on the first tick. The palette's reset is the first
# round's alone; the stage's reset and its swap are not ported (nothing of the stage changes in a round yet).
func reset_round() -> void:
	start_clock(-1)
	slowtime = slow_time
	all_palfx.clear() # resetGblEffect (2256-2265)
	bg_palfx.clear()
	env_shake.clear()
	env_color.clear()
	super_time = 0
	super_time_buffer = 0
	pause_time = 0
	pause_time_buffer = 0
	finish_type = 0
	win_team = -1
	win_type = [0, 0]
	effective_loss = [false, false]
	winpose_time = over_wintime
	winwait_time = over_forcewintime
	win_skipped = false
	fade_out = false
	intro = start_waittime + ctrl_time + 1
	cur_round_time = max_round_time
	round_display_phase = 0
	round_display_timer = 0
	fight_display_phase = 0
	fight_display_timer = 0
	start_camera(stage)
	for e in players:
		for h: Entity in helpers[e.player_no]: # clearPlayerAssets (system.go 2347-2361) drops the targets first
			h.targets.clear()
		_destroy_helpers(e)
		_ready_player(e)
	for e in players:
		_enter(e)


func _ready_player(e: Entity) -> void:
	e.prepare_round()
	for of in [[e.vars, "data.intpersistindex", 0], [e.fvars, "data.floatpersistindex", 0.0]]:
		e.vrs_first = 0
		e.vrs_last = int(e.constants[of[1]]) - 1
		e.var_range_set(of[0], of[2])
	if e.commands != null:
		e.reset_commands()


func _enter(e: Entity) -> void:
	var first := 0 # the actions are in number order, so the lowest is the first
	var anims = e.char_data.anims
	if anims != null and anims.index_of(0) < 0 and not anims.numbers.is_empty():
		first = anims.numbers[0]
	StateRunner.change_state(e, 5900, first, 0, e.char_data) # selfState(5900, firstAnim, -1, 0)


# The frame clock as resetFrameTime leaves it (system.go 2646-2651) for tick -1, or as it stands once tick has run at
# speed 1, for a world set up in the middle of a round
func start_clock(tick_run: int) -> void:
	old_tick_count = tick_run
	tick_count = tick_run + 1
	tick_count_f = float(tick_count)
	last_tick = tick_count_f
	next_add_time = 1.0
	turbo = 1.0


# System.runNextRound (system.go 4349-4418) in single mode, before a tick: once the round is over, the next one (the
# round's number and the rounds each side has finished counted up, every life full, the reset), or, with the match over,
# its end. A round not over does nothing.
func run_next_round() -> void:
	if not round_over():
		return
	if match_over():
		post_match = true
		match_ended.emit()
		return
	round_no += 1
	for i in 2:
		rounds_existed[i] += 1
	for e in players:
		e.life = e.life_max
	reset_round()


# System.roundOver (system.go 1891-1893)
func round_over() -> bool:
	return intro < -(over_waittime + maxi(over_time, fadeout_time))


# System.roundState (system.go 1822-1837), from the countdown
func round_state() -> int:
	if intro > ctrl_time + 1 or post_match:
		return 0
	if intro > 0:
		return 1
	if intro == 0 or finish_type == 0:
		return 2
	if intro < -over_waittime:
		return 4
	return 3


# System.stepRoundState (system.go 3273-3492): the countdown, held at ctrl.time + 1 while the intro flag was asserted
# on the tick before; at ctrl.time each player fighting back at its start (posReset), at 0 each alive player's over
# flag cleared and each fighting one given control and, if elsewhere, state 0; then the round's timer; then, once the
# round has ended (roundEnded, or roundEndDecision on this tick), the round's end (round_over_step). AssertSpecial's
# nointroreset is refused by the build, so it is never set. The timer waits for the end of a pause.
func step_round_state() -> void:
	if not round_act():
		return
	if intro > ctrl_time:
		intro -= 1
		if assert_intro and intro <= ctrl_time:
			intro = ctrl_time + 1
	elif intro > 0:
		if intro == ctrl_time:
			for e in players:
				if e.actively_fighting():
					e.pos_reset()
		intro -= 1
		if intro == 0:
			for e in players:
				if e.alive():
					e.over_alive = false
					if e.actively_fighting():
						e.ctrl = true
						if e.state_no != 0:
							StateRunner.change_state(e, 0, -1, 1, e.char_data) # selfState(0, -1, -1, 1)
	if intro == 0 and not assert_timer_freeze and super_time <= 0 and pause_time <= 0:
		if max_round_time > 0 and cur_round_time > 0:
			cur_round_time -= 1
	if round_ended() or round_end_decision():
		round_over_step()
	elif intro < 0:
		intro = 0


# stepRoundState's part once the round has ended (system.go 3326-3492): the countdown steps below 0. At -over.hittime
# the winners' wins count (the consecutive wins, which nothing reads, are not kept). A button once the win poses have
# begun skips them: the countdown goes to the fade-out's start. There the round's fade-out begins (fade_out, for
# whoever draws; it lasts fadeout_time frames), and the next round or the match's end follows it (run_next_round). At
# rs4t - 1, while winwaittime lasts, a fighting player not ready (standing idle with control, already posed, or lying
# defeated: its over flags) holds the countdown at rs4t; once none does, control is taken from every player. Below rs4t winposetime counts down; at 0 a round with no winner counts a draw and the wait
# ends; from then each alive, fighting player not in a hit pause and not yet posed goes, once, to 180 (win), 170 (lose)
# or 175. winwaittime counts down on each of these ticks. GSF_roundnotover, asserted on the tick before, keeps the
# fade-out from beginning (system.go 3377: unless the win poses were skipped) and turns the
# countdown back one tick at the fade-out's start (3486), so the round holds there while a character asserts it. The
# fight screen's win icons, its win counts and the end of match dialogue are not ported: nothing in a round reads
# them.
func round_over_step() -> void:
	var rs4t := -over_waittime
	var fade_start := rs4t - 2 - maxi(over_time, fadeout_time) + fadeout_time # overTime() and the fade's duration
	intro -= 1
	if intro == -over_hittime and finish_type != 0:
		var winner := [effective_loss[1], effective_loss[0]]
		if not winner[0] or not winner[1] or max_draws_reached(0) or max_draws_reached(1):
			for i in 2:
				if winner[i]:
					wins[i] += 1
	if not win_skipped and winpose_time < 0 and any_button():
		intro = mini(intro, fade_start)
		win_skipped = true
	if intro == fade_start and not fade_out and (not assert_round_not_over or win_skipped):
		fade_out = true
	if winpose_time > 0:
		if winwait_time > 0 and intro == rs4t - 1:
			for e in players:
				if not e.actively_fighting() or e.over_alive or e.over_ko:
					continue
				if e.ctrl and e.move_type == "I" and e.state_type == "S":
					continue
				intro = rs4t # a player not ready holds round state 4 back
				break
		if intro == rs4t - 1:
			for e in players:
				e.ctrl = false
	if intro < rs4t:
		winpose_time -= 1
	if winpose_time == 0:
		if not (effective_loss[1] or effective_loss[0]): # no winner: a draw
			draws += 1
		winwait_time = 0
	if winpose_time <= 0:
		for e in players:
			if not e.over_alive and e.alive() and e.actively_fighting() and not e.hit_pause():
				e.over_alive = true
				var no := 180 if e.win() else 170 if e.lose() else 175
				StateRunner.change_state(e, no, -1, -1, e.char_data) # selfState(no, -1, -1, -1)
	if winwait_time > 0:
		winwait_time -= 1
	if not win_skipped and assert_round_not_over and intro == fade_start:
		intro += 1


# System.roundEnded (system.go 1796-1798)
func round_ended() -> bool:
	return intro < -over_hittime


# System.roundNoDamage (system.go 1801-1803): life does not change between -over.hittime and -over.waittime
func round_no_damage() -> bool:
	return intro < 0 and intro <= -over_hittime and intro >= -over_waittime


# System.maxDrawsReached (system.go 1904-1907)
func max_draws_reached(team: int) -> bool:
	return max_draws[team] >= 0 and draws >= max_draws[team]


# System.matchOver (system.go 1629-1633)
func match_over() -> bool:
	return wins[0] > 0 and wins[0] >= match_wins[0] or wins[1] > 0 and wins[1] >= match_wins[1]


# The players of a side (playerNo & 1) on a team, single mode: simul, tag and turns are refused by the build
func side_players(team: int) -> Array:
	return players.filter(func(e) -> bool: return e.player_no & 1 == team and e.team_side != 0)


# WinType.SetPerfect and SetClutch (fightscreen.go 54-64), for a side's win type: once, on one that is neither yet
func win_type_add(team: int, add: int) -> void:
	if win_type[team] < WT_PERFECT:
		win_type[team] += add


# System.roundEndDecision (system.go 3495-3626). KO: a side with no player alive has lost; the other side's win type
# (Char.lifeSet wrote it at life 0) is made perfect (every life of its side at its maximum) or clutch (each at most
# clutch.threshold percent of it). Time over: each side's life over its maximum compared, in float32, to a thousandth
# and as whether it is a full bar; the winner's win type made perfect or clutch. While the countdown is at -1 or above,
# so on the round end's first two ticks, a KO decides the finish and the winning side, both sides KO'd a double KO with
# none. Then each side's effective loss. Whether the round has ended. The win triggers (3614-3632), which only
# WinSpecial and WinHyper read, are not kept: both are refused by the scope check.
func round_end_decision() -> bool:
	if intro > 0:
		return false
	var ko := [true, true]
	for team in 2:
		for e in side_players(team):
			if e.alive():
				ko[team] = false
			elif team_mode[team] == 1 and simul_lose_on_ko and ai_level.get(e.player_no, 0.0) == 0.0:
				ko[team] = true
				break
		if ko[team]:
			if check_perfect(1 - team):
				win_type_add(1 - team, WT_PERFECT_ADD)
			elif check_clutch(1 - team):
				win_type_add(1 - team, WT_CLUTCH_ADD)
	if cur_round_time == 0:
		win_type = [WT_TIME, WT_TIME]
		var l := [0.0, 0.0]
		for team in 2:
			for e in side_players(team):
				l[team] = Support.f32(l[team] + Support.f32(Support.f32(float(e.life)) / Support.f32(float(e.life_max))))
		if round(Support.f32(l[0] * 1000.0)) != round(Support.f32(l[1] * 1000.0)) or (l[0] >= 1.0) != (l[1] >= 1.0):
			var winner := 1 if l[0] < l[1] else 0
			if check_perfect(winner):
				win_type_add(winner, WT_PERFECT_ADD)
			elif check_clutch(winner):
				win_type_add(winner, WT_CLUTCH_ADD)
			finish_type = FT_TO
			win_team = winner
		else:
			finish_type = FT_TODRAW
			win_team = -1
	if intro >= -1 and (ko[0] or ko[1]):
		finish_type = FT_DKO if ko[0] and ko[1] else FT_KO
		win_team = -1 if ko[0] and ko[1] else int(ko[0])
	if win_team < 0:
		effective_loss = [max_draws_reached(0), max_draws_reached(1)]
	else:
		effective_loss = [win_team != 0, win_team != 1]
	return ko[0] or ko[1] or cur_round_time == 0


# roundEndDecision's checkPerfect: every player of the side on a team at its life's maximum
func check_perfect(team: int) -> bool:
	for e in side_players(team):
		if e.life < e.life_max:
			return false
	return true


# roundEndDecision's checkClutch: every player of the side at most clutch.threshold percent of its life's maximum
func check_clutch(team: int) -> bool:
	var ratio := Support.f32(float(clutch_threshold) / 100.0)
	for e in side_players(team):
		if Support.f32(float(e.life)) > Support.f32(Support.f32(float(e.life_max)) * ratio):
			return false
	return true


# The replay's buttons this tick (ReplayFile.AnyButton, netplay.go 1073-1080): the players' keys stand for its
# controllers
func any_button() -> bool:
	for e in players:
		if e.input_held & ANY_BUTTON != 0:
			return true
	return false


# FightScreenRound.act (fightscreen.go 3436-3509) before the round ends, at the pin's normal speed (tickFrame and
# tickNextFrame are true), and its handleRoundIntro (3524-3674) as far as the countdown reads it: whether the countdown
# may step. Above ctrl.time it may; from ctrl.time down it waits for the fight call, which begins callfight.time
# ticks after the round call, itself round.time ticks after the countdown first reaches ctrl.time. The intro skip
# (the shutter), roundfreeze, skiprounddisplay, skipfightdisplay and dialogues stop the run where they would act.
func round_act() -> bool:
	if intro > ctrl_time:
		round_display_phase = 0
		fight_display_phase = 0
		round_display_timer = 0
		fight_display_timer = 0
		return true
	if fight_display_phase < 2:
		if round_display_phase < 2:
			if round_display_timer >= round_time:
				round_display_phase = 1
			round_display_timer += 1
		if fight_display_phase == 0:
			if round_display_phase > 0:
				if fight_display_timer >= callfight_time:
					fight_display_phase = 1
					fight_display_timer = 0
				else:
					fight_display_timer += 1
	return fight_display_phase > 0


# System.runIntroSkip (system.go 2698-2733), as far as it starts: a button held while the intro flag holds the
# countdown, before the round call, starts the shutter that skips the intros, which is not ported: the world halts
# there. AssertSpecial's roundnotskip is refused by the build. The players' keys stand for the replay's controllers.
func intro_skip() -> void:
	if not assert_intro or intro <= ctrl_time or round_display_phase >= 1:
		return
	for e in players:
		if e.input_held & ANY_BUTTON != 0:
			Unported.acting = e
			Unported.reached("the intro skip (runIntroSkip): a button pressed in the intro")
	Unported.acting = null


# The round's camera (system.go 2500-2501): the stage's camera keys, then Camera.Init, then the x limits from it.
func start_camera(s) -> void:
	stage = s
	camera.take_stage(s)
	camera.init_round()
	x_limits()


# System.screenleft and screenright (system.go 2784-2790)
func screen_left() -> float:
	return Support.f32(Support.f32(float(stage.screenleft)) * stage.localscl)


func screen_right() -> float:
	return Support.f32(Support.f32(float(stage.screenright)) * stage.localscl)


# The players' x limits from the camera (system.go 2814-2825, and 2906-2917 after the camera's Update)
func x_limits() -> void:
	var f := Support.f32
	var left: float = f.call(camera.screen_pos[0] + camera.offset[0])
	xmin = f.call(left + screen_left())
	xmax = f.call(f.call(left + f.call(game_width / camera.scale)) - screen_right())
	if xmin > xmax:
		xmin = f.call(f.call(xmin + xmax) / 2.0)
		xmax = xmin
	if Camera.gabs(f.call(camera.max_right - xmax)) < Support.f32(0.0001):
		xmax = camera.max_right
	if Camera.gabs(f.call(camera.min_left - xmin)) < Support.f32(0.0001):
		xmin = camera.min_left


# The camera's part of the tick after the turns and the collisions (system.go 2894-2917), from the x, y and scale the
# tick captured at its start: Camera.action, x lowered to a quarter when the zoom is off ("to prevent errors in Pos
# X"), Update, then the x limits from the new camera.
func run_camera(x: float, y: float, scl: float) -> void:
	var r := camera.action(x, y, scl)
	var nx: float = r[0]
	if not camera.zoom_enabled():
		nx = Support.f32(ceil(nx * 4.0 - 0.5) / 4.0)
	camera.update(r[2], nx, r[1])
	x_limits()


# A player of the world, before its match starts. Its character is its own from here on (CharData.player_no says why); every
# player's keys are matched against every other's commands. An even number is of side 1 and an odd one of side 2, in what asks for
# a number's parity (the win types, Win, HitAdd): one that does not fit its side is refused.
func add_player(e: Entity) -> void:
	if e.team_side != 0 and e.player_no & 1 != e.team_side - 1:
		Unported.reached("add_player: number %d is not one of side %d" % [e.player_no, e.team_side])
		return
	_last_no[e.player_no & 1] = maxi(_last_no[e.player_no & 1], e.player_no)
	e.world = self
	if e.char_data != null and e.char_data.player_no != e.player_no:
		var own: CharData = e.char_data.for_player(e.player_no)
		if e.state_owner == e.char_data:
			e.state_owner = own
		e.char_data = own
	for other in players:
		if other != null:
			e.add_others_commands(other)
			other.add_others_commands(e)
			for h in helpers[other.player_no]:
				if h.own_commands:
					h.add_others_commands(e)
	players.append(e)
	run_order.append(e)
	helpers[e.player_no] = []


## A new entity joins a match that runs, on side 1 or 2: it needs its character, and gets a number and an id nobody has had, and
## what a player has at a match's start (start_match, reset_round), in state 5900 with no control. The caller puts it where it is to
## be. Between two frames only. False, and nothing changed, when it is refused; so is one who has had an id, here or in another world: he
## would bring what a match has left in him. IKEMEN GO has no such thing (docs/vibugen-vs-ikemen.md).
func join(e: Entity, side: int) -> bool:
	if _in_frame:
		push_error("World.join inside a frame: call it between two")
		return false
	if side != 1 and side != 2:
		push_error("World.join: there is no side %d" % side)
		return false
	if e.id != 0:
		push_error("World.join: number %d has an id already: make a new entity" % e.player_no)
		return false
	e.team_side = side
	e.player_no = _last_no[side - 1] + 2
	var taken := {} # of the same character, by those who are here
	for p in players:
		if p.char_data.name_low == e.char_data.name_low:
			taken[p.pal_no] = true
	e.pal_no = palette_for(e, 0, {e.char_data.name_low: taken})
	add_player(e)
	_start_player(e)
	_ready_player(e)
	_enter(e)
	enemy_near_changed = true
	return true


## A player leaves a match that runs: nothing here knows it afterwards, and its helpers, explods and projectiles go with it, seen to the end
## or not. Between two frames only. False, and nothing changed, when it is refused. Char.destroy's steps (char.go 6772-6820), which IKEMEN
## GO takes for a helper alone: of its targets, those bound to it go to their own 5050; one that is in its states goes on in them.
func leave(e: Entity) -> bool:
	if _in_frame:
		push_error("World.leave inside a frame: call it between two")
		return false
	if not players.has(e):
		push_error("World.leave: number %d is not in this world" % e.player_no)
		return false
	_destroy_helpers(e)
	_let_go(e)
	players.erase(e)
	run_order.erase(e)
	helpers.erase(e.player_no)
	remove_projectiles(e)
	for o in run_order:
		o.targets.erase(e.id)
		o.others_commands.erase(e.player_no)
	enemy_near_changed = true
	e.world = null
	return true


# None of an entity's targets has it for one who hit him any more, and those bound to it go to their own 5050 (char.go 6782-6795)
func _let_go(e: Entity) -> void:
	for id in e.targets:
		var t := player_by_id(id)
		if t != null:
			if t.bind_to_id == e.id:
				StateRunner.change_state(t, 5050, -1, -1, t.char_data)
				t.gethit_bind_clear()
			t.ghv.drop_player_id(e.id)


# A helper made on this tick, which takes its turn in it (CharList.add)
func add_helper(h: Entity) -> void:
	helpers[h.player_no].append(h)
	run_order.append(h)


# Char.destroy (char.go 6772-6820), of a helper: nothing here knows it afterwards but its explods, which go on without it. Its own helpers
# stay, with no parent
func _destroy(h: Entity) -> void:
	h.destroyed = true
	exit_target(h)
	_let_go(h)
	run_order.erase(h)
	helpers[h.player_no].erase(h)


# A player's, at a round's start and when it leaves
func _destroy_helpers(e: Entity) -> void:
	for h: Entity in helpers[e.player_no].duplicate():
		_destroy(h)


# The next tick of the game: IKEMEN GO's frames (frame) up to the first of a new tick, that one included. At speed 1
# that is one frame, which is the whole tick. In the KO's slow motion it is the rest of the tick before and the new
# one's first frame: its states have run, and its hits come with its last frame, in the next call. That is where the
# oracle's trace is taken, too.
func tick() -> void:
	while halt_reason == "" and not post_match:
		if frame():
			return


# One frame of the fight's loop (system.go 4095-4124): the next round when one is due (run_next_round), System.action
# (2794), then the clock. A frame that begins a tick runs, in this order, the round's step, the players' x limits from
# the camera, and every entity's actions (CharList.action); every frame runs the per-frame update (charUpdate) and,
# after it, the camera from its place at the frame's start (run_camera) and every entity held to the new limits
# (CharList.xScreenBound), then the explods; a frame that ends a tick runs between those the collisions (globalCollision) and the
# entities' tick (globalTick), and at its end the speed of the frames to come (frame_speed). Whoever draws the slow
# motion calls this 60 times a second in place of tick. At its end each character's afterimages are worked out, for whoever draws.
# Whether it began a tick. A halted world runs none, and a frame that
# reaches a branch not ported ends at the next check: the rest of that entity's turn runs, the rest of the frame does
# not.
func frame() -> bool:
	_in_frame = true
	var begins := _run_frame()
	_in_frame = false
	return begins


func _run_frame() -> bool:
	if halt_reason != "" or post_match:
		return false
	frames += 1
	var begins := old_tick_count < tick_count # System.tickFrame (system.go 2597)
	if begins:
		run_next_round()
		if post_match:
			return false
	var ends := int(Support.f32(tick_count_f + next_add_time)) > tick_count # System.tickNextFrame (2603)
	if begins:
		ticks += 1
	if check_halt(): # a stop between ticks: in a draw, or in the code that set the world up
		return begins
	var x: float = camera.pos[0]
	var y: float = camera.pos[1]
	var scl := Support.f32(camera.scale / camera.base_scale())
	camera.reset_tracking()
	if begins:
		# only here: once the round has ended, act holds the countdown on any other frame (fightscreen.go 3477), and
		# before that every frame is a tick
		environment.step_round(self)
		if check_halt():
			return true
		x_limits()
		env_color.step()
		step_pauses()
		if action():
			return true
		all_palfx.step() # in a pause too, as the two after it (system.go 2869-2872)
		bg_palfx.step()
		env_shake.update()
	char_update(begins, ends)
	if check_halt():
		return begins
	if not projectiles.is_empty():
		update_projectiles(begins, ends)
	if ends:
		global_collision()
		if check_halt():
			return begins
		global_tick()
		if check_halt():
			return begins
	run_camera(x, y, scl)
	if ends:
		intro_skip()
		if check_halt():
			return begins
	for e in run_order: # CharList.xScreenBound (char.go 13402-13406)
		environment.bound(e)
	for e in players: # System.explodUpdate (system.go 2920-2921): after hit detection, which makes sparks and hits explods' owners
		if not e.disabled:
			e.update_explods(begins, ends)
	if ends:
		turbo = frame_speed()
	add_frame_time(turbo)
	var next_begins := old_tick_count < tick_count
	var next_ends := int(Support.f32(tick_count_f + next_add_time)) > tick_count
	for p in projectiles: # System.cueDraw (system.go 2765-2771, 4203, after addFrameTime): of the frame to come
		p.cue(next_begins, next_ends)
	for e in run_order: # and CharList.cueDraw
		e.cue_after_images(next_ends)
	check_halt()
	return begins


# The pauses' part of System.action (system.go 2836-2864): a tick less of the super pause's time, or, when none runs, of the
# pause's; then what was asked for on the tick before begins, in place of what ran; then the global AssertSpecial flags
# cleared (sys.specialFlag), but for two of them that last through a pause
func step_pauses() -> void:
	if super_time > 0:
		super_time -= 1
	elif pause_time > 0:
		pause_time -= 1
	if super_time_buffer < 0:
		super_time_buffer = ~super_time_buffer
		super_time = super_time_buffer
	if pause_time_buffer < 0:
		pause_time_buffer = ~pause_time_buffer
		pause_time = pause_time_buffer
	if super_time <= 0 and pause_time <= 0:
		assert_timer_freeze = false
		assert_no_ko_slow = false
	assert_intro = false
	assert_round_not_over = false
	assert_no_bar_display = false
	assert_no_bg = false
	assert_no_fg = false
	assert_no_music = false
	assert_no_ko_snd = false


# The explods in the order they are drawn, the first at the back: those under the characters, those among them (layer 0: whoever
# draws puts each character in by its own priority, in front of the explods of the same), then those in front (layer 1); in each, by
# priority, the lowest first (a hit's spark has the lowest there is, a SuperPause's 0); of one priority the newest first, and of
# one tick's the later player's; then, in front of those, the ontop ones, the other way round.
# System.explodCueDraw (system.go 3070-3119) adds the ontop ones first, the newest of them before the others, then the rest, the older
# ones first, and DrawList.draw (anim.go 1331-1391) puts what was added later behind, at one priority
func explod_draw_order() -> Array[Explod]:
	var out: Array[Explod] = []
	for e in players:
		if e.disabled:
			continue
		for x in e.explods:
			var at := out.size()
			while at > 0 and _drawn_before(out[at - 1], x):
				at -= 1
			out.insert(at, x)
	out.reverse()
	return out


# Whether a, made by an earlier player or before b by the same one, is drawn before b, which is so in front of it
static func _drawn_before(a: Explod, b: Explod) -> bool:
	var a_at := a.layer * 2 - int(a.under and a.layer == 0)
	var b_at := b.layer * 2 - int(b.under and b.layer == 0)
	if a_at != b_at:
		return a_at < b_at
	var a_priority := a.draw_priority()
	var b_priority := b.draw_priority()
	if a_priority != b_priority:
		return a_priority < b_priority
	if a.ontop != b.ontop: # the ontop ones are added first, so in front
		return b.ontop
	if a.ontop:
		return a.timestamp <= b.timestamp
	return a.timestamp > b.timestamp


# The speed of the frames to come (system.go 2925-2948), from the frame that ends a tick: 1, or in the KO's slow motion
# slow.speed, rising to 1 over the last slow.fadetime ticks of it, unless nokoslow is asserted. The slow motion lasts
# slow.time ticks from the round's end by KO (getSlowtime, 3193-3198)
func frame_speed() -> float:
	var speed := 1.0
	if slowtime > 0 and intro < 0 and cur_round_time != 0:
		if not assert_no_ko_slow:
			var slow := Support.f32(slow_speed)
			if slowtime < slow_fadetime:
				var ratio := Support.f32(float(slow_fadetime - slowtime) / float(slow_fadetime))
				slow = Support.f32(slow + Support.f32(Support.f32(1.0 - slow) * ratio))
			speed = slow
		slowtime -= 1
	return speed


# System.addFrameTime (system.go 2626-2644), t the speed of the frame after next
func add_frame_time(t: float) -> void:
	old_tick_count = tick_count
	if int(tick_count_f) > tick_count:
		tick_count += 1
		return
	tick_count_f = Support.f32(tick_count_f + next_add_time)
	if int(tick_count_f) > tick_count:
		tick_count += 1
		last_tick = tick_count_f
	next_add_time = t


# System.tickInterpolation (system.go 2609-2620), TickInterpolation on, its default: how far into its tick a frame is
func tick_interpolation(ends: bool) -> float:
	if ends:
		return 1.0
	return clampf(Support.f32(Support.f32(tick_count_f - last_tick) + next_add_time), 0.0, 1.0)


# Halts the world if the runtime has reached a branch it has not ported since the world began: records why and the
# tick, and emits halted, once. Whether the world is halted. The tick calls it; so may whoever sets a world up.
func check_halt() -> bool:
	if halt_reason != "":
		return true
	if Unported.reason == "":
		return false
	halt_reason = Unported.reason
	if Unported.acting_text != "":
		halt_reason += " (%s)" % Unported.acting_text
	halt_tick = ticks
	halted.emit(halt_reason, halt_tick)
	return true


# System.globalCollision (system.go 2677-2685): the projectiles that meet one another, then CharList.collisionDetection. An entity in
# move type A attacks even with no HitDef active: IKEMEN GO's hit detection then puts an enemy within its hitdef's guard
# distance in guard distance (inguarddist, char.go 13451-13486), which the hard-coded keys and the guard flag read.
func global_collision() -> void:
	# CharList.collisionDetection (char.go 14158-14214): sortedOrder, then the push for each player as the getter,
	# rebind_if_pushed, then player hit detection, each in sortedOrder, then the projectiles', in the run order
	trade_projectiles()
	var sorted := sorted_order()
	push_all(sorted)
	rebind_if_pushed()
	if check_halt():
		return
	for g in sorted:
		hit_detection_player(g)
		if check_halt():
			return
	if projectiles.is_empty():
		return
	for g in run_order:
		hit_detection_projectile(g)
		if check_halt():
			return


# System.projectileUpdate and projectilePrune (system.go 3012-3046)
func update_projectiles(begins: bool, ends: bool) -> void:
	for p in projectiles:
		p.update(self, begins, ends)
	projectiles = projectiles.filter(func(p: Projectile) -> bool: return not p.over)


# How many projectiles a player has, those that are over but not gone yet too
func projectiles_of(player_no: int) -> int:
	var n := 0
	for p in projectiles:
		n += int(p.player_no == player_no)
	return n


# A new one, after its player's others (Char.spawnProjectile, char.go 7586-7601)
func add_projectile(p: Projectile) -> void:
	var at := projectiles.size()
	while at > 0 and projectiles[at - 1].player_no > p.player_no:
		at -= 1
	projectiles.insert(at, p)


# A player's are taken away, at a round's start (clearPlayerAssets) or when it leaves
func remove_projectiles(e: Entity) -> void:
	projectiles = projectiles.filter(func(p: Projectile) -> bool: return p.owner != e)


# Projectile.tradeDetection (char.go 2742-2823) for each, against those after it: where two meet, each pays for it. The later one is
# asked whether it is still active, the earlier one, with its last hit gone, meets one more
func trade_projectiles() -> void:
	for i in projectiles.size():
		var p := projectiles[i]
		if not p.trades():
			continue
		for j in range(i + 1, projectiles.size()):
			var q := projectiles[j]
			if p.hits < 0:
				break
			if q.trades() and p.may_trade(q) and \
					clsn_overlap(p.clsn(2), p.box_scale(), p.box_pos(), p.facing, q.clsn(2), q.box_scale(), q.box_pos(), q.facing):
				p.cancel_hits(q)
				q.cancel_hits(p)


# CharList.hitDetectionProjectile (char.go 13659-13840), for one getter and every projectile with a hit left, but its own ones and those of
# one who is out: it puts the getter in guard distance, measured from its axis, in depth too; then, when it may juggle, is not held by an
# earlier hit nor waiting for its next, and passes hittableByChar, and its Clsn1 meets the getter's boxes of p2clsncheck (z off: the z
# overlap holds), the hit's result. Of one player's projectiles whose attack type is AP, only the first that meets the getter hits it. Its
# hits are counted as the tick ends (Projectile.tick), so it hits everybody it meets on this one. Before all that, a getter whose blow has P
# in its hitflag, and meets its Clsn2, takes it away whatever hits it has left, and is not hit by it on this tick; the blow has met
# something, which spends it only with hitonce (StateRunner.tick_contact). Not ported: IKEMEN GO's platforms
func hit_detection_projectile(getter: Entity) -> void:
	if getter.standby or getter.disabled:
		return
	var f := Support.f32
	var by := -1 # the player whose projectiles are being asked
	var ap_hit := false # ap_projhit
	for p in projectiles:
		if p.player_no != by:
			by = p.player_no
			ap_hit = false
		var c: Entity = p.owner
		var hd: HitDef = p.hitdef
		if p.hits <= 0 or c.disabled or p.player_no == getter.player_no and getter.helper_index == 0 and getter.team_side == hd.teamside:
			continue
		if hd.affectteam != 0 and (getter.team_side != hd.teamside) != (hd.affectteam > 0):
			continue
		var dist_x: float = f.call(f.call(getter.pos.x * getter.local_scale) - f.call(p.pos.x * p.local_scale)) * p.facing
		var dist_y: float = f.call(f.call(getter.pos.y * getter.local_scale) - f.call(p.pos.y * p.local_scale))
		var dist_z: float = f.call(f.call(getter.pos.z * getter.local_scale) - f.call(p.pos.z * p.local_scale))
		if hd.attr > 0 and dist_x < f.call(hd.guard_dist_x[0] * p.local_scale) and dist_x > f.call(-hd.guard_dist_x[1] * p.local_scale) and \
				(dist_y == 0 or dist_y > f.call(-hd.guard_dist_y[0] * p.local_scale) and dist_y < f.call(hd.guard_dist_y[1] * p.local_scale)) and \
				(dist_z == 0 or dist_z > f.call(-hd.guard_dist_z[0] * p.local_scale) and dist_z < f.call(hd.guard_dist_z[1] * p.local_scale)):
			getter.in_guard_dist = true
		if getter.atk_tmp != 0 and getter.hitdef.hitflag & HitDef.HF_P != 0 and \
				(getter.hitdef.affectteam == 0 or (hd.teamside != getter.team_side) == (getter.hitdef.affectteam > 0)) and \
				projectile_clsn_check(p, 2, getter, 1):
			var state := getter.hitdef.p1stateno
			Unported.acting = getter
			if state >= 0 and StateRunner.state_change_1(getter, state, char_data_of(getter.hitdef.state_pn)):
				getter.ctrl = false
			Unported.acting = null
			p.flag_cancel()
			getter.hitdef_contact = true
			continue
		var can_juggle: bool = c.no_juggle_check or not c.char_data.mugen_character() and getter.hit_tmp < 2 or \
				hd.air_juggle <= getter.ghv.get_juggle(c.id, int(c.char_data.constants["data.airjuggle"]))
		if not can_juggle or getter.changing_state and (getter.get_hit or getter.act_tmp > 0) or \
				ap_hit and hd.attr & HitDef.AT_AP != 0 or p.hit_pause > 0 and not p.contact or p.miss_left > 0 or hd.hitonce < 0 or \
				not getter.hittable_by_char(c, hd, "", true) or not projectile_clsn_check(p, 1, getter, hd.p2clsncheck):
			continue
		Unported.acting = c
		var hit_result := HitResult.check(c, getter, p)
		if Unported.reason != "":
			Unported.acting = null
			return
		if hit_result != 0:
			HitResult.after_projectile_hit(c, p, hit_result)
		ap_hit = ap_hit or hd.attr & HitDef.AT_AP != 0
		Unported.acting = null


# collisionDetection's sortedOrder (char.go 14159-14191): a player with a ReversalDef first, then one with a HitDef,
# then the rest, each group by id
func sorted_order() -> Array[Entity]:
	var pr := func(c: Entity) -> int:
		if c.hitdef.reversal_attr > 0:
			return 2
		if c.hitdef.attr > 0:
			return 1
		return 0
	var sorted := run_order.duplicate()
	sorted.sort_custom(func(x, y):
		var px: int = pr.call(x)
		var py: int = pr.call(y)
		if px != py:
			return px > py
		return x.id < y.id)
	return sorted


# The push for each player as the getter, in collisionDetection's sortedOrder (char.go 14193-14199)
func push_all(sorted: Array[Entity]) -> void:
	for g in sorted:
		Unported.acting = g
		push_detection(g)
		Unported.acting = null


# CharList.rebindIfPushed (char.go 14146-14155): one held goes where its holder was pushed, when it was not itself
func rebind_if_pushed() -> void:
	for e in run_order:
		if e.bind_time != 0 and e.bind_to_id >= 0:
			var holder := player_by_id(e.bind_to_id)
			if holder != null and holder.pushed and not e.pushed:
				e.bind_to_player(holder)


# CharList.hitDetectionPlayer (char.go 13432-13657) up to the hit's result: for one getter, every attacker in run
# order that is not it, not in standby, with an attack (atktmp) and whose HitDef's affectteam admits the getter. An
# attacker in move type A puts the getter in guard distance (z off: its distance counts as 0). A helper has juggle points of its own, for
# inheritjuggle is IKEMEN GO's own. Then, when the attack may juggle, has a hitonce not spent, has not hit the getter
# yet, passes the ReversalDef rule and hittableByChar, and its Clsn1 meets the getter's boxes of p2clsncheck (z off:
# the z overlap holds), the hit has its result (HitResult.check).
func hit_detection_player(getter: Entity) -> void:
	if getter.standby or getter.disabled:
		return
	getter.get_hit = false # unsetCSF(CSF_gethit)
	for c in run_order:
		if c.standby or c.disabled:
			continue
		if c.atk_tmp == 0 or c.id == getter.id:
			continue
		if c.hitdef.affectteam != 0 and (getter.team_side != c.hitdef.teamside) != (c.hitdef.affectteam > 0):
			continue
		Unported.acting = c
		if c.move_type == "A":
			var dist_x := Support.f32(c.dist_x(getter, c) * c.facing)
			var dist_y: float = c.dist_y(getter, c)
			var in_x: bool = dist_x < c.hitdef.guard_dist_x[0] and dist_x > -c.hitdef.guard_dist_x[1]
			var in_y: bool = dist_y == 0 or (dist_y > -c.hitdef.guard_dist_y[0] and dist_y < c.hitdef.guard_dist_y[1])
			if in_x and in_y:
				getter.in_guard_dist = true
		var can_juggle: bool = c.no_juggle_check or c.juggle <= getter.ghv.get_juggle(c.id, int(c.char_data.constants["data.airjuggle"])) or \
				(not c.char_data.mugen_character() and getter.hit_tmp < 2) or \
				(c.char_data.mugen_character() and not c.has_target(getter.id))
		if can_juggle and c.hitdef.hitonce >= 0 and not c.has_target_of_hitdef(getter.id) and \
				(c.hitdef.reversal_attr <= 0 or not getter.has_target_of_hitdef(c.id)) and \
				getter.hittable_by_char(c, c.hitdef, c.state_type, false):
			if clsn_check(c, getter, 1, c.hitdef.p2clsncheck):
				var hit_result := HitResult.check(c, getter)
				if Unported.reason != "":
					Unported.acting = null
					return
				if hit_result != 0:
					HitResult.after_hit(c, getter, hit_result)
		Unported.acting = null


# CharList.pushDetection (char.go 13846-14142), with z off (the stage's zmin equals its zmax: no z check, no z push),
# no ClsnOverride (a size box is always found), one that is held read from where its holder has it (distX), and AssertSpecial's
# sizepushonly not ported (never set): every other player that pushes, of the other side by default, whose size box
# overlaps the getter's on y and x and whose Clsn2 boxes overlap the getter's, is pushed apart from it along x by the
# overlap, shared by the push priority, weight and factor; each then clamped by xScreenBound and its interpolation reset.
func push_detection(getter: Entity) -> void:
	var f := Support.f32
	if not getter.player_push or getter.standby or getter.disabled:
		return
	for c in run_order:
		if not c.player_push or c.standby or c.disabled:
			continue
		if c.team_side == getter.team_side:
			if c.push_affect_team > 0 and getter.push_affect_team > 0:
				continue
		elif c.push_affect_team < 0 or getter.push_affect_team < 0:
			continue
		var cbox: Array = c.size_to_box()
		var gbox: Array = getter.size_to_box()
		var cytop: float = f.call(f.call(c.pos.y + cbox[1]) * c.local_scale)
		var cybot: float = f.call(f.call(c.pos.y + cbox[3]) * c.local_scale)
		var gytop: float = f.call(f.call(getter.pos.y + gbox[1]) * getter.local_scale)
		var gybot: float = f.call(f.call(getter.pos.y + gbox[3]) * getter.local_scale)
		if f.call(Camera.gmin(cybot, gybot) - Camera.gmax(cytop, gytop)) < 0:
			continue
		var cposx: float = f.call(c.pos.x * c.local_scale)
		var cxleft: float = f.call(cbox[0] * c.local_scale)
		var cxright: float = f.call(cbox[2] * c.local_scale)
		if c.facing < 0:
			var t := cxleft
			cxleft = -cxright
			cxright = -t
		cxleft = f.call(cxleft + cposx)
		cxright = f.call(cxright + cposx)
		var gposx: float = f.call(getter.pos.x * getter.local_scale)
		var gxleft: float = f.call(gbox[0] * getter.local_scale)
		var gxright: float = f.call(gbox[2] * getter.local_scale)
		if getter.facing < 0:
			var t := gxleft
			gxleft = -gxright
			gxright = -t
		gxleft = f.call(gxleft + gposx)
		gxright = f.call(gxright + gposx)
		var overlap_x: float = f.call(Camera.gmin(gxright, cxright) - Camera.gmax(gxleft, cxleft))
		if overlap_x == 0 and (cxleft == cxright or gxleft == gxright): # the zero width case
			var c_half: float = f.call(f.call(cxright - cxleft) * 0.5)
			var g_half: float = f.call(f.call(gxright - gxleft) * 0.5)
			var c_center: float = f.call(f.call(cxright + cxleft) * 0.5)
			var g_center: float = f.call(f.call(gxright + gxleft) * 0.5)
			overlap_x = f.call(f.call(c_half + g_half) - Camera.gabs(f.call(c_center - g_center)))
		if overlap_x < 0:
			continue
		if overlap_x == 0: # and the z overlap, 0 with z off
			continue
		if not clsn_check(getter, c, 2, 2):
			continue
		c.pushed = true
		getter.pushed = true
		var c_factor := 0.0
		var g_factor := 0.0
		var cp: float = c.char_data.constants["size.pushfactor"]
		var gp: float = getter.char_data.constants["size.pushfactor"]
		if c.push_priority > getter.push_priority:
			g_factor = gp
		elif c.push_priority < getter.push_priority:
			c_factor = cp
		else:
			var average: float = f.call(f.call(cp + gp) / 2.0)
			var cw: int = c.char_data.constants["size.weight"]
			var gw: int = getter.char_data.constants["size.weight"]
			var total: float = f.call(float(Support.i32(cw + gw)))
			c_factor = f.call(f.call(average * float(gw)) / total)
			g_factor = f.call(f.call(average * float(cw)) / total)
		var tmp: float = getter.dist_x(c, getter)
		if tmp == 0:
			if c.push_priority > getter.push_priority:
				tmp = 1.0 if c.pos.x >= 0 else -1.0
			elif c.push_priority < getter.push_priority:
				tmp = -1.0 if getter.pos.x >= 0 else 1.0
			elif c.move_type == "H" and getter.move_type != "H":
				tmp = -c.facing
			elif c.move_type != "H" and getter.move_type == "H":
				tmp = getter.facing
			elif c.move_type == "A" and getter.move_type != "A":
				tmp = getter.facing
			elif c.move_type != "A" and getter.move_type == "A":
				tmp = -c.facing
			elif f.call(c.pos.y * c.local_scale) < f.call(getter.pos.y * getter.local_scale):
				tmp = getter.facing
			else:
				tmp = -c.facing
		var g_step: float = f.call(f.call(overlap_x * g_factor) / getter.local_scale)
		var c_step: float = f.call(f.call(overlap_x * c_factor) / c.local_scale)
		if tmp > 0:
			if c.push_priority >= getter.push_priority:
				getter.pos.x = f.call(getter.pos.x - g_step)
			if c.push_priority <= getter.push_priority:
				c.pos.x = f.call(c.pos.x + c_step)
		else:
			if c.push_priority >= getter.push_priority:
				getter.pos.x = f.call(getter.pos.x + g_step)
			if c.push_priority <= getter.push_priority:
				c.pos.x = f.call(c.pos.x - c_step)
		environment.bound(c)
		environment.bound(getter)
		c.set_pos_x(c.pos.x, true)
		getter.set_pos_x(getter.pos.x, true)


# Char.clsnCheck and clsnCheckSingle (char.go 10417-10511) for a's boxes of group a_box (1 attack, 2 hurt) against b's of
# group b_box, neither a ClsnProxy (not ported), with HitDef's p2clsnrequire at its default (IKEMEN GO's parameter,
# outside the scope), and no Clsn angle (IKEMEN GO's own: AngleDraw turns only the picture). A projectile's boxes: projectile_clsn_check.
func clsn_check(a: Entity, b: Entity, a_box: int, b_box: int) -> bool:
	if a.anim == null or b.anim == null:
		return false
	if a.standby or b.standby or a.disabled or b.disabled:
		return false
	var c1: Array = a.clsn(a_box)
	var c2: Array = b.clsn(b_box)
	if c1.is_empty() or c2.is_empty():
		return false
	return clsn_overlap(c1, a.clsn_scale(), _box_pos(a), a.facing, c2, b.clsn_scale(), _box_pos(b), b.facing)


# Char.projClsnCheck and projClsnCheckSingle (char.go 10293-10380), with what clsn_check leaves out: a projectile's boxes of group p_box
# against a character's of group c_box
func projectile_clsn_check(p: Projectile, p_box: int, c: Entity, c_box: int) -> bool:
	if c.anim == null or c.standby or c.disabled:
		return false
	var boxes := p.clsn(p_box)
	if boxes.is_empty():
		return false
	return clsn_overlap(boxes, p.box_scale(), p.box_pos(), p.facing, c.clsn(c_box), c.clsn_scale(), _box_pos(c), c.facing)


func _box_pos(a: Entity) -> Array:
	var f := Support.f32
	return [f.call(f.call(a.pos.x * a.local_scale) + f.call(a.offset_x() * a.local_scale)),
		f.call(f.call(a.pos.y * a.local_scale) + f.call(a.offset_y() * a.local_scale))]


# System.clsnOverlap (system.go 2092-2152) with both angles 0
static func clsn_overlap(clsn1: Array, scl1: Array, pos1: Array, facing1: float, clsn2: Array, scl2: Array,
		pos2: Array, facing2: float) -> bool:
	var f := Support.f32
	var s1 := [scl1[0], scl1[1]]
	var s2 := [scl2[0], scl2[1]]
	if s1[0] < 0:
		facing1 = -facing1
		s1[0] = -s1[0]
	if s2[0] < 0:
		facing2 = -facing2
		s2[0] = -s2[0]
	for b1 in clsn1:
		var l1: float = b1[0]
		var r1: float = b1[2]
		if facing1 < 0:
			var t := l1
			l1 = -r1
			r1 = -t
		var left1: float = f.call(l1 * s1[0])
		var right1: float = f.call(r1 * s1[0])
		var top1: float = f.call(b1[1] * s1[1])
		var bottom1: float = f.call(b1[3] * s1[1])
		for b2 in clsn2:
			var l2: float = b2[0]
			var r2: float = b2[2]
			if facing2 < 0:
				var t := l2
				l2 = -r2
				r2 = -t
			var left2: float = f.call(l2 * s2[0])
			var right2: float = f.call(r2 * s2[0])
			var top2: float = f.call(b2[1] * s2[1])
			var bottom2: float = f.call(b2[3] * s2[1])
			if f.call(left1 + pos1[0]) <= f.call(right2 + pos2[0]) and \
					f.call(left2 + pos2[0]) <= f.call(right1 + pos1[0]) and \
					f.call(top1 + pos1[1]) <= f.call(bottom2 + pos2[1]) and \
					f.call(top2 + pos2[1]) <= f.call(bottom1 + pos1[1]):
				return true
	return false


# CharList.action (char.go 13376-13392). Whether the world halted in it.
func action() -> bool:
	update_run_order()
	command_update()
	if check_halt():
		return true
	for e in run_order:
		Unported.acting = e
		StateRunner.action_prepare(e)
	Unported.acting = null
	if check_halt():
		return true
	var i := 0
	while i < run_order.size(): # by index: an entity added during the turns takes its turn too
		Unported.acting = run_order[i]
		StateRunner.action_run(run_order[i])
		Unported.acting = null
		if check_halt():
			return true
		i += 1
	for e in run_order:
		Unported.acting = e
		action_finish(e)
	Unported.acting = null
	return check_halt()


# Char.actionFinish (char.go 12180-12256): the frame flags, the guard distance (hit detection sets it again) and the
# fall flag as it is before hit detection; then, outside a hit pause, the KO of a living entity at life 0: the KO's
# sound (11, 0) and its echo's timer unless nokosnd is asserted, the KO flag, control off, and a player not in move
# type H and not changing state sent to 5030, falling, with state time 1 (so 5030's HitVelSet does not run). Then the
# over flags: cleared while alive with life and the round not ended; an entity in 5150 is out of the round, KO'd or
# not, which makes every enemy list stale (setSCF, char.go 4811-4817; unsetSCF of both flags at once does not).
# AssertSpecial's globalnoko, noko and noguardko are refused by the build.
func action_finish(e: Entity) -> void:
	if e.minus < 1 or e.destroyed:
		return
	if not e.pause_bool:
		if e.own_palette: # one that several share is stepped once
			e.palfx.step()
		e.ghv.frame = false
		e.mhv_frame = false
	e.in_guard_dist = false
	e.prev_fall_flag = e.ghv.fallflag
	if not e.hit_pause() and not e.pause_bool and e.alive() and e.life <= 0:
		if not assert_no_ko_snd:
			e.play_ko_sound(100)
			if int(e.constants["data.ko.echo"]) != 0:
				e.ko_echo_timer = 1
		e.ko = true
		e.ctrl = false
		if not e.changing_state and e.helper_index == 0 and e.move_type != "H":
			e.ghv.fallflag = true
			StateRunner.change_state(e, 5030, -1, 0, e.char_data) # selfState(5030, -1, -1, 0)
			e.state_time = 1
	if e.alive() and e.life > 0 and not round_ended():
		e.over_alive = false
		e.over_ko = false
	if e.state_no == 5150 and not e.over_ko:
		e.over_ko = true
		if e.player_type:
			enemy_near_changed = true


# CharList.commandUpdate (char.go 13236-13319): the keys each player holds this tick, read by its commands and by those of its helpers that
# have some of their own. Not ported: the AI (its input and its cheat).
func command_update() -> void:
	for e in players:
		if e.disabled:
			continue
		_update_commands(e, e.input_held)
		for h: Entity in helpers[e.player_no]:
			_update_commands(h, e.input_held)
	Unported.acting = null


# One's. After the round's end (inputWait) its buffers are reset and its commands not stepped
func _update_commands(e: Entity, held: int) -> void:
	Unported.acting = e
	# whether a pause will hold it (char.go 13255-13260)
	var act: bool = e.super_move_time != 0 if super_time > 0 else pause_time <= 0 or e.pause_move_time != 0
	# the automatic turn: in state 52 only on its animation's last tick, for a MUGEN character
	if act and e.helper_index == 0 and (e.ctrl or round_state() > 2) and (e.state_no in [0, 11, 20] or e.state_no == 52 and
			(e.anim_time() == 0 or not e.st_wgi().mugen_character())):
		environment.turn(e)
	e.update_fb_flip()
	if e.commands == null or not e.own_commands:
		return
	e.commands.input_update(held, e.fb_flip)
	if e.input_wait(): # after the round's end: the buffers reset, the commands not stepped
		e.reset_commands()
		return
	# buffering through a hitpause (char.go 13286-13312): the buffer times held, and a command completed in it read
	# one tick longer, two for a character older than MUGEN 1.0 (stWgi here is the player's own: minus is not 0)
	var hpbuf: bool = e.hit_pause() and e.char_data.table.get("input.pauseonhitpause", 0.0) != 0
	var winbuf: bool = hpbuf and e.char_data.before_mugen_1()
	# buffering through the end of a pause (13298-13308): a command found while held in its last endcmdbuftime ticks
	var pausebuf := false
	if super_time > 0:
		pausebuf = not act and super_time <= super_end_cmd_buf_time
	elif pause_time > 0:
		pausebuf = not act and pause_time <= pause_end_cmd_buf_time
	e.step_commands(hpbuf or pausebuf, int(hpbuf or pausebuf) + int(winbuf))


# CharList.update (char.go 13409-13429) and the part of Char.update (char.go 12314-12474) the next tick reads, every
# frame: on the frame that begins a tick, the helpers that have ended go, the last in the run order first, and update_tick; then the interpolated position and the KO sound's echo, counted in
# frames; on the frame that ends the tick (tickNextFrame) the old position takes the new one and the entity may act
# again (minus 3); then Char.track.
func char_update(begins: bool, ends: bool) -> void:
	if begins:
		for i in range(run_order.size() - 1, -1, -1):
			if run_order[i].destroyed:
				_destroy(run_order[i])
	for e in run_order:
		if e.disabled:
			continue
		if begins:
			update_tick(e)
		e.interpolate(tick_interpolation(ends))
		if e.ko_echo_timer > 0: # the KO sound's echo (char.go 12445-12460): twice, 60 frames apart, quieter
			if not e.ko or assert_no_ko_snd:
				e.ko_echo_timer = 0
			else:
				if e.ko_echo_timer == 60 or e.ko_echo_timer == 120:
					e.play_ko_sound(100 * (240 - (e.ko_echo_timer + 60)) / 240)
				e.ko_echo_timer += 1
		if ends:
			e.old_pos = e.pos
			e.pushed = false
			e.minus = 3
		e.track()


# Char.update's part of the frame that begins a tick (char.go 12318-12429): the place of one that BindToParent or BindToRoot holds (a
# target's comes at the end of its holder's turn); the final defence; the guard flag of an
# entity acting in a guard state, back held or not and whatever its no-guard flags (12332-12334); a getter acting again
# in move type H moved by its hit's offsets (minDist's and maxDist's snap); hittmp and the fall mechanics; leaving move
# type H takes it off its attackers' targets (exitTarget)
func update_tick(e: Entity) -> void:
	if e.bind_to_id >= 0 and not e.pause_bool and not e.is_target_bound():
		e.update_binding()
	if e.act_tmp > 0 and e.in_guard_state():
		e.guard_flag = true
	# the hit's offsets (char.go 12338-12350): a getter acting again in move type H moves by them, each once, before the interpolation
	if e.act_tmp > 0 and e.move_type == "H":
		if e.ghv.xoff != 0.0:
			e.set_pos_x(Support.f32(e.pos.x + e.ghv.xoff))
			e.ghv.xoff = 0.0
		if e.ghv.yoff != 0.0:
			e.set_pos_y(Support.f32(e.pos.y + e.ghv.yoff))
			e.ghv.yoff = 0.0
		if e.ghv.zoff != 0.0:
			e.set_pos_z(Support.f32(e.pos.z + e.ghv.zoff))
			e.ghv.zoff = 0.0
	# an entity in move type H (char.go 12365-12399): hittmp from the fall flag (2 while falling); on the first tick
	# of states 5070 and 5100, the fall defence multiplier ((fall.defence_up + 100) / 100, gi().data.fall.defence_mul)
	# and the fall count, and from the second fall into 5100 the down recovery time halved and, at 10 or less, a
	# NotHitBy of everything for 180 ticks in slot 0 (AssertSpecial's nofalldefenceup and nofallcount are refused).
	# The first attack flag (sys.firstAttack, char.go 12367-12371, read only by the FirstAttack trigger, IKEMEN GO's
	# own and refused by the scope check) is not kept. With no pause running it loses its move times (12373-12376)
	if e.move_type == "H":
		if super_time <= 0 and pause_time <= 0:
			e.super_move_time = 0
			e.pause_move_time = 0
		e.hit_tmp = int(e.ghv.fallflag) + 1
		if e.act_tmp > 0 and (e.state_no == 5070 or e.state_no == 5100) and e.state_time == 1:
			var up: float = float(e.char_data.constants["data.fall.defence_up"])
			e.fall_defense_mul = Support.f32(e.fall_defense_mul * Support.f32(Support.f32(up + 100.0) / 100.0))
			e.ghv.fallcount += 1
			if e.ghv.fallcount > 1 and e.state_no == 5100:
				if e.ghv.down_recovertime > 0:
					e.ghv.down_recovertime = int(floor(e.ghv.down_recovertime / 2.0))
				if e.ghv.down_recovertime <= 10:
					e.hitby[0][0] = ~(HitDef.ST_S | HitDef.ST_C | HitDef.ST_A) # ^int32(ST_SCA)
					e.hitby[0][1] = 180
	if e.move_type != "H" or e.state_no == 5150: # char.go 12404-12406
		exit_target(e)
	e.atk_tmp = int(e.move_type != "I" or e.hitdef.reversal_attr > 0) # char.go 12411
	e.hover_idx = -1 # 12412
	# SuperPause's p2defmul, for one already in move type H (12414-12422)
	if e.super_defense_mul_buffer != 1.0:
		if e.move_type == "H":
			e.super_defense_mul = Support.f32(e.super_defense_mul * e.super_defense_mul_buffer)
		e.super_defense_mul_buffer = 1.0
	# finalDefense (char.go 12424-12428): data.defence times DefenceMulSet's multiplier (not yet in force while its
	# onhit holds it back outside move type H), the SuperPause and fall multipliers, over 100, in float32
	var custom: float = e.custom_defense if not e.defense_mul_delay or e.move_type == "H" else 1.0
	var d: float = Support.f32(Support.f32(Support.f32(Support.f32(float(e.char_data.constants["data.defence"])) *
			custom) * e.super_defense_mul) * e.fall_defense_mul)
	e.final_defense = Support.f32(d / 100.0)


# Char.exitTarget (char.go 10123-10139): the entity leaves the target lists of the attackers that hit it. hittmp is
# below 0 for one a ReversalDef has reversed, which leaves none. One held by any of them is let go.
func exit_target(c: Entity) -> void:
	if c.hit_tmp < 0:
		return
	for hb in c.ghv.targeted_by:
		var e := player_by_id(hb[0])
		if e != null:
			if e.hitdef.reversal_attr == 0 or e.hitdef.reversal_attr == HitDef.IERR:
				var i := e.targets.find(c.id)
				if i >= 0:
					e.targets.remove_at(i)
			else:
				c.ghv.hitid = c.ghv.hitid >> 31
	c.gethit_bind_clear()
	c.ghv.targeted_by.clear()


# System.globalTick (system.go 3180-3191): CharList.tick (char.go 14216-14220), each entity's tick in the run order, then the
# projectiles'; then the match time counts. The stage's tick is not ported yet
func global_tick() -> void:
	for e in run_order:
		Unported.acting = e
		StateRunner.tick(e)
	Unported.acting = null
	for p in projectiles:
		p.tick()
	match_time += 1


# CharList.enemyNear (char.go 14247-14340): the n-th nearest enemy of c, or null. With p2list, the list P2 and its
# triggers read, where an enemy behind counts 30 farther; without, enemynear's. Each entity's list is kept until a
# player moves (enemy_near_changed). z is off (the stage's zmin equals its zmax), so its distance is not ported.
func enemy_near(c: Entity, n: int, p2list: bool) -> Entity:
	if n < 0:
		return null
	if enemy_near_changed:
		for e in run_order:
			e.enemy_near_clear()
		enemy_near_changed = false
	var cache: Array[int] = c.p2_enemy_list if p2list else c.enemy_near_list
	if n < cache.size():
		return player_by_id(cache[n])
	var pairs := []
	for e in environment.enemies(c, candidates(c, p2list), p2list):
		var dist_x := Support.f32(c.dist_x(e, c) * c.facing)
		var dist := dist_x
		if p2list and dist_x < 0:
			dist = Support.f32(dist - 30.0)
		pairs.append([e.id, dist])
	pairs.sort_custom(func(a: Array, b: Array) -> bool:
		if absf(a[1]) != absf(b[1]):
			return absf(a[1]) < absf(b[1])
		return a[0] < b[0])
	cache.clear()
	for p in pairs:
		cache.append(p[0])
	if n >= cache.size():
		return null
	return player_by_id(cache[n])


# The one candidates function (the damage contract's question): the entities c may take as an enemy, from
# CharList.enemyNear's loop (char.go 14281-14293): player-type entities that are c's enemies, for P2 those not in
# standby nor out of the round (SCF_over_ko: lying defeated in 5150), for enemynear the players
func candidates(c: Entity, p2list: bool) -> Array[Entity]:
	var out: Array[Entity] = []
	for e in run_order:
		if e.player_type and Redirect.is_enemy_of(c, e):
			if p2list and not e.standby and not e.over_ko or not p2list and e.helper_index == 0:
				out.append(e)
	return out


# System.playerID (system.go 1646-1664): the player or helper with that id, or null; null too for a disabled one and for a helper that
# has ended
func player_by_id(id: int) -> Entity:
	var e := entity_by_id(id)
	return null if e == null or e.disabled or e.destroyed else e


# CharList.get (char.go 13213-13218): the same, whatever state it is in
func entity_by_id(id: int) -> Entity:
	if id < 0:
		return null
	for e in run_order:
		if e.id == id:
			return e
	return null


# The player of a number (sys.chars[pn][0]), or null
func player_numbered(pn: int) -> Entity:
	for e in players:
		if e != null and e.player_no == pn:
			return e
	return null


# The character of a player, whose states another's may run (sys.cgi[pn]): of one who has left too, while somebody is in them
func char_data_of(pn: int) -> CharData:
	var player := player_numbered(pn)
	if player != null:
		return player.char_data
	for e in players:
		if e.state_owner_player_no() == pn:
			return e.state_owner
	return null


# CharList.updateRunOrder (char.go 13322-13374)
func update_run_order() -> void:
	run_order.sort_custom(func(a: Entity, b: Entity) -> bool:
		var pa := _run_priority(a)
		var pb := _run_priority(b)
		if pa != pb:
			return pa > pb
		return a.id < b.id)
	for e in run_order:
		e.run_first = false
		e.run_last = false


static func _run_priority(e: Entity) -> int:
	if e.run_first and not e.run_last:
		return 100
	if e.run_last and not e.run_first:
		return -100
	if e.move_type == "A":
		return 5
	if e.helper_index == 0:
		return 4 if e.move_type == "I" else 3
	return 2 if e.move_type == "I" else 1
