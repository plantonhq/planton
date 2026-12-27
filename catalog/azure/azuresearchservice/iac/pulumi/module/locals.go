package module

import (
	"strings"

	azuresearchservicev1alpha1 "github.com/plantonhq/planton/catalog/azure/azuresearchservice/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureSearchService *azuresearchservicev1alpha1.AzureSearchService

	// ResourceGroupName is a StringValueOrRef field; the platform middleware
	// resolves valueFrom references before IaC modules run, so GetValue()
	// always returns the resolved literal name.
	ResourceGroupName string

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order.
	AzureTags map[string]string
}

// identityTypeWire maps the spec's identity flavors to the provider's
// comma-joined wire values.
var identityTypeWire = map[azuresearchservicev1alpha1.AzureSearchServiceIdentityType]string{
	azuresearchservicev1alpha1.AzureSearchServiceIdentityType_SYSTEM_ASSIGNED:          "SystemAssigned",
	azuresearchservicev1alpha1.AzureSearchServiceIdentityType_USER_ASSIGNED:            "UserAssigned",
	azuresearchservicev1alpha1.AzureSearchServiceIdentityType_SYSTEM_AND_USER_ASSIGNED: "SystemAssigned, UserAssigned",
}

// hostingModeWire maps the spec's hosting modes to the provider's wire
// values (the ARM enum is camelCase). Unspecified is absent -- the
// property is omitted so the provider applies its default, "default".
var hostingModeWire = map[azuresearchservicev1alpha1.AzureSearchServiceHostingMode]string{
	azuresearchservicev1alpha1.AzureSearchServiceHostingMode_DEFAULT:      "default",
	azuresearchservicev1alpha1.AzureSearchServiceHostingMode_HIGH_DENSITY: "highDensity",
}

func initializeLocals(ctx *pulumi.Context, iacInput *azuresearchservicev1alpha1.AzureSearchServiceIacInput) *Locals {
	locals := &Locals{}

	locals.AzureSearchService = iacInput.Target
	target := iacInput.Target

	locals.ResourceGroupName = target.Spec.ResourceGroup.GetValue()

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzureSearchService.String())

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
