//go:build go1.22

package godot

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"vibugen/compiler/ir"
)

// floatLit writes a float32 so that GDScript holds exactly that value as its double.
//
// GDScript's parser does not read every decimal float exactly (run in 4.7.2; 4.8 misreads as many of a like sample).
// Of the shortest decimals of k/10, k/100 and k/1000 as float32 (0.10000000149011612 for 0.1), it misreads 2 % by a
// bit, and of random float32 values 14 %. It
// reads exactly every integer-valued literal below 10^15 and every exact dyadic decimal (2.5, 0.0009765625), 480,000
// of them. So a float whose shortest decimal is its exact value, with few enough digits, is written as that decimal;
// any other is a static variable of the file, made from its float32 bits and named after its shortest float32
// decimal: 0.1 is FLOAT_0_1. Negative zero is support.gd's NEG_ZERO: GDScript keeps one constant for 0.0 and -0.0
// within a function.
func floatLit(f float32) string {
	d := float64(f)
	switch {
	case math.IsInf(d, 1):
		return "INF"
	case math.IsInf(d, -1):
		return "-INF"
	case math.IsNaN(d):
		return "NAN"
	case d == 0 && math.Signbit(d):
		return "Support.NEG_ZERO"
	case d == 0:
		return "0.0"
	}
	if s, ok := exactDecimal(d); ok {
		return s
	}
	return floatName(f)
}

// exactDecimal gives d's shortest decimal when that decimal is d's exact value and within what GDScript was seen to
// read exactly: an integer below 10^15, or a decimal of up to 12 significant digits.
func exactDecimal(d float64) (string, bool) {
	s := strconv.FormatFloat(d, 'f', -1, 64)
	exact, ok := new(big.Rat).SetString(s)
	if !ok || exact.Cmp(new(big.Rat).SetFloat64(d)) != 0 {
		return "", false
	}
	digits := strings.TrimLeft(strings.ReplaceAll(strings.TrimPrefix(s, "-"), ".", ""), "0")
	if strings.Contains(s, ".") {
		if len(digits) > 12 {
			return "", false
		}
		return s, true
	}
	if math.Abs(d) >= 1e15 {
		return "", false
	}
	return s + ".0", true
}

// floatName names a float32 after its shortest float32 decimal: 0.1 is FLOAT_0_1, -1.5e-30 is FLOAT_MINUS_1_5E_MINUS_30.
func floatName(f float32) string {
	s := strconv.FormatFloat(float64(f), 'g', -1, 32)
	s = strings.NewReplacer("-", "MINUS_", ".", "_", "e+", "E", "e", "E_").Replace(s)
	return "FLOAT_" + s
}

var floatNameRe = regexp.MustCompile(`\bFLOAT_[A-Z0-9_]+\b`)

// floatOfName reads a name floatName wrote back to its float32.
func floatOfName(name string) (float32, error) {
	s := strings.TrimPrefix(name, "FLOAT_")
	s = strings.NewReplacer("E_MINUS_", "e-", "MINUS_", "-", "E", "e+", "_", ".").Replace(s)
	f, err := strconv.ParseFloat(s, 32)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return float32(f), nil
}

// floatVars declares the static variables of the named floats a file's text uses, each made from its bits.
func floatVars(text string) (string, error) {
	names := floatNameRe.FindAllString(text, -1)
	sort.Strings(names)
	var b strings.Builder
	last := ""
	for _, n := range names {
		if n == last {
			continue
		}
		last = n
		f, err := floatOfName(n)
		if err != nil {
			return "", err
		}
		if floatName(f) != n {
			return "", fmt.Errorf("%s reads back as %v, named %s", n, f, floatName(f))
		}
		fmt.Fprintf(&b, "static var %s := Support.f32_from_bits(0x%08x)\n", n, math.Float32bits(f))
	}
	if b.Len() == 0 {
		return "", nil
	}
	return "# Floats GDScript does not read exactly as decimals, each made from its float32 bits.\n" + b.String(), nil
}

func intLit(i int64) string { return strconv.FormatInt(i, 10) }

// textLit is a GDScript string literal of a text's bytes: UTF-8 as it is, with quotes, backslashes and control
// characters escaped, and a byte that is not part of UTF-8 as the code point of its value (\u00XX), so a name the
// generated code reads and the name the data holds are written the same way.
func textLit(t ir.Text) string { return quoted(t, false) }

// tresLit is the same string in a Godot text resource (.tres), whose reader takes \u00XX above \u007f as a byte of
// UTF-8, not as a code point (Godot 4.7.2 and 4.8 read "\u00e9" as U+FFFD): there a byte that is not part of UTF-8 is written
// as the code point of its value itself, so the resource holds the string textLit's literal makes.
func tresLit(t ir.Text) string { return quoted(t, true) }

func quoted(t ir.Text, tres bool) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(t); {
		r, size := utf8.DecodeRune(t[i:])
		switch {
		case r == utf8.RuneError && size <= 1 && tres:
			b.WriteRune(rune(t[i]))
		case r == utf8.RuneError && size <= 1:
			fmt.Fprintf(&b, "\\u%04x", t[i])
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u%04x", r)
		default:
			b.WriteRune(r)
		}
		i += size
	}
	b.WriteByte('"')
	return b.String()
}
