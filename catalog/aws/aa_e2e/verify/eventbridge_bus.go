package verify

import (
	"context"
	"errors"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	pkgerrors "github.com/pkg/errors"
)

// eventBridgeBusVerifier verifies an AwsEventBridgeBus via DescribeEventBus,
// keyed on bus_name.
type eventBridgeBusVerifier struct{}

func (*eventBridgeBusVerifier) IDOutputKey() string { return "bus_name" }

func (*eventBridgeBusVerifier) VerifyExists(ctx context.Context, cfg aws.Config, id, region string) error {
	exists, err := eventBridgeBusExists(ctx, cfg, id, region)
	if err != nil {
		return pkgerrors.Wrapf(err, "awseventbridgebus verify-exists failed for %q", id)
	}
	if !exists {
		return pkgerrors.Errorf("awseventbridgebus %q not found after deploy", id)
	}
	return nil
}

func (*eventBridgeBusVerifier) VerifyAbsent(ctx context.Context, cfg aws.Config, id, region string) error {
	exists, err := eventBridgeBusExists(ctx, cfg, id, region)
	if err != nil {
		return pkgerrors.Wrapf(err, "awseventbridgebus verify-absent failed for %q", id)
	}
	if exists {
		return pkgerrors.Errorf("awseventbridgebus %q still exists after destroy", id)
	}
	return nil
}

func eventBridgeBusExists(ctx context.Context, cfg aws.Config, busName, region string) (bool, error) {
	client := eventbridge.NewFromConfig(cfg, func(o *eventbridge.Options) {
		if region != "" {
			o.Region = region
		}
	})
	_, err := client.DescribeEventBus(ctx, &eventbridge.DescribeEventBusInput{
		Name: aws.String(busName),
	})
	if err == nil {
		return true, nil
	}
	var notFound *types.ResourceNotFoundException
	if errors.As(err, &notFound) {
		return false, nil
	}
	return false, err
}

// busLogTypesByLevel are the vended log types an event bus writes at each
// log level: a level writes its own type and every less verbose one.
var busLogTypesByLevel = map[types.Level][]string{
	types.LevelError: {"ERROR_LOGS"},
	types.LevelInfo:  {"ERROR_LOGS", "INFO_LOGS"},
	types.LevelTrace: {"ERROR_LOGS", "INFO_LOGS", "TRACE_LOGS"},
}

// verifyEventBridgeBusLogDelivery checks that an event bus's logs really go
// somewhere: CloudWatch Logs holds a delivery source on the bus's ARN, and the
// bus's own log level writes the source's log type. A bus's log_config alone
// keeps no record, and a delivery source of a type the level never writes
// delivers nothing; either way a deploy is green and no log ever arrives. It
// runs where the bus and its delivery are composed: the log delivery's
// verifier, for a vended source on an event bus.
func verifyEventBridgeBusLogDelivery(ctx context.Context, cfg aws.Config, busARN, logType string) error {
	region := regionFromARN(busARN)
	logs := cloudwatchlogs.NewFromConfig(cfg, func(o *cloudwatchlogs.Options) {
		if region != "" {
			o.Region = region
		}
	})
	var onBus []string
	pages := cloudwatchlogs.NewDescribeDeliverySourcesPaginator(logs, &cloudwatchlogs.DescribeDeliverySourcesInput{})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return pkgerrors.Wrap(err, "listing delivery sources")
		}
		for _, source := range page.DeliverySources {
			for _, arn := range source.ResourceArns {
				if arn == busARN {
					onBus = append(onBus, aws.ToString(source.LogType))
				}
			}
		}
	}
	if len(onBus) == 0 {
		return pkgerrors.Errorf("no delivery source is on event bus %s: its log records go nowhere", busARN)
	}

	events := eventbridge.NewFromConfig(cfg, func(o *eventbridge.Options) {
		if region != "" {
			o.Region = region
		}
	})
	bus, err := events.DescribeEventBus(ctx, &eventbridge.DescribeEventBusInput{Name: aws.String(busARN)})
	if err != nil {
		return pkgerrors.Wrapf(err, "reading event bus %s", busARN)
	}
	level := types.LevelOff
	if bus.LogConfig != nil && bus.LogConfig.Level != "" {
		level = bus.LogConfig.Level
	}
	written := busLogTypesByLevel[level]
	for _, t := range written {
		if t == logType {
			return nil
		}
	}
	return pkgerrors.Errorf("event bus %s logs at level %s, which writes [%s], so the %s source on it (sources on the bus: %s) delivers nothing",
		busARN, level, strings.Join(written, ", "), logType, strings.Join(onBus, ", "))
}
