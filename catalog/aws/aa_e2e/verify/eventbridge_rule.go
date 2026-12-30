package verify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	pkgerrors "github.com/pkg/errors"
)

// eventBridgeRuleVerifier verifies an AwsEventBridgeRule via DescribeRule.
// Custom-bus rules need the bus name as well as the rule name; rule_name alone
// is insufficient, so verification reads rule_arn to derive the bus when the
// ARN carries a bus segment (arn:...:rule/<bus>/<rule>).
//
// A rule that exists can still deliver nothing: a target whose own policy
// does not admit the rule refuses every event, and the deploy is green
// either way. So for an enabled pattern rule with SQS targets, the verifier
// publishes one event the pattern matches and requires it to arrive on every
// SQS target (verifyEventBridgeRuleDelivers).
type eventBridgeRuleVerifier struct{}

func (*eventBridgeRuleVerifier) IDOutputKey() string { return "rule_name" }

func (*eventBridgeRuleVerifier) VerifyExists(ctx context.Context, cfg aws.Config, id, region string) error {
	return pkgerrors.Errorf("awseventbridgerule verify-exists requires full outputs (rule_arn); use OutputsVerifier path")
}

func (*eventBridgeRuleVerifier) VerifyAbsent(ctx context.Context, cfg aws.Config, id, region string) error {
	return pkgerrors.Errorf("awseventbridgerule verify-absent requires full outputs (rule_arn); use OutputsVerifier path")
}

func (*eventBridgeRuleVerifier) VerifyExistsFromOutputs(ctx context.Context, cfg aws.Config, outputs map[string]interface{}, region string) error {
	busName, ruleName, err := eventBridgeRuleLookup(outputs)
	if err != nil {
		return pkgerrors.Wrap(err, "awseventbridgerule verify-exists")
	}
	exists, err := eventBridgeRuleExists(ctx, cfg, busName, ruleName, region)
	if err != nil {
		return pkgerrors.Wrapf(err, "awseventbridgerule verify-exists failed for bus %q rule %q", busName, ruleName)
	}
	if !exists {
		return pkgerrors.Errorf("awseventbridgerule %q on bus %q not found after deploy", ruleName, busName)
	}
	if arnRegion := regionFromARN(stringOutputMap(outputs, "rule_arn")); arnRegion != "" {
		region = arnRegion
	}
	if err := verifyEventBridgeRuleDelivers(ctx, cfg, busName, ruleName, stringOutputMap(outputs, "rule_arn"), region); err != nil {
		return pkgerrors.Wrapf(err, "awseventbridgerule %q on bus %q", ruleName, busName)
	}
	return nil
}

func (*eventBridgeRuleVerifier) VerifyAbsentFromOutputs(ctx context.Context, cfg aws.Config, outputs map[string]interface{}, region string) error {
	busName, ruleName, err := eventBridgeRuleLookup(outputs)
	if err != nil {
		return pkgerrors.Wrap(err, "awseventbridgerule verify-absent")
	}
	exists, err := eventBridgeRuleExists(ctx, cfg, busName, ruleName, region)
	if err != nil {
		return pkgerrors.Wrapf(err, "awseventbridgerule verify-absent failed for bus %q rule %q", busName, ruleName)
	}
	if exists {
		return pkgerrors.Errorf("awseventbridgerule %q on bus %q still exists after destroy", ruleName, busName)
	}
	return nil
}

func eventBridgeRuleLookup(outputs map[string]interface{}) (busName, ruleName string, err error) {
	ruleName = stringOutputMap(outputs, "rule_name")
	if ruleName == "" {
		return "", "", pkgerrors.New("no rule_name in outputs -- cannot verify")
	}
	ruleARN := stringOutputMap(outputs, "rule_arn")
	busName = "default"
	if ruleARN != "" {
		if bus, name, ok := parseEventBusFromRuleARN(ruleARN); ok {
			busName = bus
			if ruleName == "" {
				ruleName = name
			}
		}
	}
	return busName, ruleName, nil
}

// parseEventBusFromRuleARN extracts the event bus and rule name from an
// EventBridge rule ARN. Default-bus rules use arn:...:rule/<rule-name>;
// custom-bus rules use arn:...:rule/<bus-name>/<rule-name>.
func parseEventBusFromRuleARN(ruleARN string) (busName, ruleName string, ok bool) {
	const marker = ":rule/"
	idx := strings.Index(ruleARN, marker)
	if idx < 0 {
		return "", "", false
	}
	rest := ruleARN[idx+len(marker):]
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) == 2 {
		return parts[0], parts[1], true
	}
	return "default", parts[0], true
}

