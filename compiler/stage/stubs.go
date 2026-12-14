//go:build go1.22

package stage

// What the copied loading code (ikemen_stage.go) reaches outside itself, as small as it can be, written for vibugen.
// The Stage holds the fields the copies set; those the camera and the bounds do not read are kept only so that the
// copies compile unchanged (newStage's drawing, music and shadow fields).

import (
	"io"
	"os"
)

type Stage struct {
	def                     string
	leftbound, rightbound   float32
	topbound, botbound      float32
	screenleft, screenright int32
	zoffsetlink             int32
	autoturn, resetbg       bool
	hires                   bool
	localscl                float32
	scale                   [2]float32
	stageCamera             stageCamera
	music                   Music
	bgmratio                float32
	bgmtrigger              int32
	constants               map[string]float32
	partnerspacing          int32
	sdw                     struct {
		intensity, color       int32
		xscale, ydelta, yscale float32
	}
	reflection struct {
		color                  int32
		xscale, ydelta, yscale float32
	}
	p          [8]struct{ startx, starty, startz, facing int32 }
	stageprops StageProps
}

// Music, StageProps, newStageProps: the stage's music and drawing properties, which nothing here reads.
type Music map[string]string
type StageProps struct{}

func newStageProps() StageProps { return StageProps{} }

func (s *Stage) warn() string { return "" }

// sys: the system's fields the copies read. gameWidth is the game's (Load's argument); the configuration's language
// and debug zoom options are IKEMEN GO's defaults (defaultConfig.ini: Language en, the Force options off), as the pin
// keeps them; LegacyZoomMin and Max are newCamera's (camera.go 103-109).
type system struct {
	gameWidth float32
	cfg       struct {
		Config struct{ Language string }
		Debug  struct {
			ForceStageZoomin, ForceStageZoomout float32
			ForceStageAutoZoom                  bool
		}
	}
	cam struct{ LegacyZoomMin, LegacyZoomMax float32 }
}

var sys system

// appendToConsole and LogMessage print warnings in IKEMEN GO; nothing here keeps them.
func (s *system) appendToConsole(string) {}
func LogMessage(string, ...interface{})  {}

type Error string

func (e Error) Error() string { return string(e) }

const (
	IMax = int32(^uint32(0) >> 1)
	IErr = ^IMax
)

// OpenFile: IKEMEN GO's opens a file or a file in a zip; a stage here is a plain file.
func OpenFile(name string) (io.ReadCloser, error) { return os.Open(name) }
