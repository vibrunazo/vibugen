package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// s0dump: IKEMEN GO's character compiler and asset readers, run with no window, GPU or audio device.
// It writes everything a frontend needs from one character as JSON and prints a one-line summary.

type s0Ctrl struct {
	Type           string              `json:"type"`
	File           string              `json:"file"`
	Line           int                 `json:"line"`
	Persistent     int32               `json:"persistent"`
	IgnoreHitPause int32               `json:"ignorehitpause"`
	Trigger        string              `json:"trigger"`
	Params         map[string][]string `json:"params"`
}

type s0State struct {
	No       int32               `json:"no"`
	Type     int32               `json:"statetype"`
	MoveType int32               `json:"movetype"`
	Physics  int32               `json:"physics"`
	Def      map[string][]string `json:"statedef"`
	Ctrls    []s0Ctrl            `json:"controllers"`
}

type s0Dump struct {
	Def       string        `json:"def"`
	MugenVer  [2]uint16     `json:"mugenversion"`
	IkemenVer [3]uint16     `json:"ikemenversion"`
	States    []s0State     `json:"states"`
	Commands  []s0Command   `json:"commands"`
	Anims     []s0Anim      `json:"animations"`
	Sprites   []s0Sprite    `json:"sprites"`
	Palettes  int           `json:"palettes"`
	Sounds    []s0Sound     `json:"sounds"`
	Stats     s0Stats       `json:"stats"`
}

type s0Command struct {
	Name  string   `json:"name"`
	Time  int32    `json:"time"`
	Steps []string `json:"steps"`
}

type s0Anim struct {
	No     int32 `json:"no"`
	Frames int   `json:"frames"`
	Clsn1  int   `json:"clsn1"`
	Clsn2  int   `json:"clsn2"`
	Loop   int32 `json:"loopstart"`
}

type s0Sprite struct {
	Group  uint16    `json:"group"`
	Number uint16    `json:"number"`
	Size   [2]uint16 `json:"size"`
	Offset [2]int16  `json:"offset"`
	PalIdx int       `json:"palidx"`
	Depth  int32     `json:"depth"`
	Pixels int       `json:"pixelbytes"`
}

type s0Sound struct {
	Group, Number int32
	Bytes         int
	SampleRate    int
}

type s0Stats struct {
	States      int            `json:"states"`
	Controllers int            `json:"controllers"`
	WithLine    int            `json:"controllers_with_file_and_line"`
	Exprs       int            `json:"expressions"`
	Lifted      int            `json:"expressions_lifted"`
	Failures    map[string]int `json:"failures"`
	UnknownPar  int            `json:"unnamed_parameters"`
	Opcodes     map[string]int `json:"opcodes_used"`
}

var (
	s0st   = s0Stats{Failures: map[string]int{}}
	s0lift = &s0Lifter{}
)

func s0Code(b []byte) []OpCode {
	code := make([]OpCode, len(b))
	for i, x := range b {
		code[i] = OpCode(x)
	}
	return code
}

func s0Expr(code []OpCode) string {
	s0st.Exprs++
	if len(code) == 0 {
		s0st.Lifted++
		return ""
	}
	n, err := s0lift.lift(code)
	if err != nil {
		msg := err.Error()
		// group failures by kind, not by position
		if k := strings.Index(msg, " at "); k > 0 {
			msg = msg[:k]
		}
		s0st.Failures[msg]++
		return "!ERR " + err.Error() + " | " + s0Hex(code)
	}
	s0st.Lifted++
	return n.String()
}

// s0ParamName gives a parameter's name and whether the compiler stored it as raw text.
func s0ParamName(typ string, id byte) (string, string) {
	for t := typ; t != ""; t = s0Base[t] {
		if n, ok := s0Params[t][id]; ok {
			return n, s0StrParams[t+"_"+n]
		}
	}
	s0st.UnknownPar++
	return fmt.Sprintf("p%d", id), ""
}

