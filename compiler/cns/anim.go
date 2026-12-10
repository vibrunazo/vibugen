package main

import (
	"fmt"
	"strconv"
	"strings"
)

// AnimFrame holds frame data, used in animation tables.
type AnimFrame struct {
	Time      int32
	Group     int32
	Number    int32
	Xoffset   int32
	Yoffset   int32
	TransType TransType
	SrcAlpha  byte
	DstAlpha  byte
	Hscale    int8
	Vscale    int8
	Xscale    float32
	Yscale    float32
	Angle     float32
	Clsn1     [][4]float32
	Clsn2     [][4]float32
}

func newAnimFrame() *AnimFrame {
	return &AnimFrame{
		Time:      -1,
		Group:     -1,
		TransType: TT_none,
		SrcAlpha:  255,
		DstAlpha:  0,
		Hscale:    1, // These two are technically flags but are coded like scale for simplicity
		Vscale:    1,
		Xscale:    1,
		Yscale:    1,
		Angle:     0,
	}
}

func ReadAnimFrame(line string) (*AnimFrame, error) {
	// Valid lines must start with a number or '-'
	if len(line) == 0 || (line[0] < '0' || '9' < line[0]) && line[0] != '-' {
		return nil, nil
	}

	// Split by commas then trim spaces
	raw := strings.SplitN(line, ",", 10)
	ary := make([]string, len(raw))
	for i, s := range raw {
		ary[i] = strings.TrimSpace(s)
	}

	if len(ary) < 5 {
		return nil, Error("Invalid animation element definition")
	}

	var err error

	// Read required parameters
	af := newAnimFrame()
	af.Group = int32(Atoi(ary[0]))
	af.Number = int32(Atoi(ary[1]))
	af.Xoffset = int32(Atoi(ary[2]))
	af.Yoffset = int32(Atoi(ary[3]))
	af.Time = Atoi(ary[4])

	// Read H and V flags
	if len(ary) >= 6 && ary[5] != "" {
		for _, ch := range ary[5] {
			switch ch {
			case 'H', 'h':
				af.Hscale = -1
				af.Xoffset *= -1
			case 'V', 'v':
				af.Vscale = -1
				af.Yoffset *= -1
			default:
				err = Error(fmt.Sprintf("Invalid animation element flip flag: %c", ch))
			}
		}
	}

	// Read alpha
	if len(ary) >= 7 && ary[6] != "" {
		// Helper to read source and destination
		parseAlphaNumbers := func(a string, start int, defSrc, defDst byte) (src, dst byte) {
			src, dst = defSrc, defDst
			i, alp := start, 0
			// Parse source alpha
			for ; i < len(a) && a[i] >= '0' && a[i] <= '9'; i++ {
				alp = alp*10 + int(a[i]-'0')
			}
			alp &= 0x3fff // Kind of redundant with the next step, but harmless
			if alp > 255 {
				alp = 255
			}
			src = byte(alp)
			// Parse destination alpha
			if i < len(a) && a[i] == 'd' {
				i++
				if i < len(a) && a[i] >= '0' && a[i] <= '9' {
					alp = 0
					for ; i < len(a) && a[i] >= '0' && a[i] <= '9'; i++ {
						alp = alp*10 + int(a[i]-'0')
					}
					alp &= 0x3fff
					if alp > 255 {
						alp = 255
					}
					dst = byte(alp)
				}
			}
			return
		}

		// Helper for the repetitive error
		transErr := func(s string) {
			err = Error(fmt.Sprintf("Invalid animation element transparency: %v", s))
		}

		ia := strings.IndexAny(ary[6], "ASas")
		if ia >= 0 {
			ary[6] = ary[6][ia:]
		}
		a := strings.ToLower(ary[6])
		switch {
		case a == "a1":
			af.TransType = TT_add
			af.SrcAlpha = 255
			af.DstAlpha = 128

		case len(a) >= 3 && a[:3] == "sas": // SubAdd with alpha
			af.TransType = TT_subadd
			af.SrcAlpha, af.DstAlpha = parseAlphaNumbers(a, 3, 255, 255)

		case len(a) >= 2 && a[:2] == "sa": // Plain SubAdd
			af.TransType = TT_subadd
			af.SrcAlpha = 255
			af.DstAlpha = 255
			if len(a) > 2 {
				transErr(a)
			}

		case len(a) >= 2 && a[:2] == "as": // Add with alpha
			af.TransType = TT_add
			af.SrcAlpha, af.DstAlpha = parseAlphaNumbers(a, 2, 255, 0) // Mugen defaults to 0 here

		case len(a) >= 2 && a[:2] == "ss": // Sub with alpha
			af.TransType = TT_sub
			af.SrcAlpha, af.DstAlpha = parseAlphaNumbers(a, 2, 255, 255) // This is new so we can default properly

		case len(a) >= 1 && a[0] == 'a': // Plain Add
			af.TransType = TT_add
			af.SrcAlpha = 255
			af.DstAlpha = 255
			// The first letter is enough in Mugen, but we will warn to encourage proper syntax
			// https://github.com/ikemen-engine/Ikemen-GO/issues/3717
			if len(a) > 1 {
				transErr(a)
			}

		case len(a) >= 1 && a[0] == 's': // Plain Sub
			af.TransType = TT_sub
			af.SrcAlpha = 255
			af.DstAlpha = 255
			if len(a) > 1 {
				transErr(a)
			}

		default:
			transErr(a)
		}
	}

	// Read X scale
	// In Mugen 1.1 a blank parameter means 0
	// In Ikemen it means no change, like the other optional parameters
	if len(ary) >= 8 && ary[7] != "" {
		if IsNumeric(ary[7]) {
			af.Xscale = float32(Atof(ary[7]))
		} else {
			err = Error(fmt.Sprintf("Invalid animation element x-scale: %v", ary[7]))
		}
	}

	// Read Y scale
	if len(ary) >= 9 && ary[8] != "" {
		if IsNumeric(ary[8]) {
			af.Yscale = float32(Atof(ary[8]))
		} else {
			err = Error(fmt.Sprintf("Invalid animation element y-scale: %v", ary[8]))
		}
	}

	// Read angle
	if len(ary) >= 10 && ary[9] != "" {
		if IsNumeric(ary[9]) {
			af.Angle = float32(Atof(ary[9]))
		} else {
			err = Error(fmt.Sprintf("Invalid animation element angle: %v", ary[9]))
		}
	}

	return af, err
}

