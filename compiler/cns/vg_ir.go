//go:build go1.22

package cns

// The IR (vibugen/compiler/ir): the decoder's trees, lifted to vibugen's node kinds and MUGEN's names, and lowered
// back. The round trip checks the IR: lowering rebuilds each opcode from the IR's names alone and reads the
// provenance only where the names cannot tell (a name two opcodes share, a literal written wider than it needs).
// Every such use is counted, and the lowered trees must encode to the compiled bytes.

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"vibugen/compiler/ir"
)

// The decoder's operators and the IR's kinds for them.
var vgOperatorKinds = map[string]string{
	"neg": "Neg", "not": "BitNot", "blnot": "Not",
	"add": "Add", "sub": "Sub", "mul": "Mul", "div": "Div", "mod": "Mod", "pow": "Pow",
	"eq": "Eq", "ne": "Ne", "lt": "Lt", "le": "Le", "gt": "Gt", "ge": "Ge",
	"and": "BitAnd", "or": "BitOr", "xor": "BitXor", "bland": "And", "blor": "Or", "blxor": "Xor",
	"ifelse": "IfElse", "rdreset": "InCaller", "run": "RunIn", "nordrun": "CallerArgs", "pop": "Discard",
	vgHole: "Hole",
}

var vgShapeKinds = map[string]string{"and_then": "AndThen", "or_else": "OrElse", "cond": "Cond", "jsf8": "UndefinedGuard"}

var vgRangeForms = map[string]string{"range_ii": "[]", "range_ie": "[)", "range_ei": "(]", "range_ee": "()"}

var vgVarKinds = map[string]string{"var": "Var", "fvar": "FVar", "sysvar": "SysVar", "sysfvar": "SysFVar"}

var vgRedirects = map[string]bool{"player": true, "parent": true, "root": true, "helper": true, "target": true,
	"partner": true, "enemy": true, "enemynear": true, "playerid": true, "playerindex": true, "p2": true,
	"stateowner": true, "helperindex": true}

// vgCanonNaN is the NaN IKEMEN GO writes for an undefined constant (appendValue).
var vgCanonNaN = math.Float32bits(float32(math.NaN()))

// vgIntWidth is the opcode appendValue writes an int constant with.
func vgIntWidth(v int64) string {
	switch {
	case v >= -128 && v <= 127:
		return "int8"
	case v >= math.MinInt32 && v <= math.MaxInt32:
		return "int"
	}
	return "int64"
}

// vgImmKinds lists an opcode's immediates, as the lifter reads them.
func vgImmKinds(op string) []string {
	if k, ok := vgKnownOdd[op]; ok {
		return vgSplit(k)
	}
	if k, ok := vgImmFix[op]; ok {
		return vgSplit(k)
	}
	return vgSplit(vgOpTable()[op].eff.imm)
}

// ---- lifting ----

