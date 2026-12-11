package cns

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
)

type TransType int32

const (
	TT_none TransType = iota
	TT_add
	TT_sub
	TT_subadd
	TT_default
)

type Palette struct {
	palList PaletteList
}

func newPaldata() (p *Palette) {
	p = &Palette{}
	p.palList.init()
	// Pre-allocation creates false positives when checking if a palette exists
	//for i := uint16(1); i <= uint16(sys.cfg.Config.PaletteMax); i++ {
	//	p.palList.PalTable[[...]uint16{1, i}], _ = p.palList.NewPal()
	//}
	return
}

type PaletteList struct {
	palettes      [][]uint32        // The actual (unordered) palettes
	paletteMap    []int             // Logical index to actual index mapping. For remapping
	PalTable      map[[2]uint16]int // Group/index key to original index value
	numcols       map[[2]uint16]int
	PalTex        []Texture
	duplicatePals map[int][]int
}

func (pl *PaletteList) init() {
	pl.palettes = nil
	pl.paletteMap = nil
	pl.PalTable = make(map[[2]uint16]int)
	pl.numcols = make(map[[2]uint16]int)
	pl.PalTex = nil
	pl.duplicatePals = make(map[int][]int)
}

func (pl *PaletteList) SetSource(i int, p []uint32) {
	if i < 0 {
		return
	}

	// Allocate capacity everywhere
	for len(pl.palettes) <= i {
		pl.palettes = append(pl.palettes, nil)
	}
	for len(pl.paletteMap) <= i {
		pl.paletteMap = append(pl.paletteMap, len(pl.paletteMap))
	}
	for len(pl.PalTex) <= i {
		pl.PalTex = append(pl.PalTex, nil)
	}

	// Now that all three are guaranteed, assign the data
	pl.palettes[i] = p
	pl.paletteMap[i] = i
}

func (pl *PaletteList) NewPal() (i int, p []uint32) {
	i, p = len(pl.palettes), make([]uint32, 256)
	pl.SetSource(i, p)
	return
}

func (pl *PaletteList) Get(i int) []uint32 {
	if len(pl.paletteMap) == 0 {
		return nil
	}
	if i < 0 || i >= len(pl.paletteMap) {
		i = 0
	}
	return pl.palettes[pl.paletteMap[i]]
}

func (pl *PaletteList) Remap(source int, destination int) {
	pl.paletteMap[source] = destination
}

func (pl *PaletteList) ResetRemap() {
	for i := range pl.paletteMap {
		pl.paletteMap[i] = i
	}
}

func (pl *PaletteList) GetPalMap() []int {
	pm := make([]int, len(pl.paletteMap))
	copy(pm, pl.paletteMap)
	return pm
}

func NewTextureFromPalette(pal []uint32) Texture {
	return nil
}

func readActPalette(filename string) ([]uint32, error) {
	f, err := OpenFile(filename)
	if err != nil {
		return nil, err
	}
	defer func() {
		chk(f.Close())
	}()

	// Standard size is 256 colors * 3 bytes = 768 bytes
	const actSize = 768
	data := make([]byte, actSize)

	// Read as much as possible
	// If file is smaller, we just process what we got
	n, err := io.ReadFull(f, data)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return nil, err
	}

	// Always return a 256-color palette
	pal := make([]uint32, 256)

	// Process bytes sequentially, but assign them in reverse order
	count := n / 3
	for i := 0; i < count; i++ {
		offset := i * 3
		r := data[offset]
		g := data[offset+1]
		b := data[offset+2]

		// Calculate reverse index
		destIdx := 255 - i
		if destIdx < 0 {
			break
		}

		var alpha byte = 255
		if destIdx == 0 {
			alpha = 0 // Index 0 is transparent
		}

		pal[destIdx] = uint32(alpha)<<24 | uint32(b)<<16 | uint32(g)<<8 | uint32(r)
	}

	return pal, nil
}

type Sprite struct {
	vgPix    []byte
	vgDepth  int32
	Pal      []uint32
	Group    uint16 // Group index: valid range 0–65535
	Number   uint16 // Sprite index: valid range 0–65535
	Size     [2]uint16
	Offset   [2]int16
	palidx   int
	rle      int
	coldepth byte
}

