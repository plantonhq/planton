package module

import (
	"strings"

	azuremachinelearningcomputeinstancev1alpha1 "github.com/plantonhq/planton/catalog/azure/azuremachinelearningcomputeinstance/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureMachineLearningComputeInstance *azuremachinelearningcomputeinstancev1alpha1.AzureMachineLearningComputeInstance

	// WorkspaceId is a StringValueOrRef field; the platform middleware
	// resolves valueFrom references before IaC modules run, so GetValue()
	// always returns the resolved literal ARM ID.
	WorkspaceId string

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order. NOTE: instance tags are ForceNew on the provider -- changing any tag
	// replaces the instance (its OS disk and local files go with it).
	AzureTags map[string]string
}

// identityTypeWire maps the spec's identity flavors to the provider's
// comma-joined wire values.
var identityTypeWire = map[azuremachinelearningcomputeinstancev1alpha1.AzureMachineLearningComputeInstanceIdentityType]string{
	azuremachinelearningcomputeinstancev1alpha1.AzureMachineLearningComputeInstanceIdentityType_SYSTEM_ASSIGNED:          "SystemAssigned",
	azuremachinelearningcomputeinstancev1alpha1.AzureMachineLearningComputeInstanceIdentityType_USER_ASSIGNED:            "UserAssigned",
	azuremachinelearningcomputeinstancev1alpha1.AzureMachineLearningComputeInstanceIdentityType_SYSTEM_AND_USER_ASSIGNED: "SystemAssigned, UserAssigned",
}

func initializeLocals(ctx *pulumi.Context, iacInput *azuremachinelearningcomputeinstancev1alpha1.AzureMachineLearningComputeInstanceIacInput) *Locals {
	locals := &Locals{}

	locals.AzureMachineLearningComputeInstance = iacInput.Target
	target := iacInput.Target

	locals.WorkspaceId = target.Spec.WorkspaceId.GetValue()

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzureMachineLearningComputeInstance.String())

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
