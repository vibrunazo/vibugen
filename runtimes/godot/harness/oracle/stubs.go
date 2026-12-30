package main

// What the copied IKEMEN GO code reaches outside itself, as small as it can be, written for vibugen. Each stub and why
// it cannot change an output the harness compares, or which case field varies it where it can, is listed in
// runtimes/godot/README.md ("Stubs").

// UndefinedFormatter: ToAny's return for an undefined value (only for printing).
type UndefinedFormatter struct{}

// OpCode: only rangeCheck's four range opcodes are compared, by identity.
type OpCode byte

const (
	OC_range_ii OpCode = iota
	OC_range_ie
	OC_range_ei
	OC_range_ee
)

// BytecodeExp: the operators are methods of it and take no state from it.
type BytecodeExp struct{}

type cgiVersions struct {
	ikemenver [3]uint16
	mugenver  [2]uint16
	name      string                  // only Command.ApplyBackwardCompatibility's printed warning reads it
	states    map[int32]StateBytecode // the hit, change and gethit cases set it: a change of state
}

type System struct {
	vgOwners         bool // chars holds each player at its number, and a state's owner is found there (stateOwner)
	changeStateNest  int32
	ignoreMostErrors bool // true: the log is not written

	cgi        [4]cgiVersions
	charList   CharList
	chars      [][]*Char
	supertime  int32
	xmin, xmax float32
	zmin, zmax float32
	randseed   int32 // the hit cases set it: the generator Rand draws from (a trade of two throws)
	stage      stageStub
	// the explods' (stubs_explod.go)
	explods         [][]*Explod
	projs           [][]*Projectile
	explodDrawOrder []*Explod
	spriteList      DrawList
	matchTime       int32
	frameSkip       bool
	vgCommon        map[int32]vgAction   // the common actions
	vgActions       []map[int32]vgAction // each player's
	gameWidth       float32              // system.go 68
	cfg             struct {
		Input   struct{ SOCDResolution int } // each command case sets it, 0 to 4
		Options struct {
			Team       struct{ PowerShare, LifeShare bool }
			Simul, Tag struct{ LoseOnKO bool }
		}
		Config struct {
			ZoomActive    bool // each camera case sets it
			ExplodMax     int
			ProjectileMax int
			AfterImageMax int32 // 128, as defaultConfig.ini sets it: the image cases set it
		}
	}
	intro        int32   // the power cases set it, above or below 0
	maxPowerMode bool    // off, as the pin runs
	brightness   float32 // each blend case sets it
	allPalFX     *PalFX  // each palfx case sets it
	// the camera's (stubs_camera.go): each camera case sets them
	cam                     Camera
	gameHeight, heightScale float32
	turbo                   float32
	specialFlag             GlobalSpecialFlag
	logicSpeed              int32
	// the pauses: the pause cases set them, and the own group's hit cases and the corner push's the first of each
	pausetime                              int32
	supertimebuffer, pausetimebuffer       int32
	superplayerno, pauseplayerno           int
	superendcmdbuftime, pauseendcmdbuftime int32
	firstAttack                            [3]int // written, never compared
	// the hit's result reads these
	envShake        EnvShake
	bgPalFX         *PalFX
	afterImageCount [3]int32
	fightScreen     fightScreenStub
	workingState    *workingStateStub
	// the KO's (stubs_ko.go): each ko case sets them
	curRoundTime, draws int32
	maxDraws, numSimul  [2]int32
	finishType          FinishType
	winTeam             int
	winType, winTrigger [2]WinType
	effectiveLoss       [2]bool
	lastHitter          [2]int
	tmode               [2]TeamMode
	aiLevel             [MaxSimul * 2]float32
}

var sys System

// printBytecodeError prints in IKEMEN GO; nothing compared reads it.
func (s *System) printBytecodeError(string) {}