func newSprite() *Sprite {
	return &Sprite{palidx: -1}
}

/*
	func loadFromSff(filename string, g, n int16) (*Sprite, error) {
		s := newSprite()
		f, err := os.Open(filename)
		if err != nil {
			return nil, err
		}
		defer func() { chk(f.Close()) }()
		h := &SffHeader{}
		var lofs, tofs uint32
		if err := h.Read(f, &lofs, &tofs); err != nil {
			return nil, err
		}
		var shofs, xofs, size uint32 = h.FirstSpriteHeaderOffset, 0, 0
		var indexOfPrevious uint16
		pl := &PaletteList{}
		pl.init()
		foo := func() error {
			switch h.Version[0] {
			case 1:
				if err := s.readHeader(f, &xofs, &size, &indexOfPrevious); err != nil {
					return err
				}
			case 2:
				if err := s.readHeaderV2(f, &xofs, &size,
					lofs, tofs, &indexOfPrevious); err != nil {
					return err
				}
			}
			return nil
		}
		var dummy *Sprite
		var newSubHeaderOffset []uint32
		newSubHeaderOffset = append(newSubHeaderOffset, shofs)
		i := 0
		for ; i < int(h.NumberOfSprites); i++ {
			newSubHeaderOffset = append(newSubHeaderOffset, shofs)
			f.Seek(int64(shofs), 0)
			if err := foo(); err != nil {
				return nil, err
			}
			if s.palidx < 0 || s.Group == g && s.Number == n {
				ip := len(newSubHeaderOffset)
				for size == 0 {
					if int(indexOfPrevious) >= ip {
						return nil, Error("link is invalid")
					}
					ip = int(indexOfPrevious)
					if h.Version[0] == 1 {
						shofs = newSubHeaderOffset[ip]
					} else {
						shofs = h.FirstSpriteHeaderOffset + uint32(ip)*28
					}
					f.Seek(int64(shofs), 0)
					if err := foo(); err != nil {
						return nil, err
					}
				}
				switch h.Version[0] {
				case 1:
					if err := s.read(f, h, int64(shofs+32), size, xofs, dummy,
						pl, false); err != nil {
						return nil, err
					}
				case 2:
					if err := s.readV2(f, int64(xofs), size); err != nil {
						return nil, err
					}
				}
				if s.Group == g && s.Number == n {
					break
				}
				dummy = &Sprite{palidx: s.palidx}
			}
			if h.Version[0] == 1 {
				shofs = xofs
			} else {
				shofs += 28
			}
		}
		if i == int(h.NumberOfSprites) {
			return nil, Error(fmt.Sprintf("Sprite not found: %v, %v", g, n))
		}
		if h.Version[0] == 1 {
			s.Pal = pl.Get(s.palidx)
			s.palidx = -1
			return s, nil
		}
		if s.coldepth <= 8 {
			read := func(x interface{}) error {
				return binary.Read(f, binary.LittleEndian, x)
			}
			size = 0
			indexOfPrevious = uint16(s.palidx)
			ip := indexOfPrevious + 1
			for size == 0 && ip != indexOfPrevious {
				ip = indexOfPrevious
				shofs = h.FirstPaletteHeaderOffset + uint32(ip)*16
				f.Seek(int64(shofs)+6, 0)
				if err := read(&indexOfPrevious); err != nil {
					return nil, err
				}
				if err := read(&xofs); err != nil {
					return nil, err
				}
				if err := read(&size); err != nil {
					return nil, err
				}
			}
			f.Seek(int64(lofs+xofs), 0)
			s.Pal = make([]uint32, 256)
			var rgba [4]byte
			for i := 0; i < int(size)/4 && i < len(s.Pal); i++ {
				if err := read(rgba[:]); err != nil {
					return nil, err
				}
				if h.Version[2] == 0 {
					rgba[3] = 255
				}
				s.Pal[i] = uint32(rgba[3])<<24 | uint32(rgba[2])<<16 | uint32(rgba[1])<<8 | uint32(rgba[0])
			}
			s.palidx = -1
		}
		return s, nil
	}
*/

