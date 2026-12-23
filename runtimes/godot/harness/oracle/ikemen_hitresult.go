// Copied verbatim from IKEMEN GO v1.0.0, src/char.go, at the lines named before each part, under IKEMEN GO's MIT
// licence (LICENCE-IKEMEN-GO.txt, beside this file): a hit's result, as the hit cases run it after hit detection
// (ikemen_hit.go). The runtime ports these (vibugen_runtime/core/hit_result.gd, get_hit_var.gd, entity.gd's
// compute_damage, gethit_animtype, add_target, target_drop_keep, hit_def.gd's update_state_type); the oracle links
// them. What the copied code calls outside the cases' domain records its name (stubs_hit.go), and the case reports it.

package main

import "math"

// char.go 518-538: Reaction and HitType
type Reaction int32

const (
	RA_Light   Reaction = 0
	RA_Medium  Reaction = 1
	RA_Hard    Reaction = 2
	RA_Back    Reaction = 3
	RA_Up      Reaction = 4
	RA_Diagup  Reaction = 5
	RA_Unknown Reaction = -1
)

type HitType int32

const (
	HT_None    HitType = 0
	HT_High    HitType = 1
	HT_Low     HitType = 2
	HT_Trip    HitType = 3
	HT_Unknown HitType = -1
)


// char.go 548-683: HitDef
type HitDef struct {
	isprojectile               bool // Projectile state controller
	statePN                    int  // Owner of state where sctrl was called
	playerno                   int
	playerid                   int32
	projid                     int32
	attr                       int32
	reversal_attr              int32
	hitflag                    int32
	guardflag                  int32
	reversal_guardflag         int32
	reversal_guardflag_not     int32
	affectteam                 int32 // -1F, 0B, 1E
	teamside                   int
	animtype                   Reaction
	air_animtype               Reaction
	priority                   int32
	prioritytype               TradeType
	hitdamage                  int32
	guarddamage                int32
	pausetime                  [2]int32
	guard_pausetime            [2]int32
	sparkno                    int32
	sparkno_ffx                string
	sparkangle                 float32
	sparkscale                 [2]float32
	guard_sparkno              int32
	guard_sparkno_ffx          string
	guard_sparkangle           float32
	guard_sparkscale           [2]float32
	sparkxy                    [2]float32
	hitsound                   [2]int32
	hitsound_channel           int32
	hitsound_ffx               string
	guardsound                 [2]int32
	guardsound_channel         int32
	guardsound_ffx             string
	ground_type                HitType
	air_type                   HitType
	ground_slidetime           int32
	guard_slidetime            int32
	ground_hittime             int32
	guard_hittime              int32
	air_hittime                int32
	guard_ctrltime             int32
	airguard_ctrltime          int32
	guard_dist_x               [2]float32
	guard_dist_y               [2]float32
	guard_dist_z               [2]float32
	xaccel                     float32
	yaccel                     float32
	zaccel                     float32
	ground_velocity            [3]float32
	guard_velocity             [3]float32
	air_velocity               [3]float32
	airguard_velocity          [3]float32
	ground_cornerpush_veloff   float32
	air_cornerpush_veloff      float32
	down_cornerpush_veloff     float32
	guard_cornerpush_veloff    float32
	airguard_cornerpush_veloff float32
	air_juggle                 int32
	p1sprpriority              int32
	p2sprpriority              int32
	p1getp2facing              int32
	p1facing                   int32
	p2facing                   int32
	p1stateno                  int32
	p2stateno                  int32
	p2getp1state               bool
	missonoverride             int32
	forcestand                 int32
	forcecrouch                int32
	ground_fall                bool
	air_fall                   int32 // Technically a bool but it needs an undefined state for "ifierrset"
	down_velocity              [3]float32
	down_hittime               int32
	down_bounce                bool
	down_recover               bool
	down_recovertime           int32
	id                         int32
	chainid                    int32
	nochainid                  [8]int32
	hitonce                    int32
	numhits                    int32
	hitgetpower                int32
	guardgetpower              int32
	hitgivepower               int32
	guardgivepower             int32
	palfx                      PalFXDef
	envshake_time              int32
	envshake_freq              float32
	envshake_ampl              int32
	envshake_phase             float32
	envshake_mul               float32
	envshake_dir               float32
	envshake_diradd            float32
	envshake_decay             float32
	mindist                    [3]float32
	maxdist                    [3]float32
	snap                       [3]float32
	snaptime                   int32
	fall_animtype              Reaction // Old fall struct
	fall_xvelocity             float32
	fall_yvelocity             float32
	fall_zvelocity             float32
	fall_recover               bool
	fall_recovertime           int32
	fall_damage                int32
	fall_kill                  bool
	fall_envshake_time         int32
	fall_envshake_freq         float32
	fall_envshake_ampl         int32
	fall_envshake_phase        float32
	fall_envshake_mul          float32
	fall_envshake_dir          float32
	fall_envshake_diradd       float32
	fall_envshake_decay        float32
	kill                       bool
	guard_kill                 bool
	forcenofall                bool
	ltypehit                   bool
	dizzypoints                int32
	guardpoints                int32
	hitredlife                 int32
	guardredlife               int32
	score                      [2]float32
	p2clsncheck                int32
	p2clsnrequire              int32
	attack_depth               [2]float32
	unhittabletime             [2]int32
	StandFriction              float32
	CrouchFriction             float32
	KeepState                  bool
	IgnoreReversalDef          int32
}

