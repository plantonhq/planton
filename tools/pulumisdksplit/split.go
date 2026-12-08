package main

import (
	"encoding/json"
	"fmt"
	"go/token"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

const (
	// sharedPackage holds the types more than one resource or function uses.
	sharedPackage = "shared"
	// functionsPackage holds the functions that read no resource of their own.
	functionsPackage = "functions"
)

// reservedPackages are the generated SDK's own directories, which no resource
// package may take.
var reservedPackages = map[string]bool{
	sharedPackage:    true,
	functionsPackage: true,
	"config":         true,
	"internal":       true,
}

// schema is the part of a Pulumi package schema the split reads.
type schema struct {
	Name      string                     `json:"name"`
	Version   string                     `json:"version"`
	Resources map[string]json.RawMessage `json:"resources"`
	Functions map[string]json.RawMessage `json:"functions"`
	Types     map[string]json.RawMessage `json:"types"`
}

// splitPlan is where every member of the provider's "index" module goes: the
// name in its token ("dnsRecord" in "cloudflare:index/dnsRecord:DnsRecord")
// to its Go package.
type splitPlan struct {
	provider    string
	version     string
	packageOf   map[string]string
	resources   int
	functions   int
	sharedTypes int
}

// planSplit assigns every resource its own package, every type to the one
// package that uses it (or "shared"), and every function to the resource
// package it reads (or "functions").
func planSplit(raw []byte) (*splitPlan, error) {
	var s schema
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("reading the schema: %w", err)
	}
	if s.Name == "" {
		return nil, fmt.Errorf("the schema names no provider")
	}
	p := &splitPlan{provider: s.Name, version: s.Version, packageOf: map[string]string{}}
	indexName := func(tok string) (string, bool) { return indexMember(s.Name, tok) }

	resourcePackages := map[string]bool{}
	resourcePkg := map[string]string{}
	resourceNames := map[string]string{} // "DnsRecord" -> "dnsrecord"
	for tok := range s.Resources {
		name, ok := indexName(tok)
		if !ok {
			continue
		}
		pkg := strings.ToLower(name)
		if reservedPackages[pkg] || token.Lookup(pkg).IsKeyword() {
			return nil, fmt.Errorf("resource %s would take the reserved Go package name %q", tok, pkg)
		}
		if other, taken := resourcePackages[pkg]; taken && other {
			return nil, fmt.Errorf("two resources share the Go package name %q (one is %s)", pkg, tok)
		}
		resourcePackages[pkg] = true
		resourcePkg[tok] = pkg
		resourceNames[upperFirst(name)] = pkg
		if err := p.assign(name, pkg); err != nil {
			return nil, err
		}
		p.resources++
	}

	functionPkg := map[string]string{}
	for tok := range s.Functions {
		name, ok := indexName(tok)
		if !ok {
			continue
		}
		pkg := functionPackage(name, resourceNames)
		functionPkg[tok] = pkg
		if err := p.assign(name, pkg); err != nil {
			return nil, err
		}
		p.functions++
	}

	typeRefs := map[string][]string{}
	for tok, body := range s.Types {
		typeRefs[tok] = refs(body)
	}
	users := map[string]map[string]bool{}
	use := func(body json.RawMessage, pkg string) {
		for _, t := range closure(refs(body), typeRefs) {
			if users[t] == nil {
				users[t] = map[string]bool{}
			}
			users[t][pkg] = true
		}
	}
	for tok, pkg := range resourcePkg {
		use(s.Resources[tok], pkg)
	}
	for tok, pkg := range functionPkg {
		use(s.Functions[tok], pkg)
	}
	// A type named like a resource ("ListItem", the List resource's item,
	// beside the ListItem resource) lives in that resource's package. The
	// whole SDK holds both in one package, where Go's generator renames the
	// type ("ListItemType"); in the same package here it is renamed the same
	// way, so every Go name stays the official SDK's. Everything the type
	// reaches counts that package as a user too, so nothing it needs is left
	// in a package that imports it: no two packages import each other.
	namesakePkg := map[string]string{}
	for tok, body := range s.Types {
		name, ok := indexName(tok)
		if !ok {
			continue
		}
		if _, owned := p.packageOf[name]; owned {
			continue
		}
		if pkg := strings.ToLower(name); resourcePackages[pkg] {
			namesakePkg[tok] = pkg
			use(body, pkg)
		}
	}
	for tok := range s.Types {
		name, ok := indexName(tok)
		if !ok {
			continue
		}
		if _, owned := p.packageOf[name]; owned {
			// The type shares its token with a resource or function (a
			// function's result type can): a token names one module, so the
			// type lives in that member's package.
			continue
		}
		pkg := sharedPackage
		if namesake, ok := namesakePkg[tok]; ok {
			pkg = namesake
		} else if len(users[tok]) == 1 {
			for only := range users[tok] {
				pkg = only
			}
		} else {
			p.sharedTypes++
		}
		if err := p.assign(name, pkg); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// assign records name's package, refusing a name two members of the index
// module share across packages: a token is rewritten by name alone.
func (p *splitPlan) assign(name, pkg string) error {
	if prev, ok := p.packageOf[name]; ok && prev != pkg {
		return fmt.Errorf("%q names members of two packages (%s and %s)", name, prev, pkg)
	}
	p.packageOf[name] = pkg
	return nil
}

// packages is every Go package the plan generates below the root, sorted.
func (p *splitPlan) packages() []string {
	set := map[string]bool{}
	for _, pkg := range p.packageOf {
		set[pkg] = true
	}
	out := make([]string, 0, len(set))
	for pkg := range set {
		out = append(out, pkg)
	}
	sort.Strings(out)
	return out
}

// splitSchema is the schema with every index token moved to its package's
// module ("cloudflare:dnsrecord/dnsRecord:DnsRecord"), in plain and in
// $ref-encoded form, generating into importBase.
func (p *splitPlan) splitSchema(raw []byte, importBase string) ([]byte, error) {
	re := regexp.MustCompile(regexp.QuoteMeta(p.provider) + `:index(/|%2F)([A-Za-z0-9_]+):`)
	moved := re.ReplaceAllFunc(raw, func(m []byte) []byte {
		parts := re.FindSubmatch(m)
		pkg, ok := p.packageOf[string(parts[2])]
		if !ok {
			// An alias of a resource the schema no longer has: it stays a
			// plain string the SDK carries as it is.
			return m
		}
		return []byte(p.provider + ":" + pkg + string(parts[1]) + string(parts[2]) + ":")
	})
	return withImportBase(moved, importBase)
}

// withImportBase sets the schema's Go import base path, the one setting the
// split changes besides the tokens.
func withImportBase(raw []byte, importBase string) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	language, _ := doc["language"].(map[string]any)
	if language == nil {
		language = map[string]any{}
		doc["language"] = language
	}
	goLang, _ := language["go"].(map[string]any)
	if goLang == nil {
		goLang = map[string]any{}
		language["go"] = goLang
	}
	goLang["importBasePath"] = importBase
	return json.Marshal(doc)
}

// indexMember is the member name of a token in the provider's index module.
func indexMember(provider, tok string) (string, bool) {
	rest, ok := strings.CutPrefix(tok, provider+":index/")
	if !ok {
		return "", false
	}
	name, _, ok := strings.Cut(rest, ":")
	return name, ok && name != ""
}

// refs is every type token a schema node references.
func refs(body json.RawMessage) []string {
	var node any
	if err := json.Unmarshal(body, &node); err != nil {
		return nil
	}
	var out []string
	var walk func(any)
	walk = func(n any) {
		switch v := n.(type) {
		case map[string]any:
			if r, ok := v["$ref"].(string); ok {
				if tok, ok := strings.CutPrefix(r, "#/types/"); ok {
					if decoded, err := url.PathUnescape(tok); err == nil {
						tok = decoded
					}
					out = append(out, tok)
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(node)
	return out
}

// closure is every type the start types reach, themselves included.
func closure(start []string, typeRefs map[string][]string) []string {
	seen := map[string]bool{}
	stack := append([]string(nil), start...)
	for len(stack) > 0 {
		t := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[t] {
			continue
		}
		if _, known := typeRefs[t]; !known {
			continue
		}
		seen[t] = true
		stack = append(stack, typeRefs[t]...)
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	return out
}

// functionPackage is the package of the resource a function reads: the
// longest resource name the function's own name starts with, at a word
// boundary ("getDnsRecord", "getDnsRecords" and "getDnsRecordStats" all read
// DnsRecord; "getZeroTrustTunnelCloudflaredToken" reads
// ZeroTrustTunnelCloudflared). A function that names no resource goes to
// "functions".
func functionPackage(name string, resourceNames map[string]string) string {
	fn := upperFirst(strings.TrimPrefix(name, "get"))
	best, pkg := "", functionsPackage
	for resource, resourcePkg := range resourceNames {
		rest, ok := strings.CutPrefix(fn, resource)
		if !ok || len(resource) <= len(best) {
			continue
		}
		rest = strings.TrimPrefix(rest, "s")
		if rest == "" || (rest[0] >= 'A' && rest[0] <= 'Z') {
			best, pkg = resource, resourcePkg
		}
	}
	return pkg
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