func vgLiftNode(n *vgNode, pool []vgText) (*ir.Node, error) {
	if n == nil {
		return nil, nil
	}
	kids := func(ns []*vgNode) ([]*ir.Node, error) {
		var out []*ir.Node
		for _, k := range ns {
			x, err := vgLiftNode(k, pool)
			if err != nil {
				return nil, err
			}
			out = append(out, x)
		}
		return out, nil
	}
	args, err := kids(n.Args)
	if err != nil {
		return nil, err
	}
	switch op := n.Op; {
	case op == "jmp":
		// a jump to the end after its operand: provenance on the operand
		if len(args) != 1 || args[0].From != nil && args[0].From.Jump != "" {
			return nil, fmt.Errorf("a jmp around %d values", len(args))
		}
		x := args[0]
		if x.From == nil {
			x.From = &ir.From{}
		}
		x.From.Jump = n.J[0]
		return x, nil
	case op == "int8" || op == "int" || op == "int64":
		x := &ir.Node{Kind: "Int", Int: n.Imm[0]}
		if vgIntWidth(n.Imm[0]) != op {
			x.From = &ir.From{Width: op}
		}
		return x, nil
	case op == "float":
		bits := uint32(n.Imm[0])
		f := math.Float32frombits(bits)
		if f != f {
			x := &ir.Node{Kind: "Undefined"}
			if bits != vgCanonNaN {
				x.From = &ir.From{Bits: &bits}
			}
			return x, nil
		}
		value := ir.F32(f)
		return &ir.Node{Kind: "Float", Float: &value}, nil
	case vgShapeKinds[op] != "":
		return &ir.Node{Kind: vgShapeKinds[op], Kids: args, From: &ir.From{J: n.J}}, nil
	case vgOperatorKinds[op] != "":
		return &ir.Node{Kind: vgOperatorKinds[op], Kids: args}, nil
	case vgRangeForms[op] != "":
		return &ir.Node{Kind: "Range", Form: vgRangeForms[op], Kids: args}, nil
	case vgVarKinds[op] != "":
		return &ir.Node{Kind: vgVarKinds[op], Kids: args}, nil
	case strings.HasPrefix(op, "st_") && vgVarKinds[op[3:]] != "":
		return &ir.Node{Kind: "Assign", Name: vgVarKinds[op[3:]], Kids: args}, nil
	case vgRedirects[op]:
		body, err := vgLiftNode(n.Body, pool)
		if err != nil {
			return nil, err
		}
		return &ir.Node{Kind: "Redirect", Name: op, Kids: args, Body: body, From: &ir.From{Op: op}}, nil
	}
	// a trigger
	x := &ir.Node{Kind: "Trigger", Kids: args, From: &ir.From{Op: n.Op}}
	if t, ok := vgTrigNames[n.Op]; ok {
		x.Name, x.Arg, x.IkemenOnly = t.name, t.arg, !t.mugen
	} else {
		x.Name, x.IkemenOnly = n.Op, true // an opcode no trigger token reaches
	}
	for i, k := range vgImmKinds(n.Op) {
		if i >= len(n.Imm) {
			return nil, fmt.Errorf("%s: %d immediates", n.Op, len(n.Imm))
		}
		if k == "str" {
			// from the pool, by index: the bytes as compiled (Str is for reading, and JSON may have mangled it)
			if n.Imm[i] < 0 || int(n.Imm[i]) >= len(pool) {
				return nil, fmt.Errorf("%s: no pool string %d", n.Op, n.Imm[i])
			}
			x.Text = append(x.Text, ir.Text(pool[n.Imm[i]]))
		} else {
			x.Imm = append(x.Imm, n.Imm[i])
		}
	}
	// a packed flag operand: by the names of its flags (vgTrigFlagValues)
	if tf, ok := vgTrigFlagValues[n.Op]; ok {
		switch {
		case !tf.literal && len(x.Imm) == 1:
			if names, ok := vgUnpackFlags(tf.spec, x.Imm[0]<<tf.shift); ok {
				x.Flags, x.Imm = names, nil
				vgFlagCount.TrigNamed++
			} else {
				vgFlagCount.TrigLeft++
			}
		case tf.literal && len(x.Kids) > 0 && x.Kids[len(x.Kids)-1].Kind == "Int":
			last := x.Kids[len(x.Kids)-1]
			v, form := last.Int, ""
			if v < 0 && tf.not {
				v, form = ^v, "~"
			}
			if names, ok := vgUnpackFlags(tf.spec, v); ok {
				x.Kids[len(x.Kids)-1] = &ir.Node{Kind: "Flags", Flags: names, Form: form, From: last.From}
				vgFlagCount.TrigNamed++
			} else {
				vgFlagCount.TrigLeft++
			}
		default:
			vgFlagCount.TrigLeft++
		}
	}
	return x, nil
}

func vgLiftValues(vs []vgValue, pool []vgText) ([]ir.Value, error) {
	var out []ir.Value
	for _, v := range vs {
		if v.Text != nil {
			t := ir.Text(*v.Text)
			out = append(out, ir.Value{Text: &t})
			continue
		}
		e, err := vgLiftNode(v.Expr, pool)
		if err != nil {
			return nil, err
		}
		out = append(out, ir.Value{Expr: e})
	}
	return out, nil
}

func vgLiftParams(typ string, ps []vgParam, pool []vgText, src []vgSrcLine) ([]ir.Param, error) {
	var out []ir.Param
	for _, p := range ps {
		// stored after its reader returned: the key is the one the section wrote of those whose readers feed it
		if p.Key == "" {
			for _, k := range vgStoredAfter[vgConstOf(typ, p.ID)] {
				for _, l := range src {
					if l.Key == k && l.Kept && l.Read && p.Key == "" {
						p.Key, p.Line = l.Key, l.Line
					}
				}
			}
		}
		vs, err := vgLiftValues(p.Values, pool)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.Name, err)
		}
		// a packed flag value: by the names of its flags
		if spec, ok := vgFlagValues[vgConstOf(typ, p.ID)]; ok {
			k := vgFlagIndex(spec, len(vs))
			switch {
			case k < 0 || vs[k].Expr == nil || vs[k].Expr.Kind != "Int":
				vgFlagCount.NotLiteral++
			default:
				if names, ok := vgUnpackFlags(spec, vs[k].Expr.Int); ok {
					vs[k].Expr = &ir.Node{Kind: "Flags", Flags: names, From: vs[k].Expr.From}
					vgFlagCount.Named++
				} else {
					vgFlagCount.Left++
				}
			}
		}
		ip := ir.Param{Name: vgIRParamName(typ, p.ID, p.Name), Values: vs, Key: p.Key, Line: p.Line}
		for _, k := range vgAlsoKeys[vgConstOf(typ, p.ID)] {
			for _, l := range src {
				if l.Key == k && l.Kept && l.Read {
					ip.Also = append(ip.Also, ir.KeyLine{Key: l.Key, Line: l.Line})
				}
			}
		}
		out = append(out, ip)
	}
	return out, nil
}

