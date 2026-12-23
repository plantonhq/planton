package module

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/pkg/errors"
	cogidpv1 "github.com/plantonhq/planton/catalog/aws/awscognitoidentityprovider/v1alpha1"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/cognito"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func identityProvider(ctx *pulumi.Context, locals *Locals, provider *aws.Provider) error {
	spec := locals.Spec

	providerDetails, err := buildProviderDetails(spec)
	if err != nil {
		return errors.Wrap(err, "failed to build provider details")
	}

	options := []pulumi.ResourceOption{
		pulumi.Provider(provider),
		pulumi.IgnoreChanges(valuesFilledInByAws(spec.ProviderType)),
	}
	if spec.ProviderType == "SignInWithApple" {
		// AWS never reports the private key back, so it is ignored (see
		// valuesFilledInByAws) and its fingerprint replaces the provider
		// instead. The old one goes first: a pool holds only one Apple
		// provider. Replacing it takes it off every app client that lists it,
		// and creating it again does not put it back (checked live
		// 2026-12-23), so those clients have to be deployed again.
		fingerprint := sha256.Sum256([]byte(spec.GetSignInWithApple().PrivateKey))
		options = append(options,
			pulumi.ReplacementTrigger(pulumi.String(hex.EncodeToString(fingerprint[:]))),
			pulumi.DeleteBeforeReplace(true))
	}

	// Secret as a whole for every type that carries a client secret or a
	// private key. SAML holds no secret and stays readable.
	var details pulumi.StringMapInput = pulumi.ToStringMap(providerDetails)
	if spec.ProviderType != "SAML" {
		details = pulumi.ToSecret(details).(pulumi.StringMapOutput)
	}

	createdIdp, err := cognito.NewIdentityProvider(ctx, locals.Target.Metadata.Name, &cognito.IdentityProviderArgs{
		UserPoolId:       pulumi.String(spec.UserPoolId.GetValue()),
		ProviderName:     pulumi.String(spec.ProviderName),
		ProviderType:     pulumi.String(spec.ProviderType),
		ProviderDetails:  details,
		AttributeMapping: attributeMapping(spec),
		IdpIdentifiers: func() pulumi.StringArrayInput {
			if len(spec.IdpIdentifiers) == 0 {
				return nil
			}
			return pulumi.ToStringArray(spec.IdpIdentifiers)
		}(),
	}, options...)
	if err != nil {
		return errors.Wrap(err, "failed to create cognito identity provider")
	}

	ctx.Export(OpProviderName, createdIdp.ProviderName)
	ctx.Export(OpProviderType, createdIdp.ProviderType)
	// Echo the resolved pool id: AWS keys providers by (pool id, provider name).
	ctx.Export(OpUserPoolId, createdIdp.UserPoolId)

	return nil
}

// usernameSources is where each type's username comes from. AWS allows no other
// source, adds this entry to a mapping that lacks it, and reports it back, so
// the module sends it too. SAML has none: AWS adds nothing there.
var usernameSources = map[string]string{
	"Google":          "sub",
	"Facebook":        "id",
	"LoginWithAmazon": "user_id",
	"SignInWithApple": "sub",
	"OIDC":            "sub",
}

// attributeMapping returns the spec's mapping with the username entry AWS would
// add. Empty means AWS applies its per-provider-type default mappings.
func attributeMapping(spec *cogidpv1.AwsCognitoIdentityProviderSpec) pulumi.StringMap {
	if len(spec.AttributeMapping) == 0 {
		return nil
	}
	mapping := pulumi.ToStringMap(spec.AttributeMapping)
	if source := usernameSources[spec.ProviderType]; source != "" && spec.AttributeMapping["username"] == "" {
		mapping["username"] = pulumi.String(source)
	}
	return mapping
}

// valuesFilledInByAws lists the provider details AWS adds on its own and reports
// back; each has to be ignored or every deploy proposes removing it. Apple's
// private key is the opposite case: AWS never reports it, so every deploy would
// offer to add it again. An update that leaves it out keeps the key AWS holds
// (checked live 2026-12-23).
//
// The list depends on the type because OIDC has spec fields for the very
// endpoints AWS fills in for the social types, and ignoring them there would
// hide a real edit. An ignored value is still sent back on the next real edit;
// AWS recomputes it from what changed (checked 2026-12-23 with new SAML metadata
// and a new Facebook version), so the old value never sticks.
//
// The keys are written with a dot, never as providerDetails["token_url"]: the
// AWS plugin compares these paths as text, and the dot is how it spells them.
func valuesFilledInByAws(providerType string) []string {
	switch providerType {
	case "Google", "Facebook", "LoginWithAmazon", "SignInWithApple":
		values := []string{
			"providerDetails.attributes_url",
			"providerDetails.attributes_url_add_attributes",
			"providerDetails.authorize_url",
			"providerDetails.oidc_issuer",
			"providerDetails.token_request_method",
			"providerDetails.token_url",
		}
		if providerType == "SignInWithApple" {
			values = append(values, "providerDetails.private_key")
		}
		return values
	case "SAML":
		return []string{
			"providerDetails.ActiveEncryptionCertificate",
			"providerDetails.SLORedirectBindingURI",
			"providerDetails.SSORedirectBindingURI",
		}
	default:
		// For OIDC, AWS adds nothing the module does not send.
		return nil
	}
}

