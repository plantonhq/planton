package module

import (
	"strings"

	azurecognitiveaccountprojectv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurecognitiveaccountproject/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureCognitiveAccountProject *azurecognitiveaccountprojectv1alpha1.AzureCognitiveAccountProject

	// CognitiveAccountId is a StringValueOrRef field; the platform
	// middleware resolves valueFrom references before IaC modules run, so
	// GetValue() always returns the resolved literal ARM ID.
	CognitiveAccountId string

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order.
	AzureTags map[string]string
}

// identityTypeWire maps the spec's identity flavors to the provider's
// comma-joined wire values.
var identityTypeWire = map[azurecognitiveaccountprojectv1alpha1.AzureCognitiveAccountProjectIdentityType]string{
	azurecognitiveaccountprojectv1alpha1.AzureCognitiveAccountProjectIdentityType_SYSTEM_ASSIGNED:          "SystemAssigned",
	azurecognitiveaccountprojectv1alpha1.AzureCognitiveAccountProjectIdentityType_USER_ASSIGNED:            "UserAssigned",
	azurecognitiveaccountprojectv1alpha1.AzureCognitiveAccountProjectIdentityType_SYSTEM_AND_USER_ASSIGNED: "SystemAssigned, UserAssigned",
}

func initializeLocals(ctx *pulumi.Context, iacInput *azurecognitiveaccountprojectv1alpha1.AzureCognitiveAccountProjectIacInput) *Locals {
	locals := &Locals{}

	locals.AzureCognitiveAccountProject = iacInput.Target
	target := iacInput.Target

	locals.CognitiveAccountId = target.Spec.CognitiveAccountId.GetValue()

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzureCognitiveAccountProject.String())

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
