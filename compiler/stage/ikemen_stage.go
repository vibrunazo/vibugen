// Copied verbatim from IKEMEN GO v1.0.0, src/camera.go, src/common.go and src/stage.go, at the lines named before
// each part, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file): the part of loading a stage that
// gives the camera and the screen bounds their numbers. A part copied from inside a function sits in a function
// written for vibugen, and ends at the line "// end of copy". The harness's verbatim test checks every part
// (runtimes/godot/harness/oracle, TestVerbatim).

package stage

import (
	"fmt"
	"io"
	"math"
	"strings"
	"unicode"
)

// camera.go 5-78
type stageCamera struct {
	startx                  int32
	starty                  int32
	boundleft               int32
	boundright              int32
	boundhigh               int32
	boundlow                int32
	verticalfollow          float32
	floortension            int32
	tensionhigh             int32
	tensionlow              int32
	lowestcap               bool
	tension                 int32
	tensionvel              float32
	overdrawhigh            int32 // TODO: not implemented
	overdrawlow             int32
	cuthigh                 int32
	cutlow                  int32
	localcoord              [2]int32
	localscl                float32
	zoffset                 int32
	ztopscale               float32
	zbotscale               float32
	depthtoscreen           float32
	topz                    float32
	botz                    float32
	startzoom               float32
	zoomin                  float32
	zoomout                 float32
	ytensionenable          bool
	autocenter              bool
	zoomanchor              bool
	boundhighzoomdelta      float32
	verticalfollowzoomdelta float32
	zoomindelay             float32
	zoomindelaytime         float32
	zoominspeed             float32
	zoomoutspeed            float32
	yscrollspeed            float32
	fov                     float32
	yshift                  float32
	far                     float32
	near                    float32
	aspectcorrection        float32
	zoomanchorcorrection    float32
	ywithoutbound           float32
	highest                 float32
	prevHighest             float32
	lowest                  float32
	prevLowest              float32
	leftest                 float32
	prevLeftest             float32
	rightest                float32
	prevRightest            float32
	leftestvel              float32
	rightestvel             float32
	snapToTarget            bool
	maxRight                float32
	minLeft                 float32
	autoZoom                bool
}

func newStageCamera() *stageCamera {
	return &stageCamera{verticalfollow: 0.2, tensionvel: 1, tension: 50,
		cuthigh: 0, cutlow: math.MinInt32,
		localcoord: [2]int32{320, 240},
		localscl:   sys.gameWidth / 320,
		topz:       0, botz: 0, ztopscale: 1, zbotscale: 1, depthtoscreen: 1,
		startzoom: 1, zoomin: 1, zoomout: 1,
		ytensionenable: false, tensionhigh: 0, tensionlow: 0,
		fov: 40, yshift: 0, far: 10000, near: 0.1,
		zoomindelay: 0, zoominspeed: 1, zoomoutspeed: 1, yscrollspeed: 1,
		boundhighzoomdelta: 0, verticalfollowzoomdelta: 0}
}

// common.go 174-203
func Atoi(str string) int32 {
	var n int64
	str = strings.TrimSpace(str)
	if len(str) > 0 {
		var a string
		if str[0] == '-' || str[0] == '+' {
			a = str[1:]
		} else {
			a = str
		}
		for i := range a {
			if a[i] < '0' || '9' < a[i] {
				break
			}
			n = n*10 + int64(a[i]-'0')
			if n > 2147483647 {
				sys.appendToConsole(fmt.Sprintf("WARNING: Atoi conversion outside int32 range: %v", a[:i+1]))
				LogMessage("Atoi conversion outside int32 range: %v", a[:i+1])
				if str[0] == '-' {
					return IErr
				}
				return IMax
			}
		}
		if str[0] == '-' {
			n *= -1
		}
	}
	return int32(n)
}

