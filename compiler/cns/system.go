package main

import (
	"errors"
	//"log"
	//glfont "github.com/ikemen-engine/glfont"
)

const (
	MaxSimul        = 4
	MaxAttachedChar = 4
	MaxPlayerNo     = MaxSimul*2 + MaxAttachedChar
)

// The variables placed in this struct will be saved/loaded automatically by game states
// Note: Still need to deep copy pointers etc like usual
// TODO: Testing the changes and cleaning up
type SystemStateVars struct {
	gameEnd, frameSkip bool
	tickCount          int
}

// sys
// The only instance of a System struct.
// Do not create more than 1.
var sys = System{

	//soundChannels: newSoundChannels(16), // Lazy allocation in Request()

	ffx: make(map[string]*FightFx),
	//ffxRegexp:         "^(f)|^(s)|^(go)", // https://github.com/ikemen-engine/Ikemen-GO/issues/1620

	loader:           *newLoader(),
	ignoreMostErrors: true,

	mainThreadTask: make(chan func(), 65536),

	// TODO: We probably shouldn't rely on this being initialized to 1

	SystemStateVars: SystemStateVars{},
}

type TeamMode int32

const (
	TM_Single TeamMode = iota
	TM_Simul
	TM_Turns
	TM_Tag
	TM_LAST = TM_Tag
)

// System struct, holds most of the data that is accessed globally through the program.
type System struct {
	SystemStateVars

	fightScreen      FightScreen
	motif            Motif
	cfg              Config
	ffx              map[string]*FightFx
	loader           Loader
	chars            [MaxPlayerNo][]*Char
	cgi              [MaxPlayerNo]CharGlobalInfo
	ignoreMostErrors bool
	stringPool       [MaxPlayerNo]StringPool
	workingChar      *Char // Char currently running its states
	stage            *Stage
	mainThreadTask   chan func()

	consoleText []string

	// UI repeat guard: avoid firing the same token multiple times in the same frame

}

func (s *System) runMainThreadTask() {
	for {
		select {
		case f := <-s.mainThreadTask:
			f()
		default:
			return
		}
	}
}

/*
func (s *System) anyHardButton() bool {
	for _, kc := range s.keyConfig {
		if kc.a() || kc.b() || kc.c() || kc.x() || kc.y() || kc.z() {
			return true
		}
	}
	for _, kc := range s.joystickConfig {
		if kc.a() || kc.b() || kc.c() || kc.x() || kc.y() || kc.z() {
			return true
		}
	}
	return false
}
*/

func (s *System) appendToConsole(str string) {
	s.consoleText = append(s.consoleText, str)
	if len(s.consoleText) > s.cfg.Debug.ConsoleRows {
		s.consoleText = s.consoleText[len(s.consoleText)-s.cfg.Debug.ConsoleRows:]
	}
}

// Print an error directly from bytecode.go
// Printing from char.go is preferable, but not always possible
// Most of them come from invalid math operations
func (s *System) printBytecodeError(str string) {
	if s.loader.state == LS_Complete && s.workingChar != nil {
		// Print during matches
		s.appendToConsole(sys.workingChar.warn() + str)
	} else if !sys.ignoreMostErrors {
		// Print outside matches (compiling)
		LogMessage(str)
	}
}

/*
// This is never called
func (s *System) posReset() {
	for _, p := range s.chars {
		if len(p) > 0 {
			p[0].posReset()
		}
	}
}
*/

type LoaderState int32

const (
	LS_NotYet LoaderState = iota
	LS_Loading
	LS_Complete
	LS_Error
	LS_Cancel
)

// Returned by heavy loaders (notably SFF parsing) to signal cooperative cancellation.
var ErrLoadingCanceled = errors.New("loading canceled")

type Loader struct {
	state    LoaderState
	cancelCh chan struct{}
}

func newLoader() *Loader {
	return &Loader{state: LS_NotYet}
}

func (l *Loader) cancelRequested() bool {
	if l.cancelCh == nil {
		return false
	}
	select {
	case <-l.cancelCh:
		return true
	default:
		return false
	}
}

/*
func (l *Loader) loadPlayerChar(pn int) int {
	return l.loadCharacter(pn, false)
}

func (l *Loader) loadAttachedChar(pn int) int {
	return l.loadCharacter(pn, true)
}
*/