// vgFlagCount counts, while lifting, the packed flag values named, those left packed (no set of the parameter's flags
// gives the value), and those that are not a literal.
var vgFlagCount struct{ Named, Left, NotLiteral, TrigNamed, TrigLeft int }

// vgConstOf names the parameter constant an id stands for in a controller's chain (hitDef_attr).
func vgConstOf(typ string, id byte) string {
	for t := typ; t != ""; t = vgBase[t] {
		if n, ok := vgParams[t][id]; ok {
			return t + "_" + n
		}
	}
	return ""
}

func vgFlagIndex(spec vgFlagSpec, n int) int {
	k := spec.index
	if k < 0 {
		k += n
	}
	if k < 0 || k >= n {
		return -1
	}
	return k
}

// vgUnpackFlags names a packed value: an enum's by the one constant equal to it, a set's by the one-bit members it is
// made of, in the order of their bits (none, for 0: reversal.attr written with nothing after it). No two constants of
// a spec share a value (the generator fails otherwise), so the names are the ones the value was written as.
func vgUnpackFlags(spec vgFlagSpec, v int64) ([]string, bool) {
	if !spec.set {
		for _, c := range spec.consts {
			if c.value == v {
				return []string{c.name}, true
			}
		}
		return nil, false
	}
	bits := append([]vgFlagConst{}, spec.consts...)
	sort.Slice(bits, func(i, j int) bool { return bits[i].value < bits[j].value })
	var names []string
	left := v
	for _, c := range bits {
		if left&c.value != 0 {
			names = append(names, c.name)
			left &^= c.value
		}
	}
	return names, left == 0
}

// vgPackFlags is the reverse of vgUnpackFlags.
func vgPackFlags(spec vgFlagSpec, names []string) (int64, error) {
	var v int64
	for _, n := range names {
		found := false
		for _, c := range spec.consts {
			if c.name == n {
				v |= c.value
				found = true
			}
		}
		if !found {
			return 0, fmt.Errorf("no flag %s", n)
		}
	}
	return v, nil
}

// ParamFlags packs a parameter's flag names, as the IR gives them, back into the value IKEMEN GO stores, by the
// parameter's constant (hitDef_attr, hitDef_ground_type): what the backend writes for a parameter whose Run reads the
// packed value. An unknown constant or name is an error.
func ParamFlags(constName string, names []string) (int64, error) {
	spec, ok := vgFlagValues[constName]
	if !ok {
		return 0, fmt.Errorf("no flag values for %s", constName)
	}
	return vgPackFlags(spec, names)
}

// vgIRParamName is the decoder's name, qualified by the type that defines it (palfx.time, afterimage.time) when
// another type of the controller's chain has the name for another id.
func vgIRParamName(typ string, id byte, name string) string {
	def := ""
	for t := typ; t != ""; t = vgBase[t] {
		if _, ok := vgParams[t][id]; ok {
			def = t
			break
		}
	}
	for t := typ; t != ""; t = vgBase[t] {
		for oid, n := range vgParams[t] {
			if n == name && (t != def || oid != id) {
				return strings.ToLower(def) + "." + name
			}
		}
	}
	return name
}

func vgLiftSource(src []vgSrcLine) []ir.SourceLine {
	var out []ir.SourceLine
	for _, s := range src {
		out = append(out, ir.SourceLine{Key: s.Key, Line: s.Line, Text: ir.Text(s.Text), Kept: s.Kept, Read: s.Read})
	}
	return out
}

func vgLiftBlock(b vgBlock, pool []vgText) (ir.Block, error) {
	t, err := vgLiftNode(b.Trigger, pool)
	return ir.Block{Persistent: b.Persistent, PersistentIndex: b.PersistentIndex, IgnoreHitPause: b.IgnoreHitPause,
		CtrlsIgnoreHitPause: b.CtrlsIgnoreHitPause, Trigger: t}, err
}

// vgCtrlName names a controller from its Run type, and for a Run type several controllers share, from its sctrltype.
func vgCtrlName(c *vgCtrl) string {
	if n, ok := vgCtrlNames[c.Type]; ok {
		return n
	}
	if byV, ok := vgCtrlShared[c.Type]; ok {
		for _, p := range c.Params {
			if p.Name == "sctrltype" && len(p.Values) == 1 && p.Values[0].Expr != nil {
				if e := p.Values[0].Expr; strings.HasPrefix(e.Op, "int") && len(e.Imm) == 1 {
					if n, ok := byV[e.Imm[0]]; ok {
						return n
					}
				}
			}
		}
	}
	return c.Type // IKEMEN GO's own, told apart by nothing the IR keeps: its Run type
}

