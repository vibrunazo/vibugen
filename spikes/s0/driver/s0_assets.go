package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

var (
	s0Sff  *Sff
	s0At   *AnimationTable
	s0Snd  *Snd
	s0Used = map[string]int{} // opcode name -> how many times the lifter met it
)

type s0AnimOut struct {
	No        int32       `json:"no"`
	Loopstart int32       `json:"loopstart"`
	Frames    []AnimFrame `json:"frames"`
}

type s0SpriteOut struct {
	Group     uint16    `json:"group"`
	Number    uint16    `json:"number"`
	Size      [2]uint16 `json:"size"`
	Axis      [2]int16  `json:"axis"`
	PalIdx    int       `json:"palidx"`
	Depth     int32     `json:"depth"`
	BinOffset int       `json:"bin_offset"`
	BinLen    int       `json:"bin_len"`
}

type s0SoundOut struct {
	Group       int32 `json:"group"`
	Number      int32 `json:"number"`
	SampleRate  int   `json:"sample_rate"`
	NumChannels int   `json:"channels"`
	Precision   int   `json:"bytes_per_sample"`
	BinOffset   int   `json:"bin_offset"`
	BinLen      int   `json:"bin_len"`
}

func s0WriteJSON(path string, v interface{}) error {
	js, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, js, 0o644)
}

// s0WriteAssets writes what the readers decoded: every animation frame with its boxes, every
// sprite's pixels, every palette and every sound's samples.
func s0WriteAssets(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if s0At != nil {
		var out []s0AnimOut
		for no, a := range s0At.anims {
			out = append(out, s0AnimOut{No: no, Loopstart: a.loopstart, Frames: a.frames})
		}
		sort.Slice(out, func(a, b int) bool { return out[a].No < out[b].No })
		if err := s0WriteJSON(filepath.Join(dir, "animations.json"), out); err != nil {
			return err
		}
	}
	if s0Sff != nil {
		var keys [][2]uint16
		for k := range s0Sff.sprites {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(a, b int) bool {
			if keys[a][0] != keys[b][0] {
				return keys[a][0] < keys[b][0]
			}
			return keys[a][1] < keys[b][1]
		})
		var bin []byte
		var out []s0SpriteOut
		for _, k := range keys {
			s := s0Sff.sprites[k]
			out = append(out, s0SpriteOut{Group: s.Group, Number: s.Number, Size: s.Size, Axis: s.Offset,
				PalIdx: s.palidx, Depth: s.s0Depth, BinOffset: len(bin), BinLen: len(s.s0Pix)})
			bin = append(bin, s.s0Pix...)
		}
		if err := os.WriteFile(filepath.Join(dir, "sprites.bin"), bin, 0o644); err != nil {
			return err
		}
		if err := s0WriteJSON(filepath.Join(dir, "sprites.json"), out); err != nil {
			return err
		}
		if err := s0WriteJSON(filepath.Join(dir, "palettes.json"), s0Sff.palList.palettes); err != nil {
			return err
		}
	}
	if s0Snd != nil {
		var keys [][2]int32
		for k := range s0Snd.table {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(a, b int) bool {
			if keys[a][0] != keys[b][0] {
				return keys[a][0] < keys[b][0]
			}
			return keys[a][1] < keys[b][1]
		})
		var bin []byte
		var out []s0SoundOut
		for _, k := range keys {
			s := s0Snd.table[k]
			out = append(out, s0SoundOut{Group: k[0], Number: k[1], SampleRate: int(s.format.SampleRate),
				NumChannels: s.format.NumChannels, Precision: s.format.Precision, BinOffset: len(bin), BinLen: len(s.wavData)})
			bin = append(bin, s.wavData...)
		}
		if err := os.WriteFile(filepath.Join(dir, "sounds.bin"), bin, 0o644); err != nil {
			return err
		}
		if err := s0WriteJSON(filepath.Join(dir, "sounds.json"), out); err != nil {
			return err
		}
	}
	return nil
}

// s0SelfCheck looks for ways the generated tables could mislabel something.
func s0SelfCheck() {
	// a controller type declared from another one must not reuse its parameter ids
	var types []string
	for t := range s0Base {
		types = append(types, t)
	}
	sort.Strings(types)
	overlaps := 0
	for _, t := range types {
		for b := s0Base[t]; b != ""; b = s0Base[b] {
			var both []string
			for id, n := range s0Params[t] {
				if bn, ok := s0Params[b][id]; ok {
					both = append(both, fmt.Sprintf("%d:%s/%s", id, n, bn))
				}
			}
			if len(both) > 0 {
				sort.Strings(both)
				if len(both) > 4 {
					both = append(both[:4], "...")
				}
				fmt.Printf("  %s reuses %d parameter ids of %s: %v\n", t, len(both), b, both)
				overlaps++
			}
		}
	}
	empty, total := 0, 0
	for _, m := range s0Params {
		for _, n := range m {
			total++
			if n == "" {
				empty++
			}
		}
	}
	ops, odd := 0, 0
	for _, fam := range s0Ops {
		for _, e := range fam {
			ops++
			if e.odd {
				odd++
			}
		}
	}
	fmt.Printf("selfcheck: %d derived controller types, %d with reused ids; %d parameter ids, %d with an empty name; %d opcodes, %d irregular\n",
		len(types), overlaps, total, empty, ops, odd)
}
