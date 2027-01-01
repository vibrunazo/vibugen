//go:build go1.22

package godot

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"vibugen/compiler/ir"
)

// TestBrackets: what loosest reads and where written puts parentheses.
func TestBrackets(t *testing.T) {
	for code, want := range map[string]int{"e.a": pAtom, "-3": pUnary, "-3.5 * x": pMul, "a - b * c": pAdd, "f(a - b)[c + d]": pAtom, "(a + b) * c": pMul, "1e-05": pAtom,
		"x[-1] == -2": pCmp, `&"a - b"`: pAtom, `a & 3`: pBitAnd, "not a": pNot, "a and not b": pAnd, "a or b and c": pOr, "a if b else c": pTernary, `"it \" or " == s`: pCmp,
		"a | b ^ c": pBitOr, "~a": pUnary, "a if b else c, d": pTernary, "-f(a) - 1": pAdd} {
		if got := loosest(code); got != want {
			t.Errorf("loosest(%s) is %d, not %d", code, got, want)
		}
	}
	const one = "a if c else b"
	for _, c := range []struct {
		format string
		a      []any
		want   string
	}{
		{"v = f(v %s %s)", []any{"+", one}, "v = f(v + (a if c else b))"}, // VelAdd's
		{"v = f(v + %s)", []any{one}, "v = f(v + (a if c else b))"},       // VarAdd's
		{"v = f(%s * s)", []any{"a + b"}, "v = f((a + b) * s)"},           // Offset's
		{"v = f(v - %s)", []any{"a - b"}, "v = f(v - (a - b))"},
		{"v = f(%s - v)", []any{"a - b"}, "v = f(a - b - v)"},
		{"v = f(v + %s)", []any{"a * b"}, "v = f(v + a * b)"},
		{"v = -%s", []any{"-3"}, "v = -(-3)"},
		{"v = f(%s, %s)", []any{one, "a + b"}, "v = f(a if c else b, a + b)"},
		{"v = %s", []any{one}, "v = a if c else b"},
		{"if %s:", []any{one}, "if a if c else b:"},
		{"if %s and x:", []any{"a or b"}, "if (a or b) and x:"},
		{"if not %s:", []any{"a == b"}, "if not a == b:"},
		{"if not %s:", []any{"a and b"}, "if not (a and b):"},
		{"%s%s%s", []any{"if ", "a and b", ":"}, "if a and b:"},
		{"%s%s%s", []any{"v = x and ", "a or b", ""}, "v = x and (a or b)"},
		{"return %s == 0", []any{"a == b"}, "return (a == b) == 0"},
		{"v = -1 if %s else 0", []any{one}, "v = -1 if (a if c else b) else 0"},
		{"v = %s if x else %s", []any{"a + 1", "-3"}, "v = (a + 1) if x else -3"},
		{"v = %s.to_i()", []any{"a + b"}, "v = (a + b).to_i()"},
		{"# not %s", []any{"a and b"}, "# not a and b"},
		{"v = %d + %s", []any{2, "x"}, "v = 2 + x"},
	} {
		if got := written(c.format, c.a...); got != c.want {
			t.Errorf("%s of %v gives\n%s, not\n%s", c.format, c.a, got, c.want)
		}
	}
	if got := choice("a if x else b", "c", "d or e"); got != "(a if x else b) if c else (d or e)" {
		t.Errorf("one of two inside one of two: %s", got)
	}
}

// bareChoices gives what is wrong with the choices (a if c else b) in a line of GDScript: between one bracket, comma or
// assignment and the next there is one at most, and no operator stands in either arm outside brackets (choice).
func bareChoices(line string) (wrong []string) {
	type group struct {
		ifs, elses int
		operand    bool
		op         string // an operator of the arm being read
	}
	all := []group{{}}
	g := func() *group { return &all[len(all)-1] }
	end := func() { // one expression ends
		if g().ifs != g().elses {
			wrong = append(wrong, "an if without its else")
		}
		if g().elses > 0 && g().op != "" {
			wrong = append(wrong, g().op+" in the second arm")
		}
	}
	for i, t := range token.FindAllString(line, -1) {
		if strings.HasPrefix(t, "#") {
			break
		}
		switch t {
		case "(", "[", "{":
			all = append(all, group{})
			continue
		case ")", "]", "}":
			end()
			if len(all) == 1 {
				return append(wrong, "a bracket too many")
			}
			all = all[:len(all)-1]
		case ",", ":", "=", ":=", "return", "+=", "-=":
			end()
			*g() = group{}
			continue
		case "if":
			if i == 0 {
				continue // the statement
			}
			if g().ifs++; g().ifs > 1 {
				wrong = append(wrong, "a second if")
			} else if g().op != "" {
				wrong = append(wrong, g().op+" in the first arm")
			}
			g().op = ""
		case "else":
			if i == 0 {
				continue // the statement
			}
			g().elses++
			g().op = "" // the condition's, which stands between if and else
		default:
			if precOf(t, g().operand) > pUnary {
				g().op = t
			}
		}
		g().operand = isOperand(t)
	}
	end()
	return wrong
}

