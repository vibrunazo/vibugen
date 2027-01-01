//go:build go1.22

package godot

import (
	"fmt"
	"strings"

	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

// trig is a trigger the runtime has ported: its tag, an int's range, and the GDScript that reads it from an entity.
// Its tag is scope-table.md's Result for the trigger (TestTriggerTypes).
type trig struct {
	k      kind
	lo, hi int64
	read   func(ent string) string
	wide   bool // a difference of two 32-bit floats: rounded where it is stored (val.wide)
	scaled bool // a distance or a velocity: multiplied by the entity's local scale over oc's (IKEMEN GO's c.localscl / oc.localscl)
	// a constant IKEMEN GO multiplies by (320 / the character's localcoord) / oc's local scale: the entity's constants
	// hold it so for its own scale (CharData.constants_at), and under a redirect it is the character's own value times that
	constant string
}

// trigs are the triggers of step 3, keyed by the IR's Name, then " " and its Arg when it has one. Any other trigger
// has no form yet, and the build stops on it.
var trigs = map[string]trig{
	"Life":       {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".life" }},
	"LifeMax":    {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".life_max" }}, // 2274-2275
	"TeamSide":   {k: kInt, lo: 0, hi: 2, read: func(e string) string { return e + ".team_side" }},
	"StateNo":    {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".state_no" }},
	"RoundState": {k: kInt, lo: minI32, hi: maxI32, read: func(string) string { return "e.world.round_state()" }},
	// OC_palno (bytecode.go 2303-2304): gi().palno, the player's palette
	"PalNo": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".pal_no" }},
	// OC_ex_roundno (bytecode.go 3027-3028): sys.roundNo
	"RoundNo": {k: kInt, lo: minI32, hi: maxI32, read: func(string) string { return "e.world.round_no" }},
	// OC_ex_roundsexisted (bytecode.go 3029-3030): Char.roundsExisted
	"RoundsExisted": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".rounds_existed()" }},
	"Vel x":         {k: kFloat, read: func(e string) string { return e + ".vel.x" }, scaled: true},
	// OC_ex_win to OC_ex_matchno (bytecode.go 3001-3026): the round's end, against the entity's side (Char.win, lose,
	// winKO, loseKO, winTime, loseTime, winPerfect, drawgame), sys.matchOver and sys.matchNo
	"Win":        {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".win()" }},
	"Lose":       {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".lose()" }},
	"WinKO":      {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".win_ko()" }},
	"LoseKO":     {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".lose_ko()" }},
	"WinTime":    {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".win_time()" }},
	"LoseTime":   {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".lose_time()" }},
	"WinPerfect": {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".win_perfect()" }},
	"DrawGame":   {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".drawgame()" }},
	"MatchOver":  {k: kBool, lo: 0, hi: 1, read: func(string) string { return "e.world.match_over()" }},
	"MatchNo":    {k: kInt, lo: minI32, hi: maxI32, read: func(string) string { return "e.world.match_no" }},
	"Const data.life": {k: kInt, lo: minI32, hi: maxI32,
		read: func(e string) string { return e + `.constants["data.life"]` }},
	// OC_const_data_power and OC_const_data_liedown_time (bytecode.go 2447-2448, 2461-2462), and OC_powermax (2313-2314): the maximum of power
	// is the character's own data.power, or its side's (Entity.power_max)
	"Const data.power": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + `.constants["data.power"]` }},
	"Const data.liedown.time": {k: kInt, lo: minI32, hi: maxI32,
		read: func(e string) string { return e + `.constants["data.liedown.time"]` }},
	"PowerMax": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + `.power_max()` }},
	// OC_ailevel (bytecode.go 2160-2165) and OC_numenemy (2287-2288)
	"AILevel":  {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".ai_level()" }},
	"NumEnemy": {k: kInt, lo: 0, hi: maxI32, read: func(e string) string { return e + ".num_enemy()" }},
	"Const data.fall.defence_mul": {k: kFloat,
		read: func(e string) string { return e + `.constants["data.fall.defence_mul"]` }},
	// OC_time (bytecode.go 2359-2360): the time in the current state, ss.time
	"Time": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".state_time" }},
	// OC_anim (bytecode.go 2168-2169): the action in use, animNo
	"Anim": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".anim_no" }},
	// OC_animtime (bytecode.go 2176-2177): Char.animTime, the animation's time minus its total
	"AnimTime": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".anim_time()" }},
	// OC_pos_y (bytecode.go 2309-2310): y above the ground level and the platform, 0 here: there is no platform, and
	// the stage's ground level is 0
	"Pos y": {k: kFloat, read: func(e string) string { return e + ".pos.y - " + e + ".ground_y" }, wide: true, scaled: true},
	// OC_pos_x (bytecode.go 2307-2308): x relative to the camera, in oc's units; trigger() writes it with oc
	// (Entity.pos_x_of), so read is not used
	"Pos x": {k: kFloat, read: nil},
	// OC_gamewidth (bytecode.go 2234-2241): Entity.game_width, the state owner's screen width over the camera's scale,
	// or the screen width alone (default.legacygamedistancespec)
	"GameWidth": {k: kFloat, read: func(e string) string { return e + ".game_width()" }},
	// OC_vel_y (bytecode.go 2367-2368)
	"Vel y": {k: kFloat, read: func(e string) string { return e + ".vel.y" }, scaled: true},
	// OC_alive (bytecode.go 2166-2167): Char.alive, not KO
	"Alive": {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".alive()" }},
	// OC_movecontact, OC_moveguarded, OC_movehit, OC_movereversed (bytecode.go 2276-2283): the contact time of the kind
	// (Char.moveContact, moveGuarded, moveHit, moveReversed), whose Abs leaves MinInt32 negative
	"MoveContact":  {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".move_contact()" }},
	"MoveGuarded":  {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".move_guarded()" }},
	"MoveHit":      {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".move_hit()" }},
	"MoveReversed": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".move_reversed()" }},
	// OC_hitcount, OC_uniqhitcount, OC_hitpausetime (bytecode.go 2242-2243, 2363-2364, 2251-2252); OC_hitover and
	// OC_hitshakeover (2249-2254): Char.hitOver, the hit time below 0, and Char.hitShakeOver, the shake time at most 0
	"HitCount":     {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".hit_count" }},
	"UniqHitCount": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".unique_hit_count" }},
	"HitPauseTime": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".hit_pause_time" }},
	"HitOver":      {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".ghv.hittime < 0" }},
	"HitFall":      {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".ghv.fallflag" }},
	"CanRecover":   {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".can_recover()" }},
	"HitShakeOver": {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".ghv.hitshaketime <= 0" }},
	// OC_ex_gethitvar_* (bytecode.go 3044-3117): the get-hit values as GetHitVar holds them; xvel, yvel and their
	// adds times the entity's local scale over oc's; hitid and chainid are GetHitVar.chainId
	"GetHitVar animtype":     {k: kInt, lo: -1, hi: 5, read: func(e string) string { return e + ".ghv.animtype" }},
	"GetHitVar groundtype":   {k: kInt, lo: -1, hi: 4, read: func(e string) string { return e + ".ghv.groundtype" }},
	"GetHitVar airtype":      {k: kInt, lo: -1, hi: 4, read: func(e string) string { return e + ".ghv.airtype" }},
	"GetHitVar type":         {k: kInt, lo: -1, hi: 4, read: func(e string) string { return e + ".ghv.hit_type" }},
	"GetHitVar damage":       {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".ghv.damage" }},
	"GetHitVar hitcount":     {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".ghv.hitcount" }},
	"GetHitVar fallcount":    {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".ghv.fallcount" }},
	"GetHitVar hitshaketime": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".ghv.hitshaketime" }},
	"GetHitVar hittime":      {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".ghv.hittime" }},
	"GetHitVar slidetime":    {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".ghv.slidetime" }},
	"GetHitVar ctrltime":     {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".ghv.ctrltime" }},
	"GetHitVar chainid":      {k: kInt, lo: 0, hi: maxI32, read: func(e string) string { return e + ".ghv.chain_id()" }},
	"GetHitVar fall":         {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".ghv.fallflag" }},
	"GetHitVar isbound":      {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".is_target_bound()" }},
	"GetHitVar guarded":      {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".ghv.guarded" }},
	"GetHitVar xvel":         {k: kFloat, read: func(e string) string { return e + ".ghv.xvel" }, scaled: true},
	"GetHitVar yvel":         {k: kFloat, read: func(e string) string { return e + ".ghv.yvel" }, scaled: true},
	// OC_hitvel_x and OC_hitvel_y (bytecode.go 2255-2260): the same two, x in its facing
	"HitVel x":               {k: kFloat, read: func(e string) string { return e + ".ghv.xvel * " + e + ".facing" }, scaled: true},
	"HitVel y":               {k: kFloat, read: func(e string) string { return e + ".ghv.yvel" }, scaled: true},
	"GetHitVar xveladd":      {k: kFloat, read: func(e string) string { return e + ".ghv.xveladd" }, scaled: true},
	"GetHitVar yveladd":      {k: kFloat, read: func(e string) string { return e + ".ghv.yveladd" }, scaled: true},
	"GetHitVar yaccel":       {k: kFloat, read: func(e string) string { return e + ".ghv.yaccel" }, scaled: true},
	"GetHitVar fall.yvel":    {k: kFloat, read: func(e string) string { return e + ".ghv.fall_yvelocity" }, scaled: true},
	"GetHitVar fall.recover": {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".ghv.fall_recover" }},
	"GetHitVar fall.recovertime": {k: kInt, lo: minI32, hi: maxI32,
		read: func(e string) string { return e + ".ghv.fall_recovertime" }},
	"GetHitVar fall.damage": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".ghv.fall_damage" }},
	"GetHitVar fall.kill":   {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".ghv.fall_kill" }},
	// what the last hit left for the fall's shake (bytecode.go 3142-3151): the amplitude in the units of whoever reads it, made whole
	"GetHitVar fall.envshake.time": {k: kInt, lo: minI32, hi: maxI32,
		read: func(e string) string { return e + ".ghv.fall_envshake_time" }},
	"GetHitVar fall.envshake.freq":  {k: kFloat, read: func(e string) string { return e + ".ghv.fall_envshake_freq" }},
	"GetHitVar fall.envshake.phase": {k: kFloat, read: func(e string) string { return e + ".ghv.fall_envshake_phase" }},
	"GetHitVar fall.time":           {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".fall_time" }},
	"GetHitVar down.recover":        {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".ghv.down_recover" }},
	"GetHitVar down.recovertime": {k: kInt, lo: minI32, hi: maxI32,
		read: func(e string) string { return e + ".ghv.down_recovertime" }},
	"GetHitVar recovertime": {k: kInt, lo: minI32, hi: maxI32, // MUGEN's name for the same (compiler.go 2601)
		read: func(e string) string { return e + ".ghv.down_recovertime" }},
	// OC_ex_ishometeam (bytecode.go 3031-3032)
	"IsHomeTeam": {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".team_side == " + e + ".world.home_side" }},
	// OC_numpartner (bytecode.go 2293-2294): Char.numPartner, the side's numSimul - 1 in simul and tag modes
	"NumPartner": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".num_partner()" }},
	// OC_numproj (bytecode.go 2295-2296): Char.numProj
	"NumProj": {k: kInt, lo: 0, hi: maxI32, read: func(e string) string { return e + ".num_proj()" }},
	// OC_ctrl (bytecode.go 2214-2215): Char.ctrl
	"Ctrl": {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".ctrl_trigger()" }},
	// OC_prevstateno (bytecode.go 2317-2318): ss.prevno
	"PrevStateNo": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".prev_state_no" }},
	// OC_power (bytecode.go 2311-2312): Char.getPower
	"Power": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".get_power()" }},
	// OC_facing (bytecode.go 2216-2217): int32 of the facing, 1 or -1
	"Facing": {k: kInt, lo: -1, hi: 1, read: func(e string) string { return "int(" + e + ".facing)" }},
	// OC_id (bytecode.go 2262-2263)
	"ID": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".id" }},
	// OC_gametime (bytecode.go 2232-2233): System.gameTime, the match time plus the prematch time, which is 0 under the
	// pin and in its replays; the world's, whatever the redirect
	"GameTime": {k: kInt, lo: minI32, hi: maxI32, read: func(string) string { return "e.world.match_time" }},
	// OC_const_size_xscale (bytecode.go 2481-2482): unscaled
	"Const size.xscale": {k: kFloat, read: func(e string) string { return e + `.constants["size.xscale"]` }},
	"Const size.yscale": {k: kFloat, read: func(e string) string { return e + `.constants["size.yscale"]` }}, // 2483-2484
	"Const size.proj.doscale": {k: kInt, lo: minI32, hi: maxI32, // 2521-2522
		read: func(e string) string { return e + `.constants["size.proj.doscale"]` }},
	// OC_inguarddist (bytecode.go 2264-2265)
	"InGuardDist": {k: kBool, lo: 0, hi: 1, read: func(e string) string { return e + ".in_guard_dist" }},
}

