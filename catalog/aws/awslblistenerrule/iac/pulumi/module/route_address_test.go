package module

import (
	"testing"

	awslblistenerrulev1alpha1 "github.com/plantonhq/planton/catalog/aws/awslblistenerrule/v1alpha1"
)

const testDnsName = "api-1234567890.us-west-2.elb.amazonaws.com"

func hosts(values ...string) *awslblistenerrulev1alpha1.AwsLbListenerRuleCondition {
	return &awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{
		HostHeader: &awslblistenerrulev1alpha1.AwsLbListenerRuleHostHeaderCondition{Values: values},
	}
}

func paths(values ...string) *awslblistenerrulev1alpha1.AwsLbListenerRuleCondition {
	return &awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{
		PathPattern: &awslblistenerrulev1alpha1.AwsLbListenerRulePathPatternCondition{Values: values},
	}
}

// The table the Terraform module's route_url local is held to as well: a
// change here is a change there.
func TestRouteAddress(t *testing.T) {
	regexHost := &awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{
		HostHeader: &awslblistenerrulev1alpha1.AwsLbListenerRuleHostHeaderCondition{RegexValues: []string{"^api\\..*$"}},
	}
	regexPath := &awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{
		PathPattern: &awslblistenerrulev1alpha1.AwsLbListenerRulePathPatternCondition{RegexValues: []string{"^/v[0-9]+/.*$"}},
	}
	method := &awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{
		HttpRequestMethod: &awslblistenerrulev1alpha1.AwsLbListenerRuleHttpRequestMethodCondition{Values: []string{"GET"}},
	}

	cases := []struct {
		name       string
		conditions []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition
		protocol   string
		port       int
		want       string
	}{
		{"path prefix on HTTP rides the load balancer's name", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("/loads/*")}, "HTTP", 80, "http://" + testDnsName + "/loads/"},
		{"exact path", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("/health")}, "HTTP", 80, "http://" + testDnsName + "/health"},
		{"catch-all path writes no path", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("*")}, "HTTP", 80, "http://" + testDnsName},
		{"root path writes no path", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("/")}, "HTTP", 80, "http://" + testDnsName},
		{"literal host on HTTPS", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{hosts("loads.example.com")}, "HTTPS", 443, "https://loads.example.com"},
		{"host and path on a non-default port", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{hosts("loads.example.com"), paths("/v2/*")}, "HTTPS", 8443, "https://loads.example.com:8443/v2/"},
		{"the first literal host wins over a wildcard", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{hosts("*.example.com", "api.example.com")}, "HTTPS", 443, "https://api.example.com"},
		{"non-default HTTP port", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("/api/*")}, "HTTP", 8080, "http://" + testDnsName + ":8080/api/"},
		{"no conditions at all on HTTP", nil, "HTTP", 80, "http://" + testDnsName},
		{"lowercase protocol", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("/api/*")}, "http", 80, "http://" + testDnsName + "/api/"},

		{"path only on HTTPS: no certificate covers the AWS name", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("/loads/*")}, "HTTPS", 443, ""},
		{"only wildcard hosts", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{hosts("*.example.com")}, "HTTPS", 443, ""},
		{"only regex hosts", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{regexHost}, "HTTP", 80, ""},
		{"only regex paths", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{regexPath}, "HTTP", 80, ""},
		{"a single-character wildcard needs a character", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("/v?/orders")}, "HTTP", 80, ""},
		{"a suffix pattern needs a suffix", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("/static/*.css")}, "HTTP", 80, ""},
		{"a path that never starts with a slash", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("api/*")}, "HTTP", 80, ""},
		{"a method condition a plain GET is not counted on", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("/api/*"), method}, "HTTP", 80, ""},
		{"a protocol that is not HTTP", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("/api/*")}, "TCP", 80, ""},
		{"no load balancer name read (a destroy run)", []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition{paths("/api/*")}, "", 0, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := routeAddress(tc.conditions, tc.protocol, tc.port, testDnsName); got != tc.want {
				t.Errorf("routeAddress() = %q, want %q", got, tc.want)
			}
		})
	}
}