// s0Decode reads a controller's packed parameters: id, count, then each expression with its length.
func s0Decode(typ string, b []byte) map[string][]string {
	out := map[string][]string{}
	for i := 0; i+2 <= len(b); {
		id, n := b[i], int(b[i+1])
		i += 2
		name, text := s0ParamName(typ, id)
		for k := 0; k < n && i+4 <= len(b); k++ {
			l := int(int32(uint32(b[i]) | uint32(b[i+1])<<8 | uint32(b[i+2])<<16 | uint32(b[i+3])<<24))
			i += 4
			if l < 0 || i+l > len(b) {
				out[name] = append(out[name], "!ERR bad length")
				return out
			}
			if text == "string" || (text == "prefix" && k == 0) {
				out[name] = append(out[name], strconv.Quote(string(b[i:i+l])))
			} else {
				out[name] = append(out[name], s0Expr(s0Code(b[i:i+l])))
			}
			i += l
		}
		if n == 0 {
			out[name] = []string{}
		}
	}
	return out
}

func s0Bytes(sc interface{}) (string, []byte, bool) {
	v := reflect.ValueOf(sc)
	for v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
		return v.Type().Name(), v.Bytes(), true
	}
	return v.Type().Name(), nil, false
}

func s0Walk(bl *StateBlock, out *[]s0Ctrl) {
	for _, sc := range bl.ctrls {
		switch x := sc.(type) {
		case StateBlock:
			s0Walk(&x, out)
			continue
		case *StateBlock:
			s0Walk(x, out)
			continue
		}
		typ, b, ok := s0Bytes(sc)
		c := s0Ctrl{Type: typ, File: bl.s0File, Line: bl.s0Line, Persistent: bl.persistent, IgnoreHitPause: bl.ignorehitpause}
		c.Trigger = s0Expr(bl.trigger)
		if ok {
			c.Params = s0Decode(typ, b)
		}
		s0st.Controllers++
		if c.File != "" && c.Line > 0 {
			s0st.WithLine++
		}
		*out = append(*out, c)
	}
}

