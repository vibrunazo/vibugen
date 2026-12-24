package main

// The blend cases, written for vibugen: IKEMEN GO's own alphaToBlend and renderWithBlending (ikemen_blend.go) on a
// draw's transparency, against the runtime's port (vibugen_runtime/rendering/blend.gd, harness/blend_adapter.gd).

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

type blendCaseJ struct {
	Kind       string `json:"kind"`
	Trans      int32  `json:"trans"`  // the draw's TransType (Animation.transType)
	Cur        int32  `json:"cur"`    // the frame's (Animation.curtrans), which a draw of TT_default takes
	Src        int16  `json:"src"`    // the draw's alphas (Animation.srcAlpha, .dstAlpha)
	Dst        int16  `json:"dst"`    //
	ISrc       uint32 `json:"isrc"`   // the frame's alphas as interpolated (float32 bits)
	IDst       uint32 `json:"idst"`   //
	Brightness uint32 `json:"bright"` // sys.brightness (float32 bits)
	// the draw's palette effect as the shader takes it (ShaderPalFX): float32 bits
	Neg      bool      `json:"neg"`
	Add      [3]uint32 `json:"add"`
	Mult     [3]uint32 `json:"mult"`
	Invblend int32     `json:"invblend"`
}

// blendPass names a pass's GL blend as the runtime's constants do; another blend is written out in full, so that it
// cannot equal a name.
func blendPass(eq BlendEquation, src, dst BlendFunc) string {
	switch {
	case eq == BlendAdd && src == BlendSrcAlpha && dst == BlendOneMinusSrcAlpha:
		return "mix"
	case eq == BlendAdd && src == BlendSrcAlpha && dst == BlendOne:
		return "add"
	case eq == BlendReverseSubtract && src == BlendSrcAlpha && dst == BlendOne:
		return "sub"
	case src == BlendZero && dst == BlendOneMinusSrcAlpha: // with nothing to add or subtract, either equation gives the same
		return "dim"
	}
	return fmt.Sprintf("eq%d/%d/%d", eq, src, dst)
}

// blendResult is a case's result: the mode and alphas alphaToBlend gives, then the passes, each its blend and alpha
// (float32 bits) and, but for the darkening one, which has no colour, the effect it is drawn in; or "stop" for SubAdd, which the runtime does not port.
func blendResult(c blendCaseJ) string {
	a := &Animation{transType: TransType(c.Trans), curtrans: TransType(c.Cur), srcAlpha: c.Src, dstAlpha: c.Dst,
		interpolate_blend_srcalpha: math.Float32frombits(c.ISrc), interpolate_blend_dstalpha: math.Float32frombits(c.IDst)}
	sys.brightness = math.Float32frombits(c.Brightness)
	mode, alpha := a.alphaToBlend()
	head := fmt.Sprintf("%d %d %d|", mode, alpha[0], alpha[1])
	if mode == TT_subadd {
		return head + "stop"
	}
	var ps []string
	spfx := ShaderPalFX{neg: c.Neg, invblend: c.Invblend}
	for i := range spfx.add {
		spfx.add[i], spfx.mult[i] = math.Float32frombits(c.Add[i]), math.Float32frombits(c.Mult[i])
	}
	renderWithBlending(func(eq BlendEquation, src, dst BlendFunc, al float32) {
		p := fmt.Sprintf("%s:%08x", blendPass(eq, src, dst), math.Float32bits(al))
		if src != BlendZero {
			p += fmt.Sprintf(":%d", Btoi(spfx.neg))
			for i := range spfx.add {
				p += fmt.Sprintf(":%08x:%08x", math.Float32bits(spfx.add[i]+0), math.Float32bits(spfx.mult[i])) // + 0: no -0
			}
		}
		ps = append(ps, p)
	}, mode, alpha, true, &spfx, false)
	return head + strings.Join(ps, ",")
}

func genBlend(dir string) {
	r := rand.New(rand.NewSource(20261212))
	cases, err := os.Create(filepath.Join(dir, "blend.cases"))
	check(err)
	exp, err := os.Create(filepath.Join(dir, "blend.expected"))
	check(err)
	cw, ew := bufio.NewWriter(cases), bufio.NewWriter(exp)
	edges := []int16{0, 1, 64, 127, 128, 129, 192, 200, 254, 255, 256, -1, 300}
	alpha := func() int16 {
		if r.Intn(2) == 0 {
			return edges[r.Intn(len(edges))]
		}
		return int16(r.Intn(257))
	}
	brights := []float32{1, 0, 0.5, 0.3, 1.5, 0.7}
	results := map[string]int{}
	for n := 0; n < 20000; n++ {
		c := blendCaseJ{Kind: "blend", Trans: int32(r.Intn(5)), Cur: int32(r.Intn(5)), Src: alpha(), Dst: alpha(),
			ISrc: math.Float32bits(float32(r.Intn(257)) * r.Float32()), IDst: math.Float32bits(float32(r.Intn(257)) * r.Float32())}
		if r.Intn(4) == 0 {
			c.Trans = int32(TT_default)
		}
		b := float32(1)
		if r.Intn(3) == 0 {
			b = brights[r.Intn(len(brights))]
			if r.Intn(2) == 0 {
				b = r.Float32() * 1.2
			}
		}
		c.Brightness = math.Float32bits(b)
		c.Mult = [3]uint32{math.Float32bits(1), math.Float32bits(1), math.Float32bits(1)}
		if r.Intn(4) > 0 {
			c.Neg, c.Invblend = r.Intn(2) == 0, int32(r.Intn(7)-3)
			for i := range c.Add {
				c.Add[i] = math.Float32bits(float32([]int{0, r.Intn(511) - 255, r.Intn(1500)}[r.Intn(3)]) / 255)
				c.Mult[i] = math.Float32bits(float32(r.Intn(600)) / 256)
			}
		}
		res := blendResult(c)
		results[res[strings.Index(res, "|")+1:]]++
		j, err := json.Marshal(c)
		check(err)
		fmt.Fprintln(cw, string(j))
		fmt.Fprintln(ew, res)
	}
	check(cw.Flush())
	check(ew.Flush())
	fmt.Printf("blend: 20000 cases, %d distinct pass lists\n", len(results))
}