// flagTrigs are the triggers that compare a state's type with the one flag they name (StateType = S): OC_statetype
// and OC_movetype (bytecode.go 2347-2349, 2284-2286), by the entity's field and the flags it may hold.
var flagTrigs = map[string]struct {
	field string
	flags string
}{"StateType": {"state_type", "SCAL"}, "MoveType": {"move_type", "IAH"}}

// distTrigs are the distances to somebody, undefined when there is nobody: OC_ex_p2dist_x and _y (rdDistX, rdDistY of c.p2()),
// OC_ex_p2bodydist_x and _y (p2BodyDistX, p2BodyDistY), OC_ex_parentdist_x and _y and OC_ex_rootdist_x and _y (rdDistX, rdDistY of
// c.parent() and c.root()) (bytecode.go 2977-3000), by the entity's method that finds whom, and its method that takes who was found
// and oc.
var distTrigs = map[string]struct{ whom, method string }{
	"P2Dist x": {"p2", "rd_dist_x"}, "P2Dist y": {"p2", "rd_dist_y"}, "P2BodyDist x": {"p2", "p2_body_dist_x"}, "P2BodyDist y": {"p2", "p2_body_dist_y"},
	"ParentDist x": {"parent", "rd_dist_x"}, "ParentDist y": {"parent", "rd_dist_y"}, "RootDist x": {"root", "rd_dist_x"}, "RootDist y": {"root", "rd_dist_y"}}

