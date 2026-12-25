package main

// The command matcher's cases (oracle -gen writes cmd.cases and cmd.expected), written for vibugen. Command
// definitions are made at random and compiled by IKEMEN GO's own code (ikemen_cmd.go) the way compiler.go compiles a
// MUGEN character's (8291-8337: CommandList's defaults, time, steptime, buffer.time, ReadCommandSymbols with its
// errors ignored, ApplyBackwardCompatibility). Input streams are built to complete a definition, by trying candidate
// inputs on IKEMEN GO's own matcher, and then perturbed toward the edges: a window's last tick and the one after it,
// a charge one tick short, a wrong key, a key held from before, a facing flip, opposite directions under each SOCD
// method, a buffer reset. A case's expected result is a digest of the matcher's whole state after every tick
// (cmdState): the port's buffer counters, SOCD state, each command's timers and steps, and each name's state must
// equal IKEMEN GO's on every tick, not only where a command completes.
//
// The glue between IKEMEN GO's parts is written by hand from what it mirrors, and is read, not run against IKEMEN GO
// as a whole: cmdTick follows CommandList.InputUpdate's end for a character (input.go 2801-2825: B and F from L and R
// by the facing flag, SocdResolution, L and R back, updateInputTime) and CharList.commandUpdate's order (char.go
// 13277-13312: the input update, then BufReset instead of Step on a tick with no input).
//
// Cases of kind "cmdstop" use what the scope refuses (N, L, R and their diagonals, "|", a charge after "/") where
// the first tick reaches it: the port stops there, and IKEMEN GO's code is not run.

