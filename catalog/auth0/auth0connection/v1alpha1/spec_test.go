package auth0connectionv1alpha1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func TestAuth0Connection(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "Auth0Connection Suite")
}

// databaseConnection returns a database connection with the given options, the
// shape every email-attribute case below varies.
func databaseConnection(options *Auth0DatabaseOptions) *Auth0Connection {
	return &Auth0Connection{
		ApiVersion: "auth0.planton.dev/v1alpha1",
		Kind:       "Auth0Connection",
		Metadata: &shared.CatalogObjectMetadata{
			Name: "self-serve-users",
		},
		Spec: &Auth0ConnectionSpec{
			Strategy:        "auth0",
			DatabaseOptions: options,
		},
	}
}

// emailCodeAtSignup is the recipe that confirms a new person's email with a
// one-time code before Auth0 creates the account.
func emailCodeAtSignup() *Auth0ConnectionAttributes {
	return &Auth0ConnectionAttributes{
		Email: &Auth0EmailAttribute{
			Signup:             &Auth0EmailSignup{Verification: &Auth0EmailSignupVerification{Active: true}},
			VerificationMethod: "otp",
		},
	}
}

// socialConnection returns a social connection with the given strategy and
// options, the shape every Sign in with Apple and profile-option case varies.
func socialConnection(strategy string, options *Auth0SocialOptions) *Auth0Connection {
	return &Auth0Connection{
		ApiVersion: "auth0.planton.dev/v1alpha1",
		Kind:       "Auth0Connection",
		Metadata: &shared.CatalogObjectMetadata{
			Name: "social-sign-in",
		},
		Spec: &Auth0ConnectionSpec{
			Strategy:      strategy,
			SocialOptions: options,
		},
	}
}

// signInWithApple is Apple's whole option set: the Services ID, the .p8 key's
// PEM text, and the Team ID and Key ID Auth0 signs its requests to Apple with.
func signInWithApple() *Auth0SocialOptions {
	return &Auth0SocialOptions{
		ClientId:     "com.example.signin",
		ClientSecret: "-----BEGIN PRIVATE KEY-----\nMIGTAgEA\n-----END PRIVATE KEY-----",
		TeamId:       "A1B2C3D4E5",
		KeyId:        "K9J8H7G6F5",
		Scopes:       []string{"name", "email"},
	}
}