func vgLiftCharacter(ch *vgCharacter) (*ir.Character, error) {
	out := &ir.Character{Def: ch.Def, Name: ch.Name, Author: ch.Author, PaletteExists: ch.PaletteExists,
		MugenVersion: ch.MugenVersion, IkemenVersion: ch.IkemenVersion}
	for _, s := range ch.States {
		st := ir.State{No: s.No, File: s.File, Line: s.Line, Header: ir.Text(s.Header), Origin: vgOrigin(s.File),
			Counters: s.Counters, From: &ir.StateFrom{PlayerNo: s.PlayerNo, NumVars: s.NumVars}}
		for field, v := range map[string]int32{"statetype": s.StateType, "movetype": s.MoveType, "physics": s.Physics} {
			l, ok := vgStateLetters[field][int64(v)]
			if !ok {
				if st.From.Unlettered == nil {
					st.From.Unlettered = map[string]int32{}
				}
				st.From.Unlettered[field] = v
			}
			switch field {
			case "statetype":
				st.StateType = l
			case "movetype":
				st.MoveType = l
			case "physics":
				st.Physics = l
			}
		}
		var err error
		if st.Def, err = vgLiftParams("stateDef", s.Def, ch.StringPool, s.DefSource); err != nil {
			return nil, fmt.Errorf("state %d statedef: %w", s.No, err)
		}
		st.DefSource = vgLiftSource(s.DefSource)
		if st.Block, err = vgLiftBlock(s.Block, ch.StringPool); err != nil {
			return nil, fmt.Errorf("state %d: %w", s.No, err)
		}
		for k := range s.Controllers {
			c := &s.Controllers[k]
			b, err := vgLiftBlock(c.vgBlock, ch.StringPool)
			if err != nil {
				return nil, fmt.Errorf("state %d controller %d: %w", s.No, k, err)
			}
			ps, err := vgLiftParams(c.Type, c.Params, ch.StringPool, c.Source)
			if err != nil {
				return nil, fmt.Errorf("state %d controller %d: %w", s.No, k, err)
			}
			name := vgCtrlName(c)
			ic := ir.Controller{Block: b, Type: name, File: c.File, Line: c.Line, Header: ir.Text(c.Header),
				Origin: vgOrigin(c.File), Params: ps, Source: vgLiftSource(c.Source)}
			if c.Type != "null" {
				ic.From = c.Type
				ic.IkemenOnly = !vgMugenCtrl[name]
			}
			st.Controllers = append(st.Controllers, ic)
		}
		out.States = append(out.States, st)
	}
	var err error
	if out.Commands, err = vgLiftCommands(ch.Commands); err != nil {
		return nil, err
	}
	for _, s := range ch.CommandSettings {
		cs := ir.CommandSettings{Kind: s.Kind, Applied: s.Applied, File: s.File, Line: s.Line, Origin: vgOrigin(s.File)}
		for _, l := range s.Source {
			cs.Source = append(cs.Source, ir.SourceLine{Key: l.Key, Line: l.Line, Text: ir.Text(l.Text), Kept: l.Kept, Read: l.Read})
		}
		out.CommandSettings = append(out.CommandSettings, cs)
	}
	return out, nil
}

// vgMugenCmdKeys: the keys MUGEN 1.1 documents for a command, the eight directions and six buttons of the command
// syntax, and s, which its [Remap] names. MUGEN 1.1 documents the command syntax only in the comments of the command
// file of its sample character; this list is copied from there by hand, and nothing is generated from that file.
var vgMugenCmdKeys = map[string]bool{
	"U": true, "D": true, "B": true, "F": true, "UB": true, "UF": true, "DB": true, "DF": true,
	"a": true, "b": true, "c": true, "x": true, "y": true, "z": true, "s": true,
}

// vgLiftCommands names each command's keys. A charge time after "/" (MUGEN documents it after "~") and "|" are
// IKEMEN GO's.
func vgLiftCommands(cs []vgCommand) ([]ir.Command, error) {
	var out []ir.Command
	for _, c := range cs {
		ic := ir.Command{Name: ir.Text(c.Name), File: c.File, Line: c.Line, Origin: vgOrigin(c.File),
			Source: vgLiftSource(c.Source), Time: c.Time, BufferTime: c.BufferTime, StepTime: c.StepTime,
			AutoGreater: c.AutoGreater, BufferHitpause: c.BufferHitpause, BufferPauseEnd: c.BufferPauseEnd,
			BufferShared: c.BufferShared}
		for _, s := range c.Steps {
			is := ir.CommandStep{Greater: s.Greater, Or: s.OrLogic, IkemenOnly: s.OrLogic}
			for _, k := range s.Keys {
				if int(k.Key) >= len(vgCmdKeys) {
					return nil, fmt.Errorf("command %q: key code %d has no symbol", c.Name, k.Key)
				}
				name := vgCmdKeys[k.Key]
				is.Keys = append(is.Keys, ir.CommandKey{Key: name, Hold: k.Slash, Release: k.Tilde, FourWay: k.Dollar,
					Charge: k.ChargeTime, IkemenOnly: !vgMugenCmdKeys[name] || (k.Slash && !k.Tilde && k.ChargeTime != 0)})
			}
			ic.Steps = append(ic.Steps, is)
		}
		out = append(out, ic)
	}
	return out, nil
}

