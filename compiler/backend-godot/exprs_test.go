//go:build go1.22

package godot

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

// The four-way expression check of Milestone 1a step 4 (the lifter's second check, plan 4.1): every expression of the
// committed fixtures and of Bola whose opcodes the interpreter ports, run on each of twenty scenarios of its
// character by IKEMEN GO's own BytecodeExp.run on the bytes its compiler emitted (oracle/exprs, a second program over
// the headless cut), by the runtime's interpreter on the same bytes, and by the plain and fallback forms the backend
// writes from the IR. Each run compares the value's tag and bits and every variable the run stored.

// exprDefs are the characters the check compiles: the committed fixtures and Bola.
func exprDefs(t *testing.T) []string {
	t.Helper()
	defs, err := filepath.Glob(filepath.Join("..", "..", "tests", "synthetic-fixtures", "*", "*.def"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(defs)
	return append(defs, filepath.Join("..", "..", "chars", "bola-v1.1", "bola.def"),
		filepath.Join("testdata", "vgslots", "vgslots.def"), filepath.Join("testdata", "vgslots", "vgslots640.def"))
}

// exprsChild compiles one character in a process of its own (IKEMEN GO's compiler keeps global state) and writes its
// IR and compiled bytes into out, as ir.json and bytecode.json. TestMain calls it when VG_EXPRS_CHILD names a .def.
func exprsChild(def, out string) int {
	ch, bc, decoded, err := compile(def)
	if err == nil {
		var b []byte
		if b, err = json.Marshal(ch); err == nil {
			if err = os.WriteFile(filepath.Join(out, "ir.json"), b, 0o644); err == nil {
				if err = os.WriteFile(filepath.Join(out, "bytecode.json"), bc, 0o644); err == nil {
					err = os.WriteFile(filepath.Join(out, "decoded.json"), decoded, 0o644)
				}
			}
		}
	}
	if err == nil {
		var anims []byte
		if anims, err = bakeAnimations(def); err == nil && anims != nil {
			err = os.WriteFile(filepath.Join(out, "animations.tres"), anims, 0o644)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// compileChild compiles def in a child process and gives its IR and its compiled bytes, as JSON (cns.Result.Bytecode).
func compileChild(t *testing.T, def string) (*ir.Character, []byte, error) {
	t.Helper()
	ch, bc, _, err := compileChildDecoded(t, def)
	return ch, bc, err
}

// compileChildDecoded is compileChild that also gives the decoded character (cns.Result.JSON).
func compileChildDecoded(t *testing.T, def string) (*ir.Character, []byte, []byte, error) {
	t.Helper()
	out := t.TempDir()
	if log, err := childCmd("^$", "VG_EXPRS_CHILD="+def, "VG_EXPRS_OUT="+out).CombinedOutput(); err != nil {
		return nil, nil, nil, fmt.Errorf("%v: %s", err, strings.TrimSpace(string(log)))
	}
	var ch ir.Character
	b, err := os.ReadFile(filepath.Join(out, "ir.json"))
	if err != nil {
		return nil, nil, nil, err
	}
	if err := json.Unmarshal(b, &ch); err != nil {
		return nil, nil, nil, err
	}
	bc, err := os.ReadFile(filepath.Join(out, "bytecode.json"))
	if err != nil {
		return nil, nil, nil, err
	}
	decoded, err := os.ReadFile(filepath.Join(out, "decoded.json"))
	if anims, e := os.ReadFile(filepath.Join(out, "animations.tres")); e == nil {
		bakedAnimationsMu.Lock()
		bakedAnimations[charName(def)] = anims
		bakedAnimationsMu.Unlock()
	}
	return &ch, bc, decoded, err
}

// The compiled bytes as cns.Result.Bytecode writes them (compiler/cns/vg_bytecode.go).
type bcBlock struct {
	Trigger    string   `json:"trigger"`
	TriggerOps []string `json:"trigger_ops"`
}

type bcCtrl struct {
	bcBlock
	Type     string     `json:"type"`
	Params   string     `json:"params"`
	ParamOps [][]string `json:"param_ops"`
}

type bcState struct {
	No          int32      `json:"no"`
	Statedef    string     `json:"statedef"`
	StatedefOps [][]string `json:"statedef_ops"`
	Block       bcBlock    `json:"block"`
	Controllers []bcCtrl   `json:"controllers"`
	Origin      string     `json:"origin"`
}

type bcChar struct {
	MugenVersion  [2]uint16 `json:"mugenversion"`
	IkemenVersion [3]uint16 `json:"ikemenversion"`
	Pool          []string  `json:"pool"` // the string pool, which P2Name's and Command's texts index
	States        []bcState `json:"states"`
}

// expr is one expression of a character: its bytes as IKEMEN GO compiled them, the IR node they lift to, and the
// opcode and shape names the lifter read in them.
type expr struct {
	key   string
	bytes []byte
	node  *ir.Node
	ops   []string
}

// unpack reads a packed parameter list as StateControllerBase.run walks it: id, count, each value's length and bytes.
func unpack(b []byte) (ids []byte, values [][][]byte, err error) {
	for i := 0; i < len(b); {
		if i+2 > len(b) {
			return nil, nil, fmt.Errorf("a parameter list cut short at %d", i)
		}
		id, n := b[i], int(b[i+1])
		i += 2
		var vs [][]byte
		for m := 0; m < n; m++ {
			if i+4 > len(b) {
				return nil, nil, fmt.Errorf("a value cut short at %d", i)
			}
			l := int(int32(binary.LittleEndian.Uint32(b[i:])))
			i += 4
			if l < 0 || i+l > len(b) {
				return nil, nil, fmt.Errorf("a value of length %d at %d", l, i)
			}
			vs = append(vs, b[i:i+l])
			i += l
		}
		ids, values = append(ids, id), append(values, vs)
	}
	return ids, values, nil
}

// joinExprs pairs each expression's bytes with its IR node, by position: the state's trigger, its Statedef's
// values, and each controller's trigger and values. The IR keeps the parameters in the order they are packed (its
// round trip compares the bytes); a parameter's id is also checked against its name where the controller's id table
// holds the name (a Projectile's afterimage.time, a CNS key, is not in it).
func joinExprs(ch *ir.Character, bc *bcChar) ([]expr, error) {
	var irStates []*ir.State
	for i := range ch.States {
		if ch.States[i].Origin == "character" {
			irStates = append(irStates, &ch.States[i])
		}
	}
	var bcStates []*bcState
	for i := range bc.States {
		if bc.States[i].Origin == "character" {
			bcStates = append(bcStates, &bc.States[i])
		}
	}
	if len(irStates) != len(bcStates) {
		return nil, fmt.Errorf("%d states in the IR, %d in the bytes", len(irStates), len(bcStates))
	}
	var out []expr
	trigger := func(key, b64 string, ops []string, n *ir.Node) error {
		if (b64 == "") != (n == nil) {
			return fmt.Errorf("%s: a trigger in one form only", key)
		}
		if n == nil {
			return nil
		}
		b, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return err
		}
		out = append(out, expr{key, b, n, ops})
		return nil
	}
	params := func(key, goType, b64 string, ops [][]string, ps []ir.Param) error {
		b, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return err
		}
		ids, values, err := unpack(b)
		if err != nil {
			return fmt.Errorf("%s: %v", key, err)
		}
		if len(ids) != len(ps) {
			return fmt.Errorf("%s: %d parameters in the bytes, %d in the IR", key, len(ids), len(ps))
		}
		names := cns.ParamIDs(goType)
		k := 0
		for i, p := range ps {
			if id, ok := names[p.Name]; ok && id != ids[i] {
				return fmt.Errorf("%s: parameter %d is %q in the IR and id %d in the bytes", key, i, p.Name, ids[i])
			}
			if len(values[i]) != len(p.Values) {
				return fmt.Errorf("%s %s: %d values in the bytes, %d in the IR", key, p.Name, len(values[i]), len(p.Values))
			}
			for m, v := range p.Values {
				if k >= len(ops) {
					return fmt.Errorf("%s: fewer op lists than values", key)
				}
				if v.Expr != nil {
					out = append(out, expr{fmt.Sprintf("%s %s.%d", key, p.Name, m), values[i][m], v.Expr, ops[k]})
				}
				k++
			}
		}
		if k != len(ops) {
			return fmt.Errorf("%s: %d op lists for %d values", key, len(ops), k)
		}
		return nil
	}
	for i, st := range irStates {
		bs := bcStates[i]
		if st.No != bs.No || len(st.Controllers) != len(bs.Controllers) {
			return nil, fmt.Errorf("state %d: does not match the bytes' state %d", st.No, bs.No)
		}
		key := fmt.Sprintf("state %d", st.No)
		if err := trigger(key+" trigger", bs.Block.Trigger, bs.Block.TriggerOps, st.Block.Trigger); err != nil {
			return nil, err
		}
		if err := params(key+" statedef", "stateDef", bs.Statedef, bs.StatedefOps, st.Def); err != nil {
			return nil, err
		}
		for j := range st.Controllers {
			c, bctl := &st.Controllers[j], &bs.Controllers[j]
			ck := fmt.Sprintf("%s %s:%d", key, filepath.Base(c.File), c.Line)
			if err := trigger(ck+" trigger", bctl.Trigger, bctl.TriggerOps, c.Trigger); err != nil {
				return nil, err
			}
			if bctl.Type == "null" {
				continue
			}
			if err := params(ck, bctl.Type, bctl.Params, bctl.ParamOps, c.Params); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// portedOps are the lifter's names the interpreter runs: every opcode exp.gd dispatches on, and the shapes the lifter
// builds out of jumps it ports (jsf8, its hole and nordrun are not ported).
func portedOps(t *testing.T) map[string]bool {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(runtimeSrc, "vm", "exp.gd"))
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]bool{"and_then": true, "or_else": true, "cond": true}
	for _, s := range regexp.MustCompile(`Op\.OC_(\w+)[,:]`).FindAllStringSubmatch(string(b), -1) {
		m[s[1]] = true
	}
	return m
}

var literalOps = map[string]bool{"int8": true, "int": true, "int64": true, "float": true}

// varsRead gives the constant indices an expression reads, by map.
func varsRead(n *ir.Node, out map[string]map[int32]bool) {
	if n == nil {
		return
	}
	m := map[string]string{"Var": "vars", "FVar": "fvars", "SysVar": "sysvars", "SysFVar": "sysfvars"}[n.Kind]
	if m != "" && len(n.Kids) == 1 {
		ix := n.Kids[0]
		if ix.Kind == "CallerArgs" && len(ix.Kids) == 1 { // a read through a redirect: its index run in the caller
			ix = ix.Kids[0]
		}
		if ix.Kind == "Int" {
			out[m][int32(ix.Int)] = true
		}
	}
	for _, k := range n.Kids {
		varsRead(k, out)
	}
	varsRead(n.Body, out)
}

// The scenarios, in IKEMEN GO's terms (oracle/exprs/vg_exprs.go): teamside 0 or 1, floats as their 32 bits.
type xPlayer struct {
	Slot       int               `json:"slot"`
	TeamSide   int               `json:"teamside"`
	Life       int32             `json:"life"`
	VelX       uint32            `json:"vel_x"`
	StateNo    int32             `json:"stateno"`
	LocalCoord int32             `json:"localcoord"`
	Vars       map[int32]int32   `json:"vars"`
	FVars      map[int32]uint32  `json:"fvars"`
	SysVars    map[int32]int32   `json:"sysvars"`
	SysFVars   map[int32]uint32  `json:"sysfvars"`
	DataLife   int32             `json:"data_life"`
	DefenceMul uint32            `json:"defence_mul"`
	Time       int32             `json:"time"`
	Scaled     map[string]uint32 `json:"scaled"` // the constants the backend ports (velocityConsts, movementConsts, plainConsts)
	// step 3's second part: position, y velocity, control, the previous state, power, facing, state and move type,
	// [Size]'s ground.back, ground.front, height, air.back, air.front (bits) and xscale (bits)
	PosX      uint32    `json:"pos_x"`
	PosY      uint32    `json:"pos_y"`
	VelY      uint32    `json:"vel_y"`
	Ctrl      bool      `json:"ctrl"`
	PrevNo    int32     `json:"prevstateno"`
	Power     int32     `json:"power"`
	Facing    int32     `json:"facing"`
	StateType string    `json:"statetype"`
	MoveType  string    `json:"movetype"`
	Size      [5]uint32 `json:"size"`
	DoScale   int32     `json:"doscale"` // size.proj.doscale
	LifeMax   int32     `json:"lifemax"`
	XScale    uint32    `json:"xscale"`
	// step 5: the contact fields MoveContact, MoveGuarded and MoveHit read
	MCType      int32  `json:"mctype"`
	MCTime      int32  `json:"mctime"`
	HitDefAttr  int32  `json:"hitdefattr"`  // step 1d.3: the HitDef's attribute, which HitDefAttr reads
	Name        string `json:"name"`        // the .def's name, which P2Name compares
	NameLow     string `json:"namelow"`     // lowercased by Go's strings.ToLower, as IKEMEN GO's loader does
	InGuardDist bool   `json:"inguarddist"` // the guard's (step 1c.4)
	// step 6's stop C: Width's edge (edgeWidth, bits) and default.legacygamedistancespec, which the edge triggers and
	// GameWidth read
	EdgeWidth [2]uint32 `json:"edge_width"`
	Legacy    bool      `json:"legacy"`
	// step 1c.5: the slot of the character whose state it is in; whether it runs a negative state (Char.minus); and
	// its versions, where it is another character than the expressions'
	Owner         int        `json:"owner"`
	Minus         int8       `json:"minus"`
	MugenVersion  *[2]uint16 `json:"mugenversion"`
	IkemenVersion *[3]uint16 `json:"ikemenversion"`
	// probe 88's: data.power and data.liedown.time, and how well the engine plays it, as 32 bits
	DataPower int32  `json:"data_power"`
	LieDown   int32  `json:"liedown_time"`
	AILevel   uint32 `json:"ai_level"`
}

type xScenario struct {
	RoundState int32     `json:"roundstate"`
	RandSeed   int32     `json:"randseed"` // the generator's state before the run, which Random and VarRandom draw from
	TMode      [2]int32  `json:"tmode"`    // the team mode by side, which NumPartner reads
	NumSimul   [2]int32  `json:"numsimul"` // the players of a simul or tag side
	GameTime   int32     `json:"gametime"` // sys.matchTime, the prematch time 0
	Runner     int       `json:"runner"`
	CodeOf     int       `json:"codeof"` // the slot of the player whose state's code runs
	Players    []xPlayer `json:"players"`
	// step 6's stop C: the players' x limits and the camera's screen position and scale (bits), which the edge
	// triggers, ScreenPos and GameWidth read
	XMin      uint32    `json:"xmin"`
	XMax      uint32    `json:"xmax"`
	ScreenPos [2]uint32 `json:"screenpos"`
	CamScale  uint32    `json:"camscale"`
}

var (
	edgeInts   = []int32{0, 1, -1, 2, 7, 100, math.MaxInt32, math.MinInt32, 1<<24 + 1, -(1<<24 + 1)}
	edgeFloats = []float32{0, float32(math.Copysign(0, -1)), 1, -1, 0.5, -2.25, 3, 1e30, -1e30, 1e-30, 16777216,
		16777218, 0.1, float32(math.Pi)}
)

// scenarios makes n scenarios for one character, seeded by its name: the round state, which player runs (it and a
// partner at the character's localcoord width), 0, 1 or 2 enemies (in some, one at the other of 320 and 640), and edge
// or random values for each player's life, velocity, state and the variables the character's expressions read, the time
// in the state and the velocity constants. Three are not left to chance: in scenario 5 every float is 1000 (exp
// overflows), in scenario 6 every number is 0 and every float -0.0 (divisors of 0), and in scenario 7 the ints are the
// int32 limits.
func scenarios(name string, width int32, read map[string]map[int32]bool, n int) []xScenario {
	h := fnv.New64a()
	h.Write([]byte(name))
	r := rand.New(rand.NewSource(int64(h.Sum64())))
	// step 3's second part's fields come from a stream of their own, so that the fields before it keep the values
	// they had. This check leaves out no run where sin or cos meets an argument from 2^29 up (the difference
	// docs/vibugen-vs-ikemen.md records): it has none, by the seed's luck and not by design; a run with ±1e30 under sin
	// or cos would differ from IKEMEN GO with the arms agreeing
	r2 := rand.New(rand.NewSource(int64(h.Sum64()) ^ 0x3b))
	pickI2 := func() int32 {
		if r2.Intn(2) == 0 {
			return edgeInts[r2.Intn(len(edgeInts))]
		}
		return int32(r2.Intn(2001) - 1000)
	}
	pickF2 := func() uint32 {
		if r2.Intn(2) == 0 {
			return math.Float32bits(edgeFloats[r2.Intn(len(edgeFloats))])
		}
		return math.Float32bits(float32(r2.NormFloat64() * 10))
	}
	// step 4's constants (the air jump's velocities and the friction thresholds) from a third stream, for the same
	// reason
	r3 := rand.New(rand.NewSource(int64(h.Sum64()) ^ 0x4c))
	pickF3 := func() uint32 {
		if r3.Intn(2) == 0 {
			return math.Float32bits(edgeFloats[r3.Intn(len(edgeFloats))])
		}
		return math.Float32bits(float32(r3.NormFloat64() * 10))
	}
	// step 5's contact fields and team modes from a fourth stream: every contact kind against a time of -1 (what a
	// hit's tick sets), 0, a positive one or an edge
	r4 := rand.New(rand.NewSource(int64(h.Sum64()) ^ 0x5d))
	pickI4 := func() int32 {
		if r4.Intn(2) == 0 {
			return edgeInts[r4.Intn(len(edgeInts))]
		}
		return int32(r4.Intn(41) - 20)
	}
	// the generator's state and the players' names from a fifth stream: an edge state or a random one (any int32: the
	// generator's arithmetic is checked for negative states too), and the names Bola's P2Name rows ask about
	r5 := rand.New(rand.NewSource(int64(h.Sum64()) ^ 0x6e))
	r6 := rand.New(rand.NewSource(int64(h.Sum64()) ^ 0x7f)) // stop C's fields, drawn apart so the others stay as they were
	// the falls' constants (1c.2) from a seventh stream: drawn with the older ones' streams they shifted every run
	// after them, and a run then put an edge value under cos (docs/vibugen-vs-ikemen.md)
	r7 := rand.New(rand.NewSource(int64(h.Sum64()) ^ 0x80))
	pickF7 := func() uint32 {
		if r7.Intn(2) == 0 {
			return math.Float32bits(edgeFloats[r7.Intn(len(edgeFloats))])
		}
		return math.Float32bits(float32(r7.NormFloat64() * 10))
	}
	// the guard's: movement.yaccel, size.attack.dist and InGuardDist (step 1c.4), drawn apart for the same reason
	r8 := rand.New(rand.NewSource(int64(h.Sum64()) ^ 0x91))
	pickF8 := func() uint32 {
		if r8.Intn(2) == 0 {
			return math.Float32bits(edgeFloats[r8.Intn(len(edgeFloats))])
		}
		return math.Float32bits(float32(r8.NormFloat64() * 100))
	}
	r9 := rand.New(rand.NewSource(int64(h.Sum64()) ^ 0xa2))  // [Size]'s yscale (step 1c.5), apart for the same reason
	r10 := rand.New(rand.NewSource(int64(h.Sum64()) ^ 0xd3)) // the HitDef's attribute (step 1d.3), apart for the same reason
	r11 := rand.New(rand.NewSource(int64(h.Sum64()) ^ 0xe4)) // the sizes a helper may have of its own, and LifeMax, apart for the same reason
	r12 := rand.New(rand.NewSource(int64(h.Sum64()) ^ 0xf5)) // probe 88's, apart for the same reason
	late := []string{"velocity.run.fwd.y", "velocity.runjump.back.x", "movement.airjump.height"}
	fallConst := func(name string) bool {
		return strings.Contains(name, ".gethit.") || strings.HasPrefix(name, "movement.down.")
	}
	pickI := func() int32 {
		if r.Intn(2) == 0 {
			return edgeInts[r.Intn(len(edgeInts))]
		}
		return int32(r.Intn(2001) - 1000)
	}
	pickF := func() uint32 {
		if r.Intn(2) == 0 {
			return math.Float32bits(edgeFloats[r.Intn(len(edgeFloats))])
		}
		return math.Float32bits(float32(r.NormFloat64() * 10))
	}
	idx := func(m string) []int32 {
		var ks []int32
		for k := range read[m] {
			ks = append(ks, k)
		}
		sort.Slice(ks, func(i, j int) bool { return ks[i] < ks[j] })
		return ks
	}
	var out []xScenario
	for i := 0; i < n; i++ {
		pickI, pickF := pickI, pickF
		switch i {
		case 5:
			pickF = func() uint32 { return math.Float32bits(1000) }
		case 6:
			pickI = func() int32 { return 0 }
			pickF = func() uint32 { return math.Float32bits(float32(math.Copysign(0, -1))) }
		case 7:
			pickI = func() int32 { return []int32{math.MaxInt32, math.MinInt32}[r.Intn(2)] }
		}
		s := xScenario{RoundState: int32(i % 5), Runner: (i / 3) % 2, CodeOf: (i / 3) % 2, GameTime: pickI2()}
		s.RandSeed = []int32{1, 12345, math.MaxInt32, math.MaxInt32 - 1, 127773, -1, math.MinInt32, 0,
			int32(r5.Uint32())}[r5.Intn(9)]
		for side := range s.TMode {
			s.TMode[side], s.NumSimul[side] = int32(r4.Intn(4)), []int32{1, 2, 3, 4, 0, math.MinInt32}[r4.Intn(6)]
		}
		enemies := i % 3
		// team 0 is slots 0 and 2, team 1 slots 1 and 3; the runner's enemies are the other team's
		slots := []int{s.Runner}
		other := []int{1 - s.Runner, 3 - s.Runner}
		slots = append(slots, other[:enemies]...)
		if r.Intn(4) == 0 {
			slots = append(slots, s.Runner+2) // a partner, never an enemy
		}
		sort.Ints(slots)
		for _, slot := range slots {
			p := xPlayer{Slot: slot, Owner: slot, TeamSide: slot % 2, Life: pickI(), VelX: pickF(), StateNo: pickI(), LocalCoord: width,
				Vars: map[int32]int32{}, FVars: map[int32]uint32{}, SysVars: map[int32]int32{}, SysFVars: map[int32]uint32{},
				DataLife: pickI(), DefenceMul: math.Float32bits([]float32{1, 2, 0.5, 1.5}[r.Intn(4)]), Time: pickI(),
				Scaled: map[string]uint32{}}
			for _, name := range velocityConsts {
				if fallConst(name) || slices.Contains(late, name) {
					continue
				}
				if strings.HasPrefix(name, "velocity.airjump.") {
					p.Scaled[name] = pickF3()
				} else {
					p.Scaled[name] = pickF()
				}
			}
			for _, name := range movementConsts {
				if !fallConst(name) && name != "movement.yaccel" && !slices.Contains(late, name) {
					p.Scaled[name] = pickF3()
				}
			}
			// plainConsts are read unscaled, carried in the same map
			for _, name := range append(append(append([]string{}, velocityConsts...), movementConsts...), plainConsts...) {
				if fallConst(name) {
					p.Scaled[name] = pickF7()
				}
			}
			p.Scaled["movement.yaccel"], p.Scaled["size.attack.dist"] = pickF8(), pickF8()
			for _, name := range []string{"size.head.pos.x", "size.head.pos.y", "size.mid.pos.x", "size.mid.pos.y", "size.shadowoffset"} {
				p.Scaled[name] = math.Float32bits([]float32{-90, -5, 0, 7.5, 33, 0.1}[r11.Intn(6)])
			}
			p.DoScale, p.LifeMax = int32(r11.Intn(3)), int32(r11.Intn(2000))
			p.InGuardDist = r8.Intn(2) == 0
			p.Scaled["size.yscale"] = math.Float32bits([]float32{1, 0.5, 2, 0.8}[r9.Intn(4)])
			p.PosX, p.PosY, p.VelY, p.Ctrl, p.PrevNo, p.Power = pickF2(), pickF2(), pickF2(), r2.Intn(2) == 0, pickI2(),
				pickI2()
			p.Facing = []int32{1, -1}[r2.Intn(2)]
			p.StateType, p.MoveType = []string{"S", "C", "A"}[r2.Intn(3)], []string{"I", "A", "H"}[r2.Intn(3)]
			for m := range p.Size {
				p.Size[m] = math.Float32bits([]float32{15, 16, 12, 60, 0, 7.5}[r2.Intn(6)])
			}
			p.XScale = math.Float32bits([]float32{1, 0.5, 2}[r2.Intn(3)])
			p.MCType, p.MCTime = int32(r4.Intn(3)), pickI4()
			// none, one or two state types, with one attack, two or none; and spent, which keeps them under the sign
			p.HitDefAttr = []int32{0, 1, 1, 2, 4, 3, 7}[r10.Intn(7)] | []int32{0, 64, 64, 512, 4096, 128, 64 | 4096}[r10.Intn(7)]
			if r10.Intn(3) == 0 {
				p.HitDefAttr |= math.MinInt32
			}
			p.Name = []string{"Bola", "pokebola", "vgcmd", "", "ÉCLAIR", "İl"}[r5.Intn(6)]
			for _, name := range late {
				p.Scaled[name] = math.Float32bits(append(edgeFloats, -5.5, 35)[r12.Intn(len(edgeFloats)+2)])
			}
			p.DataPower, p.LieDown = []int32{0, 1000, 3000, math.MaxInt32, -5}[r12.Intn(5)], edgeInts[r12.Intn(len(edgeInts))]
			p.AILevel = math.Float32bits([]float32{0, 0, 1, 2.9, 5.7, 8}[r12.Intn(6)])
			if strings.Contains(name, "vgteam") { // whose triggers ask for its four names
				p.Name = "vgTeam" + "abcd"[r12.Intn(4):][:1]
			}
			p.NameLow = strings.ToLower(p.Name)
			p.EdgeWidth = [2]uint32{math.Float32bits([]float32{0, 0, 30, 12.5, -5}[r6.Intn(5)]),
				math.Float32bits([]float32{0, 0, 10, 3, -2.5}[r6.Intn(5)])}
			p.Legacy = r6.Intn(2) == 0
			if slot%2 != s.Runner%2 && i%4 == 3 { // an enemy at another scale than the runner's
				p.LocalCoord = 640
				if width == 640 {
					p.LocalCoord = 320
				}
			}
			// a fixed scenario sets every variable; the others leave a fifth unset
			set := func() bool { return i >= 5 && i <= 7 || r.Intn(5) != 0 }
			for _, k := range idx("vars") {
				if set() {
					p.Vars[k] = pickI()
				}
			}
			for _, k := range idx("sysvars") {
				if set() {
					p.SysVars[k] = pickI()
				}
			}
			for _, k := range idx("fvars") {
				if set() {
					p.FVars[k] = pickF()
				}
			}
			for _, k := range idx("sysfvars") {
				if set() {
					p.SysFVars[k] = pickF()
				}
			}
			s.Players = append(s.Players, p)
		}
		cam := float32(r6.Intn(400) - 200)
		scale := []float32{1, 1, 0.99999988, 1.25}[r6.Intn(4)]
		s.XMin, s.XMax = math.Float32bits(cam-145), math.Float32bits(cam+145)
		s.ScreenPos = [2]uint32{math.Float32bits(cam - 160/scale), math.Float32bits(float32(r6.Intn(60)-30) - 200)}
		s.CamScale = math.Float32bits(scale)
		out = append(out, s)
	}
	return out
}

// thrown makes n scenarios for a character's expressions in another's state, on a stream of their own (step 1c.5). With
// numbered, the expressions are of the character's numbered states and an enemy runs them: the runner is another
// character, of another localcoord and version, thrown into a state of the expressions' character, an enemy of its own. Without,
// they are of its state -2, which it runs while an enemy, of another localcoord and version, owns the state it is in.
// The other players are half the time in a state of someone else's too.
func thrown(name string, ch xChar, width int32, read map[string]map[int32]bool, n int, numbered bool) []xScenario {
	h := fnv.New64a()
	h.Write([]byte(fmt.Sprint(name, " thrown ", numbered)))
	r := rand.New(rand.NewSource(int64(h.Sum64())))
	versions := []struct {
		mugen  [2]uint16
		ikemen [3]uint16
	}{{mugen: [2]uint16{0, 0}}, {mugen: [2]uint16{1, 0}}, {mugen: [2]uint16{1, 1}}, {mugen: [2]uint16{1, 0}, ikemen: [3]uint16{1, 0, 0}}}
	var out []xScenario
	for _, s := range scenarios(fmt.Sprint(name, " thrown ", numbered), width, read, 3*n) {
		if len(out) == n {
			break
		}
		enemy := -1
		for _, p := range s.Players {
			if p.TeamSide != s.Runner%2 {
				enemy = p.Slot
			}
		}
		if enemy < 0 {
			continue
		}
		if numbered {
			s.CodeOf = enemy
		}
		for i := range s.Players {
			p := &s.Players[i]
			p.LocalCoord = width
			if p.Slot != s.CodeOf {
				for p.LocalCoord == width {
					p.LocalCoord = []int32{320, 640, 1280, 427}[r.Intn(4)]
				}
				v := versions[r.Intn(len(versions))]
				p.MugenVersion, p.IkemenVersion = &v.mugen, &v.ikemen
			}
			if r.Intn(2) == 0 {
				p.Owner = s.Players[r.Intn(len(s.Players))].Slot
			}
			p.Minus = []int8{0, 3}[r.Intn(2)]
			if p.Slot == s.Runner {
				p.Owner, p.Minus = enemy, 0
				if !numbered {
					p.Minus = -2
				}
			}
		}
		out = append(out, s)
	}
	return out
}

type xExpr struct {
	Key   string `json:"key"`
	Char  int    `json:"char"`
	Fn    int    `json:"fn"`
	Bytes string `json:"bytes"`
}

type xChar struct {
	Name          string    `json:"name"`
	MugenVersion  [2]uint16 `json:"mugenversion"`
	IkemenVersion [3]uint16 `json:"ikemenversion"`
	Pool          []string  `json:"pool"`
}

// readRuns reads a results file: each run's line, by expression and scenario.
func readRuns(t *testing.T, path string) map[[2]int]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := map[[2]int]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var ei, si int
		l := strings.TrimRight(sc.Text(), "\r")
		if _, err := fmt.Sscanf(l, "%d %d", &ei, &si); err != nil {
			t.Fatalf("%s: %q", path, l)
		}
		out[[2]int{ei, si}] = strings.SplitN(l, " ", 3)[2]
	}
	return out
}

// sameRun compares two runs' lines: the same tag, bits and stores, except that an undefined value's bits are not
// compared (IKEMEN GO reads none of them).
func sameRun(a, b string) bool {
	if a == b {
		return true
	}
	fa, fb := strings.Fields(a), strings.Fields(b)
	if len(fa) < 2 || len(fb) < 2 || fa[0] != "4" || fb[0] != "4" {
		return false
	}
	return strings.Join(fa[2:], " ") == strings.Join(fb[2:], " ")
}

// fourWay is the check's input, made once: the expressions and scenarios as both sides read them, the generated
// functions, which form each expression took, and IKEMEN GO's runs.
type fourWay struct {
	dir, exprsPath, scsPath string
	files                   map[string][]byte
	xs                      []xExpr
	trig                    []bool // the expression applies asin or acos (docs/vibugen-vs-ikemen.md)
	scs                     [][]xScenario
	forms                   []ExprForm
	asked                   map[ExprForm]int // the same expressions written as triggers: how many took each form
	ikemen                  map[[2]int]string
}

// holds is a run's line as a trigger gives it: only whether it holds, ToB of the value, false when undefined; what the run
// stored, drew and left in the enemy lists as it was.
func holds(line string) string {
	f := strings.Fields(line)
	if len(f) < 2 {
		return line
	}
	bits, err := strconv.ParseUint(f[1], 16, 64)
	if err != nil {
		return line
	}
	v := 0.0
	if f[0] != "4" && math.Float64frombits(bits) != 0 {
		v = 1
	}
	f[0], f[1] = "3", fmt.Sprintf("%016x", math.Float64bits(v))
	return strings.Join(f, " ")
}

func prepareFourWay(t *testing.T, driver string) *fourWay {
	t.Helper()
	ported := portedOps(t)
	fw := &fourWay{dir: t.TempDir(), files: map[string][]byte{}, asked: map[ExprForm]int{}}
	var chars []xChar
	census := map[string]int{} // how many checked expressions hold each opcode or shape name
	for _, def := range exprDefs(t) {
		name := strings.TrimSuffix(filepath.Base(def), ".def")
		ch, raw, err := compileChild(t, def)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		var bc bcChar
		if err := json.Unmarshal(raw, &bc); err != nil {
			t.Fatal(err)
		}
		all, err := joinExprs(ch, &bc)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		var literal int
		missing := map[string]int{}
		var nodes, litNodes []*ir.Node
		var litXs []xExpr
		var litTrig []bool
		litSeen := map[string]bool{}
		read := map[string]map[int32]bool{"vars": {}, "fvars": {}, "sysvars": {}, "sysfvars": {}}
		ci := len(chars)
		var others [2]struct { // the expressions of its numbered states and of its state -2, each once, run in another's state
			nodes []*ir.Node
			xs    []xExpr
			trig  []bool
			seen  map[string]bool
		}
		for _, x := range all {
			lit, ok := true, true
			for _, op := range x.ops {
				lit = lit && literalOps[op]
				if !ported[op] {
					ok = false
					missing[op]++
				}
			}
			b64 := base64.StdEncoding.EncodeToString(x.bytes)
			switch {
			case ok && lit: // each distinct literal runs once, in the character's second entry
				literal++
				if !litSeen[b64] {
					litSeen[b64] = true
					litXs = append(litXs, xExpr{Key: name + " " + x.key, Char: ci + 1, Fn: len(litNodes), Bytes: b64})
					litTrig = append(litTrig, appliesArcSine(x.ops))
					litNodes = append(litNodes, x.node)
				}
			case ok:
				fw.xs = append(fw.xs, xExpr{Key: name + " " + x.key, Char: ci, Fn: len(nodes), Bytes: b64})
				fw.trig = append(fw.trig, appliesArcSine(x.ops))
				nodes = append(nodes, x.node)
				varsRead(x.node, read)
				var no int
				if _, err := fmt.Sscanf(x.key, "state %d", &no); err != nil {
					t.Fatal(err)
				}
				if no >= 0 || no == -2 {
					o := &others[map[bool]int{true: 0, false: 1}[no >= 0]]
					if !o.seen[b64] {
						if o.seen == nil {
							o.seen = map[string]bool{}
						}
						o.seen[b64] = true
						key := map[bool]string{true: ", run by the character thrown", false: ", run in the thrower's state"}[no >= 0]
						o.xs = append(o.xs, xExpr{Key: name + " " + x.key + key, Char: ci + 2 + map[bool]int{true: 0, false: 1}[no >= 0],
							Fn: len(o.nodes), Bytes: b64})
						o.trig = append(o.trig, appliesArcSine(x.ops))
						o.nodes = append(o.nodes, x.node)
					}
				}
				seen := map[string]bool{}
				for _, op := range x.ops {
					if !seen[op] {
						seen[op] = true
						census[op]++
					}
				}
			}
		}
		facts := factsOf(ch)
		// emit writes one entry's plain and fallback files and appends its forms, logging what the backend refuses:
		// its expressions are the last len(ns) of fw.xs
		emit := func(c int, ns []*ir.Node, facts charFacts) map[ExprForm]int {
			plain, fs, why, err := ExprFuncs(ns, facts, ExprPlain)
			if err != nil {
				t.Fatal(err)
			}
			fallback, _, _, err := ExprFuncs(ns, facts, ExprFallback)
			if err != nil {
				t.Fatal(err)
			}
			trigger, asked, _, err := ExprFuncs(ns, facts, ExprTrigger)
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range asked {
				fw.asked[f]++
			}
			fw.files[fmt.Sprintf("exprs/c%d_trigger.gd", c)] = trigger
			fw.files[fmt.Sprintf("exprs/c%d_plain.gd", c)] = plain
			fw.files[fmt.Sprintf("exprs/c%d_fallback.gd", c)] = fallback
			fw.forms = append(fw.forms, fs...)
			count := map[ExprForm]int{}
			for i, f := range fs {
				count[f]++
				if f == ExprRefused {
					t.Logf("%s: the backend refuses %s: %s", name, fw.xs[len(fw.xs)-len(fs)+i].Key, why[i])
				}
			}
			return count
		}
		count := emit(ci, nodes, facts)
		chars = append(chars, xChar{name, bc.MugenVersion, bc.IkemenVersion, bc.Pool})
		fw.scs = append(fw.scs, scenarios(name, facts.width, read, 20))
		fw.xs = append(fw.xs, litXs...)
		fw.trig = append(fw.trig, litTrig...)
		litCount := emit(ci+1, litNodes, facts)
		chars = append(chars, xChar{name + " literals", bc.MugenVersion, bc.IkemenVersion, bc.Pool})
		fw.scs = append(fw.scs, scenarios(name+" literals", facts.width, read, 1))
		for k, o := range others {
			fw.xs, fw.trig = append(fw.xs, o.xs...), append(fw.trig, o.trig...)
			f := facts
			f.foreign = k == 1 // as godot.go writes state -2
			c := emit(ci+2+k, o.nodes, f)
			who := xChar{name + []string{" thrown", " in the thrower's state"}[k], bc.MugenVersion, bc.IkemenVersion, bc.Pool}
			chars = append(chars, who)
			fw.scs = append(fw.scs, thrown(name, who, facts.width, read, []int{8, 16}[k], k == 0))
			t.Logf("%s: %d expressions once each on %d runs: plain %d, fallback %d, refused %d", who.Name, len(o.xs),
				len(o.xs)*len(fw.scs[ci+2+k]), c[ExprPlain], c[ExprFallback], c[ExprRefused])
		}
		// vglogic exists for and_then and or_else: none of its expressions may go unchecked, or be checked only in the
		// fallback form, or the plain form's early stops would pass unseen
		if n := len(all) - literal - len(nodes); name == "vglogic" && (n != 0 || count[ExprRefused] != 0 ||
			count[ExprFallback] != 0) {
			t.Errorf("vglogic: %d expressions with an opcode not ported, %d refused, %d in the fallback form: each must be "+
				"checked in the plain form", n, count[ExprRefused], count[ExprFallback])
		}
		var miss []string
		for op, n := range missing {
			miss = append(miss, fmt.Sprintf("%s %d", op, n))
		}
		sort.Strings(miss)
		t.Logf("%s: %d expressions, %d literals (%d distinct, run once: plain %d, fallback %d, refused %d), %d with an "+
			"opcode not ported (%s), %d checked: plain %d, fallback %d, refused %d", name, len(all), literal,
			len(litNodes), litCount[ExprPlain], litCount[ExprFallback], litCount[ExprRefused],
			len(all)-literal-len(nodes), strings.Join(miss, ", "), len(nodes), count[ExprPlain], count[ExprFallback],
			count[ExprRefused])
	}
	var names []string
	for op, n := range census {
		names = append(names, fmt.Sprintf("%s %d", op, n))
	}
	sort.Strings(names)
	t.Logf("the checked expressions that hold each name: %s", strings.Join(names, ", "))
	write := func(file string, v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(fw.dir, file)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	fw.exprsPath = write("exprs.json", map[string]any{"chars": chars, "exprs": fw.xs})
	fw.scsPath = write("scenarios.json", fw.scs)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	out := filepath.Join(fw.dir, "ikemen.out")
	if log, err := exec.CommandContext(ctx, driver, fw.exprsPath, fw.scsPath, out).CombinedOutput(); err != nil {
		t.Fatalf("the driver: %v\n%s", err, log)
	}
	fw.ikemen = readRuns(t, out)
	b, err := os.ReadFile(filepath.Join(harnessSrc, "exprs_run.gd"))
	if err != nil {
		t.Fatal(err)
	}
	fw.files["harness/exprs_run.gd"] = b
	return fw
}

// appliesArcSine tells whether an expression's opcodes hold asin or acos.
func appliesArcSine(ops []string) bool {
	for _, op := range ops {
		if op == "asin" || op == "acos" {
			return true
		}
	}
	return false
}

// godotArms runs the three Godot arms on files (fw.files, or a planted copy) and gives each arm's differences from
// IKEMEN GO, leaving out, in the plain and fallback arms, the expressions the backend refuses; how many runs that
// leaves out; the plain form's differences on vgnan, the fixture made to give NaN, which the plain form does not
// follow (lower.go; probe 28); and how many runs are left out because asin or acos had an argument outside [-1, 1]:
// a run of an expression that applies one, where IKEMEN GO's result is undefined and an arm's is not (Godot's
// clamps the argument; docs/vibugen-vs-ikemen.md). Those two are counted, not failed; on the last, the arms must
// still agree with each other.
func (fw *fourWay) godotArms(t *testing.T, files map[string][]byte) (map[string][]string, int, []string, int) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "godot")
	log, code := runGodotEnv(t, project(t, files), "harness/exprs_run.gd", 10*time.Minute, nil, userFolder(t), fw.exprsPath,
		fw.scsPath, out)
	if code == kitTimedOut { // says nothing of what the arms compute, so it is no catch of a plant either
		t.Fatalf("Godot timed out:\n%s", tail(log, 40))
	}
	if code != 0 { // a script error (the kit's 3) or the script's own failure
		return map[string][]string{"godot": {fmt.Sprintf("Godot: exit %d\n%s", code, tail(log, 40))}}, 0, nil, 0
	}
	diffs, refused, plainNaN := map[string][]string{}, 0, []string(nil)
	outside := map[[2]int]map[string]string{} // by run, each arm's result where asin or acos left [-1, 1]
	for _, arm := range []string{"interpreter", "plain", "fallback", "trigger"} {
		got := readRuns(t, out+"."+arm)
		for k, want := range fw.ikemen {
			if arm == "trigger" {
				if fw.trig[k[0]] && strings.HasPrefix(want, "4 ") {
					continue // asin or acos outside [-1, 1], as below
				}
				want = holds(want)
			}
			if arm != "interpreter" && fw.forms[k[0]] == ExprRefused {
				if arm == "plain" {
					refused++
				}
				continue
			}
			if g, ok := got[k]; !ok || !sameRun(want, g) {
				if (arm == "plain" || arm == "trigger") && strings.HasPrefix(fw.xs[k[0]].Key, "vgnan ") {
					plainNaN = append(plainNaN, fmt.Sprintf("%s scenario %d: IKEMEN GO %q, %s %q (%s)",
						fw.xs[k[0]].Key, k[1], want, arm, g, map[bool]string{true: "not finite", false: "finite"}[nonFinite(g)]))
					continue
				}
				if ok && fw.trig[k[0]] && strings.HasPrefix(want, "4 ") && !strings.HasPrefix(g, "4 ") {
					if outside[k] == nil {
						outside[k] = map[string]string{}
					}
					outside[k][arm] = g
					continue
				}
				diffs[arm] = append(diffs[arm], fmt.Sprintf("%s scenario %d: IKEMEN GO %q, %s %q", fw.xs[k[0]].Key, k[1], want, arm, g))
			}
		}
	}
	for k, byArm := range outside {
		arms := []string{"interpreter", "plain", "fallback"}
		if fw.forms[k[0]] == ExprRefused {
			arms = arms[:1]
		}
		for _, arm := range arms {
			if g, ok := byArm[arm]; !ok || g != byArm["interpreter"] {
				diffs[arm] = append(diffs[arm], fmt.Sprintf("%s scenario %d: asin or acos outside [-1, 1], and the "+
					"arms disagree: %v", fw.xs[k[0]].Key, k[1], byArm))
			}
		}
	}
	for arm := range diffs {
		sort.Strings(diffs[arm])
	}
	sort.Strings(plainNaN)
	return diffs, refused, plainNaN, len(outside)
}

// nonFinite tells whether a run's line holds a float that is not finite: a float result's 64 bits, or a stored
// float32's.
func nonFinite(line string) bool {
	f := strings.Fields(line)
	if len(f) >= 2 && f[0] == "1" {
		if b, err := strconv.ParseUint(f[1], 16, 64); err == nil && b&0x7ff0000000000000 == 0x7ff0000000000000 {
			return true
		}
	}
	if len(f) < 2 {
		return false
	}
	for _, s := range f[2:] {
		if i := strings.Index(s, "=f:"); i >= 0 {
			if b, err := strconv.ParseUint(s[i+3:], 16, 32); err == nil && b&0x7f800000 == 0x7f800000 {
				return true
			}
		}
	}
	return false
}

// TestExprsFourWay runs the check, then plants one error at a time in each arm and in the Godot side's set-up of the
// scenarios, and requires the check to catch each. It needs GODOT_BIN and Python (kit_test.go) and VG_EXPRS_DRIVER,
// the driver oracle/exprs/build.sh builds.
func TestExprsFourWay(t *testing.T) {
	needGodot(t)
	driver := os.Getenv("VG_EXPRS_DRIVER")
	if driver == "" {
		skipOrFail(t, "VG_EXPRS_DRIVER is not set: the check needs the expression driver oracle/exprs/build.sh builds")
	}
	fw := prepareFourWay(t, driver)
	var bad []string
	for k, l := range fw.ikemen {
		if strings.HasPrefix(l, "PANIC") || strings.HasPrefix(l, "STACK") {
			bad = append(bad, fmt.Sprintf("%s scenario %d: %s", fw.xs[k[0]].Key, k[1], l))
		}
	}
	sort.Strings(bad)
	for i, b := range bad {
		if i == 10 {
			t.Errorf("... and %d more", len(bad)-10)
			break
		}
		t.Errorf("IKEMEN GO's run: %s", b)
	}
	// how many distinct results each expression gives over its scenarios: one means the scenarios could not tell
	// the expression apart from a constant
	constant, distinct, literals := 0, 0, 0
	for ei := range fw.xs {
		n := len(fw.scs[fw.xs[ei].Char])
		if n == 1 {
			literals++
			continue
		}
		seen := map[string]bool{}
		for si := 0; si < n; si++ {
			seen[strings.SplitN(fw.ikemen[[2]int{ei, si}], " near=", 2)[0]] = true
		}
		distinct += len(seen)
		if len(seen) == 1 {
			constant++
		}
	}
	t.Logf("%d expressions on %d runs, %d distinct results; %d expressions give more than one, %d one result on "+
		"every scenario; and %d distinct literals, run once each", len(fw.xs)-literals, len(fw.ikemen)-literals,
		distinct, len(fw.xs)-literals-constant, constant, literals)
	diffs, refused, plainNaN, outside := fw.godotArms(t, fw.files)
	t.Logf("left out of the plain and fallback arms: %d runs of the expressions the backend refuses", refused)
	t.Logf("left out of every arm: %d runs where asin or acos had an argument outside [-1, 1] (IKEMEN GO undefined, "+
		"Godot's clamped; the arms agree)", outside)
	t.Logf("written as triggers: %d as conditions, %d in the fallback form, %d refused", fw.asked[ExprTrigger], fw.asked[ExprFallback],
		fw.asked[ExprRefused])
	t.Logf("the plain form differs on %d runs of vgnan, the fixture made to give NaN:", len(plainNaN))
	for _, d := range plainNaN {
		t.Log("  " + d)
	}
	for _, arm := range []string{"godot", "interpreter", "plain", "fallback", "trigger"} {
		if arm != "godot" {
			t.Logf("%s: %d runs differ", arm, len(diffs[arm]))
		}
		for i, d := range diffs[arm] {
			if i == 15 {
				t.Errorf("... and %d more", len(diffs[arm])-15)
				break
			}
			t.Error(d)
		}
	}

	read := func(p string) string {
		if b, ok := fw.files[p]; ok {
			return string(b)
		}
		b, err := os.ReadFile(filepath.Join(runtimeSrc, filepath.FromSlash(strings.TrimPrefix(p, "vibugen_runtime/"))))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	type plant struct {
		name, arm, glob, old, new string
	}
	plants := []plant{
		{"the interpreter reads IKEMEN GO's raw teamside", "interpreter", "vibugen_runtime/vm/exp.gd",
			"push_i(c.team_side) #", "push_i(c.team_side - 1) #"},
		{"the plain form reads PrevStateNo plus 1", "plain", "exprs/c*_plain.gd", "e.prev_state_no", "(e.prev_state_no + 1)"},
		{"the fallback form reads PrevStateNo plus 1", "fallback", "exprs/c*_fallback.gd", "e.prev_state_no", "(e.prev_state_no + 1)"},
		{"the set-up ignores localcoord 640", "interpreter", "harness/exprs_run.gd",
			`e.local_scale = e.state_owner.local_scale`, "e.local_scale = 1.0"},
		{"the set-up reads defence_mul as the trigger's value", "interpreter", "harness/exprs_run.gd",
			`Support.f32(1.0 / _f32(int(p["defence_mul"])))`, `_f32(int(p["defence_mul"]))`},
		{"the set-up's state time off by one", "interpreter", "harness/exprs_run.gd",
			`e.state_time = int(p["time"])`, `e.state_time = int(p["time"]) + 1`},
		{"the set-up gives every velocity walk.fwd's", "interpreter", "harness/exprs_run.gd",
			`e.constants[k] = _f32(int(p["scaled"][k]))`, `e.constants[k] = _f32(int(p["scaled"]["velocity.walk.fwd.x"]))`},
		{"the plain form reads walk.back for walk.fwd", "plain", "exprs/c*_plain.gd",
			`.constants["velocity.walk.fwd.x"]`, `.constants["velocity.walk.back.x"]`},
		{"the trigger form reads PrevStateNo plus 1", "trigger", "exprs/c*_trigger.gd", "e.prev_state_no", "(e.prev_state_no + 1)"},
		{"the trigger form's P2 with its order not kept", "trigger", "exprs/c*_trigger.gd", "p2 = e.p2()",
			"p2 = e.world.enemy_near(e, 0, true)"},
		{"the interpreter's velocities unscaled", "interpreter", "vibugen_runtime/vm/exp.gd",
			"Support.f32(c.local_scale / oc.local_scale)", "1.0"},
	}
	// The plants share Godot launches. A launch holds at most one plant in each arm's own files, so each arm's
	// differences are its own plant's, and an arm with no plant in the launch must not differ; a plant in the
	// scenarios' set-up (harness/exprs_run.gd) changes every arm and has a launch of its own. VG_PLANTS_ALONE=1 gives
	// every plant a launch of its own, and checks that the arms it does not touch pass beside it.
	setUp := func(p plant) bool { return strings.HasPrefix(p.glob, "harness/") }
	alone := os.Getenv("VG_PLANTS_ALONE") != ""
	var launches [][]plant
	for _, p := range plants {
		placed := false
		for i, l := range launches {
			if alone || setUp(p) {
				break
			}
			if setUp(l[0]) {
				continue
			}
			free := true
			for _, q := range l {
				free = free && q.arm != p.arm
			}
			if free {
				launches[i], placed = append(l, p), true
				break
			}
		}
		if !placed {
			launches = append(launches, []plant{p})
		}
	}
	for _, l := range launches {
		var names []string
		for _, p := range l {
			names = append(names, p.name)
		}
		t.Run("plants: "+strings.Join(names, "; "), func(t *testing.T) {
			t.Parallel() // each launch only reads fw, and has a project and a user folder of its own
			files := map[string][]byte{}
			for k, v := range fw.files {
				files[k] = v
			}
			for _, p := range l {
				var paths []string
				if strings.Contains(p.glob, "*") {
					for k := range fw.files {
						if ok, _ := filepath.Match(p.glob, k); ok {
							paths = append(paths, k)
						}
					}
				} else {
					paths = []string{p.glob}
				}
				n := 0
				for _, path := range paths {
					text := read(path)
					if b, ok := files[path]; ok {
						text = string(b)
					}
					n += strings.Count(text, p.old)
					files[path] = []byte(strings.ReplaceAll(text, p.old, p.new))
				}
				if n == 0 {
					t.Fatalf("%s: the text to change does not occur", p.glob)
				}
			}
			diffs, _, _, _ := fw.godotArms(t, files)
			if len(diffs["godot"]) > 0 {
				if len(l) > 1 { // which plant broke Godot cannot be told: each must be run alone
					t.Errorf("Godot failed on a launch of %d plants (run them with VG_PLANTS_ALONE=1): %s", len(l),
						strings.SplitN(diffs["godot"][0], "\n", 2)[0])
					return
				}
				t.Logf("caught: %s", strings.SplitN(diffs["godot"][0], "\n", 2)[0])
				return
			}
			planted := map[string]bool{}
			for _, p := range l {
				planted[p.arm] = true
				if len(diffs[p.arm]) == 0 {
					t.Errorf("planted %q, and the %s arm passed", p.name, p.arm)
					continue
				}
				t.Logf("caught %q: %d runs differ in the %s arm; first: %s", p.name, len(diffs[p.arm]), p.arm,
					diffs[p.arm][0])
			}
			if setUp(l[0]) {
				return
			}
			for _, arm := range []string{"interpreter", "plain", "fallback", "trigger"} {
				if !planted[arm] {
					if len(diffs[arm]) > 0 {
						t.Errorf("the %s arm, with no plant in this launch, differs on %d runs; first: %s", arm,
							len(diffs[arm]), diffs[arm][0])
					} else {
						t.Logf("the %s arm, with no plant in this launch, passes", arm)
					}
				}
			}
		})
	}
}

func tail(s string, n int) string {
	l := strings.Split(s, "\n")
	if len(l) > n {
		l = l[len(l)-n:]
	}
	return strings.Join(l, "\n")
}

// TestBranchScratch: vgslots's controllers hold scratch slots across splits (a product held across a mixed-tag
// result, an operand held across a divisor check, two computed arms of different tags, a mixed result times a held
// sum), two redirects of one kind with variable ids, a read of each kind of variable before the same expression
// assigns it, two assignments to one variable of each kind in one expression or trigger (count and reset), and
// const240p of a constant, which folds, and step 5's reads as numbers (the contact times and their signs, NumPartner
// and NumProj, a helper and a target found by no one), its generator's draws (in eleven shapes), P2Name (names outside
// ASCII too), a variable read through a redirect and Const240p through one. The
// four-way runs their expressions; this test checks that every slot is free again at each controller's end, which the
// generator panics on otherwise, and how many controllers take each form.
func TestBranchScratch(t *testing.T) {
	ch, _, err := compileChild(t, filepath.Join("testdata", "vgslots", "vgslots.def"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Emit(ch, "vgslots", Options{})
	if err != nil || out.Plain != 44 || out.Fallback != 0 {
		t.Fatalf("plain %d, fallback %d, refusals %v, err %v", out.Plain, out.Fallback, out.Refusals, err)
	}
}

// TestPathBudget counts calls, not time: with two paths allowed, the second split stops the lowering before either
// of its arms is written; a probe (pure) has the same limit and gives back what it spent.
func TestPathBudget(t *testing.T) {
	zero := &ir.Node{Kind: "Int"}
	test := &ir.Node{Kind: "Var", Kids: []*ir.Node{zero}}
	choose := func(other *ir.Node) *ir.Node { return &ir.Node{Kind: "Cond", Kids: []*ir.Node{test, zero, other}} }
	f := newFn(charFacts{width: 320})
	for _, tc := range []struct {
		n     *ir.Node
		calls int
		err   error
	}{{choose(zero), 2, nil}, {choose(choose(zero)), 1, errFallback}, {choose(zero), 2, nil}} {
		calls := 0
		_, err := f.attempt("test", func() error {
			f.pathsLeft = 2
			f.lower(tc.n, top, func(v val) { calls++; f.release(v) })
			return nil
		})
		if err != tc.err || calls != tc.calls {
			t.Fatalf("got %d calls and %v, want %d and %v", calls, err, tc.calls, tc.err)
		}
	}
	// a probe that fails gives the real lowering its whole budget back
	f.pathsLeft = 2
	if _, ok := f.pure(choose(zero), top); ok || f.pathsLeft != 2 {
		t.Fatal("the probe spent the real budget")
	}
	_, err := f.attempt("probe", func() error {
		f.pathsLeft = 2
		f.pure(choose(choose(zero)), top)
		return nil
	})
	if err != errFallback {
		t.Fatalf("the probe's expansion ignored the budget: %v", err)
	}
	// an attempt inside another gives the outer one its budget back
	f.pathsLeft = 3
	f.attempt("inner", func() error { f.pathsLeft = 1; return nil })
	if f.pathsLeft != 3 {
		t.Fatalf("the outer budget is %d after an inner attempt, not 3", f.pathsLeft)
	}
}