func main() {
	outPath := flag.String("out", "", "write the JSON dump here")
	assetDir := flag.String("assets", "", "write the decoded animations, sprites, palettes and sounds into this folder")
	selfcheck := flag.Bool("selfcheck", false, "check the generated tables and exit")
	flag.Parse()
	if flag.NArg() < 1 && !*selfcheck {
		fmt.Fprintln(os.Stderr, "usage: s0dump [-out file.json] <char.def>")
		os.Exit(2)
	}
	s0InitParams()
	if *selfcheck {
		s0SelfCheck()
		return
	}
	def := flag.Arg(0)
	pn := 0
	sys.chars[pn] = []*Char{{}}
	sys.stringPool[pn] = *NewStringPool()
	states, err := newCharCompiler().Compile(pn, def, map[string]float32{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "compile:", err)
		os.Exit(1)
	}
	d := s0Dump{Def: def, MugenVer: sys.cgi[pn].mugenver, IkemenVer: sys.cgi[pn].ikemenver}

	var nos []int
	for no := range states {
		nos = append(nos, int(no))
	}
	sort.Ints(nos)
	for _, no := range nos {
		sb := states[int32(no)]
		s := s0State{No: int32(no), Type: int32(sb.stateType), MoveType: int32(sb.moveType), Physics: int32(sb.physics)}
		_, b, _ := s0Bytes(sb.stateDef)
		s.Def = s0Decode("stateDef", b)
		s0Walk(&sb.block, &s.Ctrls)
		d.States = append(d.States, s)
	}
	s0st.States = len(d.States)

	// commands, as the compiler left them
	if cl := sys.chars[pn][0].cmd; len(cl) > pn {
		for _, group := range cl[pn].Commands {
			for _, c := range group {
				sc := s0Command{Name: c.name, Time: c.maxtime}
				for _, st := range c.steps {
					sc.Steps = append(sc.Steps, fmt.Sprintf("%+v", st))
				}
				d.Commands = append(d.Commands, sc)
			}
		}
	}

	s0Assets(def, &d, *assetDir)
	if *assetDir != "" {
		if err := s0WriteAssets(*assetDir); err != nil {
			fmt.Fprintln(os.Stderr, "assets:", err)
			os.Exit(1)
		}
	}
	s0st.Opcodes = s0Used
	d.Stats = s0st
	if *outPath != "" {
		js, err := json.MarshalIndent(d, "", " ")
		if err != nil {
			fmt.Fprintln(os.Stderr, "json:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(*outPath, js, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "write:", err)
			os.Exit(1)
		}
	}
	fmt.Printf("states=%d controllers=%d with_line=%d exprs=%d lifted=%d unnamed_params=%d commands=%d anims=%d sprites=%d palettes=%d sounds=%d\n",
		s0st.States, s0st.Controllers, s0st.WithLine, s0st.Exprs, s0st.Lifted, s0st.UnknownPar,
		len(d.Commands), len(d.Anims), len(d.Sprites), d.Palettes, len(d.Sounds))
	var keys []string
	for k := range s0st.Failures {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(a, b int) bool { return s0st.Failures[keys[a]] > s0st.Failures[keys[b]] })
	for _, k := range keys {
		fmt.Printf("  not lifted %5d: %s\n", s0st.Failures[k], k)
	}
}

// s0Files reads the [Files] section of a .def.
func s0Files(def string) map[string]string {
	out := map[string]string{}
	str, err := LoadText(def)
	if err != nil {
		return out
	}
	sec := ""
	for _, line := range SplitAndTrim(str, "\n") {
		if k := strings.Index(line, ";"); k >= 0 {
			line = strings.TrimSpace(line[:k])
		}
		if strings.HasPrefix(line, "[") {
			sec = strings.ToLower(strings.Trim(line, "[] "))
			continue
		}
		if sec != "files" {
			continue
		}
		if k := strings.Index(line, "="); k > 0 {
			out[strings.ToLower(strings.TrimSpace(line[:k]))] = strings.TrimSpace(line[k+1:])
		}
	}
	return out
}

func s0Assets(def string, d *s0Dump, dir string) {
	files := s0Files(def)
	var sff *Sff
	if name := files["sprite"]; name != "" {
		err := LoadFile(&name, []string{def, "", "data/"}, "", func(filename string) error {
			var e error
			sff, e = loadSff(filename, true, false, false)
			return e
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "sff:", err)
		}
	}
	if sff == nil {
		sff = newSff()
	}
	for _, s := range sff.sprites {
		d.Sprites = append(d.Sprites, s0Sprite{Group: s.Group, Number: s.Number, Size: s.Size, Offset: s.Offset,
			PalIdx: s.palidx, Depth: s.s0Depth, Pixels: len(s.s0Pix)})
	}
	sort.Slice(d.Sprites, func(a, b int) bool {
		if d.Sprites[a].Group != d.Sprites[b].Group {
			return d.Sprites[a].Group < d.Sprites[b].Group
		}
		return d.Sprites[a].Number < d.Sprites[b].Number
	})
	d.Palettes = len(sff.palList.palettes)
	s0Sff = sff

	if name := files["anim"]; name != "" {
		at := NewAnimationTable()
		s0At = &at
		err := LoadFile(&name, []string{def, "", "data/"}, "", func(filename string) error {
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
			fmt.Fprintln(os.Stderr, "air:", err)
		}
		for no, a := range at.anims {
			sa := s0Anim{No: no, Frames: len(a.frames), Loop: a.loopstart}
			for _, f := range a.frames {
				sa.Clsn1 += len(f.Clsn1)
				sa.Clsn2 += len(f.Clsn2)
			}
			d.Anims = append(d.Anims, sa)
		}
		sort.Slice(d.Anims, func(a, b int) bool { return d.Anims[a].No < d.Anims[b].No })
	}

	if name := files["sound"]; name != "" {
		var snd *Snd
		err := LoadFile(&name, []string{def, "", "data/"}, "", func(filename string) error {
			var e error
			snd, e = LoadSnd(filename)
			return e
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "snd:", err)
		}
		if snd != nil {
			s0Snd = snd
			for k, s := range snd.table {
				d.Sounds = append(d.Sounds, s0Sound{Group: k[0], Number: k[1], Bytes: len(s.wavData), SampleRate: int(s.format.SampleRate)})
			}
			sort.Slice(d.Sounds, func(a, b int) bool {
				if d.Sounds[a].Group != d.Sounds[b].Group {
					return d.Sounds[a].Group < d.Sounds[b].Group
				}
				return d.Sounds[a].Number < d.Sounds[b].Number
			})
		}
	}
}

// s0Hex names the opcodes of an expression that could not be lifted, for the report.
func s0Hex(code []OpCode) string {
	var sb strings.Builder
	for i, c := range code {
		if i >= 48 {
			sb.WriteString("...")
			break
		}
		if e, ok := s0Ops[""][c]; ok {
			fmt.Fprintf(&sb, "%d:%s ", c, e.name)
		} else {
			fmt.Fprintf(&sb, "%d ", c)
		}
	}
	return sb.String()
}