// common.go 205-255
func Atof(str string) float64 {
	f := 0.0
	str = strings.TrimSpace(str)
	if len(str) > 0 {
		var a string
		if str[0] == '-' || str[0] == '+' {
			a = str[1:]
		} else {
			a = str
		}
		i, p := 0, 0
		for ; i < len(a); i++ {
			if a[i] == '.' {
				if p != 0 {
					break
				}
				p = i + 1
				continue
			}
			if a[i] < '0' || '9' < a[i] {
				break
			}
			f = f*10 + float64(a[i]-'0')
		}
		e := 0.0
		if i+1 < len(a) && (a[i] == 'e' || a[i] == 'E') {
			j := i + 1
			if a[j] == '-' || a[j] == '+' {
				j++
			}
			for ; j < len(a) && '0' <= a[j] && a[j] <= '9'; j++ {
				e = e*10 + float64(a[j]-'0')
			}
			if e != 0 {
				if str[i+1] == '-' {
					e *= -1
				}
				if p == 0 {
					p = i
				}
			}
		}
		if p > 0 {
			f *= math.Pow10(p - i + int(e))
		}
		if str[0] == '-' {
			f *= -1
		}
	}
	return f
}

// common.go 396-413
func LoadText(filename string) (string, error) {
	rc, err := OpenFile(filename)
	if err != nil {
		return "", err
	}
	defer rc.Close()

	bytes, err := io.ReadAll(rc)
	if err != nil {
		return "", err
	}

	if len(bytes) >= 3 && bytes[0] == 0xef && bytes[1] == 0xbb && bytes[2] == 0xbf { // UTF-8 BOM
		return string(bytes[3:]), nil
	}

	return string(bytes), nil
}

// common.go 692-698
func SplitAndTrim(str, sep string) (ss []string) {
	ss = strings.Split(str, sep)
	for i, s := range ss {
		ss[i] = strings.TrimSpace(s)
	}
	return
}

// common.go 755-774
func SectionName(sec string) (string, string) {
	if len(sec) == 0 || sec[0] != '[' {
		return "", ""
	}
	sec = strings.TrimSpace(strings.SplitN(sec, ";", 2)[0])
	if sec[len(sec)-1] != ']' {
		return "", ""
	}
	sec = sec[1:strings.Index(sec, "]")]
	var name string
	i := strings.Index(sec, " ")
	if i >= 0 {
		name = sec[:i+1]
		sec = sec[i+1:]
	} else {
		name = sec
		sec = ""
	}
	return strings.ToLower(name), sec
}

// common.go 874-878
type IniSection map[string]string

func NewIniSection() IniSection {
	return IniSection(make(map[string]string))
}

// common.go 947-984
func ReadIniSection(lines []string, i *int) (
	is IniSection, name string, subname string) {
	for ; *i < len(lines); (*i)++ {
		name, subname = SectionName(lines[*i])
		if len(name) > 0 {
			(*i)++
			break
		}
	}
	if len(name) == 0 {
		return
	}
	is = NewIniSection()
	is.Parse(lines, i)
	return
}

func (is IniSection) Parse(lines []string, i *int) {
	for ; *i < len(lines); (*i)++ {
		if len(lines[*i]) > 0 && lines[*i][0] == '[' {
			break
		}
		line := strings.TrimSpace(strings.SplitN(lines[*i], ";", 2)[0])
		ia := strings.IndexAny(line, "= \t")
		if ia > 0 {
			name := strings.ToLower(line[:ia])
			var data string
			ia = strings.Index(line, "=")
			if ia >= 0 {
				data = strings.TrimSpace(line[ia+1:])
			}
			_, ok := is[name]
			if !ok {
				is[name] = data
			}
		}
	}
}

// common.go 995-1060
func (is IniSection) ReadI32(name string, out ...*int32) bool {
	str := is[name]
	if len(str) == 0 {
		return false
	}
	for i, s := range strings.Split(str, ",") {
		if i >= len(out) {
			break
		}
		if s = strings.TrimSpace(s); len(s) > 0 {
			*out[i] = Atoi(s)
		}
	}
	return true
}

func (is IniSection) ReadF32(name string, out ...*float32) bool {
	str := is[name]
	if len(str) == 0 {
		return false
	}
	for i, s := range strings.Split(str, ",") {
		if i >= len(out) {
			break
		}
		if s = strings.TrimSpace(s); len(s) > 0 {
			*out[i] = float32(Atof(s))
		}
	}
	return true
}

