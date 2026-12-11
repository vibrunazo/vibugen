package godot

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"vibugen/compiler/cns"
)

// Probe 30 (oracle/probes/p30-commands.md) on the runtime: the fixture vgcmd's 26 commands, each a case of the
// command matcher, which its state -1 reads into var(1) to var(25) every tick. The probe's replay is written by
// oracle/driver/replay from p30.input, as the engine read it, and its bytes are decoded into each tick's keys. Each
// form runs the stored trace's players from tick 140, the round's first in their state, to 1199, holding those keys,
// with their commands rebuilt from the round's reset (TraceLib._replay_commands), and every V and E line of both
// players is compared. The order the command data gives each command's steps is compared with the compiled one's.

var p30Trace = filepath.Join("..", "..", "oracle", "probes", "traces", "p30-tev.trace")

const p30Seed, p30Last = 140, 1199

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
	inputs := p30Inputs(t)
	oracle := readOracle(t, p30Trace)
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
			out, err := Emit(ch, "vgcmd", Options{Fallback: form == "fallback"})
			if err != nil {
				t.Fatalf("Emit: %v\n%s", err, strings.Join(out.Refusals, "\n"))
			}
			files := out.Files
			opts := []string{"inputs=" + inputs}
			if form == "interpreter" {
				files = map[string][]byte{"chars/vgcmd/constants.gd": out.Files["chars/vgcmd/constants.gd"],
					"chars/vgcmd/commands.gd": out.Files["chars/vgcmd/commands.gd"], "chars/vgcmd/bytecode.json": bc}
				opts = append(opts, "vm")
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

// p30Inputs writes the probe's replay with oracle/driver/replay, as oracle/run.sh does, decodes its frames into each
// tick's keys, and writes them as TraceLib.read_inputs reads them: "<tick> <controller 1> .. <controller 8>".
func p30Inputs(t *testing.T) string {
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
	script, err := filepath.Abs(filepath.Join("..", "..", "oracle", "probes", "p30.input"))
	if err != nil {
		t.Fatal(err)
	}
	replay := filepath.Join(dir, "p30.replay")
	if log, err := exec.Command(tool, "-out", replay, script).CombinedOutput(); err != nil {
		t.Fatalf("writing the replay: %v\n%s", err, log)
	}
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
	path := filepath.Join(dir, "p30.keys")
	if err := os.WriteFile(path, []byte(w.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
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
