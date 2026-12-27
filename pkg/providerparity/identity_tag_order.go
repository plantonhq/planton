package providerparity

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/pkg/errors"
	"github.com/zclconf/go-cty/cty"
)

// IdentityKeyPrefixes are the two spellings of the keys Planton stamps on
// every resource it deploys: planton.dev/<key> where the cloud allows a slash
// (AWS tags, Kubernetes labels) and planton_dev_<key> where it does not
// (Google Cloud labels, Azure tags, DigitalOcean tags).
var IdentityKeyPrefixes = []string{"planton.dev/", "planton_dev_"}

// identityKeyPackages are the Go packages whose constants are the identity
// keys. A Pulumi module reads its keys from them, never from its own literals.
var identityKeyPackages = map[string]bool{
	"awstagkeys":            true,
	"azuretagkeys":          true,
	"digitaloceanlabelkeys": true,
	"gcplabelkeys":          true,
	"kuberneteslabelkeys":   true,
	"labelkeys":             true,
}

// IdentityTagOrderFindings reads every catalog module, both engines, and
// returns one sentence per place a person's own tags or labels could replace
// one of Planton's identity keys. Planton finds, attributes and cleans up what
// it deployed by those keys, so they always win: a module builds a tag or label
// map with the user's entries first and the identity keys last.
//
//   - OpenTofu: in every merge() that carries an identity key, no argument that
//     comes from the manifest (var.spec, var.metadata.labels, each.value) sits
//     after one that carries identity keys.
//   - Pulumi: in every function, no copy loop from the manifest writes into a
//     map after the identity keys were written into it.
//   - Lists of "key:value" tags (DigitalOcean), where order decides nothing: a
//     list that joins identity tags with the manifest's drops the manifest's
//     entries that start with an identity prefix before joining them.
func IdentityTagOrderFindings(repoRoot string) ([]string, error) {
	var findings []string
	tfModules, err := filepath.Glob(filepath.Join(repoRoot, "catalog", "*", "*", "iac", "tf"))
	if err != nil {
		return nil, err
	}
	for _, dir := range tfModules {
		f, err := identityTagOrderTofuFindings(dir)
		if err != nil {
			return nil, err
		}
		rel, _ := filepath.Rel(repoRoot, dir)
		for _, line := range f {
			findings = append(findings, rel+"/"+line)
		}
	}
	pulumiModules, err := filepath.Glob(filepath.Join(repoRoot, "catalog", "*", "*", "iac", "pulumi"))
	if err != nil {
		return nil, err
	}
	for _, dir := range pulumiModules {
		f, err := identityTagOrderPulumiFindings(dir)
		if err != nil {
			return nil, err
		}
		for _, line := range f {
			rel, _ := filepath.Rel(repoRoot, line.file)
			findings = append(findings, rel+":"+line.text)
		}
	}
	sort.Strings(findings)
	return findings, nil
}

func hasIdentityPrefix(s string) bool {
	for _, p := range IdentityKeyPrefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// ---- OpenTofu ----

type tofuModule struct {
	locals map[string]hclsyntax.Expression
	// identity memoizes which locals carry identity keys.
	identity map[string]bool
}

func identityTagOrderTofuFindings(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.Wrapf(err, "reading module dir %s", dir)
	}
	parser := hclparse.NewParser()
	type parsed struct {
		name string
		body *hclsyntax.Body
	}
	var files []parsed
	module := &tofuModule{locals: map[string]hclsyntax.Expression{}, identity: map[string]bool{}}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".tf") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, errors.Wrapf(err, "reading %s", path)
		}
		file, diags := parser.ParseHCL(content, path)
		if diags.HasErrors() {
			return nil, errors.Errorf("parsing %s: %s", path, diags.Error())
		}
		body, ok := file.Body.(*hclsyntax.Body)
		if !ok {
			continue
		}
		files = append(files, parsed{name: entry.Name(), body: body})
		for _, block := range body.Blocks {
			if block.Type != "locals" {
				continue
			}
			for name, attr := range block.Body.Attributes {
				module.locals[name] = attr.Expr
			}
		}
	}

	var findings []string
	for _, f := range files {
		hclsyntax.VisitAll(f.body, func(node hclsyntax.Node) hcl.Diagnostics {
			call, ok := node.(*hclsyntax.FunctionCallExpr)
			if !ok {
				return nil
			}
			line := call.Range().Start.Line
			switch call.Name {
			case "merge":
				if arg, ok := module.mergeOverIdentity(call.Args); ok {
					findings = append(findings, fmt.Sprintf("%s:%d: merge() puts %s after Planton's identity keys, so a key of the same name replaces one; merge the manifest's map first", f.name, line, exprText(arg)))
				}
			case "concat":
				if arg, ok := module.unfilteredConcat(call.Args); ok {
					findings = append(findings, fmt.Sprintf("%s:%d: concat() joins %s to Planton's identity tags unfiltered, so a list can carry two values for one key; drop the manifest's entries that start with %q first", f.name, line, exprText(arg), IdentityKeyPrefixes[1]))
				}
			}
			return nil
		})
	}
	return findings, nil
}