// nameTrigs are the triggers that compare somebody's name, lowercased when loaded, with a text, lowercased when compiled: false when
// there is nobody, never undefined (OC_const_name to OC_const_p4name, bytecode.go 2724-2741). Each by the local that keeps whom,
// and the search for them: P2, which records the P2 found; the first partner; the second of the enemies in P2's order.
var nameTrigs = map[string]struct{ local, search string }{
	"P2Name": {"p2", ".p2()"}, "P3Name": {"partner", ".partner(0)"}, "P4Name": {"p4", ".world.enemy_near(%s, 1, true)"}}

// teamModes are TeamMode's modes, by the IR's names, each the runtime's constant.
var teamModes = map[string]string{"Single": "TM_SINGLE", "Simul": "TM_SIMUL", "Turns": "TM_TURNS"}

// ocTrigs are triggers whose bytecode case reads oc as well as the entity: the four edge distances, each its Char
// method's value times c.localscl / oc.localscl made an int32 (bytecode.go 2180-2183, 2220-2223:
// Entity.edge_trigger), and ScreenPos x and y and CameraPos x, over oc's local scale (2337-2340, 2186-2187). Each gives the method that is
// called with oc, the entity's own reading inside it where there is one.
var ocTrigs = map[string]struct {
	k    kind
	read func(e, oc string) string
}{
	"FrontEdgeDist":                {kInt, func(e, oc string) string { return e + ".edge_trigger(" + e + ".front_edge_dist(), " + oc + ")" }},
	"BackEdgeDist":                 {kInt, func(e, oc string) string { return e + ".edge_trigger(" + e + ".back_edge_dist(), " + oc + ")" }},
	"FrontEdgeBodyDist":            {kInt, func(e, oc string) string { return e + ".edge_trigger(" + e + ".front_edge_body_dist(), " + oc + ")" }},
	"BackEdgeBodyDist":             {kInt, func(e, oc string) string { return e + ".edge_trigger(" + e + ".back_edge_body_dist(), " + oc + ")" }},
	"ScreenPos x":                  {kFloat, func(e, oc string) string { return e + ".screen_pos_x_of(" + oc + ")" }},
	"ScreenPos y":                  {kFloat, func(e, oc string) string { return e + ".screen_pos_y_of(" + oc + ")" }},
	"GetHitVar fall.envshake.ampl": {kInt, func(e, oc string) string { return e + ".fall_shake_ampl(" + oc + ")" }},
	"CameraPos x":                  {kFloat, func(_, oc string) string { return oc + ".camera_pos_x()" }},
}

