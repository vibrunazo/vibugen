//go:build go1.22

// Package ir is vibugen's intermediate representation of a MUGEN character: what the frontend hands every backend
// (docs/ir-spec.md). Names are vibugen's and MUGEN's. IKEMEN GO's opcodes, packed values and pool indexes appear
// only as provenance, in From, where the IR drops something the frontend's check needs to rebuild the bytes.
package ir

import (
	"encoding/base64"
	"encoding/json"
	"math"
	"unicode/utf8"
)

// Character is one compiled character.
type Character struct {
	Def string `json:"def"`
	// The .def's [Info] name, as Char.load reads it (char.go 3837, its quotes removed); P2Name compares it, lowercased
	Name string `json:"name,omitempty"`
	// Its [Info] author, as Char.load reads it (char.go 3846); AuthorName compares it, lowercased
	Author string `json:"author,omitempty"`
	// For palette number n+1, whether the character has it, as Char.loadPalettes leaves it (char.go 4440-4497): the
	// SFF's palettes and the .def's palette files; the palette a match asks for falls back on it (char.go 4530-4551)
	PaletteExists []bool    `json:"palette_exists,omitempty"`
	MugenVersion  [2]uint16 `json:"mugenversion"`
	IkemenVersion [3]uint16 `json:"ikemenversion"`
	States        []State   `json:"states"`
	// The [Command] sections of the command file and of the configuration's common command files, grouped by name in
	// the order each name first appears, as the compiler's command list holds them.
	Commands []Command `json:"commands"`
	// The [Defaults] and [Remap] sections of the command file and of the configuration's common command files, in
	// the order the compiler read them. Their effect is in each Command already; they are here for their source.
	CommandSettings []CommandSettings `json:"command_settings,omitempty"`
	// The character's constants, as the loaded character holds them (ir-spec.md section 2).
	Constants *Constants `json:"constants,omitempty"`
}

// CommandSettings is a [Defaults] or [Remap] section as written: the compiler applies the first of each kind only.
type CommandSettings struct {
	Kind    string       `json:"kind"` // "defaults" or "remap"
	Applied bool         `json:"applied"`
	File    string       `json:"file"`
	Line    int          `json:"line"`
	Origin  string       `json:"origin"` // as State.Origin
	Source  []SourceLine `json:"source,omitempty"`
}

// Constants are a character's constants as IKEMEN GO's Char.load leaves them: the engine's defaults, scaled to the
// character's localcoord, then the character's own [Data], [Size], [Velocity] and [Movement] as written, and the
// constants table. const() multiplies a scaled value by the owner's scale over the reader's when it reads it, which
// depends on the reader and the game's width: the IR does not apply it.
type Constants struct {
	Localcoord [2]int32 `json:"localcoord"` // the .def's [Info] localcoord, 320, 240 when it gives none
	// Each value const(name) reads from the character, without the read-time factor, by name.
	Values []Constant `json:"values"`
	// The constants table: the engine's defaults, the configuration's common constant files, then the character's
	// [Constants]. A const(name) with no opcode of its own reads it, and the compiler is given it.
	Table map[string]F32 `json:"table"`
	// The cns file the sections were read from, as found, and the sections Char.load applied (the first [Data],
	// [Size], [Velocity], [Movement] and [Constants]) with their key lines: for the scope check.
	File     string            `json:"file,omitempty"`
	Sections []ConstantSection `json:"sections,omitempty"`
}

// ConstantSection is one section of the cns file that Char.load applied, as written.
type ConstantSection struct {
	Name   string       `json:"name"` // data, size, velocity, movement or constants, without a language prefix
	Line   int          `json:"line"`
	Source []SourceLine `json:"source,omitempty"`
}

// Constant is one value const(name) reads: an int or a float, as the opcode pushes it.
type Constant struct {
	Name   string `json:"name"`
	Int    *int32 `json:"int,omitempty"`
	Float  *F32   `json:"float,omitempty"`
	Scaled bool   `json:"scaled,omitempty"` // const() multiplies it by (320 / the owner's localcoord) / the reader's localscl
}

// Command is one [Command] section as the compiler leaves it: its times after the [Defaults], its buttons after the
// [Remap], its repeated directions expanded and, for a MUGEN character, IKEMEN GO's compatibility rewrite applied
// (ir-spec.md section 10). Commands that share a name are one command with several ways to do it.
type Command struct {
	Name Text `json:"name"`
	// The file and line of its [Command] header, whose the file is ("character" or "configuration", as State.Origin),
	// and the section's key lines: a key is written if it has one.
	File   string       `json:"file"`
	Line   int          `json:"line"`
	Origin string       `json:"origin"`
	Source []SourceLine `json:"source,omitempty"`
	// None for an empty command
	Steps      []CommandStep `json:"steps,omitempty"`
	Time       int32         `json:"time"`
	BufferTime int32         `json:"buffer.time"`
	// IKEMEN GO's own settings; a command that does not write them has the [Defaults]' or IKEMEN GO's
	StepTime       int32 `json:"steptime"`
	AutoGreater    bool  `json:"autogreater"`
	BufferHitpause bool  `json:"buffer.hitpause"`
	BufferPauseEnd bool  `json:"buffer.pauseend"`
	BufferShared   bool  `json:"buffer.shared"`
}

