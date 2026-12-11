//go:build go1.22

package fixtures

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// Sound is one sound: 16-bit samples, mono, at Rate samples a second.
type Sound struct {
	Group, Number int32
	Rate          int
	Samples       []int16
}

// WAV writes a 16-bit PCM mono WAV file.
func WAV(rate int, samples []int16) []byte {
	le := binary.LittleEndian
	var b bytes.Buffer
	n := 2 * len(samples)
	b.WriteString("RIFF")
	binary.Write(&b, le, uint32(36+n))
	b.WriteString("WAVEfmt ")
	binary.Write(&b, le, uint32(16))
	binary.Write(&b, le, [2]uint16{1, 1}) // PCM, one channel
	binary.Write(&b, le, [2]uint32{uint32(rate), uint32(2 * rate)})
	binary.Write(&b, le, [2]uint16{2, 16}) // block align, bits per sample
	b.WriteString("data")
	binary.Write(&b, le, uint32(n))
	binary.Write(&b, le, samples)
	return b.Bytes()
}

// SND writes an SND v4.00 file: the 512-byte header, then each sound's subheader (the next subheader's offset, the
// WAV's length, the group and number) followed by its WAV.
func SND(sounds []Sound) ([]byte, error) {
	le := binary.LittleEndian
	var out bytes.Buffer
	out.WriteString("ElecbyteSnd\x00")
	binary.Write(&out, le, [2]uint16{4, 0}) // version 4.00
	binary.Write(&out, le, [2]uint32{uint32(len(sounds)), 512})
	out.Write(make([]byte, 512-out.Len()))
	for i, s := range sounds {
		w := WAV(s.Rate, s.Samples)
		if len(w) < 128 {
			return nil, fmt.Errorf("sound %d,%d: %d bytes; IKEMEN GO reads none under 128", s.Group, s.Number, len(w))
		}
		next := uint32(out.Len() + 16 + len(w))
		if i == len(sounds)-1 {
			next = 0
		}
		binary.Write(&out, le, [2]uint32{next, uint32(len(w))})
		binary.Write(&out, le, [2]int32{s.Group, s.Number})
		out.Write(w)
	}
	return out.Bytes(), nil
}