// movementConsts are the movement constants a character reaches (the common states'), each IKEMEN GO's
// gi().movement field times (320 / c.localcoord) / oc.localscl (bytecode.go 2687-2690), as the velocity ones are.
var movementConsts = []string{"movement.airjump.height", "movement.yaccel", "movement.stand.friction.threshold", "movement.crouch.friction.threshold",
	"movement.air.gethit.groundlevel", "movement.air.gethit.groundrecover.ground.threshold", "movement.air.gethit.groundrecover.groundlevel", "movement.air.gethit.airrecover.threshold", "movement.air.gethit.airrecover.yaccel", "movement.air.gethit.trip.groundlevel", "movement.down.bounce.offset.x", "movement.down.bounce.offset.y", "movement.down.bounce.yaccel", "movement.down.bounce.groundlevel", "movement.down.friction.threshold"}

// velocityConsts are the velocity constants a character reaches (Bola's and the common states'), each IKEMEN GO's
// gi().velocity field times (320 / c.localcoord) / oc.localscl (bytecode.go 2573-2680), read from the constants the
// character loads under IKEMEN GO's own names (velocity.jump.y is jump.neu's y, velocity.airjump.y airjump.neu's). Three of IKEMEN GO's 65 velocity
// constants are multipliers it does not scale; none of them is here.
var velocityConsts = []string{"velocity.walk.fwd.x", "velocity.walk.back.x", "velocity.run.fwd.x", "velocity.run.back.x",
	"velocity.run.back.y", "velocity.run.fwd.y", "velocity.runjump.fwd.x", "velocity.runjump.back.x", "velocity.jump.neu.x", "velocity.jump.fwd.x", "velocity.jump.back.x",
	"velocity.jump.y", "velocity.airjump.neu.x", "velocity.airjump.fwd.x", "velocity.airjump.back.x", "velocity.airjump.y",
	"velocity.air.gethit.airrecover.add.x", "velocity.air.gethit.airrecover.add.y", "velocity.air.gethit.airrecover.back", "velocity.air.gethit.airrecover.down", "velocity.air.gethit.airrecover.fwd", "velocity.air.gethit.airrecover.up", "velocity.air.gethit.groundrecover.x", "velocity.air.gethit.groundrecover.y"}

// sizeConsts are the sizes a character reaches that are scaled as the velocities are: OC_const_size_attack_dist_width_front
// (bytecode.go 2495-2496), the stand box's and the air box's (2485-2494), the head's and the middle's places and the shadow's (2523-2532)
var sizeConsts = []string{"size.attack.dist", "size.ground.back", "size.ground.front", "size.air.back", "size.air.front", "size.height",
	"size.head.pos.x", "size.head.pos.y", "size.mid.pos.x", "size.mid.pos.y", "size.shadowoffset"}

// scaledConsts are the constants const() scales, as the runtime lists them too (core/char_data.gd's SCALED,
// TestScaledConstants).
func scaledConsts() []string {
	return append(append(append([]string{}, velocityConsts...), movementConsts...), sizeConsts...)
}