func (is IniSection) ReadBool(name string, out ...*bool) bool {
	str := is[name]
	if len(str) == 0 {
		return false
	}
	for i, s := range strings.Split(str, ",") {
		if i >= len(out) {
			break
		}
		if s = strings.TrimSpace(s); len(s) > 0 {
			*out[i] = Atoi(s) != 0
		}
	}
	return true
}

func (is IniSection) readI32ForStage(name string, out ...*int32) bool {
	str := is[name]
	if len(str) == 0 {
		return false
	}
	for i, s := range strings.Split(str, ",") {
		if i >= len(out) {
			break
		}
		if s = strings.TrimLeftFunc(s, unicode.IsSpace); len(s) > 0 {
			*out[i] = Atoi(s)
		}
		if strings.IndexFunc(s, unicode.IsSpace) >= 0 {
			break
		}
	}
	return true
}

// common.go 1132-1143
func (is IniSection) getText(name string) (str string, ok bool, err error) {
	str, ok = is[name]
	if !ok {
		return
	}
	if len(str) >= 2 && str[0] == '"' && str[len(str)-1] == '"' {
		str = str[1 : len(str)-1]
	} else {
		err = Error("String not enclosed in \"")
	}
	return
}

// stage.go 982-1014
func newStage(def string) *Stage {
	s := &Stage{
		def:            def,
		leftbound:      -1000,
		rightbound:     1000,
		screenleft:     15,
		screenright:    15,
		zoffsetlink:    -1,
		autoturn:       true,
		resetbg:        true,
		localscl:       1,
		scale:          [...]float32{float32(math.NaN()), float32(math.NaN())},
		stageCamera:    *newStageCamera(),
		music:          make(Music),
		bgmratio:       0.3,
		bgmtrigger:     0,
		constants:      make(map[string]float32),
		partnerspacing: 25,
	}
	s.sdw.intensity = 128
	s.sdw.color = 0x000000 // https://github.com/ikemen-engine/Ikemen-GO/issues/2150
	s.sdw.xscale = 1.0
	s.sdw.ydelta = 1.0
	s.sdw.yscale = 0.4
	s.reflection.color = 0xFFFFFF
	s.reflection.xscale = 1.0
	s.reflection.ydelta = 1.0
	s.reflection.yscale = 1.0 // Default scale is 1. It's normally off because default intensity is 0
	s.p[0].startx = -70
	s.p[1].startx = 70
	s.stageprops = newStageProps()
	return s
}


// stage.go 1581-1587
func (s *Stage) updateLocalScale(gameWidth float32) {
	if s == nil || s.stageCamera.localcoord[0] <= 0 {
		return
	}
	s.localscl = gameWidth / float32(s.stageCamera.localcoord[0])
	s.stageCamera.localscl = s.localscl
}

// end of copy