// vgLowerCommands writes each command as the IR says it, and the order its steps are evaluated in, which the
// compiler derives from the steps.
func vgLowerCommands(cs []ir.Command) ([]vgCommand, error) {
	var out []vgCommand
	for _, c := range cs {
		vc := vgCommand{Name: vgText(c.Name), Time: c.Time, BufferTime: c.BufferTime, StepTime: c.StepTime,
			AutoGreater: c.AutoGreater, BufferHitpause: c.BufferHitpause, BufferPauseEnd: c.BufferPauseEnd,
			BufferShared: c.BufferShared}
		vs, steps, err := vgCmdSteps(string(c.Name), c.Steps)
		if err != nil {
			return nil, err
		}
		vc.Steps = vs
		vc.LoopOrder = vgLoopOrder(steps)
		out = append(out, vc)
	}
	return out, nil
}

// vgCmdSteps gives the IR's steps of a command as the decoder writes them and as IKEMEN GO's Command holds them.
func vgCmdSteps(name string, ss []ir.CommandStep) ([]vgCmdStep, []CommandStep, error) {
	code := map[string]byte{}
	for k, n := range vgCmdKeys {
		code[n] = byte(k)
	}
	var out []vgCmdStep
	var steps []CommandStep
	for _, s := range ss {
		vs := vgCmdStep{Greater: s.Greater, OrLogic: s.Or}
		var ks []CommandStepKey
		for _, k := range s.Keys {
			kc, ok := code[k.Key]
			if !ok {
				return nil, nil, fmt.Errorf("command %q: no key %q", name, k.Key)
			}
			vs.Keys = append(vs.Keys, vgCmdKey{Key: kc, Slash: k.Hold, Tilde: k.Release, Dollar: k.FourWay, ChargeTime: k.Charge})
			ks = append(ks, CommandStepKey{key: CommandKey(kc), slash: k.Hold, tilde: k.Release, dollar: k.FourWay, chargetime: k.Charge})
		}
		out = append(out, vs)
		steps = append(steps, CommandStep{keys: ks, greater: s.Greater, orLogic: s.Or})
	}
	return out, steps, nil
}

// CommandKeys are the names the IR gives command keys, in the order of IKEMEN GO's codes for them (its CK_
// constants, from which vgCmdKeys is generated): a key's code is its place here.
func CommandKeys() []string { return append([]string(nil), vgCmdKeys...) }

// LoopOrder is the order IKEMEN GO's Command.Step reads a command's steps in, from the IR's steps, by IKEMEN GO's own
// CommandStep.IsDirToButton and the loop of Command.ReadCommandSymbols (vgLoopOrder), for the backend.
// TestLoopOrderOfCompiled holds it to the order IKEMEN GO's compiler computed, before a MUGEN character's
// compatibility rewrite.
func LoopOrder(c ir.Command) ([]int, error) {
	_, steps, err := vgCmdSteps(string(c.Name), c.Steps)
	if err != nil {
		return nil, err
	}
	return vgLoopOrder(steps), nil
}

// vgLoopOrder is the order IKEMEN GO evaluates a command's steps in (ported from Command.ReadCommandSymbols, under
// IKEMEN GO's MIT licence, LICENCE-IKEMEN-GO.txt): backwards, except that a run of steps each of which goes from a
// direction to a button runs forwards. The compiler derives it before a MUGEN character's compatibility rewrite,
// which only spreads a step's "/" to all its keys; IsDirToButton reads "/" only as whether the later step holds any
// key, which the spread does not change, so the order from the final steps is the same.
func vgLoopOrder(steps []CommandStep) []int {
	var order []int
	for i := len(steps) - 1; i >= 0; {
		if i > 0 && steps[i-1].IsDirToButton(steps[i]) {
			start, end := i-1, i
			for start > 0 && steps[start-1].IsDirToButton(steps[start]) {
				start--
			}
			for j := start; j <= end; j++ {
				order = append(order, j)
			}
			i = start - 1
		} else {
			order = append(order, i)
			i--
		}
	}
	return order
}

// ---- lowering ----

// vgLowerStats counts what lowering took from the provenance instead of the IR's names.
type vgLowerStats struct {
	Nodes, Triggers                         int
	OpByProvenance                          map[string]int // trigger opcodes the name and argument do not tell
	Widths, Bits, CtrlByRunType, Unlettered int
}

