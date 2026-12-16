//go:build go1.22

package cns

// vibugen's decoder for IKEMEN GO's compiled states: every state, controller, parameter and trigger, in
// the order IKEMEN GO stores them, and a check that encoding the decoded form gives back the same bytes.

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"unicode/utf8"
)

// vgText is raw bytes from a source file. It is written to JSON as a string when it is valid UTF-8,
// and as {"base64": ...} when it is not, so no byte is lost.
type vgText []byte

func (t vgText) MarshalJSON() ([]byte, error) {
	if utf8.Valid(t) {
		return json.Marshal(string(t))
	}
	return json.Marshal(map[string]string{"base64": base64.StdEncoding.EncodeToString(t)})
}

func (t *vgText) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*t = vgText(s)
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	d, err := base64.StdEncoding.DecodeString(m["base64"])
	*t = d
	return err
}

type vgCharacter struct {
	Def           string      `json:"def"`
	Name          string      `json:"name,omitempty"`
	Author        string      `json:"author,omitempty"`
	PaletteExists []bool      `json:"palette_exists,omitempty"`
	MugenVersion  [2]uint16   `json:"mugenversion"`
	IkemenVersion [3]uint16   `json:"ikemenversion"`
	StringPool    []vgText    `json:"string_pool"`
	States        []vgState   `json:"states"`
	Commands      []vgCommand `json:"commands"`
	// The [Defaults] and [Remap] sections of the joined command text, each with whether the compiler applied it
	CommandSettings []vgCmdSettings `json:"command_settings,omitempty"`
}

// vgCmdSettings is a [Defaults] or [Remap] section as written.
type vgCmdSettings struct {
	Kind    string      `json:"kind"` // "defaults" or "remap"
	Applied bool        `json:"applied"`
	File    string      `json:"file"`
	Line    int         `json:"line"`
	Source  []vgSrcLine `json:"source,omitempty"`
}

// vgBlock is what IKEMEN GO's StateBlock holds besides its controllers.
type vgBlock struct {
	Persistent          int32   `json:"persistent"`
	PersistentIndex     int32   `json:"persistent_index"`
	IgnoreHitPause      int32   `json:"ignorehitpause"`
	CtrlsIgnoreHitPause bool    `json:"ctrls_ignorehitpause"`
	Trigger             *vgNode `json:"trigger"`
}

type vgState struct {
	No        int32 `json:"no"`
	StateType int32 `json:"statetype"`
	MoveType  int32 `json:"movetype"`
	Physics   int32 `json:"physics"`
	PlayerNo  int   `json:"playerno"`
	NumVars   int32 `json:"numvars"`
	// How many persist counters the state has (IKEMEN GO's ctrlsps); each controller indexes one.
	Counters int       `json:"persist_counters"`
	Def      []vgParam `json:"statedef"`
	// The file and line of the [Statedef] header (the last one, for a negative state that more than one file adds to)
	File string `json:"file"`
	Line int    `json:"line"`
	// The [Statedef] header line, trimmed as IKEMEN GO reads it.
	Header vgText `json:"header,omitempty"`
	// The key lines of the [Statedef] section, in source order.
	DefSource []vgSrcLine `json:"statedef_source,omitempty"`
	// The block that holds the state's controllers.
	Block       vgBlock  `json:"block"`
	Controllers []vgCtrl `json:"controllers"`
}

// vgCtrl is one [State] section: IKEMEN GO compiles each into a StateBlock that holds its controller,
// or holds nothing for a null controller.
type vgCtrl struct {
	vgBlock
	// IKEMEN GO's Go type for the controller (changeState, varSet, ...), or "null".
	Type   string    `json:"type"`
	File   string    `json:"file"`
	Line   int       `json:"line"`
	Header vgText    `json:"header,omitempty"` // the [State] header line, trimmed as IKEMEN GO reads it
	Params []vgParam `json:"params"`
	// The key lines of the section, triggers included, in source order.
	Source []vgSrcLine `json:"source,omitempty"`
}

// vgParam is one stored parameter, in the order IKEMEN GO stores and runs them.
type vgParam struct {
	ID     byte      `json:"id"`
	Name   string    `json:"name"`
	Values []vgValue `json:"values"`
	// The key it was read from, and that key's line: written in the source. Empty for a value the compiler stores
	// itself.
	Key  string `json:"key,omitempty"`
	Line int    `json:"line,omitempty"`
}