func eventBridgeRuleExists(ctx context.Context, cfg aws.Config, busName, ruleName, region string) (bool, error) {
	client := eventbridge.NewFromConfig(cfg, func(o *eventbridge.Options) {
		if region != "" {
			o.Region = region
		}
	})
	in := &eventbridge.DescribeRuleInput{Name: aws.String(ruleName)}
	if busName != "" && busName != "default" {
		in.EventBusName = aws.String(busName)
	}
	_, err := client.DescribeRule(ctx, in)
	if err == nil {
		return true, nil
	}
	var notFound *types.ResourceNotFoundException
	if errors.As(err, &notFound) {
		return false, nil
	}
	return false, err
}

// deliveryWait bounds how long the verifier waits for a published event to
// reach a target queue. EventBridge delivers within seconds; the margin
// covers a queue policy still propagating right after the fixture's deploy.
const deliveryWait = 90 * time.Second

// deliveryProbeKey is the detail field the published event carries, so a
// target whose input drops the event id can still be matched.
const deliveryProbeKey = "planton-e2e-probe"

// verifyEventBridgeRuleDelivers publishes one event the rule's pattern
// matches, on the rule's bus, and requires it on every SQS target, deleting
// what it reads. A schedule rule, a disabled rule, or a rule without SQS
// targets has nothing to prove this way and passes.
func verifyEventBridgeRuleDelivers(ctx context.Context, cfg aws.Config, busName, ruleName, ruleARN, region string) error {
	events := eventbridge.NewFromConfig(cfg, func(o *eventbridge.Options) {
		if region != "" {
			o.Region = region
		}
	})
	var bus *string
	if busName != "" && busName != "default" {
		bus = aws.String(busName)
	}
	rule, err := events.DescribeRule(ctx, &eventbridge.DescribeRuleInput{Name: aws.String(ruleName), EventBusName: bus})
	if err != nil {
		return pkgerrors.Wrap(err, "reading the rule's pattern")
	}
	if aws.ToString(rule.EventPattern) == "" || rule.State == types.RuleStateDisabled {
		return nil
	}
	listed, err := events.ListTargetsByRule(ctx, &eventbridge.ListTargetsByRuleInput{Rule: aws.String(ruleName), EventBusName: bus})
	if err != nil {
		return pkgerrors.Wrap(err, "listing the rule's targets")
	}
	var queues []types.Target
	for _, target := range listed.Targets {
		if strings.HasPrefix(aws.ToString(target.Arn), "arn:aws:sqs:") {
			queues = append(queues, target)
		}
	}
	if len(queues) == 0 {
		return nil
	}

	var pattern map[string]interface{}
	if err := json.Unmarshal([]byte(aws.ToString(rule.EventPattern)), &pattern); err != nil {
		return pkgerrors.Wrap(err, "parsing the rule's pattern")
	}
	probe := strconv.FormatInt(time.Now().UnixNano(), 36)
	entry, err := eventMatchingPattern(pattern, probe)
	if err != nil {
		return err
	}
	entry.EventBusName = bus
	put, err := events.PutEvents(ctx, &eventbridge.PutEventsInput{Entries: []types.PutEventsRequestEntry{entry}})
	if err != nil {
		return pkgerrors.Wrap(err, "publishing a matching event")
	}
	if put.FailedEntryCount > 0 || len(put.Entries) != 1 {
		reason := "no entry"
		if len(put.Entries) == 1 {
			reason = aws.ToString(put.Entries[0].ErrorCode) + ": " + aws.ToString(put.Entries[0].ErrorMessage)
		}
		return pkgerrors.Errorf("the bus refused the matching event (%s)", reason)
	}
	eventID := aws.ToString(put.Entries[0].EventId)

	queuesClient := sqs.NewFromConfig(cfg, func(o *sqs.Options) {
		if region != "" {
			o.Region = region
		}
	})
	for _, target := range queues {
		if err := receiveDelivered(ctx, queuesClient, aws.ToString(target.Arn), eventID, probe); err != nil {
			return pkgerrors.Wrapf(err, "target %q never received event %s: its queue's policy must allow sqs:SendMessage to events.amazonaws.com with aws:SourceArn %s",
				aws.ToString(target.Id), eventID, ruleARN)
		}
	}
	return nil
}

