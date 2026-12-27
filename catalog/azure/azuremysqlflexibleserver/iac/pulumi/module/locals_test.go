package module

import (
	"testing"

	azuremysqlflexibleserverv1alpha1 "github.com/plantonhq/planton/catalog/azure/azuremysqlflexibleserver/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared"
)

// A spec tag named like one of Planton's identity keys loses to the identity
// value, and every other spec tag reaches the server as written -- the same
// merge order as the OpenTofu module (tf/locals.tf, final_tags).
func TestInitializeLocals_IdentityTagsWinOverSpecTags(t *testing.T) {
	locals := initializeLocals(nil, &azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerIacInput{
		Target: &azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServer{
			Metadata: &shared.CatalogObjectMetadata{Name: "orders-db", Id: "comp-123", Org: "acme", Env: "prod"},
			Spec: &azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerSpec{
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