type vgLowerer struct {
	spec    *vgFlagSpec // the flag spec of the parameter value being lowered
	pool    map[string]int64
	trigOps map[string]string // name(arg -> opcode, for names one opcode has
	// name(arg -> the opcodes that share it and pack flags, told apart by the flags (IsAsserted's)
	trigFlagOps map[string][]string
	ctrlOps     map[string]string // controller name -> Run type
	st          *vgLowerStats
}

func newVgLowerer(pool []string) *vgLowerer {
	l := &vgLowerer{pool: map[string]int64{}, trigOps: map[string]string{}, ctrlOps: map[string]string{},
		trigFlagOps: map[string][]string{}, st: &vgLowerStats{OpByProvenance: map[string]int{}}}
	for i, s := range pool {
		l.pool[s] = int64(i)
	}
	for op, t := range vgTrigNames {
		if !t.shared {
			l.trigOps[t.name+"("+t.arg] = op
		} else if _, ok := vgTrigFlagValues[op]; ok {
			l.trigFlagOps[t.name+"("+t.arg] = append(l.trigFlagOps[t.name+"("+t.arg], op)
		}
	}
	for typ, n := range vgCtrlNames {
		l.ctrlOps[n] = typ
	}
	for typ, byV := range vgCtrlShared {
		for _, n := range byV {
			l.ctrlOps[n] = typ
		}
	}
	return l
}

var vgKindOps = func() map[string]string {
	m := map[string]string{}
	for op, k := range vgOperatorKinds {
		m[k] = op
	}
	for op, k := range vgShapeKinds {
		m[k] = op
	}
	for op, k := range vgVarKinds {
		m[k] = op
	}
	return m
}()

var vgFormOps = map[string]string{"[]": "range_ii", "[)": "range_ie", "(]": "range_ei", "()": "range_ee"}

func (l *vgLowerer) node(x *ir.Node) (*vgNode, error) {
	if x == nil {
		return nil, nil
	}
	l.st.Nodes++
	// a trigger's opcode first: a flag literal in its last argument is lowered with the opcode's spec
	var trigOp string
	var byProvenance, hasTF bool
	var tf vgTrigFlag
	if x.Kind == "Trigger" {
		var err error
		if trigOp, byProvenance, err = l.trigOp(x); err != nil {
			return nil, err
		}
		tf, hasTF = vgTrigFlagValues[trigOp]
	}
	var args []*vgNode
	for i, k := range x.Kids {
		saved := l.spec
		if hasTF && tf.literal && i == len(x.Kids)-1 {
			l.spec = &tf.spec
		}
		a, err := l.node(k)
		l.spec = saved
		if err != nil {
			return nil, err
		}
		args = append(args, a)
	}
	var n *vgNode
	switch x.Kind {
	case "Flags":
		if l.spec == nil {
			return nil, fmt.Errorf("flags %v outside a flag parameter", x.Flags)
		}
		v, err := vgPackFlags(*l.spec, x.Flags)
		if err != nil {
			return nil, err
		}
		if x.Form == "~" {
			v = ^v
		}
		op := vgIntWidth(v)
		if x.From != nil && x.From.Width != "" {
			op = x.From.Width
			l.st.Widths++
		}
		n = &vgNode{Op: op, Imm: []int64{v}}
	case "Int":
		op := vgIntWidth(x.Int)
		if x.From != nil && x.From.Width != "" {
			op = x.From.Width
			l.st.Widths++
		}
		n = &vgNode{Op: op, Imm: []int64{x.Int}}
	case "Float":
		if x.Float == nil {
			return nil, fmt.Errorf("Float literal without a value")
		}
		n = &vgNode{Op: "float", Imm: []int64{int64(math.Float32bits(float32(*x.Float)))}}
	case "Undefined":
		bits := vgCanonNaN
		if x.From != nil && x.From.Bits != nil {
			bits = *x.From.Bits
			l.st.Bits++
		}
		n = &vgNode{Op: "float", Imm: []int64{int64(bits)}}
	case "Range":
		n = &vgNode{Op: vgFormOps[x.Form], Args: args}
	case "Assign":
		n = &vgNode{Op: "st_" + vgKindOps[x.Name], Args: args}
	case "Redirect":
		if !vgRedirects[x.Name] {
			return nil, fmt.Errorf("no redirect %q", x.Name)
		}
		body, err := l.node(x.Body)
		if err != nil {
			return nil, err
		}
		n = &vgNode{Op: x.Name, Args: args, Body: body}
	case "Trigger":
		l.st.Triggers++
		op := trigOp
		if byProvenance {
			l.st.OpByProvenance[x.Name+"("+x.Arg+")"]++
		}
		n = &vgNode{Op: op, Args: args}
		ti, ii := 0, 0
		for _, k := range vgImmKinds(op) {
			if k == "str" {
				if ti >= len(x.Text) {
					return nil, fmt.Errorf("%s: too few texts", op)
				}
				idx, ok := l.pool[string(x.Text[ti])]
				if !ok {
					return nil, fmt.Errorf("%s: %q is not in the string pool", op, x.Text[ti])
				}
				for len(n.Str) < len(n.Imm) {
					n.Str = append(n.Str, nil)
				}
				n.Imm = append(n.Imm, idx)
				n.Str = append(n.Str, vgText(x.Text[ti]))
				ti++
			} else if hasTF && !tf.literal && ii >= len(x.Imm) {
				// the packed flag immediate, from its names
				v, err := vgPackFlags(tf.spec, x.Flags)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", op, err)
				}
				n.Imm = append(n.Imm, v>>tf.shift)
			} else {
				if ii >= len(x.Imm) {
					return nil, fmt.Errorf("%s: too few immediates", op)
				}
				n.Imm = append(n.Imm, x.Imm[ii])
				ii++
			}
		}
	default:
		op, ok := vgKindOps[x.Kind]
		if !ok {
			return nil, fmt.Errorf("no node kind %q", x.Kind)
		}
		n = &vgNode{Op: op, Args: args}
		if vgShapeKinds[op] != "" && x.From != nil {
			n.J = x.From.J
		}
	}
	if x.From != nil && x.From.Jump != "" {
		n = &vgNode{Op: "jmp", J: []string{x.From.Jump}, Args: []*vgNode{n}}
	}
	return n, nil
}

