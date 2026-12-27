package module

import (
	"strings"

	azurefrontdoorendpointv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurefrontdoorendpoint/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureFrontDoorEndpoint *azurefrontdoorendpointv1alpha1.AzureFrontDoorEndpoint
	ProfileId              string
	AzureTags              map[string]string
}

func initializeLocals(ctx *pulumi.Context, iacInput *azurefrontdoorendpointv1alpha1.AzureFrontDoorEndpointIacInput) *Locals {
	locals := &Locals{}

	locals.AzureFrontDoorEndpoint = iacInput.Target
	target := iacInput.Target

	locals.ProfileId = target.Spec.ProfileId.GetValue()

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for key, value := range target.Spec.Tags {
		locals.AzureTags[key] = value
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzureFrontDoorEndpoint.String())

	if target.Metadata.Id != "" {
		locals.AzureTags[azuretagkeys.ResourceId] = target.Metadata.Id
	}

	if target.Metadata.Org != "" {
		locals.AzureTags[azuretagkeys.Organization] = target.Metadata.Org
	}

	if target.Metadata.Env != "" {
		locals.AzureTags[azuretagkeys.Environment] = target.Metadata.Env
	}

	return locals
}
