//go:build !codegen
// +build !codegen

package moduleverify

// A by-name delivery is part of a module's contract. On Google Secret Manager a platform that hands
// a workload its secret's store name sets grant_runtime_access so the workload's identity can read
// it, and a module that ignores the grant deploys a workload that cannot start. On Azure Key Vault
// a platform puts the secret's URI in the sibling's key_vault_secret_id, and a module that ignores
// it deploys a workload without the variable's value. On AWS Secrets Manager a platform puts the
// secret's ARN in the sibling's secret, with the same consequence when a module ignores it. This suite pins that every platform module of
// every kind declaring one reads what its store needs in both engines, that every store has a
// contract, and that the check fires on a module that does not.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/iac/provisioner"
	"github.com/plantonhq/planton/shared/options"
)

func secretByNameWarnings(result *Result) []string {
	var found []string
	for _, v := range result.Violations {
		if strings.Contains(v.Summary, " by name ") {
			found = append(found, v.Summary)
		}
	}
	return found
}

func TestDeclaredSecretByNames_ReadFromTheKindsSchema(t *testing.T) {
	for _, kindName := range []string{"GcpCloudRun", "GcpCloudRunWorkerPool", "GcpCloudRunJob"} {
		byNames := declaredSecretByNames(catalogkindreflect.KindFromString(kindName))
		if len(byNames) != 1 || !strings.HasSuffix(byNames[0].ReadPath, "env.value_from_secret.grant_runtime_access") ||
			!strings.HasSuffix(byNames[0].Marked, "env.secret_value") {
			t.Errorf("%s delivers env[].secret_value by name through env[].value_from_secret; found %+v", kindName, byNames)
		}
	}
	byNames := declaredSecretByNames(catalogkindreflect.KindFromString("AzureContainerApp"))
	if len(byNames) != 1 || byNames[0].Marked != "containers.env.secret_value" ||
		byNames[0].ReadPath != "containers.env.value_from_key_vault.key_vault_secret_id" {
		t.Errorf("AzureContainerApp delivers env[].secret_value by name through env[].value_from_key_vault; found %+v", byNames)
	}
	byNames = declaredSecretByNames(catalogkindreflect.KindFromString("AwsEcsExpressGatewayService"))
	if len(byNames) != 2 || byNames[0].Marked != "primary_container.environment.secret_value" ||
		byNames[0].ReadPath != "primary_container.environment.value_from_secrets_manager.json_key" ||
		byNames[1].ReadPath != "primary_container.environment.value_from_secrets_manager.secret" {
		t.Errorf("AwsEcsExpressGatewayService delivers environment[].secret_value by name through environment[].value_from_secrets_manager's secret and json_key; found %+v", byNames)
	}
}

// Every store a mark can name has a contract with modules, so a new store is
// a red test here, never a delivery the check silently skips.
func TestByNameReads_CoverEveryStore(t *testing.T) {
	for number, name := range options.SecretByNameStore_name {
		store := options.SecretByNameStore(number)
		if store == options.SecretByNameStore_secret_by_name_store_unspecified {
			continue
		}
		reads, ok := byNameReads[store]
		if !ok || len(reads) == 0 {
			t.Errorf("store %s has no module contract in byNameReads", name)
		}
		for _, read := range reads {
			if read.field == "" || read.why == "" {
				t.Errorf("store %s has a module contract with no field or no reason in byNameReads", name)
			}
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
	if kinds < 5 {
		t.Fatalf("found %d kinds declaring a by-name delivery; the catalog carries at least 5 -- the walk is not reaching the specs", kinds)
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
