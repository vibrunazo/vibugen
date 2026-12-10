package main

// Writes what IKEMEN GO's asset readers decode: every animation frame with its boxes, every sprite's
// pixels, every palette and every sound's samples. Carried over from spike S0 unchanged in what it does.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type vgAnimOut struct {
	No        int32       `json:"no"`
	Loopstart int32       `json:"loopstart"`
	Frames    []AnimFrame `json:"frames"`
}

type vgSpriteOut struct {
	Group     uint16    `json:"group"`
	Number    uint16    `json:"number"`
	Size      [2]uint16 `json:"size"`
	Axis      [2]int16  `json:"axis"`
	PalIdx    int       `json:"palidx"`
	Depth     int32     `json:"depth"`
	BinOffset int       `json:"bin_offset"`
	BinLen    int       `json:"bin_len"`
}

type vgSoundOut struct {
	Group       int32 `json:"group"`
	Number      int32 `json:"number"`
	SampleRate  int   `json:"sample_rate"`
	NumChannels int   `json:"channels"`
	Precision   int   `json:"bytes_per_sample"`
	BinOffset   int   `json:"bin_offset"`
	BinLen      int   `json:"bin_len"`
}

func vgWriteJSON(path string, v interface{}) error {
	js, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, js, 0o644)
}

// vgFiles reads the [Files] section of a .def. IKEMEN GO reads it outside its compiler, in code the
// cut leaves out.
func vgFiles(def string) map[string]string {
	out := map[string]string{}
	str, err := LoadText(def)
	if err != nil {
		return out
	}
	sec := ""
	for _, line := range SplitAndTrim(str, "\n") {
		if k := strings.Index(line, ";"); k >= 0 {
			line = strings.TrimSpace(line[:k])
		}
		if strings.HasPrefix(line, "[") {
			sec = strings.ToLower(strings.Trim(line, "[] "))
			continue
		}
		if sec != "files" {
			continue
		}
		if k := strings.Index(line, "="); k > 0 {
			out[strings.ToLower(strings.TrimSpace(line[:k]))] = strings.TrimSpace(line[k+1:])
		}
	}
	return out
}

func vgAssets(def, dir string) {
	if err := vgWriteAssets(def, dir); err != nil {
		fmt.Fprintln(os.Stderr, "assets:", err)
		os.Exit(1)
	}
}

func vgWriteAssets(def, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	files := vgFiles(def)
	var sff *Sff
	if name := files["sprite"]; name != "" {
		err := LoadFile(&name, []string{def, "", "data/"}, "", func(filename string) error {
			var e error
			sff, e = loadSff(filename, true, false, false)
			return e
		})
		if err != nil {
			return fmt.Errorf("sff: %w", err)
		}
	}
	if sff == nil {
		sff = newSff()
	}
	if name := files["anim"]; name != "" {
		at := NewAnimationTable()
		err := LoadFile(&name, []string{def, "", "data/"}, "", func(filename string) error {
			str, e := LoadText(filename)
			if e != nil {
				return e
			}
			lines, i := SplitAndTrim(str, "\n"), 0
			for at.readAction(sff, &sff.palList, lines, &i, true) != nil {
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("air: %w", err)
		}
		var out []vgAnimOut
		for no, a := range at.anims {
			out = append(out, vgAnimOut{No: no, Loopstart: a.loopstart, Frames: a.frames})
		}
		sort.Slice(out, func(a, b int) bool { return out[a].No < out[b].No })
		if err := vgWriteJSON(filepath.Join(dir, "animations.json"), out); err != nil {
			return err
		}
	}
	var keys [][2]uint16
	for k := range sff.sprites {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(a, b int) bool {
		if keys[a][0] != keys[b][0] {
			return keys[a][0] < keys[b][0]
		}
		return keys[a][1] < keys[b][1]
	})
	var bin []byte
	var sprites []vgSpriteOut
	for _, k := range keys {
		s := sff.sprites[k]
		sprites = append(sprites, vgSpriteOut{Group: s.Group, Number: s.Number, Size: s.Size, Axis: s.Offset,
			PalIdx: s.palidx, Depth: s.vgDepth, BinOffset: len(bin), BinLen: len(s.vgPix)})
		bin = append(bin, s.vgPix...)
	}
	if err := os.WriteFile(filepath.Join(dir, "sprites.bin"), bin, 0o644); err != nil {
		return err
	}
	if err := vgWriteJSON(filepath.Join(dir, "sprites.json"), sprites); err != nil {
		return err
	}
	if err := vgWriteJSON(filepath.Join(dir, "palettes.json"), sff.palList.palettes); err != nil {
		return err
	}
	if name := files["sound"]; name != "" {
		var snd *Snd
		err := LoadFile(&name, []string{def, "", "data/"}, "", func(filename string) error {
			var e error
			snd, e = LoadSnd(filename)
			return e
		})
		if err != nil {
			return fmt.Errorf("snd: %w", err)
		}
		var keys [][2]int32
		for k := range snd.table {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(a, b int) bool {
			if keys[a][0] != keys[b][0] {
				return keys[a][0] < keys[b][0]
			}
			return keys[a][1] < keys[b][1]
		})
		var bin []byte
		var out []vgSoundOut
		for _, k := range keys {
			s := snd.table[k]
			out = append(out, vgSoundOut{Group: k[0], Number: k[1], SampleRate: int(s.format.SampleRate),
				NumChannels: s.format.NumChannels, Precision: s.format.Precision, BinOffset: len(bin), BinLen: len(s.wavData)})
			bin = append(bin, s.wavData...)
		}
		if err := os.WriteFile(filepath.Join(dir, "sounds.bin"), bin, 0o644); err != nil {
			return err
		}
		if err := vgWriteJSON(filepath.Join(dir, "sounds.json"), out); err != nil {
			return err
		}
	}
	return nil
}
