// The harness's oracle, written for vibugen (first for spike S1): it writes seeded cases for IKEMEN GO's operators
// and its Pos/Vel controllers, the results the copied IKEMEN GO code gives for them, and compares a port's results
// with those, bit for bit.
//
//	oracle -gen <dir>                       write ops.cases, ops.expected, family.cases, family.expected
//	oracle -compare <expected> <results>    count the lines that differ, by case kind
//	oracle -math <dir>                      write 10 million seeded float32 arguments and Go's float32 results of
//	                                        math.Sin, Cos, Tan, Atan, Exp and Log for them (harness/mathcheck.gd)
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	gen := flag.String("gen", "", "write the cases and the expected results into this folder")
	compare := flag.Bool("compare", false, "compare <expected> with <results>")
	mathDir := flag.String("math", "", "write the math sample into this folder")
	flag.Parse()
	switch {
	case *mathDir != "":
		genMath(*mathDir)
	case *gen != "":
		genOps(*gen)
		genFamily(*gen)
	case *compare && flag.NArg() == 2:
		os.Exit(compareFiles(flag.Arg(0), flag.Arg(1)))
	default:
		flag.Usage()
		os.Exit(2)
	}
}

// ---- values: "<type>:<high 32 bits>.<low 32 bits>" of the float64 ----

func encV(v BytecodeValue) string {
	b := math.Float64bits(v.value)
	return fmt.Sprintf("%d:%08x.%08x", v.vtype, uint32(b>>32), uint32(b))
}

func encF(f float32) string { return fmt.Sprintf("%08x", math.Float32bits(f)) }

var floatEdges = []float32{0, float32(math.Copysign(0, -1)), 1, -1, 0.5, -0.5, 1.5, 2.5, -2.5, 0.1, 1e-7, 1e-45,
	3.4028235e38, -3.4028235e38, float32(math.Inf(1)), float32(math.Inf(-1)), 16777217, 2147483647, -2147483648,
	3e9, -3e9, 100, -100, math.Pi, 46340.95, 1e10}
var intEdges = []int32{0, 1, -1, 2, -2, 7, -7, 3, 31, 32, 2147483647, -2147483648, 65536, 46341, -46341, 100, -100}

func edgeValues() []BytecodeValue {
	var vs []BytecodeValue
	for _, f := range floatEdges {
		vs = append(vs, BytecodeFloat(f))
	}
	for _, i := range intEdges {
		vs = append(vs, BytecodeInt(i))
	}
	// ints outside int32, as SetI64 leaves them
	vs = append(vs, BytecodeInt64(3000000000), BytecodeInt64(-3000000000), BytecodeInt64(1<<40))
	vs = append(vs, BytecodeBool(true), BytecodeBool(false), bvNone(), BytecodeUndefined())
	return vs
}

func randValue(r *rand.Rand) BytecodeValue {
	switch k := r.Intn(20); {
	case k < 6:
		return BytecodeFloat(float32(r.Float64()*2000 - 1000))
	case k < 8:
		f := math.Float32frombits(r.Uint32())
		if math.IsNaN(float64(f)) {
			return BytecodeUndefined()
		}
		return BytecodeFloat(f)
	case k < 10:
		return BytecodeFloat(float32(r.Intn(41) - 20))
	case k < 14:
		return BytecodeInt(int32(r.Intn(2001) - 1000))
	case k < 16:
		return BytecodeInt(int32(r.Uint32()))
	case k < 18:
		return BytecodeBool(r.Intn(2) == 1)
	case k < 19:
		return bvNone()
	default:
		return BytecodeUndefined()
	}
}

// ---- the operators ----

var unary = []string{"neg", "not", "blnot", "abs", "exp", "ln", "cos", "sin", "tan", "acos", "asin", "atan", "floor", "ceil"}
var binary = []string{"pow", "mul", "div", "mod", "add", "sub", "gt", "ge", "lt", "le", "eq", "ne", "and", "xor", "or",
	"bland", "blxor", "blor", "log"}
var ranges = []OpCode{OC_range_ii, OC_range_ie, OC_range_ei, OC_range_ee}