type Animation struct {
	frames             []AnimFrame
	loopstart          int32
	interpolate_offset []int32
	interpolate_scale  []int32
	interpolate_angle  []int32
	interpolate_blend  []int32
	totaltime          int32
	looptime           int32
	prelooptime        int32
	mask               int16
	copyAction         int32
}

func newAnimation(sff *Sff, pal *PaletteList) *Animation {
	return &Animation{

		mask: -1,

		copyAction: -1,
	}
}

func ReadAnimation(sff *Sff, pal *PaletteList, lines []string, i *int) (*Animation, error) {
	a := newAnimation(sff, pal)

	a.mask = 0
	ols := int32(0)
	var err error
	var clsn1, clsn1d, clsn2, clsn2d [][4]float32
	def1, def2 := true, true

	for ; *i < len(lines); (*i)++ {
		if len(lines[*i]) > 0 && lines[*i][0] == '[' {
			break
		}
		line := strings.ToLower(strings.TrimSpace(
			strings.SplitN(lines[*i], ";", 2)[0]))

		// Copy Action
		if len(line) >= 12 && line[:12] == "copy action " { // Trailing space here
			numStr := strings.TrimSpace(line[12:])
			id, err := strconv.ParseInt(numStr, 10, 32)
			if err != nil || numStr == "" {
				// Mark for deletion if number is invalid
				a.copyAction = -1
			} else {
				a.copyAction = int32(id)
			}
			return a, nil
		}

		var af *AnimFrame
		af, lerr := ReadAnimFrame(line)

		// Use a local error to prevent overwriting the outer one with nil
		if lerr != nil {
			err = lerr
		}

		switch {
		case af != nil:
			ols = a.loopstart
			if def1 {
				clsn1 = clsn1d
			}
			if def2 {
				clsn2 = clsn2d
			}
			af.Clsn1 = clsn1
			af.Clsn2 = clsn2

			a.frames = append(a.frames, *af)
			def1, def2 = true, true
		case len(line) >= 9 && line[:9] == "loopstart":
			a.loopstart = int32(len(a.frames))
		case len(line) >= 18 && line[:18] == "interpolate offset":
			a.interpolate_offset = append(a.interpolate_offset, int32(len(a.frames)))
		case len(line) >= 17 && line[:17] == "interpolate scale":
			a.interpolate_scale = append(a.interpolate_scale, int32(len(a.frames)))
		case len(line) >= 17 && line[:17] == "interpolate angle":
			a.interpolate_angle = append(a.interpolate_angle, int32(len(a.frames)))
		case len(line) >= 17 && line[:17] == "interpolate blend":
			a.interpolate_blend = append(a.interpolate_blend, int32(len(a.frames)))
		case len(line) >= 5 && line[:4] == "clsn":
			// Read Clsn boxes
			ii := strings.Index(line, ":")
			if ii < 0 {
				break
			}
			size := Atoi(line[ii+1:]) // Number of expected boxes
			if size < 0 {
				break
			}
			var clsn [][4]float32
			if line[4] == '1' {
				// Clsn1
				clsn1 = make([][4]float32, size)
				clsn = clsn1
				if len(line) >= 12 && line[5:12] == "default" {
					clsn1d = clsn1
				}
				def1 = false
			} else if line[4] == '2' {
				// Clsn2
				clsn2 = make([][4]float32, size)
				clsn = clsn2
				if len(line) >= 12 && line[5:12] == "default" {
					clsn2d = clsn2
				}
				def2 = false
			} else {
				break
			}
			if size == 0 {
				break
			}
			// Move past the "Clsn:" line to the first rectangle line
			(*i)++
			// Read exactly 'size' number rectangle lines
			// TODO: Mugen seems less strict about this
			for n := int32(0); n < size && *i < len(lines); {
				line := strings.ToLower(strings.TrimSpace(
					strings.SplitN(lines[*i], ";", 2)[0]))
				if len(line) == 0 {
					(*i)++
					continue // Skip blank lines
				}
				// Stop if we encounter a line that doesn't start with "clsn"
				if len(line) < 4 || line[:4] != "clsn" {
					break
				}
				// Extract the coordinates after "="
				ii := strings.Index(line, "=")
				if ii < 0 {
					break
				}
				ary := strings.Split(line[ii+1:], ",")
				if len(ary) < 4 {
					break
				}
				l, t, r, b := Atoi(ary[0]), Atoi(ary[1]), Atoi(ary[2]), Atoi(ary[3])
				// Normalize rectangle
				if l > r {
					l, r = r, l
				}
				if t > b {
					t, b = b, t
				}
				clsn[n][0], clsn[n][1], clsn[n][2], clsn[n][3] =
					float32(l), float32(t), float32(r), float32(b)
				n++
				(*i)++
			}
			// Back up one step to avoid skipping the line after the last rectangle
			(*i)--
		}
	}

	if int(a.loopstart) >= len(a.frames) {
		a.loopstart = ols
	}
	if len(a.frames) == 0 {
	} else if a.frames[len(a.frames)-1].Time == -1 {
		a.totaltime = -1
	} else {
		tmp := int32(0)
		for i, f := range a.frames {
			if f.Time == -1 {
				a.totaltime = 0
				a.looptime = -tmp
				a.prelooptime = 0
			}
			a.totaltime += f.Time
			if i < int(a.loopstart) {
				a.prelooptime += f.Time
				tmp += f.Time
			} else {
				a.looptime += f.Time
			}
		}
		if a.totaltime == -1 {
			a.prelooptime = 0
		}
	}
	return a, err
}

