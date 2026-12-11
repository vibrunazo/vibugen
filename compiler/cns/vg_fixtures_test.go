//go:build go1.22

package cns

// The clean-room fixtures' sprite and sound writer (compiler/fixtures), read back with IKEMEN GO's own readers in the
// cut: every sprite's size, axis, palette and pixels, every palette's colours, every sound's format and samples.

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/gopxl/beep/v2/wav"

	"vibugen/compiler/fixtures"
)

func TestFixtureWriter(t *testing.T) {
	// palettes: 256 colours, and 5 (IKEMEN GO gives a palette at least 16 entries)
	var p256, p5 [][3]byte
	for i := 0; i < 256; i++ {
		p256 = append(p256, [3]byte{byte(i), byte(255 - i), byte(i * 7)})
	}
	for i := 0; i < 5; i++ {
		p5 = append(p5, [3]byte{byte(40 * i), 10, byte(200 - 30*i)})
	}
	pals := []fixtures.Palette{{Group: 1, Number: 1, Colors: p256}, {Group: 1, Number: 2, Colors: p5}}
	// sprites built to break RLE8: every value once (0x40..0x7f must be escaped), runs of 1, 63, 64 and 200, a
	// single pixel, a negative axis, the second palette
	every := make([]byte, 256)
	for i := range every {
		every[i] = byte(i)
	}
	var runs []byte
	for _, r := range []struct {
		n int
		v byte
	}{{63, 0x45}, {64, 0x80}, {200, 3}, {1, 0x7f}, {2, 0x40}, {1, 0}, {5, 255}} {
		runs = append(runs, bytes.Repeat([]byte{r.v}, r.n)...)
	}
	sprs := []fixtures.Sprite{
		{Group: 0, Number: 0, W: 16, H: 16, X: 8, Y: 15, Pix: every, Pal: 0},
		{Group: 0, Number: 1, W: len(runs), H: 1, X: -3, Y: -7, Pix: runs, Pal: 0},
		{Group: 9000, Number: 0, W: 1, H: 1, Pix: []byte{0x41}, Pal: 1},
		{Group: 5, Number: 2, W: 3, H: 2, X: 1, Y: 2, Pix: []byte{0, 1, 2, 3, 4, 0}, Pal: 1},
	}
	sff, err := fixtures.SFF(pals, sprs)
	if err != nil {
		t.Fatal(err)
	}
	sounds := []fixtures.Sound{
		{Group: 0, Number: 0, Rate: 22050, Samples: vgSine(440, 22050, 2205)},
		{Group: 7, Number: 3, Rate: 11025, Samples: []int16{-32768, -1, 0, 1, 32767, 100, -100, 12345}},
	}
	for len(sounds[1].Samples) < 64 { // IKEMEN GO reads no WAV under 128 bytes
		sounds[1].Samples = append(sounds[1].Samples, int16(len(sounds[1].Samples)*-517))
	}
	snd, err := fixtures.SND(sounds)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	sffPath, sndPath := filepath.Join(dir, "f.sff"), filepath.Join(dir, "f.snd")
	if err := os.WriteFile(sffPath, sff, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sndPath, snd, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := loadSff(sffPath, true, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.sprites) != len(sprs) {
		t.Errorf("%d sprites read, %d written", len(got.sprites), len(sprs))
	}
	for _, w := range sprs {
		s := got.sprites[[2]uint16{w.Group, w.Number}]
		if s == nil {
			t.Errorf("sprite %d,%d not read", w.Group, w.Number)
			continue
		}
		if s.Size != [2]uint16{uint16(w.W), uint16(w.H)} || s.Offset != [2]int16{w.X, w.Y} || s.palidx != w.Pal ||
			!bytes.Equal(s.vgPix, w.Pix) {
			t.Errorf("sprite %d,%d: size %v axis %v palette %d, pixels equal %v", w.Group, w.Number, s.Size, s.Offset,
				s.palidx, bytes.Equal(s.vgPix, w.Pix))
		}
	}
	for i, p := range pals {
		pal := got.palList.palettes[i]
		size := 16
		for size < len(p.Colors) {
			size *= 2
		}
		if len(pal) != size {
			t.Errorf("palette %d: %d entries, want %d", i, len(pal), size)
			continue
		}
		for k, c := range pal {
			var want uint32
			if k < len(p.Colors) {
				want = uint32(p.Colors[k][2])<<16 | uint32(p.Colors[k][1])<<8 | uint32(p.Colors[k][0])
			}
			if k > 0 { // v2.00: index 0 transparent, every other opaque
				want |= 255 << 24
			}
			if c != want {
				t.Errorf("palette %d colour %d: %08x, want %08x", i, k, c, want)
				break
			}
		}
	}

	gs, err := LoadSnd(sndPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(gs.table) != len(sounds) {
		t.Errorf("%d sounds read, %d written", len(gs.table), len(sounds))
	}
	for _, w := range sounds {
		s := gs.table[[2]int32{w.Group, w.Number}]
		if s == nil {
			t.Errorf("sound %d,%d not read", w.Group, w.Number)
			continue
		}
		if int(s.format.SampleRate) != w.Rate || s.format.NumChannels != 1 || s.format.Precision != 2 {
			t.Errorf("sound %d,%d: format %+v", w.Group, w.Number, s.format)
		}
		// decoded as the engine decodes it
		st, _, err := wav.Decode(bytes.NewReader(s.wavData))
		if err != nil {
			t.Fatal(err)
		}
		buf := make([][2]float64, len(w.Samples)+8)
		n, _ := st.Stream(buf)
		if n != len(w.Samples) {
			t.Errorf("sound %d,%d: %d samples decoded, %d written", w.Group, w.Number, n, len(w.Samples))
		}
		for i := 0; i < n && i < len(w.Samples); i++ {
			if want := float64(w.Samples[i]) / 32768; math.Abs(buf[i][0]-want) > 1e-9 {
				t.Errorf("sound %d,%d sample %d: %v, want %v", w.Group, w.Number, i, buf[i][0], want)
				break
			}
		}
	}
}

// vgSine generates n samples of a sine at freq Hz, at half amplitude.
func vgSine(freq, rate float64, n int) []int16 {
	out := make([]int16, n)
	for i := range out {
		out[i] = int16(16384 * math.Sin(2*math.Pi*freq*float64(i)/rate))
	}
	return out
}
