package main

// "Copied verbatim" as a check: each part of ikemen_ops.go, ikemen_char.go, ikemen_cmd.go, ikemen_blend.go,
// ikemen_palfx.go, ikemen_camera.go, ikemen_push.go, ikemen_edge.go, ikemen_hit.go, ikemen_hitresult.go, ikemen_ko.go, ikemen_state.go, ikemen_bind.go, ikemen_pause.go, ikemen_shake.go, ikemen_explod.go, ikemen_image.go and ikemen_proj.go, and the compiler's compiler/stage/ikemen_stage.go, the lines between one "// <file> <lines>" marker and the next (or the line
// "// end of copy"), must be the lines it cites from IKEMEN GO's source at v1.0.0, unchanged. Written for vibugen.
//
//	VG_IKEMEN_SRC=<ikemen-go-src/src> go test -run Verbatim -v
//
// VG_IKEMEN_SRC defaults to the engines folder beside the repository. Allowed edits: none. What the copies reach
// outside themselves is in stubs.go and stubs_char.go, not in the copies.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// endMarker ends a part copied from inside a function, before the lines vibugen wrote around it.
const endMarker = "// end of copy"

var markerRe = regexp.MustCompile(`^// ([a-z_]+\.go) ([0-9]+-[0-9]+(?:, [0-9]+-[0-9]+)*)(?::.*)?$`)

type part struct {
	file, ranges string
	copied       []string
}

func parts(copyFile string) ([]part, error) {
	b, err := os.ReadFile(copyFile)
	if err != nil {
		return nil, err
	}
	var ps []part
	open := false // inside a part: from its marker to the next marker or to an end marker
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if m := markerRe.FindStringSubmatch(l); m != nil {
			ps = append(ps, part{file: m[1], ranges: m[2]})
			open = true
		} else if l == endMarker {
			open = false
		} else if open {
			ps[len(ps)-1].copied = append(ps[len(ps)-1].copied, strings.TrimRight(l, " \t"))
		}
	}
	for i := range ps {
		ps[i].copied = trimEnd(ps[i].copied)
	}
	return ps, nil
}

func trimEnd(ls []string) []string {
	for len(ls) > 0 && ls[len(ls)-1] == "" {
		ls = ls[:len(ls)-1]
	}
	return ls
}

// cited gives the source lines a part cites, its ranges joined by one blank line.
func cited(src string, p part) ([]string, error) {
	b, err := os.ReadFile(filepath.Join(src, p.file))
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	var out []string
	for _, r := range strings.Split(p.ranges, ", ") {
		ab := strings.SplitN(r, "-", 2)
		a, _ := strconv.Atoi(ab[0])
		z, _ := strconv.Atoi(ab[1])
		if a < 1 || z > len(lines) || a > z {
			return nil, fmt.Errorf("%s %s: outside the file", p.file, r)
		}
		if len(out) > 0 {
			out = append(out, "")
		}
		for _, l := range lines[a-1 : z] {
			out = append(out, strings.TrimRight(l, " \t"))
		}
	}
	return out, nil
}

// differences lists, line by line, where got differs from want.
func differences(want, got []string) []string {
	var d []string
	n := len(want)
	if len(got) > n {
		n = len(got)
	}
	for i := 0; i < n; i++ {
		var w, g string
		if i < len(want) {
			w = want[i]
		}
		if i < len(got) {
			g = got[i]
		}
		if w != g || i >= len(want) || i >= len(got) {
			d = append(d, fmt.Sprintf("line %d: source %q, copy %q", i+1, w, g))
		}
	}
	return d
}

func ikemenSrc() string {
	if s := os.Getenv("VG_IKEMEN_SRC"); s != "" {
		return s
	}
	return filepath.Join("..", "..", "..", "..", "..", "engines", "ikemen-go-src", "src")
}

func TestVerbatim(t *testing.T) {
	src := ikemenSrc()
	if _, err := os.Stat(filepath.Join(src, "bytecode.go")); err != nil {
		skipOrFail(t, fmt.Sprintf("IKEMEN GO's source is not at %s (VG_IKEMEN_SRC)", src))
	}
	total := 0
	for _, f := range []string{"ikemen_ops.go", "ikemen_char.go", "ikemen_cmd.go", "ikemen_blend.go", "ikemen_palfx.go",
		"ikemen_camera.go", "ikemen_push.go", "ikemen_edge.go", "ikemen_hit.go",
		"ikemen_hitresult.go", "ikemen_ko.go", "ikemen_state.go", "ikemen_bind.go", "ikemen_pause.go", "ikemen_shake.go",
		"ikemen_explod.go", "ikemen_image.go", "ikemen_proj.go", filepath.Join("..", "..", "..", "..", "compiler", "stage", "ikemen_stage.go")} {
		ps, err := parts(f)
		if err != nil {
			t.Fatal(err)
		}
		if len(ps) == 0 {
			t.Errorf("%s: no part marked", f)
		}
		for _, p := range ps {
			want, err := cited(src, p)
			if err != nil {
				t.Error(err)
				continue
			}
			d := differences(want, p.copied)
			total += len(p.copied)
			if len(d) == 0 {
				t.Logf("%s, %s %s: %d lines, identical", f, p.file, p.ranges, len(p.copied))
				continue
			}
			t.Errorf("%s, %s %s: %d lines differ, and no edit is allowed:\n%s", f, p.file, p.ranges, len(d),
				strings.Join(d, "\n"))
		}
	}
	t.Logf("%d copied lines checked", total)
	// The check can fail: one changed line in a copy must be reported.
	ps, _ := parts("ikemen_char.go")
	p := ps[0]
	want, _ := cited(src, p)
	altered := append([]string(nil), p.copied...)
	altered[len(altered)/2] += " // changed"
	if len(differences(want, altered)) != 1 {
		t.Errorf("a planted change to %s %s was not reported as one difference", p.file, p.ranges)
	}
	// The end marker ends a part: the copy of System.action's limits is followed by lines vibugen wrote, which must
	// not count, and a part that stops a line early must be reported.
	cps, _ := parts("ikemen_camera.go")
	for _, p := range cps {
		if p.file == "system.go" && strings.HasPrefix(p.ranges, "2906") {
			want, _ := cited(src, p)
			if len(differences(want, p.copied)) != 0 {
				t.Errorf("the part before an end marker took lines after it")
			}
			if len(differences(want, p.copied[:len(p.copied)-1])) == 0 {
				t.Errorf("a part one line short was not reported")
			}
		}
	}
}

// skipOrFail skips a check whose input is not here, or fails it under VG_REQUIRE=1: a full local run must not read a
// check that could not run as a pass.
func skipOrFail(t *testing.T, why string) {
	t.Helper()
	if os.Getenv("VG_REQUIRE") == "1" {
		t.Fatalf("VG_REQUIRE=1, and this check cannot run: %s", why)
	}
	t.Skip(why)
}