// vgSrcLine is one key line of a section.
type vgSrcLine struct {
	Key  string `json:"key"`
	Line int    `json:"line"`
	Text vgText `json:"text"`
	// Kept is false for a repeated key (IKEMEN GO keeps the first). Read is false for a key no reader looked up: an
	// unknown parameter, or one of the keys every section has (type, persistent, ignorehitpause, triggers).
	Kept bool `json:"kept"`
	Read bool `json:"read"`
}

// vgAttach gives each stored parameter the key it was read from. The compiler recorded one entry per parameter it
// stored, in the same order: any other count or id is an error.
func vgAttach(ps []vgParam, srcs []vgParamSrc, keys []vgKeyLine) ([]vgSrcLine, error) {
	if len(srcs) != len(ps) {
		return nil, fmt.Errorf("%d parameters stored and %d recorded", len(ps), len(srcs))
	}
	line := map[string]int{}
	var out []vgSrcLine
	for _, k := range keys {
		out = append(out, vgSrcLine{Key: k.name, Line: k.line, Text: vgText(k.text), Kept: k.kept, Read: k.read})
		if k.kept && line[k.name] == 0 {
			line[k.name] = k.line
		}
	}
	for i := range ps {
		if srcs[i].id != ps[i].ID {
			return nil, fmt.Errorf("parameter %d: id %d stored, %d recorded", i, ps[i].ID, srcs[i].id)
		}
		ps[i].Key, ps[i].Line = srcs[i].key, line[srcs[i].key]
	}
	return out, nil
}

// vgValue is an expression, or raw text for the parameters IKEMEN GO stores as text.
type vgValue struct {
	Expr *vgNode `json:"expr,omitempty"`
	Text *vgText `json:"text,omitempty"`
}

type vgCommand struct {
	Name vgText `json:"name"`
	// The file and line of its [Command] header, and the section's key lines
	File           string      `json:"file"`
	Line           int         `json:"line"`
	Source         []vgSrcLine `json:"source,omitempty"`
	Steps          []vgCmdStep `json:"steps"`
	Time           int32       `json:"time"`
	BufferTime     int32       `json:"buffer_time"`
	StepTime       int32       `json:"step_time"`
	AutoGreater    bool        `json:"autogreater"`
	BufferHitpause bool        `json:"buffer_hitpause"`
	BufferPauseEnd bool        `json:"buffer_pauseend"`
	BufferShared   bool        `json:"buffer_shared"`
	LoopOrder      []int       `json:"loop_order"`
}

type vgCmdStep struct {
	Keys    []vgCmdKey `json:"keys"`
	Greater bool       `json:"greater"`
	OrLogic bool       `json:"or"`
}

type vgCmdKey struct {
	Key        byte  `json:"key"`
	Slash      bool  `json:"slash"`
	Tilde      bool  `json:"tilde"`
	Dollar     bool  `json:"dollar"`
	ChargeTime int32 `json:"chargetime"`
}

type vgStats struct {
	States      int
	Controllers int
	Null        int
	Exprs       int
	TextValues  int
	Unnamed     int
	// controller indexes a state never uses (the compiler dropped a never-true controller), and
	// indexes two controllers of one state share (a negative state that several files add to)
	IndexGaps, IndexShared int
}

func vgBytes(be BytecodeExp) []byte {
	b := make([]byte, len(be))
	for i, x := range be {
		b[i] = byte(x)
	}
	return b
}

// vgRaw gives a controller's Go type name and, when it is IKEMEN GO's packed parameter list, its bytes.
func vgRaw(sc interface{}) (string, []byte, bool) {
	v := reflect.ValueOf(sc)
	for v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
		return v.Type().Name(), v.Bytes(), true
	}
	return v.Type().Name(), nil, false
}

// vgParamName gives a parameter's name and whether the compiler stores it as raw text. A derived
// controller type tries its own names before those of the type it is declared from.
func vgParamName(typ string, id byte) (string, string, bool) {
	for t := typ; t != ""; t = vgBase[t] {
		if n, ok := vgParams[t][id]; ok {
			return n, vgStrParams[t+"_"+n], true
		}
	}
	return fmt.Sprintf("p%d", id), "", false
}