// plainConsts are the constants a character reaches that IKEMEN GO reads unscaled: the air recovery's velocity
// multipliers (bytecode.go 2557-2560)
var plainConsts = []string{"velocity.air.gethit.airrecover.mul.x", "velocity.air.gethit.airrecover.mul.y"}

func init() {
	for _, name := range scaledConsts() {
		name := name
		trigs["Const "+name] = trig{k: kFloat, constant: name,
			read: func(e string) string { return e + `.constants["` + name + `"]` }}
	}
	for _, name := range plainConsts {
		name := name
		trigs["Const "+name] = trig{k: kFloat, read: func(e string) string { return e + `.constants["` + name + `"]` }}
	}
}

// argTrig is a trigger that takes arguments: how many, its tag and an int's range, the entity's method that answers it,
// whether an undefined first argument makes it undefined (IKEMEN GO's numHelper, numTarget, numProjID and
// selfAnimExist return BytecodeUndefined for one; isHelper reads its two with ToI, which gives 0), and the entity's
// method that tells, for the argument's ToI, whether the value is defined, where that depends on the argument and the
// entity (animElemNo and animElemTime).
type argTrig struct {
	n       int
	k       kind
	lo, hi  int64
	method  string
	undef   bool
	defined string
}

// argTrigs are the triggers with arguments that are ported, by the IR's Name; the runtime's methods are ports of
// IKEMEN GO's (vibugen_runtime/core/entity.gd).
var argTrigs = map[string]argTrig{
	"IsHelper":  {n: 2, k: kBool, lo: 0, hi: 1, method: "is_helper"},
	"NumHelper": {n: 1, k: kInt, lo: 0, hi: maxI32, method: "num_helper", undef: true},
	"NumTarget": {n: 1, k: kInt, lo: 0, hi: maxI32, method: "num_target", undef: true},
	// OC_playeridexist (bytecode.go 2315-2316): System.playerIDExist
	"PlayerIDExist": {n: 1, k: kBool, lo: 0, hi: 1, method: "player_id_exist", undef: true},
	// OC_numexplod (bytecode.go 2286-2287)
	"NumExplod": {n: 1, k: kInt, lo: 0, hi: maxI32, method: "num_explod", undef: true},
	"NumProjID": {n: 1, k: kInt, lo: 0, hi: maxI32, method: "num_proj_id", undef: true},
	// OC_projcanceltime, OC_projcontacttime, OC_projguardedtime and OC_projhittime (bytecode.go 2319-2326): Char.projTimeTrigger, undefined
	// kept; ProjContact, ProjGuarded and ProjHit compile to them
	"ProjCancelTime":  {n: 1, k: kInt, lo: -1, hi: maxI32, method: "proj_cancel_time", undef: true},
	"ProjContactTime": {n: 1, k: kInt, lo: -1, hi: maxI32, method: "proj_contact_time_of", undef: true},
	"ProjGuardedTime": {n: 1, k: kInt, lo: -1, hi: maxI32, method: "proj_guarded_time", undef: true},
	"ProjHitTime":     {n: 1, k: kInt, lo: -1, hi: maxI32, method: "proj_hit_time", undef: true},
	// OC_animelemno and OC_animelemtime (bytecode.go 2170-2173): the argument by ToI, then Char.animElemNo, undefined
	// for a time before the animation's start, and Char.animElemTime, undefined for an element it does not have
	"AnimElemNo":   {n: 1, k: kInt, lo: 0, hi: maxI32, method: "anim_elem_no", defined: "anim_elem_no_defined"},
	"AnimElemTime": {n: 1, k: kInt, lo: minI32, hi: maxI32, method: "anim_elem_time", defined: "anim_elem_time_defined"},
	// OC_animexist (bytecode.go 2174-2175): Char.animExist, whether the character whose action it plays has it
	"AnimExist": {n: 1, k: kBool, lo: 0, hi: 1, method: "anim_exist", undef: true},
	// OC_selfanimexist (bytecode.go 2343-2344): Char.selfAnimExist, undefined for an undefined number
	"SelfAnimExist": {n: 1, k: kBool, lo: 0, hi: 1, method: "self_anim_exist", undef: true},
}

// mathFns are MUGEN's functions, which the IR writes as triggers with their arguments as kids.
var mathFns = map[string]int{"Abs": 1, "Exp": 1, "Ln": 1, "Log": 2, "Cos": 1, "Sin": 1, "Tan": 1, "Acos": 1, "Asin": 1,
	"Atan": 1, "Floor": 1, "Ceil": 1}

func trigKey(n *ir.Node) string {
	if n.Arg != "" {
		return n.Name + " " + n.Arg
	}
	return n.Name
}

