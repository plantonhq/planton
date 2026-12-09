package cloudflarezerotrustaccessapplicationv1alpha1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

const validAccountID = "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d"

func ref(v string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: v}}
}

func validApp() *CloudflareZeroTrustAccessApplication {
	return &CloudflareZeroTrustAccessApplication{
		ApiVersion: "cloudflare.planton.dev/v1alpha1",
		Kind:       "CloudflareZeroTrustAccessApplication",
		Metadata:   &shared.CatalogObjectMetadata{Name: "test-app"},
		Spec: &CloudflareZeroTrustAccessApplicationSpec{
			AccountId: validAccountID,
			Name:      "internal-app",
			Type:      CloudflareZeroTrustAccessApplicationType_self_hosted,
			Domain:    "app.example.com",
			Policies: []*CloudflareZeroTrustAccessApplicationPolicyRef{
				{Policy: ref("policy-abc"), Precedence: 1},
			},
		},
	}
}

func workerDest(destType, workerID string) *CloudflareZeroTrustAccessApplicationDestination {
	d := &CloudflareZeroTrustAccessApplicationDestination{Type: destType}
	if workerID != "" {
		d.WorkerId = ref(workerID)
	}
	return d
}

func publicOverride(pattern string) *CloudflareZeroTrustAccessApplicationDestinationOverride {
	return &CloudflareZeroTrustAccessApplicationDestinationOverride{PathPattern: pattern, Behavior: "public"}
}

func mfa(auths ...CloudflareZeroTrustAccessApplicationMfaConfig_Authenticator) *CloudflareZeroTrustAccessApplicationMfaConfig {
	return &CloudflareZeroTrustAccessApplicationMfaConfig{AllowedAuthenticators: auths}
}

func TestCloudflareZeroTrustAccessApplicationSpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "CloudflareZeroTrustAccessApplicationSpec Custom Validation Tests")
}