func ReadAction(sff *Sff, pal *PaletteList, lines []string, i *int) (no int32, a *Animation, err error) {
	var name, subname string
	for ; *i < len(lines); (*i)++ {
		name, subname = SectionName(lines[*i])
		if len(name) > 0 {
			break
		}
	}
	if name != "begin " {
		return
	}
	spi := strings.Index(subname, " ")
	if spi < 0 {
		return
	}
	if strings.ToLower(subname[:spi+1]) != "action " {
		return
	}
	(*i)++

	no = Atoi(subname[spi+1:])
	a, err = ReadAnimation(sff, pal, lines, i)

	return
}

type AnimationTable struct {
	anims    map[int32]*Animation
	filename string
}

func NewAnimationTable() AnimationTable {
	return AnimationTable{
		anims: make(map[int32]*Animation),
	}
}

func (at AnimationTable) readAction(sff *Sff, pal *PaletteList, lines []string, i *int, log bool) *Animation {
	for *i < len(lines) {
		no, a, err := ReadAction(sff, pal, lines, i)
		// Animation errors do not crash Mugen. But we can log them
		if log && err != nil {
			LogMessage("WARNING: Action %v in %v: %v", no, at.filename, err.Error())
		}
		if a != nil {
			// In case of duplicate action numbers, just use the first one
			// Even if first one is "Copy Action"
			if existing := at.anims[no]; existing != nil {
				if log {
					LogMessage("WARNING: Duplicate action key in %v: %v (ignored)", at.filename, no)
				}
				return existing
			}
			// Recursive logic until we find a non-empty animation
			// If the current action is empty, we attempt to copy the very next action found in the file
			logged := false
			for len(a.frames) == 0 && *i < len(lines) && a.copyAction < 0 {
				if !logged && log {
					LogMessage("WARNING: Action %v in %v has no valid frames", no, at.filename)
					logged = true
				}
				if a2 := at.readAction(sff, pal, lines, i, log); a2 != nil {
					*a = *a2
					break
				}
				(*i)++
			}
			// Store only now that the animation is fully resolved or confirmed empty
			at.anims[no] = a
			return a
		} else {
			// No action found on this line, advance to the next one
			(*i)++
		}
	}
	return nil
}
