package ruleregex

import "regexp"

// Rule identifiers. Stable: baseline.yaml entries reference them.
const (
	RuleFlagNotAtStart   = "flag-not-at-start"
	RuleFlagUnsupported  = "flag-unsupported"
	RuleScopedFlagGroup  = "scoped-flag-group"
	RuleUnicodeClass     = "unicode-class"
	RulePosixClass       = "posix-class"
	RuleTextAnchor       = "text-anchor"
	RulePythonNamedGroup = "python-named-group"
)

var ruleFixes = map[string]string{
	RuleFlagNotAtStart:   "move the inline flag group to the very start of the pattern, before ^: '(?i)^admin$', which RE2 reads the same and the browser can lift",
	RuleFlagUnsupported:  "use only the flags i, m and s, the ones the browser's RegExp takes",
	RuleScopedFlagGroup:  "drop the scoped flag group (?flags:...); write the alternatives out, or put the flag at the pattern's start",
	RuleUnicodeClass:     "replace \\p{...} with an explicit class: the browser's RegExp has no u flag, so \\p matches the letter p",
	RulePosixClass:       "replace [[:class:]] with its explicit class ([ \\t\\n\\r\\f\\v] for space, [A-Za-z0-9] for alnum)",
	RuleTextAnchor:       "use ^ and $ instead of \\A and \\z, which the browser's RegExp doesn't know",
	RulePythonNamedGroup: "use (?<name>...) instead of (?P<name>...), or a plain group",
}

var (
	// An inline flag group, (?i) or (?is) or (?-i): the flags, then the group's end.
	inlineFlags = regexp.MustCompile(`\(\?([a-zA-Z-]+)\)`)
	// A scoped flag group, (?i:...). A plain non-capturing group (?:...) has no flags.
	scopedFlags = regexp.MustCompile(`\(\?[a-zA-Z-]+:`)
	// An escape preceded by an even run of backslashes (so not itself escaped).
	unicodeClass = regexp.MustCompile(`(^|[^\\])(\\\\)*\\[pP]`)
	textAnchor   = regexp.MustCompile(`(^|[^\\])(\\\\)*\\[Az]`)
	posixClass   = regexp.MustCompile(`\[\[:[a-z]+:\]`)
	pythonGroup  = regexp.MustCompile(`\(\?P<`)
	allowedFlags = regexp.MustCompile(`^[ims]+$`)
)

// Inspect returns the rules a pattern breaks, in a stable order. The pattern is
// the regular expression exactly as the engines receive it.
func Inspect(pattern string) []string {
	var out []string
	for _, loc := range inlineFlags.FindAllStringSubmatchIndex(pattern, -1) {
		if loc[0] != 0 {
			out = appendOnce(out, RuleFlagNotAtStart)
		}
		if !allowedFlags.MatchString(pattern[loc[2]:loc[3]]) {
			out = appendOnce(out, RuleFlagUnsupported)
		}
	}
	checks := []struct {
		re   *regexp.Regexp
		rule string
	}{
		{scopedFlags, RuleScopedFlagGroup},
		{unicodeClass, RuleUnicodeClass},
		{posixClass, RulePosixClass},
		{textAnchor, RuleTextAnchor},
		{pythonGroup, RulePythonNamedGroup},
	}
	for _, c := range checks {
		if c.re.MatchString(pattern) {
			out = appendOnce(out, c.rule)
		}
	}
	return out
}

func appendOnce(list []string, rule string) []string {
	for _, r := range list {
		if r == rule {
			return list
		}
	}
	return append(list, rule)
}