var _ = ginkgo.Describe("CloudflareZeroTrustAccessApplicationSpec Custom Validation Tests", func() {
	ginkgo.Describe("When valid input is passed", func() {
		ginkgo.It("accepts a self-hosted app", func() {
			gomega.Expect(protovalidate.Validate(validApp())).To(gomega.BeNil())
		})

		ginkgo.It("accepts a zone-scoped app", func() {
			in := validApp()
			in.Spec.AccountId = ""
			in.Spec.ZoneId = ref("0123456789abcdef0123456789abcdef")
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts an app_launcher app without a domain", func() {
			in := validApp()
			in.Spec.Type = CloudflareZeroTrustAccessApplicationType_app_launcher
			in.Spec.Domain = ""
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts a SaaS (OIDC) app", func() {
			in := validApp()
			in.Spec.Type = CloudflareZeroTrustAccessApplicationType_saas
			in.Spec.Domain = ""
			in.Spec.SaasApp = &CloudflareZeroTrustAccessSaasApp{
				AuthType:     CloudflareZeroTrustAccessSaasApp_oidc,
				RedirectUris: []string{"https://saas.example.com/callback"},
				GrantTypes:   []CloudflareZeroTrustAccessSaasApp_GrantType{CloudflareZeroTrustAccessSaasApp_authorization_code},
				Scopes:       []CloudflareZeroTrustAccessSaasScope{CloudflareZeroTrustAccessSaasScope_openid, CloudflareZeroTrustAccessSaasScope_email},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts cors headers and a scim config", func() {
			in := validApp()
			in.Spec.CorsHeaders = &CloudflareZeroTrustAccessApplicationCorsHeaders{
				AllowedMethods: []CloudflareZeroTrustAccessApplicationCorsHeaders_Method{
					CloudflareZeroTrustAccessApplicationCorsHeaders_GET,
				},
				AllowedOrigins: []string{"https://example.com"},
				MaxAge:         600,
			}
			in.Spec.ScimConfig = &CloudflareZeroTrustAccessScimConfig{
				IdpUid:    ref("idp-123"),
				RemoteUri: "https://scim.example.com/v2",
				Authentication: &CloudflareZeroTrustAccessScimAuthentication{
					Scheme: CloudflareZeroTrustAccessScimAuthentication_oauthbearertoken,
					Token:  "super-secret-token",
				},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts an infrastructure app with target criteria", func() {
			in := validApp()
			in.Spec.Type = CloudflareZeroTrustAccessApplicationType_infrastructure
			in.Spec.Domain = ""
			in.Spec.TargetCriteria = []*CloudflareZeroTrustAccessApplicationTargetCriteria{
				{
					Port:             22,
					Protocol:         CloudflareZeroTrustAccessApplicationTargetCriteria_SSH,
					TargetAttributes: []*CloudflareZeroTrustAccessApplicationTargetAttribute{{Name: "hostname", Values: []string{"db-1"}}},
				},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})
		ginkgo.It("accepts an infrastructure app whose target criteria use the rule format", func() {
			in := validApp()
			in.Spec.Type = CloudflareZeroTrustAccessApplicationType_infrastructure
			in.Spec.Domain = ""
			in.Spec.TargetCriteria = []*CloudflareZeroTrustAccessApplicationTargetCriteria{
				{
					Port:     22,
					Protocol: CloudflareZeroTrustAccessApplicationTargetCriteria_SSH,
					Include: &CloudflareZeroTrustAccessApplicationTargetRule{
						Tags: []*CloudflareZeroTrustAccessApplicationTargetTag{{Key: "env", Values: []string{"prod", "staging"}}},
					},
					Require: &CloudflareZeroTrustAccessApplicationTargetRule{
						Tags: []*CloudflareZeroTrustAccessApplicationTargetTag{{Key: "team", Values: []string{"data"}}},
					},
					Exclude: &CloudflareZeroTrustAccessApplicationTargetRule{
						TargetAttributes: &CloudflareZeroTrustAccessApplicationTargetHostnames{Hostname: []string{"db-legacy"}},
					},
				},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts a self-hosted app protecting Workers through destinations, with no domain", func() {
			in := validApp()
			in.Spec.Domain = ""
			worker := workerDest("worker", "023e105f4ecef8ad9ca31a8372d0c353")
			worker.Overrides = []*CloudflareZeroTrustAccessApplicationDestinationOverride{publicOverride("/health/*"), publicOverride("/api/*/status")}
			preview := workerDest("preview_worker", "023e105f4ecef8ad9ca31a8372d0c353")
			preview.Overrides = []*CloudflareZeroTrustAccessApplicationDestinationOverride{publicOverride("/ready")}
			in.Spec.Destinations = []*CloudflareZeroTrustAccessApplicationDestination{
				worker,
				preview,
				workerDest("all_workers", ""),
				workerDest("all_preview_workers", ""),
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts overrides on a public destination, typed or defaulted", func() {
			in := validApp()
			in.Spec.Destinations = []*CloudflareZeroTrustAccessApplicationDestination{
				{Uri: "app.example.com/hooks", Overrides: []*CloudflareZeroTrustAccessApplicationDestinationOverride{publicOverride("/hooks/stripe")}},
				{Type: "public", Uri: "app.example.com", Overrides: []*CloudflareZeroTrustAccessApplicationDestinationOverride{publicOverride("/")}},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts browser authenticators on a self-hosted app and SSH keys on an infrastructure app", func() {
			in := validApp()
			in.Spec.MfaConfig = mfa(CloudflareZeroTrustAccessApplicationMfaConfig_totp, CloudflareZeroTrustAccessApplicationMfaConfig_security_key)
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())

			in.Spec.Type = CloudflareZeroTrustAccessApplicationType_infrastructure
			in.Spec.Domain = ""
			in.Spec.MfaConfig = mfa(CloudflareZeroTrustAccessApplicationMfaConfig_piv_key, CloudflareZeroTrustAccessApplicationMfaConfig_ssh_fido2_key)
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts mfa_config on an app left at the default type", func() {
			in := validApp()
			in.Spec.Type = CloudflareZeroTrustAccessApplicationType_application_type_unspecified
			in.Spec.MfaConfig = mfa(CloudflareZeroTrustAccessApplicationMfaConfig_biometrics)
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})
	})

	ginkgo.Describe("When invalid input is passed", func() {
		ginkgo.It("rejects setting both account_id and zone_id", func() {
			in := validApp()
			in.Spec.ZoneId = ref("0123456789abcdef0123456789abcdef")
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects setting neither account_id nor zone_id", func() {
			in := validApp()
			in.Spec.AccountId = ""
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a self_hosted app with neither a domain nor a destination", func() {
			in := validApp()
			in.Spec.Domain = ""
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a non-hex account_id", func() {
			in := validApp()
			in.Spec.AccountId = "nope"
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an invalid same_site_cookie_attribute", func() {
			in := validApp()
			in.Spec.SameSiteCookieAttribute = "weird"
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a cors max_age above the allowed range", func() {
			in := validApp()
			in.Spec.CorsHeaders = &CloudflareZeroTrustAccessApplicationCorsHeaders{MaxAge: 99999}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a target criteria with an invalid protocol", func() {
			in := validApp()
			in.Spec.Type = CloudflareZeroTrustAccessApplicationType_infrastructure
			in.Spec.Domain = ""
			in.Spec.TargetCriteria = []*CloudflareZeroTrustAccessApplicationTargetCriteria{
				{
					Port:             22,
					Protocol:         CloudflareZeroTrustAccessApplicationTargetCriteria_protocol_unspecified,
					TargetAttributes: []*CloudflareZeroTrustAccessApplicationTargetAttribute{{Name: "hostname", Values: []string{"db-1"}}},
				},
			}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.Describe("target criteria formats", func() {
			infra := func(tc *CloudflareZeroTrustAccessApplicationTargetCriteria) *CloudflareZeroTrustAccessApplication {
				in := validApp()
				in.Spec.Type = CloudflareZeroTrustAccessApplicationType_infrastructure
				in.Spec.Domain = ""
				tc.Port = 22
				tc.Protocol = CloudflareZeroTrustAccessApplicationTargetCriteria_SSH
				in.Spec.TargetCriteria = []*CloudflareZeroTrustAccessApplicationTargetCriteria{tc}
				return in
			}
			hostnames := func(h ...string) *CloudflareZeroTrustAccessApplicationTargetRule {
				return &CloudflareZeroTrustAccessApplicationTargetRule{TargetAttributes: &CloudflareZeroTrustAccessApplicationTargetHostnames{Hostname: h}}
			}
			legacy := []*CloudflareZeroTrustAccessApplicationTargetAttribute{{Name: "hostname", Values: []string{"db-1"}}}

			ginkgo.It("rejects a criterion that sets both include and the legacy target_attributes", func() {
				gomega.Expect(protovalidate.Validate(infra(&CloudflareZeroTrustAccessApplicationTargetCriteria{
					TargetAttributes: legacy,
					Include:          hostnames("db-1"),
				}))).ToNot(gomega.BeNil())
			})

			ginkgo.It("rejects a criterion that sets neither format", func() {
				gomega.Expect(protovalidate.Validate(infra(&CloudflareZeroTrustAccessApplicationTargetCriteria{}))).ToNot(gomega.BeNil())
			})

			ginkgo.It("rejects require or exclude without include", func() {
				gomega.Expect(protovalidate.Validate(infra(&CloudflareZeroTrustAccessApplicationTargetCriteria{
					TargetAttributes: legacy,
					Exclude:          hostnames("db-2"),
				}))).ToNot(gomega.BeNil())
				gomega.Expect(protovalidate.Validate(infra(&CloudflareZeroTrustAccessApplicationTargetCriteria{
					Require: hostnames("db-2"),
				}))).ToNot(gomega.BeNil())
			})

			ginkgo.It("rejects a rule with no selector", func() {
				gomega.Expect(protovalidate.Validate(infra(&CloudflareZeroTrustAccessApplicationTargetCriteria{
					Include: &CloudflareZeroTrustAccessApplicationTargetRule{},
				}))).ToNot(gomega.BeNil())
			})

			ginkgo.It("rejects a tag key listed twice in one rule", func() {
				gomega.Expect(protovalidate.Validate(infra(&CloudflareZeroTrustAccessApplicationTargetCriteria{
					Include: &CloudflareZeroTrustAccessApplicationTargetRule{Tags: []*CloudflareZeroTrustAccessApplicationTargetTag{
						{Key: "env", Values: []string{"prod"}},
						{Key: "env", Values: []string{"staging"}},
					}},
				}))).ToNot(gomega.BeNil())
			})

			ginkgo.It("rejects a tag with no values or an empty value", func() {
				gomega.Expect(protovalidate.Validate(infra(&CloudflareZeroTrustAccessApplicationTargetCriteria{
					Include: &CloudflareZeroTrustAccessApplicationTargetRule{Tags: []*CloudflareZeroTrustAccessApplicationTargetTag{{Key: "env"}}},
				}))).ToNot(gomega.BeNil())
				gomega.Expect(protovalidate.Validate(infra(&CloudflareZeroTrustAccessApplicationTargetCriteria{
					Include: &CloudflareZeroTrustAccessApplicationTargetRule{Tags: []*CloudflareZeroTrustAccessApplicationTargetTag{{Key: "env", Values: []string{""}}}},
				}))).ToNot(gomega.BeNil())
			})

			ginkgo.It("rejects a hostname selector with no hostnames or an empty hostname", func() {
				gomega.Expect(protovalidate.Validate(infra(&CloudflareZeroTrustAccessApplicationTargetCriteria{
					Include: hostnames(),
				}))).ToNot(gomega.BeNil())
				gomega.Expect(protovalidate.Validate(infra(&CloudflareZeroTrustAccessApplicationTargetCriteria{
					Include: hostnames(""),
				}))).ToNot(gomega.BeNil())
			})
		})

		ginkgo.It("rejects a policy ref without a policy id", func() {
			in := validApp()
			in.Spec.Policies = []*CloudflareZeroTrustAccessApplicationPolicyRef{{}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})
		ginkgo.It("rejects a worker or preview_worker destination without a worker_id", func() {
			for _, t := range []string{"worker", "preview_worker"} {
				in := validApp()
				in.Spec.Destinations = []*CloudflareZeroTrustAccessApplicationDestination{workerDest(t, "")}
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil(), t)
			}
		})

		ginkgo.It("rejects a worker_id on a destination that does not name one Worker", func() {
			for _, t := range []string{"", "public", "private", "all_workers", "all_preview_workers"} {
				in := validApp()
				in.Spec.Destinations = []*CloudflareZeroTrustAccessApplicationDestination{workerDest(t, "023e105f4ecef8ad9ca31a8372d0c353")}
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil(), t)
			}
		})

		ginkgo.It("rejects an unknown destination type", func() {
			in := validApp()
			in.Spec.Destinations = []*CloudflareZeroTrustAccessApplicationDestination{{Type: "workers"}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects overrides on a private or MCP destination", func() {
			for _, t := range []string{"private", "via_mcp_server_portal"} {
				in := validApp()
				in.Spec.Destinations = []*CloudflareZeroTrustAccessApplicationDestination{
					{Type: t, Hostname: "db.internal", Overrides: []*CloudflareZeroTrustAccessApplicationDestinationOverride{publicOverride("/health")}},
				}
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil(), t)
			}
		})

		ginkgo.It("rejects more than 25 overrides on one destination", func() {
			in := validApp()
			d := workerDest("all_workers", "")
			for i := 0; i < 26; i++ {
				d.Overrides = append(d.Overrides, publicOverride("/health"))
			}
			in.Spec.Destinations = []*CloudflareZeroTrustAccessApplicationDestination{d}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects override path patterns that are empty, relative, or carry two wildcards in a segment", func() {
			for _, p := range []string{"", "health", "/a*b*", "/x/**"} {
				in := validApp()
				d := workerDest("all_workers", "")
				d.Overrides = []*CloudflareZeroTrustAccessApplicationDestinationOverride{publicOverride(p)}
				in.Spec.Destinations = []*CloudflareZeroTrustAccessApplicationDestination{d}
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil(), p)
			}
		})

		ginkgo.It("rejects an override behavior other than public", func() {
			for _, b := range []string{"", "bypass"} {
				in := validApp()
				d := workerDest("all_workers", "")
				d.Overrides = []*CloudflareZeroTrustAccessApplicationDestinationOverride{{PathPattern: "/health", Behavior: b}}
				in.Spec.Destinations = []*CloudflareZeroTrustAccessApplicationDestination{d}
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil(), b)
			}
		})

		ginkgo.It("rejects SSH key authenticators on a non-infrastructure app", func() {
			in := validApp()
			in.Spec.MfaConfig = mfa(CloudflareZeroTrustAccessApplicationMfaConfig_totp, CloudflareZeroTrustAccessApplicationMfaConfig_piv_key)
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects browser authenticators on an infrastructure app", func() {
			in := validApp()
			in.Spec.Type = CloudflareZeroTrustAccessApplicationType_infrastructure
			in.Spec.Domain = ""
			in.Spec.MfaConfig = mfa(CloudflareZeroTrustAccessApplicationMfaConfig_ssh_fido2_key, CloudflareZeroTrustAccessApplicationMfaConfig_totp)
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects mfa_config on an application type that takes no MFA", func() {
			in := validApp()
			in.Spec.Type = CloudflareZeroTrustAccessApplicationType_saas
			in.Spec.Domain = ""
			in.Spec.MfaConfig = mfa(CloudflareZeroTrustAccessApplicationMfaConfig_totp)
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})
	})
})
