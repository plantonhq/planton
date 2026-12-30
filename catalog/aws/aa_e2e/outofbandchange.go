package aa_e2e

import (
	"context"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/e2e/framework/provider"
)

// outOfBandChanges are the settings the REFRESH-CLEAN phase changes through
// AWS's own APIs, per kind directory: one setting each scenario declares,
// changed the way a person would in the console. Each returns the setting's
// name as the engine's drift names it. A kind with none here gets only the
// clean-refresh half of the phase.
var outOfBandChanges = map[string]func(ctx context.Context, cfg aws.Config, outputs map[string]interface{}) (string, error){
	"awseventbridgerule": disableEventBridgeRule,
}

// ChangeOutOfBand implements provider.OutOfBandChanger.
func (h *Harness) ChangeOutOfBand(ctx context.Context, tc *provider.KindTestContext) (string, error) {
	change, ok := outOfBandChanges[tc.Kind]
	if !ok {
		return "", nil
	}
	return change(ctx, h.cfg, tc.Outputs)
}

// disableEventBridgeRule disables the rule the lane deployed (its scenario
// leaves state unset, so the module applied ENABLED), as a person pausing it
// in the console would. The rule's ARN carries its region and, on a custom
// bus, the bus: arn:aws:events:<region>:<account>:rule/[<bus>/]<rule>.
func disableEventBridgeRule(ctx context.Context, cfg aws.Config, outputs map[string]interface{}) (string, error) {
	ruleARN := stringOutput(outputs, "rule_arn")
	if ruleARN == "" {
		return "", errors.New("no rule_arn in the outputs")
	}
	parts := strings.SplitN(ruleARN, ":", 6)
	if len(parts) != 6 || !strings.HasPrefix(parts[5], "rule/") {
		return "", errors.Errorf("rule_arn %q is not an EventBridge rule ARN", ruleARN)
	}
	region := parts[3]
	path := strings.TrimPrefix(parts[5], "rule/")
	in := &eventbridge.DisableRuleInput{Name: aws.String(path)}
	if bus, name, onCustomBus := strings.Cut(path, "/"); onCustomBus {
		in = &eventbridge.DisableRuleInput{Name: aws.String(name), EventBusName: aws.String(bus)}
	}
	client := eventbridge.NewFromConfig(cfg, func(o *eventbridge.Options) {
		if region != "" {
			o.Region = region
		}
	})
	if _, err := client.DisableRule(ctx, in); err != nil {
		return "", errors.Wrapf(err, "disabling rule %s", ruleARN)
	}
	return "state", nil
}