// mergeOverIdentity returns the first argument from the manifest that follows
// an argument carrying identity keys.
func (m *tofuModule) mergeOverIdentity(args []hclsyntax.Expression) (hclsyntax.Expression, bool) {
	seenIdentity := false
	for _, arg := range args {
		if m.carriesIdentity(arg) {
			seenIdentity = true
			continue
		}
		if seenIdentity && m.fromManifest(arg, map[string]bool{}) {
			return arg, true
		}
	}
	return nil, false
}

// unfilteredConcat returns an argument from the manifest that a concat()
// joins to identity tags without first dropping its identity-prefixed entries.
func (m *tofuModule) unfilteredConcat(args []hclsyntax.Expression) (hclsyntax.Expression, bool) {
	identity := false
	for _, arg := range args {
		if m.carriesIdentity(arg) {
			identity = true
		}
	}
	if !identity {
		return nil, false
	}
	for _, arg := range args {
		if m.carriesIdentity(arg) || !m.fromManifest(arg, map[string]bool{}) {
			continue
		}
		if !m.dropsIdentityEntries(arg) {
			return arg, true
		}
	}
	return nil, false
}

// carriesIdentity reports whether an expression is a map or list whose own
// entries include an identity key: an object whose key, or a list whose
// element, is a literal or template starting with an identity prefix, read
// through locals, conditionals, the functions that combine maps and lists, and
// a for expression over such a collection. A key nested deeper (the labels
// inside a Helm values object) is not the map's own entry, and a literal in a
// for expression's condition is a filter, not a key.
func (m *tofuModule) carriesIdentity(expr hclsyntax.Expression) bool {
	switch e := expr.(type) {
	case *hclsyntax.ObjectConsExpr:
		for _, item := range e.Items {
			key := item.KeyExpr
			if k, ok := key.(*hclsyntax.ObjectConsKeyExpr); ok {
				key = k.Wrapped
			}
			if isIdentityLiteral(key) {
				return true
			}
		}
	case *hclsyntax.TupleConsExpr:
		for _, elem := range e.Exprs {
			if isIdentityLiteral(elem) {
				return true
			}
		}
	case *hclsyntax.ScopeTraversalExpr:
		if name, ok := localName(e.Traversal); ok {
			return m.localCarriesIdentity(name, map[string]bool{})
		}
	case *hclsyntax.ConditionalExpr:
		return m.carriesIdentity(e.TrueResult) || m.carriesIdentity(e.FalseResult)
	case *hclsyntax.ParenthesesExpr:
		return m.carriesIdentity(e.Expression)
	case *hclsyntax.ForExpr:
		return m.carriesIdentity(e.CollExpr) || isIdentityLiteral(e.ValExpr)
	case *hclsyntax.FunctionCallExpr:
		switch e.Name {
		case "merge", "concat", "distinct", "tomap", "toset", "tolist", "coalesce", "try", "compact", "flatten", "sort":
			for _, arg := range e.Args {
				if m.carriesIdentity(arg) {
					return true
				}
			}
		}
	}
	return false
}

// isIdentityLiteral reports whether an expression is a literal or a template
// that starts with an identity prefix.
func isIdentityLiteral(expr hclsyntax.Expression) bool {
	switch e := expr.(type) {
	case *hclsyntax.LiteralValueExpr:
		return e.Val.Type() == cty.String && !e.Val.IsNull() && hasIdentityPrefix(e.Val.AsString())
	case *hclsyntax.TemplateExpr:
		if len(e.Parts) > 0 {
			return isIdentityLiteral(e.Parts[0])
		}
	case *hclsyntax.TemplateWrapExpr:
		return isIdentityLiteral(e.Wrapped)
	}
	return false
}

func (m *tofuModule) localCarriesIdentity(name string, visiting map[string]bool) bool {
	if v, ok := m.identity[name]; ok {
		return v
	}
	expr, ok := m.locals[name]
	if !ok || visiting[name] {
		return false
	}
	visiting[name] = true
	v := m.carriesIdentity(expr)
	m.identity[name] = v
	return v
}