// char.go 685-1013: HitDef.reset and finalizeParams
func (hd *HitDef) reset(c *Char, proj *Projectile) {
	var originLs float32
	if c.gi().constants["default.legacyfallyvelyaccel"] == 1 {
		originLs = 1
	} else {
		// Convert local scale back to 4:3 in order to keep values consistent in widescreen
		if proj != nil {
			originLs = proj.localscl * (320 / float32(sys.gameWidth))
		} else {
			originLs = c.localscl * (320 / float32(sys.gameWidth))
		}
	}

	*hd = HitDef{
		isprojectile:       proj != nil,
		statePN:            -1,
		playerno:           -1,
		playerid:           -1,
		projid:             -1,
		hitflag:            int32(HF_H | HF_L | HF_A | HF_F),
		guardflag:          0,
		affectteam:         1,
		teamside:           c.teamside,
		animtype:           RA_Light,
		air_animtype:       RA_Unknown,
		priority:           4,
		prioritytype:       TT_Hit,
		sparkno:            c.gi().data.sparkno,
		sparkno_ffx:        "f",
		sparkangle:         0,
		sparkscale:         [2]float32{1, 1},
		guard_sparkno:      c.gi().data.guard.sparkno,
		guard_sparkno_ffx:  "f",
		guard_sparkangle:   0,
		guard_sparkscale:   [2]float32{1, 1},
		hitsound:           [2]int32{-1, 0},
		hitsound_channel:   c.gi().data.hitsound_channel,
		hitsound_ffx:       "f",
		guardsound:         [2]int32{-1, 0},
		guardsound_channel: c.gi().data.guardsound_channel,
		guardsound_ffx:     "f",
		ground_type:        HT_High,
		air_type:           HT_Unknown,
		air_hittime:        20,
		down_hittime:       20, // Not documented in Mugen docs

		guard_pausetime:   [2]int32{IErr, IErr},
		guard_hittime:     IErr,
		guard_slidetime:   IErr,
		guard_ctrltime:    IErr,
		airguard_ctrltime: IErr,

		ground_velocity:            [3]float32{0, 0, 0},
		air_velocity:               [3]float32{0, 0, 0},
		down_velocity:              [3]float32{float32(math.NaN()), float32(math.NaN()), float32(math.NaN())},
		guard_velocity:             [3]float32{float32(math.NaN()), 0, float32(math.NaN())}, // We don't want chars to be launched in Y while guarding
		airguard_velocity:          [3]float32{float32(math.NaN()), float32(math.NaN()), float32(math.NaN())},
		ground_cornerpush_veloff:   float32(math.NaN()),
		air_cornerpush_veloff:      float32(math.NaN()),
		down_cornerpush_veloff:     float32(math.NaN()),
		guard_cornerpush_veloff:    float32(math.NaN()),
		airguard_cornerpush_veloff: float32(math.NaN()),

		xaccel: 0,
		yaccel: 0.35 / originLs,
		zaccel: 0,

		p1sprpriority:       IErr, // 1 in Mugen
		p2sprpriority:       0,
		p1stateno:           -1,
		p2stateno:           -1,
		missonoverride:      -1,
		forcestand:          IErr,
		forcecrouch:         IErr,
		air_fall:            IErr,
		guard_dist_x:        hd.guard_dist_x, // These default to no change. They are reset when hitdefpersist = 0
		guard_dist_y:        hd.guard_dist_y,
		guard_dist_z:        hd.guard_dist_z,
		chainid:             -1,
		nochainid:           [8]int32{-1, -1, -1, -1, -1, -1, -1, -1},
		numhits:             1,
		hitgetpower:         IErr,
		guardgetpower:       IErr,
		hitgivepower:        IErr,
		guardgivepower:      IErr,
		envshake_freq:       60,
		envshake_ampl:       -4,
		envshake_phase:      float32(math.NaN()),
		envshake_mul:        1.0,
		mindist:             [...]float32{float32(math.NaN()), float32(math.NaN()), float32(math.NaN())},
		maxdist:             [...]float32{float32(math.NaN()), float32(math.NaN()), float32(math.NaN())},
		snap:                [...]float32{float32(math.NaN()), float32(math.NaN()), float32(math.NaN())},
		hitonce:             -1,
		kill:                true,
		guard_kill:          true,
		dizzypoints:         IErr,
		guardpoints:         IErr,
		hitredlife:          IErr,
		guardredlife:        IErr,
		score:               [...]float32{float32(math.NaN()), float32(math.NaN())},
		p2clsncheck:         -1,
		p2clsnrequire:       -1,
		down_recover:        true,
		down_recovertime:    -1,
		air_juggle:          IErr,
		fall_animtype:       RA_Unknown,
		fall_xvelocity:      float32(math.NaN()),
		fall_yvelocity:      -4.5 / originLs,
		fall_zvelocity:      0, // Should this work like the X component instead?
		fall_recover:        true,
		fall_recovertime:    4,
		fall_kill:           true,
		fall_envshake_freq:  60,
		fall_envshake_ampl:  IErr,
		fall_envshake_phase: float32(math.NaN()),
		fall_envshake_mul:   1.0,
		attack_depth:        [2]float32{c.size.attack.depth[0], c.size.attack.depth[1]},
		unhittabletime:      [2]int32{IErr, IErr},
		StandFriction:       float32(math.NaN()),
		CrouchFriction:      float32(math.NaN()),
		KeepState:           false,
		IgnoreReversalDef:   0,

		reversal_guardflag:     IErr,
		reversal_guardflag_not: IErr,
	}

	// Clear the char's HitDef targets
	if proj == nil {
		c.hitdefTargets = c.hitdefTargets[:0]
		c.hitdefTargetsBuffer = c.hitdefTargetsBuffer[:0]
	}

	// Guard distance if projectile
	if proj != nil {
		hd.guard_dist_x = [2]float32{c.size.proj.attack.dist.width[0], c.size.proj.attack.dist.width[1]}
		hd.guard_dist_y = [2]float32{c.size.proj.attack.dist.height[0], c.size.proj.attack.dist.height[1]}
		hd.guard_dist_z = [2]float32{c.size.proj.attack.dist.depth[0], c.size.proj.attack.dist.depth[1]}
	}

	// PalFX
	hd.palfx.mul = [3]int32{255, 255, 255}
	hd.palfx.color = 1
	hd.palfx.hue = 0
}

func (hd *HitDef) finalizeParams(c *Char, proj *Projectile) {
	// Set up player references
	if proj != nil {
		hd.isprojectile = true
		hd.statePN = sys.workingState.playerNo
		hd.playerno = proj.playerno
		hd.playerid = proj.owner().id // Required for chainID code. Otherwise this probably should've been -1
		hd.projid = proj.id           // TODO: Make this update if projID is modified
	} else {
		hd.isprojectile = false
		hd.statePN = c.stateOwner().playerNo
		hd.playerno = c.playerNo
		hd.playerid = c.id
	}

	if hd.attr&^int32(ST_MASK) == 0 {
		hd.attr = 0
	}

	// HitOnce defaults to true for throws
	if hd.hitonce < 0 {
		if hd.attr&int32(AT_AT) != 0 {
			hd.hitonce = 1
		} else {
			hd.hitonce = 0
		}
	}

	// Set a float parameter if it's undefined (NaN)
	ifnanset := func(dst *float32, src float32) {
		if math.IsNaN(float64(*dst)) {
			*dst = src
		}
	}

	// Set an int parameter if it's undefined (IErr)
	ifierrset := func(dst *int32, src int32) bool {
		if *dst == IErr {
			*dst = src
			return true
		}
		return false
	}

	ifierrset(&hd.guard_pausetime[0], hd.pausetime[0])
	ifierrset(&hd.guard_pausetime[1], hd.pausetime[1])

	// In Mugen this one acts diferent from the documentation
	// Ikemen characters follow the documentation since it makes more sense
	if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
		ifierrset(&hd.guard_hittime, hd.ground_slidetime)
	} else {
		ifierrset(&hd.guard_hittime, hd.ground_hittime)
	}

	ifierrset(&hd.guard_slidetime, hd.guard_hittime)
	ifierrset(&hd.guard_ctrltime, hd.guard_slidetime)
	ifierrset(&hd.airguard_ctrltime, hd.guard_ctrltime)

	ifnanset(&hd.guard_velocity[0], hd.ground_velocity[0])
	ifnanset(&hd.guard_velocity[2], hd.ground_velocity[2])
	ifnanset(&hd.airguard_velocity[0], hd.air_velocity[0]*1.5)
	ifnanset(&hd.airguard_velocity[1], hd.air_velocity[1]*0.5)
	ifnanset(&hd.airguard_velocity[2], hd.air_velocity[2]*1.5)
	ifnanset(&hd.down_velocity[0], hd.air_velocity[0])
	ifnanset(&hd.down_velocity[1], hd.air_velocity[1])
	ifnanset(&hd.down_velocity[2], hd.air_velocity[2])

	ifierrset(&hd.fall_envshake_ampl, -4)
	if hd.air_animtype == RA_Unknown {
		hd.air_animtype = hd.animtype
	}
	if hd.fall_animtype == RA_Unknown {
		if hd.air_animtype >= RA_Up {
			hd.fall_animtype = hd.air_animtype
		} else {
			hd.fall_animtype = RA_Back
		}
	}
	if hd.air_type == HT_Unknown {
		hd.air_type = hd.ground_type
	}

	ifierrset(&hd.forcestand, Btoi(hd.ground_velocity[1] != 0)) // Having a Y velocity causes ForceStand
	ifierrset(&hd.forcecrouch, 0)

	ifierrset(&hd.air_fall, Btoi(hd.ground_fall))

	// Cornerpush defaults to same as respective velocities if character has Ikemenversion, instead of Mugen magic numbers
	if hd.attr&int32(ST_A) != 0 {
		ifnanset(&hd.ground_cornerpush_veloff, 0)
	} else {
		if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
			ifnanset(&hd.ground_cornerpush_veloff, hd.guard_velocity[0]*1.3)
		} else {
			ifnanset(&hd.ground_cornerpush_veloff, hd.ground_velocity[0])
		}
	}
	ifnanset(&hd.air_cornerpush_veloff, hd.ground_cornerpush_veloff)
	ifnanset(&hd.down_cornerpush_veloff, hd.ground_cornerpush_veloff)
	ifnanset(&hd.guard_cornerpush_veloff, hd.ground_cornerpush_veloff)
	ifnanset(&hd.airguard_cornerpush_veloff, hd.ground_cornerpush_veloff)

	// Super attack behaviour
	if hd.attr&int32(AT_AH) != 0 {
		ifierrset(&hd.hitgetpower,
			int32(c.gi().constants["super.attack.lifetopowermul"]*float32(hd.hitdamage)))
		ifierrset(&hd.hitgivepower,
			int32(c.gi().constants["super.gethit.lifetopowermul"]*float32(hd.hitdamage)))
		ifierrset(&hd.dizzypoints,
			int32(c.gi().constants["super.lifetodizzypointsmul"]*float32(hd.hitdamage)))
		ifierrset(&hd.guardpoints,
			int32(c.gi().constants["super.lifetoguardpointsmul"]*float32(hd.hitdamage)))
		ifierrset(&hd.hitredlife,
			int32(c.gi().constants["super.lifetoredlifemul"]*float32(hd.hitdamage)))
		ifierrset(&hd.guardredlife,
			int32(c.gi().constants["super.lifetoredlifemul"]*float32(hd.guarddamage)))
	} else {
		ifierrset(&hd.hitgetpower,
			int32(c.gi().constants["default.attack.lifetopowermul"]*float32(hd.hitdamage)))
		ifierrset(&hd.hitgivepower,
			int32(c.gi().constants["default.gethit.lifetopowermul"]*float32(hd.hitdamage)))
		ifierrset(&hd.dizzypoints,
			int32(c.gi().constants["default.lifetodizzypointsmul"]*float32(hd.hitdamage)))
		ifierrset(&hd.guardpoints,
			int32(c.gi().constants["default.lifetoguardpointsmul"]*float32(hd.hitdamage)))
		ifierrset(&hd.hitredlife,
			int32(c.gi().constants["default.lifetoredlifemul"]*float32(hd.hitdamage)))
		ifierrset(&hd.guardredlife,
			int32(c.gi().constants["default.lifetoredlifemul"]*float32(hd.guarddamage)))
	}

	ifierrset(&hd.guardgetpower, int32(float32(hd.hitgetpower)*0.5))
	ifierrset(&hd.guardgivepower, int32(float32(hd.hitgivepower)*0.5))

	if !math.IsNaN(float64(hd.snap[0])) {
		hd.maxdist[0], hd.mindist[0] = hd.snap[0], hd.snap[0]
	}
	if !math.IsNaN(float64(hd.snap[1])) {
		hd.maxdist[1], hd.mindist[1] = hd.snap[1], hd.snap[1]
	}
	if !math.IsNaN(float64(hd.snap[2])) {
		hd.maxdist[2], hd.mindist[2] = hd.snap[2], hd.snap[2]
	}

	if hd.p2clsncheck < 0 {
		if hd.reversal_attr != 0 {
			hd.p2clsncheck = 1
		} else {
			hd.p2clsncheck = 2
		}
	}

	if hd.unhittabletime[0] == IErr || hd.unhittabletime[1] == IErr {
		extra := hd.pausetime[0] + 1
		// In Mugen, Reversaldef makes the target invincible for 1 frame (but not the attacker)
		if hd.reversal_attr != 0 {
			hd.unhittabletime[1] = extra
		}
		// In Mugen, a throw attribute sets this to 1 for both p1 and p2
		if hd.attr&int32(AT_AT) != 0 {
			hd.unhittabletime[0] = extra
			hd.unhittabletime[1] = extra
		}
		// Defaults
		ifierrset(&hd.unhittabletime[0], -1)
		ifierrset(&hd.unhittabletime[1], -1)
	}

	// In Mugen, only projectiles can use air.juggle
	// Ikemen characters can use it to update their StateDef juggle points
	if hd.air_juggle == IErr {
		hd.air_juggle = 0
	} else if !hd.isprojectile && (c.stWgi().ikemenver[0] != 0 || c.stWgi().ikemenver[1] != 0) {
		c.juggle = hd.air_juggle
	}

	// Mugen defaults to changing p1sprpriority, but you have to work around that more often than not
	// The new default should be harmless or even beneficial, so we won't lock it behind a version check just yet
	//if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
	//	ifierrset(&hd.p1sprpriority, 1)
	//}
}