func (l *vgLowerer) params(typ string, ps []ir.Param) ([]vgParam, error) {
	var out []vgParam
	for _, p := range ps {
		id, ok := vgParamID(typ, p.Name)
		if !ok {
			return nil, fmt.Errorf("%s has no parameter %s", typ, p.Name)
		}
		vp := vgParam{ID: id, Name: p.Name, Key: p.Key, Line: p.Line}
		spec, flagged := vgFlagValues[vgConstOf(typ, id)]
		flagAt := -1
		if flagged {
			flagAt = vgFlagIndex(spec, len(p.Values))
		}
		for k, v := range p.Values {
			l.spec = nil
			if k == flagAt {
				l.spec = &spec
			}
			if v.Text != nil {
				t := vgText(*v.Text)
				vp.Values = append(vp.Values, vgValue{Text: &t})
				continue
			}
			e, err := l.node(v.Expr)
			l.spec = nil
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", typ, p.Name, err)
			}
			vp.Values = append(vp.Values, vgValue{Expr: e})
		}
		out = append(out, vp)
	}
	return out, nil
}

// vgParamID is the reverse of vgParamName and vgIRParamName.
func vgParamID(typ, name string) (byte, bool) {
	if i := strings.Index(name, "."); i > 0 {
		for t := typ; t != ""; t = vgBase[t] {
			if strings.ToLower(t) == name[:i] {
				for id, n := range vgParams[t] {
					if n == name[i+1:] {
						return id, true
					}
				}
			}
		}
		return 0, false
	}
	for t := typ; t != ""; t = vgBase[t] {
		var found []byte
		for id, n := range vgParams[t] {
			if n == name {
				found = append(found, id)
			}
		}
		if len(found) == 1 {
			return found[0], true
		}
		if len(found) > 1 {
			return 0, false
		}
	}
	if strings.HasPrefix(name, "p") {
		if v, err := strconv.Atoi(name[1:]); err == nil && v >= 0 && v < 256 {
			return byte(v), true
		}
	}
	return 0, false
}

func (l *vgLowerer) block(b ir.Block) (vgBlock, error) {
	t, err := l.node(b.Trigger)
	return vgBlock{Persistent: b.Persistent, PersistentIndex: b.PersistentIndex, IgnoreHitPause: b.IgnoreHitPause,
		CtrlsIgnoreHitPause: b.CtrlsIgnoreHitPause, Trigger: t}, err
}

