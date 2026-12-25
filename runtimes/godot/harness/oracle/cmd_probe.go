package main

// oracle -cmdprobe: what a command probe's variables should read, written for vibugen (probe 30,
// oracle/probes/p30-commands.md). It compiles a character's [Command] sections and then the configuration's (name,
// command, time and buffer.time, as compileCmd compiles them), runs each player's commands through IKEMEN GO's own
// InputBuffer and CommandList (ikemen_cmd.go) on an input script's keys, tick by tick from tick 0, with the same glue as
// the random cases (cmdTick), and writes, for each player and each variable a "var(n) = command = "name"" line of the
// character's command file stores, the ticks on which it reads 1. P1 faces right and P2 left throughout, with the
// pin's SOCD method, 0, after preframes ticks with no key: the engine's frames before the trace's tick 0, on which the
// command lists are updated with nothing pressed (the T line's frame on tick 0; probe 30 found 2). It predicts the
// engine's run from the matcher's functions alone: what else the engine does between the replay and the trigger (the
// round's reset, the facing, the order of a tick) is what the probe checks.
//
//	oracle -cmdprobe [-preframes n] [-all] <character.cmd> <configuration's common.cmd> <script.input>
//
// With -all it also writes, for each player and each command name (the character's first, then the configuration's),
// the ticks on which it reads 1.

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	cmdSectionRe = regexp.MustCompile(`(?i)^\[command\]`)
	cmdKeyRe     = regexp.MustCompile(`^\s*([a-zA-Z.]+)\s*=\s*(.*?)\s*$`)
	cmdVarRe     = regexp.MustCompile(`(?i)var\((\d+)\)\s*=\s*command\s*=\s*"([^"]*)"`)
)

// readCmdFile gives a command file's [Command] sections as definitions, and its "var(n) = command = "name"" stores.
func readCmdFile(path string) ([]cmdDef, map[int]string) {
	b, err := os.ReadFile(path)
	check(err)
	var defs []cmdDef
	vars := map[int]string{}
	in := false
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if k := strings.Index(l, ";"); k >= 0 {
			l = l[:k]
		}
		if m := cmdVarRe.FindStringSubmatch(l); m != nil {
			n, _ := strconv.Atoi(m[1])
			vars[n] = m[2]
		}
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			in = cmdSectionRe.MatchString(t)
			if in {
				defs = append(defs, cmdDef{legacy: true})
			}
			continue
		}
		m := cmdKeyRe.FindStringSubmatch(l)
		if !in || m == nil {
			continue
		}
		d := &defs[len(defs)-1]
		switch strings.ToLower(m[1]) {
		case "name":
			d.name = strings.Trim(m[2], `"`)
		case "command":
			d.src = m[2]
		case "time", "buffer.time":
			v, err := strconv.Atoi(m[2])
			check(err)
			if strings.ToLower(m[1]) == "time" {
				d.time = i32p(int32(v))
			} else {
				d.buftime = i32p(int32(v))
			}
		}
	}
	return defs, vars
}

// readScript gives an input script's keys by frame and controller, as oracle/driver/replay writes them.
func readScript(path string) [][8]int {
	f, err := os.Open(path)
	check(err)
	defer f.Close()
	var frames [][8]int
	type hold struct{ first, last, ctrl, bits int }
	var holds []hold
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		if k := strings.Index(l, "#"); k >= 0 {
			l = l[:k]
		}
		fs := strings.Fields(l)
		switch {
		case len(fs) == 0, fs[0] == "seed", fs[0] == "pmtime":
		case fs[0] == "frames":
			n, err := strconv.Atoi(fs[1])
			check(err)
			frames = make([][8]int, n)
		default:
			a, b, isRange := strings.Cut(fs[0], "-")
			h := hold{}
			h.first, err = strconv.Atoi(a)
			check(err)
			h.last = h.first
			if isRange {
				h.last, err = strconv.Atoi(b)
				check(err)
			}
			h.ctrl, err = strconv.Atoi(fs[1][1:])
			check(err)
			for _, r := range fs[2] {
				k := strings.IndexRune("UDLRabcxyzsdwm", r)
				if k < 0 {
					panic("unknown key " + string(r))
				}
				h.bits |= 1 << k
			}
			holds = append(holds, h)
		}
	}
	for _, h := range holds {
		for t := h.first; t <= h.last; t++ {
			frames[t][h.ctrl-1] |= h.bits
		}
	}
	return frames
}

