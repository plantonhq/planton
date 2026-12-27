package module

import (
	"strings"

	azurecognitiveaccountv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurecognitiveaccount/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureCognitiveAccount *azurecognitiveaccountv1alpha1.AzureCognitiveAccount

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
var identityTypeWire = map[azurecognitiveaccountv1alpha1.AzureCognitiveAccountIdentityType]string{
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountIdentityType_SYSTEM_ASSIGNED:          "SystemAssigned",
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountIdentityType_USER_ASSIGNED:            "UserAssigned",
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountIdentityType_SYSTEM_AND_USER_ASSIGNED: "SystemAssigned, UserAssigned",
}

// networkAclsBypassWire maps the spec's bypass enum to the provider's wire
// values. Unspecified is absent -- the property is omitted so ARM applies
// its default.
var networkAclsBypassWire = map[azurecognitiveaccountv1alpha1.AzureCognitiveAccountNetworkAclsBypass]string{
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountNetworkAclsBypass_AZURE_SERVICES: "AzureServices",
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountNetworkAclsBypass_NONE:           "None",
}

// raiContentLevelWire maps the spec's content-severity enum to the
// provider's wire values.
var raiContentLevelWire = map[azurecognitiveaccountv1alpha1.AzureCognitiveAccountRaiPolicyContentLevel]string{
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountRaiPolicyContentLevel_LOW:    "Low",
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountRaiPolicyContentLevel_MEDIUM: "Medium",
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountRaiPolicyContentLevel_HIGH:   "High",
}

// raiPolicyModeWire maps the spec's responsible-AI policy modes to the
// provider's wire values.
var raiPolicyModeWire = map[azurecognitiveaccountv1alpha1.AzureCognitiveAccountRaiPolicyMode]string{
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountRaiPolicyMode_DEFAULT:             "Default",
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountRaiPolicyMode_BLOCKING:            "Blocking",
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountRaiPolicyMode_ASYNCHRONOUS_FILTER: "AsynchronousFilter",
	azurecognitiveaccountv1alpha1.AzureCognitiveAccountRaiPolicyMode_DEFERRED:            "Deferred",
}

func initializeLocals(ctx *pulumi.Context, iacInput *azurecognitiveaccountv1alpha1.AzureCognitiveAccountIacInput) *Locals {
	locals := &Locals{}

	locals.AzureCognitiveAccount = iacInput.Target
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
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzureCognitiveAccount.String())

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
