package awsecsexpressgatewayservicev1alpha1

import (
	"errors"
	"strings"
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func TestAwsEcsExpressGatewayServiceSpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "AwsEcsExpressGatewayServiceSpec Validation Tests")
}

func literalRef(value string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{
		LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: value},
	}
}

func int32Ptr(v int32) *int32    { return &v }
func stringPtr(v string) *string { return &v }

// minimalValidService is the common case: an image and the two roles AWS
// requires, everything else left to AWS's defaults.
func minimalValidService() *AwsEcsExpressGatewayService {
	return &AwsEcsExpressGatewayService{
		ApiVersion: "aws.planton.dev/v1alpha1",
		Kind:       "AwsEcsExpressGatewayService",
		Metadata:   &shared.CatalogObjectMetadata{Name: "api"},
		Spec: &AwsEcsExpressGatewayServiceSpec{
			Region:             "us-west-2",
			InfrastructureRole: literalRef("arn:aws:iam::123456789012:role/ecs-express-infrastructure"),
			ExecutionRole:      literalRef("arn:aws:iam::123456789012:role/ecs-task-execution"),
			PrimaryContainer: &AwsEcsExpressGatewayServiceContainer{
				Image: "public.ecr.aws/nginx/nginx:1.27",
			},
		},
	}
}

func expectValid(input *AwsEcsExpressGatewayService) {
	gomega.Expect(protovalidate.Validate(input)).To(gomega.Succeed())
}

// expectInvalid asserts the input is refused, and that one violation names
// ruleOrField as its rule id or in its field path or message.
func expectInvalid(input *AwsEcsExpressGatewayService, ruleOrField string) {
	err := protovalidate.Validate(input)
	gomega.Expect(err).To(gomega.HaveOccurred())
	var validationErr *protovalidate.ValidationError
	gomega.Expect(errors.As(err, &validationErr)).To(gomega.BeTrue(), err.Error())
	var seen []string
	for _, violation := range validationErr.Violations {
		described := violation.Proto.GetRuleId() + " " + protovalidate.FieldPathString(violation.Proto.GetField()) + " " + violation.Proto.GetMessage()
		if strings.Contains(described, ruleOrField) {
			return
		}
		seen = append(seen, described)
	}
	ginkgo.Fail("no violation names " + ruleOrField + "; got: " + strings.Join(seen, " | "))
}