// char.go 1018-1022: HitDef.updateStateType
func (hd *HitDef) updateStateType(stateType StateType) {
	hd.attr = hd.attr&^int32(ST_MASK) | int32(stateType) | -1<<31
	hd.reversal_attr |= -1 << 31
	hd.ltypehit = false
}

// char.go 1034-1115: GetHitVar
type GetHitVar struct {
	targetedBy           [][2]int32 // ID, current juggle
	attr                 int32
	_type                HitType
	animtype             Reaction
	airanimtype          Reaction
	groundanimtype       Reaction
	airtype              HitType
	groundtype           HitType
	damage               int32
	hitcount             int32
	guardcount           int32
	fallcount            int32
	hitshaketime         int32
	hittime              int32
	slidetime            int32
	ctrltime             int32
	xvel                 float32
	yvel                 float32
	zvel                 float32
	xaccel               float32
	yaccel               float32
	zaccel               float32
	xveladd              float32
	yveladd              float32
	hitid                int32
	xoff                 float32
	yoff                 float32
	zoff                 float32
	fall_animtype        Reaction // Old fall struct
	fall_xvelocity       float32
	fall_yvelocity       float32
	fall_zvelocity       float32
	fall_recover         bool
	fall_recovertime     int32
	fall_damage          int32
	fall_kill            bool
	fall_envshake_time   int32
	fall_envshake_freq   float32
	fall_envshake_ampl   int32
	fall_envshake_phase  float32
	fall_envshake_mul    float32
	fall_envshake_dir    float32
	fall_envshake_diradd float32
	fall_envshake_decay  float32
	playerid             int32
	playerno             int
	projid               int32
	fallflag             bool
	guarded              bool
	p2getp1state         bool
	forcestand           bool
	forcecrouch          bool
	dizzypoints          int32
	guardpoints          int32
	redlife              int32
	score                float32
	hitdamage            int32
	guarddamage          int32
	power                int32
	hitpower             int32
	guardpower           int32
	hitredlife           int32
	guardredlife         int32
	kill                 bool
	priority             int32
	facing               int32
	ground_velocity      [3]float32
	air_velocity         [3]float32
	down_velocity        [3]float32
	guard_velocity       [3]float32
	airguard_velocity    [3]float32
	frame                bool
	guardko              bool
	down_recover         bool
	down_recovertime     int32
	guardflag            int32
	keepstate            bool
	standfriction        float32
	crouchfriction       float32
	teamside             int
}


// char.go 1119-1192: GetHitVar.reset and selectiveReset
func (ghv *GetHitVar) reset(c *Char) {
	var originLs float32
	if c.gi().constants["default.legacyfallyvelyaccel"] == 1 {
		originLs = 1
	} else {
		// Convert local scale back to 4:3 in order to keep values consistent in widescreen
		originLs = c.localscl * (320 / float32(sys.gameWidth))
	}

	*ghv = GetHitVar{
		hittime:        -1,
		yaccel:         0.35 / originLs,
		xoff:           ghv.xoff,
		yoff:           ghv.yoff,
		zoff:           ghv.zoff,
		hitid:          -1,
		playerno:       -2, // Because it returns with +1
		playerid:       -1,
		projid:         -1,
		teamside:       -2, // See playerno
		fall_animtype:  RA_Unknown,
		fall_xvelocity: float32(math.NaN()),
		fall_yvelocity: -4.5 / originLs,
		fall_zvelocity: float32(math.NaN()),
		keepstate:      false,
		standfriction:  float32(math.NaN()),
		crouchfriction: float32(math.NaN()),
	}
}

// In Mugen, Hitdef and Reversaldef do not reset GetHitVars at all between successive hits
// However, this approach helps ensure that the hit properties from one move do not bleed into other moves
// https://github.com/ikemen-engine/Ikemen-GO/issues/1891
func (ghv *GetHitVar) selectiveReset(c *Char) {
	// Save variables that should persist or stack
	guardko := ghv.guardko
	damage := ghv.damage
	dizzypoints := ghv.dizzypoints
	down_recovertime := ghv.down_recovertime
	fallcount := ghv.fallcount
	fallflag := ghv.fallflag
	frame := ghv.frame
	guardcount := ghv.guardcount
	guarddamage := ghv.guarddamage
	guardpoints := ghv.guardpoints
	guardpower := ghv.guardpower
	targetedBy := ghv.targetedBy
	hitcount := ghv.hitcount
	hitdamage := ghv.hitdamage
	hitpower := ghv.hitpower
	kill := ghv.kill
	power := ghv.power

	ghv.reset(c)

	// Restore variables
	ghv.guardko = guardko
	ghv.damage = damage
	ghv.dizzypoints = dizzypoints
	ghv.down_recovertime = down_recovertime
	ghv.fallcount = fallcount
	ghv.fallflag = fallflag
	ghv.frame = frame
	ghv.guardcount = guardcount
	ghv.guarddamage = guarddamage
	ghv.guardpoints = guardpoints
	ghv.guardpower = guardpower
	ghv.targetedBy = targetedBy
	ghv.hitcount = hitcount
	ghv.hitdamage = hitdamage
	ghv.hitpower = hitpower
	ghv.kill = kill
	ghv.power = power
}

// char.go 1198-1212: GetHitVar.chainId and idMatch
func (ghv GetHitVar) chainId() int32 {
	if ghv.hitid > 0 {
		return ghv.hitid
	}
	return 0
}

func (ghv GetHitVar) idMatch(id int32) bool {
	for _, v := range ghv.targetedBy {
		if v[0] == id || v[0] == -id {
			return true
		}
	}
	return false
}

