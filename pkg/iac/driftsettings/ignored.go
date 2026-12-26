package driftsettings

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/pkg/errors"
)

// A module may declare that it never reconciles a setting: a value it sends once, when it creates
// the resource, which the provider never reads back (a Cloudflare Worker deployment's force and
// code_update_strategy). OpenTofu declares it with lifecycle.ignore_changes, Pulumi with the
// ignoreChanges resource option. The refresh reads such a value back empty after every apply, yet
// nobody changed it, and no apply would put it back. So a setting the module ignores is never drift
// either: the module's own declaration, read where each engine keeps it, never a list kept here.

// TofuIgnoredChanges reads the root module's lifecycle.ignore_changes, by resource ("type.name"),
// from the .tf files in dir. A resource that ignores all changes is listed as "*".
func TofuIgnoredChanges(dir string) (map[string][]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.tf"))
	if err != nil {
		return nil, errors.Wrap(err, "failed to list the module's files")
	}
	parser := hclparse.NewParser()
	ignored := map[string][]string{}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to read %s", path)
		}
		file, diags := parser.ParseHCL(data, filepath.Base(path))
		if diags.HasErrors() {
			return nil, errors.Errorf("failed to parse %s: %s", path, diags.Error())
		}
		body, ok := file.Body.(*hclsyntax.Body)
		if !ok {
			continue
		}
		for _, block := range body.Blocks {
			if block.Type != "resource" || len(block.Labels) != 2 {
				continue
			}
			if attrs := lifecycleIgnores(block.Body); len(attrs) > 0 {
				key := block.Labels[0] + "." + block.Labels[1]
				ignored[key] = append(ignored[key], attrs...)
			}
		}
	}
	return ignored, nil
}

// lifecycleIgnores is one resource body's lifecycle.ignore_changes, each as a dotted path.
func lifecycleIgnores(body *hclsyntax.Body) []string {
	var attrs []string
	for _, block := range body.Blocks {
		if block.Type != "lifecycle" {
			continue
		}
		attr, ok := block.Body.Attributes["ignore_changes"]
		if !ok {
			continue
		}
		switch expr := attr.Expr.(type) {
		case *hclsyntax.TupleConsExpr:
			for _, item := range expr.Exprs {
				if path := traversalPath(item); path != "" {
					attrs = append(attrs, path)
				}
			}
		case *hclsyntax.ScopeTraversalExpr:
			if expr.Traversal.RootName() == "all" {
				attrs = append(attrs, "*")
			}
		}
	}
	return attrs
}

// traversalPath is an ignore_changes entry as a dotted path ("code_update_strategy",
// "annotations.workers_message"); an index step ends it.
func traversalPath(expr hclsyntax.Expression) string {
	traversal, diags := hcl.AbsTraversalForExpr(expr)
	if diags.HasErrors() {
		return ""
	}
	var parts []string
	for _, step := range traversal {
		switch s := step.(type) {
		case hcl.TraverseRoot:
			parts = append(parts, s.Name)
		case hcl.TraverseAttr:
			parts = append(parts, s.Name)
		default:
			return strings.Join(parts, ".")
		}
	}
	return strings.Join(parts, ".")
}

// ResourceKey is a plan address as TofuIgnoredChanges keys it: a root module resource's
// "type.name", its count or for_each index dropped. A resource inside a child module is "" (only
// the root module's declarations are read).
func ResourceKey(address string) string {
	if strings.HasPrefix(address, "module.") {
		return ""
	}
	if i := strings.Index(address, "["); i >= 0 {
		return address[:i]
	}
	return address
}

// DropIgnored returns a copy of a resource's value without the settings the module ignores, each
// a dotted path from the value's top. "*" leaves nothing to compare.
func DropIgnored(value interface{}, ignored []string) interface{} {
	if len(ignored) == 0 {
		return value
	}
	for _, path := range ignored {
		if path == "*" {
			return nil
		}
	}
	return dropPaths(value, ignored)
}

func dropPaths(value interface{}, paths []string) interface{} {
	object, ok := value.(map[string]interface{})
	if !ok {
		return value
	}
	here := map[string]bool{}
	below := map[string][]string{}
	for _, path := range paths {
		head, rest, nested := strings.Cut(path, ".")
		if nested {
			below[head] = append(below[head], rest)
		} else {
			here[head] = true
		}
	}
	kept := make(map[string]interface{}, len(object))
	for key, child := range object {
		if here[key] {
			continue
		}
		if rest, ok := below[key]; ok {
			child = dropPaths(child, rest)
		}
		kept[key] = child
	}
	return kept
}

// PulumiDropIgnored keeps the paths a resource's ignoreChanges (Pulumi's property paths, read from
// the stack's state) doesn't cover: a path is covered by an entry equal to it or above it.
func PulumiDropIgnored(paths []string, ignoreChanges []string) []string {
	if len(ignoreChanges) == 0 {
		return paths
	}
	var kept []string
	for _, path := range paths {
		covered := false
		for _, ignored := range ignoreChanges {
			if ignored == "*" || path == ignored || strings.HasPrefix(path, ignored+".") || strings.HasPrefix(path, ignored+"[") {
				covered = true
				break
			}
		}
		if !covered {
			kept = append(kept, path)
		}
	}
	return kept
}