var _ = ginkgo.Describe("AwsEcsExpressGatewayServiceSpec", func() {

	ginkgo.Context("a valid service", func() {
		ginkgo.It("needs only an image and the two roles", func() {
			expectValid(minimalValidService())
		})

		ginkgo.It("accepts every way to give a variable its value", func() {
			input := minimalValidService()
			input.Spec.PrimaryContainer.Environment = []*AwsEcsExpressGatewayServiceEnvVar{
				{Name: "LOG_LEVEL", Value: "info"},
				{Name: "API_TOKEN", SecretValue: "$secret/api-token"},
				{Name: "DB_PASSWORD", ValueFromSecretsManager: &AwsEcsExpressGatewayServiceSecretsManagerSource{
					Secret:  literalRef("arn:aws:secretsmanager:us-west-2:123456789012:secret:db-AbCdEf"),
					JsonKey: "password",
				}},
				{Name: "FEATURE_FLAGS", ValueFromParameterStore: &AwsEcsExpressGatewayServiceParameterStoreSource{
					Parameter: literalRef("arn:aws:ssm:us-west-2:123456789012:parameter/api/flags"),
				}},
				{Name: "EMPTY"},
			}
			expectValid(input)
		})

		ginkgo.It("accepts a Fargate pair other than the default", func() {
			input := minimalValidService()
			input.Spec.Cpu = int32Ptr(256)
			input.Spec.Memory = int32Ptr(512)
			expectValid(input)
			input.Spec.Cpu = int32Ptr(8192)
			input.Spec.Memory = int32Ptr(20480)
			expectValid(input)
		})

		ginkgo.It("reads an unset cpu or memory as its default when pairing", func() {
			input := minimalValidService()
			input.Spec.Memory = int32Ptr(8192)
			expectValid(input)
		})

		ginkgo.It("accepts private networking, request-count scaling and its own logs", func() {
			input := minimalValidService()
			input.Spec.Network = &AwsEcsExpressGatewayServiceNetwork{
				Subnets:        []*foreignkeyv1.StringValueOrRef{literalRef("subnet-0123456789abcdef0"), literalRef("subnet-0fedcba9876543210")},
				SecurityGroups: []*foreignkeyv1.StringValueOrRef{literalRef("sg-0123456789abcdef0")},
			}
			input.Spec.ScalingTarget = &AwsEcsExpressGatewayServiceScalingTarget{
				AutoScalingMetric:      stringPtr("REQUEST_COUNT_PER_TARGET"),
				AutoScalingTargetValue: int32Ptr(1000),
				MinTaskCount:           int32Ptr(2),
				MaxTaskCount:           int32Ptr(10),
			}
			input.Spec.PrimaryContainer.AwsLogsConfiguration = &AwsEcsExpressGatewayServiceLogs{
				LogGroup: literalRef("/haul18/api"),
			}
			input.Spec.HealthCheckPath = stringPtr("/health?deep=false")
			expectValid(input)
		})
	})

	ginkgo.Context("an invalid service", func() {
		ginkgo.It("refuses a service without its infrastructure role", func() {
			input := minimalValidService()
			input.Spec.InfrastructureRole = nil
			expectInvalid(input, "infrastructure_role")
		})

		ginkgo.It("refuses a service without its execution role", func() {
			input := minimalValidService()
			input.Spec.ExecutionRole = nil
			expectInvalid(input, "execution_role")
		})

		ginkgo.It("refuses a service without an image", func() {
			input := minimalValidService()
			input.Spec.PrimaryContainer.Image = ""
			expectInvalid(input, "image")
		})

		ginkgo.It("refuses a cpu Fargate does not offer", func() {
			input := minimalValidService()
			input.Spec.Cpu = int32Ptr(3072)
			expectInvalid(input, "cpu")
		})

		ginkgo.It("refuses a cpu and memory that are not a Fargate pair", func() {
			input := minimalValidService()
			input.Spec.Cpu = int32Ptr(256)
			input.Spec.Memory = int32Ptr(4096)
			expectInvalid(input, "fargate_cpu_memory_pair")
		})

		ginkgo.It("refuses a cpu whose default memory no longer pairs with it", func() {
			input := minimalValidService()
			input.Spec.Cpu = int32Ptr(2048)
			expectInvalid(input, "fargate_cpu_memory_pair")
		})

		ginkgo.It("refuses a memory off Fargate's steps", func() {
			input := minimalValidService()
			input.Spec.Cpu = int32Ptr(8192)
			input.Spec.Memory = int32Ptr(17408)
			expectInvalid(input, "fargate_cpu_memory_pair")
		})

		ginkgo.It("refuses a health check path that does not start with a slash", func() {
			input := minimalValidService()
			input.Spec.HealthCheckPath = stringPtr("health")
			expectInvalid(input, "health_check_path")
		})

		ginkgo.It("refuses a container port out of range", func() {
			input := minimalValidService()
			input.Spec.PrimaryContainer.ContainerPort = int32Ptr(70000)
			expectInvalid(input, "container_port")
		})

		ginkgo.It("refuses a variable with two sources", func() {
			input := minimalValidService()
			input.Spec.PrimaryContainer.Environment = []*AwsEcsExpressGatewayServiceEnvVar{
				{Name: "DB_PASSWORD", Value: "hunter2", SecretValue: "$secret/db"},
			}
			expectInvalid(input, "env_var_one_source")
		})

		ginkgo.It("refuses a variable name used twice", func() {
			input := minimalValidService()
			input.Spec.PrimaryContainer.Environment = []*AwsEcsExpressGatewayServiceEnvVar{
				{Name: "LOG_LEVEL", Value: "info"},
				{Name: "LOG_LEVEL", Value: "debug"},
			}
			expectInvalid(input, "environment_names_unique")
		})

		ginkgo.It("refuses a variable name starting with a digit", func() {
			input := minimalValidService()
			input.Spec.PrimaryContainer.Environment = []*AwsEcsExpressGatewayServiceEnvVar{{Name: "1PASSWORD", Value: "x"}}
			expectInvalid(input, "name")
		})

		ginkgo.It("refuses a Secrets Manager source naming both a stage and a version", func() {
			input := minimalValidService()
			input.Spec.PrimaryContainer.Environment = []*AwsEcsExpressGatewayServiceEnvVar{
				{Name: "DB_PASSWORD", ValueFromSecretsManager: &AwsEcsExpressGatewayServiceSecretsManagerSource{
					Secret:       literalRef("arn:aws:secretsmanager:us-west-2:123456789012:secret:db-AbCdEf"),
					VersionStage: "AWSPREVIOUS",
					VersionId:    "a1b2c3d4-5678-90ab-cdef-EXAMPLE11111",
				}},
			}
			expectInvalid(input, "secrets_manager_one_version_selector")
		})

		ginkgo.It("refuses a Secrets Manager source without its secret", func() {
			input := minimalValidService()
			input.Spec.PrimaryContainer.Environment = []*AwsEcsExpressGatewayServiceEnvVar{
				{Name: "DB_PASSWORD", ValueFromSecretsManager: &AwsEcsExpressGatewayServiceSecretsManagerSource{}},
			}
			expectInvalid(input, "secret")
		})

		ginkgo.It("refuses a scaling floor above its ceiling", func() {
			input := minimalValidService()
			input.Spec.ScalingTarget = &AwsEcsExpressGatewayServiceScalingTarget{MinTaskCount: int32Ptr(5), MaxTaskCount: int32Ptr(3)}
			expectInvalid(input, "scaling_min_at_most_max")
		})

		ginkgo.It("refuses a CPU target above 100 percent", func() {
			input := minimalValidService()
			input.Spec.ScalingTarget = &AwsEcsExpressGatewayServiceScalingTarget{AutoScalingTargetValue: int32Ptr(150)}
			expectInvalid(input, "scaling_percent_target")
		})

		ginkgo.It("refuses a scaling metric AWS does not track", func() {
			input := minimalValidService()
			input.Spec.ScalingTarget = &AwsEcsExpressGatewayServiceScalingTarget{AutoScalingMetric: stringPtr("AVERAGE_NETWORK")}
			expectInvalid(input, "auto_scaling_metric")
		})

		ginkgo.It("refuses a log configuration without its group", func() {
			input := minimalValidService()
			input.Spec.PrimaryContainer.AwsLogsConfiguration = &AwsEcsExpressGatewayServiceLogs{}
			expectInvalid(input, "log_group")
		})
	})
})