// loadKeys is loadStage as far as the camera and the screen bounds read it: the stage's file, its sections, the
// StageInfo group with its localcoord's conversions, and the Bound, PlayerInfo and Camera groups. Written for vibugen
// around the copies; what it leaves out of loadStage is refused by name (Load).
func loadKeys(def string) (*Stage, error) {
// stage.go 1017-1021
	s := newStage(def)
	str, err := LoadText(def)
	if err != nil {
		return nil, err
	}
// end of copy
// stage.go 1024-1024
	lines, i := SplitAndTrim(str, "\n"), 0
// end of copy
// stage.go 1027-1050
	defmap := make(map[string][]IniSection)
	for i < len(lines) {
		is, name, _ := ReadIniSection(lines, &i)
		if i := strings.IndexAny(name, " \t"); i >= 0 {
			if name[:i] == "bg" {
				defmap["bg"] = append(defmap["bg"], is)
			}
		} else {
			defmap[name] = append(defmap[name], is)
		}
	}

	// Helper to get localized section or fallback to default
	// TODO: This looks cleaner than what's used in char.go. Maybe standardize it
	getSection := func(baseName string) (IniSection, string) {
		langKey := fmt.Sprintf("%v.%v", sys.cfg.Config.Language, baseName)
		if secList, ok := defmap[langKey]; ok && len(secList) > 0 {
			return secList[0], langKey
		}
		if secList, ok := defmap[baseName]; ok && len(secList) > 0 {
			return secList[0], baseName
		}
		return nil, ""
	}
// end of copy
	if err := refuse(lines, getSection); err != nil {
		return nil, err
	}
// stage.go 1122-1155
	// StageInfo group. Needs to be read before most other groups so that localcoord is known
	if sec, _ := getSection("stageinfo"); sec != nil {
		sec.ReadI32("zoffset", &s.stageCamera.zoffset)
		sec.ReadI32("zoffsetlink", &s.zoffsetlink)
		sec.ReadBool("hires", &s.hires)
		sec.ReadBool("autoturn", &s.autoturn)
		sec.ReadBool("resetbg", &s.resetbg)
		sec.readI32ForStage("localcoord", &s.stageCamera.localcoord[0],
			&s.stageCamera.localcoord[1])
		sec.ReadF32("xscale", &s.scale[0])
		sec.ReadF32("yscale", &s.scale[1])
	}
	if math.IsNaN(float64(s.scale[0])) {
		s.scale[0] = 1
	} else if s.hires {
		s.scale[0] *= 2
	}
	if math.IsNaN(float64(s.scale[1])) {
		s.scale[1] = 1
	} else if s.hires {
		s.scale[1] *= 2
	}
	s.updateLocalScale(sys.gameWidth)
	if s.stageCamera.localcoord[0] != 320 {
		// Update default values to new localcoord. Like characters do
		coordRatio := float32(s.stageCamera.localcoord[0]) / 320
		s.leftbound *= coordRatio
		s.rightbound *= coordRatio
		s.screenleft = int32(float32(s.screenleft) * coordRatio)
		s.screenright = int32(float32(s.screenright) * coordRatio)
		s.partnerspacing = int32(float32(s.partnerspacing) * coordRatio)
		s.p[0].startx = int32(float32(s.p[0].startx) * coordRatio)
		s.p[1].startx = int32(float32(s.p[1].startx) * coordRatio)
	}
// end of copy
// stage.go 1175-1281
	// Bound group
	if sec, _ := getSection("bound"); sec != nil {
		sec.ReadI32("screenleft", &s.screenleft)
		sec.ReadI32("screenright", &s.screenright)
	}

	// PlayerInfo Group
	if sec, _ := getSection("playerinfo"); sec != nil {
		sec.ReadI32("partnerspacing", &s.partnerspacing)
		for i := range s.p {
			// Defaults
			if i >= 2 {
				s.p[i].startx = s.p[i-2].startx + s.partnerspacing*int32(2*(i%2)-1) // Previous partner + partnerspacing
				s.p[i].starty = s.p[i%2].starty                                     // Same as players 1 or 2
				s.p[i].startz = s.p[i%2].startz                                     // Same as players 1 or 2
				s.p[i].facing = int32(1 - 2*(i%2))                                  // By team side
			}
			// pXstartx
			sec.ReadI32(fmt.Sprintf("p%dstartx", i+1), &s.p[i].startx)
			// pXstarty
			sec.ReadI32(fmt.Sprintf("p%dstarty", i+1), &s.p[i].starty)
			// pXstartz
			sec.ReadI32(fmt.Sprintf("p%dstartz", i+1), &s.p[i].startz)
			// pXfacing
			sec.ReadI32(fmt.Sprintf("p%dfacing", i+1), &s.p[i].facing)
		}
		sec.ReadF32("leftbound", &s.leftbound)
		sec.ReadF32("rightbound", &s.rightbound)
		sec.ReadF32("topbound", &s.topbound)
		sec.ReadF32("botbound", &s.botbound)
	}

	// Camera group
	if sec, _ := getSection("camera"); sec != nil {
		sec.ReadI32("startx", &s.stageCamera.startx)
		sec.ReadI32("starty", &s.stageCamera.starty)
		sec.ReadI32("boundleft", &s.stageCamera.boundleft)
		sec.ReadI32("boundright", &s.stageCamera.boundright)
		sec.ReadI32("boundhigh", &s.stageCamera.boundhigh)
		sec.ReadI32("boundlow", &s.stageCamera.boundlow)
		sec.ReadF32("verticalfollow", &s.stageCamera.verticalfollow)
		sec.ReadI32("floortension", &s.stageCamera.floortension)
		sec.ReadI32("tension", &s.stageCamera.tension)
		sec.ReadF32("tensionvel", &s.stageCamera.tensionvel)
		sec.ReadI32("overdrawhigh", &s.stageCamera.overdrawhigh) // TODO: not implemented
		sec.ReadI32("overdrawlow", &s.stageCamera.overdrawlow)
		sec.ReadI32("cuthigh", &s.stageCamera.cuthigh)
		sec.ReadI32("cutlow", &s.stageCamera.cutlow)
		sec.ReadF32("startzoom", &s.stageCamera.startzoom)
		sec.ReadF32("fov", &s.stageCamera.fov)
		sec.ReadF32("yshift", &s.stageCamera.yshift)
		sec.ReadF32("near", &s.stageCamera.near)
		sec.ReadF32("far", &s.stageCamera.far)
		sec.ReadBool("autocenter", &s.stageCamera.autocenter)
		sec.ReadF32("yscrollspeed", &s.stageCamera.yscrollspeed)
		sec.ReadF32("verticalfollowzoomdelta", &s.stageCamera.verticalfollowzoomdelta)
		sec.ReadBool("lowestcap", &s.stageCamera.lowestcap)
		sec.ReadF32("zoomin", &s.stageCamera.zoomin)
		sec.ReadF32("zoomout", &s.stageCamera.zoomout)
		if s.stageCamera.zoomin == 1 && s.stageCamera.zoomout == 1 {
			if sys.cfg.Debug.ForceStageZoomin > 0 {
				s.stageCamera.zoomin = sys.cfg.Debug.ForceStageZoomin
			}
			if sys.cfg.Debug.ForceStageZoomout > 0 {
				s.stageCamera.zoomout = sys.cfg.Debug.ForceStageZoomout
			}
		}
		anchor, zoomanchorOk, _ := sec.getText("zoomanchor")
		if strings.ToLower(anchor) == "bottom" {
			s.stageCamera.zoomanchor = true
		}

		autoZoomExisted := sec.ReadBool("autozoom", &s.stageCamera.autoZoom)
		if sys.cfg.Debug.ForceStageAutoZoom && !autoZoomExisted &&
			(s.stageCamera.zoomin == 1 || sys.cfg.Debug.ForceStageZoomin > 0) && (s.stageCamera.zoomout == 1 || sys.cfg.Debug.ForceStageZoomout > 0) {
			s.stageCamera.autoZoom = true
		}

		if s.stageCamera.autoZoom {
			if s.stageCamera.zoomin == 1 {
				s.stageCamera.zoomin = sys.cam.LegacyZoomMax
			}
			if s.stageCamera.zoomout == 1 {
				s.stageCamera.zoomout = sys.cam.LegacyZoomMin
			}
			if !zoomanchorOk {
				s.stageCamera.zoomanchor = true
			}
			s.stageCamera.zoomindelay = 25
			s.stageCamera.zoominspeed = 0.4
			s.stageCamera.zoomoutspeed = 0.4
			s.stageCamera.boundhighzoomdelta = 1.0
		}
		sec.ReadF32("zoomindelay", &s.stageCamera.zoomindelay)
		sec.ReadF32("zoominspeed", &s.stageCamera.zoominspeed)
		sec.ReadF32("zoomoutspeed", &s.stageCamera.zoomoutspeed)
		sec.ReadF32("boundhighzoomdelta", &s.stageCamera.boundhighzoomdelta)
		if sec.ReadI32("tensionlow", &s.stageCamera.tensionlow) {
			s.stageCamera.ytensionenable = true
			sec.ReadI32("tensionhigh", &s.stageCamera.tensionhigh)
		}
		// Camera group warnings
		// Warn when camera boundaries are smaller than player boundaries
		if int32(s.leftbound) > s.stageCamera.boundleft || int32(s.rightbound) < s.stageCamera.boundright {
			sys.appendToConsole(s.warn() + "Player boundaries defined incorrectly")
		}
	}
// end of copy
	return s, nil
}