// fromManifest reports whether an expression's keys (a map's) or entries (a
// list's) come from the person's manifest: var.spec, var.metadata.labels or a
// for_each element, directly or through a local. An object whose keys are all
// written in the module (a fixed label whose value is read from the spec)
// can't carry a person's key, and neither can a condition that only picks
// between such objects.
func (m *tofuModule) fromManifest(expr hclsyntax.Expression, visiting map[string]bool) bool {
	switch e := expr.(type) {
	case *hclsyntax.ObjectConsExpr:
		for _, item := range e.Items {
			key := item.KeyExpr
			if k, ok := key.(*hclsyntax.ObjectConsKeyExpr); ok {
				if k.ForceNonLiteral {
					key = k.Wrapped
				} else if _, bare := hcl.AbsTraversalForExpr(k.Wrapped); bare == nil {
					// A bare word is the key's own name, not a reference.
					continue
				} else {
					key = k.Wrapped
				}
			}
			if m.fromManifest(key, visiting) {
				return true
			}
		}
		return false
	case *hclsyntax.ConditionalExpr:
		return m.fromManifest(e.TrueResult, visiting) || m.fromManifest(e.FalseResult, visiting)
	case *hclsyntax.ParenthesesExpr:
		return m.fromManifest(e.Expression, visiting)
	case *hclsyntax.ForExpr:
		return m.fromManifest(e.CollExpr, visiting)
	case *hclsyntax.FunctionCallExpr:
		for _, arg := range e.Args {
			if m.fromManifest(arg, visiting) {
				return true
			}
		}
		return false
	}
	for _, traversal := range expr.Variables() {
		root := traversal.RootName()
		attrs := traversalAttrs(traversal)
		switch {
		case root == "each" && len(attrs) > 0 && attrs[0] == "value":
			return true
		case root == "var" && len(attrs) > 0 && attrs[0] == "spec":
			return true
		case root == "var" && len(attrs) > 1 && attrs[0] == "metadata" && attrs[1] == "labels":
			return true
		case root == "local" && len(attrs) > 0:
			name := attrs[0]
			if visiting[name] {
				continue
			}
			visiting[name] = true
			if local, ok := m.locals[name]; ok && m.fromManifest(local, visiting) {
				return true
			}
		}
	}
	return false
}

// dropsIdentityEntries reports whether a list from the manifest is a for
// expression whose condition names an identity prefix, read through locals.
func (m *tofuModule) dropsIdentityEntries(expr hclsyntax.Expression) bool {
	if t, ok := expr.(*hclsyntax.ScopeTraversalExpr); ok {
		if name, ok := localName(t.Traversal); ok {
			if local, ok := m.locals[name]; ok {
				return m.dropsIdentityEntries(local)
			}
		}
	}
	f, ok := expr.(*hclsyntax.ForExpr)
	if !ok || f.CondExpr == nil {
		return false
	}
	names := false
	hclsyntax.VisitAll(f.CondExpr, func(node hclsyntax.Node) hcl.Diagnostics {
		if lit, ok := node.(*hclsyntax.LiteralValueExpr); ok && isIdentityLiteral(lit) {
			names = true
		}
		return nil
	})
	return names
}

func localName(t hcl.Traversal) (string, bool) {
	if t.RootName() != "local" {
		return "", false
	}
	attrs := traversalAttrs(t)
	if len(attrs) == 0 {
		return "", false
	}
	return attrs[0], true
}

func traversalAttrs(t hcl.Traversal) []string {
	var out []string
	for _, step := range t[1:] {
		if a, ok := step.(hcl.TraverseAttr); ok {
			out = append(out, a.Name)
		}
	}
	return out
}

func exprText(expr hclsyntax.Expression) string {
	if t, ok := expr.(*hclsyntax.ScopeTraversalExpr); ok {
		parts := []string{t.Traversal.RootName()}
		parts = append(parts, traversalAttrs(t.Traversal)...)
		return strings.Join(parts, ".")
	}
	r := expr.Range()
	return fmt.Sprintf("the argument at column %d", r.Start.Column)
}

// ---- Pulumi ----

type pulumiFinding struct {
	file string
	text string
}

// mapWrite is one write into a tag or label map, in source order.
type mapWrite struct {
	target   string
	pos      token.Pos
	identity bool
	// source is the map a copy loop reads; empty for a direct write.
	source string
}

// sliceAppend is one loop appending into a list of tags.
type sliceAppend struct {
	target string
	source string
	// reads are the maps the loop body reads (a loop over sorted keys reads
	// the identity map by index).
	reads    []string
	pos      token.Pos
	filtered bool
}

