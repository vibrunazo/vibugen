//go:build go1.22

package godot

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// bolaCmdProbe runs Bola's commands (data/commands.tres) through the runtime's CommandList, one list a player, on the
// keys of probe 34's replay (frames.txt, a line a frame: P1's bits, P2's, then whether each faces left that tick),
// with the pin's SOCD method 0, after 2 frames with no key (P1 facing right, P2 left), and prints, for each player and
// each name in names.txt, the ticks on which the command reads 1, as oracle -cmdprobe -all writes them.
const bolaCmdProbe = `extends SceneTree

const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const InputBuffer = preload("res://vibugen_runtime/input/input_buffer.gd")
const InputReader = preload("res://vibugen_runtime/input/input_reader.gd")


func _initialize() -> void:
	InputReader.method = 0
	var rows: Array = load("res://chars/bola/data/commands.tres").commands
	var names := FileAccess.get_file_as_string("res://names.txt").split("\n", false)
	var frames := FileAccess.get_file_as_string("res://frames.txt").split("\n", false)
	for p in 2:
		var cl := CommandList.new(InputBuffer.new())
		cl.add_rows(rows)
		for f in 2:
			cl.input_update(0, p == 1)
			cl.step()
		var on := {}
		for t in frames.size():
			var fr := frames[t].split(",")
			cl.input_update(int(fr[p]), fr[2 + p] == "1")
			cl.step()
			for n in names:
				if cl.get_state(n):
					if not on.has(n):
						on[n] = []
					on[n].append(t)
		for n in names:
			print("p%d command \"%s\": %s" % [p + 1, n, " ".join(on.get(n, []).map(func(x): return str(x)))])
	quit()
`

