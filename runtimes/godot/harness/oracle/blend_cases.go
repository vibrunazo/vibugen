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
	case eq == BlendAdd && src == BlendZero && dst == BlendOneMinusSrcAlpha:
		return "dim"
	}
	return fmt.Sprintf("eq%d/%d/%d", eq, src, dst)
}

// blendResult is a case's result: the mode and alphas alphaToBlend gives, then the passes, each its blend and alpha
// (float32 bits), or "stop" for SubAdd, which the runtime does not port.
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
	spfx := ShaderPalFX{mult: [3]float32{1, 1, 1}}
	renderWithBlending(func(eq BlendEquation, src, dst BlendFunc, al float32) {
		ps = append(ps, fmt.Sprintf("%s:%08x", blendPass(eq, src, dst), math.Float32bits(al)))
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
