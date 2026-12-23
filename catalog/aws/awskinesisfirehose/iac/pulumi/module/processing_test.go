package module

import (
	"testing"

	awskinesisfirehose "github.com/plantonhq/planton/catalog/aws/awskinesisfirehose/v1alpha1"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func literal(value string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: value}}
}

// The provider keeps no Lambda setting that equals Firehose's default, so
// sending one shows a change on every deploy.
func TestLambdaSettingsEqualToTheDefaultAreNotSent(t *testing.T) {
	const deliveryRole, otherRole = "arn:aws:iam::123456789012:role/delivery", "arn:aws:iam::123456789012:role/other"

	lambda := func(bufferSize float64, interval, retries int32, role string) *awskinesisfirehose.AwsKinesisFirehoseProcessing {
		return &awskinesisfirehose.AwsKinesisFirehoseProcessing{
			Enabled: true,
			Processors: []*awskinesisfirehose.AwsKinesisFirehoseProcessor{{
				Lambda: &awskinesisfirehose.AwsKinesisFirehoseLambdaProcessor{
					LambdaArn:               literal("arn:aws:lambda:us-west-2:123456789012:function:f"),
					BufferSizeInMbs:         bufferSize,
					BufferIntervalInSeconds: interval,
					NumberOfRetries:         retries,
					RoleArn:                 literal(role),
				},
			}},
		}
	}

	cases := map[string]struct {
		processing *awskinesisfirehose.AwsKinesisFirehoseProcessing
		defaults   map[string]string
		want       []string
	}{
		"every default written out": {lambda(1, 60, 3, deliveryRole), lambdaDefaultsFor(deliveryRole), []string{"LambdaArn"}},
		"every setting changed": {lambda(0.5, 90, 5, otherRole), lambdaDefaultsFor(deliveryRole),
			[]string{"LambdaArn", "BufferSizeInMBs", "BufferIntervalInSeconds", "NumberOfRetries", "RoleArn"}},
		"Splunk's own buffer size":     {lambda(0.25, 0, 0, ""), lambdaDefaultsForSplunk(), []string{"LambdaArn"}},
		"1 MiB is a choice for Splunk": {lambda(1, 0, 0, ""), lambdaDefaultsForSplunk(), []string{"LambdaArn", "BufferSizeInMBs"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var got []string
			for _, parameter := range normalizeProcessors(c.processing, c.defaults)[0].Parameters {
				got = append(got, parameter.Name)
			}
			if len(got) != len(c.want) {
				t.Fatalf("sent %v, want %v", got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Fatalf("sent %v, want %v", got, c.want)
				}
			}
		})
	}
}

// AWS never reports a Delimiter back for this processor, so sending one shows
// a change on every deploy.
func TestAppendDelimiterSendsNoParameters(t *testing.T) {
	got := normalizeProcessors(&awskinesisfirehose.AwsKinesisFirehoseProcessing{
		Enabled: true,
		Processors: []*awskinesisfirehose.AwsKinesisFirehoseProcessor{{
			AppendDelimiter: &awskinesisfirehose.AwsKinesisFirehoseAppendDelimiterProcessor{},
		}},
	}, nil)
	if len(got) != 1 || got[0].Type != "AppendDelimiterToRecord" || len(got[0].Parameters) != 0 {
		t.Fatalf("sent %+v, want AppendDelimiterToRecord with no parameters", got)
	}
}