// CommandStep is one comma-separated part of a command: keys pressed together ("+"), or any one of them ("|", IKEMEN
// GO's). A step can be left without keys by a symbol the compiler tolerated.
type CommandStep struct {
	Keys       []CommandKey `json:"keys,omitempty"`
	Greater    bool         `json:"greater,omitempty"` // ">": nothing else pressed or released since the step before
	Or         bool         `json:"or,omitempty"`
	IkemenOnly bool         `json:"ikemen_only,omitempty"`
}

// CommandKey is one symbol of a step: a direction (U, D, B, F, UB, UF, DB, DF) or a button (a, b, c, x, y, z, s), or
// one of IKEMEN GO's own (L, R, UL, UR, DL, DR, N; d, w, m).
type CommandKey struct {
	Key     string `json:"key"`
	Hold    bool   `json:"hold,omitempty"`     // "/"
	Release bool   `json:"release,omitempty"`  // "~"
	FourWay bool   `json:"four_way,omitempty"` // "$"
	// The ticks a key must be held before it is released: "~30a". IKEMEN GO also reads a time after "/".
	Charge     int32 `json:"charge,omitempty"`
	IkemenOnly bool  `json:"ikemen_only,omitempty"`
}

// State is one [Statedef] and its controllers.
type State struct {
	No int32 `json:"no"`
	// The letters written for them: S, C, A, L, U; I, A, H, U; S, C, A, N, U.
	StateType string `json:"statetype"`
	MoveType  string `json:"movetype"`
	Physics   string `json:"physics"`
	// The file and line of its [Statedef] header (the last, for a negative state more than one file adds to), and
	// whose the file is: "character" (named by the character's .def), "configuration" (named by the engine's
	// configuration) or "overlay" (the run's stand-in for the character's stcommon).
	File   string `json:"file"`
	Line   int    `json:"line"`
	Header Text   `json:"header,omitempty"` // the [Statedef] header line, trimmed as IKEMEN GO reads it
	Origin string `json:"origin"`
	// How many persist counters the state has; each controller indexes one.
	Counters    int          `json:"persist_counters"`
	Def         []Param      `json:"statedef"`
	DefSource   []SourceLine `json:"statedef_source,omitempty"`
	Block       Block        `json:"block"`
	Controllers []Controller `json:"controllers"`
	From        *StateFrom   `json:"from,omitempty"`
}

// StateFrom is what a state keeps of IKEMEN GO's compiled form: the player slot it was compiled for, its count of
// local variables (ZSS), and the packed value of a field whose letter is not known.
type StateFrom struct {
	PlayerNo   int              `json:"playerno"`
	NumVars    int32            `json:"numvars,omitempty"`
	Unlettered map[string]int32 `json:"unlettered,omitempty"`
}

// Block is what a controller's section, or a state, holds besides its controller.
type Block struct {
	Persistent          int32 `json:"persistent"`
	PersistentIndex     int32 `json:"persistent_index"`
	IgnoreHitPause      int32 `json:"ignorehitpause"`
	CtrlsIgnoreHitPause bool  `json:"ctrls_ignorehitpause"`
	Trigger             *Node `json:"trigger"`
}

// Controller is one [State] section.
type Controller struct {
	Block
	// The controller's name: MUGEN's for one MUGEN documents, IKEMEN GO's otherwise, "null" for type = null.
	Type       string       `json:"type"`
	IkemenOnly bool         `json:"ikemen_only,omitempty"`
	File       string       `json:"file"`
	Line       int          `json:"line"`
	Header     Text         `json:"header,omitempty"` // the [State] header line, trimmed as IKEMEN GO reads it
	Origin     string       `json:"origin"`           // whose its file is, as State.Origin
	Params     []Param      `json:"params"`
	Source     []SourceLine `json:"source,omitempty"`
	From       string       `json:"from,omitempty"` // IKEMEN GO's Run type
}

// Param is one stored parameter, in stored order: the order its Run function evaluates them.
type Param struct {
	Name   string  `json:"name"`
	Values []Value `json:"values"`
	// The key it was read from and the key's line. Empty when the compiler stored the value itself: not written.
	Key  string `json:"key,omitempty"`
	Line int    `json:"line,omitempty"`
	// Other keys its reader read and stored with it (trans: alpha), as the section wrote them.
	Also []KeyLine `json:"also,omitempty"`
}

