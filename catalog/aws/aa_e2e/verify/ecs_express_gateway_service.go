package verify

import (
	"context"
	"errors"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
	pkgerrors "github.com/pkg/errors"
)

// ecsExpressGatewayServiceVerifier verifies an AwsEcsExpressGatewayService
// via DescribeExpressGatewayService, keyed on the service ARN.
//
// Existence is "ACTIVE with an HTTPS address": AWS reports the service's
// one ingress path (its https://<id>.ecs.<region>.on.aws endpoint) from the
// moment it is created, so a service without one is not what the kind
// promises. Like a classic ECS service, a deleted Express service may stay
// describable for a while in a non-ACTIVE status, so absence accepts a
// not-found error, a missing cluster, or any status other than ACTIVE.
type ecsExpressGatewayServiceVerifier struct{}

func (*ecsExpressGatewayServiceVerifier) IDOutputKey() string { return "service_arn" }

func (*ecsExpressGatewayServiceVerifier) VerifyExists(ctx context.Context, cfg aws.Config, id, region string) error {
	service, err := describeExpressGatewayService(ctx, cfg, id, region)
	if err != nil {
		return pkgerrors.Wrapf(err, "awsecsexpressgatewayservice verify-exists failed for %q", id)
	}
	if service == nil || service.Status == nil || service.Status.StatusCode != types.ExpressGatewayServiceStatusCodeActive {
		return pkgerrors.Errorf("awsecsexpressgatewayservice %q not ACTIVE after deploy", id)
	}
	for _, configuration := range service.ActiveConfigurations {
		for _, path := range configuration.IngressPaths {
			if strings.HasPrefix(aws.ToString(path.Endpoint), "https://") {
				return nil
			}
		}
	}
	return pkgerrors.Errorf("awsecsexpressgatewayservice %q is ACTIVE but reports no HTTPS endpoint", id)
}

func (*ecsExpressGatewayServiceVerifier) VerifyAbsent(ctx context.Context, cfg aws.Config, id, region string) error {
	service, err := describeExpressGatewayService(ctx, cfg, id, region)
	if err != nil {
		return pkgerrors.Wrapf(err, "awsecsexpressgatewayservice verify-absent failed for %q", id)
	}
	if service != nil && service.Status != nil && service.Status.StatusCode == types.ExpressGatewayServiceStatusCodeActive {
		return pkgerrors.Errorf("awsecsexpressgatewayservice %q still ACTIVE after destroy", id)
	}
	return nil
}

// describeExpressGatewayService returns the described service, or nil when
// AWS no longer knows it (or its cluster).
func describeExpressGatewayService(ctx context.Context, cfg aws.Config, arn, region string) (*types.ECSExpressGatewayService, error) {
	client := ecs.NewFromConfig(cfg, func(o *ecs.Options) {
		if region != "" {
			o.Region = region
		}
	})
	described, err := client.DescribeExpressGatewayService(ctx, &ecs.DescribeExpressGatewayServiceInput{ServiceArn: &arn})
	if err != nil {
		var serviceNotFound *types.ServiceNotFoundException
		var clusterNotFound *types.ClusterNotFoundException
		var resourceNotFound *types.ResourceNotFoundException
		if errors.As(err, &serviceNotFound) || errors.As(err, &clusterNotFound) || errors.As(err, &resourceNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return described.Service, nil
}