func (s *Sprite) shareCopy(src *Sprite) {
	s.Pal = src.Pal
	s.Size = src.Size

	// Copy palette index if it's not defined yet
	if s.palidx < 0 {
		s.palidx = src.palidx
	}
	s.coldepth = src.coldepth

	// We must defer copying the texture during the main thread
	// Otherwise we can end up copying a nil texture over the good one or other race condition bugs
	s.vgPix, s.vgDepth = src.vgPix, src.vgDepth

	//s.paltemp = src.paltemp
	//s.PalTex = src.PalTex
}

func (s *Sprite) SetPxl(px []byte) {
	s.vgPix, s.vgDepth = px, 8
}

func (s *Sprite) SetRaw(data []byte, sprWidth int32, sprHeight int32, sprDepth int32) {
	s.vgPix, s.vgDepth = data, sprDepth
}

func (s *Sprite) readHeader(r io.Reader, ofs, size *uint32, link *uint16) error {
	read := func(x interface{}) error {
		return binary.Read(r, binary.LittleEndian, x)
	}
	if err := read(ofs); err != nil {
		return err
	}
	if err := read(size); err != nil {
		return err
	}
	if err := read(s.Offset[:]); err != nil {
		return err
	}
	if err := read(&s.Group); err != nil {
		return err
	}
	if err := read(&s.Number); err != nil {
		return err
	}
	if err := read(link); err != nil {
		return err
	}
	return nil
}

func (s *Sprite) readPcxHeader(r io.ReadSeeker, offset int64) error {
	if _, err := r.Seek(offset, io.SeekStart); err != nil {
		return fmt.Errorf("readPcxHeader seek error: %w", err)
	}
	read := func(rd io.Reader, x interface{}) error { // Helper takes io.Reader
		return binary.Read(rd, binary.LittleEndian, x)
	}
	var dummy uint16
	if err := read(r, &dummy); err != nil {
		return err
	}
	var encoding, bpp byte
	if err := read(r, &encoding); err != nil {
		return err
	}
	if err := read(r, &bpp); err != nil {
		return err
	}
	if bpp != 8 {
		return Error(fmt.Sprintf("Invalid PCX color depth: expected 8-bit, got %v", bpp))
	}
	var rect [4]uint16
	if err := read(r, rect[:]); err != nil {
		return err
	}
	if _, err := r.Seek(offset+66, io.SeekStart); err != nil { // Use r.Seek
		return fmt.Errorf("readPcxHeader seek to bpl error: %w", err)
	}
	var bpl uint16
	if err := read(r, &bpl); err != nil {
		return err
	}
	s.Size[0] = rect[2] - rect[0] + 1
	s.Size[1] = rect[3] - rect[1] + 1
	if encoding == 1 {
		s.rle = int(bpl)
	} else {
		s.rle = 0
	}
	return nil
}

func (s *Sprite) RlePcxDecode(rle []byte) (p []byte) {
	if len(rle) == 0 || s.rle <= 0 {
		return rle
	}
	p = make([]byte, int(s.Size[0])*int(s.Size[1]))
	i, j, k, w := 0, 0, 0, int(s.Size[0])
	for j < len(p) {
		n, d := 1, rle[i]
		if i < len(rle)-1 {
			i++
		}
		if d >= 0xc0 {
			n = int(d & 0x3f)
			d = rle[i]
			if i < len(rle)-1 {
				i++
			}
		}
		for ; n > 0; n-- {
			if k < w && j < len(p) {
				p[j] = d
				j++
			}
			k++
			if k == s.rle {
				k = 0
				n = 1
			}
		}
	}
	s.rle = 0
	return
}

