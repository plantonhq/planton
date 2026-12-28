// Package awsresourcetypes answers one question about an AWS IAM action:
// which resources can it apply to? AWS's service reference
// (https://servicereference.us-east-1.amazonaws.com) publishes, for every
// action, the resource types its ARNs can name, and for every resource type
// the ARN formats it takes. A policy statement may list several actions and
// several resource patterns, and IAM matches each action only to the
// patterns of its own resource types: `ecs:CreateService` in a statement
// granting `cluster/*`, `service/*/*` and `task-definition/*:*` is granted
// on the service pattern alone. Anything that reads a grant the way IAM
// does -- the runner's reading of AWS's policy simulator, which answers a
// pattern an action cannot apply to as denied -- has to know which pattern
// each action applies to, and this package is where that knowledge lives.
//
// The snapshot (aws-resource-types.yaml) is generated beside this file by
// `make generate-action-inventory ARMS=aws-resource-types`, from the same
// service reference the action inventory one directory up is drawn from,
// and covers exactly the AWS actions the committed runner permissions
// manifests (catalog/*/*/iac/permissions.yaml) name. It is embedded, so a
// consumer needs no file on disk, and lives in its own package so that the
// many importers of the action inventory never carry it. Its conformance
// test holds it to the manifests: an action a manifest names that the
// snapshot does not know fails the test with the refresh command.
//
// A consumer built before a manifest named an action reads it as unknown
// (Applies returns known=false) and keeps whatever reading it had without
// this package -- a snapshot is never a reason to read a grant more
// optimistically than the cloud would.
package awsresourcetypes

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// FileName is the snapshot's name inside this package's directory.
const FileName = "aws-resource-types.yaml"

//go:embed aws-resource-types.yaml
var embedded []byte

// Snapshot is the committed record of AWS's resource types for the actions
// the catalog names.
type Snapshot struct {
	// Services are the per-service records, sorted by prefix.
	Services []Service `yaml:"services"`
}

// Service is one AWS service's record, as its service reference document
// publishes it, narrowed to the actions the catalog names.
type Service struct {
	// Prefix is the IAM action prefix ("ecs" in ecs:CreateService).
	Prefix string `yaml:"prefix"`
	// SourceURL is the service reference document read. It serves
	// latest-only content; provenance is the URL plus the dates below.
	SourceURL string `yaml:"source_url"`
	// SourceModified is the reference index's own modification stamp for
	// the document (UTC, date-only).
	SourceModified string `yaml:"source_modified"`
	// RetrievedOn is the date the document was read (UTC).
	RetrievedOn string `yaml:"retrieved_on"`
	// Actions are every action of this service a manifest names, sorted,
	// without the prefix -- including those that take no resource type,
	// which IAM evaluates against Resource "*" only. Knowing an action that
	// applies to no type is what tells "takes no ARN" from "never heard of".
	Actions []string `yaml:"actions"`
	// ResourceTypes are the types at least one of Actions applies to,
	// sorted by name.
	ResourceTypes []ResourceType `yaml:"resource_types,omitempty"`
}

// ResourceType is one resource type of a service.
type ResourceType struct {
	// Name is the reference's name for the type ("service", "cluster").
	Name string `yaml:"name"`
	// ArnFormats are the type's ARN formats verbatim, placeholders included
	// ("arn:${Partition}:ecs:${Region}:${Account}:service/${ClusterName}/${ServiceName}").
	ArnFormats []string `yaml:"arn_formats"`
	// Actions are the subset of the service's Actions that apply to this
	// type, sorted, without the prefix.
	Actions []string `yaml:"actions"`
}

// parsed is the embedded snapshot, read once on first use: never at
// package init, so an importer that never asks pays nothing.
var parsed = sync.OnceValues(func() (*Snapshot, error) { return Parse(embedded) })

// Load returns the embedded snapshot.
func Load() (*Snapshot, error) { return parsed() }