// receiveDelivered long-polls the queue until a message carries the event id
// or the probe, deleting every message it reads (the queue is the scenario's
// own fixture).
func receiveDelivered(ctx context.Context, client *sqs.Client, queueARN, eventID, probe string) error {
	parts := strings.Split(queueARN, ":")
	if len(parts) != 6 {
		return pkgerrors.Errorf("%q is not an SQS queue ARN", queueARN)
	}
	url, err := client.GetQueueUrl(ctx, &sqs.GetQueueUrlInput{QueueName: aws.String(parts[5]), QueueOwnerAWSAccountId: aws.String(parts[4])})
	if err != nil {
		return pkgerrors.Wrapf(err, "finding queue %s", queueARN)
	}
	deadline := time.Now().Add(deliveryWait)
	for time.Now().Before(deadline) {
		received, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
			QueueUrl:            url.QueueUrl,
			MaxNumberOfMessages: 10,
			WaitTimeSeconds:     10,
		})
		if err != nil {
			return pkgerrors.Wrapf(err, "receiving from %s", queueARN)
		}
		found := false
		for _, message := range received.Messages {
			body := aws.ToString(message.Body)
			if strings.Contains(body, eventID) || strings.Contains(body, probe) {
				found = true
			}
			if _, err := client.DeleteMessage(ctx, &sqs.DeleteMessageInput{QueueUrl: url.QueueUrl, ReceiptHandle: message.ReceiptHandle}); err != nil {
				return pkgerrors.Wrapf(err, "deleting a received message from %s", queueARN)
			}
		}
		if found {
			return nil
		}
	}
	return pkgerrors.Errorf("nothing arrived on %s within %s", queueARN, deliveryWait)
}

// eventMatchingPattern builds a PutEvents entry the pattern matches: each
// field takes the pattern's first exact value. The detail also carries the
// probe. A pattern that matches only by a content filter (prefix, numeric,
// anything-but, ...) or on a field PutEvents cannot set fails loudly, so a
// scenario never passes without its delivery being proven.
func eventMatchingPattern(pattern map[string]interface{}, probe string) (types.PutEventsRequestEntry, error) {
	entry := types.PutEventsRequestEntry{DetailType: aws.String("Planton E2E probe")}
	detail := map[string]interface{}{}
	for key, value := range pattern {
		switch key {
		case "source":
			v, err := firstExactValue(key, value)
			if err != nil {
				return entry, err
			}
			entry.Source = aws.String(fmt.Sprint(v))
		case "detail-type":
			v, err := firstExactValue(key, value)
			if err != nil {
				return entry, err
			}
			entry.DetailType = aws.String(fmt.Sprint(v))
		case "resources":
			v, err := firstExactValue(key, value)
			if err != nil {
				return entry, err
			}
			entry.Resources = []string{fmt.Sprint(v)}
		case "detail":
			fields, ok := value.(map[string]interface{})
			if !ok {
				return entry, pkgerrors.New("the pattern's detail is not an object")
			}
			built, err := detailMatching("detail", fields)
			if err != nil {
				return entry, err
			}
			detail = built
		default:
			return entry, pkgerrors.Errorf("the pattern matches on %q, which a published event cannot set", key)
		}
	}
	if entry.Source == nil {
		return entry, pkgerrors.New("the pattern names no source")
	}
	detail[deliveryProbeKey] = probe
	body, err := json.Marshal(detail)
	if err != nil {
		return entry, pkgerrors.Wrap(err, "encoding the event's detail")
	}
	entry.Detail = aws.String(string(body))
	return entry, nil
}

func detailMatching(path string, fields map[string]interface{}) (map[string]interface{}, error) {
	built := map[string]interface{}{}
	for key, value := range fields {
		if nested, ok := value.(map[string]interface{}); ok {
			child, err := detailMatching(path+"."+key, nested)
			if err != nil {
				return nil, err
			}
			built[key] = child
			continue
		}
		v, err := firstExactValue(path+"."+key, value)
		if err != nil {
			return nil, err
		}
		built[key] = v
	}
	return built, nil
}

// firstExactValue is the first string, number or boolean in a pattern's
// value list.
func firstExactValue(path string, value interface{}) (interface{}, error) {
	values, ok := value.([]interface{})
	if !ok {
		return nil, pkgerrors.Errorf("the pattern's %s is not a list of values", path)
	}
	for _, v := range values {
		switch v.(type) {
		case string, float64, bool:
			return v, nil
		}
	}
	return nil, pkgerrors.Errorf("the pattern's %s has no exact value to publish (content filters only)", path)
}

// regionFromARN is an ARN's region part, or "" when it has none.
func regionFromARN(arn string) string {
	parts := strings.SplitN(arn, ":", 6)
	if len(parts) < 6 {
		return ""
	}
	return parts[3]
}
