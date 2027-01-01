//go:build go1.22

package cns

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// The compiled form of a character's states, as IKEMEN GO's compiler emitted it: what the Godot runtime's interpreter
// (runtimes/godot/vibugen_runtime/vm) and the expression driver (oracle/exprs) run. The bytes are the compiler's own,
// not lowered from the IR; the IR's round trip shows the two equal.

type vgBCBlock struct {
	Persistent          int32    `json:"persistent"`
	PersistentIndex     int32    `json:"persistent_index"`
	IgnoreHitPause      int32    `json:"ignorehitpause"`
	CtrlsIgnoreHitPause bool     `json:"ctrls_ignorehitpause"`
	Trigger             string   `json:"trigger,omitempty"` // base64; empty: no trigger
	TriggerOps          []string `json:"trigger_ops,omitempty"`
}

type vgBCCtrl struct {
	vgBCBlock
	Type     string     `json:"type"`   // IKEMEN GO's Go type for the controller (varSet, velSet, ...), or "null"
	Name     string     `json:"name"`   // the controller's name, as the IR gives it
	Params   string     `json:"params"` // base64 of the packed parameter list: id, count, each value's length and bytes
	ParamOps [][]string `json:"param_ops"`
	File     string     `json:"file"` // the source file's name, without its folder
	Line     int        `json:"line"`
}

type vgBCState struct {
	No          int32      `json:"no"`
	StateType   string     `json:"statetype"`
	MoveType    string     `json:"movetype"`
	Physics     string     `json:"physics"`
	Counters    int        `json:"persist_counters"`
	Statedef    string     `json:"statedef"` // base64 of the Statedef's packed parameter list
	StatedefOps [][]string `json:"statedef_ops"`
	Block       vgBCBlock  `json:"block"`
	Controllers []vgBCCtrl `json:"controllers"`
	Origin      string     `json:"origin"`
	File        string     `json:"file"` // the source file's name, without its folder
}

type vgBCChar struct {
	MugenVersion  [2]uint16   `json:"mugenversion"` // with ikemenversion, which bit order pow takes (BytecodeExp.pow)
	IkemenVersion [3]uint16   `json:"ikemenversion"`
	Pool          []string    `json:"pool"` // each text as vgCodePoints gives it
	States        []vgBCState `json:"states"`
}

// vgCodePoints is a text as the Godot runtime holds it: UTF-8 as it is, and a byte that is no part of any as the character of its value, which
// JSON can hold. The generated code's literals and the commands' resource write the same (backend-godot/literal.go's quoted).
func vgCodePoints(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			r = rune(s[i])
		}
		b.WriteRune(r)
		i += size
	}
	return b.String()
}