// trigRefusal is why the backend cannot write a trigger as it stands, or "": its name or its arguments.
func trigRefusal(n *ir.Node) string {
	if ar, ok := mathFns[n.Name]; ok {
		if len(n.Kids) != ar {
			return fmt.Sprintf("%s with %d arguments", n.Name, len(n.Kids))
		}
		return ""
	}
	if n.Name == "mugenversion" {
		if n.Arg != "major" && n.Arg != "minor" || len(n.Kids) != 0 {
			return "MugenVersion of " + n.Arg
		}
		return ""
	}
	if _, ok := screenConsts[n.Name]; ok {
		if len(n.Kids) != 1 {
			return fmt.Sprintf("%s with %d arguments", n.Name, len(n.Kids))
		}
		return ""
	}
	if n.Name == "Random" {
		if len(n.Kids) != 0 {
			return "Random with arguments"
		}
		return ""
	}
	if _, ok := nameTrigs[n.Name]; ok || n.Name == "Name" || n.Name == "AuthorName" {
		if len(n.Text) != 1 || len(n.Kids) != 0 {
			return n.Name + " without one name"
		}
		return ""
	}
	if n.Name == "TeamMode" {
		if len(n.Flags) != 1 || teamModes[n.Flags[0]] == "" || len(n.Kids) != 0 {
			return fmt.Sprintf("TeamMode with the flags %v", n.Flags)
		}
		return ""
	}
	if n.Name == "Command" {
		if len(n.Text) != 1 || len(n.Kids) != 0 {
			return "a command trigger without one name"
		}
		return ""
	}
	if a, ok := argTrigs[n.Name]; ok {
		if len(n.Kids) != a.n {
			return fmt.Sprintf("%s with %d arguments", n.Name, len(n.Kids))
		}
		return ""
	}
	if ft, ok := flagTrigs[n.Name]; ok {
		if len(n.Flags) != 1 || len(n.Kids) != 0 || !strings.Contains(ft.flags, n.Flags[0]) || len(n.Flags[0]) != 1 {
			return fmt.Sprintf("%s with the flags %v", n.Name, n.Flags)
		}
		return ""
	}
	if n.Name == "HitDefAttr" {
		if _, err := cns.ParamFlags("hitDef_attr", n.Flags); err != nil || n.Form != "" || len(n.Kids) != 0 {
			return fmt.Sprintf("HitDefAttr with the flags %v", n.Flags)
		}
		return ""
	}
	if _, ok := distTrigs[trigKey(n)]; ok && len(n.Kids) == 0 {
		return ""
	}
	if _, ok := ocTrigs[trigKey(n)]; ok && len(n.Kids) == 0 {
		return ""
	}
	if _, ok := trigs[trigKey(n)]; !ok || len(n.Kids) != 0 {
		return "the trigger " + trigKey(n) + ", not ported yet"
	}
	return ""
}