// Applies reports whether an IAM action ("ecs:CreateService") can apply to
// a resource ARN pattern ("arn:aws:ecs:*:*:service/*/*"): whether some ARN
// the pattern matches is an ARN of a resource type the action takes. known
// is false when the embedded snapshot does not hold the action (a manifest
// newer than this build, or a snapshot that failed to load); the answer is
// then meaningless and the caller keeps the reading it has without it.
//
// Two types are told apart by the literal text that follows the account
// ("service/" against "cluster/"), so the match keeps the ARN's first five
// fields (partition, service, region, account) in step on both sides. A
// format's placeholder stands for any text, empty included, without a ":"
// (the ARN's own field separator), and in those fields without a "/" either,
// while a resource name may hold a path. A pattern's wildcard in those fields
// stays in its field when the pattern writes all five, as every pattern the
// catalog writes does; inside the resource it crosses ":" as IAM's does, so a
// log group's pattern reaches its streams. A pattern that skips fields
// ("arn:aws:ecs:*:task-definition/*", which IAM accepts) lets its wildcard
// span them, as IAM does.
//
// Past that the match leans towards "applies", as with S3's bucket format and
// an object pattern ("arn:aws:s3:::*/*"): a pattern read as not applying when
// it does would let an ungranted resource go unasked. Leaning is not free
// either way: a pattern read as applying when it does not is asked, AWS
// answers it denied by type, and a held action reads as not held. A
// wildcard that slid from the region into the resource once read the runner's
// cluster pattern as a task definition, whose revision adds a sixth colon,
// and so read its ecs:RegisterTaskDefinition as not held.
func Applies(action, pattern string) (applies, known bool) {
	snapshot, err := Load()
	if err != nil {
		return false, false
	}
	return snapshot.Applies(action, pattern)
}

// Applies is the package-level Applies over this snapshot.
func (s *Snapshot) Applies(action, pattern string) (applies, known bool) {
	prefix, name, found := strings.Cut(action, ":")
	if !found {
		return false, false
	}
	svc := s.lookup(strings.ToLower(prefix))
	if svc == nil {
		return false, false
	}
	// IAM matches action names case-insensitively.
	canonical := ""
	for _, published := range svc.Actions {
		if strings.EqualFold(published, name) {
			canonical = published
			break
		}
	}
	if canonical == "" {
		return false, false
	}
	for _, resourceType := range svc.ResourceTypes {
		if !contains(resourceType.Actions, canonical) {
			continue
		}
		for _, format := range resourceType.ArnFormats {
			if overlap(pattern, format) {
				return true, true
			}
		}
	}
	return false, true
}

func (s *Snapshot) lookup(prefix string) *Service {
	i := sort.Search(len(s.Services), func(i int) bool { return s.Services[i].Prefix >= prefix })
	if i < len(s.Services) && s.Services[i].Prefix == prefix {
		return &s.Services[i]
	}
	return nil
}

func contains(sorted []string, value string) bool {
	i := sort.SearchStrings(sorted, value)
	return i < len(sorted) && sorted[i] == value
}

// overlap reports whether some ARN is matched both by an IAM resource
// pattern ("*" any run, "?" any one character, everything else literal and
// case-sensitive, as IAM matches resource ARNs) and by a reference ARN
// format (each "${Name}" placeholder a run, possibly empty, of the
// characters Applies describes, everything else literal). It walks the two as automata
// in step, which is exact for these two grammars.
func overlap(pattern, format string) bool {
	p := patternTokens(pattern)
	f := formatTokens(format)
	type state struct{ i, j int }
	seen := map[state]bool{}
	var stack []state
	push := func(s state) {
		if !seen[s] {
			seen[s] = true
			stack = append(stack, s)
		}
	}
	push(state{0, 0})
	for len(stack) > 0 {
		s := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if s.i == len(p) && s.j == len(f) {
			return true
		}
		// A pattern "*" may match nothing, and so may a placeholder: an
		// AWS-owned resource leaves its account field empty
		// ("arn:aws:ssm:us-east-1::document/AWS-RunShellScript").
		if s.i < len(p) && p[s.i].kind == anyRun {
			push(state{s.i + 1, s.j})
		}
		if s.j < len(f) && f[s.j].kind == placeholder {
			push(state{s.i, s.j + 1})
		}
		if s.i == len(p) || s.j == len(f) {
			continue
		}
		pt, ft := p[s.i], f[s.j]
		if !compatible(pt, ft) {
			continue
		}
		// Both sides consume one character. A pattern run may stay to
		// consume more, and so may a placeholder.
		nextI := s.i + 1
		if pt.kind == anyRun {
			nextI = s.i
		}
		push(state{nextI, s.j + 1})
		if ft.kind == placeholder {
			push(state{nextI, s.j})
		}
	}
	return false
}

