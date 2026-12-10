// The start-up of a headless IKEMEN GO, for spike S2. Adapted from IKEMEN GO v1.0.0's realMain (main.go) and
// System.init (system.go), under IKEMEN GO's MIT licence: the same steps, without the window, the GPU and the
// audio device.

package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gopxl/beep/v2"
	lua "github.com/yuin/gopher-lua"
)

func s2Main() {
	defer func() {
		if r := recover(); r != nil {
			handlePanic(r)
		}
	}()
	if sys.baseDir == "" {
		sys.baseDir = "./"
	}
	permission := os.FileMode(0755) | os.ModeSticky
	os.MkdirAll(filepath.Join(sys.baseDir, "save/replays"), permission)
	os.MkdirAll(filepath.Join(sys.baseDir, "save/logs"), permission)
	processCommandLine()
	if sys.cmdFlags == nil {
		sys.cmdFlags = make(map[string]string)
	}
	if _, ok := sys.cmdFlags["-stats"]; !ok {
		sys.cmdFlags["-stats"] = filepath.Join(sys.baseDir, "save/stats.json")
	}
	if _, err := os.ReadFile(sys.cmdFlags["-stats"]); err != nil {
		f, err := os.Create(sys.cmdFlags["-stats"])
		chk(err)
		f.Write([]byte("{}"))
		chk(f.Close())
	}
	initLUTs()
	configPath := "save/config.ini"
	if val, ok := sys.cmdFlags["-config"]; ok {
		configPath = val
	}
	cfg, err := loadConfig(configPath)
	if err != nil {
		panic(err)
	}
	sys.cfg = *cfg
	sys.luaLState = s2Init(&sys, int32(sys.gameWidth), int32(sys.gameHeight))
	if err := sys.luaLState.DoFile(sys.cfg.Config.System); err != nil {
		if strings.Contains(err.Error(), "<game end>") {
			handleExit()
			return
		}
		panic(err)
	}
	handleExit()
}

// s2Init is System.init without the window, the renderer, the shaders, the window icon and the console.
func s2Init(s *System, w, h int32) *lua.LState {
	s.setGameSize(w, h)
	for i := range sys.cgi {
		sys.cgi[i].palInfo = make(map[int]PalInfo)
	}
	gfx, gfxFont = &s2Renderer{}, &s2Font{}
	s.window = &Window{}
	gfx.Init()
	gfxFont.Init(gfx)
	gfx.BeginFrame(false)

	speaker = &SDLSpeaker{} // every method of it returns at once in this cut
	speaker.Init(beep.SampleRate(sys.cfg.Sound.SampleRate), audioOutLen)
	speaker.Play(NewNormalizer(s.soundMixer))
	speaker.Play(s.videoMixer)
	l := lua.NewState()
	l.Options.IncludeGoStackTrace = true
	l.OpenLibs()
	s.resetRemapInput()
	for i := range s.stringPool {
		s.stringPool[i] = *NewStringPool()
	}
	s.clsnSpr = *newSprite()
	s.clsnSpr.Size, s.clsnSpr.Pal = [...]uint16{1, 1}, make([]uint32, 256)
	s.clsnSpr.SetPxl([]byte{0})
	whitepal := make([]uint32, 256)
	for i := 1; i < 256; i++ {
		whitepal[i] = 0xffffffff
	}
	s.whitePalTex = gfx.newPaletteTexture()
	s.whitePalTex.SetData(Pal32ToBytes(whitepal))
	systemScriptInit(l)
	l.SetGlobal("vgObserve", l.NewFunction(vgObserveLua))
	s.shortcutScripts = make(map[ShortcutKey]*ShortcutScript)
	s.shaderRefCount = make(map[string]int)
	return l
}
