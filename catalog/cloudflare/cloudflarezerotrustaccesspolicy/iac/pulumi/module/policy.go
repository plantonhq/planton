package module

import (
	"github.com/pkg/errors"
	cloudflarezerotrustaccesspolicyv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflarezerotrustaccesspolicy/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/zerotrustaccesspolicy"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// policy provisions the Cloudflare Zero Trust Access policy and exports its ID.
func policy(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) (*zerotrustaccesspolicy.ZeroTrustAccessPolicy, error) {
	spec := locals.CloudflareZeroTrustAccessPolicy.Spec

	args := &zerotrustaccesspolicy.ZeroTrustAccessPolicyArgs{
		AccountId:                    pulumi.String(spec.AccountId),
		Name:                         pulumi.String(spec.Name),
		Decision:                     pulumi.String(spec.Decision.String()),
		Includes:                     policyIncludes(spec.Include),
		ApprovalRequired:             pulumi.BoolPtr(spec.ApprovalRequired),
		IsolationRequired:            pulumi.BoolPtr(spec.IsolationRequired),
		PurposeJustificationRequired: pulumi.BoolPtr(spec.PurposeJustificationRequired),
	}
	if len(spec.Exclude) > 0 {
		args.Excludes = policyExcludes(spec.Exclude)
	}
	if len(spec.Require) > 0 {
		args.Requires = policyRequires(spec.Require)
	}
	if sd := spec.GetSessionDuration(); sd != "" {
		args.SessionDuration = pulumi.StringPtr(sd)
	}
	if spec.PurposeJustificationPrompt != "" {
		args.PurposeJustificationPrompt = pulumi.StringPtr(spec.PurposeJustificationPrompt)
	}
	if spec.PolicyResolutionAccountId != "" {
		args.PolicyResolutionAccountId = pulumi.StringPtr(spec.PolicyResolutionAccountId)
	}

	if len(spec.ApprovalGroups) > 0 {
		var groups zerotrustaccesspolicy.ZeroTrustAccessPolicyApprovalGroupArray
		for _, g := range spec.ApprovalGroups {
			ga := &zerotrustaccesspolicy.ZeroTrustAccessPolicyApprovalGroupArgs{
				ApprovalsNeeded: pulumi.Float64(float64(g.ApprovalsNeeded)),
			}
			if len(g.EmailAddresses) > 0 {
				ga.EmailAddresses = pulumi.ToStringArray(g.EmailAddresses)
			}
			if g.EmailListUuid != nil && g.EmailListUuid.GetValue() != "" {
				ga.EmailListUuid = pulumi.StringPtr(g.EmailListUuid.GetValue())
			}
			groups = append(groups, ga)
		}
		args.ApprovalGroups = groups
	}

	if cr := spec.ConnectionRules; cr != nil && cr.Rdp != nil {
		rdp := &zerotrustaccesspolicy.ZeroTrustAccessPolicyConnectionRulesRdpArgs{}
		if len(cr.Rdp.AllowedClipboardLocalToRemoteFormats) > 0 {
			rdp.AllowedClipboardLocalToRemoteFormats = pulumi.ToStringArray(cr.Rdp.AllowedClipboardLocalToRemoteFormats)
		}
		if len(cr.Rdp.AllowedClipboardRemoteToLocalFormats) > 0 {
			rdp.AllowedClipboardRemoteToLocalFormats = pulumi.ToStringArray(cr.Rdp.AllowedClipboardRemoteToLocalFormats)
		}
		args.ConnectionRules = &zerotrustaccesspolicy.ZeroTrustAccessPolicyConnectionRulesArgs{Rdp: rdp}
	}

	if mc := spec.MfaConfig; mc != nil {
		mfa := &zerotrustaccesspolicy.ZeroTrustAccessPolicyMfaConfigArgs{
			MfaDisabled: pulumi.BoolPtr(mc.MfaDisabled),
		}
		if len(mc.AllowedAuthenticators) > 0 {
			var auths []string
			for _, a := range mc.AllowedAuthenticators {
				auths = append(auths, a.String())
			}
			mfa.AllowedAuthenticators = pulumi.ToStringArray(auths)
		}
		if mc.SessionDuration != "" {
			mfa.SessionDuration = pulumi.StringPtr(mc.SessionDuration)
		}
		args.MfaConfig = mfa
	}

	created, err := zerotrustaccesspolicy.NewZeroTrustAccessPolicy(
		ctx,
		"policy",
		args,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create cloudflare zero trust access policy")
	}

	ctx.Export(OpPolicyId, created.ID())

	return created, nil
}

// riskLevels converts the proto user-risk enum slice to the provider's strings.
func riskLevels(levels []cloudflarezerotrustaccesspolicyv1alpha1.AccessRuleUserRiskScore_Level) pulumi.StringArray {
	out := make(pulumi.StringArray, 0, len(levels))
	for _, l := range levels {
		out = append(out, pulumi.String(l.String()))
	}
	return out
}

// policyIncludes maps the access rules onto the provider's include array.
func policyIncludes(rules []*cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule) zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeArray {
	out := zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeArray{}
	for _, r := range rules {
		e := &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeArgs{}
		switch v := r.Rule.(type) {
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Email:
			e.Email = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeEmailArgs{Email: pulumi.String(v.Email.Email)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_EmailDomain:
			e.EmailDomain = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeEmailDomainArgs{Domain: pulumi.String(v.EmailDomain.Domain)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_EmailList:
			e.EmailList = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeEmailListArgs{Id: pulumi.String(v.EmailList.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Everyone:
			e.Everyone = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeEveryoneArgs{}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Ip:
			e.Ip = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeIpArgs{Ip: pulumi.String(v.Ip.Ip)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_IpList:
			e.IpList = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeIpListArgs{Id: pulumi.String(v.IpList.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Certificate:
			e.Certificate = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeCertificateArgs{}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Group:
			e.Group = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeGroupArgs{Id: pulumi.String(v.Group.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AzureAd:
			e.AzureAd = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeAzureAdArgs{Id: pulumi.String(v.AzureAd.Id), IdentityProviderId: pulumi.String(v.AzureAd.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_GithubOrganization:
			ga := &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeGithubOrganizationArgs{IdentityProviderId: pulumi.String(v.GithubOrganization.IdentityProviderId.GetValue()), Name: pulumi.String(v.GithubOrganization.Name)}
			if v.GithubOrganization.Team != "" {
				ga.Team = pulumi.StringPtr(v.GithubOrganization.Team)
			}
			e.GithubOrganization = ga
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Gsuite:
			e.Gsuite = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeGsuiteArgs{Email: pulumi.String(v.Gsuite.Email), IdentityProviderId: pulumi.String(v.Gsuite.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Okta:
			e.Okta = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeOktaArgs{Name: pulumi.String(v.Okta.Name), IdentityProviderId: pulumi.String(v.Okta.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Saml:
			e.Saml = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeSamlArgs{AttributeName: pulumi.String(v.Saml.AttributeName), AttributeValue: pulumi.String(v.Saml.AttributeValue), IdentityProviderId: pulumi.String(v.Saml.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Oidc:
			e.Oidc = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeOidcArgs{ClaimName: pulumi.String(v.Oidc.ClaimName), ClaimValue: pulumi.String(v.Oidc.ClaimValue), IdentityProviderId: pulumi.String(v.Oidc.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AuthContext:
			e.AuthContext = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeAuthContextArgs{Id: pulumi.String(v.AuthContext.Id), AcId: pulumi.String(v.AuthContext.AcId), IdentityProviderId: pulumi.String(v.AuthContext.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AuthMethod:
			e.AuthMethod = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeAuthMethodArgs{AuthMethod: pulumi.String(v.AuthMethod.AuthMethod)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_CommonName:
			e.CommonName = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeCommonNameArgs{CommonName: pulumi.String(v.CommonName.CommonName)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Geo:
			e.Geo = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeGeoArgs{CountryCode: pulumi.String(v.Geo.CountryCode)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_DevicePosture:
			posture := &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeDevicePostureArgs{IntegrationUid: pulumi.String(v.DevicePosture.IntegrationUid.GetValue())}
			if v.DevicePosture.AccountId != "" {
				posture.AccountId = pulumi.String(v.DevicePosture.AccountId)
			}
			e.DevicePosture = posture
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_ExternalEvaluation:
			e.ExternalEvaluation = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeExternalEvaluationArgs{EvaluateUrl: pulumi.String(v.ExternalEvaluation.EvaluateUrl), KeysUrl: pulumi.String(v.ExternalEvaluation.KeysUrl)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_LoginMethod:
			e.LoginMethod = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeLoginMethodArgs{Id: pulumi.String(v.LoginMethod.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_ServiceToken:
			e.ServiceToken = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeServiceTokenArgs{TokenId: pulumi.String(v.ServiceToken.TokenId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AnyValidServiceToken:
			e.AnyValidServiceToken = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeAnyValidServiceTokenArgs{}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_LinkedAppToken:
			e.LinkedAppToken = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeLinkedAppTokenArgs{AppUid: pulumi.String(v.LinkedAppToken.AppUid.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_UserRiskScore:
			e.UserRiskScore = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeUserRiskScoreArgs{UserRiskScores: riskLevels(v.UserRiskScore.UserRiskScore)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_CloudflareAccountMember:
			member := &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeCloudflareAccountMemberArgs{}
			if v.CloudflareAccountMember.AccountId != "" {
				member.AccountId = pulumi.String(v.CloudflareAccountMember.AccountId)
			}
			e.CloudflareAccountMember = member
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_ServiceTokenTag:
			e.ServiceTokenTag = &zerotrustaccesspolicy.ZeroTrustAccessPolicyIncludeServiceTokenTagArgs{Key: pulumi.String(v.ServiceTokenTag.Key), Value: pulumi.String(v.ServiceTokenTag.Value)}
		default:
			continue
		}
		out = append(out, e)
	}
	return out
}

// policyExcludes maps the access rules onto the provider's exclude array.
func policyExcludes(rules []*cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule) zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeArray {
	out := zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeArray{}
	for _, r := range rules {
		e := &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeArgs{}
		switch v := r.Rule.(type) {
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Email:
			e.Email = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeEmailArgs{Email: pulumi.String(v.Email.Email)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_EmailDomain:
			e.EmailDomain = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeEmailDomainArgs{Domain: pulumi.String(v.EmailDomain.Domain)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_EmailList:
			e.EmailList = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeEmailListArgs{Id: pulumi.String(v.EmailList.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Everyone:
			e.Everyone = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeEveryoneArgs{}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Ip:
			e.Ip = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeIpArgs{Ip: pulumi.String(v.Ip.Ip)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_IpList:
			e.IpList = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeIpListArgs{Id: pulumi.String(v.IpList.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Certificate:
			e.Certificate = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeCertificateArgs{}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Group:
			e.Group = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeGroupArgs{Id: pulumi.String(v.Group.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AzureAd:
			e.AzureAd = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeAzureAdArgs{Id: pulumi.String(v.AzureAd.Id), IdentityProviderId: pulumi.String(v.AzureAd.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_GithubOrganization:
			ga := &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeGithubOrganizationArgs{IdentityProviderId: pulumi.String(v.GithubOrganization.IdentityProviderId.GetValue()), Name: pulumi.String(v.GithubOrganization.Name)}
			if v.GithubOrganization.Team != "" {
				ga.Team = pulumi.StringPtr(v.GithubOrganization.Team)
			}
			e.GithubOrganization = ga
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Gsuite:
			e.Gsuite = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeGsuiteArgs{Email: pulumi.String(v.Gsuite.Email), IdentityProviderId: pulumi.String(v.Gsuite.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Okta:
			e.Okta = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeOktaArgs{Name: pulumi.String(v.Okta.Name), IdentityProviderId: pulumi.String(v.Okta.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Saml:
			e.Saml = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeSamlArgs{AttributeName: pulumi.String(v.Saml.AttributeName), AttributeValue: pulumi.String(v.Saml.AttributeValue), IdentityProviderId: pulumi.String(v.Saml.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Oidc:
			e.Oidc = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeOidcArgs{ClaimName: pulumi.String(v.Oidc.ClaimName), ClaimValue: pulumi.String(v.Oidc.ClaimValue), IdentityProviderId: pulumi.String(v.Oidc.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AuthContext:
			e.AuthContext = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeAuthContextArgs{Id: pulumi.String(v.AuthContext.Id), AcId: pulumi.String(v.AuthContext.AcId), IdentityProviderId: pulumi.String(v.AuthContext.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AuthMethod:
			e.AuthMethod = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeAuthMethodArgs{AuthMethod: pulumi.String(v.AuthMethod.AuthMethod)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_CommonName:
			e.CommonName = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeCommonNameArgs{CommonName: pulumi.String(v.CommonName.CommonName)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Geo:
			e.Geo = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeGeoArgs{CountryCode: pulumi.String(v.Geo.CountryCode)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_DevicePosture:
			posture := &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeDevicePostureArgs{IntegrationUid: pulumi.String(v.DevicePosture.IntegrationUid.GetValue())}
			if v.DevicePosture.AccountId != "" {
				posture.AccountId = pulumi.String(v.DevicePosture.AccountId)
			}
			e.DevicePosture = posture
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_ExternalEvaluation:
			e.ExternalEvaluation = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeExternalEvaluationArgs{EvaluateUrl: pulumi.String(v.ExternalEvaluation.EvaluateUrl), KeysUrl: pulumi.String(v.ExternalEvaluation.KeysUrl)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_LoginMethod:
			e.LoginMethod = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeLoginMethodArgs{Id: pulumi.String(v.LoginMethod.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_ServiceToken:
			e.ServiceToken = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeServiceTokenArgs{TokenId: pulumi.String(v.ServiceToken.TokenId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AnyValidServiceToken:
			e.AnyValidServiceToken = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeAnyValidServiceTokenArgs{}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_LinkedAppToken:
			e.LinkedAppToken = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeLinkedAppTokenArgs{AppUid: pulumi.String(v.LinkedAppToken.AppUid.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_UserRiskScore:
			e.UserRiskScore = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeUserRiskScoreArgs{UserRiskScores: riskLevels(v.UserRiskScore.UserRiskScore)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_CloudflareAccountMember:
			member := &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeCloudflareAccountMemberArgs{}
			if v.CloudflareAccountMember.AccountId != "" {
				member.AccountId = pulumi.String(v.CloudflareAccountMember.AccountId)
			}
			e.CloudflareAccountMember = member
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_ServiceTokenTag:
			e.ServiceTokenTag = &zerotrustaccesspolicy.ZeroTrustAccessPolicyExcludeServiceTokenTagArgs{Key: pulumi.String(v.ServiceTokenTag.Key), Value: pulumi.String(v.ServiceTokenTag.Value)}
		default:
			continue
		}
		out = append(out, e)
	}
	return out
}

// policyRequires maps the access rules onto the provider's require array.
func policyRequires(rules []*cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule) zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireArray {
	out := zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireArray{}
	for _, r := range rules {
		e := &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireArgs{}
		switch v := r.Rule.(type) {
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Email:
			e.Email = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireEmailArgs{Email: pulumi.String(v.Email.Email)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_EmailDomain:
			e.EmailDomain = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireEmailDomainArgs{Domain: pulumi.String(v.EmailDomain.Domain)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_EmailList:
			e.EmailList = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireEmailListArgs{Id: pulumi.String(v.EmailList.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Everyone:
			e.Everyone = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireEveryoneArgs{}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Ip:
			e.Ip = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireIpArgs{Ip: pulumi.String(v.Ip.Ip)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_IpList:
			e.IpList = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireIpListArgs{Id: pulumi.String(v.IpList.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Certificate:
			e.Certificate = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireCertificateArgs{}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Group:
			e.Group = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireGroupArgs{Id: pulumi.String(v.Group.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AzureAd:
			e.AzureAd = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireAzureAdArgs{Id: pulumi.String(v.AzureAd.Id), IdentityProviderId: pulumi.String(v.AzureAd.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_GithubOrganization:
			ga := &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireGithubOrganizationArgs{IdentityProviderId: pulumi.String(v.GithubOrganization.IdentityProviderId.GetValue()), Name: pulumi.String(v.GithubOrganization.Name)}
			if v.GithubOrganization.Team != "" {
				ga.Team = pulumi.StringPtr(v.GithubOrganization.Team)
			}
			e.GithubOrganization = ga
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Gsuite:
			e.Gsuite = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireGsuiteArgs{Email: pulumi.String(v.Gsuite.Email), IdentityProviderId: pulumi.String(v.Gsuite.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Okta:
			e.Okta = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireOktaArgs{Name: pulumi.String(v.Okta.Name), IdentityProviderId: pulumi.String(v.Okta.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Saml:
			e.Saml = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireSamlArgs{AttributeName: pulumi.String(v.Saml.AttributeName), AttributeValue: pulumi.String(v.Saml.AttributeValue), IdentityProviderId: pulumi.String(v.Saml.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Oidc:
			e.Oidc = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireOidcArgs{ClaimName: pulumi.String(v.Oidc.ClaimName), ClaimValue: pulumi.String(v.Oidc.ClaimValue), IdentityProviderId: pulumi.String(v.Oidc.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AuthContext:
			e.AuthContext = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireAuthContextArgs{Id: pulumi.String(v.AuthContext.Id), AcId: pulumi.String(v.AuthContext.AcId), IdentityProviderId: pulumi.String(v.AuthContext.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AuthMethod:
			e.AuthMethod = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireAuthMethodArgs{AuthMethod: pulumi.String(v.AuthMethod.AuthMethod)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_CommonName:
			e.CommonName = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireCommonNameArgs{CommonName: pulumi.String(v.CommonName.CommonName)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_Geo:
			e.Geo = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireGeoArgs{CountryCode: pulumi.String(v.Geo.CountryCode)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_DevicePosture:
			posture := &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireDevicePostureArgs{IntegrationUid: pulumi.String(v.DevicePosture.IntegrationUid.GetValue())}
			if v.DevicePosture.AccountId != "" {
				posture.AccountId = pulumi.String(v.DevicePosture.AccountId)
			}
			e.DevicePosture = posture
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_ExternalEvaluation:
			e.ExternalEvaluation = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireExternalEvaluationArgs{EvaluateUrl: pulumi.String(v.ExternalEvaluation.EvaluateUrl), KeysUrl: pulumi.String(v.ExternalEvaluation.KeysUrl)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_LoginMethod:
			e.LoginMethod = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireLoginMethodArgs{Id: pulumi.String(v.LoginMethod.Id.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_ServiceToken:
			e.ServiceToken = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireServiceTokenArgs{TokenId: pulumi.String(v.ServiceToken.TokenId.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_AnyValidServiceToken:
			e.AnyValidServiceToken = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireAnyValidServiceTokenArgs{}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_LinkedAppToken:
			e.LinkedAppToken = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireLinkedAppTokenArgs{AppUid: pulumi.String(v.LinkedAppToken.AppUid.GetValue())}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_UserRiskScore:
			e.UserRiskScore = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireUserRiskScoreArgs{UserRiskScores: riskLevels(v.UserRiskScore.UserRiskScore)}
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_CloudflareAccountMember:
			member := &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireCloudflareAccountMemberArgs{}
			if v.CloudflareAccountMember.AccountId != "" {
				member.AccountId = pulumi.String(v.CloudflareAccountMember.AccountId)
			}
			e.CloudflareAccountMember = member
		case *cloudflarezerotrustaccesspolicyv1alpha1.CloudflareAccessRule_ServiceTokenTag:
			e.ServiceTokenTag = &zerotrustaccesspolicy.ZeroTrustAccessPolicyRequireServiceTokenTagArgs{Key: pulumi.String(v.ServiceTokenTag.Key), Value: pulumi.String(v.ServiceTokenTag.Value)}
		default:
			continue
		}
		out = append(out, e)
	}
	return out
}
