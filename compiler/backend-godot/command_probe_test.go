//go:build go1.22

package godot

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"vibugen/compiler/cns"
)

// Probe 30 (oracle/probes/p30-commands.md) on the runtime: the fixture vgcmd's 26 commands, each a case of the
// command matcher, which its state -1 reads into var(1) to var(25) every tick. The probe's replay is written by
// oracle/driver/replay from p30.input, as the engine read it, and its bytes are decoded into each tick's keys. Each
// form runs the stored trace's players from tick 139, the tick before they enter their state, to 1199, holding those
// keys, with their commands rebuilt from the round's reset (TraceLib._replay_commands), and every V and E line of both
// players is compared, the animation and the element included. Until Milestone 1b step 2 the seed was tick 140: the
// trace does not hold the animation clock, which the entry's change of animation on tick 140 sets. The stored slice
// moved its W lines (positions and variables, the seed's) from tick 140 to 139 with it; every other line is the same. The order the command data gives each command's steps is compared with the compiled one's.

var p30Trace = filepath.Join("..", "..", "oracle", "probes", "traces", "p30-tev.trace")

const p30Seed, p30Last = 139, 1199

func TestCommandProbe(t *testing.T) {
	needGodot(t)
	ch, bc, decoded, err := compileChildDecoded(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgcmd", "vgcmd.def"))
	if err != nil {
		t.Fatal(err)
	}
	// the data's order, from IKEMEN GO's own code on the IR's steps, against the compiled commands' own
	var dec struct {
		Commands []struct {
			Name      json.RawMessage `json:"name"`
			LoopOrder []int           `json:"loop_order"`
		} `json:"commands"`
	}
	if err := json.Unmarshal(decoded, &dec); err != nil {
		t.Fatal(err)
	}
	if len(dec.Commands) != len(ch.Commands) {
		t.Fatalf("%d commands decoded, %d in the IR", len(dec.Commands), len(ch.Commands))
	}
	notBackwards := 0
	for i, c := range ch.Commands {
		order, err := cns.LoopOrder(c)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(order) != fmt.Sprint(dec.Commands[i].LoopOrder) {
			t.Errorf("command %s: the data's order %v, the compiled one's %v", c.Name, order, dec.Commands[i].LoopOrder)
		}
		for k, i := range order {
			if i != len(order)-1-k {
				notBackwards++
				break
			}
		}
	}
	t.Logf("%d commands: each one's order equals the compiled one's; %d are not simply backwards", len(ch.Commands),
		notBackwards)
	inputs := replayKeys(t, "p30.input")
	oracle := readOracle(t, p30Trace)
	// the same commands under names that are no UTF-8 and differ only in such a byte, as Japanese characters' are
	strange, strangeBC, err := compileChild(t, strangeNames(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []string{"plain", "fallback", "interpreter", "plain, strange names", "fallback, strange names", "interpreter, strange names"} {
		t.Run(run, func(t *testing.T) {
			form, _, renamed := strings.Cut(run, ",")
			ch, bc := ch, bc
			if renamed {
				ch, bc = strange, strangeBC
			}
			out, err := Emit(ch, "vgcmd", Options{Fallback: form == "fallback"})
			if err != nil {
				t.Fatalf("Emit: %v\n%s", err, strings.Join(out.Refusals, "\n"))
			}
			files := out.Files
			opts := []string{"inputs=" + inputs}
			if form == "interpreter" {
				files = map[string][]byte{"chars/vgcmd/constants.gd": out.Files["chars/vgcmd/constants.gd"],
					"chars/vgcmd/data/commands.tres": out.Files["chars/vgcmd/data/commands.tres"], "chars/vgcmd/bytecode.json": bc}
				opts = append(opts, "vm", "coverage")
			}
			got, log, scriptError := runTrace(t, project(t, files), p30Trace, "vgcmd", p30Seed, p30Last, opts...)
			c := compareTrace(oracle, got, nil, p30Seed, p30Last)
			if c.stop != "" {
				t.Errorf("the run stopped: %s", c.stop)
			}
			if scriptError {
				t.Errorf("Godot reported errors:\n%s", log)
			}
			t.Logf("%s form: %s", form, c)
			for i, d := range c.diffs {
				if i == 15 {
					t.Errorf("... and %d more", len(c.diffs)-15)
					break
				}
				t.Error(d)
			}
		})
	}
}

// strangeNames copies vgcmd with each command's name one byte beyond ASCII between two others.
func strangeNames(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgcmd"))); err != nil {
		t.Fatal(err)
	}
	cmd := filepath.Join(dir, "vgcmd.cmd")
	b, err := os.ReadFile(cmd)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]int{}
	b = regexp.MustCompile(`"[^"]*"`).ReplaceAllFunc(b, func(name []byte) []byte {
		if _, ok := names[string(name)]; !ok {
			names[string(name)] = len(names)
		}
		return []byte{'"', 0x8e, byte(0x80 + names[string(name)]), 0xb5, '"'}
	})
	if len(names) < 20 {
		t.Fatalf("%d commands renamed", len(names))
	}
	if err := os.WriteFile(cmd, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "vgcmd.def")
}

// replayKeys writes a probe's replay with oracle/driver/replay, as oracle/run.sh does, decodes its frames into each
// tick's keys, and writes them as TraceLib.read_inputs reads them: "<tick> <controller 1> .. <controller 8>".
func replayKeys(t *testing.T, input string) string {
	t.Helper()
	dir := t.TempDir()
	tool := filepath.Join(dir, "vgreplay")
	if runtime.GOOS == "windows" {
		tool += ".exe"
	}
	build := exec.Command("go", "build", "-o", tool, ".")
	build.Dir = filepath.Join("..", "..", "oracle", "driver", "replay")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if log, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the replay writer: %v\n%s", err, log)
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "oracle", "probes", input))
	if err != nil {
		t.Fatal(err)
	}
	replay := filepath.Join(dir, "probe.replay")
	if log, err := exec.Command(tool, "-out", replay, script).CombinedOutput(); err != nil {
		t.Fatalf("writing the replay: %v\n%s", err, log)
	}
	return replayText(t, replay)
}

