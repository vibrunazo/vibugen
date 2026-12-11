//go:build go1.22

package fixtures

import "math"

// The clean-room fixtures' shared art (tests/synthetic-fixtures/vg*), drawn here in code: flat shapes on two
// palettes, and three tones.
//
//	palette 1,1 and 1,2   index 0 transparent, 1 outline, 2 body, 3 light, 4 attack, 5 projectile, 6 helper
//	sprite 0,0            the body standing, 24x64, axis at its feet
//	sprite 200,0          the body attacking, an arm reaching 40 forward, 64x64, axis at its feet
//	sprite 1000,0         the projectile, a 12x12 disc, axis at its centre
//	sprite 2000,0         the helper, a 16x16 square, axis at its bottom centre
//	sound 0,0             a 660 Hz tone, 0.1 s, at 22050 a second
//	sound 1,0             a 450 Hz tone, 441 samples at 22050 a second: exactly 9 cycles (49 samples each), starting
//	                      and ending at 0, for the freqmul fixture
//	sound 1,1             the same tone for half a second: 11025 samples, exactly 225 cycles

var artColors = [2][7][3]byte{
	{{0, 0, 0}, {20, 20, 40}, {60, 120, 220}, {180, 210, 255}, {220, 40, 40}, {250, 220, 60}, {60, 200, 90}},
	{{0, 0, 0}, {40, 20, 20}, {230, 140, 40}, {255, 220, 170}, {150, 40, 220}, {60, 220, 250}, {200, 60, 160}},
}

// Art gives the shared palettes, sprites and sounds.
func Art() ([]Palette, []Sprite, []Sound) {
	var pals []Palette
	for i := range artColors {
		// artColors[i], not a range variable's copy: under go 1.20 one variable serves every iteration, and every
		// palette would hold the last one's colours (probe 31 found both palettes equal)
		pals = append(pals, Palette{Group: 1, Number: uint16(i + 1), Colors: artColors[i][:]})
	}
	rect := func(w, h int, fill func(x, y int) byte) []byte {
		p := make([]byte, w*h)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				p[y*w+x] = fill(x, y)
			}
		}
		return p
	}
	body := func(x, y, w, h int) byte {
		switch {
		case x == 0 || y == 0 || x == w-1 || y == h-1:
			return 1
		case x < 4 && y < 12:
			return 3
		}
		return 2
	}
	stand := rect(24, 64, func(x, y int) byte { return body(x, y, 24, 64) })
	attack := rect(64, 64, func(x, y int) byte {
		switch {
		case x < 24:
			return body(x, y, 24, 64)
		case y >= 20 && y < 28:
			if y == 20 || y == 27 || x == 63 {
				return 1
			}
			return 4
		}
		return 0
	})
	disc := rect(12, 12, func(x, y int) byte {
		dx, dy := float64(x)-5.5, float64(y)-5.5
		switch d := dx*dx + dy*dy; {
		case d > 36:
			return 0
		case d > 25:
			return 1
		}
		return 5
	})
	square := rect(16, 16, func(x, y int) byte {
		if x == 0 || y == 0 || x == 15 || y == 15 {
			return 1
		}
		return 6
	})
	sprs := []Sprite{
		{Group: 0, Number: 0, W: 24, H: 64, X: 12, Y: 63, Pix: stand},
		{Group: 200, Number: 0, W: 64, H: 64, X: 12, Y: 63, Pix: attack},
		{Group: 1000, Number: 0, W: 12, H: 12, X: 6, Y: 6, Pix: disc},
		{Group: 2000, Number: 0, W: 16, H: 16, X: 8, Y: 15, Pix: square},
	}
	tone := make([]int16, 2205)
	for i := range tone {
		tone[i] = int16(12000 * math.Sin(2*math.Pi*660*float64(i)/22050))
	}
	cycles := make([]int16, 441)
	for i := range cycles {
		cycles[i] = int16(12000 * math.Sin(2*math.Pi*float64(i)/49))
	}
	long := make([]int16, 11025)
	for i := range long {
		long[i] = int16(12000 * math.Sin(2*math.Pi*float64(i)/49))
	}
	return pals, sprs, []Sound{{Group: 0, Number: 0, Rate: 22050, Samples: tone},
		{Group: 1, Number: 0, Rate: 22050, Samples: cycles}, {Group: 1, Number: 1, Rate: 22050, Samples: long}}
}

// ArtFiles gives the shared art as the bytes of clean.sff and clean.snd.
func ArtFiles() (sff, snd []byte, err error) {
	pals, sprs, sounds := Art()
	if sff, err = SFF(pals, sprs); err != nil {
		return nil, nil, err
	}
	snd, err = SND(sounds)
	return sff, snd, err
}