// char.go 1223-1230: GetHitVar.dropPlayerId
func (ghv *GetHitVar) dropPlayerId(id int32) {
	for i, v := range ghv.targetedBy {
		if v[0] == id {
			ghv.targetedBy = SliceDelete(ghv.targetedBy, i)
			return
		}
	}
}

// char.go 1273-1285: MoveHitVar
type MoveHitVar struct {
	power             int32
	cornerpush_veloff float32
	frame             bool
	overridden        bool
	playerid          int32
	playerno          int
	sparkxy           [2]float32
}

func (mhv *MoveHitVar) clear() {
	*mhv = MoveHitVar{}
}

// char.go 7879-7891: Char.gethitAnimtype
func (c *Char) gethitAnimtype() Reaction {
	if c.ghv.fallflag {
		return c.ghv.fall_animtype
	} else if c.ss.stateType == ST_A {
		return c.ghv.airanimtype
	} else {
		if c.ghv.groundanimtype >= RA_Back && c.ghv.yvel == 0 {
			return RA_Hard
		} else {
			return c.ghv.groundanimtype
		}
	}
}

// char.go 8585-8640: Char.targetDrop
func (c *Char) targetDrop(excludeid int32, excludechar int32, keepone bool) {
	var tg []int32
	// Keep the player with this "player ID". Used with "HitOnce" attacks such as throws
	if keepone && excludechar > 0 {
		for _, tid := range c.targets {
			if t := sys.playerID(tid); t != nil {
				if t.id == excludechar {
					tg = append(tg, tid)
				} else {
					t.gethitBindClear()
					t.ghv.dropPlayerId(c.id)
				}
			}
		}
		c.targets = tg
		return
	}
	// Keep the players with this "hit ID". Used with "TargetDrop" state controller
	if excludeid < 0 {
		tg = c.targets
	} else {
		for _, tid := range c.targets {
			if t := sys.playerID(tid); t != nil {
				if t.ghv.hitid == excludeid {
					tg = append(tg, tid)
				} else {
					t.gethitBindClear()
					t.ghv.dropPlayerId(c.id)
				}
			}
		}
	}
	// If more than one target still remains and "keepone" is true, pick one to keep at random
	if (keepone || excludeid < 0) && len(tg) > 0 {
		c.targets = nil
		r := -1
		if keepone && excludeid >= 0 {
			r = int(Rand(0, int32(len(tg))-1))
		}
		for i, tid := range tg {
			if i == r {
				c.targets = append(c.targets, tid)
			} else if t := sys.playerID(tid); t != nil {
				if t.isTargetBound() {
					if c.csf(CSF_gethit) {
						t.selfState(5050, -1, -1, -1, "")
					}
					t.resetBind()
				}
				t.ghv.dropPlayerId(c.id)
			}
		}
	} else {
		c.targets = tg
	}
}

// char.go 8667-8696: Char.computeDamage
func (c *Char) computeDamage(damage float64, kill, absolute bool, atkmul float32, attacker *Char, bounds bool) int32 {
	// Skip further calculations
	if damage == 0 || !absolute && atkmul == 0 {
		return 0
	}
	// Apply attack and defense multipliers
	if !absolute {
		damage *= float64(atkmul) / c.finalDefense
	}
	// In Mugen, an extremely high defense or low attack still results in at least 1 damage. Not true when healing
	if damage > 0 && damage < 1 {
		damage = 1
	}
	// Normally damage cannot exceed the char's remaining life
	if bounds && damage > float64(c.life) {
		damage = float64(c.life)
	}
	// Limit damage if kill is false
	// In Mugen, if a character attacks a char with 0 life and kill = 0, the attack will actually heal 1 point
	// https://github.com/ikemen-engine/Ikemen-GO/issues/1200
	if !kill && damage >= float64(c.life) {
		// If a Mugen character attacks a char with 0 life and kill = 0, the attack will actually heal
		if c.life > 0 || c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
			damage = float64(c.life - 1)
		}
	}
	// Safely convert from float64 back to int32 after all calculations are done
	int := F64toI32(math.Round(damage))
	return int
}

// char.go 9869-9873: Char.addTarget
func (c *Char) addTarget(id int32) {
	if !c.hasTarget(id) {
		c.targets = append(c.targets, id)
	}
}

