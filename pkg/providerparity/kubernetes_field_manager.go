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

// KubectlManifestFieldManager is the server-side apply field manager every
// catalog kubectl_manifest names, the name the Pulumi modules write under too
// (pkg/iac/pulumi/pulumimodule/provider/kubernetes/pulumikubernetesprovider).
// A resource that owns a single field apart (a workload's size, the rollout
// waiter) names a narrower manager that starts with it: planton-replicas,
// planton-rollout.
const KubectlManifestFieldManager = "planton"

// KubectlManifestFieldManagerFindings reads every catalog OpenTofu module and
// returns one sentence per kubectl_manifest that would apply under the
// provider's default field manager, `kubectl`: the name a person's own
// `kubectl apply --server-side` uses, so their partial apply could silently
// release a field the module owns. The provider reads field_manager only under
// server-side apply, so a resource must set both. The module's own manager also
// takes fields over (force_conflicts): the module declares the whole object, so a
// field another manager wrote -- an older version of the module, a person's
// kubectl -- would otherwise refuse every later deploy. The rule lives beside the
// Kubernetes module census because it reads the same modules.
func KubectlManifestFieldManagerFindings(repoRoot string) ([]string, error) {
	modules, err := filepath.Glob(filepath.Join(repoRoot, "catalog", "*", "*", "iac", "tf"))
	if err != nil {
		return nil, err
	}
	var findings []string
	for _, dir := range modules {
		f, err := kubectlManifestFieldManagerFindings(dir)
		if err != nil {
			return nil, err
		}
		for _, line := range f {
			rel, _ := filepath.Rel(repoRoot, dir)
			findings = append(findings, rel+": "+line)
		}
	}
	sort.Strings(findings)
	return findings, nil
}

func kubectlManifestFieldManagerFindings(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.Wrapf(err, "reading module dir %s", dir)
	}
	parser := hclparse.NewParser()
	var findings []string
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
		for _, block := range body.Blocks {
			if block.Type != "resource" || len(block.Labels) != 2 || block.Labels[0] != "kubectl_manifest" {
				continue
			}
			address := fmt.Sprintf("%s (kubectl_manifest.%s)", entry.Name(), block.Labels[1])
			if !literalBool(block.Body.Attributes["server_side_apply"]) {
				findings = append(findings, address+" applies client-side; set server_side_apply = true, so its field_manager is used")
			}
			manager, ok := literalString(block.Body.Attributes["field_manager"])
			switch {
			case !ok:
				findings = append(findings, fmt.Sprintf("%s applies as kubectl's default field manager; set field_manager = %q", address, KubectlManifestFieldManager))
			case manager != KubectlManifestFieldManager && !strings.HasPrefix(manager, KubectlManifestFieldManager+"-"):
				findings = append(findings, fmt.Sprintf("%s applies as %q; the catalog applies as %q (or a narrower %q owner)", address, manager, KubectlManifestFieldManager, KubectlManifestFieldManager+"-<field>"))
			case manager == KubectlManifestFieldManager && !literalBool(block.Body.Attributes["force_conflicts"]):
				findings = append(findings, address+" refuses a field another manager wrote; set force_conflicts = true")
			}
		}
	}
	return findings, nil
}

func literalBool(attr *hclsyntax.Attribute) bool {
	if attr == nil {
		return false
	}
	v, diags := attr.Expr.Value(&hcl.EvalContext{})
	return !diags.HasErrors() && v.Type() == cty.Bool && v.True()
}

func literalString(attr *hclsyntax.Attribute) (string, bool) {
	if attr == nil {
		return "", false
	}
	v, diags := attr.Expr.Value(&hcl.EvalContext{})
	if diags.HasErrors() || v.Type() != cty.String || v.IsNull() {
		return "", false
	}
	return v.AsString(), true
}
