// The harness's oracle, written for vibugen (first for spike S1): it writes seeded cases for IKEMEN GO's operators,
// the results the copied IKEMEN GO code gives for them, and compares a port's results with those, bit for bit.
//
//	oracle -gen <dir>                       write ops.cases, ops.expected, char.cases, char.expected, cmd.cases
//	                                        and cmd.expected
//	oracle -compare <expected> <results>    count the lines that differ, by case kind
//	oracle -cmdprobe [-preframes n] <cmd> <common.cmd> <script>  predict a command probe's variables (cmd_probe.go)
//	oracle -math <dir>                      write 11 million seeded float32 arguments and Go's float32 results of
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
	cmdprobe := flag.Bool("cmdprobe", false, "predict a command probe: <character.cmd> <configuration's common.cmd> <script.input>")
	preframes := flag.Int("preframes", 0, "with -cmdprobe: the engine's frames with no key before the trace's tick 0")
	all := flag.Bool("all", false, "with -cmdprobe: also the ticks on which each command, by name, reads 1")
	facing := flag.String("facing", "", "with -cmdprobe: each tick's facing for each player from this trace's E lines, not P1 right and P2 left")
	keycodes := flag.Bool("keycodes", false, "print the code IKEMEN GO's parser gives each key symbol given")
	blendDir := flag.String("blend", "", "write the blend cases and the expected results alone into this folder")
	palfxDir := flag.String("palfx", "", "write the palette-effect cases and the expected results alone into this folder")
	camDir := flag.String("cam", "", "write the camera cases and the expected results alone into this folder")
	ownDir := flag.String("own", "", "write the cases of a character in another's states (own), step after step (turns) and of what is drawn (drawn) into this folder")
	flag.Parse()
	switch {
	case *keycodes:
		keyCodes(flag.Args())
	case *blendDir != "":
		genBlend(*blendDir)
	case *palfxDir != "":
		genPalfx(*palfxDir)
	case *camDir != "":
		genCam(*camDir)
	case *ownDir != "":
		genOwn(*ownDir)
	case *cmdprobe && flag.NArg() == 3:
		cmdProbe(flag.Arg(0), flag.Arg(1), flag.Arg(2), *preframes, *all, *facing)
	case *mathDir != "":
		genMath(*mathDir)
	case *gen != "":
		genOps(*gen)
		genChar(*gen)
		genCmd(*gen)
		genBlend(*gen)
		genPalfx(*gen)
		genCam(*gen)
		genOwn(*gen)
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

// runOp applies one case, as the interpreter would; a panic gives "panic".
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
	n, panics := 0, 0
	emit := func(op string, vs []BytecodeValue, extra int) {
		result := runOp(op, vs, extra)
		if result == "panic" { // IKEMEN GO's own code panics on the case: no result, so no case
			panics++
			return
		}
		if (op == "sin" || op == "cos") && math.Abs(vs[0].value) >= 1<<29 && !math.IsInf(vs[0].value, 0) {
			// vibugen uses Godot's sin and cos, which differ from Go's from 2^29 up (docs/vibugen-vs-ikemen.md;
			// harness/mathcheck.gd measures by how much): run, and left out of the comparison
			result = "far"
		}
		if (op == "asin" || op == "acos") && math.Abs(vs[0].value) > 1 {
			// and Godot's asin and acos, which clamp an argument outside [-1, 1] where IKEMEN GO's result is
			// undefined (docs/vibugen-vs-ikemen.md): run, and left out of the comparison
			result = "domain"
		}
		parts := []string{op}
		for _, v := range vs {
			parts = append(parts, encV(v))
		}
		parts = append(parts, fmt.Sprint(extra))
		fmt.Fprintln(cw, strings.Join(parts, " "))
		fmt.Fprintln(ew, result)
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
	fmt.Printf("ops: %d cases, and %d left out: IKEMEN GO's own code panics on them\n", n, panics)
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
			var c struct{ Kind string }
			check(json.Unmarshal([]byte(l), &c))
			k = c.Kind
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
	far, domain := 0, 0
	for i := range e {
		if e[i] == "far" { // sin or cos from 2^29 up, where vibugen uses Godot's own
			far++
			continue
		}
		if e[i] == "domain" { // asin or acos outside [-1, 1], where vibugen uses Godot's own
			domain++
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
	fmt.Printf("%d of %d differ (left out, where vibugen uses Godot's: %d of sin or cos from 2^29 up, %d of asin or acos "+
		"outside [-1, 1])\n", n, len(e)-far-domain, far, domain)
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
// given |x|, as IKEMEN GO gives it only positive values. 8 million in ±10^4, 1 million in ±2π, 1 million in ±10^-3,
// and 1 million from 2^29 up to float32's largest, either sign, spread evenly over the exponents: there Go's Sin and
// Cos reduce the argument another way (trigReduce, reached from 2^29), and Godot's differ (mathcheck.gd measures by how
// much). The last million starts with 2^29, the float32 below it, and the largest float32, each with both signs.
// <name>64.bin holds each float64 result before the rounding.
func genMath(dir string) {
	const n = 11000000
	r := rand.New(rand.NewSource(20261212))
	args := make([]float32, n)
	ends := []float32{1 << 29, math.Nextafter32(1<<29, 0), math.MaxFloat32}
	for i := range args {
		switch {
		case i < 8000000:
			args[i] = float32(r.Float64()*2e4 - 1e4)
		case i < 9000000:
			args[i] = float32((r.Float64()*2 - 1) * 2 * math.Pi)
		case i < 10000000:
			args[i] = float32((r.Float64()*2 - 1) * 1e-3)
		case i < 10000000+2*len(ends):
			k := i - 10000000
			args[i] = ends[k/2] * float32(1-2*(k%2))
		default:
			x := math.Min(math.Exp2(29+r.Float64()*99), math.MaxFloat32)
			args[i] = float32(x * float64(1-2*r.Intn(2)))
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
