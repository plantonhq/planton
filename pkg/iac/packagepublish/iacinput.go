package packagepublish

import (
	"context"

	"github.com/pkg/errors"
	"google.golang.org/protobuf/encoding/protojson"
	"gopkg.in/yaml.v3"

	azurefunctionappflexconsumptionv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurefunctionappflexconsumption/v1alpha1"
	"github.com/plantonhq/planton/pkg/protobufyaml"
)

// flexKind is the kind name a Flex Consumption app's IaC input carries.
const flexKind = "AzureFunctionAppFlexConsumption"

// PublishIacInput publishes after a Pulumi update, reading the target and the
// sign-in from the IaC input the program ran with (its provider_config), the
// way stagedassets.StageIacInput reads what it stages. Every kind but one that
// needs a publish returns at once, without parsing the input.
func PublishIacInput(ctx context.Context, iacInputYaml []byte, workDir string) error {
	var head struct {
		Target struct {
			Kind string `yaml:"kind"`
		} `yaml:"target"`
	}
	if err := yaml.Unmarshal(iacInputYaml, &head); err != nil {
		return errors.Wrap(err, "failed to read the IaC input's target kind")
	}
	if head.Target.Kind != flexKind {
		return nil
	}
	jsonBytes, err := protobufyaml.YAMLToJSON(iacInputYaml)
	if err != nil {
		return errors.Wrap(err, "failed to convert the IaC input to JSON")
	}
	input := new(azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIacInput)
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(jsonBytes, input); err != nil {
		return errors.Wrap(err, "failed to read the IaC input")
	}
	signIn := AzureSignInFromProviderConfig(input.GetProviderConfig())
	if signIn.SubscriptionID == "" {
		// A connection that names no subscription leaves it to the machine's
		// own sign-in, as the provider does.
		signIn = AzureSignInFromEnv(nil)
	}
	return Publish(ctx, Request{Target: input.GetTarget(), WorkDir: workDir, Azure: signIn})
}
