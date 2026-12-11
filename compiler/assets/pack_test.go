//go:build go1.22

package assets

import (
	"bytes"
	"math/rand"
	"testing"
)

// checkPack checks what Pack must hold, whatever the layout: each image's rectangle holds its pixels, its gutter
// repeats its edge, cells do not overlap and lie inside their atlas, identical images share one rectangle, and an
// image with no pixels has none. It gives the problems found.
func checkPack(imgs []Image, atlases []Atlas, placed []Placed) []string {
	var bad []string
	errf := func(i int, what string) { bad = append(bad, "image "+itoa(i)+": "+what) }
	owner := make([][]int, len(atlases))
	for a := range atlases {
		if len(atlases[a].Pix) != atlases[a].W*atlases[a].H {
			bad = append(bad, "atlas "+itoa(a)+": pixels not its size")
		}
		owner[a] = make([]int, atlases[a].W*atlases[a].H)
		for k := range owner[a] {
			owner[a][k] = -1
		}
	}
	seen := map[[5]int]int{}
	for i, im := range imgs {
		p := placed[i]
		if im.W == 0 || im.H == 0 {
			if p.Atlas != -1 {
				errf(i, "no pixels, yet placed")
			}
			continue
		}
		if p.Atlas < 0 || p.Atlas >= len(atlases) || p.W != im.W || p.H != im.H {
			errf(i, "placed wrong")
			continue
		}
		a := atlases[p.Atlas]
		if p.X < 1 || p.Y < 1 || p.X+p.W+1 > a.W || p.Y+p.H+1 > a.H {
			errf(i, "cell outside its atlas")
			continue
		}
		for cy := -1; cy <= im.H; cy++ {
			for cx := -1; cx <= im.W; cx++ {
				sx, sy := min(max(cx, 0), im.W-1), min(max(cy, 0), im.H-1)
				if a.Pix[(p.Y+cy)*a.W+p.X+cx] != im.Pix[sy*im.W+sx] {
					errf(i, "pixel or gutter differs")
					cy, cx = im.H, im.W
				}
			}
		}
		key := [5]int{p.Atlas, p.X, p.Y, p.W, p.H}
		if j, ok := seen[key]; ok {
			if !bytes.Equal(imgs[j].Pix, im.Pix) {
				errf(i, "shares image "+itoa(j)+"'s rectangle with other pixels")
			}
			continue
		}
		seen[key] = i
		for cy := -1; cy <= im.H; cy++ {
			for cx := -1; cx <= im.W; cx++ {
				k := (p.Y+cy)*a.W + p.X + cx
				if o := owner[p.Atlas][k]; o >= 0 {
					errf(i, "cell overlaps image "+itoa(o)+"'s")
					cy, cx = im.H, im.W
					continue
				}
				owner[p.Atlas][k] = i
			}
		}
	}
	return bad
}

func itoa(i int) string {
	if i < 0 {
		return "-" + itoa(-i)
	}
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}

func randomImages(r *rand.Rand, n int) []Image {
	var imgs []Image
	for i := 0; i < n; i++ {
		w, h := r.Intn(90), r.Intn(140)
		if r.Intn(8) == 0 {
			w, h = 0, r.Intn(3) // no pixels
		}
		if i > 0 && r.Intn(6) == 0 { // a linked sprite: the same pixels again
			imgs = append(imgs, imgs[r.Intn(i)])
			continue
		}
		pix := make([]byte, w*h)
		r.Read(pix)
		imgs = append(imgs, Image{w, h, pix})
	}
	return imgs
}

func TestPack(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for round := 0; round < 40; round++ {
		imgs := randomImages(r, 1+r.Intn(400))
		if round%10 == 9 { // one sprite larger than an atlas, which gets one of its own
			pix := make([]byte, 3*(MaxAtlas+5))
			r.Read(pix)
			imgs = append(imgs, Image{3, MaxAtlas + 5, pix})
		}
		atlases, placed := Pack(imgs)
		for _, b := range checkPack(imgs, atlases, placed) {
			t.Errorf("round %d: %s", round, b)
		}
		if round%10 == 9 {
			p := placed[len(imgs)-1]
			if a := atlases[p.Atlas]; a.W != 5 || a.H != MaxAtlas+7 {
				t.Errorf("round %d: the oversize sprite's atlas is %dx%d", round, a.W, a.H)
			}
		}
		for _, a := range atlases {
			if a.H > MaxAtlas && a.W != 5 {
				t.Errorf("round %d: an atlas %dx%d", round, a.W, a.H)
			}
		}
		again, placedAgain := Pack(imgs)
		if len(again) != len(atlases) {
			t.Fatalf("round %d: not deterministic", round)
		}
		for i := range placed {
			if placed[i] != placedAgain[i] {
				t.Fatalf("round %d: not deterministic", round)
			}
		}
	}
}

// TestPackCheckCatches: the check above finds each of five errors planted in a correct layout.
func TestPackCheckCatches(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	imgs := randomImages(r, 60)
	for len(imgs[0].Pix) == 0 {
		imgs = imgs[1:]
	}
	plants := map[string]func(a []Atlas, p []Placed){
		"a pixel":           func(a []Atlas, p []Placed) { a[p[0].Atlas].Pix[p[0].Y*a[p[0].Atlas].W+p[0].X]++ },
		"a gutter pixel":    func(a []Atlas, p []Placed) { a[p[0].Atlas].Pix[(p[0].Y-1)*a[p[0].Atlas].W+p[0].X]++ },
		"a rectangle moved": func(a []Atlas, p []Placed) { p[0].X++ },
		"two cells overlap": func(a []Atlas, p []Placed) { p[1] = p[0]; p[1].W, p[1].H = imgs[1].W, imgs[1].H },
		"an empty placed":   func(a []Atlas, p []Placed) { imgs[0].W = 0 },
	}
	for name, plant := range plants {
		saved := append([]Image{}, imgs...)
		atlases, placed := Pack(imgs)
		plant(atlases, placed)
		if len(checkPack(imgs, atlases, placed)) == 0 {
			t.Errorf("plant %q: not caught", name)
		}
		imgs = saved
	}
}