// statements gives a file's lines, each joined with those after it up to its last closing bracket, which are then empty; comments are left out.
func statements(text string) []string {
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		depth, at := 0, i
		for ; i < len(lines); i++ {
			var ts []string
			for _, t := range token.FindAllString(lines[i], -1) {
				if t[0] == '#' {
					break
				}
				ts = append(ts, t)
				switch t {
				case "(", "[", "{":
					depth++
				case ")", "]", "}":
					depth--
				}
			}
			if i == at {
				lines[i] = strings.Join(ts, " ")
			} else {
				lines[at], lines[i] = lines[at]+" "+strings.Join(ts, " "), ""
			}
			if depth <= 0 {
				break
			}
		}
	}
	return lines
}

// TestBareChoices: what bareChoices finds, the review's line and the nested one first.
func TestBareChoices(t *testing.T) {
	for line, want := range map[string]int{
		"e.vel.y = Support.f32(e.vel.y + FLOAT_0_48 if e.vars.get(12, 0) != 0 else FLOAT_0_53)": 1, "v = a if c1 else b if c2 else d": 1, "v = f(a if c else b * s)": 1,
		"e.vel.y = Support.f32(e.vel.y + (FLOAT_0_48 if e.vars.get(12, 0) != 0 else FLOAT_0_53))": 0, "v = (a if c1 else b) if c2 else d": 0, "v = f(-a if c == 1 and d else -b, x + 1)": 0,
		"if a or b:": 0, "if (a if c else b) == 2: # x + y if z": 0, "if a + 1 if c else b:": 1, "return not a if c else b": 1, "elif a > b:": 0, "else:": 0} {
		if got := bareChoices(line); (len(got) > 0) != (want > 0) {
			t.Errorf("%s: %q", line, got)
		}
	}
}

// TestWrittenBrackets reads every line the plain and the fallback form write, of the synthetic fixtures, Bola and the characters beside the
// repository, when they are there, each without its refused units: none has a choice whose arms an operator beside it could take in.
func TestWrittenBrackets(t *testing.T) {
	var defs []string
	for _, pat := range []string{"../../tests/synthetic-fixtures/*/*.def", "../../chars/*/*.def", "../../chars/*/*/*.def", "../../../community-chars/*/*.def",
		"../../../community-chars/*/*/*.def", "../../../engines/mugen-1.1b1/mugen-1.1b1/chars/*/*.def"} {
		m, _ := filepath.Glob(filepath.FromSlash(pat))
		for _, def := range m {
			b, err := os.ReadFile(def)
			if err != nil {
				t.Fatal(err)
			}
			if regexp.MustCompile(`(?im)^\s*cmd\s*=`).Match(b) && regexp.MustCompile(`(?im)^\s*cns\s*=`).Match(b) {
				defs = append(defs, def)
			}
		}
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan bool, 8)
	read, lines, choices := 0, 0, 0
	var not []string
	for _, def := range defs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- true
			defer func() { <-slots }()
			ch, _, err := compileChild(t, def)
			if err != nil {
				mu.Lock()
				defer mu.Unlock()
				not = append(not, filepath.Base(def))
				return
			}
			for _, fallback := range []bool{false, true} {
				files, err := emitWhatPlays(ch, fallback)
				mu.Lock()
				if (err != nil) != (filepath.Base(def) == "vgunported.def") { // which is there to be refused
					t.Errorf("%s: %v", def, err)
				}
				read++
				for name, b := range files {
					if !strings.HasSuffix(name, ".gd") || !strings.Contains(string(b), " else ") {
						continue
					}
					for i, l := range statements(string(b)) {
						if l == "" {
							continue
						}
						lines++
						if strings.Contains(l, " else ") {
							choices++
						}
						for _, w := range bareChoices(l) {
							t.Errorf("%s, %s:%d: %s: %s", filepath.Base(def), name, i+1, w, strings.TrimSpace(l))
						}
					}
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	sort.Strings(not)
	t.Logf("%d characters, %d forms read, %d lines, %d of them with a choice; not compiled: %v", len(defs), read, lines, choices, not)
	if choices < 100 {
		t.Errorf("only %d lines with a choice: the test read too little", choices)
	}
}

// emitWhatPlays writes a character without the units the backend refuses (censusReasons).
func emitWhatPlays(ch *ir.Character, fallback bool) (map[string][]byte, error) {
	skip := map[string]string{}
	for unit, why := range censusReasons(ch) {
		if len(why) > 0 {
			skip[unit] = "refused"
		}
	}
	out, err := Emit(ch, "one", Options{Fallback: fallback, Skip: skip, FileName: func(p string) string { return path.Base(strings.ReplaceAll(p, "\\", "/")) }})
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	return out.Files, nil
}