var _ = ginkgo.Describe("Auth0Connection Validation Tests", func() {

	ginkgo.Describe("When valid input is passed", func() {
		ginkgo.Context("auth0_connection with database strategy (auth0)", func() {
			var input *Auth0Connection

			ginkgo.BeforeEach(func() {
				input = &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "my-user-database",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy:    "auth0",
						DisplayName: "Email Sign Up",
						EnabledClients: []*foreignkeyv1.StringValueOrRef{
							{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: "client-id-1"}},
							{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: "client-id-2"}},
						},
						DatabaseOptions: &Auth0DatabaseOptions{
							PasswordPolicy:         "good",
							BruteForceProtection:   true,
							PasswordHistorySize:    5,
							PasswordNoPersonalInfo: true,
							PasswordDictionary:     true,
						},
					},
				}
			})

			ginkgo.It("should not return a validation error", func() {
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("auth0_connection with Google OAuth strategy", func() {
			ginkgo.It("should not return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "google-social-login",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy:    "google-oauth2",
						DisplayName: "Sign in with Google",
						EnabledClients: []*foreignkeyv1.StringValueOrRef{
							{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: "my-app-client-id"}},
						},
						SocialOptions: &Auth0SocialOptions{
							ClientId:     "google-client-id.apps.googleusercontent.com",
							ClientSecret: "google-client-secret",
							Scopes:       []string{"openid", "profile", "email"},
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("auth0_connection with GitHub OAuth strategy", func() {
			ginkgo.It("should not return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "github-login",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy:    "github",
						DisplayName: "Continue with GitHub",
						SocialOptions: &Auth0SocialOptions{
							ClientId:     "github-oauth-app-id",
							ClientSecret: "github-oauth-app-secret",
							Scopes:       []string{"read:user", "user:email"},
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("auth0_connection with SAML enterprise strategy", func() {
			ginkgo.It("should not return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "okta-saml-sso",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy:           "samlp",
						DisplayName:        "Company SSO",
						IsDomainConnection: true,
						Realms:             []string{"company.com", "company.io"},
						SamlOptions: &Auth0SamlOptions{
							SignInEndpoint:     "https://company.okta.com/app/sso/saml",
							SigningCert:        "-----BEGIN CERTIFICATE-----\nMIIC...\n-----END CERTIFICATE-----",
							EntityId:           "http://www.okta.com/exk123abc",
							SignRequest:        true,
							SignatureAlgorithm: "rsa-sha256",
							DigestAlgorithm:    "sha256",
							AttributeMappings: map[string]string{
								"email":       "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress",
								"given_name":  "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/givenname",
								"family_name": "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/surname",
							},
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("auth0_connection with OIDC enterprise strategy", func() {
			ginkgo.It("should not return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "keycloak-oidc",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy:    "oidc",
						DisplayName: "Login with Keycloak",
						OidcOptions: &Auth0OidcOptions{
							Issuer:       "https://keycloak.example.com/realms/my-realm",
							ClientId:     "auth0-client",
							ClientSecret: "keycloak-client-secret",
							Scopes:       []string{"openid", "profile", "email"},
							Type:         "front_channel",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("auth0_connection with Azure AD enterprise strategy", func() {
			ginkgo.It("should not return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "azure-ad-enterprise",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy:           "waad",
						DisplayName:        "Microsoft Entra ID",
						IsDomainConnection: true,
						AzureAdOptions: &Auth0AzureAdOptions{
							ClientId:                 "azure-app-id-guid",
							ClientSecret:             "azure-client-secret",
							Domain:                   "contoso.onmicrosoft.com",
							TenantId:                 "tenant-guid",
							UseCommonEndpoint:        false,
							MaxGroupsToRetrieve:      50,
							ShouldTrustEmailVerified: true,
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("auth0_connection with Facebook strategy", func() {
			ginkgo.It("should not return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "facebook-login",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy:     "facebook",
						DisplayName:  "Continue with Facebook",
						ShowAsButton: true,
						SocialOptions: &Auth0SocialOptions{
							ClientId:     "facebook-app-id",
							ClientSecret: "facebook-app-secret",
							Scopes:       []string{"email", "public_profile"},
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("auth0_connection with metadata", func() {
			ginkgo.It("should not return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "custom-connection",
						Labels: map[string]string{
							"team": "identity",
						},
					},
					Spec: &Auth0ConnectionSpec{
						Strategy:    "auth0",
						DisplayName: "Custom Database",
						Metadata: map[string]string{
							"integration-id": "int-12345",
							"created-by":     "platform-team",
						},
						DatabaseOptions: &Auth0DatabaseOptions{
							PasswordPolicy:         "excellent",
							BruteForceProtection:   true,
							PasswordHistorySize:    10,
							PasswordNoPersonalInfo: true,
							PasswordDictionary:     true,
							MfaEnabled:             true,
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("database connection confirming email with a code at sign-up", func() {
			ginkgo.It("should not return a validation error", func() {
				input := databaseConnection(&Auth0DatabaseOptions{
					PasswordPolicy: "good",
					Attributes:     emailCodeAtSignup(),
				})
				gomega.Expect(protovalidate.Validate(input)).To(gomega.Succeed())
			})
		})

		ginkgo.Context("database connection confirming email by link, one account per address", func() {
			ginkgo.It("should not return a validation error", func() {
				unique := true
				input := databaseConnection(&Auth0DatabaseOptions{
					Attributes: &Auth0ConnectionAttributes{
						Email: &Auth0EmailAttribute{
							Signup:             &Auth0EmailSignup{Verification: &Auth0EmailSignupVerification{Active: true}},
							VerificationMethod: "link",
							Unique:             &unique,
						},
					},
				})
				gomega.Expect(protovalidate.Validate(input)).To(gomega.Succeed())
			})
		})
		ginkgo.Context("Sign in with Apple with its Team ID and Key ID", func() {
			ginkgo.It("should not return a validation error", func() {
				gomega.Expect(protovalidate.Validate(socialConnection("apple", signInWithApple()))).To(gomega.Succeed())
			})
		})

		ginkgo.Context("Microsoft Account under Auth0's strategy name", func() {
			ginkgo.It("should not return a validation error", func() {
				input := socialConnection("windowslive", &Auth0SocialOptions{ClientId: "ms-app-id", ClientSecret: "ms-secret"})
				gomega.Expect(protovalidate.Validate(input)).To(gomega.Succeed())
			})
		})

		ginkgo.Context("a social connection with both profile options", func() {
			ginkgo.It("should not return a validation error", func() {
				input := socialConnection("google-oauth2", &Auth0SocialOptions{
					ClientId:              "google-client-id.apps.googleusercontent.com",
					ClientSecret:          "google-client-secret",
					SetUserRootAttributes: "on_first_login",
					NonPersistentAttrs:    []string{"ethnicity", "gender"},
				})
				gomega.Expect(protovalidate.Validate(input)).To(gomega.Succeed())
			})
		})
	})

	ginkgo.Describe("When invalid input is passed", func() {
		ginkgo.Context("missing required metadata", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata:   nil,
					Spec: &Auth0ConnectionSpec{
						Strategy: "auth0",
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("missing required spec", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-connection",
					},
					Spec: nil,
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("incorrect api_version", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "wrong.api.version/v1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-connection",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "auth0",
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("incorrect kind", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "WrongKind",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-connection",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "auth0",
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("missing required strategy", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-connection",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy:    "",
						DisplayName: "Missing Strategy",
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("invalid strategy value", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-connection",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "invalid-strategy-type",
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("invalid password_policy value", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-connection",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "auth0",
						DatabaseOptions: &Auth0DatabaseOptions{
							PasswordPolicy: "super-strong",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("password_history_size out of range (too high)", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-connection",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "auth0",
						DatabaseOptions: &Auth0DatabaseOptions{
							PasswordPolicy:      "good",
							PasswordHistorySize: 50,
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("password_history_size out of range (negative)", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-connection",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "auth0",
						DatabaseOptions: &Auth0DatabaseOptions{
							PasswordPolicy:      "good",
							PasswordHistorySize: -1,
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("social_options missing client_id", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-google",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "google-oauth2",
						SocialOptions: &Auth0SocialOptions{
							ClientId:     "",
							ClientSecret: "some-secret",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("social_options missing client_secret", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-google",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "google-oauth2",
						SocialOptions: &Auth0SocialOptions{
							ClientId:     "some-client-id",
							ClientSecret: "",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("saml_options missing sign_in_endpoint", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-saml",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "samlp",
						SamlOptions: &Auth0SamlOptions{
							SignInEndpoint: "",
							SigningCert:    "-----BEGIN CERTIFICATE-----\nMIIC...\n-----END CERTIFICATE-----",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("saml_options missing signing_cert", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-saml",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "samlp",
						SamlOptions: &Auth0SamlOptions{
							SignInEndpoint: "https://idp.example.com/sso",
							SigningCert:    "",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("saml_options invalid protocol_binding", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-saml",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "samlp",
						SamlOptions: &Auth0SamlOptions{
							SignInEndpoint:  "https://idp.example.com/sso",
							SigningCert:     "-----BEGIN CERTIFICATE-----\nMIIC...\n-----END CERTIFICATE-----",
							ProtocolBinding: "invalid-binding",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("saml_options invalid signature_algorithm", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-saml",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "samlp",
						SamlOptions: &Auth0SamlOptions{
							SignInEndpoint:     "https://idp.example.com/sso",
							SigningCert:        "-----BEGIN CERTIFICATE-----\nMIIC...\n-----END CERTIFICATE-----",
							SignatureAlgorithm: "rsa-sha512",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("oidc_options missing issuer", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-oidc",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "oidc",
						OidcOptions: &Auth0OidcOptions{
							Issuer:   "",
							ClientId: "some-client-id",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("oidc_options missing client_id", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-oidc",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "oidc",
						OidcOptions: &Auth0OidcOptions{
							Issuer:   "https://idp.example.com",
							ClientId: "",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("oidc_options invalid type", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-oidc",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "oidc",
						OidcOptions: &Auth0OidcOptions{
							Issuer:   "https://idp.example.com",
							ClientId: "client-id",
							Type:     "invalid_channel",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("azure_ad_options missing client_id", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-waad",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "waad",
						AzureAdOptions: &Auth0AzureAdOptions{
							ClientId:     "",
							ClientSecret: "secret",
							Domain:       "contoso.onmicrosoft.com",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("azure_ad_options missing client_secret", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-waad",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "waad",
						AzureAdOptions: &Auth0AzureAdOptions{
							ClientId:     "client-id",
							ClientSecret: "",
							Domain:       "contoso.onmicrosoft.com",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("azure_ad_options missing domain", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-waad",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "waad",
						AzureAdOptions: &Auth0AzureAdOptions{
							ClientId:     "client-id",
							ClientSecret: "secret",
							Domain:       "",
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("azure_ad_options negative max_groups_to_retrieve", func() {
			ginkgo.It("should return a validation error", func() {
				input := &Auth0Connection{
					ApiVersion: "auth0.planton.dev/v1alpha1",
					Kind:       "Auth0Connection",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-waad",
					},
					Spec: &Auth0ConnectionSpec{
						Strategy: "waad",
						AzureAdOptions: &Auth0AzureAdOptions{
							ClientId:            "client-id",
							ClientSecret:        "secret",
							Domain:              "contoso.onmicrosoft.com",
							MaxGroupsToRetrieve: -5,
						},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})

		ginkgo.Context("email attributes together with requires_username", func() {
			ginkgo.It("should return a validation error", func() {
				input := databaseConnection(&Auth0DatabaseOptions{
					RequiresUsername: true,
					Attributes:       emailCodeAtSignup(),
				})
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
				gomega.Expect(err.Error()).To(gomega.ContainSubstring("cannot be combined with requires_username"))
			})
		})

		ginkgo.Context("attributes without email", func() {
			ginkgo.It("should return a validation error", func() {
				input := databaseConnection(&Auth0DatabaseOptions{
					Attributes: &Auth0ConnectionAttributes{},
				})
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
				gomega.Expect(err.Error()).To(gomega.ContainSubstring("attributes must declare email"))
			})
		})

		ginkgo.Context("unknown email verification_method", func() {
			ginkgo.It("should return a validation error", func() {
				attributes := emailCodeAtSignup()
				attributes.Email.VerificationMethod = "sms"
				input := databaseConnection(&Auth0DatabaseOptions{Attributes: attributes})
				gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.Succeed())
			})
		})
		ginkgo.Context("Sign in with Apple without a Team ID", func() {
			ginkgo.It("should return a validation error", func() {
				options := signInWithApple()
				options.TeamId = ""
				err := protovalidate.Validate(socialConnection("apple", options))
				gomega.Expect(err).NotTo(gomega.BeNil())
				gomega.Expect(err.Error()).To(gomega.ContainSubstring("strategy apple needs social_options.team_id and social_options.key_id"))
			})
		})

		ginkgo.Context("Sign in with Apple without a Key ID", func() {
			ginkgo.It("should return a validation error", func() {
				options := signInWithApple()
				options.KeyId = ""
				err := protovalidate.Validate(socialConnection("apple", options))
				gomega.Expect(err).NotTo(gomega.BeNil())
				gomega.Expect(err.Error()).To(gomega.ContainSubstring("strategy apple needs social_options.team_id and social_options.key_id"))
			})
		})

		ginkgo.Context("Sign in with Apple without social_options", func() {
			ginkgo.It("should return a validation error", func() {
				gomega.Expect(protovalidate.Validate(socialConnection("apple", nil))).NotTo(gomega.Succeed())
			})
		})

		ginkgo.Context("a Team ID that is not ten uppercase letters and digits", func() {
			ginkgo.It("should return a validation error", func() {
				options := signInWithApple()
				options.TeamId = "a1b2c3"
				gomega.Expect(protovalidate.Validate(socialConnection("apple", options))).NotTo(gomega.Succeed())
			})
		})

		ginkgo.Context("a Key ID that is not ten uppercase letters and digits", func() {
			ginkgo.It("should return a validation error", func() {
				options := signInWithApple()
				options.KeyId = "K9J8H7G6F5X"
				gomega.Expect(protovalidate.Validate(socialConnection("apple", options))).NotTo(gomega.Succeed())
			})
		})

		ginkgo.Context("Apple's Team ID and Key ID on another strategy", func() {
			ginkgo.It("should return a validation error", func() {
				err := protovalidate.Validate(socialConnection("google-oauth2", signInWithApple()))
				gomega.Expect(err).NotTo(gomega.BeNil())
				gomega.Expect(err.Error()).To(gomega.ContainSubstring("apply only to strategy apple"))
			})
		})

		ginkgo.Context("an unknown set_user_root_attributes value", func() {
			ginkgo.It("should return a validation error", func() {
				options := signInWithApple()
				options.SetUserRootAttributes = "on_every_login"
				gomega.Expect(protovalidate.Validate(socialConnection("apple", options))).NotTo(gomega.Succeed())
			})
		})

		ginkgo.Context("microsoft-account, a strategy name Auth0 does not have", func() {
			ginkgo.It("should return a validation error", func() {
				input := socialConnection("microsoft-account", &Auth0SocialOptions{ClientId: "ms-app-id", ClientSecret: "ms-secret"})
				gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.Succeed())
			})
		})
	})
})