type tokenKind int

const (
	literal tokenKind = iota
	anyOne
	anyRun
	placeholder
)

type token struct {
	kind tokenKind
	char byte
	// inPrefix marks a token in the ARN's first five fields: a format's
	// placeholder there never holds a "/", and a pattern's wildcard there
	// never holds a ":" when the pattern writes all five fields.
	inPrefix bool
}

// compatible reports whether one character can satisfy both tokens.
func compatible(p, f token) bool {
	switch {
	case f.kind == placeholder && p.kind == literal:
		return p.char != ':' && !(f.inPrefix && p.char == '/')
	case f.kind == placeholder:
		// A pattern wildcard against a placeholder: some character satisfies both.
		return true
	case p.kind == literal:
		return p.char == f.char
	default:
		// A pattern wildcard against a format literal: anything but the field
		// separator of a field the wildcard is held to.
		return !(p.inPrefix && f.char == ':')
	}
}

// patternTokens reads a pattern. When it writes all five of the ARN's leading
// fields, a wildcard among them is held to its own field (inPrefix).
func patternTokens(pattern string) []token {
	writesEveryField := strings.Count(pattern, ":") >= 5
	tokens := make([]token, 0, len(pattern))
	colons := 0
	for i := 0; i < len(pattern); i++ {
		held := writesEveryField && colons < 5
		switch pattern[i] {
		case '*':
			// Consecutive stars are one run.
			if len(tokens) > 0 && tokens[len(tokens)-1].kind == anyRun {
				continue
			}
			tokens = append(tokens, token{kind: anyRun, inPrefix: held})
		case '?':
			tokens = append(tokens, token{kind: anyOne, inPrefix: held})
		default:
			if pattern[i] == ':' {
				colons++
			}
			tokens = append(tokens, token{kind: literal, char: pattern[i]})
		}
	}
	return tokens
}

func formatTokens(format string) []token {
	tokens := make([]token, 0, len(format))
	colons := 0
	for i := 0; i < len(format); i++ {
		if strings.HasPrefix(format[i:], "${") {
			if end := strings.IndexByte(format[i:], '}'); end > 0 {
				tokens = append(tokens, token{kind: placeholder, inPrefix: colons < 5})
				i += end
				continue
			}
		}
		if format[i] == ':' {
			colons++
		}
		tokens = append(tokens, token{kind: literal, char: format[i]})
	}
	return tokens
}

