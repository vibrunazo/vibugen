package main

// The palette-effect cases, written for vibugen: IKEMEN GO's own PalFX.getFinalPalFx, with getSynFx and synthesize
// (ikemen_palfx.go), on a character's PalFX, the screen's AllPalFX, a blend mode and alphas, against the runtime's
// port (vibugen_runtime/rendering/palfx.gd, harness/palfx_adapter.gd).

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
)

// palfxJ is the part of a PalFX the three functions read, and that getSynFx writes when it clears a character's.
type palfxJ struct {
	Enable       bool     `json:"enable"`
	Ignore       bool     `json:"ignore"`    // ignoreAllPalFX
	EAllowNeg    bool     `json:"eallowneg"` //
	EInvertall   bool     `json:"einvertall"`
	EInvertblend int32    `json:"einvertblend"`
	EAdd         [3]int32 `json:"eadd"`
	EMul         [3]int32 `json:"emul"`
	EColor       uint32   `json:"ecolor"` // float32 bits
	EHue         uint32   `json:"ehue"`   // float32 bits
	Invertall    bool     `json:"invertall"`
	Invertblend  int32    `json:"invertblend"`
	AllowNeg     bool     `json:"allowneg"`
	Add          [3]int32 `json:"add"` // of PalFXDef: what clear() resets and getSynFx then takes
	Mul          [3]int32 `json:"mul"`
	Color        uint32   `json:"color"` // float32 bits
	Hue          uint32   `json:"hue"`   // float32 bits
}

func (j palfxJ) palFX() *PalFX {
	p := newPalFX()
	p.enable, p.ignoreAllPalFX, p.eAllowNeg, p.eInvertall, p.eInvertblend = j.Enable, j.Ignore, j.EAllowNeg, j.EInvertall, j.EInvertblend
	p.eAdd, p.eMul, p.eColor, p.eHue = j.EAdd, j.EMul, math.Float32frombits(j.EColor), math.Float32frombits(j.EHue)
	p.invertall, p.invertblend, p.allowNeg = j.Invertall, j.Invertblend, j.AllowNeg
	p.add, p.mul, p.color, p.hue = j.Add, j.Mul, math.Float32frombits(j.Color), math.Float32frombits(j.Hue)
	return p
}

type palfxCaseJ struct {
	Kind  string   `json:"kind"`
	None  bool     `json:"none"` // the character has no PalFX (getSynFx's nil)
	PF    palfxJ   `json:"pf"`
	All   palfxJ   `json:"all"` // sys.allPalFX
	Mode  int32    `json:"mode"`
	Alpha [2]int32 `json:"alpha"`
}

// palfxState is the fields of a PalFX the result shows.
func palfxState(p *PalFX) string {
	return fmt.Sprintf("%t %t %t %t %d %v %v %08x %08x %t %d", p.enable, p.allowNeg, p.eAllowNeg, p.eInvertall,
		p.eInvertblend, p.eAdd, p.eMul, math.Float32bits(p.eColor), math.Float32bits(p.eHue), p.invertall, p.invertblend)
}

// palfxResult is a case's result: the shader's PalFX (getFinalPalFx's, each float as float32 bits), then the
// character's PalFX as the call leaves it (getSynFx clears and enables it for a subtracting draw under AllPalFX).
func palfxResult(c palfxCaseJ) string {
	sys.allPalFX = c.All.palFX()
	var pf *PalFX
	if !c.None {
		pf = c.PF.palFX()
	}
	s := pf.getFinalPalFx(TransType(c.Mode), c.Alpha)
	b := func(f float32) string { return fmt.Sprintf("%08x", math.Float32bits(f)) }
	out := fmt.Sprintf("%t %s %s %s %s %s %s %s %s %d|", s.neg, b(s.gray), b(s.add[0]), b(s.add[1]), b(s.add[2]),
		b(s.mult[0]), b(s.mult[1]), b(s.mult[2]), b(s.hue), s.invblend)
	if pf == nil {
		return out + "none"
	}
	return out + palfxState(pf)
}

func genPalfx(dir string) {
	r := rand.New(rand.NewSource(20261213))
	cases, err := os.Create(filepath.Join(dir, "palfx.cases"))
	check(err)
	exp, err := os.Create(filepath.Join(dir, "palfx.expected"))
	check(err)
	cw, ew := bufio.NewWriter(cases), bufio.NewWriter(exp)
	pick := func(edges []int32, lo, hi int32) int32 {
		if r.Intn(2) == 0 {
			return edges[r.Intn(len(edges))]
		}
		return lo + r.Int31n(hi-lo+1)
	}
	pickF := func(edges []float32, lo, hi float32) uint32 {
		if r.Intn(2) == 0 {
			return math.Float32bits(edges[r.Intn(len(edges))])
		}
		return math.Float32bits(lo + r.Float32()*(hi-lo))
	}
	one := func() palfxJ {
		j := palfxJ{Enable: r.Intn(4) != 0, Ignore: r.Intn(8) == 0, EAllowNeg: r.Intn(2) == 0,
			EInvertall: r.Intn(2) == 0, EInvertblend: pick([]int32{0, 1, -1, 2, -2, 3, -3}, -3, 3),
			EColor: pickF([]float32{0, 1, 0.5, 1.5}, 0, 1.5), EHue: pickF([]float32{0, 0.5, -0.5, 1}, -1, 1),
			Invertall: r.Intn(2) == 0, Invertblend: pick([]int32{0, 1, -1, 2, -2, 3, -3}, -3, 3), AllowNeg: r.Intn(2) == 0}
		for i := range j.EAdd {
			j.EAdd[i] = pick([]int32{0, 1, 255, -255, 256, -256, 300}, -300, 300)
			j.EMul[i] = pick([]int32{0, 255, 256, 512, 600}, 0, 600)
			j.Add[i] = pick([]int32{0, 1, 255, -255}, -300, 300)
			j.Mul[i] = pick([]int32{0, 255, 256, 512}, 0, 600)
		}
		j.Color, j.Hue = pickF([]float32{0, 1, 0.5}, 0, 1.5), pickF([]float32{0, 0.5, -0.5}, -1, 1)
		return j
	}
	results := map[string]int{}
	for n := 0; n < 20000; n++ {
		c := palfxCaseJ{Kind: "palfx", None: r.Intn(6) == 0, PF: one(), All: one(), Mode: r.Int31n(5),
			Alpha: [2]int32{pick([]int32{0, 255, 128}, 0, 256), pick([]int32{0, 255, 128}, 0, 256)}}
		if r.Intn(4) == 0 { // no alpha: synthesize's char-blend branch keeps the stacked invertall
			c.Alpha = [2]int32{0, 0}
		}
		if r.Intn(3) == 0 { // the AllPalFX inverting a character's blend
			c.All.Invertall, c.All.Invertblend = true, 1
		}
		if r.Intn(3) == 0 {
			c.Mode = int32(TT_sub)
		}
		res := palfxResult(c)
		results[res[len(res)-1:]]++
		j, err := json.Marshal(c)
		check(err)
		fmt.Fprintln(cw, string(j))
		fmt.Fprintln(ew, res)
	}
	check(cw.Flush())
	check(ew.Flush())
	fmt.Println("palfx: 20000 cases")
}
