package ruleregex

import (
	"reflect"
	"testing"
)

func TestInspect(t *testing.T) {
	cases := []struct {
		pattern string
		want    []string
	}{
		{`(?i)^(admin|root)$`, nil},
		{`^[a-z][a-z0-9-]*$`, nil},
		{`^(?:a|b)$`, nil},
		{`\\pdf$`, nil}, // an escaped backslash, then the letters "pdf"
		{`^(?i)(admin|root)$`, []string{RuleFlagNotAtStart}},
		{`(?U)^a+$`, []string{RuleFlagUnsupported}},
		{`^(?i:admin)$`, []string{RuleScopedFlagGroup}},
		{`^[\p{L}\p{N}_.-]+$`, []string{RuleUnicodeClass}},
		{`[[:space:]]`, []string{RulePosixClass}},
		{`\Aabc\z`, []string{RuleTextAnchor}},
		{`(?P<name>x)`, []string{RulePythonNamedGroup}},
	}
	for _, c := range cases {
		if got := Inspect(c.pattern); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Inspect(%q) = %v, want %v", c.pattern, got, c.want)
		}
	}
}

func TestCelPatterns(t *testing.T) {
	cases := []struct {
		expr string
		want []string
	}{
		{`this == '' || !this.matches('(?i)^(admin|root)$')`, []string{`(?i)^(admin|root)$`}},
		{`this.service.matches('(?i)^\\.?[a-z_]+$') ? 1 : 2`, []string{`(?i)^\.?[a-z_]+$`}},
		{`x.alias.matches('^(?i)' + this.ami_family + '@')`, []string{`^(?i)@`}},
		{`a.matches("x(y)") && b.matches('z')`, []string{`x(y)`, `z`}},
		{`size(this) > 0`, nil},
	}
	for _, c := range cases {
		if got := celPatterns(c.expr); !reflect.DeepEqual(got, c.want) {
			t.Errorf("celPatterns(%q) = %v, want %v", c.expr, got, c.want)
		}
	}
}