// vgDecodeParams reads a packed parameter list: id, count, then each value with its 32-bit length.
func vgDecodeParams(typ string, b []byte, pool []string, st *vgStats) ([]vgParam, error) {
	var out []vgParam
	for i := 0; i < len(b); {
		if i+2 > len(b) {
			return nil, fmt.Errorf("%s: truncated parameter header", typ)
		}
		p := vgParam{ID: b[i]}
		n := int(b[i+1])
		i += 2
		name, text, known := vgParamName(typ, p.ID)
		p.Name = name
		if !known {
			st.Unnamed++
		}
		for k := 0; k < n; k++ {
			if i+4 > len(b) {
				return nil, fmt.Errorf("%s.%s: truncated length", typ, name)
			}
			l := int(int32(binary.LittleEndian.Uint32(b[i:])))
			i += 4
			if l < 0 || i+l > len(b) {
				return nil, fmt.Errorf("%s.%s: bad length %d", typ, name, l)
			}
			raw := b[i : i+l]
			i += l
			if text == "string" || (text == "prefix" && k == 0) {
				t := vgText(append([]byte{}, raw...))
				p.Values = append(p.Values, vgValue{Text: &t})
				st.TextValues++
				continue
			}
			e, err := vgLift(raw, pool)
			if err != nil {
				return nil, fmt.Errorf("%s.%s value %d: %w", typ, name, k+1, err)
			}
			st.Exprs++
			p.Values = append(p.Values, vgValue{Expr: e})
		}
		out = append(out, p)
	}
	return out, nil
}

func vgEncodeParams(ps []vgParam) ([]byte, error) {
	var out []byte
	for _, p := range ps {
		if len(p.Values) > 255 {
			return nil, fmt.Errorf("%s: %d values", p.Name, len(p.Values))
		}
		out = append(out, p.ID, byte(len(p.Values)))
		for _, v := range p.Values {
			var b []byte
			if v.Text != nil {
				b = *v.Text
			} else {
				var err error
				if b, err = vgEncode(v.Expr); err != nil {
					return nil, fmt.Errorf("%s: %w", p.Name, err)
				}
			}
			out = vgLE32(out, int64(len(b)))
			out = append(out, b...)
		}
	}
	return out, nil
}

// vgZeroExcept checks that every field of a struct not named in known is its zero value, so a field
// the decoder does not carry cannot hold anything.
func vgZeroExcept(v interface{}, known ...string) error {
	rv := reflect.ValueOf(v)
	k := map[string]bool{}
	for _, n := range known {
		k[n] = true
	}
	for i := 0; i < rv.NumField(); i++ {
		f := rv.Type().Field(i)
		if !k[f.Name] && !rv.Field(i).IsZero() {
			return fmt.Errorf("%s.%s is set and the decoder does not carry it", rv.Type().Name(), f.Name)
		}
	}
	return nil
}

var vgBlockFields = []string{"persistent", "persistentIndex", "ignorehitpause", "ctrlsIgnorehitpause", "trigger", "ctrls",
	"vgFile", "vgLine", "vgHeader", "vgKeys", "vgParams"}

func vgDecodeBlock(bl *StateBlock, pool []string, st *vgStats) (vgBlock, error) {
	if err := vgZeroExcept(*bl, vgBlockFields...); err != nil {
		return vgBlock{}, err
	}
	b := vgBlock{Persistent: bl.persistent, PersistentIndex: bl.persistentIndex, IgnoreHitPause: bl.ignorehitpause,
		CtrlsIgnoreHitPause: bl.ctrlsIgnorehitpause}
	t, err := vgLift(vgBytes(bl.trigger), pool)
	if err != nil {
		return b, fmt.Errorf("trigger: %w", err)
	}
	if t != nil {
		st.Exprs++
	}
	b.Trigger = t
	return b, nil
}

