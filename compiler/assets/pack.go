// Package assets lays a character's sprites out in texture atlases, for any engine's backend (plan 4, 6.1). Written for
// vibugen.
package assets

import (
	"crypto/sha256"
	"sort"
)

// MaxAtlas is an atlas's largest width and height. A sprite whose cell (its pixels and the gutter) is larger gets an
// atlas of its own, of its cell's size.
const MaxAtlas = 2048

// Image is one sprite's pixels, one byte each (palette indices), row by row.
type Image struct {
	W, H int
	Pix  []byte
}

// Atlas is one texture's pixels, one byte each, row by row.
type Atlas struct {
	W, H int
	Pix  []byte
}

// Placed is where a sprite's pixels went: the rectangle inside its atlas, a 1-pixel gutter around it. Atlas is -1 for
// a sprite with no pixels.
type Placed struct {
	Atlas      int
	X, Y, W, H int
}

// Pack lays the images out in atlases. Each sits in a cell one pixel larger on every side, the gutter, which repeats
// its edge: IKEMEN GO draws each sprite as a texture of its own, clamped at its edges (render_gl33.go, Texture_GL33
// SetData: CLAMP_TO_EDGE), so a sample that falls just outside a sprite's rectangle reads its edge, here as there.
// Images with the same size and pixels, linked sprites among them, are stored once. The layout is deterministic: it
// depends on the images alone.
func Pack(imgs []Image) ([]Atlas, []Placed) {
	placed := make([]Placed, len(imgs))
	type cell struct {
		w, h  int // with the gutter
		first int // the first image with these pixels
	}
	var cells []cell
	same := map[[32]byte]int{} // pixels -> cell
	cellOf := make([]int, len(imgs))
	for i, im := range imgs {
		if im.W == 0 || im.H == 0 {
			cellOf[i] = -1
			continue
		}
		h := sha256.New()
		h.Write([]byte{byte(im.W), byte(im.W >> 8), byte(im.W >> 16), byte(im.H), byte(im.H >> 8), byte(im.H >> 16)})
		h.Write(im.Pix)
		var k [32]byte
		copy(k[:], h.Sum(nil))
		c, ok := same[k]
		if !ok {
			c = len(cells)
			same[k] = c
			cells = append(cells, cell{im.W + 2, im.H + 2, i})
		}
		cellOf[i] = c
	}
	// tallest first, then widest, then in the images' order: shelves of like heights
	order := make([]int, len(cells))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		ca, cb := cells[order[a]], cells[order[b]]
		if ca.h != cb.h {
			return ca.h > cb.h
		}
		return ca.w > cb.w
	})
	// the width: a power of two no smaller than the widest cell that fits or the square of the cells' area, at most
	// MaxAtlas
	area, widest := 0, 0
	for _, c := range cells {
		if c.w <= MaxAtlas && c.h <= MaxAtlas {
			area += c.w * c.h
			widest = larger(widest, c.w)
		}
	}
	width := 1
	for width < MaxAtlas && (width < widest || width*width < area) {
		width *= 2
	}
	type at struct{ atlas, x, y int }
	pos := make([]at, len(cells))
	var atlases []Atlas
	cur, x, y, shelf := -1, 0, 0, 0
	for _, ci := range order {
		c := cells[ci]
		if c.w > MaxAtlas || c.h > MaxAtlas {
			atlases = append(atlases, Atlas{W: c.w, H: c.h})
			pos[ci] = at{len(atlases) - 1, 0, 0}
			continue
		}
		if cur >= 0 && x+c.w > width {
			x, y, shelf = 0, y+shelf, 0
		}
		if cur < 0 || y+c.h > MaxAtlas {
			atlases = append(atlases, Atlas{W: width})
			cur, x, y, shelf = len(atlases)-1, 0, 0, 0
		}
		pos[ci] = at{cur, x, y}
		atlases[cur].H = larger(atlases[cur].H, y+c.h)
		x += c.w
		shelf = larger(shelf, c.h)
	}
	for i := range atlases {
		atlases[i].Pix = make([]byte, atlases[i].W*atlases[i].H)
	}
	for ci, c := range cells {
		im, p := imgs[c.first], pos[ci]
		a := &atlases[p.atlas]
		for cy := 0; cy < c.h; cy++ {
			sy := clamp(cy-1, im.H-1)
			for cx := 0; cx < c.w; cx++ {
				sx := clamp(cx-1, im.W-1)
				a.Pix[(p.y+cy)*a.W+p.x+cx] = im.Pix[sy*im.W+sx]
			}
		}
	}
	for i := range imgs {
		if cellOf[i] < 0 {
			placed[i] = Placed{Atlas: -1}
			continue
		}
		p := pos[cellOf[i]]
		placed[i] = Placed{Atlas: p.atlas, X: p.x + 1, Y: p.y + 1, W: imgs[i].W, H: imgs[i].H}
	}
	return atlases, placed
}

// larger and clamp stand in for go 1.21's max and min: compiler/go.mod is go 1.20, as IKEMEN GO's is.
func larger(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// clamp is v held to 0..hi.
func clamp(v, hi int) int {
	if v < 0 {
		return 0
	}
	if v > hi {
		return hi
	}
	return v
}