func (s *Sprite) read(f io.ReadSeeker, sh *SffHeader, offset int64, datasize uint32,
	nextSubheader uint32, prev *Sprite, pl *PaletteList, isCharFirstSprite bool) error {

	read := func(x interface{}) error {
		return binary.Read(f, binary.LittleEndian, x)
	}
	var ps byte
	if err := read(&ps); err != nil {
		return err
	}
	paletteSame := ps != 0 && prev != nil
	if err := s.readPcxHeader(f, offset); err != nil {
		return err
	}
	pcxDataStart := offset + 128

	var px []byte
	var paletteOffset int64

	if isCharFirstSprite {
		// Preserve legacy SFFv1 handling for the character's 0,0 sprite
		if int64(nextSubheader) > offset {
			datasize = nextSubheader - uint32(offset)
		}

		rleSize := int64(datasize) - 128
		if rleSize < 0 {
			rleSize = 0
		}

		px = make([]byte, rleSize)
		f.Seek(pcxDataStart, io.SeekStart)

		if err := read(px); err != nil {
			return err
		}

		paletteOffset = offset + int64(datasize) - 768
	} else {
		// Use the padding-safe handling for regular SFFv1 sprites
		var blockEnd int64
		if int64(nextSubheader) > offset {
			blockEnd = int64(nextSubheader)
		} else {
			blockEnd = offset + int64(datasize)
		}

		if paletteSame {
			paletteOffset = blockEnd
		} else {
			var b [1]byte
			paletteOffset = -1

			for pos := blockEnd - 769; pos >= pcxDataStart; pos-- {
				f.Seek(pos, io.SeekStart)

				if _, err := f.Read(b[:]); err != nil {
					return err
				}

				if b[0] == 0x0C {
					paletteOffset = pos
					break
				}
			}

			if paletteOffset < 0 {
				paletteOffset = blockEnd - 769
			}
		}

		rleSize := paletteOffset - pcxDataStart
		if rleSize < 0 {
			rleSize = 0
		}

		px = make([]byte, rleSize)
		f.Seek(pcxDataStart, io.SeekStart)

		if err := read(px); err != nil {
			return err
		}
	}

	if paletteSame {
		s.palidx = prev.palidx
		if s.palidx < 0 {
			s.palidx, _ = pl.NewPal()
		}
	} else {
		var pal []uint32
		s.palidx, pal = pl.NewPal()
		f.Seek(paletteOffset, io.SeekStart)
		// The regular path finds the 0x0C marker, while the legacy
		// character path points directly at the palette
		if !isCharFirstSprite {
			f.Seek(1, io.SeekCurrent)
		}
		var rgb [3]byte
		for i := range pal {
			if err := read(rgb[:]); err != nil {
				return err
			}
			var alpha byte = 255
			if i == 0 {
				alpha = 0
			}
			pal[i] = uint32(alpha)<<24 | uint32(rgb[2])<<16 | uint32(rgb[1])<<8 | uint32(rgb[0])
		}
	}
	s.SetPxl(s.RlePcxDecode(px))
	return nil
}

func (s *Sprite) readHeaderV2(r io.Reader, ofs *uint32, size *uint32,
	lofs uint32, tofs uint32, link *uint16) error {
	read := func(x interface{}) error {
		return binary.Read(r, binary.LittleEndian, x)
	}
	if err := read(&s.Group); err != nil {
		return err
	}
	if err := read(&s.Number); err != nil {
		return err
	}
	if err := read(s.Size[:]); err != nil {
		return err
	}
	if err := read(s.Offset[:]); err != nil {
		return err
	}
	if err := read(link); err != nil {
		return err
	}
	var format byte
	if err := read(&format); err != nil {
		return err
	}
	s.rle = -int(format)
	if err := read(&s.coldepth); err != nil {
		return err
	}
	if err := read(ofs); err != nil {
		return err
	}
	if err := read(size); err != nil {
		return err
	}
	var tmp uint16
	if err := read(&tmp); err != nil {
		return err
	}
	s.palidx = int(tmp)
	if err := read(&tmp); err != nil {
		return err
	}
	if tmp&1 == 0 {
		*ofs += lofs
	} else {
		*ofs += tofs
	}
	return nil
}

func (s *Sprite) Rle8Decode(rle []byte) (p []byte) {
	if len(rle) == 0 {
		return rle
	}
	p = make([]byte, int(s.Size[0])*int(s.Size[1]))
	i, j := 0, 0
	for j < len(p) {
		n, d := 1, rle[i]
		if i < len(rle)-1 {
			i++
		}
		if d&0xc0 == 0x40 {
			n = int(d & 0x3f)
			d = rle[i]
			if i < len(rle)-1 {
				i++
			}
		}
		for ; n > 0; n-- {
			if j < len(p) {
				p[j] = d
				j++
			}
		}
	}
	return
}