// TestBolaCommandProbe: probe 34 on the runtime (oracle/probes/p34-bola-commands.md). Bola's commands, as the backend
// writes them (its states are refused, its commands are not), through the runtime's matcher on the replay's keys,
// must read 1 on exactly the ticks IKEMEN GO's own matcher gives, for each of the 105 names and both players: with P1
// facing right and P2 left throughout (p34-expected.txt, the prediction made before the run), and with each tick's
// facing as stock's run had it (p34-expected-facing.txt, from the stored trace: Bola's dash carries P1 past P2 and it
// turns, so B and F swap in the middle of commands). All 105 names IKEMEN GO reports are compared, the configuration's
// included: the stand-in engine's data/common.cmd defines each name the release's adds to Bola's, as the release does.
func TestBolaCommandProbe(t *testing.T) {
	needGodot(t)
	probes := filepath.Join("..", "..", "oracle", "probes")
	ch, _, err := compileChild(t, filepath.Join("..", "..", "chars", "bola-v1.1", "bola.def"))
	if err != nil {
		t.Fatal(err)
	}
	out, _ := Emit(ch, "bola", Options{})
	tres := out.Files["chars/bola/data/commands.tres"]
	if tres == nil {
		t.Fatal("no commands.tres written")
	}
	frames := scriptFrames(t, filepath.Join(probes, "p34.input"))
	// every name IKEMEN GO reports (p34-expected.txt's P1 lines), each of which the build must define
	defined := map[string]bool{}
	for _, c := range ch.Commands {
		defined[string(c.Name)] = true
	}
	var own []string
	eb, err := os.ReadFile(filepath.Join(probes, "p34-expected.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(strings.ReplaceAll(string(eb), "\r\n", "\n"), "\n") {
		if m := regexp.MustCompile(`^p1 command "(.*)":`).FindStringSubmatch(l); m != nil {
			if !defined[m[1]] {
				t.Errorf("command %q: IKEMEN GO reports it, the build does not define it", m[1])
			}
			own = append(own, m[1])
		}
	}
	if len(own) != 105 {
		t.Fatalf("%d names in p34-expected.txt, 105 expected", len(own))
	}
	facing := traceFacingLeft(t, filepath.Join(probes, "p34", "p34.trace"))
	for _, c := range []struct {
		name, expected string
		facing         map[int][2]bool
	}{{"fixed facing", "p34-expected.txt", nil}, {"the run's facing", "p34-expected-facing.txt", facing}} {
		t.Run(c.name, func(t *testing.T) {
			var fl []string
			turned := 0
			for i, f := range frames {
				left := [2]bool{false, true}
				if c.facing != nil {
					if fc, ok := c.facing[i]; ok {
						left = fc
					}
				}
				if left[0] {
					turned++
				}
				fl = append(fl, fmt.Sprintf("%d,%d,%d,%d", f[0], f[1], btoi(left[0]), btoi(left[1])))
			}
			dir := project(t, map[string][]byte{"probe.gd": []byte(bolaCmdProbe), "chars/bola/data/commands.tres": tres,
				"names.txt": []byte(strings.Join(own, "\n") + "\n"), "frames.txt": []byte(strings.Join(fl, "\n") + "\n")})
			log, code := runGodot(t, dir, "probe.gd", 300*time.Second)
			if code != 0 {
				t.Fatalf("exit %d\n%s", code, tail(log, 20))
			}
			got := map[string]string{}
			line := regexp.MustCompile(`^p(\d) command "(.*)": ?(.*)$`)
			for _, l := range strings.Split(strings.ReplaceAll(log, "\r\n", "\n"), "\n") {
				if m := line.FindStringSubmatch(l); m != nil {
					got["p"+m[1]+" "+m[2]] = m[3]
				}
			}
			want := map[string]string{}
			b, err := os.ReadFile(filepath.Join(probes, c.expected))
			if err != nil {
				t.Fatal(err)
			}
			for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
				if m := regexp.MustCompile(`^p(\d) command "(.*)":(.*)$`).FindStringSubmatch(l); m != nil {
					want["p"+m[1]+" "+m[2]] = expandTicks(m[3])
				}
			}
			differ, fired := 0, 0
			for p := 1; p <= 2; p++ {
				for _, n := range own {
					k := fmt.Sprintf("p%d %s", p, n)
					w, ok := want[k]
					if !ok {
						t.Fatalf("%s: not in %s", k, c.expected)
					}
					if got[k] != w {
						if differ < 10 {
							t.Errorf("%s: the runtime reads 1 on %q, IKEMEN GO's matcher on %q", k, got[k], w)
						}
						differ++
					}
					if w != "" {
						fired++
					}
				}
			}
			t.Logf("%d names a player, %d frames, P1 facing left on %d: %d differ; %d of the names read 1 at least once",
				len(own), len(frames), turned, differ, fired)
		})
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// traceFacingLeft gives, by tick, whether each of the two players faces left at the tick's end, from a trace's E
// lines (slots 0 and 1, no helper), as oracle -cmdprobe -facing reads them.
func traceFacingLeft(t *testing.T, path string) map[int][2]bool {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[int][2]bool{}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		f := strings.Fields(l)
		if len(f) < 20 || f[0] != "E" || f[5] != "0" {
			continue
		}
		tick, _ := strconv.Atoi(f[1])
		slot, _ := strconv.Atoi(f[2])
		if slot < 2 {
			v := out[tick]
			v[slot] = strings.HasPrefix(f[19], "-")
			out[tick] = v
		}
	}
	return out
}

// expandTicks gives oracle -cmdprobe's tick list (" a b-c ..." or " never") as the probe prints it: "a b b+1 ... c".
func expandTicks(s string) string {
	var out []string
	for _, r := range strings.Fields(s) {
		if r == "never" {
			continue
		}
		a, b, _ := strings.Cut(r, "-")
		lo, _ := strconv.Atoi(a)
		hi := lo
		if b != "" {
			hi, _ = strconv.Atoi(b)
		}
		for t := lo; t <= hi; t++ {
			out = append(out, strconv.Itoa(t))
		}
	}
	return strings.Join(out, " ")
}

// scriptFrames reads a replay script (oracle/driver/replay's form) into each frame's keys for P1 and P2, as IKEMEN
// GO's input bits: U D L R, then a b c x y z s d w m.
func scriptFrames(t *testing.T, path string) [][2]int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	const order = "UDLRabcxyzsdwm"
	var frames [][2]int
	n := 0
	type hold struct{ first, last, ctrl, bits int }
	var holds []hold
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		if i := strings.Index(l, "#"); i >= 0 {
			l = l[:i]
		}
		fs := strings.Fields(l)
		if len(fs) == 0 {
			continue
		}
		switch fs[0] {
		case "seed", "pmtime":
			continue
		case "frames":
			n, _ = strconv.Atoi(fs[1])
			continue
		}
		a, b, isRange := strings.Cut(fs[0], "-")
		h := hold{}
		h.first, _ = strconv.Atoi(a)
		h.last = h.first
		if isRange {
			h.last, _ = strconv.Atoi(b)
		}
		h.ctrl, _ = strconv.Atoi(fs[1][1:])
		for _, r := range fs[2] {
			k := strings.IndexRune(order, r)
			if k < 0 {
				t.Fatalf("%s: unknown key %q", path, r)
			}
			h.bits |= 1 << k
		}
		holds = append(holds, h)
	}
	frames = make([][2]int, n)
	for _, h := range holds {
		for f := h.first; f <= h.last && f < n; f++ {
			if h.ctrl <= 2 {
				frames[f][h.ctrl-1] |= h.bits
			}
		}
	}
	return frames
}
