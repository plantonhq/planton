package providerparity

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/pkg/errors"
)

// NamespaceDeleteWait is how long every catalog module waits for a Kubernetes
// namespace it created to be gone. A namespace is gone only once every finalizer
// in it is released, and a cluster's own controllers release theirs on their own
// schedule: on GKE, a Gateway-routed service leaves a network endpoint group that
// Google frees about 25 minutes after the delete begins. The providers' default
// (five minutes for OpenTofu's Kubernetes provider) failed those deletes, and a
// service delete with them. A namespace nothing holds still goes in seconds.
const NamespaceDeleteWait = "45m"

// kubernetesCoreV1 is the Pulumi package whose NewNamespace creates a Kubernetes
// namespace; other clouds' namespaces (an Azure Service Bus namespace, a Redshift
// Serverless namespace) share the function name and aren't held to the wait.
const kubernetesCoreV1 = "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"

// NamespaceDeleteWaitFindings reads every catalog module on both engines and
// returns one sentence per Kubernetes namespace that would give up before
// NamespaceDeleteWait: an OpenTofu kubernetes_namespace_v1 without
// timeouts { delete = "45m" }, and a Pulumi core/v1 NewNamespace without
// pulumi.Timeouts(&pulumi.CustomTimeouts{Delete: "45m"}).
func NamespaceDeleteWaitFindings(repoRoot string) ([]string, error) {
	tf, err := namespaceWaitTofuFindings(repoRoot)
	if err != nil {
		return nil, err
	}
	pulumi, err := namespaceWaitPulumiFindings(repoRoot)
	if err != nil {
		return nil, err
	}
	findings := append(tf, pulumi...)
	sort.Strings(findings)
	return findings, nil
}

func namespaceWaitTofuFindings(repoRoot string) ([]string, error) {
	modules, err := filepath.Glob(filepath.Join(repoRoot, "catalog", "*", "*", "iac", "tf"))
	if err != nil {
		return nil, err
	}
	var findings []string
	parser := hclparse.NewParser()
	for _, dir := range modules {
		files, err := filepath.Glob(filepath.Join(dir, "*.tf"))
		if err != nil {
			return nil, err
		}
		for _, path := range files {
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
			for _, block := range body.Blocks {
				if block.Type != "resource" || len(block.Labels) != 2 || block.Labels[0] != "kubernetes_namespace_v1" {
					continue
				}
				if !tofuWaits(block) {
					rel, _ := filepath.Rel(repoRoot, path)
					findings = append(findings, rel+": kubernetes_namespace_v1."+block.Labels[1]+
						` gives up on its delete before `+NamespaceDeleteWait+`; add timeouts { delete = "`+NamespaceDeleteWait+`" }`)
				}
			}
		}
	}
	return findings, nil
}

func tofuWaits(resource *hclsyntax.Block) bool {
	for _, nested := range resource.Body.Blocks {
		if nested.Type != "timeouts" {
			continue
		}
		attr, ok := nested.Body.Attributes["delete"]
		if !ok {
			return false
		}
		value, diags := attr.Expr.Value(nil)
		return !diags.HasErrors() && value.Type().FriendlyName() == "string" && value.AsString() == NamespaceDeleteWait
	}
	return false
}

func namespaceWaitPulumiFindings(repoRoot string) ([]string, error) {
	var findings []string
	catalog := filepath.Join(repoRoot, "catalog")
	err := filepath.WalkDir(catalog, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") ||
			!strings.Contains(filepath.ToSlash(path), "/iac/pulumi/") {
			return nil
		}
		f, err := namespaceWaitPulumiFileFindings(repoRoot, path)
		findings = append(findings, f...)
		return err
	})
	return findings, err
}

func namespaceWaitPulumiFileFindings(repoRoot, path string) ([]string, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.Wrapf(err, "reading %s", path)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, source, 0)
	if err != nil {
		return nil, errors.Wrapf(err, "parsing %s", path)
	}
	aliases := map[string]bool{}
	for _, imp := range file.Imports {
		importPath, _ := strconv.Unquote(imp.Path.Value)
		if importPath != kubernetesCoreV1 {
			continue
		}
		name := "v1"
		if imp.Name != nil {
			name = imp.Name.Name
		}
		aliases[name] = true
	}
	if len(aliases) == 0 {
		return nil, nil
	}
	var findings []string
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "NewNamespace" {
			return true
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok || !aliases[pkg.Name] {
			return true
		}
		text := string(source[fset.Position(call.Pos()).Offset:fset.Position(call.End()).Offset])
		if !strings.Contains(text, `CustomTimeouts{Delete: "`+NamespaceDeleteWait+`"}`) {
			rel, _ := filepath.Rel(repoRoot, path)
			findings = append(findings, rel+":"+strconv.Itoa(fset.Position(call.Pos()).Line)+
				`: NewNamespace gives up on its delete before `+NamespaceDeleteWait+
				`; add pulumi.Timeouts(&pulumi.CustomTimeouts{Delete: "`+NamespaceDeleteWait+`"})`)
		}
		return true
	})
	return findings, nil
}