func (s *Sprite) Rle5Decode(rle []byte) (p []byte) {
	if len(rle) == 0 {
		return rle
	}
	p = make([]byte, int(s.Size[0])*int(s.Size[1]))
	i, j := 0, 0
	for j < len(p) {
		rl := int(rle[i])
		if i < len(rle)-1 {
			i++
		}
		dl := int(rle[i] & 0x7f)
		c := byte(0)
		if rle[i]>>7 != 0 {
			if i < len(rle)-1 {
				i++
			}
			c = rle[i]
		}
		if i < len(rle)-1 {
			i++
		}
		for {
			if j < len(p) {
				p[j] = c
				j++
			}
			rl--
			if rl < 0 {
				dl--
				if dl < 0 {
					break
				}
				c = rle[i] & 0x1f
				rl = int(rle[i] >> 5)
				if i < len(rle)-1 {
					i++
				}
			}
		}
	}
	return
}

func (s *Sprite) Lz5Decode(rle []byte) (p []byte) {
	if len(rle) == 0 {
		return rle
	}
	p = make([]byte, int(s.Size[0])*int(s.Size[1]))
	i, j, n := 0, 0, 0
	ct, cts, rb, rbc := rle[i], uint(0), byte(0), uint(0)
	if i < len(rle)-1 {
		i++
	}
	for j < len(p) {
		d := int(rle[i])
		if i < len(rle)-1 {
			i++
		}
		if ct&byte(1<<cts) != 0 {
			if d&0x3f == 0 {
				d = (d<<2 | int(rle[i])) + 1
				if i < len(rle)-1 {
					i++
				}
				n = int(rle[i]) + 2
				if i < len(rle)-1 {
					i++
				}
			} else {
				rb |= byte(d & 0xc0 >> rbc)
				rbc += 2
				n = int(d & 0x3f)
				if rbc < 8 {
					d = int(rle[i]) + 1
					if i < len(rle)-1 {
						i++
					}
				} else {
					d = int(rb) + 1
					rb, rbc = 0, 0
				}
			}
			for {
				if j < len(p) {
					p[j] = p[j-d]
					j++
				}
				n--
				if n < 0 {
					break
				}
			}
		} else {
			if d&0xe0 == 0 {
				n = int(rle[i]) + 8
				if i < len(rle)-1 {
					i++
				}
			} else {
				n = d >> 5
				d &= 0x1f
			}
			for ; n > 0; n-- {
				if j < len(p) {
					p[j] = byte(d)
					j++
				}
			}
		}
		cts++
		if cts >= 8 {
			ct, cts = rle[i], 0
			if i < len(rle)-1 {
				i++
			}
		}
	}
	return
}

func (s *Sprite) readV2(f io.ReadSeeker, offset int64, datasize uint32) error {
	var px []byte
	var isRaw bool = false

	if s.rle > 0 {
		return nil

	} else if s.rle == 0 {
		f.Seek(offset, 0)
		px = make([]uint8, datasize)
		binary.Read(f, binary.LittleEndian, px)

		switch s.coldepth {
		case 8:
			// Do nothing, px is already in the expected format
		case 24, 32:
			isRaw = true
			s.SetRaw(px, int32(s.Size[0]), int32(s.Size[1]), int32(s.coldepth))
		default:
			return Error("Unknown color depth")
		}

	} else {
		f.Seek(offset+4, 0)
		format := -s.rle

		var rgba *image.RGBA
		var rect image.Rectangle

		if 2 <= format && format <= 4 {
			if datasize < 4 {
				datasize = 4
			}
			px = make([]byte, datasize-4)
			if err := binary.Read(f, binary.LittleEndian, px); err != nil {
				panic(err)
				//return err
			}
		}

		switch format {
		case 2:
			px = s.Rle8Decode(px)
		case 3:
			px = s.Rle5Decode(px)
		case 4:
			px = s.Lz5Decode(px)
		case 10:
			img, err := png.Decode(f)
			if err != nil {
				return err
			}
			pi, ok := img.(*image.Paletted)
			if ok {
				px = pi.Pix
			}
		case 11, 12:
			var ok bool = false
			isRaw = true

			// Decode PNG image to RGBA
			img, err := png.Decode(f)
			if err != nil {
				return err
			}

			rect = img.Bounds()
			rgba, ok = img.(*image.RGBA)

			if !ok {
				rgba = image.NewRGBA(rect)
				draw.Draw(rgba, rect, img, rect.Min, draw.Src)
			}
			s.SetRaw(rgba.Pix, int32(rect.Max.X-rect.Min.X), int32(rect.Max.Y-rect.Min.Y), 32)
		default:
			return Error("Unknown format")
		}
	}

	if !isRaw {
		s.SetPxl(px)
	}
	return nil
}

