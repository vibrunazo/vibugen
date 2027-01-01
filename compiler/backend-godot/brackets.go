//go:build go1.22

package godot

import (
	"fmt"
	"regexp"
	"strings"
)

// GDScript's operator precedence, tightest first: a piece of code needs parentheses beside an operator that binds tighter
// than its own loosest one.
const (
	pAtom    = iota // a name, a literal of 0 or more, a call, an index
	pUnary          // -x, ~x
	pMul            // * / %
	pAdd            // + -
	pBitAnd         // &
	pBitXor         // ^
	pBitOr          // |
	pCmp            // == != < <= > >=
	pNot            // not
	pAnd            // and
	pOr             // or
	pTernary        // a if c else b
)

var token = regexp.MustCompile(`&?"(?:[^"\\]|\\.)*"|[A-Za-z_]\w*|\d[\d.]*e[-+]?\d+|\d[\w.]*|[-+*/%&|^=!<>:]=|<<|>>|\S`)

// precOf gives the precedence of a token as an operator, after an operand or not; pAtom when it is none. A shift, which
// nothing here writes, counts as the loosest.
func precOf(t string, operand bool) int {
	switch t {
	case "-", "+":
		if !operand {
			return pUnary
		}
		return pAdd
	case "~":
		return pUnary
	case "*", "/", "%":
		return pMul
	case "&":
		return pBitAnd
	case "^":
		return pBitXor
	case "|":
		return pBitOr
	case "==", "!=", "<", "<=", ">", ">=", "in", "is", "as":
		return pCmp
	case "not":
		return pNot
	case "and":
		return pAnd
	case "or":
		return pOr
	case "if", "else", "<<", ">>":
		return pTernary
	}
	return pAtom
}

// isOperand says whether a token ends an operand, so that a - after it subtracts.
func isOperand(t string) bool {
	c := t[len(t)-1]
	return precOf(t, true) == pAtom && (c == ')' || c == ']' || c == '}' || c == '"' || c == '_' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z')
}

// loosest gives the precedence of the loosest operator code has outside its own brackets. It is read from the text, so no
// place that writes code has to say it, and none can forget to.
func loosest(code string) int {
	depth, p, operand := 0, pAtom, false
	for _, t := range token.FindAllString(code, -1) {
		switch t {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
		default:
			if depth == 0 {
				p = max(p, precOf(t, operand))
			}
		}
		operand = isOperand(t)
	}
	return p
}

// beside gives code as an operand of an operator of precedence p: on its right side, an operator of the same precedence
// also needs parentheses (GDScript's operators group left to right); comparisons never chain.
func beside(code string, p int, right bool) string {
	if q := loosest(code); q > p || q == p && (right || p == pCmp || p == pUnary) {
		return "(" + code + ")"
	}
	return code
}

// in is beside for a value.
func in(v val, p int, right bool) string { return beside(v.code, p, right) }

// choice writes a if c else b. Either arm stands in parentheses when it has an operator, so that written code shows what is
// chosen: a bare `v + a if c else b`, which GDScript reads as `(v + a) if c else b`, is then always a mistake
// (TestWrittenBrackets).
func choice(a, c, b string) string {
	return arm(a) + " if " + beside(c, pOr, false) + " else " + arm(b)
}

// arm gives code as what a choice chooses.
func arm(code string) string {
	if loosest(code) > pUnary {
		return "(" + code + ")"
	}
	return code
}

// isWhole says whether code is an expression, and not a line's beginning (`if `, `e.ctrl = `) or an operator.
func isWhole(code string) bool {
	ts := token.FindAllString(code, -1)
	return isOperand(ts[len(ts)-1]) && (precOf(ts[0], false) == pUnary || precOf(ts[0], false) == pAtom || ts[0] == "not")
}

var verb = regexp.MustCompile(`%[-+0-9.]*[a-zA-Z%]`)

// written is fmt.Sprintf for a line of GDScript: what a %s puts beside an operator, the format's own or one another %s puts
// there, stands in parentheses where it needs them.
func written(format string, a ...any) string {
	plain := fmt.Sprintf(format, a...)
	if strings.HasPrefix(strings.TrimSpace(plain), "#") {
		return plain
	}
	var texts []string
	var values []bool
	at, n := 0, 0
	for _, m := range verb.FindAllStringIndex(format, -1) {
		texts, values = append(texts, format[at:m[0]]), append(values, false)
		at = m[1]
		if v := format[m[0]:m[1]]; v == "%%" {
			texts, values = append(texts, "%"), append(values, false)
		} else if n < len(a) {
			texts, values = append(texts, fmt.Sprintf(v, a[n])), append(values, v == "%s")
			n++
		}
	}
	texts, values = append(texts, format[at:]), append(values, false)
	if strings.Join(texts, "") != plain {
		panic("written: a form and its values do not fit: " + plain)
	}
	for i, isValue := range values {
		if !isValue || loosest(texts[i]) == pAtom || !isWhole(texts[i]) {
			continue
		}
		code := texts[i]
		left, right := token.FindAllString(strings.Join(texts[:i], ""), -1), token.FindAllString(strings.Join(texts[i+1:], ""), -1)
		if k := len(left) - 1; k > 0 { // alone, it is the statement's own word: `if %s:`
			switch p := precOf(left[k], isOperand(left[k-1])); {
			case left[k] == "if":
				code = beside(code, pOr, false)
			case left[k] == "else":
				code = arm(code)
			case p > pAtom:
				code = beside(code, p, true)
			}
		}
		if len(right) > 0 && code == texts[i] {
			switch p := precOf(right[0], true); {
			case right[0] == "if":
				code = arm(code)
			case right[0] == "else":
				code = beside(code, pOr, false)
			case p > pAtom, right[0] == ".", right[0] == "[":
				code = beside(code, p, false)
			}
		}
		texts[i] = code
	}
	return strings.Join(texts, "")
}
