package module

import (
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/ecs"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// The output keys, matching outputs.proto and the OpenTofu module's outputs.
const (
	OpEndpoint           = "endpoint"
	OpIngressAccessType  = "ingress_access_type"
	OpServiceArn         = "service_arn"
	OpServiceName        = "service_name"
	OpServiceRevisionArn = "service_revision_arn"
	OpCluster            = "cluster"
)

// exportOutputs publishes the service's outputs. AWS reports one ingress
// path per service: its address and who can reach it.
func exportOutputs(ctx *pulumi.Context, service *ecs.ExpressGatewayService) {
	ingress := service.IngressPaths.Index(pulumi.Int(0))
	ctx.Export(OpEndpoint, ingress.Endpoint())
	ctx.Export(OpIngressAccessType, ingress.AccessType())
	ctx.Export(OpServiceArn, service.ServiceArn)
	ctx.Export(OpServiceName, service.ServiceName)
	ctx.Export(OpServiceRevisionArn, service.ServiceRevisionArn)
	ctx.Export(OpCluster, service.Cluster)
}
