//go:build go1.22

package cns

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
	No          int32       `json:"no"`
	Loopstart   int32       `json:"loopstart"`
	Totaltime   int32       `json:"totaltime"`
	Looptime    int32       `json:"looptime"`
	Prelooptime int32       `json:"prelooptime"`
	Frames      []AnimFrame `json:"frames"`
	file        string      // the file it was read from
	common      bool        // the configuration's, not the character's
}

// AssetAnim is one animation as IKEMEN GO's reader decodes it: its action number and its frames, the character's own
// or, where it has none of that number, the configuration's common one (Common), and the file it was read from, as a
// slash path from the character's folder. Loopstart and the three times are the reader's (ReadAnimation): the element
// a loop goes back to, the total time (-1 when the last element holds for ever), the loop's time and the time before
// it.
type AssetAnim struct {
	No                                          int32
	Frames                                      []AnimFrame
	File                                        string
	Common                                      bool
	Loopstart, Totaltime, Looptime, Prelooptime int32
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

// Assets is what IKEMEN GO's readers decode of a character's sprites, with the palettes a match draws them with: what
// the baker takes (compiler/assets, compiler/backend-godot). Written for vibugen.
type Assets struct {
	Sprites  []AssetSprite // in group, then number, order
	Palettes [][]uint32    // the palette list a match draws from, each as long as the character's file makes it
	PaletteTable
	Anims  []AssetAnim  // in number order (DecodeAssets; vgSprites leaves them out)
	Sounds []AssetSound // in group, then number, order (DecodeAssets)
}

// AssetSound is one sound of the character's own .snd, as readSound keeps it: a whole WAV file, which decodes to
// Samples samples a channel.
type AssetSound struct {
	Group, Number                  int32
	Rate, Channels, Bytes, Samples int // Bytes: of one sample of one channel
	Wav                            []byte
}

// AssetSprite is one sprite as decoded.
type AssetSprite struct {
	Group, Number uint16
	Size          [2]uint16
	Axis          [2]int16
	Palette       int    // its palette, an index into Assets.Palettes through the map (Sprite.palidx)
	Depth         int32  // bits a pixel of Pix: 8 is palette indices, more is true colour
	Pix           []byte // shared with the sprite it is linked to, if it is
	// it draws with a palette of its own, not the list's (Sprite.GetPal's first branch); in the cut's readers only a
	// true-colour sprite does
	OwnPalette bool
}

// PaletteTable is what a draw needs besides the palettes themselves: the group and number each palette is known by
// (PaletteList.PalTable; RemapPal and the palette number go through it), the SFF v2 palettes that are another one's
// data (RemapPal remaps them together), which palette numbers the character has, and the SFF's version (at a match's
// start, v1 remaps 1,1 to the chosen palette with sprites 0,0's and 9000,0's palettes: system.go 2528). The list's
// palette map is not kept: the round's start resets it before anything is drawn (resetRound's ResetRemap, system.go
// 2528, after Char.loadPalettes at script.go 3108 and before runMatch draws), so a remap Char.loadPalettes makes (an
// SFF v1 character with a palette file but no pal1: palette 0 to the first file's) never reaches a draw [read].
type PaletteTable struct {
	Table      [][3]int      `json:"table"` // group, number, palette
	Duplicates map[int][]int `json:"duplicates"`
	Exists     []bool        `json:"exists"` // palette number n+1
	SffVersion byte          `json:"sff_version"`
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

// vgDefSections calls take, in file order, with each section of a .def named name that the engine takes, as
// Char.load and loadCharFx take [Info] and [Files]: a section named with the configured language's prefix
// ("en.files") while no such section has been taken, and a plain one while neither has. Each use applies its own
// keys over the earlier one's. (IKEMEN GO's compiler reads only the first plain [Files], for the command and state
// files: CharCompiler.Compile.) sub, when not nil, takes only the sections whose subname (what follows the first word,
// as ReadIniSection splits it) it accepts, as Char.load takes only a [Palette Keymap] of the "palette " sections.
func vgDefSections(def, lang, name string, sub func(string) bool, take func(is IniSection)) {
	str, err := LoadText(def)
	if err != nil {
		return
	}
	prefix := lang + "."
	plain, lan := true, true
	lines, i := SplitAndTrim(str, "\n"), 0
	for i < len(lines) {
		is, n, s := ReadIniSection(lines, &i)
		isLan := strings.HasPrefix(n, prefix)
		if isLan {
			n = n[len(prefix):]
		}
		if n != name || sub != nil && !sub(s) || !(isLan && lan || !isLan && plain) {
			continue
		}
		if isLan {
			lan = false
		}
		plain = false
		take(is)
	}
}

// vgFiles is the [Files] Char.load reads the cns, sprite, animation, sound and palette files from: the last section
// vgDefSections takes, whose keys replace the earlier one's (Char.load assigns each).
func vgFiles(def, lang string) IniSection {
	out := IniSection{}
	vgDefSections(def, lang, "files", nil, func(is IniSection) { out = is })
	return out
}

// vgPalettes is a character's palette list as a match draws from it: the SFF's palettes with the .def's palette files
// (pal1 and on) laid over them by IKEMEN GO's own Char.loadPalettes, which the engine runs when a character joins a
// match (script.go 3108). What that function reads is set up here as Char.load sets it up: the palette files and the
// keymap from the .def (char.go 3163-3172, 3863-3901) and the list copied from the SFF's (char.go 4271-4285). It runs on
// player slot 0's global info, put back after. exists says, for palette n+1, whether the character has it, as the
// match's palette number is checked against (char.go 4530-4551). The lines that set it up are ported from IKEMEN GO
// v1.0.0's char.go under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt).
func vgPalettes(def, lang string, sff *Sff, paletteMax int) (PaletteList, []bool) {
	saved, savedMax := sys.cgi[0], sys.cfg.Config.PaletteMax
	defer func() { sys.cgi[0], sys.cfg.Config.PaletteMax = saved, savedMax }()
	sys.cfg.Config.PaletteMax = paletteMax
	gi := &sys.cgi[0]
	*gi = CharGlobalInfo{def: def, sff: sff, palInfo: make(map[int]PalInfo, paletteMax), palno: 1}
	for i := 0; i < paletteMax; i++ {
		gi.palInfo[i] = PalInfo{keyMap: int32(i)}
	}
	vgDefSections(def, lang, "files", nil, func(is IniSection) {
		for i := 0; i < paletteMax; i++ {
			pal := gi.palInfo[i]
			pal.filename = decodeShiftJIS(is[fmt.Sprintf("pal%v", i+1)])
			gi.palInfo[i] = pal
		}
	})
	keymap := func(sub string) bool { return len(sub) >= 6 && strings.ToLower(sub[:6]) == "keymap" }
	vgDefSections(def, lang, "palette ", keymap, func(is IniSection) {
		for i, v := range [12]string{"a", "b", "c", "x", "y", "z", "a2", "b2", "c2", "x2", "y2", "z2"} {
			var i32 int32
			if is.ReadI32(v, &i32) {
				if i32 < 1 || int(i32) > paletteMax {
					i32 = 1
				}
				pal := gi.palInfo[i]
				pal.keyMap = i32 - 1
				gi.palInfo[i] = pal
			}
		}
	})
	gi.palettedata = newPaldata()
	gi.palettedata.palList = PaletteList{
		palettes:   append([][]uint32{}, sff.palList.palettes...),
		paletteMap: append([]int{}, sff.palList.paletteMap...),
		PalTable:   make(map[[2]uint16]int),
		numcols:    make(map[[2]uint16]int),
		PalTex:     append([]Texture{}, sff.palList.PalTex...),
	}
	for key, value := range sff.palList.PalTable {
		gi.palettedata.palList.PalTable[key] = value
	}
	for key, value := range sff.palList.numcols {
		gi.palettedata.palList.numcols[key] = value
	}
	(&Char{}).loadPalettes()
	exists := make([]bool, paletteMax)
	for i := range exists {
		exists[i] = gi.palInfo[i].exists
	}
	return gi.palettedata.palList, exists
}

// vgAssets writes the assets from the engine's folder, as the engine reads them, with the configuration's common
// animations merged into the character's.
func vgAssets(def, dir string, e *vgEngine) {
	err := func() error {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		cdef, restore, err := vgEnter(def, e)
		defer restore()
		if err != nil {
			return err
		}
		return vgWriteAssets(cdef, abs, vgAirFiles(cdef, e), e.Language, e.PaletteMax)
	}()
	if err != nil {
		fmt.Fprintln(os.Stderr, "assets:", err)
		os.Exit(1)
	}
}

// vgAnims reads the character's animations as IKEMEN GO's Char.load does: its own AIR file, then each of the
// configuration's common animations where the character has none of that number; in number order. read is false when
// there is neither.
func vgAnims(def string, files map[string]string, sff *Sff, commonAir []string) (out []vgAnimOut, read bool, err error) {
	name := files["anim"]
	if name == "" && len(commonAir) == 0 {
		return nil, false, nil
	}
	at := NewAnimationTable()
	from := map[int32]string{} // the configuration's, by number; the character's own are all from charFile
	charFile := ""
	if name != "" {
		err := LoadFile(&name, []string{def, "", "data/"}, "", func(filename string) error {
			charFile = filename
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
			return nil, false, fmt.Errorf("air: %w", err)
		}
	}
	// the common animations, each where the character has none of that number (Char.load)
	for _, filename := range commonAir {
		str, err := LoadText(filename)
		if err != nil {
			return nil, false, fmt.Errorf("common air: %w", err)
		}
		tmp := NewAnimationTable()
		lines, i := SplitAndTrim(str, "\n"), 0
		for tmp.readAction(sff, &sff.palList, lines, &i, true) != nil {
		}
		for no, a := range tmp.anims {
			if at.anims[no] == nil {
				at.anims[no] = a
				from[no] = filename
			}
		}
	}
	for no, a := range at.anims {
		file, common := from[no]
		if !common {
			file = charFile
		}
		out = append(out, vgAnimOut{No: no, Loopstart: a.loopstart, Totaltime: a.totaltime, Looptime: a.looptime,
			Prelooptime: a.prelooptime, Frames: a.frames, file: file, common: common})
	}
	sort.Slice(out, func(a, b int) bool { return out[a].No < out[b].No })
	return out, true, nil
}

// vgSprites decodes the character's sprites and palettes (vgPalettes), from the engine's folder.
func vgSprites(def, lang string, paletteMax int) (*Sff, *Assets, error) {
	files := vgFiles(def, lang)
	var sff *Sff
	if name := files["sprite"]; name != "" {
		err := LoadFile(&name, []string{def, "", "data/"}, "", func(filename string) error {
			var e error
			sff, e = loadSff(filename, true, false, false)
			return e
		})
		if err != nil {
			return nil, nil, fmt.Errorf("sff: %w", err)
		}
	}
	if sff == nil {
		sff = newSff()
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
	a := &Assets{}
	for _, k := range keys {
		s := sff.sprites[k]
		a.Sprites = append(a.Sprites, AssetSprite{Group: s.Group, Number: s.Number, Size: s.Size, Axis: s.Offset,
			Palette: s.palidx, Depth: s.vgDepth, Pix: s.vgPix, OwnPalette: len(s.Pal) > 0})
	}
	pl, exists := vgPalettes(def, lang, sff, paletteMax)
	a.Palettes = pl.palettes
	a.PaletteTable = PaletteTable{Duplicates: pl.duplicatePals, Exists: exists,
		SffVersion: sff.header.Version[0]}
	for k, v := range pl.PalTable {
		a.Table = append(a.Table, [3]int{int(k[0]), int(k[1]), v})
	}
	sort.Slice(a.Table, func(i, j int) bool {
		if a.Table[i][0] != a.Table[j][0] {
			return a.Table[i][0] < a.Table[j][0]
		}
		return a.Table[i][1] < a.Table[j][1]
	})
	return sff, a, nil
}

// vgSounds reads the character's own .snd, the .def's sound; none is no sounds.
func vgSounds(def string, files map[string]string) ([]AssetSound, error) {
	name := files["sound"]
	if name == "" {
		return nil, nil
	}
	var snd *Snd
	err := LoadFile(&name, []string{def, "", "data/"}, "", func(filename string) error {
		var e error
		snd, e = LoadSnd(filename)
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("snd: %w", err)
	}
	var out []AssetSound
	for k, s := range snd.table {
		if s == nil { // it does not decode to its end: IKEMEN GO keeps it as no sound (readSound)
			continue
		}
		out = append(out, AssetSound{Group: k[0], Number: k[1], Rate: int(s.format.SampleRate),
			Channels: s.format.NumChannels, Bytes: s.format.Precision, Samples: s.length, Wav: s.wavData})
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Group != out[b].Group {
			return out[a].Group < out[b].Group
		}
		return out[a].Number < out[b].Number
	})
	return out, nil
}

func vgWriteAssets(def, dir string, commonAir []string, lang string, paletteMax int) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	files := vgFiles(def, lang)
	sff, a, err := vgSprites(def, lang, paletteMax)
	if err != nil {
		return err
	}
	if out, read, err := vgAnims(def, files, sff, commonAir); err != nil {
		return err
	} else if read {
		if err := vgWriteJSON(filepath.Join(dir, "animations.json"), out); err != nil {
			return err
		}
	}
	var bin []byte
	var sprites []vgSpriteOut
	for _, s := range a.Sprites {
		sprites = append(sprites, vgSpriteOut{Group: s.Group, Number: s.Number, Size: s.Size, Axis: s.Axis,
			PalIdx: s.Palette, Depth: s.Depth, BinOffset: len(bin), BinLen: len(s.Pix)})
		bin = append(bin, s.Pix...)
	}
	if err := os.WriteFile(filepath.Join(dir, "sprites.bin"), bin, 0o644); err != nil {
		return err
	}
	if err := vgWriteJSON(filepath.Join(dir, "sprites.json"), sprites); err != nil {
		return err
	}
	if err := vgWriteJSON(filepath.Join(dir, "palettes.json"), a.Palettes); err != nil {
		return err
	}
	if err := vgWriteJSON(filepath.Join(dir, "palette_table.json"), a.PaletteTable); err != nil {
		return err
	}
	if files["sound"] != "" {
		sounds, err := vgSounds(def, files)
		if err != nil {
			return err
		}
		var bin []byte
		var out []vgSoundOut
		for _, s := range sounds {
			out = append(out, vgSoundOut{Group: s.Group, Number: s.Number, SampleRate: s.Rate, NumChannels: s.Channels,
				Precision: s.Bytes, BinOffset: len(bin), BinLen: len(s.Wav)})
			bin = append(bin, s.Wav...)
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
