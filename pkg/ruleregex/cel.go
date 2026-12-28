package ruleregex

import "strings"

// celPatterns returns the pattern each `matches(...)` call in a CEL expression
// receives, as far as its string literals spell it: the literals inside the
// call's argument, unescaped and joined in order. A pattern built around a
// field's value ('(?i)^' + this.family + '@') keeps its literal parts, which is
// where a flag or a class would be written.
func celPatterns(expr string) []string {
	var out []string
	for i := 0; ; {
		at := strings.Index(expr[i:], "matches(")
		if at < 0 {
			return out
		}
		start := i + at + len("matches(")
		arg, end := callArgument(expr, start)
		if p := joinLiterals(arg); p != "" {
			out = append(out, p)
		}
		i = end
	}
}

// callArgument returns the text from start to the parenthesis that closes the
// call, skipping parentheses inside string literals.
func callArgument(expr string, start int) (string, int) {
	depth := 1
	var quote byte
	for i := start; i < len(expr); i++ {
		c := expr[i]
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				return expr[start:i], i + 1
			}
		}
	}
	return expr[start:], len(expr)
}

// joinLiterals unescapes and joins every quoted literal in a CEL fragment.
func joinLiterals(fragment string) string {
	var b strings.Builder
	for i := 0; i < len(fragment); i++ {
		q := fragment[i]
		if q != '\'' && q != '"' {
			continue
		}
		for i++; i < len(fragment) && fragment[i] != q; i++ {
			if fragment[i] == '\\' && i+1 < len(fragment) {
				i++
				switch fragment[i] {
				case '\\', '\'', '"':
					b.WriteByte(fragment[i])
				default:
					b.WriteByte('\\')
					b.WriteByte(fragment[i])
				}
				continue
			}
			b.WriteByte(fragment[i])
		}
	}
	return b.String()
}