// Parse strictly reads a snapshot and enforces its invariants: services
// sorted and unique, every list sorted and unique, every type's actions a
// subset of its service's actions, and every type holding at least one ARN
// format and one action.
func Parse(raw []byte) (*Snapshot, error) {
	decoder := yaml.NewDecoder(strings.NewReader(string(raw)))
	decoder.KnownFields(true)
	snapshot := &Snapshot{}
	if err := decoder.Decode(snapshot); err != nil {
		return nil, fmt.Errorf("parse %s: %w", FileName, err)
	}
	if len(snapshot.Services) == 0 {
		return nil, fmt.Errorf("%s: no services -- run `make generate-action-inventory ARMS=aws-resource-types`", FileName)
	}
	for i, svc := range snapshot.Services {
		if svc.Prefix == "" || svc.SourceURL == "" || svc.SourceModified == "" || svc.RetrievedOn == "" {
			return nil, fmt.Errorf("%s: service %q: prefix, source_url, source_modified and retrieved_on are all required", FileName, svc.Prefix)
		}
		if i > 0 && snapshot.Services[i-1].Prefix >= svc.Prefix {
			return nil, fmt.Errorf("%s: services not sorted or duplicated at %q", FileName, svc.Prefix)
		}
		if len(svc.Actions) == 0 {
			return nil, fmt.Errorf("%s: service %q has no actions", FileName, svc.Prefix)
		}
		if err := sortedUnique(svc.Prefix, "actions", svc.Actions); err != nil {
			return nil, err
		}
		for j, resourceType := range svc.ResourceTypes {
			where := svc.Prefix + " " + resourceType.Name
			if resourceType.Name == "" || len(resourceType.ArnFormats) == 0 || len(resourceType.Actions) == 0 {
				return nil, fmt.Errorf("%s: service %q resource type %d: name, arn_formats and actions are all required", FileName, svc.Prefix, j)
			}
			if j > 0 && svc.ResourceTypes[j-1].Name >= resourceType.Name {
				return nil, fmt.Errorf("%s: service %q resource types not sorted or duplicated at %q", FileName, svc.Prefix, resourceType.Name)
			}
			if err := sortedUnique(where, "arn_formats", resourceType.ArnFormats); err != nil {
				return nil, err
			}
			if err := sortedUnique(where, "actions", resourceType.Actions); err != nil {
				return nil, err
			}
			for _, action := range resourceType.Actions {
				if !contains(svc.Actions, action) {
					return nil, fmt.Errorf("%s: %s names action %q, which is not in its service's actions", FileName, where, action)
				}
			}
		}
	}
	return snapshot, nil
}

func sortedUnique(where, list string, values []string) error {
	for i, value := range values {
		if value == "" {
			return fmt.Errorf("%s: %s has an empty entry in %s", FileName, where, list)
		}
		if i > 0 && values[i-1] >= value {
			return fmt.Errorf("%s: %s %s not sorted or duplicated at %q", FileName, where, list, value)
		}
	}
	return nil
}

// header is the snapshot's leading comment, written by Render so every
// regeneration agrees on it.
const header = `# GENERATED -- DO NOT EDIT. Refresh with ` + "`make generate-action-inventory ARMS=aws-resource-types`" + `.
# AWS's own record of which resource types each IAM action applies to, and
# each type's ARN formats, read from the service reference and narrowed to
# the AWS actions the committed runner permissions manifests
# (catalog/*/*/iac/permissions.yaml) name. Source URLs serve latest-only
# content; provenance is the URL plus the retrieval date and the source's
# own modification stamp.
`

// Render writes a snapshot in its canonical byte form.
func Render(snapshot *Snapshot) string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString("services:\n")
	services := append([]Service(nil), snapshot.Services...)
	sort.Slice(services, func(i, j int) bool { return services[i].Prefix < services[j].Prefix })
	for _, svc := range services {
		b.WriteString("  - prefix: " + svc.Prefix + "\n")
		b.WriteString("    source_url: " + svc.SourceURL + "\n")
		b.WriteString("    source_modified: \"" + svc.SourceModified + "\"\n")
		b.WriteString("    retrieved_on: \"" + svc.RetrievedOn + "\"\n")
		writeList(&b, "    ", "actions", svc.Actions)
		if len(svc.ResourceTypes) == 0 {
			continue
		}
		b.WriteString("    resource_types:\n")
		types := append([]ResourceType(nil), svc.ResourceTypes...)
		sort.Slice(types, func(i, j int) bool { return types[i].Name < types[j].Name })
		for _, resourceType := range types {
			b.WriteString("      - name: " + quoted(resourceType.Name) + "\n")
			writeList(&b, "        ", "arn_formats", resourceType.ArnFormats)
			writeList(&b, "        ", "actions", resourceType.Actions)
		}
	}
	return b.String()
}

func writeList(b *strings.Builder, indent, key string, values []string) {
	b.WriteString(indent + key + ":\n")
	sorted := append([]string(nil), values...)
	sort.Strings(sorted)
	for _, value := range sorted {
		b.WriteString(indent + "  - " + quoted(value) + "\n")
	}
}

// quoted renders a value as a double-quoted YAML scalar: ARN formats carry
// "${", ":" and "*", which a plain scalar cannot always hold.
func quoted(value string) string {
	return fmt.Sprintf("%q", value)
}