type SffHeader struct {
	Version                  [4]byte // verhi, verlo1, verlo2, verlo3
	FirstSpriteHeaderOffset  uint32
	FirstPaletteHeaderOffset uint32
	NumberOfSprites          uint32
	NumberOfPalettes         uint32
}

func (sh *SffHeader) Read(r io.Reader, lofs *uint32, tofs *uint32) error {
	buf := make([]byte, 12)
	n, err := r.Read(buf)
	if err != nil {
		return err
	}
	// Read signature
	if string(buf[:n]) != "ElecbyteSpr\x00" {
		return Error("Unrecognized SFF file, invalid header")
	}

	read := func(x interface{}) error {
		return binary.Read(r, binary.LittleEndian, x)
	}

	// Read verlo3
	if err := read(&sh.Version[3]); err != nil {
		return err
	}
	// Read verlo2
	if err := read(&sh.Version[2]); err != nil {
		return err
	}
	// Read verlo1
	if err := read(&sh.Version[1]); err != nil {
		return err
	}
	// Read verhi
	if err := read(&sh.Version[0]); err != nil {
		return err
	}

	var dummy uint32
	if err := read(&dummy); err != nil {
		return err
	}

	switch sh.Version[0] {
	case 1:
		sh.FirstPaletteHeaderOffset, sh.NumberOfPalettes = 0, 0
		if err := read(&sh.NumberOfSprites); err != nil {
			return err
		}
		if err := read(&sh.FirstSpriteHeaderOffset); err != nil {
			return err
		}
		if err := read(&dummy); err != nil {
			return err
		}
	case 2:
		for i := 0; i < 4; i++ {
			if err := read(&dummy); err != nil {
				return err
			}
		}
		if err := read(&sh.FirstSpriteHeaderOffset); err != nil {
			return err
		}
		if err := read(&sh.NumberOfSprites); err != nil {
			return err
		}
		if err := read(&sh.FirstPaletteHeaderOffset); err != nil {
			return err
		}
		if err := read(&sh.NumberOfPalettes); err != nil {
			return err
		}
		if err := read(lofs); err != nil {
			return err
		}
		if err := read(&dummy); err != nil {
			return err
		}
		if err := read(tofs); err != nil {
			return err
		}
	default:
		return Error("Unrecognized SFF version")
	}

	return nil
}

type Sff struct {
	header   SffHeader
	sprites  map[[2]uint16]*Sprite
	palList  PaletteList
	filename string
}

func newSff() (s *Sff) {
	s = &Sff{sprites: make(map[[2]uint16]*Sprite)}
	s.palList.init()
	// Pre-allocation creates false positives when checking if a palette exists
	//for i := uint16(1); i <= uint16(sys.cfg.Config.PaletteMax); i++ {
	//	s.palList.PalTable[[...]uint16{1, i}], _ = s.palList.NewPal()
	//}
	return
}

// Find an already loaded SFF we can borrow. Replaces SFF caching
func findActiveSff(filename string) *Sff {
	// This would be clean, but it'd make multiple instances of the same character all do a full SFF reload
	//if sys.reloadFlg {
	//	return nil
	//}

	// Scan characters
	for i := range sys.cgi {
		if sys.cgi[i].sff != nil && sys.cgi[i].sff.filename == filename {
			return sys.cgi[i].sff
		}
	}

	// Scan stage
	if sys.stage != nil && sys.stage.sff != nil && sys.stage.sff.filename == filename {
		return sys.stage.sff
	}

	// Scan common FX
	for _, ffx := range sys.ffx {
		if ffx != nil && ffx.sff != nil && ffx.sff.filename == filename {
			return ffx.sff
		}
	}

	return nil
}

