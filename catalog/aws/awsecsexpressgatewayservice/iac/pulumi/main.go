// Package main provides the Pulumi program entrypoint for an AWS ECS Express
// Gateway Service.
package main

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/catalog/aws/awsecsexpressgatewayservice/iac/pulumi/module"
	awsecsexpressgatewayservicev1alpha1 "github.com/plantonhq/planton/catalog/aws/awsecsexpressgatewayservice/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/iacinput"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		iacInput := &awsecsexpressgatewayservicev1alpha1.AwsEcsExpressGatewayServiceIacInput{}

		if err := iacinput.LoadIacInput(ctx, iacInput); err != nil {
			return errors.Wrap(err, "failed to load iac-input")
		}

		return module.Resources(ctx, iacInput)
	})
}
