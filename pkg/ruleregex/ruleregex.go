// Package ruleregex holds every regular expression the catalog's validation
// rules carry to the one dialect all three of the catalog's rule engines read
// alike.
//
// A rule is written once in a kind's proto and enforced three times: by
// protovalidate-go (the CLI and the runner), by protovalidate-java (the control
// plane) and by protovalidate-es in the browser (the console's create wizard and
// edit dialogs). The first two read `matches` and `string.pattern` as RE2. The
// browser's evaluator (@bufbuild/cel's `matches`) hands the pattern to
// JavaScript's RegExp with no `u` flag, after lifting one inline flag group
// from the very start of the pattern. So a pattern RE2 reads can mean something
// else, or nothing, in the console:
//
//   - `^(?i)admin$` throws there ("Invalid group"), and the wizard reports an
//     error on every value; `(?i)^admin$` means the same in RE2 and works.
//   - `\p{L}` without the `u` flag matches the letter `p`, so a rule meant to
//     accept any letter refuses `team`.
//   - `[[:space:]]`, `\z`, `\A` and `(?P<name>` are RE2 syntax JavaScript
//     doesn't have.
//
// Check walks every catalog file's field and message rules and reports each
// pattern that uses one of these. The gate (ruleregex_test.go, the
// lint.rule-regex lane) fails on any finding not in baseline.yaml, so a kind
// can't ship a rule the console misreads.
package ruleregex

import (
	"sort"
	"strings"

	"buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	// Registers every catalog kind's files in the global registry.
	_ "github.com/plantonhq/planton/pkg/catalogkindreflect"
)

// Violation is one pattern in one rule that the browser's evaluator reads
// differently from RE2.
type Violation struct {
	// File is the proto file's path ("catalog/azure/.../spec.proto").
	File string
	// Element is the field or message the rule sits on, by its full name.
	Element string
	// Rule is the stable rule identifier (baseline entries key on it).
	Rule string
	// Pattern is the regular expression as the engines receive it.
	Pattern string
}

// ID is the stable key a baseline entry names.
func (v Violation) ID() string { return v.File + ":" + v.Element + ":" + v.Rule }

// Detail says what the fix is, in plain words.
func (v Violation) Detail() string { return ruleFixes[v.Rule] + " (pattern " + v.Pattern + ")" }

// Pattern is one regular expression one rule hands the engines.
type Pattern struct {
	File    string
	Element string
	Pattern string
}

// Patterns returns every pattern the catalog's registered files' rules carry:
// each field's `string.pattern` (its repeated items', map keys' and values'
// too) and every `matches(...)` in a field's or a message's CEL rules.
func Patterns() []Pattern {
	var out []Pattern
	protoregistry.GlobalFiles.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		if strings.HasPrefix(fd.Path(), "catalog/") {
			out = append(out, messagePatterns(fd.Path(), fd.Messages())...)
		}
		return true
	})
	return out
}

// Check reports every pattern a rule of the catalog carries that the browser
// reads differently from RE2.
func Check() []Violation {
	var out []Violation
	for _, p := range Patterns() {
		for _, rule := range Inspect(p.Pattern) {
			out = append(out, Violation{File: p.File, Element: p.Element, Rule: rule, Pattern: p.Pattern})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return dedupe(out)
}

func messagePatterns(file string, msgs protoreflect.MessageDescriptors) []Pattern {
	var out []Pattern
	for i := 0; i < msgs.Len(); i++ {
		md := msgs.Get(i)
		if rules, ok := proto.GetExtension(md.Options(), validate.E_Message).(*validate.MessageRules); ok && rules != nil {
			out = append(out, celRulePatterns(file, string(md.FullName()), rules.GetCel())...)
		}
		fields := md.Fields()
		for j := 0; j < fields.Len(); j++ {
			fd := fields.Get(j)
			rules, ok := proto.GetExtension(fd.Options(), validate.E_Field).(*validate.FieldRules)
			if !ok || rules == nil {
				continue
			}
			element := string(fd.FullName())
			out = append(out, celRulePatterns(file, element, rules.GetCel())...)
			for _, p := range fieldPatterns(rules) {
				out = append(out, Pattern{File: file, Element: element, Pattern: p})
			}
		}
		out = append(out, messagePatterns(file, md.Messages())...)
	}
	return out
}

// fieldPatterns gathers a field's `string.pattern`, its repeated items' and its
// map keys' and values'.
func fieldPatterns(rules *validate.FieldRules) []string {
	var out []string
	add := func(r *validate.FieldRules) {
		if p := r.GetString().GetPattern(); p != "" {
			out = append(out, p)
		}
	}
	add(rules)
	add(rules.GetRepeated().GetItems())
	add(rules.GetMap().GetKeys())
	add(rules.GetMap().GetValues())
	return out
}

func celRulePatterns(file, element string, rules []*validate.Rule) []Pattern {
	var out []Pattern
	for _, r := range rules {
		for _, p := range celPatterns(r.GetExpression()) {
			out = append(out, Pattern{File: file, Element: element, Pattern: p})
		}
	}
	return out
}

func dedupe(in []Violation) []Violation {
	var out []Violation
	seen := map[string]bool{}
	for _, v := range in {
		if !seen[v.ID()] {
			seen[v.ID()] = true
			out = append(out, v)
		}
	}
	return out
}
