package module

import (
	"fmt"
	"strconv"

	awskinesisfirehose "github.com/plantonhq/planton/catalog/aws/awskinesisfirehose/v1alpha1"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/kinesis"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// The spec models the transformation pipeline as an ordered list of TYPED
// processor blocks (lambda, metadata_extraction, decompression,
// cloudwatch_log_processing, append_delimiter, record_deaggregation) so a
// manifest reads as intent instead of AWS's internal parameter vocabulary.
// The provider takes the raw {type, parameters[]} shape, so the typed arms
// are normalized here ONCE; each destination file adapts the normalized list
// to its destination-specific SDK types (which are structurally identical
// but nominally distinct).

// processorParameter is one AWS ProcessorParameterName/value pair.
type processorParameter struct {
	Name  string
	Value string
}

// normalizedProcessor is one provider-shaped processor: the AWS ProcessorType
// plus its parameter pairs, in the spec's declared order.
type normalizedProcessor struct {
	Type       string
	Parameters []processorParameter
}

// lambdaDefaultsFor returns what Firehose uses for a Lambda processor's
// settings when they are left out, for a destination that writes with roleArn.
// The provider removes a setting from its state when it equals the default, so
// one written out in the manifest has to be left out here, or every deploy
// proposes adding it again. The provider still sends AWS the same value.
func lambdaDefaultsFor(roleArn string) map[string]string {
	return map[string]string{
		"BufferSizeInMBs":         "1",
		"BufferIntervalInSeconds": "60",
		"NumberOfRetries":         "3",
		"RoleArn":                 roleArn,
	}
}

// lambdaDefaultsForSplunk is lambdaDefaultsFor the one destination with its own
// buffer size, and no role of its own to default to.
func lambdaDefaultsForSplunk() map[string]string {
	defaults := lambdaDefaultsFor("")
	defaults["BufferSizeInMBs"] = "0.25"
	return defaults
}

// normalizeProcessors translates the typed processor arms into the provider's
// {type, parameters[]} shape. Returns nil when processing is absent or
// disabled. A Lambda setting is only sent when it is set and differs from
// lambdaDefaults.
func normalizeProcessors(processing *awskinesisfirehose.AwsKinesisFirehoseProcessing, lambdaDefaults map[string]string) []normalizedProcessor {
	if processing == nil || !processing.Enabled {
		return nil
	}

	normalized := make([]normalizedProcessor, 0, len(processing.Processors))
	for _, p := range processing.Processors {
		switch {
		case p.Lambda != nil:
			params := []processorParameter{
				{Name: "LambdaArn", Value: p.Lambda.LambdaArn.GetValue()},
			}
			sendUnlessDefault := func(name, value string) {
				if value != "" && value != lambdaDefaults[name] {
					params = append(params, processorParameter{Name: name, Value: value})
				}
			}
			if p.Lambda.BufferSizeInMbs > 0 {
				// Fractional sizes are AWS-legal (0.2-3 MiB); format without a
				// forced decimal so whole numbers render as "3", not "3.0".
				sendUnlessDefault("BufferSizeInMBs", strconv.FormatFloat(p.Lambda.BufferSizeInMbs, 'f', -1, 64))
			}
			if p.Lambda.BufferIntervalInSeconds > 0 {
				sendUnlessDefault("BufferIntervalInSeconds", fmt.Sprintf("%d", p.Lambda.BufferIntervalInSeconds))
			}
			if p.Lambda.NumberOfRetries > 0 {
				sendUnlessDefault("NumberOfRetries", fmt.Sprintf("%d", p.Lambda.NumberOfRetries))
			}
			sendUnlessDefault("RoleArn", p.Lambda.RoleArn.GetValue())
			normalized = append(normalized, normalizedProcessor{Type: "Lambda", Parameters: params})

		case p.MetadataExtraction != nil:
			// JsonParsingEngine is mandatory for MetadataExtraction; JQ-1.6 is
			// the only engine AWS supports today.
			engine := p.MetadataExtraction.JsonParsingEngine
			if engine == "" {
				engine = "JQ-1.6"
			}
			normalized = append(normalized, normalizedProcessor{
				Type: "MetadataExtraction",
				Parameters: []processorParameter{
					{Name: "MetadataExtractionQuery", Value: p.MetadataExtraction.Query},
					{Name: "JsonParsingEngine", Value: engine},
				},
			})

		case p.Decompression != nil:
			normalized = append(normalized, normalizedProcessor{
				Type: "Decompression",
				Parameters: []processorParameter{
					{Name: "CompressionFormat", Value: p.Decompression.CompressionFormat},
				},
			})

		case p.CloudwatchLogProcessing != nil:
			value := "false"
			if p.CloudwatchLogProcessing.DataMessageExtraction {
				value = "true"
			}
			normalized = append(normalized, normalizedProcessor{
				Type: "CloudWatchLogProcessing",
				Parameters: []processorParameter{
					{Name: "DataMessageExtraction", Value: value},
				},
			})

		case p.AppendDelimiter != nil:
			// AWS always uses a newline and never reports a Delimiter back,
			// so sending one would show a change on every plan.
			normalized = append(normalized, normalizedProcessor{Type: "AppendDelimiterToRecord"})

		case p.RecordDeaggregation != nil:
			params := []processorParameter{
				{Name: "SubRecordType", Value: p.RecordDeaggregation.SubRecordType},
			}
			if p.RecordDeaggregation.Delimiter != "" {
				params = append(params, processorParameter{Name: "Delimiter", Value: p.RecordDeaggregation.Delimiter})
			}
			normalized = append(normalized, normalizedProcessor{Type: "RecordDeAggregation", Parameters: params})
		}
	}

	return normalized
}

// buildExtendedS3Processing adapts the normalized pipeline to the Extended S3
// destination's SDK types.
func buildExtendedS3Processing(processing *awskinesisfirehose.AwsKinesisFirehoseProcessing, roleArn string) *kinesis.FirehoseDeliveryStreamExtendedS3ConfigurationProcessingConfigurationArgs {
	normalized := normalizeProcessors(processing, lambdaDefaultsFor(roleArn))
	if normalized == nil {
		return nil
	}
	processors := kinesis.FirehoseDeliveryStreamExtendedS3ConfigurationProcessingConfigurationProcessorArray{}
	for _, p := range normalized {
		params := kinesis.FirehoseDeliveryStreamExtendedS3ConfigurationProcessingConfigurationProcessorParameterArray{}
		for _, param := range p.Parameters {
			params = append(params, &kinesis.FirehoseDeliveryStreamExtendedS3ConfigurationProcessingConfigurationProcessorParameterArgs{
				ParameterName:  pulumi.String(param.Name),
				ParameterValue: pulumi.String(param.Value),
			})
		}
		processors = append(processors, &kinesis.FirehoseDeliveryStreamExtendedS3ConfigurationProcessingConfigurationProcessorArgs{
			Type:       pulumi.String(p.Type),
			Parameters: params,
		})
	}
	return &kinesis.FirehoseDeliveryStreamExtendedS3ConfigurationProcessingConfigurationArgs{
		Enabled:    pulumi.Bool(true),
		Processors: processors,
	}
}

// buildCloudwatchLogging constructs CloudWatch logging options for the
// Extended S3 destination. Returns nil if not configured or not enabled.
func buildCloudwatchLogging(logging *awskinesisfirehose.AwsKinesisFirehoseCloudwatchLogging) *kinesis.FirehoseDeliveryStreamExtendedS3ConfigurationCloudwatchLoggingOptionsArgs {
	if logging == nil || !logging.Enabled {
		return nil
	}

	return &kinesis.FirehoseDeliveryStreamExtendedS3ConfigurationCloudwatchLoggingOptionsArgs{
		Enabled:       pulumi.Bool(true),
		LogGroupName:  pulumi.StringPtr(logging.LogGroupName),
		LogStreamName: pulumi.StringPtr(logging.LogStreamName),
	}
}