// runOp applies one case, as the interpreter would; a panic is a result of its own.
func runOp(op string, vs []BytecodeValue, extra int) (out string) {
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	var be BytecodeExp
	v1 := vs[0]
	switch op {
	case "neg":
		be.neg(&v1)
	case "not":
		be.not(&v1)
	case "blnot":
		be.blnot(&v1)
	case "abs":
		be.abs(&v1)
	case "exp":
		be.exp(&v1)
	case "ln":
		be.ln(&v1)
	case "cos":
		be.cos(&v1)
	case "sin":
		be.sin(&v1)
	case "tan":
		be.tan(&v1)
	case "acos":
		be.acos(&v1)
	case "asin":
		be.asin(&v1)
	case "atan":
		be.atan(&v1)
	case "floor":
		be.floor(&v1)
	case "ceil":
		be.ceil(&v1)
	case "pow":
		// extra: 1 when the character is older than MUGEN 1.0 and not IKEMEN GO's, which reverses the bits
		sys.cgi[0] = cgiVersions{mugenver: [2]uint16{1, 0}}
		if extra == 1 {
			sys.cgi[0] = cgiVersions{}
		}
		be.pow(&v1, vs[1], 0)
	case "mul":
		be.mul(&v1, vs[1])
	case "div":
		be.div(&v1, vs[1])
	case "mod":
		be.mod(&v1, vs[1])
	case "add":
		be.add(&v1, vs[1])
	case "sub":
		be.sub(&v1, vs[1])
	case "gt":
		be.gt(&v1, vs[1])
	case "ge":
		be.ge(&v1, vs[1])
	case "lt":
		be.lt(&v1, vs[1])
	case "le":
		be.le(&v1, vs[1])
	case "eq":
		be.eq(&v1, vs[1])
	case "ne":
		be.ne(&v1, vs[1])
	case "and":
		be.and(&v1, vs[1])
	case "xor":
		be.xor(&v1, vs[1])
	case "or":
		be.or(&v1, vs[1])
	case "bland":
		be.bland(&v1, vs[1])
	case "blxor":
		be.blxor(&v1, vs[1])
	case "blor":
		be.blor(&v1, vs[1])
	case "log":
		be.log(&v1, vs[1])
	case "range":
		be.rangeCheck(&v1, vs[1], vs[2], OpCode(extra))
	default:
		panic("no op " + op)
	}
	return encV(v1)
}

// A case line: the op, its values, and an integer (pow: 1 for the old bit order; range: the range opcode; else 0).
func genOps(dir string) {
	r := rand.New(rand.NewSource(20261210))
	cases, err := os.Create(filepath.Join(dir, "ops.cases"))
	check(err)
	exp, err := os.Create(filepath.Join(dir, "ops.expected"))
	check(err)
	cw, ew := bufio.NewWriter(cases), bufio.NewWriter(exp)
	n := 0
	emit := func(op string, vs []BytecodeValue, extra int) {
		parts := []string{op}
		for _, v := range vs {
			parts = append(parts, encV(v))
		}
		parts = append(parts, fmt.Sprint(extra))
		fmt.Fprintln(cw, strings.Join(parts, " "))
		fmt.Fprintln(ew, runOp(op, vs, extra))
		n++
	}
	edges := edgeValues()
	for _, op := range unary {
		for _, v := range edges {
			emit(op, []BytecodeValue{v}, 0)
		}
		for i := 0; i < 20000; i++ {
			emit(op, []BytecodeValue{randValue(r)}, 0)
		}
	}
	for _, op := range binary {
		olds := []int{0}
		if op == "pow" {
			olds = []int{0, 1}
		}
		for _, old := range olds {
			for _, a := range edges {
				for _, b := range edges {
					emit(op, []BytecodeValue{a, b}, old)
				}
			}
			for i := 0; i < 20000; i++ {
				emit(op, []BytecodeValue{randValue(r), randValue(r)}, old)
			}
			// the same value on both sides: Go passes v2 as a copy of what v1 points at
			for _, a := range edges {
				emit(op, []BytecodeValue{a, a}, old)
			}
		}
	}
	for _, rc := range ranges {
		for i := 0; i < 20000; i++ {
			emit("range", []BytecodeValue{randValue(r), randValue(r), randValue(r)}, int(rc))
		}
	}
	check(cw.Flush())
	check(ew.Flush())
	check(cases.Close())
	check(exp.Close())
	fmt.Printf("ops: %d cases\n", n)
}

