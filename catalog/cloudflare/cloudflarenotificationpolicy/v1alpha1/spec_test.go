package cloudflarenotificationpolicyv1alpha1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func TestCloudflareNotificationPolicySpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "CloudflareNotificationPolicySpec Custom Validation Tests")
}

const testAccountID = "0da42c8d2132a9ddaf714f9e7c920711"

func webhookRef(id string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{
		LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: id},
	}
}

func validPolicy(spec *CloudflareNotificationPolicySpec) *CloudflareNotificationPolicy {
	return &CloudflareNotificationPolicy{
		ApiVersion: "cloudflare.planton.dev/v1alpha1",
		Kind:       "CloudflareNotificationPolicy",
		Metadata: &shared.CatalogObjectMetadata{
			Name: "test-notification-policy",
		},
		Spec: spec,
	}
}

func baseSpec() *CloudflareNotificationPolicySpec {
	return &CloudflareNotificationPolicySpec{
		AccountId: testAccountID,
		Name:      "tunnel-health",
		AlertType: "tunnel_health_event",
		Mechanisms: &CloudflareNotificationPolicyMechanisms{
			Emails: []string{"oncall@example.com"},
		},
	}
}

var _ = ginkgo.Describe("CloudflareNotificationPolicySpec Custom Validation Tests", func() {

	ginkgo.Describe("When valid input is passed", func() {

		ginkgo.It("should accept an email-delivered policy", func() {
			gomega.Expect(protovalidate.Validate(validPolicy(baseSpec()))).To(gomega.BeNil())
		})

		ginkgo.It("should accept webhook and pagerduty destinations", func() {
			spec := baseSpec()
			spec.Mechanisms = &CloudflareNotificationPolicyMechanisms{
				PagerdutyIds: []string{"9430334d-cf60-4147-8b76-8d6cbea1b099"},
				WebhookIds:   []*foreignkeyv1.StringValueOrRef{webhookRef("0da2b59e-f118-42de-95bd-14fdd8ff4d7a")},
			}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).To(gomega.BeNil())
		})

		ginkgo.It("should accept an incident alert with impact filters", func() {
			spec := baseSpec()
			spec.AlertType = "incident_alert"
			spec.Filters = &CloudflareNotificationPolicyFilters{
				IncidentImpact: []string{"INCIDENT_IMPACT_MAJOR", "INCIDENT_IMPACT_CRITICAL"},
			}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).To(gomega.BeNil())
		})

		ginkgo.It("should accept a traffic anomalies policy with the exclusion filter", func() {
			spec := baseSpec()
			spec.AlertType = "traffic_anomalies_alert"
			spec.Filters = &CloudflareNotificationPolicyFilters{
				TrafficExclusions: []string{"security_events"},
				Zones:             []string{"023e105f4ecef8ad9ca31a8372d0c353"},
			}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).To(gomega.BeNil())
		})

		// billing_budget_alert, magic_endpoint_healthcheck_alert and the two
		// stakeout_saved_query_* types require filters; their own cases below
		// cover them.
		ginkgo.It("should accept every newer alert type that needs no filter", func() {
			for _, alertType := range []string{
				"attack_lifecycle", "bgp_advertisement_change", "casb_weekly_digest",
				"closed_port_scan_alert", "cmd_managed_defense_notification", "containers_security_alert",
				"dex_device_connectivity_alert", "dex_synthetic_test_availability_alert", "dex_synthetic_test_latency_alert",
				"executive_communications", "leaked_service_token_alert", "log_explorer_ingest_rate_limit",
				"log_explorer_scheduled_query_results_alert", "open_port_scan_alert", "stakeout_credential_leak_alert",
				"workers_for_platforms_security_alert", "workers_observability_alert", "workers_observability_real_time_issue",
			} {
				spec := baseSpec()
				spec.AlertType = alertType
				gomega.Expect(protovalidate.Validate(validPolicy(spec))).To(gomega.BeNil(), alertType)
			}
		})

		ginkgo.It("should accept a custom analytics policy with its trigger filters", func() {
			spec := baseSpec()
			spec.AlertType = "custom_analytics"
			spec.Filters = &CloudflareNotificationPolicyFilters{
				Source:                                  []string{"sql_api"},
				AlertTriggerPreferences:                 []string{"threshold"},
				AlertTriggerPreferencesOperator:         []string{">="},
				AlertTriggerPreferencesValue:            []string{"100"},
				AlertTriggerPreferencesMinimumThreshold: []string{"10"},
				AlertTriggerPreferencesShortWindow:      []string{"5m"},
				AlertTriggerPreferencesLongWindow:       []string{"4h"},
				ExecutionInterval:                       []string{"10m"},
			}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).To(gomega.BeNil())
		})

		ginkgo.It("should accept a budget alert with its threshold", func() {
			spec := baseSpec()
			spec.AlertType = "billing_budget_alert"
			spec.Filters = &CloudflareNotificationPolicyFilters{TotalSpendDollars: []string{"500.50"}}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).To(gomega.BeNil())
		})

		ginkgo.It("should accept saved-query alerts with their query", func() {
			for _, alertType := range []string{"stakeout_saved_query_daily_digest_alert", "stakeout_saved_query_immediate_alert"} {
				spec := baseSpec()
				spec.AlertType = alertType
				spec.Filters = &CloudflareNotificationPolicyFilters{QueryId: []string{"saved-query-1"}}
				gomega.Expect(protovalidate.Validate(validPolicy(spec))).To(gomega.BeNil())
			}
		})

		ginkgo.It("should accept a Magic endpoint health check alert", func() {
			spec := baseSpec()
			spec.AlertType = "magic_endpoint_healthcheck_alert"
			spec.Filters = &CloudflareNotificationPolicyFilters{
				CheckId:                      []string{"4ae1b7a6-1c8d-4a64-9a39-4c1b5f0c2a11"},
				AlertTriggerPreferences:      []string{"slo"},
				AlertTriggerPreferencesValue: []string{"99.9"},
				Selectors:                    []string{"failures"},
			}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).To(gomega.BeNil())
		})

		ginkgo.It("should accept an expiring service token alert scoped to tokens", func() {
			spec := baseSpec()
			spec.AlertType = "expiring_service_token_alert"
			spec.Filters = &CloudflareNotificationPolicyFilters{
				TokenId: []*foreignkeyv1.StringValueOrRef{webhookRef("c1b6b0f6-6f3e-4f4b-9e4b-7d8f3e2a1b00")},
			}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).To(gomega.BeNil())
		})
	})

	ginkgo.Describe("When invalid input is passed", func() {

		ginkgo.It("should reject an unknown alert type", func() {
			spec := baseSpec()
			spec.AlertType = "tunnel_health"
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject a policy without any destination", func() {
			spec := baseSpec()
			spec.Mechanisms = &CloudflareNotificationPolicyMechanisms{}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject a missing mechanisms message", func() {
			spec := baseSpec()
			spec.Mechanisms = nil
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject an invalid incident impact value", func() {
			spec := baseSpec()
			spec.AlertType = "incident_alert"
			spec.Filters = &CloudflareNotificationPolicyFilters{
				IncidentImpact: []string{"MAJOR"},
			}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject an invalid traffic exclusion value", func() {
			spec := baseSpec()
			spec.Filters = &CloudflareNotificationPolicyFilters{
				TrafficExclusions: []string{"all_events"},
			}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject an unknown trigger operator", func() {
			spec := baseSpec()
			spec.Filters = &CloudflareNotificationPolicyFilters{AlertTriggerPreferencesOperator: []string{"=>"}}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject more than one trigger operator", func() {
			spec := baseSpec()
			spec.Filters = &CloudflareNotificationPolicyFilters{AlertTriggerPreferencesOperator: []string{"<", ">"}}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject an unknown custom analytics source", func() {
			spec := baseSpec()
			spec.Filters = &CloudflareNotificationPolicyFilters{Source: []string{"graphql"}}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject custom analytics missing a required filter", func() {
			complete := func() *CloudflareNotificationPolicyFilters {
				return &CloudflareNotificationPolicyFilters{
					Source:                             []string{"workers_analytics_engine"},
					AlertTriggerPreferencesOperator:    []string{"<"},
					AlertTriggerPreferencesShortWindow: []string{"5m"},
				}
			}
			spec := baseSpec()
			spec.AlertType = "custom_analytics"
			spec.Filters = complete()
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).To(gomega.BeNil())
			for _, strip := range []func(*CloudflareNotificationPolicyFilters){
				func(f *CloudflareNotificationPolicyFilters) { f.Source = nil },
				func(f *CloudflareNotificationPolicyFilters) { f.AlertTriggerPreferencesOperator = nil },
				func(f *CloudflareNotificationPolicyFilters) { f.AlertTriggerPreferencesShortWindow = nil },
			} {
				filters := complete()
				strip(filters)
				spec.Filters = filters
				gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
			}
			spec.Filters = nil
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject an execution interval outside custom analytics on sql_api", func() {
			spec := baseSpec()
			spec.AlertType = "custom_analytics"
			spec.Filters = &CloudflareNotificationPolicyFilters{
				Source:                             []string{"workers_analytics_engine"},
				AlertTriggerPreferencesOperator:    []string{"<"},
				AlertTriggerPreferencesShortWindow: []string{"5m"},
				ExecutionInterval:                  []string{"5m"},
			}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject a budget alert without its threshold", func() {
			spec := baseSpec()
			spec.AlertType = "billing_budget_alert"
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject a saved-query alert without its query", func() {
			spec := baseSpec()
			spec.AlertType = "stakeout_saved_query_immediate_alert"
			spec.Filters = &CloudflareNotificationPolicyFilters{}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject a Magic endpoint health check alert without a check", func() {
			spec := baseSpec()
			spec.AlertType = "magic_endpoint_healthcheck_alert"
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject more than one value in a single-value filter", func() {
			for _, filters := range []*CloudflareNotificationPolicyFilters{
				{AlertTriggerPreferencesLongWindow: []string{"4h", "8h"}},
				{AlertTriggerPreferencesShortWindow: []string{"5m", "10m"}},
				{AlertTriggerPreferencesMinimumThreshold: []string{"1", "2"}},
				{ExecutionInterval: []string{"5m", "10m"}},
				{QueryId: []string{"a", "b"}},
				{Source: []string{"sql_api", "sql_api"}},
				{TotalSpendDollars: []string{"1", "2"}},
			} {
				spec := baseSpec()
				spec.Filters = filters
				gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
			}
		})

		ginkgo.It("should reject a non-numeric minimum threshold", func() {
			spec := baseSpec()
			spec.Filters = &CloudflareNotificationPolicyFilters{AlertTriggerPreferencesMinimumThreshold: []string{"ten"}}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject a zero or non-numeric budget", func() {
			for _, budget := range []string{"0", "0.00", "-5", "$500"} {
				spec := baseSpec()
				spec.AlertType = "billing_budget_alert"
				spec.Filters = &CloudflareNotificationPolicyFilters{TotalSpendDollars: []string{budget}}
				gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil(), budget)
			}
		})

		ginkgo.It("should reject a check id that is not a UUID", func() {
			spec := baseSpec()
			spec.AlertType = "magic_endpoint_healthcheck_alert"
			spec.Filters = &CloudflareNotificationPolicyFilters{CheckId: []string{"check-1"}}
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject a malformed account id", func() {
			spec := baseSpec()
			spec.AccountId = "not-hex"
			gomega.Expect(protovalidate.Validate(validPolicy(spec))).NotTo(gomega.BeNil())
		})
	})
})