import (
	"bufio"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

// A tick's input: U, D, L, R, the ten buttons, the facing flag (Char.fbFlip) and no input (a BufReset tick).
const (
	inU = 1 << iota
	inD
	inL
	inR
	inButtons // a b c x y z s d w m: inButtons << 0 .. 9
)

const (
	inFlip  = 1 << 14
	inReset = 1 << 15
	// what holds the commands' buffer this tick, and the tick more a hit pause gives a character from before MUGEN 1.0
	inHitPause = 1 << 16
	inPause    = 1 << 17
	inExtra    = 1 << 18
)

type cmdStepJ struct {
	Greater, Or bool
	Keys        [][5]int32 // key, slash, tilde, dollar, chargetime
}

// cmdJ is a compiled command, written as a row of the backend's command data (CommandList.add_rows): [name, time,
// steptime, buffer.time, the order Step reads its steps in, its steps, and the definition, for reading the cases
// only]; each step [">", "|", its keys], each key [key, "/", "~", "$", charge].
type cmdJ struct {
	Name, Src               string
	Time, StepTime, BufTime int32
	Order                   []int
	Steps                   []cmdStepJ
}

func (j cmdJ) MarshalJSON() ([]byte, error) {
	steps := []any{}
	for _, s := range j.Steps {
		keys := []any{}
		for _, k := range s.Keys {
			keys = append(keys, []any{k[0], k[1] != 0, k[2] != 0, k[3] != 0, k[4]})
		}
		steps = append(steps, []any{s.Greater, s.Or, keys})
	}
	return json.Marshal([]any{j.Name, j.Time, j.StepTime, j.BufTime, j.Order, steps, j.Src})
}

type cmdCaseJ struct {
	Kind  string `json:"kind"`
	Socd  int    `json:"socd"`
	Cmds  []cmdJ `json:"cmds"`
	Other []cmdJ `json:"other,omitempty"` // a second list on the same buffer, as a player keeps one for each player's commands
	Ticks []int  `json:"ticks"`
}

type cmdDef struct {
	name, src     string
	time, buftime *int32
	legacy        bool
}

func i32p(v int32) *int32 { return &v }

func pick[T any](r *rand.Rand, xs []T) T { return xs[r.Intn(len(xs))] }

var cmdDirs = []string{"U", "D", "B", "F", "UB", "UF", "DB", "DF"}
var cmdCharges = []string{"1", "2", "3", "5", "10", "20", "30", "45", "60"}

func randButton(r *rand.Rand) string {
	if r.Intn(10) == 0 {
		return pick(r, []string{"d", "w", "m"}) // the configuration's buttons (data/common.cmd uses d and w)
	}
	return pick(r, []string{"a", "b", "c", "x", "y", "z", "s"})
}

// MUGEN-style motions; %b is a button, %n a charge time.
var cmdTemplates = []string{
	"~D, DF, F, %b", "~D, DB, B, %b", "~F, D, DF, %b", "~B, D, DB, %b", "~D, DF, F, DF, D, DB, B, %b",
	"~B, DB, D, DF, F, %b", "~%nB, F, %b", "~%nD, U, %b", "~%nDB, F, %b", "~%nDB, UF, %b", "~%n$B, F, %b",
	"~%n$D, $U, %b", "~%nUF, DB, %b", "F, F", "B, B", "D, D", "U, U", "~D, D", "F, F, %b", "/F, %b", "/B, %b",
	"/D, %b", "/DF, %b", "/$D, %b", "/$B, %b", "%b", "~%b", "/%b", "%b+%b", "%b+%b+%b", "/%b, %b", "~%n%b",
	"D, %b", "~D, %b", ">~F, >F", "D, DF, F", "$D, $U", "~$D, $U, %b", "DF", "$DB", "/$F", "/F", "~F", "F",
	"B, F, %b", "~D, DF, F, %b+%b", "~F, F, %b", "F, D, DF, %b", "~D, ~DF, ~F, %b", "~D, DF, >F, %b",
	"~D, DF, F, >%b", "%b, %b, F, %b, %b", "/F+%b", "/%b+%b", "~$DF, %b", "~$UB, %b", "$F, %b", "/$DB, F",
	"~%nD, ~U, %b", "~%nB, ~F", "D+%b", "~D+%b, F", "/D, /DF, F", "~%n$DB, F, %b", "~%n$UF, DB", "~%n$DF, %b",
	"~%n$UB, F, %b",
}

// Definitions IKEMEN GO compiles with an error, which a MUGEN character's compile ignores (compiler.go 8323-8330):
// the steps it made are kept.
var cmdMalformed = []string{
	"F,,%b", "F, %b,", "%b+", "+%b", "F+%b|y", "Fx", "q", "~~F, %b", ">>F, %b", "F, , %b", "  ", "", "F, ~, %b",
	"%b, 5", "~$$D, %b", "F+, %b", "D, DF, F, %b, ", ", F", "~D, DF, F, %b %b", "//F, %b",
}

func randKey(r *rand.Rand) string {
	p, dir := "", r.Intn(100) < 55
	if r.Intn(4) == 0 {
		p = "~"
		if r.Intn(4) == 0 {
			p += pick(r, cmdCharges)
		}
	}
	if r.Intn(6) == 0 {
		p = "/" + p
	}
	if dir {
		if r.Intn(4) == 0 {
			p += "$"
		}
		return p + pick(r, cmdDirs)
	}
	return p + randButton(r)
}

func randSrc(r *rand.Rand) string {
	fill := func(t string) string {
		for strings.Contains(t, "%b") {
			t = strings.Replace(t, "%b", randButton(r), 1)
		}
		for strings.Contains(t, "%n") {
			t = strings.Replace(t, "%n", pick(r, cmdCharges), 1)
		}
		return t
	}
	switch n := r.Intn(100); {
	case n < 45:
		return fill(pick(r, cmdTemplates))
	case n < 93:
		var steps []string
		for i, ns := 0, 1+r.Intn(5); i < ns; i++ {
			var keys []string
			nk := 1
			if r.Intn(5) == 0 {
				nk = 2 + r.Intn(2)
			}
			for j := 0; j < nk; j++ {
				keys = append(keys, randKey(r))
			}
			s := strings.Join(keys, "+")
			if r.Intn(7) == 0 {
				s = ">" + s
			}
			steps = append(steps, s)
		}
		return strings.Join(steps, ", ")
	default:
		return fill(pick(r, cmdMalformed))
	}
}

func randDef(r *rand.Rand, name string) cmdDef {
	d := cmdDef{name: name, src: randSrc(r), legacy: r.Intn(100) < 88}
	if r.Intn(100) >= 35 {
		d.time = i32p(pick(r, []int32{0, 1, 2, 3, 5, 8, 10, 12, 15, 18, 20, 25, 30, 40, 60, -1}))
	}
	if r.Intn(2) == 0 {
		d.buftime = i32p(pick(r, []int32{0, 1, 2, 3, 4, 5, 8, 15, 30, -3}))
	}
	return d
}

// compileCmd compiles a definition as compiler.go 8291-8337 compiles a MUGEN character's [Command] (ikemenver 0 when
// legacy), with CommandList's defaults (input.go 2618-2629).
func compileCmd(d cmdDef) Command {
	defaults := NewCommandList(nil)
	cm := newCommand()
	cm.name = d.name
	cm.maxtime = defaults.DefaultTime
	cm.maxbuftime = defaults.DefaultBufferTime
	cm.maxsteptime = defaults.DefaultStepTime
	cm.autogreater = defaults.DefaultAutoGreater
	cm.buffer_hitpause = defaults.DefaultBufferHitpause
	cm.buffer_pauseend = defaults.DefaultBufferPauseEnd
	cm.buffer_shared = defaults.DefaultBufferShared
	if d.time != nil {
		cm.maxtime = *d.time
	}
	if cm.maxsteptime <= 0 {
		cm.maxsteptime = cm.maxtime
	}
	if d.buftime != nil {
		cm.maxbuftime = Max(1, *d.buftime)
	}
	_ = cm.ReadCommandSymbols(d.src, NewCommandKeyRemap()) // a MUGEN character's errors are ignored
	if d.legacy {
		cm.ApplyBackwardCompatibility(0)
	}
	return *cm
}

func cmdToJ(c *Command, src string) cmdJ {
	b := func(v bool) int32 {
		if v {
			return 1
		}
		return 0
	}
	j := cmdJ{Name: c.name, Src: src, Time: c.maxtime, StepTime: c.maxsteptime, BufTime: c.maxbuftime,
		Order: append([]int{}, c.loopOrder...), Steps: []cmdStepJ{}}
	for _, s := range c.steps {
		sj := cmdStepJ{Greater: s.greater, Or: s.orLogic, Keys: [][5]int32{}}
		for _, k := range s.keys {
			sj.Keys = append(sj.Keys, [5]int32{int32(k.key), b(k.slash), b(k.tilde), b(k.dollar), k.chargetime})
		}
		j.Steps = append(j.Steps, sj)
	}
	return j
}

// cmdTick runs one tick of input through a player's lists, which share a buffer: the input update of a character's commands, then BufReset of each on a
// tick with no input, or Step (not the AI), in a hit pause or a pause that buffers when the tick says so (char.go 13308-13315).
func cmdTick(lists []*CommandList, in int) {
	inputUpdate(lists[0].Buffer, in)
	hpbuf, pausebuf := in&inHitPause != 0, in&inPause != 0
	for _, cl := range lists {
		if in&inReset != 0 {
			cl.BufReset()
		} else {
			cl.Step(false, false, hpbuf, pausebuf, Btoi(hpbuf || pausebuf)+Btoi(in&inExtra != 0))
		}
	}
}

// inputUpdate is the end of CommandList.InputUpdate for a character: B and F from L and R by the facing flag, SOCD,
// L and R back, the buffer's counters.
func inputUpdate(ib *InputBuffer, in int) {
	U, D, L, R := in&inU != 0, in&inD != 0, in&inL != 0, in&inR != 0
	bt := func(i int) bool { return in&(inButtons<<i) != 0 }
	a, b, c, x, y, z, s, d, w, m := bt(0), bt(1), bt(2), bt(3), bt(4), bt(5), bt(6), bt(7), bt(8), bt(9)
	flip := in&inFlip != 0
	var B, F bool
	if flip {
		B, F = R, L
	} else {
		B, F = L, R
	}
	U, D, B, F = ib.InputReader.SocdResolution(U, D, B, F)
	if flip {
		L, R = F, B
	} else {
		L, R = B, F
	}
	ib.updateInputTime(U, D, L, R, B, F, a, b, c, x, y, z, s, d, w, m)
}

// cmdState is the matcher's whole state after a tick, as the port writes it: the buffer's counters and previous
// counters (L and R are B and F by the facing flag, and only keys the scope refuses read them), SOCD's state, each
// command's curtime, curbuftime, completed steps and step timers in list order, and each name's state in name order.
func cmdState(cl *CommandList, names []string) string {
	ib, ir := cl.Buffer, cl.Buffer.InputReader
	var sb strings.Builder
	fmt.Fprintf(&sb, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d/", ib.Ub, ib.Db, ib.Bb, ib.Fb, ib.Nb, ib.ab, ib.bb,
		ib.cb, ib.xb, ib.yb, ib.zb, ib.sb, ib.db, ib.wb, ib.mb)
	fmt.Fprintf(&sb, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d/", ib.Up, ib.Dp, ib.Bp, ib.Fp, ib.Np, ib.ap, ib.bp,
		ib.cp, ib.xp, ib.yp, ib.zp, ib.sp, ib.dp, ib.wp, ib.mp)
	for _, v := range ir.SocdFirst {
		sb.WriteString(fmt.Sprint(Btoi(v)))
	}
	for _, v := range ir.SocdAllow {
		sb.WriteString(fmt.Sprint(Btoi(v)))
	}
	for _, g := range cl.Commands {
		for _, c := range g {
			fmt.Fprintf(&sb, "/%d %d ", c.curtime, c.curbuftime)
			for i := range c.completed {
				sb.WriteString(fmt.Sprint(Btoi(c.completed[i])))
			}
			for _, t := range c.stepTimers {
				fmt.Fprintf(&sb, " %d", t)
			}
		}
	}
	sb.WriteString("/")
	for _, n := range names {
		sb.WriteString(fmt.Sprint(Btoi(cl.GetState(n))))
	}
	return sb.String()
}

// cmdArms counts what a tick did to a list's commands, by what a faster matcher could get wrong: was is every command before the tick.
func cmdArms(arms map[string]int, cl *CommandList, was map[*Command]Command, in int) {
	underWay := func(c *Command) bool {
		for _, v := range c.completed {
			if v {
				return true
			}
		}
		return c.curtime > 0
	}
	for _, g := range cl.Commands {
		done := false // a command of the name completed: its buffer time went up, or is full again
		for k := range g {
			b := was[&g[k]]
			done = done || g[k].curbuftime > b.curbuftime || g[k].curbuftime == b.curbuftime && b.curbuftime > 0 && in&(inHitPause|inPause) == 0
		}
		for k := range g {
			c, b := &g[k], was[&g[k]]
			before := underWay(&b)
			switch {
			case in&inReset != 0:
				if before || b.curbuftime > 0 {
					arms["reset while one is under way or buffered"]++
				}
				continue
			case before && !underWay(c) && done && c.curbuftime <= b.curbuftime && len(g) > 1:
				arms["one under way cleared by another of its name"]++
			}
			if !before && len(c.steps) > 0 {
				first := true
				for _, key := range c.steps[0].keys {
					t := cl.Buffer.State(key)
					first = first && (t == 1 || key.slash && t > 0) && (key.chargetime <= 1 || cl.Buffer.StateCharge(key) >= key.chargetime)
				}
				if first && !underWay(c) && c.curbuftime < b.curbuftime+1 && len(c.steps) > 1 {
					arms["begun and undone on one tick"]++
				}
				if !first && len(c.steps) == 1 && b.curbuftime > 0 && c.steps[0].keys[0].key != 0 && cl.Buffer.State(c.steps[0].keys[0]) > 1 {
					arms["one step, its key held after"]++
				}
				if !first && b.curbuftime > 0 && in&(inHitPause|inPause) != 0 {
					arms["an idle one's buffer time held"]++
				}
				if !first && b.curbuftime > c.curbuftime {
					arms["an idle one's buffer time counted down"]++
				}
			}
		}
	}
}

// runCmdCase runs a case through IKEMEN GO's code, a list or two on one buffer: the result line and the names whose state was ever true.
// Each tick's state goes into states and what it did into arms, when given.
func runCmdCase(defs [][]cmdDef, socd int, ticks []int, states map[[16]byte]bool, arms map[string]int) (string, map[string]bool) {
	sys.cfg.Input.SOCDResolution = socd
	var lists []*CommandList
	var names [][]string
	for _, ds := range defs {
		cl := NewCommandList(NewInputBuffer())
		if len(lists) > 0 {
			cl.Buffer = lists[0].Buffer
		}
		for _, d := range ds {
			cl.Add(compileCmd(d))
		}
		ns := make([]string, len(cl.Commands))
		for n, i := range cl.Names {
			ns[i] = n
		}
		lists, names = append(lists, cl), append(names, ns)
	}
	var lines []string
	ever := map[string]bool{}
	for _, in := range ticks {
		var was []map[*Command]Command
		if arms != nil {
			for _, cl := range lists {
				m := map[*Command]Command{}
				for _, g := range cl.Commands {
					for k := range g {
						m[&g[k]] = withCopies(g[k])
					}
				}
				was = append(was, m)
			}
		}
		cmdTick(lists, in)
		var parts []string
		for i, cl := range lists {
			parts = append(parts, cmdState(cl, names[i]))
			if arms != nil {
				cmdArms(arms, cl, was[i], in)
			}
			for _, n := range names[i] {
				if cl.GetState(n) {
					ever[n] = true
				}
			}
		}
		lines = append(lines, strings.Join(parts, "//"))
		if states != nil {
			states[md5.Sum([]byte(lines[len(lines)-1]))] = true
		}
	}
	text := strings.Join(lines, "\n")
	if os.Getenv("VG_CMD_FULL") != "" {
		return strings.ReplaceAll(text, "\n", ";"), ever
	}
	sum := md5.Sum([]byte(text))
	return hex.EncodeToString(sum[:]), ever
}

// ---- building a stream ----

// Directions as the solver holds them, relative to facing: U, D, B, F.
const (
	rU = 1 << iota
	rD
	rB
	rF
)

func keyDirs(k CommandKey) int {
	switch k {
	case CK_U:
		return rU
	case CK_D:
		return rD
	case CK_B:
		return rB
	case CK_F:
		return rF
	case CK_UB:
		return rU | rB
	case CK_UF:
		return rU | rF
	case CK_DB:
		return rD | rB
	case CK_DF:
		return rD | rF
	}
	return 0
}

func keyButton(k CommandKey) int {
	if k >= CK_a && k <= CK_m {
		return 1 << (k - CK_a)
	}
	return 0
}

// physical is a tick's input from relative directions, buttons and the facing flag (B and F are R and L when
// flipped, as InputUpdate reads them).
func physical(dirs, buttons int, flip bool) int {
	in := buttons * inButtons
	if dirs&rU != 0 {
		in |= inU
	}
	if dirs&rD != 0 {
		in |= inD
	}
	back, fwd := dirs&rB != 0, dirs&rF != 0
	if flip {
		back, fwd = fwd, back
	}
	if back {
		in |= inL
	}
	if fwd {
		in |= inR
	}
	if flip {
		in |= inFlip
	}
	return in
}

type solver struct {
	ib         *InputBuffer
	cmd        Command
	dirs, btns int
	flip       bool
	ticks      []int
	stepTicks  []int // the tick each step was completed on
	// the ticks a charged direction was released on, with every direction that conflicts with it: going there at
	// once is where StateCharge negates MinInt32 (ignoreRecent), and IKEMEN GO's charge reads 0
	chargeReleases [][2]int
}

// try runs one tick on copies of the solver's buffer and command, through Command.Step, so that completeframe says
// whether the tick completed the command.
func (s *solver) try(dirs, btns int) (*InputBuffer, Command) {
	ib := *s.ib
	ir := *s.ib.InputReader
	ib.InputReader = &ir
	c := withCopies(s.cmd)
	inputUpdate(&ib, physical(dirs, btns, s.flip))
	c.Step(&ib, false, false, false, false, 0)
	return &ib, c
}

func (s *solver) commit(dirs, btns int) Command {
	ib, c := s.try(dirs, btns)
	s.ib, s.dirs, s.btns, s.cmd = ib, dirs, btns, c
	s.ticks = append(s.ticks, physical(dirs, btns, s.flip))
	return c
}

func withCopies(c Command) Command {
	c.completed = append([]bool(nil), c.completed...)
	c.stepTimers = append([]int32(nil), c.stepTimers...)
	return c
}

// reached is the step a tick's result has completed up to: len(steps) when the command completed.
func reached(c Command) int {
	if c.completeframe {
		return len(c.steps)
	}
	n := -1
	for i, v := range c.completed {
		if v {
			n = i
		}
	}
	return n
}

// solve appends ticks that complete the command from the solver's state, trying for each step the inputs its keys
// ask for and, when none completes it, a neutral tick or a hold as long as the step's charge first. It reports
// whether IKEMEN GO's matcher completed the command on them.
func (s *solver) solve(r *rand.Rand) bool {
	if len(s.cmd.steps) == 0 {
		return false
	}
	i := 0
	for i < len(s.cmd.steps) {
		st := s.cmd.steps[i]
		press, rel, pb, rb, charge, conflicts, held := 0, 0, 0, 0, int32(0), 0, 0
		for _, k := range st.keys {
			if k.tilde {
				rel |= keyDirs(k.key)
				rb |= keyButton(k.key)
				charge = Max(charge, k.chargetime)
				if k.chargetime > 1 && !k.dollar && keyDirs(k.key) != 0 {
					conflicts = (rU | rD | rB | rF) &^ keyDirs(k.key)
				}
				if k.dollar && keyDirs(k.key)&(rU|rD) != 0 && keyDirs(k.key)&(rB|rF) != 0 {
					held |= keyDirs(k.key) // "~$" on a diagonal: it reads 1 too while the diagonal stays held
				}
			} else {
				press |= keyDirs(k.key)
				pb |= keyButton(k.key)
			}
		}
		cands := [][2]int{}
		btns := (s.btns | pb) &^ rb
		if held != 0 && r.Intn(3) > 0 { // the diagonal held, and a direction it does not hold pressed
			var others []int
			for _, d := range []int{rU, rD, rB, rF} {
				if held&d == 0 {
					others = append(others, d)
				}
			}
			if len(others) > 0 {
				cands = append(cands, [2]int{held | pick(r, others), btns})
			}
		}
		if press != 0 {
			cands = append(cands, [2]int{press, btns})
		} else if rel != 0 {
			cands = append(cands, [2]int{0, btns}, [2]int{(rU | rD | rB | rF) &^ rel & pick(r, []int{rU, rD, rB, rF}), btns})
		}
		cands = append(cands, [2]int{s.dirs, btns}, [2]int{0, btns})
		ok := false
		for attempt := 0; attempt < 4 && !ok; attempt++ {
			for _, cd := range cands {
				_, c := s.try(cd[0], cd[1])
				if reached(c) >= i {
					c = s.commit(cd[0], cd[1])
					if conflicts != 0 {
						s.chargeReleases = append(s.chargeReleases, [2]int{len(s.ticks) - 1, conflicts})
					}
					n := reached(c)
					for j := i; j <= n && j < len(s.cmd.steps); j++ {
						s.stepTicks = append(s.stepTicks, len(s.ticks)-1)
					}
					if n >= len(s.cmd.steps) {
						return true
					}
					i = n + 1
					ok = true
					break
				}
			}
			if ok {
				break
			}
			// a neutral tick, releasing what is to be pressed; then a hold of what is to be released, as long as
			// the step's charge
			if attempt%2 == 0 {
				s.commit(0, s.btns&^pb)
			} else {
				hold := rel
				if hold == 0 {
					hold = press
				}
				// as long as the charge, or a tick shorter or longer
				for t, n := int32(0), Max(1, Max(1, charge)+int32(r.Intn(3))-1); t < n; t++ {
					s.commit(hold, s.btns|rb)
				}
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// ---- perturbing a stream ----

func perturb(r *rand.Rand, ticks []int, stepTicks []int, defs []cmdDef) ([]int, string) {
	t := append([]int(nil), ticks...)
	if len(t) == 0 {
		return t, "none"
	}
	at := func() int { return r.Intn(len(t)) }
	switch r.Intn(12) {
	case 0: // a window's edge: repeat the input before a step for as many ticks as put the next step one tick
		// either side of the command's time, or a few
		if len(stepTicks) < 2 {
			return t, "none"
		}
		k := 1 + r.Intn(len(stepTicks)-1)
		if stepTicks[k] < 1 || stepTicks[k] >= len(t) {
			return t, "none"
		}
		span := stepTicks[len(stepTicks)-1] - stepTicks[0]
		tm := int32(15)
		if defs[0].time != nil {
			tm = *defs[0].time
		}
		extra := int(tm) - span + r.Intn(3) - 1
		if extra < 1 || extra > 60 {
			extra = 1 + r.Intn(4)
		}
		p := stepTicks[k]
		ins := make([]int, extra)
		for i := range ins {
			ins[i] = t[p-1]
		}
		return append(t[:p], append(ins, t[p:]...)...), "stretch"
	case 1: // one tick early: drop a tick
		p := at()
		return append(t[:p], t[p+1:]...), "drop"
	case 2: // a wrong direction on one tick
		p := at()
		t[p] ^= pick(r, []int{inU, inD, inL, inR, inU | inL, inD | inR})
		return t, "wrongdir"
	case 3: // a wrong button on one tick
		p := at()
		t[p] ^= inButtons << r.Intn(10)
		return t, "wrongbutton"
	case 4: // an extra key between steps
		p := at()
		extra := t[p] | pick(r, []int{inU, inD, inL, inR}) | (inButtons << r.Intn(10))
		return append(t[:p], append([]int{extra}, t[p:]...)...), "extra"
	case 5: // a button held from before the stream to a random tick
		b, p := inButtons<<r.Intn(10), at()
		for i := 0; i <= p; i++ {
			t[i] |= b
		}
		return t, "heldbutton"
	case 6: // the facing flag turns at a tick, the stick held as it was
		p := at()
		for i := p; i < len(t); i++ {
			t[i] ^= inFlip
		}
		return t, "turn"
	case 7: // opposite directions together for a few ticks
		p := at()
		for i := p; i < len(t) && i < p+1+r.Intn(3); i++ {
			t[i] |= pick(r, []int{inU | inD, inL | inR, inU | inD | inL | inR, inD | inL | inR})
		}
		return t, "socd"
	case 8: // a tick with no input: the buffer is reset
		t[at()] |= inReset
		return t, "reset"
	case 10: // a direction that conflicts with a diagonal held, added for a tick or two
		for i, p := 0, at(); i < len(t)-p; i++ {
			if v, h := t[p+i]&(inU|inD) != 0, t[p+i]&(inL|inR) != 0; v && h {
				for k := p + i; k < len(t) && k < p+i+1+r.Intn(2); k++ {
					t[k] |= pick(r, []int{inU, inD, inL, inR})
				}
				return t, "diagconflict"
			}
		}
		return t, "none"
	case 9: // noise
		for i := range t {
			if r.Intn(30) == 0 {
				t[i] ^= 1 << r.Intn(14)
			}
		}
		return t, "noise"
	default:
		return t, "none"
	}
}

// ---- the cases ----

func genCmd(dir string) {
	r := rand.New(rand.NewSource(20261211))
	rp, held := rand.New(rand.NewSource(20261230)), 0 // the pauses, drawn apart
	cases, err := os.Create(filepath.Join(dir, "cmd.cases"))
	check(err)
	exp, err := os.Create(filepath.Join(dir, "cmd.expected"))
	check(err)
	cw, ew := bufio.NewWriter(cases), bufio.NewWriter(exp)
	var unsolvedLog *os.File // VG_CMD_UNSOLVED=<file>: the first definitions the solver could not complete
	if p := os.Getenv("VG_CMD_UNSOLVED"); p != "" {
		unsolvedLog, err = os.Create(p)
		check(err)
		defer unsolvedLog.Close()
	}
	seen := map[string]bool{}
	states := map[[16]byte]bool{} // the distinct matcher states after a tick
	forms := map[[5]int32]bool{}  // the distinct keys: key, slash, tilde, dollar, and whether it has a charge
	n, dup, solved, unsolvable, anyMatch, targetMatch := 0, 0, 0, 0, 0, 0
	kinds, arms := map[string]int{}, map[string]int{}
	write := func(c cmdCaseJ, result string) {
		b, err := json.Marshal(c)
		check(err)
		fmt.Fprintln(cw, string(b))
		fmt.Fprintln(ew, result)
	}
	for n < 20000 {
		socd := 0
		if r.Intn(2) == 0 {
			socd = r.Intn(5)
		}
		defs := []cmdDef{randDef(r, "t")}
		for i, nd := 0, r.Intn(4); i < nd; i++ {
			name := fmt.Sprintf("o%d", i)
			if r.Intn(5) == 0 {
				name = "t" // the same name defined twice
			}
			defs = append(defs, randDef(r, name))
		}
		sys.cfg.Input.SOCDResolution = socd
		target := compileCmd(defs[0])
		ib := NewInputBuffer()
		s := &solver{ib: ib, cmd: withCopies(target), flip: r.Intn(2) == 0}
		// a lead-in: neutral, or a button already held
		for i, nl := 0, r.Intn(4); i < nl; i++ {
			s.commit(0, s.btns|(r.Intn(3)/2)<<r.Intn(10))
		}
		ok := s.solve(r)
		targetSteps := s.stepTicks
		if ok {
			solved++
		} else if len(target.steps) > 0 {
			unsolvable++
			if unsolvedLog != nil {
				tm := "15"
				if defs[0].time != nil {
					tm = fmt.Sprint(*defs[0].time)
				}
				fmt.Fprintf(unsolvedLog, "%q time=%s legacy=%v steps=%d\n", defs[0].src, tm, defs[0].legacy, len(target.steps))
			}
		}
		// a second command after it, or the same again, while the first one's buffer may still count
		if len(defs) > 1 && r.Intn(5) < 2 {
			s.cmd = compileCmd(defs[1+r.Intn(len(defs)-1)])
			s.solve(r)
		} else if r.Intn(5) == 0 {
			s.cmd = target
			s.cmd.completed = make([]bool, len(target.completed))
			s.cmd.stepTimers = make([]int32, len(target.stepTimers))
			s.solve(r)
		}
		maxbuf := int32(1)
		for _, d := range defs {
			if d.buftime != nil {
				maxbuf = Max(maxbuf, *d.buftime)
			}
		}
		for i, nt := 0, int(maxbuf)+2+r.Intn(6); i < nt; i++ {
			s.commit(s.dirs*(r.Intn(2)), s.btns*(r.Intn(2)))
		}
		ticks, how := s.ticks, "none"
		if len(s.chargeReleases) > 0 && r.Intn(2) == 0 {
			// the release of a charge to every conflicting direction at once
			cr := pick(r, s.chargeReleases)
			ticks = append([]int(nil), ticks...)
			ticks[cr[0]] = ticks[cr[0]]&^(inU|inD|inL|inR) | physical(cr[1], 0, ticks[cr[0]]&inFlip != 0)
			if r.Intn(3) > 0 {
				socd = 0 // up and down together reach the buffer only when SOCD keeps both
			}
			how = "chargewrap"
		}
		for i, np := 0, r.Intn(3); i < np; i++ {
			var h string
			ticks, h = perturb(r, ticks, targetSteps, defs)
			if h != "none" {
				how = h
			}
		}
		if len(ticks) > 200 {
			ticks = ticks[:200]
		}
		if rp.Intn(3) == 0 { // a hit pause or a pause, or two, at any time
			ticks = append([]int(nil), ticks...)
			for i := rp.Intn(2); i >= 0; i-- {
				hold := pick(rp, []int{inHitPause, inHitPause | inExtra, inPause})
				for at, end := rp.Intn(len(ticks)), 1+rp.Intn(20); at < len(ticks) && end > 0; at, end = at+1, end-1 {
					ticks[at] |= hold
				}
			}
			held++
		}
		result, ever := runCmdCase([][]cmdDef{defs}, socd, ticks, nil, nil)
		c := cmdCaseJ{Kind: "cmd", Socd: socd, Ticks: ticks}
		for _, d := range defs {
			cm := compileCmd(d)
			c.Cmds = append(c.Cmds, cmdToJ(&cm, d.src))
		}
		key, _ := json.Marshal(c)
		if seen[string(key)] {
			dup++
			continue
		}
		seen[string(key)] = true
		runCmdCase([][]cmdDef{defs}, socd, ticks, states, arms)
		for _, cj := range c.Cmds {
			for _, st := range cj.Steps {
				for _, k := range st.Keys {
					forms[[5]int32{k[0], k[1], k[2], k[3], Btoi(k[4] > 1)}] = true
				}
			}
		}
		kinds[how]++
		if len(ever) > 0 {
			anyMatch++
		}
		if ever["t"] {
			targetMatch++
		}
		write(c, result)
		n++
	}
	// what a faster matcher could get wrong, drawn apart: two lists on one buffer, two commands of one name of which one completes on the way to
	// the other, a command of one step whose key stays held, and a step the scope refuses that is never asked for, since the one before is not done
	rf := rand.New(rand.NewSource(20261226))
	fast := map[string]int{}
	for nf := 0; nf < 6000; {
		kind := pick(rf, []string{"two lists", "two lists", "one name", "held", "refused step not reached"})
		lists := [][]cmdDef{{randDef(rf, "t")}}
		socd := 0
		var press string // the button a refused step waits for: no tick has it
		switch kind {
		case "two lists":
			for i, nd := 0, rf.Intn(3); i < nd; i++ {
				lists[0] = append(lists[0], randDef(rf, fmt.Sprintf("o%d", i)))
			}
			other := []cmdDef{randDef(rf, pick(rf, []string{"t", "o0", "u"}))}
			for i, nd := 0, rf.Intn(3); i < nd; i++ {
				other = append(other, randDef(rf, fmt.Sprintf("o%d", i)))
			}
			if rf.Intn(3) == 0 { // the same command in both, with a time of its own
				other[0].src = lists[0][0].src
			}
			lists = append(lists, other)
		case "one name":
			d := lists[0][0]
			d.src += ", " + pick(rf, []string{"a", "b", "x", ">c", "F", "~D", "/B"})
			lists[0] = append(lists[0], d)
			if rf.Intn(2) == 0 {
				lists[0][0], lists[0][1] = lists[0][1], lists[0][0]
			}
		case "held":
			lists[0][0].src = randKey(rf)
		case "refused step not reached":
			press = randButton(rf)
			lists[0][0].src = press + ", " + pick(rf, []string{"N", "L", "/R", "~UL", "x|y", "/10a", "L+x"})
			if rf.Intn(2) == 0 { // the refused key in the first step, behind the button
				lists[0][0].src = press + "+" + pick(rf, []string{"N", "L", "/R", "~UL", "/10a"}) + pick(rf, []string{"", ", a", ", F"})
			}
			lists[0] = append(lists[0], randDef(rf, "o0"))
		}
		s := &solver{ib: NewInputBuffer(), cmd: withCopies(compileCmd(lists[0][len(lists[0])-1])), flip: rf.Intn(2) == 0}
		if kind == "two lists" || kind == "held" {
			s.cmd = withCopies(compileCmd(lists[0][0]))
		}
		sys.cfg.Input.SOCDResolution = socd
		s.solve(rf)
		if kind == "two lists" {
			s.cmd = withCopies(compileCmd(lists[1][0]))
			s.solve(rf)
		}
		steps := s.stepTicks
		for i, nt := 0, 2+rf.Intn(25); i < nt; i++ {
			if kind == "held" {
				s.commit(s.dirs, s.btns)
			} else {
				s.commit(s.dirs*rf.Intn(2), s.btns*rf.Intn(2))
			}
		}
		ticks := s.ticks
		if rf.Intn(2) == 0 {
			ticks, _ = perturb(rf, ticks, steps, lists[0])
		}
		if len(ticks) > 200 {
			ticks = ticks[:200]
		}
		if rf.Intn(3) == 0 {
			ticks[rf.Intn(len(ticks))] |= inReset
		}
		if rf.Intn(3) == 0 {
			hold := pick(rf, []int{inHitPause, inHitPause | inExtra, inPause})
			for at, end := rf.Intn(len(ticks)), 1+rf.Intn(20); at < len(ticks) && end > 0; at, end = at+1, end-1 {
				ticks[at] |= hold
			}
		}
		if press != "" {
			for i := range ticks {
				ticks[i] &^= inButtons * keyButton(compileCmd(cmdDef{name: "p", src: press}).steps[0].keys[0].key)
			}
		}
		c := cmdCaseJ{Kind: "cmd", Socd: socd, Ticks: ticks}
		for i, ds := range lists {
			for _, d := range ds {
				cm := compileCmd(d)
				if i == 0 {
					c.Cmds = append(c.Cmds, cmdToJ(&cm, d.src))
				} else {
					c.Other = append(c.Other, cmdToJ(&cm, d.src))
				}
			}
		}
		key, _ := json.Marshal(c)
		if seen[string(key)] {
			continue
		}
		seen[string(key)] = true
		result, _ := runCmdCase(lists, socd, ticks, states, arms)
		write(c, result)
		fast[kind]++
		nf++
	}
	nstop := 0
	// "|" beside a command of the same keys joined by "+": the run stops all the same
	for _, keys := range [][2]string{{"x", "y"}, {"F", "a"}, {"~D", "b"}} {
		for _, first := range []string{"+", "|"} {
			c := cmdCaseJ{Kind: "cmdstop", Ticks: []int{0, 0, 0}}
			for i, join := range []string{first, map[string]string{"+": "|", "|": "+"}[first]} {
				d := cmdDef{name: fmt.Sprintf("t%d", i), src: keys[0] + join + keys[1]}
				cm := compileCmd(d)
				c.Cmds = append(c.Cmds, cmdToJ(&cm, d.src))
			}
			write(c, "stop")
			nstop++
		}
	}
	// what the scope refuses, where the first tick reaches it: the port stops
	// (the stick held at F, or at D and F for "/2DF", with a and x: a charge after "/" reaches StateCharge; and F
	// alone for "F, >x+L", where the ">" check meets L)
	stops := []string{"N", "$N", "~N", "~$N", "L", "R", "UL", "UR", "DL", "DR", "~L", "$R", "/30F", "/5$F", "/10a",
		"F|x", "a|b", "/2DF", "F, >x+L"}
	for _, src := range stops {
		hold := inR | inButtons | inButtons<<3
		switch src {
		case "/2DF":
			hold |= inD
		case "F, >x+L": // F alone: x not pressed fails the step before L is read, and the ">" check meets L
			hold = inR
		}
		for k := 0; k < 4; k++ {
			d := cmdDef{name: "t", src: src + pick(r, []string{"", ", x", ", F, a"}), legacy: r.Intn(2) == 0}
			cm := compileCmd(d)
			ticks := []int{}
			for i := 0; i < 3+r.Intn(5); i++ {
				ticks = append(ticks, hold)
			}
			write(cmdCaseJ{Kind: "cmdstop", Socd: r.Intn(5), Cmds: []cmdJ{cmdToJ(&cm, d.src)}, Ticks: ticks}, "stop")
			nstop++
			// the same as a later step, and behind another key of the first: the port stops once that one is pressed, on the third tick
			for _, join := range []string{", ", "+"} {
				if k := cm.steps[0].keys[0].key; join == "+" && (len(cm.steps) > 1 || cm.steps[0].orLogic || k < CK_L || k > CK_N || k > CK_R && k < CK_UL) {
					continue // not refused as soon as it is asked: a charge while held, "|", or a later step
				}
				later := cmdDef{name: "t", src: "b" + join + src, legacy: d.legacy}
				lcm := compileCmd(later)
				first := append([]int{0, 0, inButtons << 1}, ticks...)
				write(cmdCaseJ{Kind: "cmdstop", Cmds: []cmdJ{cmdToJ(&lcm, later.src)}, Ticks: first}, "stop")
				nstop++
			}
		}
	}
	check(cw.Flush())
	check(ew.Flush())
	check(cases.Close())
	check(exp.Close())
	fmt.Printf("cmd: %d distinct cases (%d repeats left out), %d with a command that completed, %d where the "+
		"first definition did; the solver completed %d first definitions on IKEMEN GO's matcher and could not "+
		"complete %d; perturbations %v; %d distinct keys (key, /, ~, $, a charge) and %d distinct matcher states "+
		"after a tick; %d cases with a pause; %v more for what a faster matcher could get wrong; commands and ticks with %v; and %d cases that stop\n",
		n, dup, anyMatch, targetMatch, solved, unsolvable, kinds, len(forms), len(states), held, fast, arms, nstop)
}
