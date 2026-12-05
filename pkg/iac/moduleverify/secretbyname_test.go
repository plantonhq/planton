//go:build !codegen
// +build !codegen

package moduleverify

// A by-name delivery is part of a module's contract: a platform that hands a workload its
// secret's store name sets grant_runtime_access so the workload's identity can read it, and a
// module that ignores the grant deploys a workload that cannot start. This suite pins that every
// platform module of every kind declaring one reads the grant in both engines, and that the check
// fires on a module that does not.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/iac/provisioner"
)

func secretByNameWarnings(result *Result) []string {
	var found []string
	for _, v := range result.Violations {
		if strings.Contains(v.Summary, "grant_runtime_access") {
			found = append(found, v.Summary)
		}
	}
	return found
}

func TestDeclaredSecretByNames_ReadFromTheKindsSchema(t *testing.T) {
	for _, kindName := range []string{"GcpCloudRun", "GcpCloudRunWorkerPool", "GcpCloudRunJob"} {
		byNames := declaredSecretByNames(catalogkindreflect.KindFromString(kindName))
		if len(byNames) != 1 || !strings.HasSuffix(byNames[0].GrantPath, "env.value_from_secret.grant_runtime_access") ||
			!strings.HasSuffix(byNames[0].Marked, "env.secret_value") {
			t.Errorf("%s delivers env[].secret_value by name through env[].value_from_secret; found %+v", kindName, byNames)
		}
	}
}

func TestVerify_SecretByNames_EveryPlatformModuleReadsItsGrant(t *testing.T) {
	root := repoRoot(t)
	kinds := 0
	for _, kind := range catalogkindreflect.KindsList() {
		if len(declaredSecretByNames(kind)) == 0 {
			continue
		}
		kinds++
		kindName := catalogkindreflect.ExtractKindNameByKind(kind)
		iacDir := filepath.Join(root, "catalog", catalogkindreflect.ProviderDirName(catalogkindreflect.GetProvider(kind)),
			strings.ToLower(kind.String()), "iac")
		for _, engine := range []struct {
			dir         string
			provisioner provisioner.ProvisionerType
		}{
			{"tf", provisioner.ProvisionerTypeTofu},
			{"pulumi", provisioner.ProvisionerTypePulumi},
		} {
			moduleDir := filepath.Join(iacDir, engine.dir)
			if _, err := os.Stat(moduleDir); err != nil {
				continue
			}
			t.Run(kindName+"/"+engine.dir, func(t *testing.T) {
				result := mustVerify(t, Input{KindName: kindName, ModuleDir: moduleDir, Provisioner: engine.provisioner})
				for _, warning := range secretByNameWarnings(result) {
					t.Error(warning)
				}
			})
		}
	}
	if kinds < 3 {
		t.Fatalf("found %d kinds declaring a by-name delivery; the catalog carries at least 3 -- the walk is not reaching the specs", kinds)
	}
}

func TestVerify_Tofu_AnIgnoredByNameGrantWarns(t *testing.T) {
	ignored := writeModule(t, map[string]string{
		"variables.tf": generatedVariablesTF(t, "GcpCloudRun"),
		"main.tf":      `locals { secrets = [for c in var.spec.containers : [for e in c.env : e.secret_value]] }`,
	})
	requireWarningContaining(t, mustVerify(t, Input{KindName: "GcpCloudRun", ModuleDir: ignored}),
		"ignores spec.containers.env.value_from_secret.grant_runtime_access")

	read := writeModule(t, map[string]string{
		"variables.tf": generatedVariablesTF(t, "GcpCloudRun"),
		"main.tf": `locals { grants = [for c in var.spec.containers : [for e in c.env : e.value_from_secret.secret` +
			` if e.value_from_secret != null && e.value_from_secret.grant_runtime_access]] }`,
	})
	if warnings := secretByNameWarnings(mustVerify(t, Input{KindName: "GcpCloudRun", ModuleDir: read})); len(warnings) > 0 {
		t.Errorf("a module that reads the grant must not be warned: %v", warnings)
	}
}
