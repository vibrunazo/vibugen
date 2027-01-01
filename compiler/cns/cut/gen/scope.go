package main

import (
	"encoding/json"
	"fmt"
	"go/format"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ---- MUGEN 1.1's documentation: names only ----

type mugenDocs struct {
	ctrls    map[string]string          // lower-case name -> name as written
	params   map[string]map[string]bool // controller -> its documented parameters
	trigs    map[string]string          // lower-case name -> name as written
	trigArgs map[string]map[string]bool // trigger -> the keyword arguments it lists
	statedef map[string]bool            // the [Statedef] keys (docs/cns.html)
	// the keys of a cns file's [Data], [Size], [Velocity] and [Movement] (readConstKeys)
	constKeys map[string]map[string]bool
	// the keys Char.load reads in those sections (charConstKeys)
	ikemenConstKeys map[string][]string
	flags           map[string][]string // a flag table -> the values MUGEN documents (mugenFlagValues, and AssertSpecial's)
}

var (
	reHref  = regexp.MustCompile(`href="#([a-z0-9.]+)"`)
	reH2    = regexp.MustCompile(`(?s)<h2><a[^>]*>([^<]*)</a></h2>`)
	reParam = regexp.MustCompile(`([A-Za-z][A-Za-z0-9_.]*) = <em>`)
	reSame  = regexp.MustCompile(`^\s*<p>(?:This is the same as|Same as|Like) ([A-Za-z0-9]+)`)
	reArg   = regexp.MustCompile(`<li>([A-Za-z][A-Za-z0-9_.]*):`)
	reWord  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*`)
	reDt    = regexp.MustCompile(`(?s)<dt>(.*?)</dt>`)
	reDtKey = regexp.MustCompile(`^\s*([A-Za-z][A-Za-z0-9_.]*)\s*(?:=|\()`)
	reComp  = regexp.MustCompile(`Arguments:\s*\[component\]\s*([A-Za-z](?:\s*,\s*[A-Za-z])*)`)
	reTag   = regexp.MustCompile(`<[^>]*>`)
)

func sections(path string) [][2]string {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	text := string(b)
	idx := reH2.FindAllStringSubmatchIndex(text, -1)
	var out [][2]string
	for i, m := range idx {
		end := len(text)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		out = append(out, [2]string{text[m[2]:m[3]], text[m[1]:end]})
	}
	return out
}

func readMugen(dir string) *mugenDocs {
	d := &mugenDocs{ctrls: map[string]string{}, params: map[string]map[string]bool{}, trigs: map[string]string{},
		trigArgs: map[string]map[string]bool{}, statedef: map[string]bool{}, flags: map[string][]string{}}
	same := map[string]string{} // "Same as PalFX", "Like ChangeAnim": the parameters are the other controller's
	for _, sec := range sections(filepath.Join(dir, "sctrls.html")) {
		name := reWord.FindString(sec[0])
		if name == "" {
			continue
		}
		k := strings.ToLower(name)
		d.ctrls[k] = name
		d.params[k] = map[string]bool{}
		for _, m := range reParam.FindAllStringSubmatch(sec[1], -1) {
			d.params[k][strings.ToLower(m[1])] = true
		}
		// <dt>size.xscale (float)</dt>, <dt>sinadd = ampl_r, ...</dt>, <dt>value = ... OR value2 = ...</dt>
		for _, m := range reDt.FindAllStringSubmatch(sec[1], -1) {
			for _, part := range strings.Split(reTag.ReplaceAllString(m[1], ""), " OR ") {
				if km := reDtKey.FindStringSubmatch(part); km != nil {
					d.params[k][strings.ToLower(km[1])] = true
				}
			}
		}
		if m := reSame.FindStringSubmatch(sec[1]); m != nil {
			same[k] = strings.ToLower(m[1])
		}
	}
	for k, other := range same {
		for p := range d.params[other] {
			d.params[k][p] = true
		}
	}
	for _, inh := range docInherit {
		for _, p := range inh.params {
			d.params[inh.ctrl][p] = true
		}
		if inh.from != "" {
			for p := range d.params[inh.from] {
				d.params[inh.ctrl][inh.prefix+p] = true
			}
		}
	}
	for _, sec := range sections(filepath.Join(dir, "trigger.html")) {
		name := reWord.FindString(sec[0])
		if name == "" {
			continue
		}
		k := strings.ToLower(name)
		d.trigs[k] = name
		d.trigArgs[k] = map[string]bool{}
		for _, m := range reArg.FindAllStringSubmatch(sec[1], -1) {
			d.trigArgs[k][strings.ToLower(m[1])] = true
		}
		// "Pos [component]" with "Arguments: [component] X, Y"
		if m := reComp.FindStringSubmatch(strings.Join(strings.Fields(reTag.ReplaceAllString(sec[1], " ")), " ")); m != nil {
			for _, a := range strings.Split(m[1], ",") {
				d.trigArgs[k][strings.ToLower(strings.TrimSpace(a))] = true
			}
		}
	}
	for k, name := range trigVariants {
		d.trigs[k] = name
	}
	d.constKeys = readConstKeys(dir)
	// the [Statedef]'s keys: the two lists after "the following basic parameters" (docs/cns.html)
	cns, err := os.ReadFile(filepath.Join(dir, "cns.html"))
	if err != nil {
		panic(err)
	}
	t := string(cns)
	if i := strings.Index(t, "the following basic parameters"); i >= 0 {
		end := strings.Index(t[i:], `<div class="section"`)
		for _, m := range reHref.FindAllStringSubmatch(t[i:i+end], -1) {
			d.statedef[strings.ToLower(m[1])] = true
		}
	}
	// AssertSpecial's flags: the <dt> entries after "The flag name can be one of the following" (docs/sctrls.html)
	for _, sec := range sections(filepath.Join(dir, "sctrls.html")) {
		if strings.ToLower(reWord.FindString(sec[0])) != "assertspecial" {
			continue
		}
		if i := strings.Index(sec[1], "can be one of the following"); i >= 0 {
			for _, m := range reDt.FindAllStringSubmatch(sec[1][i:], -1) {
				w := strings.TrimSpace(reTag.ReplaceAllString(m[1], ""))
				if strings.Contains(w, ":") {
					break
				}
				d.flags["assertSpecial_flag"] = append(d.flags["assertSpecial_flag"], w)
			}
		}
	}
	for k, v := range mugenFlagValues {
		d.flags[k] = v
	}
	return d
}

// mugenTrigFlags: each MUGEN trigger's flag opcode -> the values docs/trigger.html gives it, by IKEMEN GO's names: a
// flag table's documented values (StateType's S, C, A, L and MoveType's A, I, H are the [Statedef]'s; HitDefAttr's
// string is HitDef's attr), or its own (TeamMode's single, simul, turns).
var mugenTrigFlags = map[string]struct {
	table  string
	values []string
}{
	"statetype":  {table: "stateTypeSet_statetype"},
	"movetype":   {table: "stateTypeSet_movetype"},
	"hitdefattr": {table: "hitDef_attr"},
	"teammode":   {values: []string{"Single", "Simul", "Turns"}},
}

// mugenFlagValues: for each flag table of a parameter MUGEN documents, the values its documentation gives (docs/sctrls.html,
// names only), by IKEMEN GO's name for each: M is H and L; "+" and "-" are PLS and MNS; add1 and addalpha read as add.
// AssertSpecial's are read from the documentation itself.
var mugenFlagValues = map[string][]string{
	"hitDef_attr":               {"S", "C", "A", "NA", "SA", "HA", "NT", "ST", "HT", "NP", "SP", "HP"}, // HitDef, attr
	"hitBy_attr":                {"S", "C", "A", "NA", "SA", "HA", "NT", "ST", "HT", "NP", "SP", "HP"}, // "a standard hit attribute string"
	"hitOverride_attr":          {"S", "C", "A", "NA", "SA", "HA", "NT", "ST", "HT", "NP", "SP", "HP"},
	"reversalDef_reversal_attr": {"S", "C", "A", "NA", "SA", "HA", "NT", "ST", "HT", "NP", "SP", "HP"},
	"hitDef_hitflag":            {"H", "L", "A", "F", "D", "PLS", "MNS"},
	"hitDef_guardflag":          {"H", "L", "A"},
	"hitDef_ground_type":        {"High", "Low", "Trip", "None"},
	"hitDef_air_type":           {"High", "Low", "Trip", "None"},
	"hitDef_animtype":           {"Light", "Medium", "Hard", "Back", "Up", "Diagup"},
	"hitDef_air_animtype":       {"Light", "Medium", "Hard", "Back", "Up", "Diagup"},
	"hitDef_fall_animtype":      {"Light", "Medium", "Hard", "Back", "Up", "Diagup"},
	"hitDef_priority":           {"Hit", "Miss", "Dodge"},
	"explod_postype":            {"P1", "P2", "Front", "Back", "Left", "Right"},
	"helper_postype":            {"P1", "P2", "Front", "Back", "Left", "Right"},
	"projectile_postype":        {"P1", "P2", "Front", "Back", "Left", "Right"},
	"explod_space":              {"screen", "stage"},
	"explod_trans":              {"default", "none", "add", "sub"}, // Trans's values
	"trans_trans":               {"default", "none", "add", "sub"},
	"afterImage_trans":          {"none", "add", "sub"},
	"bindToTarget_pos":          {"F", "M", "H"}, // Foot, Mid, Head
	"stateTypeSet_statetype":    {"S", "C", "A", "L"},
	"stateTypeSet_movetype":     {"I", "A", "H"},
	"stateTypeSet_physics":      {"S", "C", "A", "N"},
}

// ---- writing ----

const ikemenNotice = "IKEMEN GO's names and code text, under its MIT licence"

func writeSpec(s *source, mugenDir, repo string, decoded []string) bool {
	toks := readTokens(s)
	types := readPushTypes(s)
	ctrls := readControllers(s)
	ct := readConsts(s.dir)
	flags := attachFlags(s, ct, ctrls)
	specs := flagSpecs(s, ct, ctrls, flags)
	tflags := trigFlags(s, ct, specs)
	fmt.Print(trigFlagReport(tflags, ct, specs))
	after := storedAfter(s, ctrls)
	if os.Getenv("VG_GEN_AFTER") != "" {
		var ks []string
		for k := range after {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			fmt.Printf("stored after its reader: %s <- %s\n", k, strings.Join(after[k], ", "))
		}
	}
	if os.Getenv("VG_GEN_FLAGS") != "" {
		var ks []string
		for k := range specs {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			var ns []string
			for _, c := range specs[k].Consts {
				ns = append(ns, flagName(c.Name))
			}
			fmt.Printf("flags %s value %d: %s\n", k, specs[k].Index, strings.Join(ns, " "))
		}
	}
	var md *mugenDocs
	var names map[string]trigName
	var ccs []charConst
	if mugenDir != "" {
		md = readMugen(mugenDir)
		md.ikemenConstKeys = charConstKeys(s)
		splitAssertSpecial(md, specs)
		names = nameOpcodes(toks, md, tflags)
		checkSharedTrigFlags(names, tflags) // before anything is written
		ccs = charConsts(s, names)
	}

	// the controller schema, as JSON and as Markdown
	dir := filepath.Join(repo, "compiler", "ir", "schema")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	copyFile(filepath.Join(repo, "compiler", "cns", "LICENCE-IKEMEN-GO.txt"), filepath.Join(dir, "LICENCE-IKEMEN-GO.txt"))
	js, _ := json.MarshalIndent(map[string]any{
		"generated_by":  "compiler/cns/cut/gen from IKEMEN GO v1.0.0 (compiler.go, compiler_functions.go, bytecode.go)",
		"notice":        ikemenNotice + " (LICENCE-IKEMEN-GO.txt beside this file)",
		"controllers":   ctrls,
		"flag_tables":   flags,
		"flag_values":   specs,  // a parameter constant -> where its packed value is, and its flags with their values
		"trigger_flags": tflags, // a trigger opcode whose operand packs flags -> how, and its spec
		"stored_after":  after,  // a parameter constant stored after its reader returns -> the keys that feed it
	}, "", " ")
	write(filepath.Join(dir, "controllers.json"), string(js)+"\n")
	write(filepath.Join(repo, "docs", "controller-schema.md"), schemaMarkdown(ctrls, md, coverage(s, ctrls, md))+flagMarkdown(flags)+flagSpecMarkdown(specs, ctrls)+
		trigFlagMarkdown(tflags, ct, specs)+charConstsMarkdown(ccs))
	fmt.Println(coverage(s, ctrls, md))
	if md != nil {
		_, family := scopeStates(md, ctrls)
		write(filepath.Join(repo, "docs", "scope-table.md"), scopeMarkdown(toks, types, ctrls, md, family)+spellingsMarkdown(names, specs))
	}
	rules := readVersionRules(s, []string{"bytecode.go", "char.go", "system.go", "compiler.go", "compiler_functions.go"})
	others := map[string]int{}
	for _, n := range []string{"stage.go", "fightscreen.go", "motif.go", "script.go"} {
		b, err := os.ReadFile(filepath.Join(s.dir, n))
		if err != nil {
			panic(err)
		}
		t := strings.ToLower(string(b))
		others[n] = strings.Count(t, "mugenver") + strings.Count(t, "ikemenver")
	}
	write(filepath.Join(repo, "docs", "version-rules.md"), versionMarkdown(rules, others))
	if md != nil {
		src, err := format.Source([]byte(namesGo(names, ctrls, md, ctrlDiscriminators(s, ctrls), flags, specs, after, cmdKeys(ct), tflags, ccs)))
		if err != nil {
			panic(err)
		}
		write(filepath.Join(repo, "compiler", "cns", "vg_names.go"), string(src))
	}
	ok := true
	if len(decoded) > 0 {
		ok = checkDecoded(toks, ctrls, decoded, md)
	}
	return ok
}

func write(path, text string) {
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", path)
}

func copyFile(from, to string) {
	in, err := os.Open(from)
	if err != nil {
		panic(err)
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		panic(err)
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		panic(err)
	}
}

func vtName(t string) string {
	return map[string]string{"VT_Int": "int", "VT_Float": "float", "VT_Bool": "bool", "VT_SFalse": "sfalse"}[t]
}

func absent(p ctrlParam) string {
	if p.Run == nil {
		return "no case in Run"
	}
	switch p.Run.DefaultKind {
	case "preamble":
		return "`" + p.Run.Default + "`"
	case "reset", "made":
		return p.Run.DefaultKind + " by `" + p.Run.Default + "`"
	}
	return p.Run.DefaultKind
}

func schemaMarkdown(ctrls []ctrl, md *mugenDocs, cover string) string {
	var b strings.Builder
	nParams, kinds, cond, compiled := 0, map[string]int{}, 0, 0
	for _, c := range ctrls {
		for _, p := range c.Params {
			nParams++
			if p.Via == "compiler" {
				compiled++
			}
			if p.Run == nil {
				kinds["no case in Run"]++
			} else {
				kinds[p.Run.DefaultKind]++
				if p.Run.Conditional {
					cond++
				}
			}
		}
	}
	fmt.Fprintf(&b, "# Controller schema table\n\nGenerated by `compiler/cns/cut/gen` from IKEMEN GO v1.0.0's source (`compiler.go`, "+
		"`compiler_functions.go`, `bytecode.go`). Do not edit it: change the generator. %s "+
		"(`compiler/ir/schema/LICENCE-IKEMEN-GO.txt`). The same table as JSON: `compiler/ir/schema/controllers.json`.\n\n", ikemenNotice)
	b.WriteString("For each controller, in the order IKEMEN GO's compiler lists them:\n" +
		"- its compile function and Run function, with their lines in IKEMEN GO's source;\n" +
		"- what the Run function reads before its loop over the parameters (a redirect, for most);\n" +
		"- each parameter in the order of the compile function's calls. Where the compile function does not branch, that " +
		"is the order it stores them in, which is the order the Run function evaluates them, and not the order of the " +
		"source file (run: a decode in step 3c). Where it branches (a *Cc* row, or a constant in two rows), the rows " +
		"list one branch after the other, and a controller stores the parameters of the branch it takes, in the order " +
		"listed. Checked over the eight benchmark characters: every controller's stored order is a subsequence of " +
		"these rows.\n\n" +
		"Columns:\n" +
		"- **Key**: the key in the source. Empty for a value the compiler stores itself.\n" +
		"- **Stored as**: IKEMEN GO's parameter constant. **Type**: the value type it is compiled to, and how many values.\n" +
		"- **Req**: the compiler fails without it.\n" +
		"- **If absent**: what the Run function has when the key is not written. It reads the Run function's code, not its " +
		"behaviour:\n" +
		"  - a value in code: a variable, or a field, the Run function sets before its loop (with the condition, if it has one);\n" +
		"  - *reset by* or *made by* a call: a field of a struct that a call before the loop resets or makes;\n" +
		"  - *not applied*: the case acts on the entity, or sets nothing the Run function reads later, so nothing happens;\n" +
		"  - *before the loop*: the parameter is read before the loop (a redirect);\n" +
		"  - *unresolved*: the generator cannot follow what the case sets: read the case;\n" +
		"  - *no case in Run*: the Run function's loop has no case for it (another function may read it).\n" +
		"- **Cond**: the Run case evaluates the parameter only under a condition.\n" +
		"- **Cc**: the compile function stores it only under a condition.\n\n")
	fmt.Fprintf(&b, "%d controllers, %d stored parameters (%d stored by the compiler itself). If absent: %d a value in code, "+
		"%d reset, %d made, %d not applied, %d before the loop, %d unresolved, %d with no case in Run. %d evaluated only "+
		"under a condition.\n\n", len(ctrls), nParams, compiled, kinds["preamble"], kinds["reset"], kinds["made"],
		kinds["not applied"], kinds["before the loop"], kinds["unresolved"], kinds["no case in Run"], cond)
	b.WriteString(cover + "\n\n")
	for _, c := range ctrls {
		title := c.Key
		if md != nil && md.ctrls[c.Key] != "" {
			title = md.ctrls[c.Key]
		}
		if c.Key == "statedef" {
			title = "[Statedef]"
		}
		fmt.Fprintf(&b, "## %s\n\n`%s`: compiled by `%s`, run by `%s.Run` %s.", title, c.Key, c.Compile, c.Type, c.Run)
		if len(c.PreLoop) > 0 {
			fmt.Fprintf(&b, " Read before the loop: `%s`.", strings.Join(c.PreLoop, "`, `"))
		}
		if len(c.Before) > 0 {
			fmt.Fprintf(&b, " Before the loop: `%s`.", strings.Join(c.Before, "`, `"))
		}
		if len(c.Unmatched) > 0 {
			fmt.Fprintf(&b, " Run cases with no compiled parameter: `%s`.", strings.Join(c.Unmatched, "`, `"))
		}
		b.WriteString("\n\n")
		if len(c.Params) == 0 {
			b.WriteString("No parameters.\n\n")
			continue
		}
		b.WriteString("| # | Key | Stored as | Type | Req | If absent | Cond | Cc | Run case |\n|---|---|---|---|---|---|---|---|---|\n")
		for i, p := range c.Params {
			typ := vtName(p.Type)
			if typ == "" {
				typ = p.Type
			}
			if p.Count > 1 {
				typ += fmt.Sprintf(" x%d", p.Count)
			}
			if len(p.Parsers) > 0 {
				typ += " (read by " + strings.Join(p.Parsers, ", ") + ")"
			}
			line := ""
			condRun := ""
			if p.Run != nil {
				line = p.Run.Line
				if p.Run.Conditional {
					condRun = "yes"
				}
			}
			fmt.Fprintf(&b, "| %d | %s | `%s` | %s | %s | %s | %s | %s | %s |\n", i+1, p.Name, strings.Join(p.IDs, "`, `"),
				typ, yes(p.Required), absent(p), condRun, yes(p.CompileCond), line)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func yes(b bool) string {
	if b {
		return "yes"
	}
	return ""
}

// scopeNote is a decision the generated scope table cannot make on names alone, with its reason.
type scopeNote struct {
	// The key's state: "in" (in the scope), "out" (outside it) or "open" (still to be decided, by the owner). Empty
	// for a note that decides nothing. A key outside MUGEN 1.1's documentation with no state is outside the scope.
	state string
	note  string
	// For a "ctrl:" key of a controller MUGEN documents: the controller whose documented parameters the state covers,
	// beyond the controller's own. The generator writes one "param:" key for each.
	covers string
	// The owner's decision in the plan's section 13 that set the state, such as "D11"; empty where MUGEN 1.1's
	// documentation sets it. The scope table lists the keys each decision accepted, with their reasons.
	decision string
}

// scopeNotes: keys "ctrl:<key>", "param:<controller key>.<parameter key>", "trig:<name, lower case>[.<argument>]",
// "redirect:<keyword>", "cmdkey:<symbol>" or "cmdset:<key>". On a controller MUGEN documents, a "ctrl:" state with
// covers is the state of each parameter of the covered controller MUGEN documents. The compiler warns on an open key and fails on a use outside the scope
// (vgScopeStates, generated from these); answering an open decision changes its state here, not the compiler.
var scopeNotes = map[string]scopeNote{
	"param:afterimage.ignorehitpause": {"in", "In scope: `ignorehitpause` is a key every MUGEN controller takes (docs/cns.html). IKEMEN GO's AfterImage also stores it as a parameter of its own.", "", ""},
	"ctrl:varset":                     {"", "`var(n) = ...` and `fvar(n) = ...` are in scope: MUGEN 1.1 documents them as VarSet's alternate syntax (VarAdd, ParentVarSet and ParentVarAdd likewise). `sysvar(n) = ...` and `sysfvar(n) = ...` in the same form are accepted by the owner (plan D11): not documented, though IKEMEN GO reads them.", "", ""},
	"ctrl:playsnd":                    {"", "`volume` is in scope: MUGEN 1.1's documentation names it as the key used before version 1.0 RC8, ignored since. IKEMEN GO applies it for every character (`docs/ikemen-vs-mugen.md`).", "", ""},
	"ctrl:reversaldef":                {"in", "Accepted by the owner (plan D11): MUGEN 1.1 documents five of HitDef's parameters for ReversalDef, and `sparkxy` in its notes. IKEMEN GO compiles and applies all of HitDef's; characters also write `attr`, `getpower`, `numhits`, `p1sprpriority` (or `sprpriority`), `p2sprpriority` and `priority`.", "hitdef", "D11"},
	"param:reversaldef.sprpriority":   {"in", "Accepted by the owner (plan D11): as `ctrl:reversaldef`, whose note names it, and `param:hitdef.sprpriority`.", "", "D11"},
	"param:velset.z":                  {"in", "Accepted by the owner (plan D11): IKEMEN GO's third axis, not in MUGEN 1.1's documentation; MUGEN ignores an unknown key.", "", "D11"},
	"param:velmul.z":                  {"in", "Accepted by the owner (plan D11): as VelSet's `z`.", "", "D11"},
	"param:varset.sysvar(n)":          {"in", "Accepted by the owner (plan D11): `sysvar(n) = ...`, VarSet's alternate syntax with a system variable (VarSet's note): not documented, though IKEMEN GO reads it.", "", "D11"},
	"param:varset.sysfvar(n)":         {"in", "Accepted by the owner (plan D11): `sysfvar(n) = ...`, VarSet's alternate syntax with a system variable (VarSet's note): not documented, though IKEMEN GO reads it.", "", "D11"},
	"param:varadd.sysvar(n)":          {"in", "Accepted by the owner (plan D11): `sysvar(n) = ...`, VarSet's alternate syntax with a system variable (VarSet's note): not documented, though IKEMEN GO reads it.", "", "D11"},
	"param:varadd.sysfvar(n)":         {"in", "Accepted by the owner (plan D11): `sysfvar(n) = ...`, VarSet's alternate syntax with a system variable (VarSet's note): not documented, though IKEMEN GO reads it.", "", "D11"},
	"param:parentvarset.sysvar(n)":    {"in", "Accepted by the owner (plan D11): `sysvar(n) = ...`, VarSet's alternate syntax with a system variable (VarSet's note): not documented, though IKEMEN GO reads it.", "", "D11"},
	"param:parentvarset.sysfvar(n)":   {"in", "Accepted by the owner (plan D11): `sysfvar(n) = ...`, VarSet's alternate syntax with a system variable (VarSet's note): not documented, though IKEMEN GO reads it.", "", "D11"},
	"param:parentvaradd.sysvar(n)":    {"in", "Accepted by the owner (plan D11): `sysvar(n) = ...`, VarSet's alternate syntax with a system variable (VarSet's note): not documented, though IKEMEN GO reads it.", "", "D11"},
	"param:parentvaradd.sysfvar(n)":   {"in", "Accepted by the owner (plan D11): `sysfvar(n) = ...`, VarSet's alternate syntax with a system variable (VarSet's note): not documented, though IKEMEN GO reads it.", "", "D11"},
	"param:explod.velocity":           {"in", "Accepted by the owner (plan D11): IKEMEN GO reads `velocity` where MUGEN 1.1 documents `vel` (compiler_functions.go, \"vel or velocity\"); characters write it.", "", "D11"},
	"param:explod.under":              {"in", "Accepted by the owner (plan D11, 2026-12-11): not in MUGEN 1.1's documentation for Explod, which gives `under` to GameMakeAnim (deprecated, and superseded by Explod) and EnvColor; whether MUGEN 1.1 acts on it in an Explod its documentation does not say. IKEMEN GO compiles it as a bool (compiler_functions.go 969, `explod_under`) and draws an explod with it, on layer 0 only, in a pass of its own after the stage's layer 0 and before the characters' sprites, whatever its sprpriority (bytecode.go 6332, char.go 2256, anim.go 1343, system.go 3692). 23 of the owner's 44 benchmark characters write it.", "", "D11"},
	"param:hitdef.sprpriority":        {"in", "Accepted by the owner (plan D11): IKEMEN GO reads `sprpriority` as `p1sprpriority`, which MUGEN 1.1 documents, when that is not written (as DOS MUGEN spelled it, by IKEMEN GO's comment); characters write it.", "", "D11"},
	"value:hitdef.guardflag.f":        {"in", "Accepted by the owner (plan D11): `F` in a guardflag, which MUGEN 1.1 documents for hitflag only; IKEMEN GO reads both with one table; characters write it.", "", "D11"},
	"value:projectile.hitflag.p":      {"in", "Accepted by the owner (plan D11): `P` in a hitflag, which MUGEN 1.1 does not list; IKEMEN GO reads it; characters write it.", "", "D11"},
	"trig:const":                      {"", "Any other name compiles to a lookup in the character's constants (`expValue`'s default case, `const_constants`): MUGEN's names in the column before have no case of their own and go through that lookup.", "", ""},
	"trig:projcontact":                {"in", "In scope. No token of its own: `expValue`'s default case reads `projcontact`, with or without an id after it, and compiles it to `ProjContactTime` (compiler.go, the old-syntax exception).", "", ""},
	"trig:projguarded":                {"in", "In scope, as ProjContact: compiled to `ProjGuardedTime`.", "", ""},
	"trig:projhit":                    {"in", "In scope, as ProjContact: compiled to `ProjHitTime`.", "", ""},
}

// What MUGEN 1.1's documentation says in prose about a controller's parameters (docs/sctrls.html), applied in this
// order. The reasons are paraphrased.
var docInherit = []struct {
	ctrl   string
	from   string   // all of this controller's parameters,
	prefix string   // each after this prefix
	params []string // and these ones
}{
	{ctrl: "hitdef", from: "palfx", prefix: "palfx."}, // its palfx keys other than time, mul and add are PalFX's own
	{ctrl: "explod", params: []string{"alpha"}},       // alpha, with an additive trans, in the prose under trans
	{ctrl: "projectile", from: "hitdef"},              // every HitDef parameter, besides its own
	{ctrl: "modifyexplod", from: "explod"},            // its syntax is Explod's
	{ctrl: "superpause", from: "pause"},               // it takes every optional parameter of Pause
	{ctrl: "playsnd", params: []string{"volume"}},     // the key used before version 1.0 RC8, ignored since
	{ctrl: "reversaldef", params: []string{"pausetime", "sparkno", "hitsound", "p1stateno", "p2stateno", "sparkxy"}}, // five of HitDef's parameters, and sparkxy in its notes (an offset to the hit's)
}

// Triggers MUGEN 1.1's documentation names by a suffix (docs/trigger.html): Win takes KO, Time and Perfect, Lose takes
// KO and Time.
var trigVariants = map[string]string{"winko": "WinKO", "wintime": "WinTime", "winperfect": "WinPerfect",
	"loseko": "LoseKO", "losetime": "LoseTime"}

// The variable triggers share one reader in expValue, which emits all their opcodes: each keeps its own (by hand).
var varTokens = map[string]bool{"var": true, "fvar": true, "sysvar": true, "sysfvar": true}

// Result types the generator cannot read off a push, written by hand with the reason.
var trigTypeByHand = map[string]string{
	"ifelse":      "the chosen branch's (by hand: the grammar's)",
	"cond":        "the chosen branch's (by hand: the grammar's)",
	"pi":          "float (by hand: folded to a literal)",
	"e":           "float (by hand: folded to a literal)",
	"projcontact": "as ProjContactTime (by hand)",
	"projguarded": "as ProjGuardedTime (by hand)",
	"projhit":     "as ProjHitTime (by hand)",
}

// MUGEN 1.1's redirect keywords (docs/cns.html, "Trigger redirection"). They are tokens of expValue, not triggers.
var mugenRedirects = map[string]bool{"parent": true, "root": true, "helper": true, "target": true, "partner": true,
	"enemy": true, "enemynear": true, "playerid": true}

// The redirect opcodes: a token's case may emit one (p2life), but its value is the trigger's.
var redirectOps = map[string]bool{"player": true, "parent": true, "root": true, "helper": true, "target": true,
	"partner": true, "enemy": true, "enemynear": true, "playerid": true, "playerindex": true, "p2": true,
	"stateowner": true, "helperindex": true}

// Values MUGEN 1.1's documentation gives in prose for a trigger compared with a name (docs/trigger.html, TeamMode).
var trigArgsDoc = map[string][]string{"teammode": {"single", "simul", "turns"}}

// IKEMEN GO's own redirect keywords.
var ikemenRedirects = map[string]bool{"p2": true, "stateowner": true, "player": true, "playerindex": true, "helperindex": true}

// Tokens of expValue that belong to the expression grammar: a unary operator or a parenthesis (and the empty token).
var grammarTokens = map[string]bool{"": true, "-": true, "~": true, "!": true, "(": true}

func scopeMarkdown(toks []trigUse, types map[string][]string, all []ctrl, md *mugenDocs, family map[string]string) string {
	var ctrls []ctrl // the controllers: the [Statedef] entry is not one
	for _, c := range all {
		if c.Key != "statedef" {
			ctrls = append(ctrls, c)
		}
	}
	var b strings.Builder
	b.WriteString("# Scope table\n\nGenerated by `compiler/cns/cut/gen` from IKEMEN GO v1.0.0's source and the names in MUGEN 1.1's " +
		"documentation (`docs/sctrls.html`, `docs/trigger.html`; names only). Do not edit it: change the generator. The " +
		"decisions it cannot make on names alone are in `scopeNotes` in `compiler/cns/cut/gen/scope.go`, with their reasons. " +
		ikemenNotice + " (`compiler/ir/schema/LICENCE-IKEMEN-GO.txt`).\n\n" +
		"Goal 2's scope is what MUGEN 1.1 documents: its controllers, their parameters, and its triggers with their " +
		"arguments. IKEMEN GO's compiler accepts more. A use of anything this table marks as IKEMEN GO's only is outside " +
		"the scope (plan 6.2 item 3).\n\n")
	// controllers
	inScope := 0
	var only []string
	for _, c := range ctrls {
		if md.ctrls[c.Key] != "" {
			inScope++
		} else {
			only = append(only, c.Key)
		}
	}
	var missing []string
	for k, n := range md.ctrls {
		found := false
		for _, c := range ctrls {
			if c.Key == k {
				found = true
			}
		}
		if !found {
			missing = append(missing, n)
		}
	}
	sort.Strings(missing)
	fmt.Fprintf(&b, "## Controllers\n\nMUGEN documents %d; IKEMEN GO's compiler knows %d names, %d of them MUGEN's.", len(md.ctrls), len(ctrls), inScope)
	if len(missing) > 0 {
		fmt.Fprintf(&b, " Documented by MUGEN and not known to IKEMEN GO: %s.", strings.Join(missing, ", "))
	}
	redirectid := 0
	for _, c := range ctrls {
		for _, p := range c.Params {
			if p.Name == "redirectid" {
				redirectid++
			}
		}
	}
	fmt.Fprintf(&b, " IKEMEN GO adds `redirectid` to %d controllers; it is IKEMEN GO's only and is left out of the rows below.", redirectid)
	b.WriteString("\n\n| MUGEN | IKEMEN GO's parameters beyond MUGEN's | MUGEN's parameters IKEMEN GO does not read | Note |\n|---|---|---|---|\n")
	for _, c := range ctrls {
		name := md.ctrls[c.Key]
		if name == "" {
			continue
		}
		read := map[string]bool{}
		var extra []string
		for _, k := range c.Reads {
			read[k] = true
			if !md.params[c.Key][k] && k != "redirectid" {
				extra = append(extra, k)
			}
		}
		for _, p := range c.Params {
			if p.Name == "" || strings.HasPrefix(p.Name, "?") || p.Name == "redirectid" {
				continue
			}
			read[p.Name] = true
			if !md.params[c.Key][p.Name] && !contains(extra, p.Name) {
				extra = append(extra, p.Name)
			}
		}
		var unread []string
		for p := range md.params[c.Key] {
			if !read[p] {
				unread = append(unread, p)
			}
		}
		sort.Strings(unread)
		note := scopeNotes["ctrl:"+c.Key].note
		for _, k := range extra {
			if n := scopeNotes["param:"+c.Key+"."+k].note; n != "" {
				note = strings.TrimSpace(note + " `" + k + "`: " + n)
			}
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", name, strings.Join(extra, ", "), strings.Join(unread, ", "), note)
	}
	fmt.Fprintf(&b, "\nIKEMEN GO's only (%d): %s.\n\n", len(only), strings.Join(only, ", "))

	// triggers
	byTok := map[string][]trigUse{}
	var tokOrder []string
	for _, t := range toks {
		if _, ok := byTok[t.Token]; !ok {
			tokOrder = append(tokOrder, t.Token)
		}
		byTok[t.Token] = append(byTok[t.Token], t)
	}
	inScope = 0
	var tonly, rdIn, rdOnly, gram []string
	for _, t := range tokOrder {
		switch {
		case md.trigs[t] != "":
			inScope++
		case grammarTokens[t]:
			if t != "" {
				gram = append(gram, "`"+t+"`")
			}
		case mugenRedirects[t]:
			rdIn = append(rdIn, "`"+t+"`")
		case ikemenRedirects[t]:
			rdOnly = append(rdOnly, "`"+t+"`")
		default:
			tonly = append(tonly, "`"+t+"`")
		}
	}
	missing = nil
	for k, n := range md.trigs {
		if _, ok := byTok[k]; !ok {
			missing = append(missing, n)
		}
	}
	sort.Strings(missing)
	fmt.Fprintf(&b, "## Triggers\n\nMUGEN documents %d; IKEMEN GO's expression parser takes %d tokens, %d of them MUGEN's names.", len(md.trigs), len(tokOrder), inScope)
	if len(missing) > 0 {
		fmt.Fprintf(&b, " Documented by MUGEN with no token of that name in `expValue`: %s.", strings.Join(missing, ", "))
	}
	b.WriteString("\n\nOpcodes are the trigger's own, without the grammar's and the redirects' (a token whose case calls a " +
		"shared helper, such as `var`, lists all the helper's opcodes). The result is the type of the value they push, where " +
		"the interpreter's code names it, directly or in the return statements of the function it pushes from: *top* marks " +
		"an opcode that changes the value on top of the stack in place (an operator), *?* a push the generator cannot type, " +
		"and an empty cell a trigger whose value is the grammar's (`IfElse`, `Cond`: the branch taken).\n\n| MUGEN | Opcodes | Result | IKEMEN GO's arguments beyond MUGEN's | MUGEN's arguments with no case | Note |\n|---|---|---|---|---|---|\n")
	for _, t := range tokOrder {
		name := md.trigs[t]
		if name == "" {
			continue
		}
		var ops []string
		res := map[string]bool{}
		var extra []string
		args := map[string]bool{}
		for _, a := range trigArgsDoc[t] {
			md.trigArgs[t][a] = true
		}
		for _, u := range byTok[t] {
			if u.Arg != "" {
				args[strings.ToLower(u.Arg)] = true
				if !md.trigArgs[t][strings.ToLower(u.Arg)] {
					extra = append(extra, u.Arg)
				}
				for _, o := range u.Ops {
					for _, k := range types[o] {
						res[k] = true
					}
				}
				continue
			}
			for _, o := range u.Ops {
				name := strings.TrimPrefix(o, "OC_")
				if liftShapes[name] || redirectOps[name] {
					continue // the grammar's or a redirect's, not the trigger's own
				}
				if varTokens[t] && name != t && name != "st_"+t {
					continue // by hand: the variables share one reader; each keeps its own opcode and its :=
				}
				ops = append(ops, name)
				for _, k := range types[o] {
					res[k] = true
				}
			}
		}
		var unread []string
		if len(args) > 0 {
			for a := range md.trigArgs[t] {
				if !args[a] {
					unread = append(unread, a)
				}
			}
			sort.Strings(unread)
		}
		opsText := strings.Join(ops, ", ")
		if len(args) > 0 && len(ops) == 0 {
			opsText = "one per argument"
		}
		if len(opsText) > 80 {
			opsText = opsText[:77] + "..."
		}
		resText := strings.Join(keys(res), ", ")
		if h, ok := trigTypeByHand[t]; ok && resText == "" {
			resText = h
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", name, opsText, resText,
			strings.Join(extra, ", "), strings.Join(unread, ", "), scopeNotes["trig:"+t].note)
	}
	for _, k := range []string{"projcontact", "projguarded", "projhit"} {
		if md.trigs[k] != "" {
			fmt.Fprintf(&b, "| %s |  | %s |  |  | %s |\n", md.trigs[k], trigTypeByHand[k], scopeNotes["trig:"+k].note)
		}
	}
	// the type of each argument of the triggers that take a keyword argument
	b.WriteString("\n### Arguments\n\nThe type of each keyword argument of MUGEN's triggers that take one. *MUGEN's* marks " +
		"an argument MUGEN 1.1 documents.\n\n| Trigger | Argument | Result | MUGEN's |\n|---|---|---|---|\n")
	for _, t := range tokOrder {
		if md.trigs[t] == "" {
			continue
		}
		for _, u := range byTok[t] {
			if u.Arg == "" {
				continue
			}
			res := map[string]bool{}
			for _, o := range u.Ops {
				if liftShapes[strings.TrimPrefix(o, "OC_")] {
					continue
				}
				for _, k := range types[o] {
					res[k] = true
				}
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", md.trigs[t], u.Arg, strings.Join(keys(res), ", "),
				yes(md.trigArgs[t][strings.ToLower(u.Arg)]))
		}
	}
	fmt.Fprintf(&b, "\nRedirect keywords, MUGEN's (in scope): %s. IKEMEN GO's only: %s.\n\n", strings.Join(rdIn, ", "), strings.Join(rdOnly, ", "))
	fmt.Fprintf(&b, "Tokens of the expression grammar, not triggers: %s (`ir-spec.md`).\n\n", strings.Join(gram, ", "))
	fmt.Fprintf(&b, "Trigger tokens that are IKEMEN GO's only (%d): %s.\n", len(tonly), strings.Join(tonly, ", "))
	// decided: the keys each decision set (by the documentation under "", else by the owner's decision), with the
	// owner's reasons.
	var open []string
	decided := map[string][]string{}
	for k, n := range scopeNotes {
		switch {
		case n.state == "open":
			open = append(open, "- `"+k+"`: "+strings.TrimLeft(strings.TrimPrefix(n.note, "Open"), ":, "))
		case n.state != "" && n.decision == "":
			decided[""] = append(decided[""], "- `"+k+"`: "+n.state)
		case n.state != "":
			reason := n.note
			if i := strings.Index(reason, "(plan "+n.decision+")"); i >= 0 {
				reason = strings.TrimLeft(reason[i+len("(plan "+n.decision+")"):], ":, ")
			}
			decided[n.decision] = append(decided[n.decision], "- `"+k+"`: "+n.state+"; "+reason)
		}
	}
	for k, note := range constScopeNotes(md) {
		open = append(open, "- `"+k+"`: "+note)
	}
	sort.Strings(open)
	var decisions []string
	for d, keys := range decided {
		sort.Strings(keys)
		if d != "" {
			decisions = append(decisions, d)
		}
	}
	sort.Strings(decisions)
	fmt.Fprintf(&b, "\n## Scope states\n\nA use, in a character's own files, of anything the tables above mark as IKEMEN GO's only is "+
		"checked when the character is compiled (`compiler/cns/vg_scope.go`). Its key is `ctrl:<controller>`, "+
		"`param:<controller>.<parameter>`, `value:<controller>.<parameter>.<value>` (a flag value beyond those MUGEN documents, by IKEMEN GO's name for it), `statedef:<key>` (`statedef:velset.z` for its third value, unless that is 0), `trig:<trigger>` (`trig:<trigger>.<argument>` for an argument beyond MUGEN's or a flag value MUGEN does not document, and `trig:const.<name>` for a constant MUGEN does not name), `redirect:<keyword>`, `cmdkey:<symbol>`, `cmdset:<key>`, or `constkey:<section>.<key>` (a cns file's constant key, and `constkey:constants` for its [Constants] section), "+
		"in lower case but for command symbols; `ctrl:reversaldef` stands for each of HitDef's parameters MUGEN "+
		"documents, on a ReversalDef. A key with no state is outside the scope, and the compile fails, naming the file "+
		"and line; an open key is reported the same way, as a warning. What a configuration or the run's stand-in "+
		"adds is not checked. The states are data (`scopeNotes` in `compiler/cns/cut/gen/scope.go`): an answer "+
		"changes a state there. Beyond what MUGEN 1.1 documents, only the keys the owner accepted are in the scope "+
		"(plan D11), with the keys accepted with them by family (below); everything else IKEMEN GO adds is outside it.\n\nDecided from MUGEN 1.1's documentation, which "+
		"the names alone do not show:\n\n%s\n", strings.Join(decided[""], "\n"))
	for _, d := range decisions {
		fmt.Fprintf(&b, "\nDecided by the owner, plan %s (%d keys):\n\n%s\n", d, len(decided[d]), strings.Join(decided[d], "\n"))
	}
	var fam []string
	for k, from := range family {
		fam = append(fam, "- `"+k+"`: in; D11, by family, from `"+from+"`")
	}
	sort.Strings(fam)
	fmt.Fprintf(&b, "\nAccepted by family (plan D11, %d keys): D11 accepts a feature, not a controller. A key accepted on "+
		"one controller is accepted where MUGEN's documentation gives the feature the same form: on a controller that "+
		"takes the other's parameters (Projectile takes HitDef's, ModifyExplod Explod's, ReversalDef HitDef's by its "+
		"note), and for a flag value, in every in-scope parameter that reads the same flag spec. VarSet's alternate "+
		"syntax covers its four controllers by name. Nothing else widens.\n\n%s\n", len(fam), strings.Join(fam, "\n"))
	var sd, fk []string
	for k := range md.statedef {
		sd = append(sd, k)
	}
	for k := range md.flags {
		fk = append(fk, k)
	}
	sort.Strings(sd)
	sort.Strings(fk)
	fmt.Fprintf(&b, "\n[Statedef] keys MUGEN documents (%d): %s. IKEMEN GO v1.0.0's Statedef compiler reads no others; "+
		"the third value of `velset` is its own; one of 0 is accepted, for it changes nothing.\n\nFlag values MUGEN documents, matched to IKEMEN GO's names without regard to case (M is H and L; "+
		"`+` and `-` are PLS and MNS; `add1` and `addalpha` read as add). A parameter whose flag table is not listed is "+
		"IKEMEN GO's own.\n\n| Flag table | MUGEN's values |\n|---|---|\n", len(sd), strings.Join(sd, ", "))
	for _, k := range fk {
		fmt.Fprintf(&b, "| %s | %s |\n", k, strings.Join(md.flags[k], ", "))
	}
	if len(open) == 0 {
		b.WriteString("\n## Open decisions\n\nNone.\n")
	} else {
		fmt.Fprintf(&b, "\n## Open decisions\n\nKeys outside MUGEN 1.1's documentation that IKEMEN GO compiles and that MUGEN characters write. "+
			"Until each is decided, a character that uses one compiles with a warning.\n\n%s\n", strings.Join(open, "\n"))
	}
	return b.String()
}

// scopeStates gives each key's state from scopeNotes, a "ctrl:" state with covers as one "param:" key per documented
// parameter of the covered controller, and the keys D11 accepts by family (each -> the key it is accepted from).
func scopeStates(md *mugenDocs, ctrls []ctrl) (states, family map[string]string) {
	states = map[string]string{}
	for k, n := range scopeNotes {
		if n.state == "" {
			continue
		}
		if n.covers == "" {
			states[k] = n.state
			continue
		}
		c := strings.TrimPrefix(k, "ctrl:")
		for p := range md.params[n.covers] {
			if !md.params[c][p] {
				states["param:"+c+"."+p] = n.state
			}
		}
	}
	for k := range constScopeNotes(md) {
		states[k] = "open"
	}
	return states, familyKeys(md, ctrls, states)
}

// constScopeNotes gives a key, open, to each constant key Char.load reads that MUGEN 1.1 does not document, and to
// the [Constants] section (IKEMEN GO's constants table), with its note: a use is a warning until the owner rules.
func constScopeNotes(md *mugenDocs) map[string]string {
	out := map[string]string{"constkey:constants": "a cns file's [Constants] section: IKEMEN GO's own constants table, " +
		"which MUGEN 1.1 does not have. Open: a warning until the owner rules."}
	for sec, ks := range md.ikemenConstKeys {
		for _, k := range ks {
			if !md.constKeys[sec][k] {
				out["constkey:"+sec+"."+k] = fmt.Sprintf("IKEMEN GO reads it in a cns file's [%s]; MUGEN 1.1 does not "+
					"document it. Open: a warning until the owner rules.", strings.ToUpper(sec[:1])+sec[1:])
			}
		}
	}
	return out
}

// familyKeys applies D11 by feature, not by controller: a feature a benchmark character writes is accepted in every
// place MUGEN's documentation gives it the same form, by two relations (the third, VarSet's alternate syntax for its
// four controllers, the owner accepted by name):
//   - a controller that takes another's parameters (docInherit's "from", and a "ctrl:" note's covers): a parameter
//     accepted on one is accepted on the other, under the prefix the relation gives;
//   - one flag spec read by several parameters: a value accepted in a spec is accepted in every in-scope parameter
//     that reads that spec.
//
// Nothing else widens. It returns each key so accepted that no note states -> the key it is accepted from.
func familyKeys(md *mugenDocs, ctrls []ctrl, states map[string]string) map[string]string {
	type relation struct{ taker, source, prefix string }
	var rels []relation
	for _, inh := range docInherit {
		if inh.from != "" {
			rels = append(rels, relation{inh.ctrl, inh.from, inh.prefix})
		}
	}
	for k, n := range scopeNotes {
		if n.covers != "" {
			rels = append(rels, relation{strings.TrimPrefix(k, "ctrl:"), n.covers, ""})
		}
	}
	byKey := map[string]*ctrl{}
	reads := map[string]map[string]bool{} // controller -> the keys IKEMEN GO's compiler reads for it
	for i := range ctrls {
		c := &ctrls[i]
		byKey[c.Key] = c
		reads[c.Key] = map[string]bool{}
		for _, p := range c.Params {
			reads[c.Key][strings.ToLower(p.Name)] = true
		}
	}
	split := func(key string) (kind, ctrl, rest string) {
		kind, key, _ = strings.Cut(key, ":")
		ctrl, rest, _ = strings.Cut(key, ".")
		return
	}
	suffix := func(id string) string { _, s, _ := strings.Cut(id, "_"); return s }
	family := map[string]string{}
	accepted := func(k string) bool {
		_, ok := family[k]
		if ok {
			return true
		}
		n, noted := scopeNotes[k]
		if noted {
			return n.decision == "D11" && n.state == "in"
		}
		// a key a covering note gives
		kind, c, _ := split(k)
		return kind == "param" && states[k] == "in" && scopeNotes["ctrl:"+c].decision == "D11"
	}
	inScope := func(c, key string) bool {
		return md.ctrls[c] != "" && (md.params[c][key] || states["param:"+c+"."+key] == "in" || family["param:"+c+"."+key] != "")
	}
	add := func(cand, from string) bool {
		if _, ok := states[cand]; ok {
			return false
		}
		if _, ok := family[cand]; ok {
			return false
		}
		family[cand] = from
		return true
	}
	for changed := true; changed; {
		changed = false
		var keys []string
		for k := range states {
			keys = append(keys, k)
		}
		for k := range family {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !accepted(k) {
				continue
			}
			kind, c, rest := split(k)
			switch kind {
			case "param":
				if strings.Contains(rest, "(") {
					continue // VarSet's alternate syntax: by name
				}
				for _, r := range rels {
					t, key := "", ""
					switch {
					case c == r.source:
						t, key = r.taker, r.prefix+rest
					case c == r.taker && strings.HasPrefix(rest, r.prefix):
						t, key = r.source, strings.TrimPrefix(rest, r.prefix)
					default:
						continue
					}
					if md.ctrls[t] != "" && reads[t][key] && !md.params[t][key] && add("param:"+t+"."+key, k) {
						changed = true
					}
				}
			case "value":
				name, value, _ := strings.Cut(rest, ".")
				src := byKey[c]
				spec := ""
				for _, p := range src.Params {
					for _, id := range p.IDs {
						if strings.ToLower(suffix(id)) == name {
							spec = id
						}
					}
				}
				if spec == "" {
					panic("familyKeys: no flag spec for " + k)
				}
				for _, d := range ctrls {
					for _, p := range d.Params {
						if d.Key == c || !contains(p.IDs, spec) || !inScope(d.Key, strings.ToLower(p.Name)) {
							continue
						}
						if add("value:"+d.Key+"."+strings.ToLower(suffix(spec))+"."+value, k) {
							changed = true
						}
					}
				}
			}
		}
	}
	return family
}

// splitAssertSpecial gives each AssertSpecial flag MUGEN documents (read into assertSpecial_flag) to the one of IKEMEN
// GO's two flag parameters whose spec holds it: the character's flags (assertSpecial_flag) or the match's
// (assertSpecial_flag_g).
func splitAssertSpecial(md *mugenDocs, specs map[string]*flagSpec) {
	docs := md.flags["assertSpecial_flag"]
	delete(md.flags, "assertSpecial_flag")
	for _, w := range docs {
		var in []string
		for _, k := range []string{"assertSpecial_flag", "assertSpecial_flag_g"} {
			for _, c := range specs[k].Consts {
				if strings.EqualFold(flagName(c.Name), w) {
					in = append(in, k)
				}
			}
		}
		if len(in) != 1 {
			panic(fmt.Sprintf("AssertSpecial's documented flag %q is in %d of its flag specs", w, len(in)))
		}
		md.flags[in[0]] = append(md.flags[in[0]], w)
	}
}

// spellingsMarkdown lists the opcodes MUGEN's spelling and one of IKEMEN GO's both compile to: the IR names them by
// MUGEN's, in scope. Then the flag spellings: a word a set's reader takes for several members at once.
func spellingsMarkdown(names map[string]trigName, specs map[string]*flagSpec) string {
	var b strings.Builder
	var ops []string
	for op := range spellings {
		ops = append(ops, op)
	}
	sort.Strings(ops)
	fmt.Fprintf(&b, "\n## Other spellings\n\nIKEMEN GO compiles these spellings of its own to the same opcode as MUGEN's. The IR names "+
		"the opcode by MUGEN's spelling and keeps it in scope; the source line shows which was written. %d opcodes.\n\n"+
		"| MUGEN | IKEMEN GO's other spellings |\n|---|---|\n", len(ops))
	for _, op := range ops {
		n := names[op]
		fmt.Fprintf(&b, "| %s%s | %s |\n", n.Name, argText(n.Arg), strings.Join(uniq(spellings[op]), ", "))
	}
	tables := map[string][]string{} // "<spelling> | <members>" -> the flag specs that take it
	for k, sp := range specs {
		for _, u := range sp.Spellings {
			var of []string
			for _, c := range u.Of {
				of = append(of, flagName(c))
			}
			row := "`" + strings.Join(u.Text, "`, `") + "` | " + strings.Join(of, ", ")
			tables[row] = append(tables[row], k)
		}
	}
	var rows []string
	for r := range tables {
		rows = append(rows, r)
	}
	sort.Strings(rows)
	fmt.Fprintf(&b, "\nFlag spellings: a word IKEMEN GO's reader takes for several members of a set at once, by a union "+
		"constant (`aa`: AT_AA) or by setting each member (`M`: HF_H and HF_L). The IR names the members, never the "+
		"spelling, and the source line shows which was written; the scope check sees only the members. A spelling is "+
		"in scope wherever every member it sets is, since it adds no behaviour of its own; a word that sets a member "+
		"outside the scope is reported by that member (`ir-spec.md` section 12). `M` is MUGEN's (HitDef's hitflag), "+
		"MUGEN 1.1's NotHitBy example writes `AP` (`value = , NA, AP`), and `N`, `S`, `H` and `A` alone as an attack "+
		"type are IKEMEN GO's own, where MUGEN documents two letters. %d spellings.\n\n"+
		"| Spelling | Stands for | Flag specs |\n|---|---|---|\n", len(rows))
	for _, r := range rows {
		sort.Strings(tables[r])
		fmt.Fprintf(&b, "| %s | %s |\n", r, strings.Join(tables[r], ", "))
	}
	return b.String()
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// coverage counts, for the controllers MUGEN documents, what the schema could not tie together.
func coverage(s *source, ctrls []ctrl, md *mugenDocs) string {
	reached := map[string]bool{}
	var noConst, unnamed, unmatched []string
	types := map[string]bool{}
	for _, c := range ctrls {
		if md.ctrls[c.Key] == "" {
			continue
		}
		types[c.Type] = true
		for _, p := range c.Params {
			for _, id := range p.IDs {
				reached[id] = true
			}
			if p.Name != "" && len(p.IDs) == 0 {
				noConst = append(noConst, c.Key+"."+p.Name)
			}
			if strings.HasPrefix(p.Name, "?") || (len(p.IDs) > 0 && strings.HasPrefix(p.IDs[0], "?")) {
				unnamed = append(unnamed, c.Key+"."+p.Name)
			}
		}
		for _, u := range c.Unmatched {
			unmatched = append(unmatched, c.Key+": "+u)
		}
	}
	// the constants of those Run types (and the types they are declared from) that no compile entry stores
	var unreached []string
	for k := range s.params {
		t := k[:strings.Index(k, "_")]
		if !reached[k] {
			for tt := range types {
				for b := tt; b != ""; b = s.base[b] {
					if b == t && !contains(unreached, k) {
						unreached = append(unreached, k)
					}
				}
			}
		}
	}
	sort.Strings(unreached)
	sort.Strings(noConst)
	sort.Strings(unmatched)
	// what the Milestone 1 port reads by hand: MUGEN's parameters whose absent value the generator could not follow,
	// and those with no case in their Run function
	var unresolved, noCase []string
	for _, c := range ctrls {
		if md.ctrls[c.Key] == "" {
			continue
		}
		for _, p := range c.Params {
			if p.Name == "" || p.Name == "redirectid" {
				continue
			}
			switch {
			case p.Run == nil:
				noCase = append(noCase, c.Key+"."+p.Name)
			case p.Run.DefaultKind == "unresolved":
				unresolved = append(unresolved, c.Key+"."+p.Name)
			}
		}
	}
	handList := fmt.Sprintf("\n\nTo read by hand in Milestone 1, for MUGEN's controllers (redirectid and values the compiler stores "+
		"itself left out): %d parameters whose absent value is unresolved (%s); %d with no case in their Run function (%s).",
		len(unresolved), strings.Join(unresolved, ", "), len(noCase), strings.Join(noCase, ", "))
	return fmt.Sprintf("For MUGEN's controllers (%d Run types): %d parameter constants no compile entry stores (%s); %d keys read with no "+
		"constant of their own (%s); %d names the generator could not resolve (%s); %d Run cases with no compiled "+
		"parameter (%s).", len(types), len(unreached), strings.Join(unreached, ", "), len(noConst),
		strings.Join(noConst, ", "), len(unnamed), strings.Join(unnamed, ", "), len(unmatched), strings.Join(unmatched, ", ")) +
		handList
}

// ---- checks against decoded characters ----

type dNode struct {
	Op   string   `json:"op"`
	Args []*dNode `json:"args"`
	Body *dNode   `json:"body"`
}

type dChar struct {
	States []struct {
		Def         []dParam `json:"statedef"`
		Controllers []struct {
			Type   string   `json:"type"`
			File   string   `json:"file"`
			Line   int      `json:"line"`
			Params []dParam `json:"params"`
		} `json:"controllers"`
	} `json:"states"`
}

type dParam struct {
	Name   string `json:"name"`
	Values []struct {
		Expr *dNode `json:"expr"`
	} `json:"values"`
}

// The IR's own node kinds: the lifter's shapes, literals and the operators of the expression grammar, which come from
// expValue's callers, not from a trigger token.
var liftShapes = map[string]bool{"and_then": true, "or_else": true, "cond": true, "jmp": true, "jsf8": true, "_": true,
	"pop": true, "run": true, "nordrun": true, "rdreset": true, "int8": true, "int": true, "int64": true, "float": true,
	"neg": true, "not": true, "blnot": true, "pow": true, "mul": true, "div": true, "mod": true, "add": true, "sub": true,
	"gt": true, "ge": true, "lt": true, "le": true, "eq": true, "ne": true, "and": true, "xor": true, "or": true,
	"bland": true, "blxor": true, "blor": true, "range_ii": true, "range_ie": true, "range_ei": true, "range_ee": true}

func checkDecoded(toks []trigUse, ctrls []ctrl, paths []string, md *mugenDocs) bool {
	reached := map[string]bool{}
	for _, t := range toks {
		for _, o := range t.Ops {
			reached[strings.TrimPrefix(o, "OC_")] = true
		}
	}
	// the decoder names a parameter by its Run type and the constant's name after the controller prefix
	known := map[string]bool{}
	for _, c := range ctrls {
		for _, p := range c.Params {
			for _, id := range p.IDs {
				if i := strings.Index(id, "_"); i > 0 {
					known[c.Type+"_"+id[i+1:]] = true
				}
			}
		}
	}
	ops := map[string]int{}
	params := map[string]int{}
	// each controller's stored order must be a subsequence of the schema's order for its Run type (a compile function
	// that branches is listed branch after branch)
	orders := map[string][][]string{}
	for _, c := range ctrls {
		var o []string
		for _, p := range c.Params {
			for _, id := range p.IDs {
				if i := strings.Index(id, "_"); i > 0 {
					o = append(o, id[i+1:])
				}
			}
		}
		orders[c.Type] = append(orders[c.Type], o)
	}
	inOrder := func(typ string, ps []dParam) bool {
		if len(orders[typ]) == 0 {
			return true
		}
		for _, o := range orders[typ] {
			k, ok := 0, true
			for _, p := range ps {
				for k < len(o) && o[k] != p.Name {
					k++
				}
				if k == len(o) {
					ok = false
					break
				}
				k++
			}
			if ok {
				return true
			}
		}
		return false
	}
	if os.Getenv("VG_REVERSE_ORDERS") != "" { // to see the check fail
		for _, os := range orders {
			for _, o := range os {
				for i, j := 0, len(o)-1; i < j; i, j = i+1, j-1 {
					o[i], o[j] = o[j], o[i]
				}
			}
		}
	}
	outOfOrder := map[string]int{}
	example := map[string]string{}
	var walk func(n *dNode)
	walk = func(n *dNode) {
		if n == nil {
			return
		}
		op := n.Op
		if i := strings.Index(op, "/"); i >= 0 {
			op = op[:i]
		}
		ops[op]++
		for _, a := range n.Args {
			walk(a)
		}
		walk(n.Body)
	}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		var ch dChar
		if err := json.Unmarshal(b, &ch); err != nil {
			panic(err)
		}
		for _, st := range ch.States {
			for _, c := range st.Controllers {
				if c.Type != "null" && !inOrder(c.Type, c.Params) {
					outOfOrder[c.Type]++
					if example[c.Type] == "" {
						var ns []string
						for _, pr := range c.Params {
							ns = append(ns, pr.Name)
						}
						example[c.Type] = fmt.Sprintf("%s:%d %s", filepath.Base(c.File), c.Line, strings.Join(ns, ","))
					}
				}
				for _, pr := range c.Params {
					params[c.Type+"_"+pr.Name]++
					for _, v := range pr.Values {
						walk(v.Expr)
					}
				}
			}
			for _, pr := range st.Def {
				for _, v := range pr.Values {
					walk(v.Expr)
				}
			}
		}
	}
	ok := true
	var missOps, missParams []string
	for o, n := range ops {
		if !reached[o] && !liftShapes[o] {
			missOps = append(missOps, fmt.Sprintf("%s (%d)", o, n))
		}
	}
	for p, n := range params {
		if !known[p] {
			missParams = append(missParams, fmt.Sprintf("%s (%d)", p, n))
		}
	}
	sort.Strings(missOps)
	sort.Strings(missParams)
	// what the scope table would put outside MUGEN's documentation, though a benchmark character uses it
	if md != nil {
		// a decoded name is the Run type and the constant: several keys, or several controllers, can store it
		keysOf := map[string]map[string]bool{} // decoded name -> "controller.key"
		for _, c := range ctrls {
			for _, p := range c.Params {
				for _, id := range p.IDs {
					if i := strings.Index(id, "_"); i > 0 && p.Name != "" && !strings.HasPrefix(p.Name, "?") {
						d := c.Type + "_" + id[i+1:]
						if keysOf[d] == nil {
							keysOf[d] = map[string]bool{}
						}
						keysOf[d][c.Key+"."+p.Name] = true
					}
				}
			}
		}
		var outside []string
		for p, n := range params {
			ks := keysOf[p]
			if len(ks) == 0 {
				continue // stored by the compiler itself
			}
			mugen := false
			for k := range ks {
				i := strings.Index(k, ".")
				ck, key := k[:i], k[i+1:]
				mugen = mugen || key == "redirectid" || (md.ctrls[ck] != "" && md.params[ck][key])
			}
			if !mugen {
				outside = append(outside, fmt.Sprintf("%s (%d)", strings.Join(keys(ks), " or "), n))
			}
		}
		mugenOp := map[string]bool{}
		for _, t := range toks {
			if md.trigs[t.Token] != "" || mugenRedirects[t.Token] || grammarTokens[t.Token] {
				for _, o := range t.Ops {
					mugenOp[strings.TrimPrefix(o, "OC_")] = true
				}
			}
		}
		for o, n := range ops {
			if reached[o] && !mugenOp[o] && !liftShapes[o] {
				outside = append(outside, fmt.Sprintf("opcode %s (%d)", o, n))
			}
		}
		sort.Strings(outside)
		fmt.Printf("  used by these characters and outside MUGEN 1.1's documentation (%d): %s\n", len(outside), strings.Join(outside, ", "))
	}
	fmt.Printf("check: %d characters, %d distinct opcodes, %d distinct controller parameters\n", len(paths), len(ops), len(params))
	if len(outOfOrder) > 0 {
		ok = false
		var oo []string
		for t, n := range outOfOrder {
			oo = append(oo, fmt.Sprintf("%s (%d, e.g. %s)", t, n, example[t]))
		}
		sort.Strings(oo)
		fmt.Printf("  stored in an order the schema does not list: %s\n", strings.Join(oo, "; "))
	} else {
		fmt.Printf("  every controller's stored order is a subsequence of its schema order\n")
	}
	if len(missOps) > 0 {
		ok = false
		fmt.Printf("  opcodes no trigger token reaches: %s\n", strings.Join(missOps, ", "))
	}
	if len(missParams) > 0 {
		ok = false
		fmt.Printf("  parameters not in the schema: %s\n", strings.Join(missParams, ", "))
	}
	return ok
}