// buildProviderDetails converts the typed oneof provider configuration into
// the flat map[string]string expected by the AWS Cognito API.
//
// Key naming conventions vary by provider type:
//   - OAuth providers (Google, Facebook, Amazon, Apple, OIDC): snake_case keys
//   - SAML: PascalCase keys (MetadataFile, IDPSignout, etc.)
func buildProviderDetails(spec *cogidpv1.AwsCognitoIdentityProviderSpec) (map[string]string, error) {
	details := make(map[string]string)

	switch spec.ProviderType {
	case "Google":
		cfg := spec.GetGoogle()
		details["client_id"] = cfg.ClientId
		details["client_secret"] = cfg.ClientSecret
		details["authorize_scopes"] = cfg.AuthorizeScopes

	case "Facebook":
		cfg := spec.GetFacebook()
		details["client_id"] = cfg.ClientId
		details["client_secret"] = cfg.ClientSecret
		details["authorize_scopes"] = cfg.AuthorizeScopes
		if cfg.ApiVersion != "" {
			details["api_version"] = cfg.ApiVersion
		}

	case "LoginWithAmazon":
		cfg := spec.GetLoginWithAmazon()
		details["client_id"] = cfg.ClientId
		details["client_secret"] = cfg.ClientSecret
		details["authorize_scopes"] = cfg.AuthorizeScopes

	case "SignInWithApple":
		cfg := spec.GetSignInWithApple()
		details["client_id"] = cfg.ClientId
		details["team_id"] = cfg.TeamId
		details["key_id"] = cfg.KeyId
		details["private_key"] = cfg.PrivateKey
		details["authorize_scopes"] = cfg.AuthorizeScopes

	case "OIDC":
		cfg := spec.GetOidc()
		details["client_id"] = cfg.ClientId
		details["oidc_issuer"] = cfg.OidcIssuer
		if cfg.AuthorizeScopes != "" {
			details["authorize_scopes"] = cfg.AuthorizeScopes
		}
		if cfg.ClientSecret != "" {
			details["client_secret"] = cfg.ClientSecret
		}
		// Always sent: AWS requires a request method, and it reports "false"
		// for the add-attributes switch when that is left out.
		details["attributes_request_method"] = "GET"
		if cfg.AttributesRequestMethod != "" {
			details["attributes_request_method"] = cfg.AttributesRequestMethod
		}
		details["attributes_url_add_attributes"] = strconv.FormatBool(cfg.AttributesUrlAddAttributes)
		if cfg.AuthorizeUrl != "" {
			details["authorize_url"] = cfg.AuthorizeUrl
		}
		if cfg.TokenUrl != "" {
			details["token_url"] = cfg.TokenUrl
		}
		if cfg.AttributesUrl != "" {
			details["attributes_url"] = cfg.AttributesUrl
		}
		if cfg.JwksUri != "" {
			details["jwks_uri"] = cfg.JwksUri
		}

	case "SAML":
		cfg := spec.GetSaml()
		if cfg.MetadataFile != "" {
			details["MetadataFile"] = cfg.MetadataFile
		}
		if cfg.MetadataUrl != "" {
			details["MetadataURL"] = cfg.MetadataUrl
		}
		if cfg.IdpSignOut {
			details["IDPSignout"] = strconv.FormatBool(cfg.IdpSignOut)
		}
		if cfg.IdpInit {
			details["IDPInit"] = strconv.FormatBool(cfg.IdpInit)
		}
		if cfg.EncryptedResponses {
			details["EncryptedResponses"] = strconv.FormatBool(cfg.EncryptedResponses)
		}
		if cfg.RequestSigningAlgorithm != "" {
			details["RequestSigningAlgorithm"] = cfg.RequestSigningAlgorithm
		}

	default:
		return nil, fmt.Errorf("unsupported provider type: %s", spec.ProviderType)
	}

	return details, nil
}