func identityTagOrderPulumiFindings(dir string) ([]pulumiFinding, error) {
	fset := token.NewFileSet()
	packages := map[string][]*ast.File{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return errors.Wrapf(err, "parsing %s", path)
		}
		packages[filepath.Dir(path)] = append(packages[filepath.Dir(path)], file)
		return nil
	})
	if err != nil {
		return nil, err
	}
	var findings []pulumiFinding
	for _, files := range packages {
		findings = append(findings, pulumiPackageFindings(fset, files)...)
	}
	return findings, nil
}

func pulumiPackageFindings(fset *token.FileSet, files []*ast.File) []pulumiFinding {
	type function struct {
		writes  []mapWrite
		appends []sliceAppend
	}
	var functions []function
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			w, a := pulumiFunctionWrites(fn.Body)
			functions = append(functions, function{writes: w, appends: a})
		}
	}

	// A map is identity-bearing once anything in the package writes an
	// identity key into it, directly or by copying another identity map.
	identity := map[string]bool{}
	for changed := true; changed; {
		changed = false
		for _, fn := range functions {
			for _, w := range fn.writes {
				if identity[w.target] {
					continue
				}
				if w.identity || (w.source != "" && identity[w.source]) {
					identity[w.target] = true
					changed = true
				}
			}
		}
	}

	var findings []pulumiFinding
	for _, fn := range functions {
		written := map[string]bool{}
		for _, w := range fn.writes {
			isIdentity := w.identity || (w.source != "" && identity[w.source])
			if isIdentity {
				written[w.target] = true
				continue
			}
			if w.source != "" && written[w.target] {
				p := fset.Position(w.pos)
				findings = append(findings, pulumiFinding{file: p.Filename, text: fmt.Sprintf("%d: copying %s into %s after Planton's identity keys lets a key of the same name replace one; copy the manifest's map first", p.Line, w.source, w.target)})
			}
		}
		readsIdentity := func(a sliceAppend) bool {
			if identity[a.source] {
				return true
			}
			for _, r := range a.reads {
				if identity[r] {
					return true
				}
			}
			return false
		}
		joinsIdentity := map[string]bool{}
		for _, a := range fn.appends {
			if readsIdentity(a) {
				joinsIdentity[a.target] = true
			}
		}
		for _, a := range fn.appends {
			if joinsIdentity[a.target] && !readsIdentity(a) && !a.filtered && isTagField(a.source) {
				p := fset.Position(a.pos)
				findings = append(findings, pulumiFinding{file: p.Filename, text: fmt.Sprintf("%d: %s joins %s to Planton's identity tags unfiltered, so a list can carry two values for one key; skip the manifest's entries that start with %q", p.Line, a.target, a.source, IdentityKeyPrefixes[1])})
			}
		}
	}
	return findings
}

func pulumiFunctionWrites(body *ast.BlockStmt) ([]mapWrite, []sliceAppend) {
	var writes []mapWrite
	var appends []sliceAppend
	consumed := map[ast.Node]bool{}
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.RangeStmt:
			source := exprString(n.X)
			key, _ := n.Key.(*ast.Ident)
			for _, stmt := range rangeBodyStmts(n.Body) {
				assign, ok := stmt.(*ast.AssignStmt)
				if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
					continue
				}
				// M[k] = v: a map copy. A copy that first skips the keys
				// already in M, or the keys with an identity prefix, can't
				// replace one and is no finding.
				if index, ok := assign.Lhs[0].(*ast.IndexExpr); ok && key != nil {
					if id, ok := index.Index.(*ast.Ident); ok && id.Name == key.Name {
						consumed[assign] = true
						target := exprString(index.X)
						if !guardedCopy(n.Body, assign, target) {
							writes = append(writes, mapWrite{target: target, pos: assign.Pos(), source: source})
						}
					}
					continue
				}
				// S = append(S, ...): a list of "key:value" tags.
				call, ok := assign.Rhs[0].(*ast.CallExpr)
				if !ok || !isIdent(call.Fun, "append") || len(call.Args) < 2 {
					continue
				}
				appends = append(appends, sliceAppend{target: exprString(assign.Lhs[0]), source: source, reads: indexedMaps(n.Body), pos: assign.Pos(), filtered: checksIdentityPrefix(n.Body)})
			}
		case *ast.AssignStmt:
			if consumed[n] || len(n.Lhs) != len(n.Rhs) {
				return true
			}
			for i, lhs := range n.Lhs {
				switch l := lhs.(type) {
				case *ast.IndexExpr:
					if isIdentityKeyExpr(l.Index) {
						writes = append(writes, mapWrite{target: exprString(l.X), pos: n.Pos(), identity: true})
					}
				default:
					if lit, ok := n.Rhs[i].(*ast.CompositeLit); ok && compositeHasIdentityKey(lit) {
						writes = append(writes, mapWrite{target: exprString(lhs), pos: n.Pos(), identity: true})
					}
				}
			}
		}
		return true
	})
	sort.SliceStable(writes, func(i, j int) bool { return writes[i].pos < writes[j].pos })
	return writes, appends
}