// replayText writes a replay's frames as TraceLib.read_inputs reads them.
func replayText(t *testing.T, replay string) string {
	t.Helper()
	b, err := os.ReadFile(replay)
	if err != nil {
		t.Fatal(err)
	}
	frames, err := replayFrames(b)
	if err != nil {
		t.Fatal(err)
	}
	var w strings.Builder
	for f, keys := range frames {
		fmt.Fprint(&w, f)
		for _, k := range keys {
			fmt.Fprint(&w, " ", k)
		}
		w.WriteString("\n")
	}
	path := filepath.Join(t.TempDir(), "probe.keys")
	if err := os.WriteFile(path, []byte(w.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// keysByFrame renumbers replayKeys' lines, one a record, by the tick that reads them: the record of the tick's first
// frame, counted from the trace's first tick. They are the same number until a KO's slow motion gives a tick several
// frames, whose other records no tick reads.
func keysByFrame(t *testing.T, path string, oracle map[int]*oracleTick) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	records := map[int]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		n, keys, _ := strings.Cut(l, " ")
		record, err := strconv.Atoi(n)
		if err != nil {
			t.Fatal(err)
		}
		records[record] = keys
	}
	var ticks []int
	for tick := range oracle {
		ticks = append(ticks, tick)
	}
	sort.Ints(ticks)
	shift := oracle[ticks[0]].n - ticks[0]
	var w strings.Builder
	for _, tick := range ticks {
		if keys, ok := records[oracle[tick].n-shift]; ok {
			fmt.Fprintf(&w, "%d %s\n", tick, keys)
		}
	}
	out := path + "-ticks"
	if err := os.WriteFile(out, []byte(w.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return out
}

// replayFrames decodes an IKEMEN GO v1.0.0 replay (netplay.go; oracle/driver/replay): "IKRPLCFG", a uint16 format
// version, a uint32 length and a JSON header; "IKRPLSYN", the int32 seed and the int32 prematch time; then for each
// frame, eight controllers' uint16 input bits and six bytes of analog axes, little-endian.
func replayFrames(b []byte) ([][8]uint16, error) {
	r := bytes.NewReader(b)
	magic := make([]byte, 8)
	if _, err := r.Read(magic); err != nil || string(magic) != "IKRPLCFG" {
		return nil, fmt.Errorf("not a replay: %q", magic)
	}
	var version uint16
	var n uint32
	if err := binary.Read(r, binary.LittleEndian, &version); err != nil {
		return nil, err
	}
	if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
		return nil, err
	}
	if _, err := r.Seek(int64(n), 1); err != nil {
		return nil, err
	}
	if _, err := r.Read(magic); err != nil || string(magic) != "IKRPLSYN" {
		return nil, fmt.Errorf("no sync block: %q", magic)
	}
	var seed, pm int32
	if err := binary.Read(r, binary.LittleEndian, &seed); err != nil {
		return nil, err
	}
	if err := binary.Read(r, binary.LittleEndian, &pm); err != nil {
		return nil, err
	}
	var frames [][8]uint16
	for r.Len() > 0 {
		var f [8]uint16
		for c := range f {
			var rec struct {
				Bits uint16
				Axes [6]int8
			}
			if err := binary.Read(r, binary.LittleEndian, &rec); err != nil {
				return nil, fmt.Errorf("frame %d: %w", len(frames), err)
			}
			f[c] = rec.Bits
		}
		frames = append(frames, f)
	}
	return frames, nil
}

var p15Trace = filepath.Join("..", "..", "oracle", "probes", "traces", "p15-tev.trace")

// Probe 15 (oracle/probes/p15-blank-command.md) on the runtime: ord's recovery on a+b, and the configuration's blank
// recovery and menu, which never match. ord's states do not run in the runtime yet (the backend refuses some of its
// triggers, and it acts from its intro), so only its commands run (harness/cmd_trace.gd): the runtime's commandUpdate
// on the probe's replay, the players' facing, state and control taken from the trace. ord's state -3 stores
// var(55) = command = "recovery" and var(57) = command = "menu" every tick, and var(56) counts the ticks recovery was
// true: each is compared on every tick of both players.
func TestBlankCommandProbe(t *testing.T) {
	needGodot(t)
	ch, _, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "ord", "ord.def"))
	if err != nil {
		t.Fatal(err)
	}
	out, _ := Emit(ch, "ord", Options{}) // refuses states it cannot write yet; the data and constants are written
	files := map[string][]byte{}
	for _, p := range []string{"chars/ord/data/commands.tres", "chars/ord/constants.gd"} {
		if out.Files[p] == nil {
			t.Fatalf("Emit wrote no %s", p)
		}
		files[p] = out.Files[p]
	}
	keys := replayKeys(t, "p15.input")
	trace, err := filepath.Abs(p15Trace)
	if err != nil {
		t.Fatal(err)
	}
	dir := project(t, files)
	res := filepath.Join(dir, "commands.trace")
	log, code := runGodot(t, dir, "harness/cmd_trace.gd", time.Minute, trace, "ord", keys, res, "recovery", "menu")
	if code != 0 {
		t.Fatalf("Godot: exit %d\n%s", code, log)
	}
	b, err := os.ReadFile(res)
	if err != nil {
		t.Fatal(err)
	}
	got := map[[2]int]map[string]string{} // (tick, id) -> name -> 0 or 1
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		f := strings.Fields(l)
		if len(f) == 0 {
			continue
		}
		if f[0] != "C" {
			t.Fatalf("the run: %s", l)
		}
		m := kvs(f[1:])
		n, _ := strconv.Atoi(m["t"])
		id, _ := strconv.Atoi(m["id"])
		got[[2]int{n, id}] = m
	}
	oracle := readOracle(t, p15Trace)
	var ticks []int
	for n := range oracle {
		ticks = append(ticks, n)
	}
	sort.Ints(ticks)
	compared, diffs, recovery := 0, 0, 0
	count := map[int]int{}
	for _, n := range ticks {
		for slot, e := range oracle[n].e {
			if e[5] != "0" { // a helper: its commands are its player's
				continue
			}
			id, _ := strconv.Atoi(e[3])
			g := got[[2]int{n, id}]
			if g == nil {
				t.Errorf("tick %d: no line for player %d", n, id)
				diffs++
				continue
			}
			if g["recovery"] == "1" {
				count[id]++
				recovery++
			}
			v := oracle[n].v[slot]
			for _, c := range [][2]string{{"55", g["recovery"]}, {"57", g["menu"]}, {"56", strconv.Itoa(count[id])}} {
				compared++
				if v[c[0]] != c[1] {
					diffs++
					if diffs <= 15 {
						t.Errorf("tick %d player %d var(%s): oracle %s, runtime %s", n, id, c[0], v[c[0]], c[1])
					}
				}
			}
		}
	}
	t.Logf("ticks %d to %d, both players: %d values compared (var(55), var(56), var(57)), %d differ; recovery true on "+
		"%d player ticks", ticks[0], ticks[len(ticks)-1], compared, diffs, recovery)
	if recovery == 0 {
		t.Error("recovery is never true: the comparison cannot see a command that matches")
	}
}