// vgNodeOps lists the operations of a decoded tree, each once, sorted: opcode names, and the lifter's names for the
// shapes it reads as one (cond, and_then, ...).
func vgNodeOps(n *vgNode) []string {
	seen := map[string]bool{}
	var walk func(*vgNode)
	walk = func(x *vgNode) {
		if x == nil {
			return
		}
		seen[x.Op] = true
		for _, a := range x.Args {
			walk(a)
		}
		walk(x.Body)
	}
	walk(n)
	var out []string
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func vgParamOps(ps []vgParam) [][]string {
	var out [][]string
	for _, p := range ps {
		for _, v := range p.Values {
			if v.Expr != nil {
				out = append(out, vgNodeOps(v.Expr))
			} else {
				out = append(out, nil)
			}
		}
	}
	return out
}

func vgLetter(field string, v int32) string {
	if l, ok := vgStateLetters[field][int64(v)]; ok {
		return l
	}
	return "U"
}

func vgBCBlockOf(bl *StateBlock, b vgBlock) vgBCBlock {
	out := vgBCBlock{Persistent: bl.persistent, PersistentIndex: bl.persistentIndex, IgnoreHitPause: bl.ignorehitpause,
		CtrlsIgnoreHitPause: bl.ctrlsIgnorehitpause}
	if len(bl.trigger) > 0 {
		out.Trigger = base64.StdEncoding.EncodeToString(vgBytes(bl.trigger))
		out.TriggerOps = vgNodeOps(b.Trigger)
	}
	return out
}

// vgBytecode writes the compiled states of the decoded character ch as JSON, from the compiler's states.
func vgBytecode(states map[int32]StateBytecode, pool []string, ch *vgCharacter) ([]byte, error) {
	out := vgBCChar{MugenVersion: ch.MugenVersion, IkemenVersion: ch.IkemenVersion, Pool: make([]string, 0, len(pool))}
	for _, text := range pool {
		out.Pool = append(out.Pool, vgCodePoints(text))
	}
	for k := range ch.States {
		s := &ch.States[k]
		sb, ok := states[s.No]
		if !ok {
			return nil, fmt.Errorf("bytecode: state %d not compiled", s.No)
		}
		_, def, _ := vgRaw(sb.stateDef)
		bs := vgBCState{No: s.No, StateType: vgLetter("statetype", s.StateType), MoveType: vgLetter("movetype", s.MoveType),
			Physics: vgLetter("physics", s.Physics), Counters: s.Counters,
			Statedef: base64.StdEncoding.EncodeToString(def), StatedefOps: vgParamOps(s.Def),
			Block: vgBCBlockOf(&sb.block, s.Block), Origin: vgOrigin(s.File), File: filepath.Base(s.File)}
		if len(sb.block.ctrls) != len(s.Controllers) {
			return nil, fmt.Errorf("bytecode: state %d has %d blocks and %d decoded controllers", s.No,
				len(sb.block.ctrls), len(s.Controllers))
		}
		for j, sc := range sb.block.ctrls {
			bl := sc.(StateBlock)
			c := &s.Controllers[j]
			bc := vgBCCtrl{vgBCBlock: vgBCBlockOf(&bl, c.vgBlock), Type: c.Type, Name: "Null", File: filepath.Base(c.File), Line: c.Line,
				ParamOps: vgParamOps(c.Params)}
			if c.Type != "null" {
				bc.Name = vgCtrlName(c)
			}
			if len(bl.ctrls) == 1 {
				_, raw, _ := vgRaw(bl.ctrls[0])
				bc.Params = base64.StdEncoding.EncodeToString(raw)
			}
			bs.Controllers = append(bs.Controllers, bc)
		}
		out.States = append(out.States, bs)
	}
	return json.Marshal(out)
}

// Opcodes gives IKEMEN GO's opcodes, by family ("" for the top level, else "const", "ex", "ex2", "ex3" or "st", the
// members that follow the family's prefix opcode) and byte value, with their names: the table the Godot runtime's
// interpreter dispatches on.
func Opcodes() map[string]map[byte]string {
	out := map[string]map[byte]string{}
	for fam, ops := range vgOps {
		m := map[byte]string{}
		for oc, eff := range ops {
			m[byte(oc)] = eff.name
		}
		out[fam] = m
	}
	return out
}

// ParamIDs gives the ids IKEMEN GO's compiler stores a controller's parameters under, by parameter name, for the
// controller's Go type (varSet, velSet, changeState, stateDef, ...), its base type's included.
func ParamIDs(goType string) map[string]byte {
	out := map[string]byte{}
	for t := goType; t != ""; t = vgBase[t] {
		for id, name := range vgParams[t] {
			if _, ok := out[name]; !ok {
				out[name] = id
			}
		}
	}
	return out
}

// TriggerOp is a trigger one opcode evaluates: its name and argument as the IR gives them, and whether the name is one
// of MUGEN's.
type TriggerOp struct {
	Name, Arg string
	MUGEN     bool
}

// OpcodeTrigger gives the trigger the opcode of that name (Opcodes) evaluates; ok is false for the grammar's own, a
// redirect and a jump.
func OpcodeTrigger(op string) (t TriggerOp, ok bool) {
	if n, ok := vgTrigNames[op]; ok {
		return TriggerOp{n.name, n.arg, n.mugen}, true
	}
	if k, ok := vgVarKinds[op]; ok {
		return TriggerOp{k, "", true}, true
	}
	if op == "ifelse" {
		return TriggerOp{"IfElse", "", true}, true
	}
	return TriggerOp{}, false
}
