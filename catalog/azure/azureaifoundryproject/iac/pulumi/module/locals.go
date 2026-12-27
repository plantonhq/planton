package module

import (
	"strings"

	azureaifoundryprojectv1alpha1 "github.com/plantonhq/planton/catalog/azure/azureaifoundryproject/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureAiFoundryProject *azureaifoundryprojectv1alpha1.AzureAiFoundryProject

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order.
	AzureTags map[string]string
}

// identityTypeWire maps the spec's identity flavors to the provider's
// comma-joined wire values.
var identityTypeWire = map[azureaifoundryprojectv1alpha1.AzureAiFoundryProjectIdentityType]string{
	azureaifoundryprojectv1alpha1.AzureAiFoundryProjectIdentityType_SYSTEM_ASSIGNED:          "SystemAssigned",
	azureaifoundryprojectv1alpha1.AzureAiFoundryProjectIdentityType_USER_ASSIGNED:            "UserAssigned",
	azureaifoundryprojectv1alpha1.AzureAiFoundryProjectIdentityType_SYSTEM_AND_USER_ASSIGNED: "SystemAssigned, UserAssigned",
}

func initializeLocals(ctx *pulumi.Context, iacInput *azureaifoundryprojectv1alpha1.AzureAiFoundryProjectIacInput) *Locals {
	locals := &Locals{}

	locals.AzureAiFoundryProject = iacInput.Target
	target := iacInput.Target

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzureAiFoundryProject.String())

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
