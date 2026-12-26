package module

import (
	"github.com/plantonhq/planton/shared/catalogkind"

	iamrolev1 "github.com/plantonhq/planton/catalog/aws/awsiamrole/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/aws/awstagkeys"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AwsIamRole *iamrolev1.AwsIamRole
	AwsTags    map[string]string

	// ConnectionPermissionsBoundaryArn is the managed policy every role this
	// deployment creates must carry as its permissions boundary, set when the
	// connection's Access Granting names roles (the provider config's
	// permissions_boundary_arn; the Terraform module reads the same value as
	// var.permissions_boundary_arn). Empty otherwise.
	ConnectionPermissionsBoundaryArn string

	// AcceptedPermissionsBoundaryArns are the other managed policies a role
	// this deployment creates may carry as its own permissions boundary, set
	// when the connection turns on Cluster add-on permissions (the provider
	// config's accepted_permissions_boundary_arns; the Terraform module reads
	// the same list as var.accepted_permissions_boundary_arns). A spec
	// boundary that is one of them is kept. Empty otherwise.
	AcceptedPermissionsBoundaryArns []string
}

func initializeLocals(ctx *pulumi.Context, iacInput *iamrolev1.AwsIamRoleIacInput) *Locals {
	locals := &Locals{}
	locals.AwsIamRole = iacInput.Target
	locals.ConnectionPermissionsBoundaryArn = iacInput.GetProviderConfig().GetPermissionsBoundaryArn()
	locals.AcceptedPermissionsBoundaryArns = iacInput.GetProviderConfig().GetAcceptedPermissionsBoundaryArns()

	// Resource-identity tags match the Terraform module key-for-key
	// (Name plus the planton.ai identity keys).
	locals.AwsTags = map[string]string{
		awstagkeys.Name:         locals.AwsIamRole.Metadata.Name,
		awstagkeys.Organization: locals.AwsIamRole.Metadata.Org,
		awstagkeys.Environment:  locals.AwsIamRole.Metadata.Env,
		awstagkeys.ResourceKind: catalogkind.CatalogKind_AwsIamRole.String(),
		awstagkeys.ResourceId:   locals.AwsIamRole.Metadata.Id,
	}

	return locals
}
