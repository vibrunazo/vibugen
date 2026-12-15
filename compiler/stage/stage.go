//go:build go1.22

// Package stage loads a stage's .def as IKEMEN GO loads it, as far as the camera and the screen bounds read it, and
// writes the numbers the runtime's world takes (vibugen_runtime/core/stage.gd). The loading is IKEMEN GO's own code,
// copied verbatim (ikemen_stage.go); this file, written for vibugen, runs it and writes its result. Milestone 5's stage
// compiler grows from here.
package stage

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// Load reads the stage at def for a game of the given width. A stage whose groups the runtime does not run is
// refused by name: a background controller (it moves the whole stage's offset, which the camera's screen position
// reads) and the Scaling group (the z axis and its top scale, the camera's base scale).
func Load(def string, gameWidth float32) (*Stage, error) {
	sys = system{gameWidth: gameWidth}
	sys.cfg.Config.Language = "en"
	sys.cam.LegacyZoomMin, sys.cam.LegacyZoomMax = 5.0/8.0, 1
	return loadKeys(def)
}

// refuse is called by loadKeys once the sections are read.
func refuse(lines []string, getSection func(string) (IniSection, string)) error {
	for _, l := range lines {
		if strings.HasPrefix(strings.ToLower(l), "[bgctrldef") {
			return fmt.Errorf("the stage's background controllers (%s), which move its offset, are not ported yet", l)
		}
	}
	if sec, _ := getSection("scaling"); sec != nil {
		return fmt.Errorf("the stage's Scaling group (the z axis, the camera's base scale) is not ported yet")
	}
	return nil
}

// JSON writes the numbers the runtime's world reads after the load: the stage's own and its camera keys, by the
// runtime's field names, each float as its float32 bits ("%08x"), so that no decimal is read back; and each player's
// start (sys.stage.p, which Char.posReset reads) as [startx, starty, startz, facing], players 1 to 8.
func (s *Stage) JSON() ([]byte, error) {
	f := func(x float32) string { return fmt.Sprintf("%08x", math.Float32bits(x)) }
	c := &s.stageCamera
	m := map[string]any{
		"screenleft": s.screenleft, "screenright": s.screenright, "leftbound": f(s.leftbound),
		"rightbound": f(s.rightbound), "localscl": f(s.localscl), "autoturn": s.autoturn,
		"startx": c.startx, "starty": c.starty, "boundleft": c.boundleft, "boundright": c.boundright,
		"boundhigh": c.boundhigh, "boundlow": c.boundlow, "verticalfollow": f(c.verticalfollow),
		"floortension": c.floortension, "tensionhigh": c.tensionhigh, "tensionlow": c.tensionlow,
		"lowestcap": c.lowestcap, "tension": c.tension, "tensionvel": f(c.tensionvel), "overdrawlow": c.overdrawlow,
		"cuthigh": c.cuthigh, "cutlow": c.cutlow, "localcoord": c.localcoord, "camera_localscl": f(c.localscl),
		"zoffset": c.zoffset, "ztopscale": f(c.ztopscale), "startzoom": f(c.startzoom), "zoomin": f(c.zoomin),
		"zoomout": f(c.zoomout), "ytensionenable": c.ytensionenable, "autocenter": c.autocenter,
		"zoomanchor": c.zoomanchor, "boundhighzoomdelta": f(c.boundhighzoomdelta),
		"verticalfollowzoomdelta": f(c.verticalfollowzoomdelta), "zoomindelay": f(c.zoomindelay),
		"zoominspeed": f(c.zoominspeed), "zoomoutspeed": f(c.zoomoutspeed), "yscrollspeed": f(c.yscrollspeed),
		"auto_zoom": c.autoZoom,
	}
	starts := make([][4]int32, len(s.p))
	for i, p := range s.p {
		starts[i] = [4]int32{p.startx, p.starty, p.startz, p.facing}
	}
	m["player_starts"] = starts
	return json.MarshalIndent(m, "", "\t")
}
