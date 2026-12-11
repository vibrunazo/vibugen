//go:build go1.22

// Package fixtures writes the sprite and sound files of vibugen's clean-room fixture characters
// (tests/synthetic-fixtures), from pixels and samples this package's callers generate: nothing is taken from an
// existing sprite or sound file.
//
// Sprites are written as SFF v2.00 and sounds as SND v4.00, the formats of MUGEN 1.0 and 1.1 characters, which the
// fixtures declare (mugenversion 1.0):
//   - SFF v2.00 keeps a character's palettes beside its sprites, each 8-bit sprite naming one, which palette effects
//     and palette swaps work on. Its pixels are written as RLE8, the plainest of v2.00's compressed formats (raw
//     pixels have no length prefix in IKEMEN GO's reader; PNG needs v2.01). SFF v1, WinMUGEN's PCX-based format, is
//     for fixtures of that dialect, later.
//   - SND v4.00 is the one sound format; each sound is a WAV file, here 16-bit PCM, mono.
//
// The layouts follow IKEMEN GO v1.0.0's readers (image.go: Sff.readHeader, Sprite.readHeaderV2, Sprite.readV2,
// Sprite.Rle8Decode, Sff.loadPalettes, Sff.ReadPalette; sound.go: LoadSndFiltered, readSound), which the tests in
// compiler/cns read them back with.
package fixtures

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// Palette is one SFF palette: up to 256 colours, red, green, blue. Index 0 is drawn transparent.
type Palette struct {
	Group, Number uint16
	Colors        [][3]byte
}

// Sprite is one 8-bit sprite: Pix holds W*H palette indexes, row by row; X, Y is its axis; Pal is the index in the
// palette list of the palette it uses.
type Sprite struct {
	Group, Number uint16
	W, H          int
	X, Y          int16
	Pix           []byte
	Pal           int
}

// RLE8 encodes pixels as IKEMEN GO's Rle8Decode reads them: a byte whose top two bits are 01 starts a run of up to 63
// of the byte that follows; any other byte is one pixel. A single pixel in 0x40..0x7f is written as a run of 1.
func RLE8(pix []byte) []byte {
	var out []byte
	for i := 0; i < len(pix); {
		n := 1
		for i+n < len(pix) && pix[i+n] == pix[i] && n < 63 {
			n++
		}
		if n > 1 || pix[i]&0xc0 == 0x40 {
			out = append(out, 0x40|byte(n), pix[i])
		} else {
			out = append(out, pix[i])
		}
		i += n
	}
	return out
}

// SFF writes an SFF v2.00 file: the 512-byte header, the palette headers, the sprite headers, then the data, every
// palette and sprite in the literal data block.
func SFF(pals []Palette, sprs []Sprite) ([]byte, error) {
	le := binary.LittleEndian
	const head = 512
	palHeads := head
	sprHeads := palHeads + 16*len(pals)
	ldata := sprHeads + 28*len(sprs)
	var data bytes.Buffer
	var palHeaders, sprHeaders bytes.Buffer
	for _, p := range pals {
		if len(p.Colors) == 0 || len(p.Colors) > 256 {
			return nil, fmt.Errorf("palette %d,%d: %d colours", p.Group, p.Number, len(p.Colors))
		}
		ofs := data.Len()
		for _, c := range p.Colors {
			data.Write([]byte{c[0], c[1], c[2], 0})
		}
		binary.Write(&palHeaders, le, [3]uint16{p.Group, p.Number, uint16(len(p.Colors))})
		binary.Write(&palHeaders, le, uint16(0)) // link
		binary.Write(&palHeaders, le, [2]uint32{uint32(ofs), uint32(4 * len(p.Colors))})
	}
	for _, s := range sprs {
		if len(s.Pix) != s.W*s.H || s.W <= 0 || s.H <= 0 || s.W > 0xffff || s.H > 0xffff {
			return nil, fmt.Errorf("sprite %d,%d: %d pixels for %dx%d", s.Group, s.Number, len(s.Pix), s.W, s.H)
		}
		if s.Pal < 0 || s.Pal >= len(pals) {
			return nil, fmt.Errorf("sprite %d,%d: no palette %d", s.Group, s.Number, s.Pal)
		}
		ofs := data.Len()
		binary.Write(&data, le, uint32(len(s.Pix))) // the decoded size, before the RLE8 stream
		data.Write(RLE8(s.Pix))
		binary.Write(&sprHeaders, le, [4]uint16{s.Group, s.Number, uint16(s.W), uint16(s.H)})
		binary.Write(&sprHeaders, le, [2]int16{s.X, s.Y})
		binary.Write(&sprHeaders, le, uint16(0)) // link
		sprHeaders.Write([]byte{2, 8})           // format RLE8, colour depth 8
		binary.Write(&sprHeaders, le, [2]uint32{uint32(ofs), uint32(data.Len() - ofs)})
		binary.Write(&sprHeaders, le, [2]uint16{uint16(s.Pal), 0}) // palette index; flags 0: literal data
	}
	var out bytes.Buffer
	out.WriteString("ElecbyteSpr\x00")
	out.Write([]byte{0, 0, 0, 2}) // version 2.00: verlo3, verlo2, verlo1, verhi
	binary.Write(&out, le, [2]uint32{0, 0})
	out.Write([]byte{0, 0, 0, 2}) // compatible version
	binary.Write(&out, le, [2]uint32{0, 0})
	binary.Write(&out, le, [4]uint32{uint32(sprHeads), uint32(len(sprs)), uint32(palHeads), uint32(len(pals))})
	binary.Write(&out, le, [4]uint32{uint32(ldata), uint32(data.Len()), uint32(ldata + data.Len()), 0})
	out.Write(make([]byte, head-out.Len()))
	out.Write(palHeaders.Bytes())
	out.Write(sprHeaders.Bytes())
	out.Write(data.Bytes())
	return out.Bytes(), nil
}