// Deep loaders should be able to abort quickly when pre-match load is canceled.
func loadingCanceled() bool {
	return sys.loader.cancelRequested() || sys.gameEnd || sys.loader.state == LS_Cancel
}

// Loads the full SFF file
func loadSff(filename string, char bool, isMainThread bool, isActPal bool) (*Sff, error) {
	if loadingCanceled() {
		return nil, ErrLoadingCanceled
	}
	// Borrow an existing SFF if possible
	if s := findActiveSff(filename); s != nil {
		return s, nil
	}

	s := newSff()
	s.filename = filename

	f, err := OpenFile(filename)
	if err != nil {
		return nil, err
	}

	defer func() {
		chk(f.Close())
	}()

	var lofs, tofs uint32
	if err := s.header.Read(f, &lofs, &tofs); err != nil {
		return nil, err
	}

	// Load SFFv2 palettes
	if err := s.loadPalettes(f, lofs); err != nil {
		return nil, err
	}

	// Load sprites
	spriteList := make([]*Sprite, int(s.header.NumberOfSprites))
	var prev *Sprite
	shofs := int64(s.header.FirstSpriteHeaderOffset)
	for i := 0; i < len(spriteList); i++ {
		if loadingCanceled() {
			return nil, ErrLoadingCanceled
		}
		f.Seek(shofs, 0)
		spriteList[i] = newSprite()
		var xofs, size uint32
		var indexOfPrevious uint16
		switch s.header.Version[0] {
		case 1:
			if err := spriteList[i].readHeader(f, &xofs, &size,
				&indexOfPrevious); err != nil {
				return nil, err
			}
		case 2:
			if err := spriteList[i].readHeaderV2(f, &xofs, &size,
				lofs, tofs, &indexOfPrevious); err != nil {
				return nil, err
			}
		}
		if size == 0 {
			if int(indexOfPrevious) < i {
				dst, src := spriteList[i], spriteList[int(indexOfPrevious)]
				if loadingCanceled() {
					return nil, ErrLoadingCanceled
				}
				// Moved to shareCopy() itself
				//sys.mainThreadTask <- func() {
				dst.shareCopy(src)
				//}
			} else {
				spriteList[i].palidx = 0 // index out of range
			}
		} else {
			switch s.header.Version[0] {
			case 1:
				isCharFirstSprite := char && (prev == nil || spriteList[i].Group == 0 && spriteList[i].Number == 0)
				if err := spriteList[i].read(f, &s.header, shofs+32, size,
					xofs, prev, &s.palList, isCharFirstSprite); err != nil {
					return nil, err
				}
				if isActPal {
					if spriteList[i].Group == 0 && spriteList[i].Number == 0 {
						spriteList[i].Pal = nil
						spriteList[i].palidx = 0
					}
				}
			case 2:
				if err := spriteList[i].readV2(f, int64(xofs), size); err != nil {
					return nil, err
				}
			}
			prev = spriteList[i]
		}
		if s.sprites[[2]uint16{spriteList[i].Group, spriteList[i].Number}] != nil {
			LogMessage("WARNING: Duplicate sprite key in %v: %v,%v (index %v ignored)", filename, spriteList[i].Group, spriteList[i].Number, i)
		} else {
			s.sprites[[2]uint16{spriteList[i].Group, spriteList[i].Number}] = spriteList[i]
		}
		if s.header.Version[0] == 1 {
			shofs = int64(xofs)
		} else {
			shofs += 28
		}
		if isMainThread {
			if loadingCanceled() {
				return nil, ErrLoadingCanceled
			}
			sys.runMainThreadTask()
		}
	}
	if loadingCanceled() {
		return nil, ErrLoadingCanceled
	}

	return s, nil
}

