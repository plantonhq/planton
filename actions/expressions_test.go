package actions

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"
)

// GitHub evaluates every ${{ ... }} in an action's metadata before a single
// step runs -- in a run script and in a quoted help message alike; a
// backslash in front escapes nothing -- and refuses to load the whole action
// when an expression names a context the action cannot see. A composite
// action sees no `needs`, `secrets` or `vars`: those belong to the workflow
// that calls it. So one such expression anywhere fails every job that uses
// the action at "Set up job", with nothing the job itself can do about it.
//
// This test reads every action under actions/ the way GitHub does and holds
// each expression to the contexts a composite action has. It runs in CI
// (.github/workflows/lint.actions.yaml) on every change to actions/.
//
// To fix a failure: write the value without expression syntax (a help
// message names `needs.<job>.outputs.<name>` as plain text, never inside
// ${{ }}), or take it as an input of the action. Never widen the allowlist
// for a context GitHub does not give a composite action.

// The contexts a composite action's metadata may name, per GitHub's
// "Contexts availability" table for actions.
var compositeContexts = set("inputs", "steps", "env", "github", "runner", "job", "strategy", "matrix")

// The contexts an input's default may name: it is evaluated before the
// action's own inputs and steps exist.
var inputDefaultContexts = set("github", "strategy", "matrix", "job", "runner")

// GitHub's expression functions and literals, which look like names but are
// not contexts.
var expressionWords = set(
	"contains", "startsWith", "endsWith", "format", "join", "toJSON", "fromJSON", "hashFiles",
	"success", "always", "cancelled", "failure",
	"true", "false", "null",
)

var (
	expressionPattern = regexp.MustCompile(`(?s)\$\{\{(.*?)\}\}`)
	stringLiteral     = regexp.MustCompile(`'(?:[^']|'')*'`)
	// A name GitHub would resolve: not a property after a dot, and not a
	// number.
	namePattern = regexp.MustCompile(`(^|[^.\w-])([A-Za-z_][\w-]*)`)
)

func TestActions_nameOnlyContextsACompositeActionHas(t *testing.T) {
	files, err := filepath.Glob("*/action.yml")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no actions found under actions/*/action.yml -- the test must run from the actions directory")
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, finding := range expressionFindings(t, raw) {
			t.Errorf("%s: %s", file, finding)
		}
	}
}

func TestExpressionFindings_refusesWhatGitHubRefuses(t *testing.T) {
	cases := []struct {
		name    string
		action  string
		refused string
	}{
		{
			name: "a help message that writes an expression in a run script",
			action: `runs:
  using: composite
  steps:
    - shell: bash
      run: |
        problem "add:  run: \${{ needs.<approval job>.outputs.run }}"`,
			refused: "needs",
		},
		{
			name: "a forbidden context after an allowed one",
			action: `runs:
  using: composite
  steps:
    - shell: bash
      if: ${{ steps.x.outputs.mode == 'a' && needs.y.result == 'success' }}
      run: echo`,
			refused: "needs",
		},
		{
			name: "a secret",
			action: `runs:
  using: composite
  steps:
    - shell: bash
      env:
        TOKEN: ${{ secrets.X }}
      run: echo`,
			refused: "secrets",
		},
		{
			name: "a bare if, which GitHub reads as an expression",
			action: `runs:
  using: composite
  steps:
    - shell: bash
      if: vars.ENABLED == 'true'
      run: echo`,
			refused: "vars",
		},
		{
			name: "an input default naming the action's own steps",
			action: `inputs:
  commit:
    default: ${{ steps.x.outputs.sha }}
runs:
  using: composite
  steps: []`,
			refused: "steps",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			findings := expressionFindings(t, []byte(tc.action))
			named := false
			for _, finding := range findings {
				named = named || strings.Contains(finding, fmt.Sprintf("names '%s'", tc.refused))
			}
			if !named {
				t.Fatalf("want a finding naming '%s', got %q", tc.refused, findings)
			}
		})
	}
}

func TestExpressionFindings_passesWhatTheActionsUse(t *testing.T) {
	action := `inputs:
  commit:
    default: ${{ github.sha }}
  branch:
    default: ${{ github.ref_name }}
outputs:
  run:
    value: ${{ steps.request.outputs.run }}
runs:
  using: composite
  steps:
    - shell: bash
      if: ${{ steps.gate.outputs.mode == 'connected' && inputs.register == 'true' }}
      working-directory: ${{ inputs.working-directory }}
      env:
        IN_ORG: ${{ inputs.org }}
        LABEL: ${{ format('{0}-{1}', inputs.org, 'needs') }}
      run: echo "the job's needs are its own"`
	if findings := expressionFindings(t, []byte(action)); len(findings) != 0 {
		t.Fatalf("want no findings, got %q", findings)
	}
}

// expressionFindings reads an action's metadata as GitHub does and names
// every expression that reaches for a context the action cannot see.
func expressionFindings(t *testing.T, raw []byte) []string {
	t.Helper()
	var doc interface{}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("the action does not parse: %v", err)
	}
	var findings []string
	walk(doc, "", func(path, value string) {
		allowed := compositeContexts
		if strings.HasPrefix(path, "inputs.") && strings.HasSuffix(path, ".default") {
			allowed = inputDefaultContexts
		}
		expressions := expressionsIn(path, value)
		for _, expression := range expressions {
			for _, name := range contextNames(expression) {
				if !allowed[name] {
					findings = append(findings, fmt.Sprintf("%s: ${{ %s }} names '%s', which a composite action cannot see there",
						path, strings.TrimSpace(expression), name))
				}
			}
		}
	})
	sort.Strings(findings)
	return findings
}

// expressionsIn returns the expressions GitHub evaluates in one value: each
// ${{ ... }}, and a step's whole `if:` when it carries none.
func expressionsIn(path, value string) []string {
	var expressions []string
	for _, match := range expressionPattern.FindAllStringSubmatch(value, -1) {
		expressions = append(expressions, match[1])
	}
	if len(expressions) == 0 && strings.HasSuffix(path, ".if") {
		expressions = append(expressions, value)
	}
	return expressions
}

// contextNames returns the top-level names an expression resolves, leaving
// out string literals, properties, functions and literals.
func contextNames(expression string) []string {
	bare := stringLiteral.ReplaceAllString(expression, "''")
	var names []string
	for _, match := range namePattern.FindAllStringSubmatch(bare, -1) {
		if !expressionWords[match[2]] {
			names = append(names, match[2])
		}
	}
	return names
}

// walk visits every string in the document with its dotted path.
func walk(node interface{}, path string, visit func(path, value string)) {
	switch v := node.(type) {
	case map[string]interface{}:
		for key, child := range v {
			walk(child, join(path, key), visit)
		}
	case []interface{}:
		for i, child := range v {
			walk(child, join(path, fmt.Sprint(i)), visit)
		}
	case string:
		visit(path, v)
	}
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}
