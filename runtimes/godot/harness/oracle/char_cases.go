package main

// Cases for the runtime's ports of IKEMEN GO's Char functions, written for vibugen: Char.posUpdate, Char.enemy,
// Char.isEnemyOf and CharList.updateRunOrder (ikemen_char.go, copied verbatim). Each case is a JSON line; the expected
// result is a text line the runtime's adapter (harness/char_adapter.gd) writes the same way. A posUpdate case outside
// the port's domain (physics S, C or A) expects "stop": the port stops the run there, and IKEMEN GO's code is not run.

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

type jsonChar struct {
	ID       int32  `json:"id"`
	TeamSide int    `json:"teamside"` // IKEMEN GO's: -1, 0 or 1
	Disabled bool   `json:"disabled"`
	Standby  bool   `json:"standby"`
	Move     string `json:"move"` // I, H or A
	Helper   int32  `json:"helper"`
	First    bool   `json:"first"`
	Last     bool   `json:"last"`
}

type charCase struct {
	Kind     string     `json:"kind"`
	Pos      [3]string  `json:"pos,omitempty"`
	Vel      [3]string  `json:"vel,omitempty"`
	Facing   string     `json:"facing,omitempty"`
	Localscl string     `json:"localscl,omitempty"`
	Physics  string     `json:"physics,omitempty"`
	Chars    []jsonChar `json:"chars,omitempty"`
	C        int        `json:"c"`
	N        int32      `json:"n"`
}

var posFloats = []float32{0, float32(math.Copysign(0, -1)), 1, -1, 0.5, 3, -3, 2.4, -2.2, 160, -245, 1e-7, 0.1, 1.0 / 3,
	16777216, 16777217, -16777216, 3.4e38, -3.4e38, 1e-45}

func randPosFloat(r *rand.Rand) float32 {
	if r.Intn(2) == 0 {
		return posFloats[r.Intn(len(posFloats))]
	}
	return float32(r.NormFloat64() * 1000)
}

func (j jsonChar) char() *Char {
	c := &Char{id: j.ID, teamside: j.TeamSide, helperIndex: j.Helper}
	if j.Disabled {
		c.scfFlags |= SCF_disabled
	}
	if j.Standby {
		c.scfFlags |= SCF_standby
	}
	c.ss.moveType = map[string]MoveType{"I": MT_I, "H": MT_H, "A": MT_A}[j.Move]
	if j.First {
		c.asfFlags |= ASF_runfirst
	}
	if j.Last {
		c.asfFlags |= ASF_runlast
	}
	return c
}

func randChars(r *rand.Rand, n int) []jsonChar {
	var cs []jsonChar
	ids := r.Perm(n * 3)
	for i := 0; i < n; i++ {
		cs = append(cs, jsonChar{ID: int32(ids[i]), TeamSide: r.Intn(3) - 1, Disabled: r.Intn(6) == 0,
			Standby: r.Intn(6) == 0, Move: []string{"I", "H", "A"}[r.Intn(3)], Helper: int32(r.Intn(3)) * int32(r.Intn(2)),
			First: r.Intn(5) == 0, Last: r.Intn(5) == 0})
	}
	return cs
}

func runCharCase(k charCase) string {
	switch k.Kind {
	case "posupdate":
		if k.Physics != "N" {
			return "stop"
		}
		c := &Char{localcoord: 320, facing: decF(k.Facing), localscl: decF(k.Localscl)}
		for i := 0; i < 3; i++ {
			c.pos[i], c.vel[i] = decF(k.Pos[i]), decF(k.Vel[i])
		}
		c.ss.physics = ST_N
		sys.charList.enemyNearChanged = false
		sys.gameWidth = 1280
		c.posUpdate()
		return fmt.Sprintf("pos=%s old=%s vel=%s near=%t", f3s(c.pos), f3s(c.oldPos), f3s(c.vel),
			sys.charList.enemyNearChanged)
	case "enemy":
		sys.chars = nil
		var cs []*Char
		for _, j := range k.Chars {
			ch := j.char()
			cs = append(cs, ch)
			sys.chars = append(sys.chars, []*Char{ch})
		}
		got := cs[k.C].enemy(k.N)
		for i, ch := range cs {
			if ch == got {
				return fmt.Sprintf("enemy=%d", i)
			}
		}
		return "enemy=-1"
	case "isenemy":
		return fmt.Sprintf("enemy=%t", k.Chars[0].char().isEnemyOf(k.Chars[1].char()))
	case "runorder":
		sys.charList.runOrder = nil
		for _, j := range k.Chars {
			sys.charList.runOrder = append(sys.charList.runOrder, j.char())
		}
		sys.charList.updateRunOrder()
		var ids []string
		set := 0
		for _, ch := range sys.charList.runOrder {
			ids = append(ids, fmt.Sprint(ch.id))
			if ch.asf(ASF_runfirst) || ch.asf(ASF_runlast) {
				set++
			}
		}
		return fmt.Sprintf("order=%s flags=%d", strings.Join(ids, ","), set)
	}
	panic("unknown case kind " + k.Kind)
}

func decF(h string) float32 {
	var u uint32
	fmt.Sscanf(h, "%08x", &u)
	return math.Float32frombits(u)
}

func f3s(a [3]float32) string { return encF(a[0]) + "," + encF(a[1]) + "," + encF(a[2]) }

func genChar(dir string) {
	r := rand.New(rand.NewSource(20261211))
	cases, err := os.Create(filepath.Join(dir, "char.cases"))
	check(err)
	exp, err := os.Create(filepath.Join(dir, "char.expected"))
	check(err)
	cw, ew := bufio.NewWriter(cases), bufio.NewWriter(exp)
	emit := func(k charCase) {
		b, err := json.Marshal(k)
		check(err)
		fmt.Fprintln(cw, string(b))
		fmt.Fprintln(ew, runCharCase(k))
	}
	n := 0
	for i := 0; i < 3000; i++ {
		k := charCase{Kind: "posupdate", Facing: encF([]float32{1, -1}[r.Intn(2)]),
			Localscl: encF([]float32{1, 0.5, 2, 0.25, 4}[r.Intn(5)]), Physics: "N"}
		if i%6 == 5 {
			k.Physics = []string{"S", "C", "A"}[r.Intn(3)]
		}
		for j := 0; j < 3; j++ {
			k.Pos[j], k.Vel[j] = encF(randPosFloat(r)), encF(randPosFloat(r))
		}
		emit(k)
		n++
	}
	for i := 0; i < 3000; i++ {
		cs := randChars(r, 2+r.Intn(7))
		emit(charCase{Kind: "enemy", Chars: cs, C: r.Intn(len(cs)), N: int32(r.Intn(5)) - 1})
		emit(charCase{Kind: "isenemy", Chars: randChars(r, 2)})
		emit(charCase{Kind: "runorder", Chars: randChars(r, 1+r.Intn(8))})
		n += 3
	}
	check(cw.Flush())
	check(ew.Flush())
	check(cases.Close())
	check(exp.Close())
	fmt.Printf("char: %d cases\n", n)
}