// char.go 10792-11715: Char.hitResultCheck
func (c *Char) hitResultCheck(getter *Char, proj *Projectile) (hitResult int32) {

	// Player hit check
	hd := &c.hitdef
	attackMul := &c.attackMul
	posDiff := [3]float32{0, 0, 0}
	isProjectile := false

	// Projectile hit check
	if proj != nil {
		hd = &proj.hitdef
		attackMul = &proj.parentAttackMul
		isProjectile = true

		posDiff = [3]float32{
			proj.pos[0] - c.pos[0]*(c.localscl/proj.localscl),
			proj.pos[1] - c.pos[1]*(c.localscl/proj.localscl),
			proj.pos[2] - c.pos[2]*(c.localscl/proj.localscl),
		}
	}

	// If attacking while statetype L
	if isProjectile && c.ss.stateType == ST_L && hd.reversal_attr <= 0 {
		c.hitdef.ltypehit = true
		return 0
	}

	// If using p2stateno but the enemy is already changing states
	if getter.stchtmp && getter.ss.sb.playerNo != hd.statePN {
		if getter.csf(CSF_gethit) {
			if hd.p2stateno >= 0 {
				return 0
			}
		} else if getter.acttmp > 0 {
			return 0
		}
	}

	// If using p1stateno but the char was already hit or is already changing states
	if hd.p1stateno >= 0 && (c.csf(CSF_gethit) || c.stchtmp && c.ss.sb.playerNo != hd.statePN) {
		return 0
	}

	// If getter already hit by a throw
	if getter.csf(CSF_gethit) && getter.ghv.attr&int32(AT_AT) != 0 {
		return 0
	}

	// Check if getter was already being hit. For hitcount tracking
	getterInCombo := (getter.ss.moveType == MT_H || getter.csf(CSF_gethit)) && !getter.ghv.guarded

	// Check if the enemy can guard this attack
	// Unguardable flag also affects projectiles
	// https://github.com/ikemen-engine/Ikemen-GO/issues/2367
	canguard := !c.asf(ASF_unguardable) && getter.scf(SCF_guard) &&
		(!getter.csf(CSF_gethit) || getter.ghv.guarded)

	// Automatically choose high or low in case of auto guard
	if canguard && getter.asf(ASF_autoguard) && getter.acttmp > 0 && !getter.csf(CSF_gethit) {
		highflag := hd.guardflag&int32(HF_H) != 0
		lowflag := hd.guardflag&int32(HF_L) != 0
		if highflag != lowflag {
			if lowflag && getter.ss.stateType == ST_S { // High to low
				getter.ss.changeStateType(ST_C)
			} else if highflag && getter.ss.stateType == ST_C { // Low to high
				getter.ss.changeStateType(ST_S)
			}
		}
	}

	// Default hit type and kill flag to "hit" (1)
	hitResult = 1
	getter.ghv.kill = hd.kill
	// If enemy is guarding the correct way, "hitResult" is set to "guard" (2)
	if canguard {
		// Guardflag checks
		if hd.guardflag&int32(HF_H) != 0 && getter.ss.stateType == ST_S ||
			hd.guardflag&int32(HF_L) != 0 && getter.ss.stateType == ST_C ||
			hd.guardflag&int32(HF_A) != 0 && getter.ss.stateType == ST_A { // Statetype L is left out here
			// Switch kill flag to guard if attempting to guard correctly
			getter.ghv.kill = hd.guard_kill
			// We only switch to guard behavior if the enemy can survive guarding the attack
			if getter.life > getter.computeDamage(float64(hd.guarddamage), hd.guard_kill, false, attackMul[0]*(float32(c.gi().attackBase)/100), c, true) ||
				sys.gsf(GSF_globalnoko) || getter.asf(ASF_noko) || getter.asf(ASF_noguardko) {
				hitResult = 2
			} else {
				getter.ghv.guardko = true
			}
		}
	}

	// If using ReversalDef or hitting with type None, the hitResult is negative
	if hitResult > 0 {
		if hd.reversal_attr > 0 {
			hitResult *= -1
		} else if getter.ss.stateType == ST_A {
			if hd.air_type == HT_None {
				hitResult *= -1
			}
		} else if hd.ground_type == HT_None {
			hitResult *= -1
		}
	}

	// If any previous hit in the current frame will KO the enemy, the following ones will not prevent it
	if getter.ghv.damage >= getter.life {
		getter.ghv.kill = true
	}

	// Check if P2 should change state
	p2s := false
	if !getter.stchtmp || !getter.csf(CSF_gethit) {
		// Check HitOverride
		c.mhv.overridden = false
		for i := 0; i < len(getter.hover); i++ {
			ho := &getter.hover[i]
			// Check timer and attack attributes
			if ho.time == 0 || ho.attr&hd.attr&^int32(ST_MASK) == 0 {
				continue
			}
			// Check SCA attributes
			if isProjectile {
				if ho.attr&hd.attr&int32(ST_MASK) == 0 {
					continue
				}
			} else {
				if ho.attr&int32(c.ss.stateType) == 0 {
					continue
				}
			}
			// Check guardflag
			if ho.guardflag != IErr && (ho.guardflag&hd.guardflag == 0 || c.asf(ASF_unguardable)) {
				continue
			}
			// Check guardflag.not
			if ho.guardflag_not != IErr && (ho.guardflag_not&hd.guardflag != 0 && !c.asf(ASF_unguardable)) {
				continue
			}
			// Miss if using p1stateno or p2stateno and HitOverride together
			// In Mugen, it misses even if the enemy guards // && Abs(hitResult) == 1
			if hd.missonoverride == 1 ||
				(hd.missonoverride == -1 && !isProjectile && (hd.p1stateno >= 0 || hd.p2stateno >= 0)) {
				return 0
			}
			// Set flags
			c.mhv.overridden = true
			if ho.keepState {
				getter.hoverKeepState = true
			}
			// Select this HitOverride slot
			getter.hoverIdx = i
			break
		}

		// Apply HitOverride properties
		if c.mhv.overridden && getter.hoverIdx >= 0 {
			ho := &getter.hover[getter.hoverIdx]
			// Forceair behavior
			if ho.forceair {
				if hitResult > 0 && hd.air_type == HT_None || hitResult < 0 && hd.ground_type == HT_None && hd.air_type != HT_None {
					hitResult *= -1
				}
				if Abs(hitResult) == 1 {
					getter.ss.changeStateType(ST_A)
				}
			}
			// Force behavior to hit, unless ForceGuard is used
			if hitResult > 0 {
				if ho.forceguard {
					hitResult = 2
				} else {
					hitResult = 1
				}
			}
		}

		// Apply P2StateNo
		// In Mugen, an undefined HitOverride stateno still invalidates P2StateNo
		if !c.mhv.overridden {
			if Abs(hitResult) == 1 && hd.p2stateno >= 0 {
				pn := getter.playerNo
				if hd.p2getp1state {
					pn = hd.statePN
				}
				if !hd.KeepState && getter.stateChange1(hd.p2stateno, pn) {
					// In Mugen, using p2stateno forces movetype to H
					// https://github.com/ikemen-engine/Ikemen-GO/issues/2466
					getter.ss.changeMoveType(MT_H)
					getter.setCtrl(false)
					p2s = true
					getter.hoverIdx = -1
				}
			}
		}
	}

	if !isProjectile {
		c.hitdefTargetsBuffer = append(c.hitdefTargetsBuffer, getter.id)
	}

	// Determine if GetHitVars should be updated
	ghvset := !getter.csf(CSF_gethit) || !getter.stchtmp || p2s

	// Variables that are set by default even if Hitdef type is "None"
	// TODO: The fact we need to do this separately hints that our logic isn't quite right
	if ghvset {
		getter.ghv.hitid = hd.id
		getter.ghv.playerno = hd.playerno
		getter.ghv.playerid = hd.playerid
		getter.ghv.teamside = hd.teamside
		getter.ghv.projid = hd.projid
		getter.ghv.keepstate = hd.KeepState
		getter.ghv.groundtype = hd.ground_type
		getter.ghv.airtype = hd.air_type
		if getter.ss.stateType == ST_A {
			getter.ghv._type = getter.ghv.airtype
		} else {
			getter.ghv._type = getter.ghv.groundtype
		}
		if !isProjectile && hd.p1sprpriority != IErr {
			c.sprPriority = hd.p1sprpriority
		}
		getter.sprPriority = hd.p2sprpriority
	}

	// Attacker facing
	byf := c.facing
	if isProjectile {
		byf = proj.facing
	}
	if !isProjectile && hitResult == 1 {
		if hd.p1getp2facing != 0 {
			byf = getter.facing
			if hd.p1getp2facing < 0 {
				byf *= -1
			}
		} else if hd.p1facing < 0 {
			byf *= -1
		}
	}

	// Getter is hit or guards the Hitdef
	if hitResult > 0 {
		// Stop enemy's flagged sounds. In Mugen this only happens with channel 0
		if hitResult == 1 {
			for _, gch := range getter.getOwnChannels(-1) {
				if gch.stopOnGetHit {
					gch.Reset()
					gch.stopOnGetHit = false // Now redundant but still foolproof
				}
			}
		}
		if getter.bindToId == c.id {
			getter.resetBind()
		}
		if hd.KeepState && ghvset {
			getter.ghv.keepstate = hd.KeepState
			if hitResult == 2 {
				getter.ghv.hitshaketime = Max(0, hd.guard_pausetime[1])
			} else {
				getter.ghv.hitshaketime = Max(0, hd.pausetime[1])
			}
		} else if ghvset {
			ghv := &getter.ghv

			// Precompute localcoord conversion factor
			scaleratio := c.localscl / getter.localscl

			// Clear GetHitVars while stacking those that need it
			// Skipping this step makes the test case in #1891 work, but for different reasons than in Mugen
			ghv.selectiveReset(getter)

			ghv.attr = hd.attr
			ghv.guardflag = hd.guardflag
			ghv.hitid = hd.id
			ghv.playerno = hd.playerno
			ghv.playerid = hd.playerid
			ghv.teamside = hd.teamside
			ghv.projid = hd.projid
			ghv.xaccel = hd.xaccel * scaleratio * -byf
			ghv.yaccel = hd.yaccel * scaleratio
			ghv.zaccel = hd.zaccel * scaleratio
			ghv.groundtype = hd.ground_type
			ghv.airtype = hd.air_type
			if hd.forcenofall {
				ghv.fallflag = false
			}
			if getter.ss.stateType == ST_A {
				ghv._type = ghv.airtype
			} else {
				ghv._type = ghv.groundtype
			}
			// If attack is guarded
			if hitResult == 2 {
				ghv.guarded = true
				ghv.hitshaketime = Max(0, hd.guard_pausetime[1])
				ghv.hittime = Max(0, hd.guard_hittime)
				ghv.slidetime = hd.guard_slidetime

				if getter.ss.stateType == ST_A {
					ghv.ctrltime = hd.airguard_ctrltime
					ghv.xvel = hd.airguard_velocity[0] * scaleratio * -byf
					ghv.yvel = hd.airguard_velocity[1] * scaleratio
					ghv.zvel = hd.airguard_velocity[2] * scaleratio
				} else {
					ghv.ctrltime = hd.guard_ctrltime
					ghv.xvel = hd.guard_velocity[0] * scaleratio * -byf
					// Mugen does not accept a Y component for ground guard velocity
					// But since we're adding Z to the other parameters, let's add Y here as well to keep things consistent
					ghv.yvel = hd.guard_velocity[1] * scaleratio
					ghv.zvel = hd.guard_velocity[2] * scaleratio
				}
				ghv.fallflag = false
				ghv.guardcount++
			} else {
				ghv.guarded = false
				ghv.hitshaketime = Max(0, hd.pausetime[1])
				ghv.slidetime = hd.ground_slidetime
				ghv.p2getp1state = hd.p2getp1state
				ghv.forcestand = hd.forcestand != 0
				ghv.forcecrouch = hd.forcecrouch != 0
				getter.fallTime = 0

				if hd.unhittabletime[1] >= 0 {
					getter.unhittableTime = hd.unhittabletime[1]
				}

				// Fall group
				ghv.fall_xvelocity = hd.fall_xvelocity * scaleratio
				ghv.fall_yvelocity = hd.fall_yvelocity * scaleratio
				ghv.fall_zvelocity = hd.fall_zvelocity * scaleratio
				ghv.fall_recover = hd.fall_recover
				ghv.fall_recovertime = hd.fall_recovertime
				ghv.fall_damage = hd.fall_damage
				ghv.fall_kill = hd.fall_kill
				ghv.fall_envshake_time = hd.fall_envshake_time
				ghv.fall_envshake_freq = hd.fall_envshake_freq
				ghv.fall_envshake_ampl = int32(float32(hd.fall_envshake_ampl) * scaleratio)
				ghv.fall_envshake_phase = hd.fall_envshake_phase
				ghv.fall_envshake_mul = hd.fall_envshake_mul
				ghv.fall_envshake_dir = hd.fall_envshake_dir
				if getter.ss.stateType == ST_A {
					ghv.hittime = hd.air_hittime
					// Note: ctrl time is not affected on hit in Mugen
					// This is further proof that gethitvars don't need to be reset above
					ghv.ctrltime = hd.air_hittime
					ghv.xvel = hd.air_velocity[0] * scaleratio * -byf
					ghv.yvel = hd.air_velocity[1] * scaleratio
					ghv.zvel = hd.air_velocity[2] * scaleratio
					ghv.fallflag = ghv.fallflag || hd.air_fall != 0
				} else if getter.ss.stateType == ST_L {
					ghv.hittime = hd.down_hittime
					ghv.ctrltime = hd.down_hittime
					ghv.fallflag = ghv.fallflag || hd.ground_fall
					if getter.pos[1] == 0 {
						ghv.xvel = hd.down_velocity[0] * scaleratio * -byf
						ghv.yvel = hd.down_velocity[1] * scaleratio
						ghv.zvel = hd.down_velocity[2] * scaleratio
						if !hd.down_bounce && ghv.yvel != 0 {
							ghv.fall_xvelocity = float32(math.NaN())
							ghv.fall_yvelocity = 0
							ghv.fall_zvelocity = float32(math.NaN())
						}
					} else {
						ghv.xvel = hd.air_velocity[0] * scaleratio * -byf
						ghv.yvel = hd.air_velocity[1] * scaleratio
						ghv.zvel = hd.air_velocity[2] * scaleratio
					}
				} else {
					ghv.ctrltime = hd.ground_hittime
					ghv.xvel = hd.ground_velocity[0] * scaleratio * -byf
					ghv.yvel = hd.ground_velocity[1] * scaleratio
					ghv.zvel = hd.ground_velocity[2] * scaleratio
					ghv.fallflag = ghv.fallflag || hd.ground_fall
					if ghv.fallflag && ghv.yvel == 0 {
						// Mugen does this as some form of internal workaround
						ghv.yvel = -0.001 * scaleratio
					}
					if ghv.yvel != 0 {
						ghv.hittime = hd.air_hittime
					} else {
						ghv.hittime = hd.ground_hittime
					}
				}
				if ghv.hittime < 0 {
					ghv.hittime = 0
				}
				// This compensates for characters being able to guard one frame sooner in Ikemen than in Mugen
				if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 && ghv.hittime > 0 {
					ghv.hittime += 1
				}
				if getterInCombo {
					ghv.hitcount++
				} else {
					ghv.hitcount = 1
				}
				ghv.down_recover = hd.down_recover
				// Down recovery time
				// When the char is already down this can't normally be increased
				// https://github.com/ikemen-engine/Ikemen-GO/issues/2026
				if hd.down_recovertime < 0 { // Default to char constant
					if ghv.down_recovertime > getter.gi().data.liedown.time || getter.ss.stateType != ST_L {
						ghv.down_recovertime = getter.gi().data.liedown.time
					}
				} else {
					if ghv.down_recovertime > hd.down_recovertime || getter.ss.stateType != ST_L {
						ghv.down_recovertime = hd.down_recovertime
					}
				}
			}
			// Anim reaction types
			ghv.groundanimtype = hd.animtype
			ghv.airanimtype = hd.air_animtype
			ghv.fall_animtype = hd.fall_animtype
			// Determine the actual animation type to use. Must be placed after ghv.yvel and the animtype ghv's
			ghv.animtype = getter.gethitAnimtype()
			// Min, Maxdist and Snap parameters
			// When Snap is defined, Min and Max distances are set to Snap
			byPos := c.pos
			if isProjectile {
				byPos[0] += posDiff[0]
				byPos[1] += posDiff[1]
				byPos[2] += posDiff[2]
			}
			snap := [...]float32{float32(math.NaN()), float32(math.NaN()), float32(math.NaN())}
			// MinDist X
			if !math.IsNaN(float64(hd.mindist[0])) {
				if byf < 0 {
					if getter.pos[0] > byPos[0]-hd.mindist[0] {
						snap[0] = byPos[0] - hd.mindist[0]
					}
				} else {
					if getter.pos[0] < byPos[0]+hd.mindist[0] {
						snap[0] = byPos[0] + hd.mindist[0]
					}
				}
			}
			// MaxDist X
			if !math.IsNaN(float64(hd.maxdist[0])) {
				if byf < 0 {
					if getter.pos[0]*(getter.localscl/c.localscl) < byPos[0]-hd.maxdist[0] {
						snap[0] = byPos[0] - hd.maxdist[0]
					}
				} else {
					if getter.pos[0]*(getter.localscl/c.localscl) > byPos[0]+hd.maxdist[0] {
						snap[0] = byPos[0] + hd.maxdist[0]
					}
				}
			}
			// Min and MaxDist Y
			if hitResult == 1 || getter.ss.stateType == ST_A {
				if !math.IsNaN(float64(hd.mindist[1])) {
					if getter.pos[1]*(getter.localscl/c.localscl) < byPos[1]+hd.mindist[1] {
						snap[1] = byPos[1] + hd.mindist[1]
					}
				}
				if !math.IsNaN(float64(hd.maxdist[1])) {
					if getter.pos[1]*(getter.localscl/c.localscl) > byPos[1]+hd.maxdist[1] {
						snap[1] = byPos[1] + hd.maxdist[1]
					}
				}
			}
			// Min and MaxDist Z
			if !math.IsNaN(float64(hd.mindist[2])) {
				if getter.pos[2]*(getter.localscl/c.localscl) < byPos[2]+hd.mindist[2] {
					snap[2] = byPos[2] + hd.mindist[2]
				}
			}
			if !math.IsNaN(float64(hd.maxdist[2])) {
				if getter.pos[2]*(getter.localscl/c.localscl) > byPos[2]+hd.maxdist[2] {
					snap[2] = byPos[2] + hd.maxdist[2]
				}
			}
			// Save snap offsets
			if !math.IsNaN(float64(snap[0])) {
				ghv.xoff = snap[0]*scaleratio - getter.pos[0]
			}
			if !math.IsNaN(float64(snap[1])) {
				ghv.yoff = snap[1]*scaleratio - getter.pos[1]
			}
			if !math.IsNaN(float64(snap[2])) {
				ghv.zoff = snap[2]*scaleratio - getter.pos[2]
			}
			// Snap time
			if hd.snaptime != 0 && getter.hoverIdx < 0 {
				getter.setBindToId(c, true)
				getter.setBindTime(hd.snaptime + Btoi(hd.snaptime > 0 && !c.pause()))
				getter.bindFacing = 0
				if !math.IsNaN(float64(snap[0])) {
					getter.bindPos[0] = hd.mindist[0] * scaleratio
				} else {
					getter.bindPos[0] = float32(math.NaN())
				}
				if !math.IsNaN(float64(snap[1])) &&
					(hitResult == 1 || getter.ss.stateType == ST_A) {
					getter.bindPos[1] = hd.mindist[1] * scaleratio
				} else {
					getter.bindPos[1] = float32(math.NaN())
				}
				if !math.IsNaN(float64(snap[2])) {
					getter.bindPos[2] = hd.mindist[2] * scaleratio
				} else {
					getter.bindPos[2] = float32(math.NaN())
				}
			} else if getter.bindToId == c.id {
				getter.resetBind()
			}
			// Save other gethitvars that don't directly affect gameplay
			ghv.ground_velocity[0] = hd.ground_velocity[0] * scaleratio * -byf
			ghv.ground_velocity[1] = hd.ground_velocity[1] * scaleratio
			ghv.ground_velocity[2] = hd.ground_velocity[2] * scaleratio
			ghv.air_velocity[0] = hd.air_velocity[0] * scaleratio * -byf
			ghv.air_velocity[1] = hd.air_velocity[1] * scaleratio
			ghv.air_velocity[2] = hd.air_velocity[2] * scaleratio
			ghv.down_velocity[0] = hd.down_velocity[0] * scaleratio * -byf
			ghv.down_velocity[1] = hd.down_velocity[1] * scaleratio
			ghv.down_velocity[2] = hd.down_velocity[2] * scaleratio
			ghv.guard_velocity[0] = hd.guard_velocity[0] * scaleratio * -byf
			ghv.guard_velocity[1] = hd.guard_velocity[1] * scaleratio
			ghv.guard_velocity[2] = hd.guard_velocity[2] * scaleratio
			ghv.airguard_velocity[0] = hd.airguard_velocity[0] * scaleratio * -byf
			ghv.airguard_velocity[1] = hd.airguard_velocity[1] * scaleratio
			ghv.airguard_velocity[2] = hd.airguard_velocity[2] * scaleratio
			ghv.priority = hd.priority
		}
		// Hitting the enemy allows them to briefly move during a pause
		if sys.supertime > 0 {
			getter.superMovetime = Max(getter.superMovetime, getter.ghv.hitshaketime)
		} else if sys.pausetime > 0 {
			getter.pauseMovetime = Max(getter.pauseMovetime, getter.ghv.hitshaketime)
		}
		if !p2s && !getter.csf(CSF_gethit) {
			getter.stchtmp = false
		}
		// Flag enemy as getting hit
		getter.setCSF(CSF_gethit)
		getter.ghv.frame = true

		// P2 Friction
		getter.ghv.standfriction = hd.StandFriction
		getter.ghv.crouchfriction = hd.CrouchFriction

		// In Mugen, having any HitOverride active allows GetHitVar Damage to exceed the remaining life
		bnd := true
		for _, ho := range getter.hover {
			if ho.time != 0 {
				bnd = false
				break
			}
		}
		// Damage on hit
		if hitResult == 1 {
			// Life
			if !getter.asf(ASF_nohitdamage) {
				getter.ghv.damage += getter.computeDamage(float64(hd.hitdamage), getter.ghv.kill, false, attackMul[0]*(float32(c.gi().attackBase)/100), c, bnd)
			}
			// Red life
			if !getter.asf(ASF_noredlifedamage) {
				getter.ghv.redlife += getter.computeDamage(float64(hd.hitredlife), true, false, attackMul[1]*(float32(c.gi().attackBase)/100), c, bnd)
			}
			// Dizzy points
			if !getter.asf(ASF_nodizzypointsdamage) && !getter.scf(SCF_dizzy) {
				getter.ghv.dizzypoints += getter.computeDamage(float64(hd.dizzypoints), true, false, attackMul[2]*(float32(c.gi().attackBase)/100), c, false)
			}
		}
		// Damage on guard
		if hitResult == 2 {
			// Life
			if !getter.asf(ASF_noguarddamage) {
				getter.ghv.damage += getter.computeDamage(float64(hd.guarddamage), getter.ghv.kill, false, attackMul[0]*(float32(c.gi().attackBase)/100), c, bnd)
			}
			// Red life
			if !getter.asf(ASF_noredlifedamage) {
				getter.ghv.redlife += getter.computeDamage(float64(hd.guardredlife), true, false, attackMul[1]*(float32(c.gi().attackBase)/100), c, bnd)
			}
			// Guard points
			if !getter.asf(ASF_noguardpointsdamage) {
				getter.ghv.guardpoints += getter.computeDamage(float64(hd.guardpoints), true, false, attackMul[3]*(float32(c.gi().attackBase)/100), c, false)
			}
		}
		// Save absolute values
		// These do not affect the player and are only used in GetHitVar
		getter.ghv.hitpower += hd.hitgivepower
		getter.ghv.guardpower += hd.guardgivepower
		getter.ghv.hitdamage += getter.computeDamage(float64(hd.hitdamage), true, false, attackMul[0]*(float32(c.gi().attackBase)/100), c, false)
		getter.ghv.guarddamage += getter.computeDamage(float64(hd.guarddamage), true, false, attackMul[0]*(float32(c.gi().attackBase)/100), c, false)
		getter.ghv.hitredlife += getter.computeDamage(float64(hd.hitredlife), true, false, attackMul[1]*(float32(c.gi().attackBase)/100), c, false)
		getter.ghv.guardredlife += getter.computeDamage(float64(hd.guardredlife), true, false, attackMul[1]*(float32(c.gi().attackBase)/100), c, false)

		// Hit behavior on KO
		if ghvset && getter.ghv.damage >= getter.life {
			if getter.ghv.kill || !getter.alive() {
				// Set fall behavior
				if !getter.asf(ASF_nokofall) {
					getter.ghv.fallflag = true
					getter.ghv.animtype = getter.gethitAnimtype() // Update to fall anim type
				}
				// Add extra velocity
				if getter.kovelocity && !getter.asf(ASF_nokovelocity) {
					startx := getter.ghv.xvel
					starty := getter.ghv.yvel
					if getter.ss.stateType == ST_A {
						if getter.ghv.xvel != 0 {
							getter.ghv.xvel += getter.gi().velocity.air.gethit.ko.add[0] * Sign(getter.ghv.xvel) * -1
						}
						if getter.ghv.yvel <= 0 {
							getter.ghv.yvel += getter.gi().velocity.air.gethit.ko.add[1]
							if getter.ghv.yvel > getter.gi().velocity.air.gethit.ko.ymin {
								getter.ghv.yvel = getter.gi().velocity.air.gethit.ko.ymin
							}
						}
					} else if getter.ss.stateType != ST_L {
						if getter.ghv.yvel == 0 {
							getter.ghv.xvel *= getter.gi().velocity.ground.gethit.ko.xmul
						}
						if getter.ghv.xvel != 0 {
							getter.ghv.xvel += getter.gi().velocity.ground.gethit.ko.add[0] * Sign(getter.ghv.xvel) * -1
						}
						if getter.ghv.yvel <= 0 {
							getter.ghv.yvel += getter.gi().velocity.ground.gethit.ko.add[1]
							if getter.ghv.yvel > getter.gi().velocity.ground.gethit.ko.ymin {
								getter.ghv.yvel = getter.gi().velocity.ground.gethit.ko.ymin
							}
						}
					}
					// Save difference to xveladd and yveladd
					// Not particularly useful, but it's a trigger that was documented in Mugen and did not work
					getter.ghv.xveladd = getter.ghv.xvel - startx
					getter.ghv.yveladd = getter.ghv.yvel - starty
				}
			} else {
				getter.ghv.damage = getter.life - 1
			}
		}
	}

	// Power management
	if hitResult > 0 {
		if Abs(hitResult) == 1 {
			c.mhv.power += hd.hitgetpower
			if getter.isPlayerType() {
				getter.ghv.power += hd.hitgivepower
			}
		} else {
			c.mhv.power += hd.guardgetpower
			if getter.isPlayerType() {
				getter.ghv.power += hd.guardgivepower
			}
		}
	}

	// Counter hit flag
	if hitResult == 1 {
		c.counterHit = getter.ss.moveType == MT_A
	}

	// Score and combo counters
	// ReversalDef can also add to them
	if Abs(hitResult) == 1 {
		if (ghvset || getter.csf(CSF_gethit)) && getter.hoverIdx < 0 &&
			!(c.hitdef.air_type == HT_None && getter.ss.stateType == ST_A || getter.ss.stateType != ST_A && c.hitdef.ground_type == HT_None) {
			getter.receivedHits += hd.numhits
			sys.fightScreen.addComboHits(hd.teamside, hd.numhits)
		}
		if !math.IsNaN(float64(hd.score[0])) && !c.asf(ASF_noscore) {
			c.scoreAdd(hd.score[0])
			getter.ghv.score = hd.score[0] // TODO: The gethitvar refers to the enemy's score, which is counterintuitive
		}
		if getter.isPlayerType() {
			if !math.IsNaN(float64(hd.score[1])) && !getter.asf(ASF_noscore) {
				getter.scoreAdd(hd.score[1])
			}
		}
	}

	// Hitspark creation function
	// This used to be called only when a hitspark is actually created, but with the addition of the MoveHitVar trigger it became useful to save the offset at all times
	hitspark := func(p1, p2 *Char, animNo int32, ffx string, sparkangle float32, sparkscale [2]float32) {
		// This is mostly for offset in projectiles
		off := posDiff

		// Get reference position
		if !isProjectile {
			off[0] = p2.pos[0]*p2.localscl - p1.pos[0]*p1.localscl
			if (p1.facing < 0) != (p2.facing < 0) {
				off[0] += p2.facing * p2.sizeWidth[0] * p2.localscl
			} else {
				off[0] -= p2.facing * p2.sizeWidth[1] * p2.localscl
			}
			off[2] = p2.pos[2]*p2.localscl - p1.pos[2]*p1.localscl
		}
		off[0] *= p1.facing

		// Apply sparkxy
		if isProjectile {
			off[0] *= c.localscl
			off[1] *= c.localscl
			off[2] *= c.localscl
			off[0] += hd.sparkxy[0] * proj.facing * p1.facing * c.localscl
		} else {
			off[0] -= hd.sparkxy[0] * c.localscl
		}
		off[1] += hd.sparkxy[1] * c.localscl

		// Reversaldef spark (?)
		if c.id != p1.id {
			off[1] += p1.hitdef.sparkxy[1] * c.localscl
		}

		// Convert offset back to character's coordinate space
		for i := range off {
			off[i] /= c.localscl
		}

		// Save hitspark position to MoveHitVar
		if !isProjectile {
			c.mhv.sparkxy[0] = off[0]
			c.mhv.sparkxy[1] = off[1]
		}

		if animNo >= 0 {
			if e, i := c.spawnExplod(); e != nil {
				//e.anim = c.getAnim(animNo, ffx)
				e.animNo = animNo
				e.anim_ffx = ffx
				e.layerno = 1 // e.ontop = true
				e.sprpriority = math.MinInt32
				e.ownpal = true
				e.postype = PT_P1
				e.relativePos = [3]float32{off[0], off[1], off[2]}
				e.supermovetime = -1
				e.pausemovetime = -1
				e.scale = [2]float32{sparkscale[0], sparkscale[1]}
				//e.localscl = 1
				//if ffx == "" || ffx == "s" {
				//	e.scale = [2]float32{c.localscl * sparkscale[0], c.localscl * sparkscale[1]}
				//} else if e.anim != nil {
				//	e.anim.start_scale[0] *= c.localscl * sparkscale[0]
				//	e.anim.start_scale[1] *= c.localscl * sparkscale[1]
				//}
				e.setPos(p1)
				e.anglerot[0] = sparkangle
				c.commitExplod(i)
			}
		}
	}

	// Play hit sounds and sparks
	if Abs(hitResult) == 1 {
		if hd.reversal_attr > 0 {
			hitspark(getter, c, hd.sparkno, hd.sparkno_ffx, hd.sparkangle, hd.sparkscale)
		} else {
			hitspark(c, getter, hd.sparkno, hd.sparkno_ffx, hd.sparkangle, hd.sparkscale)
		}
		if hd.hitsound[0] >= 0 && hd.hitsound[1] >= 0 {
			params := newPlaySndParams()
			params.ffx = hd.hitsound_ffx
			params.group = hd.hitsound[0]
			params.number = hd.hitsound[1]
			params.channel = hd.hitsound_channel
			params.localScale = getter.localscl
			params.xPos = &getter.pos[0]
			params.log = true
			c.playSound(params)
		}
	} else {
		if hd.reversal_attr > 0 {
			hitspark(getter, c, hd.guard_sparkno, hd.guard_sparkno_ffx, hd.guard_sparkangle, hd.guard_sparkscale)
		} else {
			hitspark(c, getter, hd.guard_sparkno, hd.guard_sparkno_ffx, hd.guard_sparkangle, hd.guard_sparkscale)
		}
		if hd.guardsound[0] >= 0 && hd.guardsound[1] >= 0 {
			params := newPlaySndParams()
			params.ffx = hd.guardsound_ffx
			params.group = hd.guardsound[0]
			params.number = hd.guardsound[1]
			params.channel = hd.guardsound_channel
			params.localScale = getter.localscl
			params.xPos = &getter.pos[0]
			params.log = true
			c.playSound(params)
		}
	}

	if getter.hoverIdx < 0 {
		// HitOnce drops all targets except the current one
		if !isProjectile && hd.hitonce > 0 {
			c.targetDrop(-1, getter.id, true)
		}

		// Juggle points inheriting
		if c.helperIndex != 0 && c.inheritJuggle != 0 {
			// Update parent's or root's target list and juggle points
			sendJuggle := func(origin *Char) {
				origin.addTarget(getter.id)
				jg := origin.gi().data.airjuggle
				for _, v := range getter.ghv.targetedBy {
					if len(v) >= 2 && (v[0] == origin.id || v[0] == c.id) && v[1] < jg {
						jg = v[1]
					}
				}
				getter.ghv.dropPlayerId(origin.id)
				getter.ghv.targetedBy = append(getter.ghv.targetedBy, [...]int32{origin.id, jg - c.juggle})
			}
			if c.inheritJuggle == 1 && c.parent(false) != nil {
				sendJuggle(c.parent(false))
			} else if c.inheritJuggle == 2 && c.root(false) != nil {
				sendJuggle(c.root(false))
			}
		}

		// Add players to each other's lists
		c.addTarget(getter.id)
		getter.ghv.addId(c.id, c.gi().data.airjuggle)
	}

	// If not setting GetHitVars then the rest is skipped
	if !ghvset {
		return
	}

	getter.p1facing = 0
	invertXvel := func(byf float32) {
		if !isProjectile {
			if c.p1facing != 0 {
				byf = c.p1facing
			} else {
				byf = c.facing
			}
		}
		// Flip low and high hit animations when hitting enemy from behind
		if (getter.facing < 0) == (byf < 0) {
			if getter.ghv.groundtype == 1 || getter.ghv.groundtype == 2 {
				getter.ghv.groundtype += 3 - getter.ghv.groundtype*2
			}
			if getter.ghv.airtype == 1 || getter.ghv.airtype == 2 {
				getter.ghv.airtype += 3 - getter.ghv.airtype*2
			}
		}
	}
	if getter.hoverIdx >= 0 {
		invertXvel(byf)
		return
	}

	// On hit, reversal or type None
	if Abs(hitResult) == 1 {
		if !isProjectile && (hd.p1getp2facing != 0 || hd.p1facing < 0) &&
			c.facing != byf {
			c.p1facing = byf
		}
		if hd.p2facing < 0 {
			getter.p1facing = byf
		} else if hd.p2facing > 0 {
			getter.p1facing = -byf
		}
		if getter.p1facing == getter.facing {
			getter.p1facing = 0
		}
		getter.ghv.facing = hd.p2facing
		if hd.p1stateno >= 0 && c.stateChange1(hd.p1stateno, hd.statePN) {
			c.setCtrl(false)
		}
		// Juggle points are subtracted if the target was falling either before or after the hit
		// https://github.com/ikemen-engine/Ikemen-GO/issues/2287
		if getter.prevfallflag || getter.ghv.fallflag {
			if !c.asf(ASF_nojugglecheck) {
				jug := &getter.ghv.targetedBy[len(getter.ghv.targetedBy)-1][1]
				if isProjectile {
					*jug -= hd.air_juggle
				} else {
					*jug -= c.juggle
				}
			}
			// Juggle cost is reset regardless of NoJuggleCheck
			// https://github.com/ikemen-engine/Ikemen-GO/issues/1905
			if !isProjectile {
				c.juggle = 0
			}
		}
		// Apply PalFX to target
		if hd.palfx.time > 0 && getter.palfx != nil {
			getter.palfx.clearWithNeg(true)
			getter.palfx.PalFXDef = hd.palfx
		}
		// Apply EnvShake
		if hd.envshake_time > 0 {
			sys.envShake.time = hd.envshake_time
			sys.envShake.freq = hd.envshake_freq
			sys.envShake.phase = hd.envshake_phase
			sys.envShake.ampl = float32(int32(float32(hd.envshake_ampl) * c.localscl)) // Truncated
			sys.envShake.mul = hd.envshake_mul
			sys.envShake.dir = hd.envshake_dir
			sys.envShake.diradd = 0
			sys.envShake.decay = 1.0
			sys.envShake.setDefaultPhase()
			sys.envShake.restart()
		}
		// Cornerpush on hit
		// In Mugen it is only set if the enemy is already in the corner before the hit
		// In Ikemen it is set regardless, with corner distance being checked later
		if hitResult > 0 && !isProjectile && getter.isPlayerType() {
			switch getter.ss.stateType {
			case ST_S, ST_C:
				c.mhv.cornerpush_veloff = hd.ground_cornerpush_veloff * c.facing
			case ST_A:
				c.mhv.cornerpush_veloff = hd.air_cornerpush_veloff * c.facing
			case ST_L:
				c.mhv.cornerpush_veloff = hd.down_cornerpush_veloff * c.facing
			}
		}
	}
	// Cornerpush on block
	if hitResult == 2 && !isProjectile && getter.isPlayerType() {
		switch getter.ss.stateType {
		case ST_S, ST_C:
			c.mhv.cornerpush_veloff = hd.guard_cornerpush_veloff * c.facing
		case ST_A:
			c.mhv.cornerpush_veloff = hd.airguard_cornerpush_veloff * c.facing
		}
	}
	invertXvel(byf)
	return
}