// vgDecodeState reads one compiled state. A CNS state is a block of StateBlocks, each holding one
// controller or none; anything else is an error, not a guess.
func vgDecodeState(no int32, sb *StateBytecode, pool []string, st *vgStats) (vgState, error) {
	s := vgState{No: no, StateType: int32(sb.stateType), MoveType: int32(sb.moveType), Physics: int32(sb.physics),
		PlayerNo: sb.playerNo, NumVars: sb.numVars, Counters: len(sb.ctrlsps), File: sb.vgFile, Line: sb.vgLine,
		Header: vgText(sb.vgHeader)}
	if err := vgZeroExcept(*sb, "stateType", "moveType", "physics", "playerNo", "stateDef", "block", "ctrlsps", "numVars",
		"vgFile", "vgLine", "vgHeader", "vgDefKeys", "vgDefParams"); err != nil {
		return s, err
	}
	for _, x := range sb.ctrlsps {
		if x != 0 {
			return s, fmt.Errorf("a persist counter starts at %d", x)
		}
	}
	_, def, _ := vgRaw(sb.stateDef)
	var err error
	if s.Def, err = vgDecodeParams("stateDef", def, pool, st); err != nil {
		return s, err
	}
	if s.DefSource, err = vgAttach(s.Def, sb.vgDefParams, sb.vgDefKeys); err != nil {
		return s, fmt.Errorf("statedef: %w", err)
	}
	if s.Block, err = vgDecodeBlock(&sb.block, pool, st); err != nil {
		return s, err
	}
	used := map[int32]int{}
	for k, sc := range sb.block.ctrls {
		bl, ok := sc.(StateBlock)
		if !ok {
			return s, fmt.Errorf("controller %d is a bare %T, not a block", k, sc)
		}
		b, err := vgDecodeBlock(&bl, pool, st)
		if err != nil {
			return s, fmt.Errorf("controller %d: %w", k, err)
		}
		c := vgCtrl{vgBlock: b, Type: "null", File: bl.vgFile, Line: bl.vgLine, Header: vgText(bl.vgHeader)}
		switch len(bl.ctrls) {
		case 0:
			st.Null++
		case 1:
			typ, raw, ok := vgRaw(bl.ctrls[0])
			if !ok {
				return s, fmt.Errorf("controller %d: %s is not a packed parameter list", k, typ)
			}
			c.Type = typ
			if c.Params, err = vgDecodeParams(typ, raw, pool, st); err != nil {
				return s, fmt.Errorf("controller %d: %w", k, err)
			}
		default:
			return s, fmt.Errorf("controller %d: a block holding %d controllers", k, len(bl.ctrls))
		}
		if c.Source, err = vgAttach(c.Params, bl.vgParams, bl.vgKeys); err != nil {
			return s, fmt.Errorf("controller %d (%s:%d): %w", k, c.File, c.Line, err)
		}
		used[c.PersistentIndex]++
		s.Controllers = append(s.Controllers, c)
		st.Controllers++
	}
	for k := 0; k < s.Counters; k++ {
		switch n := used[int32(k)]; {
		case n == 0:
			st.IndexGaps++
		case n > 1:
			st.IndexShared += n - 1
		}
	}
	return s, nil
}

func vgDecodeCommands(cl *CommandList) ([]vgCommand, error) {
	var out []vgCommand
	for gi, group := range cl.Commands {
		for wi, c := range group {
			if err := vgZeroExcept(c, "name", "steps", "maxtime", "maxbuftime", "maxsteptime", "autogreater",
				"buffer_hitpause", "buffer_pauseend", "buffer_shared", "loopOrder", "completed", "stepTimers"); err != nil {
				return nil, err
			}
			for k := range c.completed {
				if c.completed[k] || c.stepTimers[k] != 0 {
					return nil, fmt.Errorf("command %q starts with a step done", c.name)
				}
			}
			vc := vgCommand{Name: vgText(c.name), Time: c.maxtime, BufferTime: c.maxbuftime, StepTime: c.maxsteptime,
				AutoGreater: c.autogreater, BufferHitpause: c.buffer_hitpause, BufferPauseEnd: c.buffer_pauseend,
				BufferShared: c.buffer_shared, LoopOrder: c.loopOrder}
			sec, ok := vgCmdWays[[2]int{gi, wi}]
			if !ok || sec >= len(vgCmdSecs) {
				return nil, fmt.Errorf("command %q: no source recorded", c.name)
			}
			src := vgCmdSecs[sec]
			vc.File, vc.Line = src.file, src.line
			for _, k := range src.keys {
				vc.Source = append(vc.Source, vgSrcLine{Key: k.name, Line: k.line, Text: vgText(k.text), Kept: k.kept, Read: k.read})
			}
			for _, s := range c.steps {
				vs := vgCmdStep{Greater: s.greater, OrLogic: s.orLogic}
				for _, k := range s.keys {
					vs.Keys = append(vs.Keys, vgCmdKey{Key: byte(k.key), Slash: k.slash, Tilde: k.tilde, Dollar: k.dollar, ChargeTime: k.chargetime})
				}
				vc.Steps = append(vc.Steps, vs)
			}
			out = append(out, vc)
		}
	}
	return out, nil
}