func (f *fn) trigger(n *ir.Node, cx ctx, k func(val)) {
	if why := trigRefusal(n); why != "" {
		panic(refusal(why))
	}
	if n.Name == "mugenversion" {
		// OC_ex_mugenversion_major and _minor (bytecode.go 3464-3469): the entity's own character's version (gi(), not the
		// state owner's), which vibugen's common states read (the scope check allows it in that file only)
		i := 0
		if n.Arg == "minor" {
			i = 1
		}
		k(val{k: kInt, code: fmt.Sprintf("%s.char_data.mugen_version[%d]", cx.ent, i), lo: 0, hi: 65535})
		return
	}
	if ar, ok := mathFns[n.Name]; ok {
		f.lower(n.Kids[0], cx, func(a val) {
			if ar == 1 {
				f.mathFn(n.Name, a, val{}, k)
				return
			}
			f.lower(n.Kids[1], cx, func(b val) { f.mathFn(n.Name, a, b, k) })
		})
		return
	}
	if width, ok := screenConsts[n.Name]; ok {
		f.lower(n.Kids[0], cx, func(a val) {
			f.screenConst(strings.ToLower(n.Name), width, a, cx, k)
		})
		return
	}
	if n.Name == "Random" {
		// OC_random (bytecode.go 2327-2328): Rand(0, 999), the world's generator, drawn here and once: into a slot, so
		// the draw keeps its place among the expression's other draws and side effects
		k(f.store(false, cx.ent+".world.rand(0, 999)"))
		return
	}
	if w, ok := nameTrigs[n.Name]; ok {
		search := w.search
		if strings.Contains(search, "%s") {
			search = fmt.Sprintf(search, cx.ent)
		}
		local := f.whom(cx.ent, w.local, search)
		k(val{k: kBool, code: fmt.Sprintf("%s != null and %s.char_data.name_low == %s", local, local, textLit(n.Text[0])),
			lo: 0, hi: 1})
		return
	}
	if n.Name == "Name" || n.Name == "AuthorName" {
		// OC_const_name and OC_const_authorname (bytecode.go 2718-2726): whether its name or its author, lowercased when loaded, is the
		// text, lowercased when compiled
		k(compare(cx.ent+".char_data."+map[string]string{"Name": "name_low", "AuthorName": "author_low"}[n.Name], "==", "!=", textLit(n.Text[0]), nil))
		return
	}
	if n.Name == "TeamMode" { // OC_teammode (bytecode.go 2350-2356)
		k(compare(cx.ent+".team_mode()", "==", "!=", "Entity."+teamModes[n.Flags[0]], nil))
		return
	}
	if n.Name == "Command" {
		// Char.command through OC_command (bytecode.go 2194-2213): a command of that name, buffered; oc says whose name it is
		oc := ""
		if cx.ent != cx.oc {
			oc = ", " + cx.oc
		}
		k(val{k: kBool, code: fmt.Sprintf("%s.command(%s%s)", cx.ent, textLit(n.Text[0]), oc), lo: 0, hi: 1})
		return
	}
	if a, ok := argTrigs[n.Name]; ok {
		f.argTrigger(n, a, cx, k)
		return
	}
	if ft, ok := flagTrigs[n.Name]; ok {
		k(compare(cx.ent+"."+ft.field, "==", "!=", fmt.Sprintf("%q", n.Flags[0]), nil))
		return
	}
	if n.Name == "HitDefAttr" { // OC_hitdefattr (bytecode.go 2244-2246): Entity.hit_def_attr, with the flags packed as HitDef's attr
		v, _ := cns.ParamFlags("hitDef_attr", n.Flags)
		k(val{k: kBool, code: fmt.Sprintf("%s.hit_def_attr(%d)", cx.ent, v), lo: 0, hi: 1})
		return
	}
	if m, ok := distTrigs[trigKey(n)]; ok { // whom, then the distance, or undefined with nobody
		local := f.whom(cx.ent, m.whom, "."+m.whom+"()")
		f.split(exists(local), func() {
			k(val{k: kFloat, code: fmt.Sprintf("%s.%s(%s, %s)", cx.ent, m.method, local, cx.oc)}) // rounded there
		}, func() { k(undef()) })
		return
	}
	if m, ok := ocTrigs[trigKey(n)]; ok { // read with oc: the edge distances made int32, the screen position
		k(val{k: m.k, code: m.read(cx.ent, cx.oc), lo: minI32, hi: maxI32}) // rounded, or made an int32, there
		return
	}
	if trigKey(n) == "Pos x" {
		k(val{k: kFloat, code: fmt.Sprintf("%s.pos_x_of(%s)", cx.ent, cx.oc)}) // rounded there
		return
	}
	t := trigs[trigKey(n)]
	code := t.read(cx.ent)
	if t.k == kFloat {
		if (t.scaled || t.constant != "") && cx.ent != cx.oc {
			scale := cx.ent
			if t.constant != "" {
				scale, code = cx.ent+".char_data", fmt.Sprintf("%s.char_data.constants[%q]", cx.ent, t.constant)
			}
			s := f.store(true, fmt.Sprintf("%s.local_scale / %s.local_scale", scale, cx.oc))
			f.w.line("%s = %s * %s", s.code, code, s.code)
			k(s)
			return
		}
		k(val{k: kFloat, code: code, wide: t.wide})
		return
	}
	k(val{k: t.k, code: code, lo: t.lo, hi: t.hi})
}

// argTrigger writes a trigger with arguments: each argument run in order, as IKEMEN GO's bytecode pushes them, then the
// entity's method on their ToI.
func (f *fn) argTrigger(n *ir.Node, a argTrig, cx ctx, k func(val)) {
	var args []val
	var next func(i int)
	next = func(i int) {
		if i < a.n {
			f.lower(n.Kids[i], cx, func(v val) {
				args = append(args, v)
				next(i + 1)
				args = args[:len(args)-1]
			})
			return
		}
		if a.undef && args[0].k == kUndef {
			f.release(args...)
			k(undef())
			return
		}
		var codes []string
		for _, v := range args {
			codes = append(codes, f.intOf(v).code)
		}
		if a.defined != "" && args[0].konst == nil { // read twice below: a value of its own first
			s := f.store(false, codes[0], args...)
			args, codes = []val{s}, []string{s.code}
		}
		v := val{k: a.k, code: fmt.Sprintf("%s.%s(%s)", cx.ent, a.method, strings.Join(codes, ", ")), lo: a.lo, hi: a.hi,
			owns: owns(args...)}
		if a.defined == "" {
			k(v)
			return
		}
		f.split(notOf(val{k: kBool, code: fmt.Sprintf("%s.%s(%s)", cx.ent, a.defined, codes[0]), owns: owns(args...)}), func() {
			f.release(args...)
			k(undef())
		}, func() { k(v) })
	}
	next(0)
}

// double gives what IKEMEN GO's math functions compute on: the value's number as a float64 (an int's is exact).
func double(v val) val {
	if v.k == kBool {
		return val{k: kFloat, code: "float(" + v.code + ")", owns: v.owns}
	}
	return v
}