func (l *vgLowerer) character(ch *ir.Character) (*vgCharacter, error) {
	out := &vgCharacter{Def: ch.Def, Name: ch.Name, Author: ch.Author, PaletteExists: ch.PaletteExists,
		MugenVersion: ch.MugenVersion, IkemenVersion: ch.IkemenVersion}
	letter := func(field, l2 string, s *ir.State) (int32, error) {
		if s.From != nil {
			if v, ok := s.From.Unlettered[field]; ok {
				l.st.Unlettered++
				return v, nil
			}
		}
		for v, x := range vgStateLetters[field] {
			if x == l2 {
				return int32(v), nil
			}
		}
		return 0, fmt.Errorf("state %d: no %s %q", s.No, field, l2)
	}
	for k := range ch.States {
		s := &ch.States[k]
		vs := vgState{No: s.No, Counters: s.Counters}
		if s.From != nil {
			vs.PlayerNo, vs.NumVars = s.From.PlayerNo, s.From.NumVars
		}
		var err error
		if vs.StateType, err = letter("statetype", s.StateType, s); err != nil {
			return nil, err
		}
		if vs.MoveType, err = letter("movetype", s.MoveType, s); err != nil {
			return nil, err
		}
		if vs.Physics, err = letter("physics", s.Physics, s); err != nil {
			return nil, err
		}
		if vs.Def, err = l.params("stateDef", s.Def); err != nil {
			return nil, fmt.Errorf("state %d statedef: %w", s.No, err)
		}
		if vs.Block, err = l.block(s.Block); err != nil {
			return nil, err
		}
		for _, c := range s.Controllers {
			b, err := l.block(c.Block)
			if err != nil {
				return nil, err
			}
			vc := vgCtrl{vgBlock: b, Type: "null", File: c.File, Line: c.Line}
			if c.Type != "null" {
				typ, ok := l.ctrlOps[c.Type]
				if !ok {
					typ = c.From // IKEMEN GO's controllers no name tells apart
					l.st.CtrlByRunType++
				}
				vc.Type = typ
				if vc.Params, err = l.params(typ, c.Params); err != nil {
					return nil, fmt.Errorf("state %d %s:%d: %w", s.No, c.File, c.Line, err)
				}
			}
			vs.Controllers = append(vs.Controllers, vc)
		}
		out.States = append(out.States, vs)
	}
	var err error
	if out.Commands, err = vgLowerCommands(ch.Commands); err != nil {
		return nil, err
	}
	return out, nil
}

// vgIRRoundTrip lifts the decoded character to the IR, writes it as JSON and reads it back, lowers that, and compares
// the result with the compiled bytes, as the decoder's own round trip does. It returns the IR's JSON.
func vgIRRoundTrip(states map[int32]StateBytecode, cl *CommandList, pool []string, ch *vgCharacter, consts *ir.Constants) ([]byte, *vgLowerStats, []string, int, error) {
	lifted, err := vgLiftCharacter(ch)
	if err != nil {
		return nil, nil, nil, 0, fmt.Errorf("lift: %w", err)
	}
	lifted.Constants = consts
	js, err := json.Marshal(lifted)
	if err != nil {
		return nil, nil, nil, 0, fmt.Errorf("ir json: %w", err)
	}
	irc := &ir.Character{}
	if err := json.Unmarshal(js, irc); err != nil {
		return nil, nil, nil, 0, fmt.Errorf("ir json: %w", err)
	}
	l := newVgLowerer(pool)
	low, err := l.character(irc)
	if err != nil {
		return js, l.st, nil, 0, fmt.Errorf("lower: %w", err)
	}
	low.StringPool = ch.StringPool
	diffs, n := vgRoundTrip(states, cl, pool, low)
	return js, l.st, diffs, n, nil
}

func (st *vgLowerStats) String() string {
	var ops []string
	for k, n := range st.OpByProvenance {
		ops = append(ops, fmt.Sprintf("%s %d", k, n))
	}
	sort.Strings(ops)
	return fmt.Sprintf("ir: flags named=%d left packed=%d not literal=%d; trigger flags named=%d left packed=%d; nodes=%d triggers=%d; "+
		"from provenance: trigger opcodes %d (%s), literal widths %d, NaN bits %d, "+
		"controller run types %d, unlettered state fields %d", vgFlagCount.Named, vgFlagCount.Left, vgFlagCount.NotLiteral,
		vgFlagCount.TrigNamed, vgFlagCount.TrigLeft,
		st.Nodes, st.Triggers, len(ops), strings.Join(ops, ", "),
		st.Widths, st.Bits, st.CtrlByRunType, st.Unlettered)
}

// trigOp gives a trigger's opcode: by its name and argument, else, among the opcodes that share them and pack flags,
// the one whose spec has every flag it names (IsAsserted's character and match flags), else by provenance.
func (l *vgLowerer) trigOp(x *ir.Node) (op string, byProvenance bool, err error) {
	key := x.Name + "(" + x.Arg
	if op, ok := l.trigOps[key]; ok {
		return op, false, nil
	}
	flags := x.Flags
	if len(flags) == 0 && len(x.Kids) > 0 && x.Kids[len(x.Kids)-1].Kind == "Flags" {
		flags = x.Kids[len(x.Kids)-1].Flags
	}
	for _, op := range l.trigFlagOps[key] {
		if _, err := vgPackFlags(vgTrigFlagValues[op].spec, flags); err == nil && len(flags) > 0 {
			return op, false, nil
		}
	}
	if x.From == nil || x.From.Op == "" {
		return "", false, fmt.Errorf("trigger %s(%s): no opcode", x.Name, x.Arg)
	}
	return x.From.Op, true, nil
}