// vgBuildCommand writes a decoded command back as IKEMEN GO's Command, as the compiler leaves it.
func vgBuildCommand(vc vgCommand) Command {
	c := Command{name: string(vc.Name), maxtime: vc.Time, maxbuftime: vc.BufferTime, maxsteptime: vc.StepTime,
		autogreater: vc.AutoGreater, buffer_hitpause: vc.BufferHitpause, buffer_pauseend: vc.BufferPauseEnd,
		buffer_shared: vc.BufferShared, loopOrder: vc.LoopOrder}
	for _, s := range vc.Steps {
		cs := CommandStep{greater: s.Greater, orLogic: s.OrLogic}
		for _, k := range s.Keys {
			cs.keys = append(cs.keys, CommandStepKey{key: CommandKey(k.Key), slash: k.Slash, tilde: k.Tilde, dollar: k.Dollar, chargetime: k.ChargeTime})
		}
		c.steps = append(c.steps, cs)
	}
	// an empty command returns before its trackers are made
	if c.steps != nil {
		c.completed, c.stepTimers = make([]bool, len(c.steps)), make([]int32, len(c.steps))
	}
	return c
}

// vgRoundTripCommands rebuilds the command list from the decoded commands, grouped by name as the compiler groups
// them, and compares it whole with the compiled one.
func vgRoundTripCommands(cl *CommandList, cmds []vgCommand) (diffs []string) {
	b := &CommandList{Names: map[string]int{}}
	for _, vc := range cmds {
		b.Add(vgBuildCommand(vc))
	}
	if !reflect.DeepEqual(b.Names, cl.Names) {
		diffs = append(diffs, fmt.Sprintf("commands: names %v, compiled %v", b.Names, cl.Names))
	}
	if len(b.Commands) != len(cl.Commands) {
		return append(diffs, fmt.Sprintf("commands: %d names, compiled %d", len(b.Commands), len(cl.Commands)))
	}
	for i := range cl.Commands {
		if len(b.Commands[i]) != len(cl.Commands[i]) {
			diffs = append(diffs, fmt.Sprintf("command %d: %d ways, compiled %d", i, len(b.Commands[i]), len(cl.Commands[i])))
			continue
		}
		for j := range cl.Commands[i] {
			if !reflect.DeepEqual(b.Commands[i][j], cl.Commands[i][j]) {
				diffs = append(diffs, fmt.Sprintf("command %q (way %d): %+v, compiled %+v", cl.Commands[i][j].name, j,
					b.Commands[i][j], cl.Commands[i][j]))
			}
		}
	}
	return diffs
}

// vgDecodeStates reads every compiled state, in state number order.
func vgDecodeStates(states map[int32]StateBytecode, pool []string, st *vgStats) ([]vgState, error) {
	var nos []int
	for no := range states {
		nos = append(nos, int(no))
	}
	sort.Ints(nos)
	var out []vgState
	for _, no := range nos {
		sb := states[int32(no)]
		s, err := vgDecodeState(int32(no), &sb, pool, st)
		if err != nil {
			return nil, fmt.Errorf("state %d: %w", no, err)
		}
		out = append(out, s)
	}
	st.States = len(out)
	return out, nil
}

