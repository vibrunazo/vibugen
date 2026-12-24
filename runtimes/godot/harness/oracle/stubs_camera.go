package main

// What the copied camera code (ikemen_camera.go) reaches outside itself, as small as it can be, written for vibugen.
// Each stub and why it cannot change an output the harness compares, or which case field varies it where it can, is
// listed in runtimes/godot/README.md ("Stubs").

// The stage's fields the camera reads: each camera case sets them (Stage in stage.go has many more, none read here).
type stageStub struct {
	autoturn                bool // the near cases set it on: vibugen's stage writes autoturn
	screenleft, screenright int32
	localscl                float32
	leftbound, rightbound   float32
	bga                     struct{ offset [2]float32 }
	stageCamera             stageCamera
}

type GlobalSpecialFlag uint32

const (
	GSF_camerafreeze GlobalSpecialFlag = 1 << iota
	GSF_nokosnd                        // the ko cases set it
	GSF_globalnoko                     // the hit's result reads it: AssertSpecial's global flags are refused, so never set
	GSF_nokoslow                       // the pause cases set these: the two that last through a pause, and two that do not
	GSF_timerfreeze
	GSF_intro
	GSF_roundnotover
)

func (s *System) gsf(gsf GlobalSpecialFlag) bool { return s.specialFlag&gsf != 0 }

// debugPaused: the debug pause is a key the replays never press.
func (s *System) debugPaused() bool { return false }

// gameLogicSpeed: 60 plus the configured game speed (system.go 4424-4428); a case sets it.
func (s *System) gameLogicSpeed() int32 { return s.logicSpeed }

// tickNextFrame and tickInterpolation: at normal speed every frame is a tick frame, and the interpolation is 1; in a
// KO's slow motion a tick is several frames, and an interp or an explod case sets how far into it the frame is, and an
// explod case whether it begins or ends its tick (system.go 2601-2613).
func (s *System) tickNextFrame() bool        { return vgEnds }
func (s *System) tickFrame() bool            { return vgBegins }
func (s *System) tickInterpolation() float32 { return vgInterpolation }

var (
	vgInterpolation  float32 = 1
	vgBegins, vgEnds         = true, true // an explod case's frame sets them
)