// KeyLine is a key and the line that wrote it.
type KeyLine struct {
	Key  string `json:"key"`
	Line int    `json:"line"`
}

// Written says whether the source wrote the parameter.
func (p Param) Written() bool { return p.Key != "" }

// Value is an expression, or raw text for the parameters IKEMEN GO stores as text.
type Value struct {
	Expr *Node `json:"expr,omitempty"`
	Text *Text `json:"text,omitempty"`
}

// SourceLine is one key line of a section.
type SourceLine struct {
	Key  string `json:"key"`
	Line int    `json:"line"`
	Text Text   `json:"text"`
	Kept bool   `json:"kept"`
	Read bool   `json:"read"`
}

// Node is one node of an expression. Kinds (ir-spec.md section 5):
//
//	Int, Float, Undefined                    literals (Int, Float)
//	Flags                                    a packed flag value, by the names of what it is made of (Flags)
//	Var, FVar, SysVar, SysFVar (index)       a variable
//	Assign (index, value)                    := on the variable named by Name
//	Neg, BitNot, Not (x)                     unary -, ~, !
//	Add, Sub, Mul, Div, Mod, Pow             arithmetic (left, right)
//	Eq, Ne, Lt, Le, Gt, Ge                   comparisons (left, right)
//	BitAnd, BitOr, BitXor                    bitwise (left, right)
//	And, Or, Xor                             logical, both sides evaluated (left, right)
//	Range (value, low, high)                 Form is [], [), (] or ()
//	IfElse (c, a, b)                         all three evaluated
//	Cond (c, a, b)                           only the chosen branch evaluated
//	AndThen, OrElse (left, right)            stop early; the value is the deciding operand
//	UndefinedGuard (value, comparison)       an undefined value skips the comparison; Hole is the value inside it
//	Discard (x, y)                           x is evaluated and dropped, then y
//	Trigger (arguments)                      Name and Arg; Text and Imm are its immediates
//	Redirect (id arguments), Body            the term Body in the entity Name names (enemy, helper, ...)
//	InCaller (x)                             under a redirect: x in the caller, the target still checked
//	RunIn (x...)                             under a redirect: x entirely in the target
//	CallerArgs (x...)                        under a redirect: arguments evaluated in the caller
type Node struct {
	Kind       string   `json:"kind"`
	Name       string   `json:"name,omitempty"`
	Arg        string   `json:"arg,omitempty"`
	Form       string   `json:"form,omitempty"`
	Int        int64    `json:"int,omitempty"`
	Float      *F32     `json:"float,omitempty"` // present on Float, including -0, which omitempty drops on a number
	Text       []Text   `json:"text,omitempty"`
	Flags      []string `json:"flags,omitempty"`
	Imm        []int64  `json:"imm,omitempty"`
	IkemenOnly bool     `json:"ikemen_only,omitempty"`
	Kids       []*Node  `json:"kids,omitempty"`
	Body       *Node    `json:"body,omitempty"`
	From       *From    `json:"from,omitempty"`
}

// From is provenance: the decoder's opcode or shape, and what the IR drops that rebuilding the bytes needs.
type From struct {
	Op    string   `json:"op,omitempty"`
	J     []string `json:"j,omitempty"`     // the forms of a shape's jumps: "8", "end" or "32"
	Jump  string   `json:"jump,omitempty"`  // a jump to the end follows this node, in this form
	Width string   `json:"width,omitempty"` // a literal written wider than its value needs: "int" or "int64"
	Bits  *uint32  `json:"bits,omitempty"`  // an undefined literal's NaN, when it is not IKEMEN GO's usual one
}

// F32 is a float32 that JSON can hold when it is infinite.
type F32 float32

func (f F32) MarshalJSON() ([]byte, error) {
	switch {
	case math.IsInf(float64(f), 1):
		return []byte(`"+inf"`), nil
	case math.IsInf(float64(f), -1):
		return []byte(`"-inf"`), nil
	case f == 0 && math.Signbit(float64(f)):
		return []byte(`-0.0`), nil // Go writes -0, which some JSON readers take for the integer 0
	}
	return json.Marshal(float32(f))
}

func (f *F32) UnmarshalJSON(b []byte) error {
	switch string(b) {
	case `"+inf"`:
		*f = F32(math.Inf(1))
		return nil
	case `"-inf"`:
		*f = F32(math.Inf(-1))
		return nil
	}
	var v float32
	err := json.Unmarshal(b, &v)
	*f = F32(v)
	return err
}

// Text is raw bytes from a source file: a string in JSON when it is valid UTF-8, {"base64": ...} otherwise.
type Text []byte

func (t Text) MarshalJSON() ([]byte, error) {
	if utf8.Valid(t) {
		return json.Marshal(string(t))
	}
	return json.Marshal(map[string]string{"base64": base64.StdEncoding.EncodeToString(t)})
}

func (t *Text) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*t = Text(s)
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