// ---- the Pos/Vel family, and the copies ----

type jChar struct {
	ID           int32     `json:"id"`
	Localscl     string    `json:"localscl"`
	Pos          [3]string `json:"pos"`
	OldPos       [3]string `json:"oldpos"`
	InterPos     [3]string `json:"interpos"`
	Vel          [3]string `json:"vel"`
	Facing       string    `json:"facing"`
	GroundLevel  string    `json:"groundlevel"`
	PlatformPosY string    `json:"platformposy"`
	BindToId     int32     `json:"bindtoid"`
	BindPos      [3]string `json:"bindpos"`
	BindPosAdd   [3]string `json:"bindposadd"`
	PlayerType   bool      `json:"playertype"`
	NearClears   int       `json:"nearclears"`
}

type jCase struct {
	Ctrl    string      `json:"ctrl"`
	Params  [][2]string `json:"params,omitempty"` // parameter id, value (float32 bits)
	C       jChar       `json:"c"`
	Crun    *jChar      `json:"crun,omitempty"` // the redirect's target, when there is one
	Missing bool        `json:"missing,omitempty"`
	CamX    string      `json:"camx"`
	Players []int32     `json:"players"`
	V       string      `json:"v,omitempty"` // copies: the value passed
}

type jOut struct {
	C                jChar  `json:"c"`
	Crun             *jChar `json:"crun,omitempty"`
	EnemyNearChanged bool   `json:"enemynearchanged"`
	V                string `json:"v,omitempty"`
}

func f3(a [3]float32) [3]string { return [3]string{encF(a[0]), encF(a[1]), encF(a[2])} }

func toJ(c *Char) jChar {
	return jChar{c.id, encF(c.localscl), f3(c.pos), f3(c.oldPos), f3(c.interPos), f3(c.vel), encF(c.facing),
		encF(c.groundLevel), encF(c.platformPosY), c.bindToId, f3(c.bindPos), f3(c.bindPosAdd), c.playerType, c.nearClears}
}

var famFloats = []float32{0, float32(math.Copysign(0, -1)), 1, -1, 0.5, 2, -3.25, 100, -160, 160, 1e-7, 0.1, 1.0 / 3,
	2147483647, float32(math.NaN())}

func randF(r *rand.Rand, nan bool) float32 {
	switch k := r.Intn(10); {
	case k < 4:
		f := famFloats[r.Intn(len(famFloats)-1)]
		if nan && r.Intn(4) == 0 {
			f = float32(math.NaN())
		}
		return f
	case k < 8:
		return float32(r.Float64()*640 - 320)
	default:
		return float32(r.Intn(41) - 20)
	}
}

func randChar(r *rand.Rand, id int32) *Char {
	c := &Char{id: id, playerType: r.Intn(4) != 0}
	scales := []float32{1, 0.5, 2, 1.5, 0.75}
	c.localscl = scales[r.Intn(len(scales))]
	for i := 0; i < 3; i++ {
		c.pos[i], c.oldPos[i], c.interPos[i], c.vel[i] = randF(r, false), randF(r, false), randF(r, false), randF(r, false)
		c.bindPos[i], c.bindPosAdd[i] = randF(r, true), randF(r, false)
	}
	if r.Intn(5) == 0 {
		c.pos[0] = c.oldPos[0] // setPosX's "no change" branch
	}
	c.facing = []float32{1, -1}[r.Intn(2)]
	c.groundLevel, c.platformPosY = randF(r, false), randF(r, false)
	if r.Intn(2) == 0 {
		c.bindToId = int32(r.Intn(4))
	}
	return c
}

