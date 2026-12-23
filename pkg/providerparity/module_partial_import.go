package providerparity

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/pkg/errors"
	"github.com/zclconf/go-cty/cty"
)

// PartialImportFindings reads every catalog OpenTofu module and returns one
// sentence per output or local that looks up one instance of a for_each resource
// without checking that it exists.
//
// Adopting an existing resource imports its children one at a time, and OpenTofu
// evaluates the module's outputs and locals on every one of those imports. Once
// some of a resource's instances are in the state, looking up one that isn't yet
// is an error ("Invalid index"), so the import stops on a line in our module.
// The check is the same condition a full deploy always meets:
//
//	[for c in var.spec.controls : R.this[c.id].name if contains(keys(R.this), c.id)]
//	contains(keys(R.this), k) ? R.this[k].arn : ""
//	contains(keys(R.this), try(var.spec.children[0].id, "")) ? R.this[var.spec.children[0].id].arn : ""
//
// A lookup inside try() already survives the import, so it passes. The tls
// provider's keys and certificates can't be imported at all, so an import never
// meets them half there, and they pass too.
func PartialImportFindings(repoRoot string) ([]string, error) {
	modules, err := filepath.Glob(filepath.Join(repoRoot, "catalog", "*", "*", "iac", "tf"))
	if err != nil {
		return nil, err
	}
	var findings []string
	for _, dir := range modules {
		rel, err := filepath.Rel(repoRoot, dir)
		if err != nil {
			return nil, err
		}
		found, err := partialImportFindings(dir)
		if err != nil {
			return nil, err
		}
		for _, line := range found {
			findings = append(findings, filepath.Join(rel, line))
		}
	}
	sort.Strings(findings)
	return findings, nil
}

func partialImportFindings(dir string) ([]string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.tf"))
	if err != nil {
		return nil, err
	}
	parser := hclparse.NewParser()
	forEach := map[string]bool{}
	bodies := map[string]*hclsyntax.Body{}
	sources := map[string][]byte{}
	for _, path := range paths {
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
		bodies[path], sources[path] = body, content
		for _, block := range body.Blocks {
			if block.Type == "resource" && len(block.Labels) == 2 && block.Body.Attributes["for_each"] != nil {
				forEach[block.Labels[0]+"."+block.Labels[1]] = true
			}
		}
	}

	var findings []string
	for path, body := range bodies {
		for _, block := range body.Blocks {
			if block.Type != "output" && block.Type != "locals" {
				continue
			}
			for _, attr := range block.Body.Attributes {
				w := &partialImportWalker{source: sources[path], forEach: forEach}
				_ = hclsyntax.Walk(attr.Expr, w)
				for _, f := range w.findings {
					findings = append(findings, fmt.Sprintf("%s:%d looks up %s, which an import may not have reached yet; guard it with contains(keys(%s), %s)",
						filepath.Base(path), f.line, f.lookup, f.resource, f.key))
				}
			}
		}
	}
	return findings, nil
}

type partialImportLookup struct {
	resource, key, lookup string
	line                  int
}

// partialImportWalker carries the source of every condition that encloses the
// node being visited, so a lookup can be matched with its own check.
type partialImportWalker struct {
	source     []byte
	forEach    map[string]bool
	conditions []string
	tries      int
	findings   []partialImportLookup
}

func (w *partialImportWalker) Enter(node hclsyntax.Node) hcl.Diagnostics {
	switch n := node.(type) {
	case *hclsyntax.ForExpr:
		w.conditions = append(w.conditions, w.text(n.CondExpr))
	case *hclsyntax.ConditionalExpr:
		w.conditions = append(w.conditions, w.text(n.Condition))
	case *hclsyntax.FunctionCallExpr:
		if n.Name == "try" {
			w.tries++
		}
	case *hclsyntax.IndexExpr:
		if collection, ok := n.Collection.(*hclsyntax.ScopeTraversalExpr); ok {
			w.lookup(traversalResource(collection.Traversal), w.text(n.Key), n.SrcRange)
		}
	case *hclsyntax.ScopeTraversalExpr:
		if len(n.Traversal) > 2 {
			if index, ok := n.Traversal[2].(hcl.TraverseIndex); ok && index.Key.Type() == cty.String {
				w.lookup(traversalResource(n.Traversal), fmt.Sprintf("%q", index.Key.AsString()), n.SrcRange)
			}
		}
	}
	return nil
}

func (w *partialImportWalker) Exit(node hclsyntax.Node) hcl.Diagnostics {
	switch n := node.(type) {
	case *hclsyntax.ForExpr, *hclsyntax.ConditionalExpr:
		w.conditions = w.conditions[:len(w.conditions)-1]
	case *hclsyntax.FunctionCallExpr:
		if n.Name == "try" {
			w.tries--
		}
	}
	return nil
}

func (w *partialImportWalker) lookup(resource, key string, at hcl.Range) {
	if !w.forEach[resource] || w.tries > 0 || strings.HasPrefix(resource, "tls_") {
		return
	}
	check := fmt.Sprintf("contains(keys(%s), ", resource)
	for _, condition := range w.conditions {
		if strings.Contains(condition, check+key+")") || strings.Contains(condition, check+"try("+key+", ") {
			return
		}
	}
	w.findings = append(w.findings, partialImportLookup{resource: resource, key: key, lookup: fmt.Sprintf("%s[%s]", resource, key), line: at.Start.Line})
}

func (w *partialImportWalker) text(expr hclsyntax.Expression) string {
	if expr == nil {
		return ""
	}
	return string(expr.Range().SliceBytes(w.source))
}

// traversalResource names the resource a traversal starts at, `type.name`.
func traversalResource(t hcl.Traversal) string {
	if len(t) < 2 {
		return ""
	}
	root, isRoot := t[0].(hcl.TraverseRoot)
	name, isAttr := t[1].(hcl.TraverseAttr)
	if !isRoot || !isAttr {
		return ""
	}
	return root.Name + "." + name.Name
}