// mathFn writes one of MUGEN's functions as IKEMEN GO's interpreter computes it (bytecode.go, abs to ceil): an
// undefined operand gives undefined, the trigonometric functions, exp, ln and log compute in float64 from the
// operand's number and round once to float32, ln or log of 0 or less is undefined, floor and ceil give an int through
// Go's int32 conversion and leave an int or a bool as it is. The math functions are Godot's, which gave Go's float32
// results on 10 million arguments (plan 7.4, "Math functions"); docs/vibugen-vs-ikemen.md says where they do not:
// sin and cos from 2^29 up, and asin and acos outside [-1, 1], where IKEMEN GO's result is undefined and Godot's
// clamps the argument.
func (f *fn) mathFn(name string, a, b val, k func(val)) {
	if a.k == kUndef || (name == "Log" && b.k == kUndef) {
		f.release(a, b)
		k(undef())
		return
	}
	if a.konst != nil && (name != "Log" || b.konst != nil) {
		args := []cns.Value{*a.konst}
		if name == "Log" {
			args = append(args, *b.konst)
		}
		if (name == "Ln" || name == "Log") && (a.konst.ToF() <= 0 || name == "Log" && b.konst.ToF() <= 0) {
			k(undef())
			return
		}
		r, err := cns.Fold(name, args...)
		if err != nil {
			panic(refusal(err.Error()))
		}
		k(konst(r))
		return
	}
	x := double(a)
	switch name {
	case "Abs":
		switch a.k {
		case kFloat:
			k(val{k: kFloat, code: "absf(" + a.code + ")", wide: a.wide, owns: a.owns})
		case kBool:
			k(val{k: kInt, code: "int(" + a.code + ")", lo: 0, hi: 1, owns: a.owns})
		default:
			f.intResult("absi("+a.code+")", 0, max64(-a.lo, a.hi), k, a)
		}
	case "Exp":
		k(f.store(true, "exp("+x.code+")", x))
	case "Sin", "Cos", "Tan", "Atan", "Acos", "Asin":
		fnName := map[string]string{"Sin": "sin", "Cos": "cos", "Tan": "tan", "Atan": "atan", "Acos": "acos", "Asin": "asin"}[name]
		k(f.store(true, fnName+"("+x.code+")", x))
	case "Ln":
		f.positive([]val{x}, func() { k(f.store(true, "log("+x.code+")", x)) }, k)
	case "Log":
		y := double(b)
		f.positive([]val{x, y}, func() { k(f.store(true, "log("+y.code+") / log("+x.code+")", x, y)) }, k)
	case "Floor", "Ceil":
		if a.k != kFloat {
			k(a) // IKEMEN GO's floor and ceil leave an int or a bool as it is
			return
		}
		fnName := map[string]string{"Floor": "floor", "Ceil": "ceil"}[name]
		k(val{k: kInt, code: "Support.i32_of(" + fnName + "(" + a.code + "))", lo: minI32, hi: maxI32,
			owns: a.owns})
	}
}

// positive runs then when every value is more than 0, as ln and log require, and gives undefined otherwise.
func (f *fn) positive(vs []val, then func(), k func(val)) {
	var conds []val
	for _, v := range vs {
		if v.konst != nil && v.konst.ToF() > 0 || v.k == kInt && v.lo > 0 {
			continue
		}
		conds = append(conds, val{k: kBool, code: in(v, pCmp, false) + " <= 0", owns: v.owns})
	}
	if len(conds) == 0 {
		then()
		return
	}
	cond := conds[0]
	if len(conds) == 2 {
		cond = join(f, true, cond, conds[1], " ")
	}
	f.split(cond, func() {
		f.release(vs...)
		k(undef())
	}, then)
}

// whom writes a search that starts at ent, for its P2, its player or another, into a local of its own, named for the entity it is
// searched from, and gives the local.
func (f *fn) whom(ent, local, search string) string {
	if ent != "e" { // for e, the redirect's own local
		local = ent + "_" + local
	}
	f.search(local, ent+search)
	return local
}

// screenConsts are the triggers that turn a length on a screen of their width into the character's units (OC_ex_const240p and
// OC_ex_const720p, bytecode.go 3035-3040), each the entity's method of its name in lower case.
var screenConsts = map[string]float32{"Const240p": 320, "Const720p": 1280}

// screenConst is Char.constp(width, the argument's ToF), the state owner's
// localcoord width over the screen's times the value, in float32 (char.go 5418-5420); ToF gives 0 for undefined, so the result
// is always defined. stOgi is the gi of the owner of the entity's current state (char.go 3669-3671, 4894-4897). In a
// numbered state that is the character the code was written for, and in its -1 and -3 too, which it runs only in its own
// states: a constant argument folds with its width. Its -2 and -4 also run while it is in another's state
// (charFacts.foreign), and a redirect reaches an entity in any state: both read the owner at run time
// (Entity.const240p and its like), as does an argument not known here.
func (f *fn) screenConst(method string, width float32, a val, cx ctx, k func(val)) {
	if (a.konst != nil || a.k == kUndef) && cx.ent == "e" && !f.ch.foreign {
		x := float32(0)
		if a.konst != nil {
			x = a.konst.ToF()
		}
		k(konst(cns.Float(float32(f.ch.width) / width * x)))
		return
	}
	x := "0.0"
	if a.k != kUndef {
		x = f.floatOf(a)
	}
	k(f.store(true, fmt.Sprintf("%s.%s(%s)", cx.ent, method, x), a))
}
