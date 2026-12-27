package module

import (
	"testing"

	azurepostgresqlflexibleserverv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurepostgresqlflexibleserver/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared"
)

// A spec tag named like one of Planton's identity keys loses to the identity
// value, and every other spec tag reaches the server as written -- the same
// merge order as the OpenTofu module (tf/locals.tf, final_tags).
func TestInitializeLocals_IdentityTagsWinOverSpecTags(t *testing.T) {
	locals := initializeLocals(nil, &azurepostgresqlflexibleserverv1alpha1.AzurePostgresqlFlexibleServerIacInput{
		Target: &azurepostgresqlflexibleserverv1alpha1.AzurePostgresqlFlexibleServer{
			Metadata: &shared.CatalogObjectMetadata{Name: "orders-db", Id: "comp-123", Org: "acme", Env: "prod"},
			Spec: &azurepostgresqlflexibleserverv1alpha1.AzurePostgresqlFlexibleServerSpec{
				Tags: map[string]string{
					azuretagkeys.ResourceId:   "spoofed",
					azuretagkeys.Organization: "globex",
					"cost_center":             "finance",
				},
			},
		},
	})

	for key, want := range map[string]string{
		azuretagkeys.ResourceId:   "comp-123",
		azuretagkeys.Organization: "acme",
		azuretagkeys.Environment:  "prod",
		azuretagkeys.ResourceName: "orders-db",
		"cost_center":             "finance",
	} {
		if got := locals.AzureTags[key]; got != want {
			t.Errorf("AzureTags[%q] = %q, want %q", key, got, want)
		}
	}
}
