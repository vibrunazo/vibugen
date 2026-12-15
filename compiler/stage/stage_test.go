//go:build go1.22

package stage

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The stages the probes run on: vibugen's oracle stage and vgbolagold's, the same camera keys.
var probeStages = []string{filepath.Join("..", "..", "oracle", "config", "stage", "oracle.def"),
	filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgbolagold", "stage.def")}

func f32(t *testing.T, m map[string]any, k string) float32 {
	t.Helper()
	var u uint32
	s, _ := m[k].(string)
	if _, err := fmt.Sscanf(s, "%08x", &u); err != nil {
		t.Fatalf("%s: %q is not float32 bits", k, m[k])
	}
	return math.Float32frombits(u)
}

func load(t *testing.T, def string, width float32) map[string]any {
	t.Helper()
	s, err := Load(def, width)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.JSON()
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// TestProbeStages: what the camera reads after loading the probes' stages, as their .def files and IKEMEN GO's
// defaults give it (newStage, newStageCamera).
func TestProbeStages(t *testing.T) {
	for _, def := range probeStages {
		m := load(t, def, 320)
		for k, want := range map[string]float64{"boundleft": -100, "boundright": 100, "boundhigh": -40, "boundlow": 0,
			"tension": 50, "floortension": 0, "screenleft": 15, "screenright": 15, "zoffset": 200, "startx": 0,
			"cutlow": math.MinInt32} {
			if m[k] != want {
				t.Errorf("%s: %s = %v, not %v", def, k, m[k], want)
			}
		}
		starts, _ := json.Marshal(m["player_starts"])
		if want := "[[-70,0,0,1],[70,0,0,-1],[-95,0,0,1],[95,0,0,-1],[-120,0,0,1],[120,0,0,-1],[-145,0,0,1]," +
			"[145,0,0,-1]]"; string(starts) != want {
			t.Errorf("%s: the players' starts %s, not %s", def, starts, want)
		}
		for k, want := range map[string]float32{"verticalfollow": 0.2, "tensionvel": 1, "localscl": 1,
			"camera_localscl": 1, "leftbound": -1000, "rightbound": 1000, "zoomin": 1, "zoomout": 1, "ztopscale": 1} {
			if got := f32(t, m, k); got != want {
				t.Errorf("%s: %s = %v, not %v", def, k, got, want)
			}
		}
	}
}

// TestStageConversions: a stage at localcoord 640 scales its bounds and screen edges by 2 as loadStage does, and its
// local scale is the game's width over 640; tensionlow turns the y tension on; autozoom gives its defaults.
func TestStageConversions(t *testing.T) {
	dir := t.TempDir()
	def := filepath.Join(dir, "s.def")
	text := "[StageInfo]\nlocalcoord = 640, 480\n[Camera]\nboundleft = -200\ntensionlow = 30\nautozoom = 1\n"
	if err := os.WriteFile(def, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	m := load(t, def, 320)
	if m["screenleft"] != 30.0 || m["screenright"] != 30.0 || f32(t, m, "leftbound") != -2000 {
		t.Errorf("the localcoord's conversion: screenleft %v, screenright %v, leftbound %v", m["screenleft"],
			m["screenright"], f32(t, m, "leftbound"))
	}
	if starts, _ := json.Marshal(m["player_starts"]); !strings.HasPrefix(string(starts), "[[-140,0,0,0],[140,0,0,0],") {
		t.Errorf("the default starts at localcoord 640: %s", starts)
	}
	if f32(t, m, "localscl") != 0.5 || f32(t, m, "camera_localscl") != 0.5 {
		t.Errorf("localscl %v, the camera's %v, not 0.5", f32(t, m, "localscl"), f32(t, m, "camera_localscl"))
	}
	if m["ytensionenable"] != true || m["tensionlow"] != 30.0 {
		t.Errorf("tensionlow: ytensionenable %v, tensionlow %v", m["ytensionenable"], m["tensionlow"])
	}
	if m["auto_zoom"] != true || f32(t, m, "zoomout") != 0.625 || f32(t, m, "zoominspeed") != float32(0.4) ||
		m["zoomanchor"] != true {
		t.Errorf("autozoom's defaults: zoomout %v, zoominspeed %v, zoomanchor %v", f32(t, m, "zoomout"),
			f32(t, m, "zoominspeed"), m["zoomanchor"])
	}
}

// TestStageRefused: the groups the runtime does not run are refused by name.
func TestStageRefused(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"background controllers": "[Camera]\n[BGCtrlDef 1]\n",
		"Scaling": "[Camera]\n[Scaling]\ntopscale = 1\n"} {
		def := filepath.Join(dir, "s.def")
		if err := os.WriteFile(def, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(def, 320); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v, not refused by name", name, err)
		}
	}
}
