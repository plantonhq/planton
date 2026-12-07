package module

import (
	"strconv"

	awsecsexpressgatewayservicev1alpha1 "github.com/plantonhq/planton/catalog/aws/awsecsexpressgatewayservice/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/aws/awstagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
)

// The spec's defaults are AWS's own (read live). The platform fills them
// before the module runs; the module applies the same values to a spec that
// leaves them unset, so both engines deploy one service from one input.
const (
	defaultCpu             = 1024
	defaultMemory          = 2048
	defaultHealthCheckPath = "/"
	defaultContainerPort   = 80
	defaultScalingMetric   = "AVERAGE_CPU"
	defaultScalingTarget   = 60
	defaultMinTaskCount    = 1
	defaultMaxTaskCount    = 20
	defaultLogStreamPrefix = "ecs"
)

// Locals holds the IaC input's target and the values derived from it.
type Locals struct {
	Target *awsecsexpressgatewayservicev1alpha1.AwsEcsExpressGatewayService
	// ServiceName is the component's name, which is the service's name in ECS
	// (and so part of its ARN); changing it replaces the service.
	ServiceName string
	AwsTags     map[string]string
}

func initializeLocals(iacInput *awsecsexpressgatewayservicev1alpha1.AwsEcsExpressGatewayServiceIacInput) *Locals {
	target := iacInput.Target
	return &Locals{
		Target:      target,
		ServiceName: target.Metadata.Name,
		// Resource-identity tags, matching the OpenTofu module key-for-key.
		AwsTags: map[string]string{
			awstagkeys.Name:         target.Metadata.Name,
			awstagkeys.Resource:     strconv.FormatBool(true),
			awstagkeys.Organization: target.Metadata.Org,
			awstagkeys.Environment:  target.Metadata.Env,
			awstagkeys.ResourceKind: catalogkind.CatalogKind_AwsEcsExpressGatewayService.String(),
			awstagkeys.ResourceId:   target.Metadata.Id,
		},
	}
}