// guardedCopy reports whether a loop's write sits under an if that tests the
// target map (a membership check) or an identity prefix, or after one that
// continues past such keys.
func guardedCopy(body *ast.BlockStmt, write ast.Stmt, target string) bool {
	guards := func(ifs *ast.IfStmt) bool {
		mentions := false
		for _, n := range []ast.Node{ifs.Init, ifs.Cond} {
			if n == nil {
				continue
			}
			ast.Inspect(n, func(node ast.Node) bool {
				if e, ok := node.(ast.Expr); ok && exprString(e) == target {
					mentions = true
				}
				return !mentions
			})
		}
		return mentions || checksIdentityPrefix(&ast.BlockStmt{List: []ast.Stmt{&ast.ExprStmt{X: ifs.Cond}}})
	}
	for _, stmt := range body.List {
		ifs, ok := stmt.(*ast.IfStmt)
		if !ok || !guards(ifs) {
			continue
		}
		for _, inner := range ifs.Body.List {
			if inner == write {
				return true
			}
			if _, ok := inner.(*ast.BranchStmt); ok {
				return true
			}
		}
	}
	return false
}

// rangeBodyStmts returns a loop body's statements, looking one level into an
// if (a dedupe or a filter around the write).
func rangeBodyStmts(body *ast.BlockStmt) []ast.Stmt {
	var out []ast.Stmt
	for _, stmt := range body.List {
		out = append(out, stmt)
		if ifs, ok := stmt.(*ast.IfStmt); ok {
			out = append(out, ifs.Body.List...)
		}
	}
	return out
}

// isTagField reports whether an expression names a manifest's tag or label
// field (spec.Tags, template.GetLabels()).
func isTagField(expr string) bool {
	last := expr[strings.LastIndex(expr, ".")+1:]
	switch strings.TrimSuffix(last, "()") {
	case "Tags", "Labels", "GetTags", "GetLabels":
		return true
	}
	return false
}

// indexedMaps returns the maps a loop body reads by index.
func indexedMaps(body *ast.BlockStmt) []string {
	var out []string
	ast.Inspect(body, func(node ast.Node) bool {
		if index, ok := node.(*ast.IndexExpr); ok {
			out = append(out, exprString(index.X))
		}
		return true
	})
	return out
}

// checksIdentityPrefix reports whether a loop tests its entries against an
// identity prefix: strings.HasPrefix with a prefix literal or an identity key
// package's constant.
func checksIdentityPrefix(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "HasPrefix" {
			return true
		}
		if isIdentityKeyExpr(call.Args[1]) {
			found = true
		}
		return !found
	})
	return found
}

func isIdent(expr ast.Expr, name string) bool {
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == name
}

// isIdentityKeyExpr reports whether an expression is an identity key: a
// constant of an identity key package, or a string literal with an identity
// prefix.
func isIdentityKeyExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		if pkg, ok := e.X.(*ast.Ident); ok && identityKeyPackages[pkg.Name] {
			return true
		}
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			if s, err := strconv.Unquote(e.Value); err == nil && hasIdentityPrefix(s) {
				return true
			}
		}
	case *ast.BinaryExpr:
		return isIdentityKeyExpr(e.X)
	}
	return false
}

func compositeHasIdentityKey(lit *ast.CompositeLit) bool {
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok && isIdentityKeyExpr(kv.Key) {
			return true
		}
	}
	return false
}

// exprString spells a selector chain (locals.AzureTags, spec.Tags) so writes
// to the same map compare equal.
func exprString(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return exprString(e.X) + "." + e.Sel.Name
	case *ast.CallExpr:
		return exprString(e.Fun) + "()"
	case *ast.StarExpr:
		return exprString(e.X)
	case *ast.ParenExpr:
		return exprString(e.X)
	case *ast.IndexExpr:
		return exprString(e.X) + "[]"
	}
	return fmt.Sprintf("%T", expr)
}