func fromJ(j jChar) *Char {
	d := func(s string) float32 {
		var u uint32
		fmt.Sscanf(s, "%08x", &u)
		return math.Float32frombits(u)
	}
	d3 := func(a [3]string) [3]float32 { return [3]float32{d(a[0]), d(a[1]), d(a[2])} }
	return &Char{id: j.ID, localscl: d(j.Localscl), pos: d3(j.Pos), oldPos: d3(j.OldPos), interPos: d3(j.InterPos),
		vel: d3(j.Vel), facing: d(j.Facing), groundLevel: d(j.GroundLevel), platformPosY: d(j.PlatformPosY),
		bindToId: j.BindToId, bindPos: d3(j.BindPos), bindPosAdd: d3(j.BindPosAdd), playerType: j.PlayerType}
}

func runFamily(k jCase) (out string) {
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	c := fromJ(k.C)
	var crun *Char
	if k.Crun != nil {
		crun = fromJ(*k.Crun)
		c.redirect = crun
	}
	c.redirectMissing = k.Missing
	sys.charList.enemyNearChanged = false
	var u uint32
	fmt.Sscanf(k.CamX, "%08x", &u)
	sys.cam.Pos[0] = math.Float32frombits(u)
	sys.players = map[int32]*Char{}
	for _, id := range k.Players {
		sys.players[id] = &Char{id: id}
	}
	var sc StateControllerBase
	for _, p := range k.Params {
		var id int
		var b uint32
		fmt.Sscanf(p[0], "%d", &id)
		fmt.Sscanf(p[1], "%08x", &b)
		sc = append(sc, scParam{byte(id), []BytecodeExp{{math.Float32frombits(b)}}})
	}
	o := jOut{}
	switch k.Ctrl {
	case "posset":
		posSet(sc).Run(c, nil)
	case "posadd":
		posAdd(sc).Run(c, nil)
	case "velset":
		velSet(sc).Run(c, nil)
	case "veladd":
		velAdd(sc).Run(c, nil)
	case "velmul":
		velMul(sc).Run(c, nil)
	case "copies":
		var t int
		var hi, lo uint32
		fmt.Sscanf(k.V, "%d:%08x.%08x", &t, &hi, &lo)
		v := vgCopies(c, BytecodeValue{ValueType(t), math.Float64frombits(uint64(hi)<<32 | uint64(lo))})
		o.V = encV(v)
	default:
		panic("no controller " + k.Ctrl)
	}
	o.C = toJ(c)
	if crun != nil {
		j := toJ(crun)
		o.Crun = &j
	}
	o.EnemyNearChanged = sys.charList.enemyNearChanged
	b, _ := json.Marshal(o)
	return string(b)
}

func genFamily(dir string) {
	r := rand.New(rand.NewSource(20261211))
	cases, err := os.Create(filepath.Join(dir, "family.cases"))
	check(err)
	exp, err := os.Create(filepath.Join(dir, "family.expected"))
	check(err)
	cw, ew := bufio.NewWriter(cases), bufio.NewWriter(exp)
	n := 0
	for _, ctrl := range []string{"posset", "posadd", "velset", "veladd", "velmul", "copies"} {
		for i := 0; i < 2000; i++ {
			c := randChar(r, 1)
			k := jCase{Ctrl: ctrl, C: toJ(c), CamX: encF(randF(r, false))}
			if ctrl == "copies" {
				k.V = encV(randValue(r))
			} else {
				// x, y and z in a random subset and order, as the compiled controller stores what was written
				ids := r.Perm(3)[:1+r.Intn(3)]
				for _, id := range ids {
					k.Params = append(k.Params, [2]string{fmt.Sprint(id), encF(randF(r, true))})
				}
				switch r.Intn(6) {
				case 0:
					j := toJ(randChar(r, 2))
					k.Crun = &j
				case 1:
					k.Missing = true
				}
			}
			for id := int32(0); id < 4; id++ {
				if r.Intn(2) == 0 {
					k.Players = append(k.Players, id)
				}
			}
			b, _ := json.Marshal(k)
			fmt.Fprintln(cw, string(b))
			fmt.Fprintln(ew, runFamily(k))
			n++
		}
	}
	check(cw.Flush())
	check(ew.Flush())
	check(cases.Close())
	check(exp.Close())
	fmt.Printf("family: %d cases\n", n)
}