// vgRoundTrip encodes the decoded form again and compares it with what IKEMEN GO compiled: each state's
// fields, its statedef's parameter list, and each block's fields, trigger and parameter list, byte for
// byte; and the command list, rebuilt whole. It returns the differences and how many bytes were compared.
func vgRoundTrip(states map[int32]StateBytecode, cl *CommandList, pool []string, ch *vgCharacter) (diffs []string, compared int) {
	diffs, compared = vgSamePool(pool, ch)
	diffs = append(diffs, vgRoundTripCommands(cl, ch.Commands)...)
	seen := map[int32]bool{}
	for k := range ch.States {
		s := &ch.States[k]
		sb, ok := states[s.No]
		if !ok {
			diffs = append(diffs, fmt.Sprintf("state %d: not compiled", s.No))
			continue
		}
		seen[s.No] = true
		d, n := vgRoundTripState(&sb, s)
		diffs = append(diffs, d...)
		compared += n
	}
	for no := range states {
		if !seen[no] {
			diffs = append(diffs, fmt.Sprintf("state %d: compiled and not decoded", no))
		}
	}
	return diffs, compared
}

// vgSamePool compares the decoded string pool with the compiler's: the trees hold only indexes into it.
func vgSamePool(pool []string, ch *vgCharacter) (diffs []string, compared int) {
	if len(pool) != len(ch.StringPool) {
		return []string{fmt.Sprintf("string pool: %d compiled, %d decoded", len(pool), len(ch.StringPool))}, 0
	}
	for k, s := range pool {
		compared += len(s)
		if string(ch.StringPool[k]) != s {
			diffs = append(diffs, fmt.Sprintf("string pool %d differs", k))
		}
	}
	return diffs, compared
}

func vgRoundTripState(sb *StateBytecode, s *vgState) (diffs []string, compared int) {
	diff := func(format string, a ...interface{}) {
		diffs = append(diffs, fmt.Sprintf(format, a...))
	}
	same := func(where string, want []byte, got []byte, err error) {
		compared += len(want)
		if err != nil {
			diff("%s: %v", where, err)
		} else if string(want) != string(got) {
			diff("%s: %d bytes compiled, %d encoded, first difference at %d", where, len(want), len(got), vgFirstDiff(want, got))
		}
	}
	sameBlock := func(where string, bl *StateBlock, b *vgBlock) {
		if bl.persistent != b.Persistent || bl.persistentIndex != b.PersistentIndex ||
			bl.ignorehitpause != b.IgnoreHitPause || bl.ctrlsIgnorehitpause != b.CtrlsIgnoreHitPause {
			diff("%s: block fields differ", where)
		}
		got, err := vgEncode(b.Trigger)
		same(where+" trigger", vgBytes(bl.trigger), got, err)
	}
	where := fmt.Sprintf("state %d", s.No)
	if int32(sb.stateType) != s.StateType || int32(sb.moveType) != s.MoveType || int32(sb.physics) != s.Physics ||
		sb.playerNo != s.PlayerNo || sb.numVars != s.NumVars || len(sb.ctrlsps) != s.Counters {
		diff("%s: state fields differ", where)
	}
	_, def, _ := vgRaw(sb.stateDef)
	got, err := vgEncodeParams(s.Def)
	same(where+" statedef", def, got, err)
	sameBlock(where+" block", &sb.block, &s.Block)
	if len(sb.block.ctrls) != len(s.Controllers) {
		diff("%s: %d controllers compiled, %d decoded", where, len(sb.block.ctrls), len(s.Controllers))
		return
	}
	for k, sc := range sb.block.ctrls {
		c := &s.Controllers[k]
		w := fmt.Sprintf("%s controller %d (%s)", where, k, c.Type)
		bl, ok := sc.(StateBlock)
		if !ok {
			diff("%s: not a block", w)
			continue
		}
		sameBlock(w, &bl, &c.vgBlock)
		if len(bl.ctrls) == 0 {
			if c.Type != "null" || len(c.Params) != 0 {
				diff("%s: compiled as null", w)
			}
			continue
		}
		typ, raw, _ := vgRaw(bl.ctrls[0])
		if typ != c.Type {
			diff("%s: compiled as %s", w, typ)
		}
		got, err := vgEncodeParams(c.Params)
		same(w+" params", raw, got, err)
	}
	return
}

func vgFirstDiff(a, b []byte) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return i
		}
	}
	if len(a) < len(b) {
		return len(a)
	}
	return len(b)
}
