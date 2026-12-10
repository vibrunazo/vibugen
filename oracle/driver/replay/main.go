// vgreplay writes an IKEMEN GO v1.0.0 replay file from an input script, so a match can be driven with
// scripted inputs and a fixed random seed on stock IKEMEN GO.
//
//	vgreplay -out match.replay match.input
//
// The format, read in IKEMEN GO's netplay.go: "IKRPLCFG", a uint16 format version (2), a uint32 length and a
// JSON header; then "IKRPLSYN", the int32 seed and the int32 prematch time; then, for each frame, 8 records
// (MaxSimul*2 controllers) of a uint16 of input bits and 6 signed bytes of analog axes, all little-endian.
//
// The input script, one statement per line ('#' starts a comment):
//
//	seed <int32>                     the random seed (default 0)
//	pmtime <int32>                   the prematch time (default 0)
//	frames <n>                       how many frames of records to write
//	<first>[-<last>] p<n> <keys>     controller n (1-8) holds keys on frames first..last, counted from 0
//
// Keys: U D L R are the directions, a b c x y z s d w m the buttons, in IKEMEN GO's bit order.
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	formatVersion = 2
	syncVersion   = 1
	controllers   = 8 // MaxSimul * 2
)

// IKEMEN GO's InputBits, in order: U D L R a b c x y z s d w m.
const keyOrder = "UDLRabcxyzsdwm"

// header is IKEMEN GO's ReplayHeader with no settings: the engine then compares and applies nothing.
type header struct {
	FormatVersion uint16 `json:"format_version"`
	SyncVersion   uint16 `json:"sync_version"`
}

type script struct {
	seed, pmTime int32
	frames       [][controllers]uint16
}

func parse(path string) (*script, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	s := &script{}
	type hold struct {
		first, last, ctrl int
		bits              uint16
		line              int
	}
	var holds []hold
	n := -1
	sc := bufio.NewScanner(f)
	for ln := 1; sc.Scan(); ln++ {
		line := sc.Text()
		if k := strings.Index(line, "#"); k >= 0 {
			line = line[:k]
		}
		fs := strings.Fields(line)
		if len(fs) == 0 {
			continue
		}
		bad := func(why string) error { return fmt.Errorf("%s:%d: %s", path, ln, why) }
		switch fs[0] {
		case "seed", "pmtime", "frames":
			if len(fs) != 2 {
				return nil, bad("expected one number")
			}
			v, err := strconv.ParseInt(fs[1], 10, 32)
			if err != nil {
				return nil, bad(err.Error())
			}
			switch fs[0] {
			case "seed":
				s.seed = int32(v)
			case "pmtime":
				s.pmTime = int32(v)
			case "frames":
				n = int(v)
			}
			continue
		}
		if len(fs) != 3 || !strings.HasPrefix(fs[1], "p") {
			return nil, bad("expected <first>[-<last>] p<n> <keys>")
		}
		h := hold{line: ln}
		a, b, isRange := strings.Cut(fs[0], "-")
		if h.first, err = strconv.Atoi(a); err != nil {
			return nil, bad(err.Error())
		}
		h.last = h.first
		if isRange {
			if h.last, err = strconv.Atoi(b); err != nil {
				return nil, bad(err.Error())
			}
		}
		if h.ctrl, err = strconv.Atoi(fs[1][1:]); err != nil || h.ctrl < 1 || h.ctrl > controllers {
			return nil, bad("controller must be p1 to p8")
		}
		for _, r := range fs[2] {
			k := strings.IndexRune(keyOrder, r)
			if k < 0 {
				return nil, bad(fmt.Sprintf("unknown key %q", r))
			}
			h.bits |= 1 << k
		}
		if h.first < 0 || h.last < h.first {
			return nil, bad("bad frame range")
		}
		holds = append(holds, h)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if n < 0 {
		return nil, fmt.Errorf("%s: no frames statement", path)
	}
	s.frames = make([][controllers]uint16, n)
	for _, h := range holds {
		if h.last >= n {
			return nil, fmt.Errorf("%s:%d: frame %d is past the last frame %d", path, h.line, h.last, n-1)
		}
		for f := h.first; f <= h.last; f++ {
			s.frames[f][h.ctrl-1] |= h.bits
		}
	}
	return s, nil
}

func write(path string, s *script) error {
	body, err := json.Marshal(header{FormatVersion: formatVersion, SyncVersion: syncVersion})
	if err != nil {
		return err
	}
	var out []byte
	le := binary.LittleEndian
	out = append(out, "IKRPLCFG"...)
	out = le.AppendUint16(out, formatVersion)
	out = le.AppendUint32(out, uint32(len(body)))
	out = append(out, body...)
	out = append(out, "IKRPLSYN"...)
	out = le.AppendUint32(out, uint32(s.seed))
	out = le.AppendUint32(out, uint32(s.pmTime))
	for _, fr := range s.frames {
		for _, bits := range fr {
			out = le.AppendUint16(out, bits)
			out = append(out, 0, 0, 0, 0, 0, 0) // analog axes
		}
	}
	return os.WriteFile(path, out, 0o644)
}

func main() {
	out := flag.String("out", "", "the replay file to write")
	flag.Parse()
	if *out == "" || flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: vgreplay -out <file.replay> <file.input>")
		os.Exit(2)
	}
	s, err := parse(flag.Arg(0))
	if err == nil {
		err = write(*out, s)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%s: seed %d, prematch time %d, %d frames\n", *out, s.seed, s.pmTime, len(s.frames))
}