// Loads all of a v2 SFF's palettes
// We also load all of them when preloading to avoid issues
// https://github.com/ikemen-engine/Ikemen-GO/issues/3460
func (s *Sff) loadPalettes(f io.ReadSeeker, lofs uint32) error {
	if s.header.Version[0] == 1 {
		return nil
	}

	read := func(x interface{}) error {
		return binary.Read(f, binary.LittleEndian, x)
	}

	uniquePals := make(map[[2]uint16]int)

	for i := 0; i < int(s.header.NumberOfPalettes); i++ {
		if loadingCanceled() {
			return ErrLoadingCanceled
		}
		f.Seek(int64(s.header.FirstPaletteHeaderOffset)+int64(i*16), 0)
		var gn [3]uint16
		if err := read(gn[:]); err != nil {
			return err
		}
		var link uint16
		if err := read(&link); err != nil {
			return err
		}
		var ofs, plSize uint32
		if err := read(&ofs); err != nil {
			return err
		}
		if err := read(&plSize); err != nil {
			return err
		}
		var pal []uint32
		var idx int
		if old, ok := uniquePals[[2]uint16{gn[0], gn[1]}]; ok {
			// Duplicate key
			idx = old
			pal = s.palList.Get(old)
			LogMessage("WARNING: Duplicate palette key in %v: %v,%v (%v/%v)", s.filename, gn[0], gn[1], i+1, s.header.NumberOfPalettes)
		} else if plSize == 0 {
			// Linked palette
			idx = int(link)
			pal = s.palList.Get(idx)
		} else {
			// Unique palette
			var err error
			pal, err = s.ReadPalette(f, int64(lofs+ofs), plSize)
			if err != nil {
				return err
			}
			idx = i
		}
		uniquePals[[2]uint16{gn[0], gn[1]}] = idx
		s.palList.SetSource(i, pal)
		s.palList.PalTable[[2]uint16{gn[0], gn[1]}] = idx

		// Track SFFv2 palette entries that share the same physical palette.
		if idx != i {
			s.palList.duplicatePals[idx] = append(s.palList.duplicatePals[idx], i)
		}
		// Number of colors as specified in the SFF
		// We'll use a length check later instead because that's more reliable
		s.palList.numcols[[2]uint16{gn[0], gn[1]}] = int(gn[2])

		// This no longer seems necessary after merging select screen and ingame palette codes
		// Clear conflicting selectable palette mapping
		//if i <= sys.cfg.Config.PaletteMax &&
		//	s.palList.PalTable[[2]uint16{1, uint16(i+1)}] == s.palList.PalTable[[2]uint16{gn[0], gn[1]}] &&
		//	(gn[0] != 1 || gn[1] != uint16(i+1)) {
		//	s.palList.PalTable[[2]uint16{1, uint16(i+1)}] = -1
		//}
	}

	return nil
}

// Read one SFFv2 palette
func (s *Sff) ReadPalette(f io.ReadSeeker, offset int64, size uint32) ([]uint32, error) {
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}

	// Check how many colors are actually in the palette
	rawCount := int(size) / 4

	// Calculate necessary color depth in powers of 2 (optional)
	depth := 1
	for depth < rawCount {
		depth *= 2
	}

	// Clamp to hard limits
	if depth < 16 {
		depth = 16
	}
	if depth > 256 {
		depth = 256
	}

	// Allocate only what we need
	// Previously Ikemen always allocated 256 colors, but because of RemapPal we must respect the original color count
	pal := make([]uint32, depth)

	// Read the actual data
	// Loop through the entire allocated palette, not just the colors found in the file
	for i := 0; i < len(pal); i++ {
		var rgba [4]byte

		// Only read from file while within bounds
		// If len(pal) > rawCount the rest will default to 0's
		if i < rawCount {
			if err := binary.Read(f, binary.LittleEndian, rgba[:]); err != nil {
				return nil, err
			}
		}

		// Fill in the alpha values
		if s.header.Version[2] == 0 { // Version 2.0.0.0 only? i.e. exclude 1.0.1.0 and 2.0.1.0?
			if i == 0 {
				rgba[3] = 0 // Index 0 forced transparent
			} else {
				rgba[3] = 255 // All others forced opaque
			}
		}

		pal[i] = uint32(rgba[3])<<24 | uint32(rgba[2])<<16 | uint32(rgba[1])<<8 | uint32(rgba[0])
	}

	return pal, nil
}