// ---- comparing ----

func compareFiles(expected, got string) int {
	read := func(p string) []string {
		b, err := os.ReadFile(p)
		check(err)
		return strings.Split(strings.TrimRight(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n"), "\n")
	}
	e, g := read(expected), read(got)
	var kinds []string
	casesPath := strings.TrimSuffix(expected, ".expected") + ".cases"
	for _, l := range read(casesPath) {
		k := strings.Fields(l)[0]
		if strings.HasPrefix(l, "{") {
			var c jCase
			json.Unmarshal([]byte(l), &c)
			k = c.Ctrl
		}
		kinds = append(kinds, k)
	}
	if len(g) != len(e) {
		fmt.Printf("%d results for %d cases\n", len(g), len(e))
		return 1
	}
	bad := map[string]int{}
	first := map[string]int{}
	total := map[string]int{}
	panics := 0
	for i := range e {
		if e[i] == "panic" { // IKEMEN GO's own code panics on the case: no result to compare
			panics++
			continue
		}
		total[kinds[i]]++
		if e[i] != g[i] {
			if bad[kinds[i]] == 0 {
				first[kinds[i]] = i
			}
			bad[kinds[i]]++
		}
	}
	var ks []string
	for k := range total {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	n := 0
	for _, k := range ks {
		n += bad[k]
		if bad[k] > 0 {
			i := first[k]
			fmt.Printf("%-8s %6d of %6d differ; first, case %d: expected %s got %s\n", k, bad[k], total[k], i+1, e[i], g[i])
		}
	}
	fmt.Printf("%d of %d differ (%d cases left out: IKEMEN GO's code panics on them)\n", n, len(e)-panics, panics)
	if n > 0 {
		return 1
	}
	return 0
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// ---- the math sample ----

// genMath writes args.bin and one file per function: float32 bits, little-endian. The arguments are what IKEMEN GO
// passes these functions (a float32 value held as a float64); the results are what it keeps of them (float32). Log is
// given |x|, as IKEMEN GO gives it only positive values. 8 million in ±10^4, 1 million in ±2π, 1 million in ±10^-3.
// <name>64.bin holds each float64 result before the rounding.
func genMath(dir string) {
	const n = 10000000
	r := rand.New(rand.NewSource(20261212))
	args := make([]float32, n)
	for i := range args {
		switch {
		case i < 8000000:
			args[i] = float32(r.Float64()*2e4 - 1e4)
		case i < 9000000:
			args[i] = float32((r.Float64()*2 - 1) * 2 * math.Pi)
		default:
			args[i] = float32((r.Float64()*2 - 1) * 1e-3)
		}
	}
	write := func(name string, f func(float64) float64) {
		b := make([]byte, 4*n)
		for i, x := range args {
			v := math.Float32bits(x)
			if f != nil {
				v = math.Float32bits(float32(f(float64(x))))
			}
			b[4*i], b[4*i+1], b[4*i+2], b[4*i+3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24)
		}
		check(os.WriteFile(filepath.Join(dir, name+".bin"), b, 0o644))
	}
	// and the float64 results before IKEMEN GO rounds them, to see how often the libraries differ underneath
	write64 := func(name string, f func(float64) float64) {
		b := make([]byte, 8*n)
		for i, x := range args {
			v := math.Float64bits(f(float64(x)))
			for k := 0; k < 8; k++ {
				b[8*i+k] = byte(v >> (8 * k))
			}
		}
		check(os.WriteFile(filepath.Join(dir, name+"64.bin"), b, 0o644))
	}
	write64("sin", math.Sin)
	write64("cos", math.Cos)
	write64("tan", math.Tan)
	write64("atan", math.Atan)
	write64("exp", math.Exp)
	write64("ln", func(x float64) float64 { return math.Log(math.Abs(x)) })
	write("args", nil)
	write("sin", math.Sin)
	write("cos", math.Cos)
	write("tan", math.Tan)
	write("atan", math.Atan)
	write("exp", math.Exp)
	write("ln", func(x float64) float64 { return math.Log(math.Abs(x)) })
	fmt.Printf("math: %d arguments\n", n)
}