// traceFacing gives, by tick, each player's facing at the end of that tick, from a trace's E lines (slots 0 and 1, no
// helper): the engine's own, turns included.
func traceFacing(path string) map[int][2]float64 {
	b, err := os.ReadFile(path)
	check(err)
	out := map[int][2]float64{}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		f := strings.Fields(l)
		if len(f) < 20 || f[0] != "E" || f[5] != "0" {
			continue
		}
		tick, _ := strconv.Atoi(f[1])
		slot, _ := strconv.Atoi(f[2])
		facing, _ := strconv.ParseFloat(f[19], 64)
		if slot < 2 {
			v := out[tick]
			v[slot] = facing
			out[tick] = v
		}
	}
	return out
}

func cmdProbe(charCmd, commonCmd, script string, preframes int, all bool, facingTrace string) {
	defs, vars := readCmdFile(charCmd)
	common, _ := readCmdFile(commonCmd)
	defs = append(defs, common...)
	frames := readScript(script)
	sys.cfg.Input.SOCDResolution = 0
	var ns []int
	for n := range vars {
		ns = append(ns, n)
	}
	sort.Ints(ns)
	var names []string // with all, every command's name, the character's first, each once
	seen := map[string]bool{}
	for _, d := range defs {
		if all && !seen[d.name] {
			seen[d.name] = true
			names = append(names, d.name)
		}
	}
	fmt.Printf("# oracle -cmdprobe: %d commands (%d of the character's), %d frames after %d with no key; ticks on which "+
		"each variable reads 1\n", len(defs), len(defs)-len(common), len(frames), preframes)
	for p := 0; p < 2; p++ {
		cl := NewCommandList(NewInputBuffer())
		for _, d := range defs {
			cl.Add(compileCmd(d))
		}
		on := map[int][]int{}
		onName := map[string][]int{}
		for t := 0; t < preframes; t++ {
			in := 0
			if p == 1 {
				in = inFlip
			}
			cmdTick([]*CommandList{cl}, in)
		}
		var facing map[int][2]float64
		if facingTrace != "" {
			facing = traceFacing(facingTrace)
		}
		for t, f := range frames {
			in := f[p]
			if facing != nil { // each tick's facing as the engine had it at the tick's end
				if fc, ok := facing[t]; ok && fc[p] < 0 {
					in |= inFlip
				} else if !ok && p == 1 {
					in |= inFlip
				}
			} else if p == 1 { // P2 faces left: back and forward are R and L
				in |= inFlip
			}
			cmdTick([]*CommandList{cl}, in)
			for _, n := range ns {
				if cl.GetState(vars[n]) {
					on[n] = append(on[n], t)
				}
			}
			for _, name := range names {
				if cl.GetState(name) {
					onName[name] = append(onName[name], t)
				}
			}
		}
		for _, n := range ns {
			fmt.Printf("p%d var(%d) %s:%s\n", p+1, n, vars[n], tickRanges(on[n]))
		}
		for _, name := range names {
			fmt.Printf("p%d command %q:%s\n", p+1, name, tickRanges(onName[name]))
		}
	}
}

// tickRanges writes ticks as " a b-c ...", or " never".
func tickRanges(ts []int) string {
	if len(ts) == 0 {
		return " never"
	}
	var b strings.Builder
	for i := 0; i < len(ts); {
		j := i
		for j+1 < len(ts) && ts[j+1] == ts[j]+1 {
			j++
		}
		if j == i {
			fmt.Fprintf(&b, " %d", ts[i])
		} else {
			fmt.Fprintf(&b, " %d-%d", ts[i], ts[j])
		}
		i = j + 1
	}
	return b.String()
}
