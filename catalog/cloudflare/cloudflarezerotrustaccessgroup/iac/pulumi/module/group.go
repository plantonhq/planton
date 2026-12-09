package module

import (
	"github.com/pkg/errors"
	cloudflarezerotrustaccessgroupv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflarezerotrustaccessgroup/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/zerotrustaccessgroup"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// group provisions the Cloudflare Zero Trust Access group and exports its ID.
func group(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) (*zerotrustaccessgroup.ZeroTrustAccessGroup, error) {
	spec := locals.CloudflareZeroTrustAccessGroup.Spec

	args := &zerotrustaccessgroup.ZeroTrustAccessGroupArgs{
		Name:      pulumi.String(spec.Name),
		Includes:  groupIncludes(spec.Include),
		IsDefault: pulumi.BoolPtr(spec.IsDefault),
	}
	if spec.AccountId != "" {
		args.AccountId = pulumi.StringPtr(spec.AccountId)
	}
	if spec.ZoneId != nil && spec.ZoneId.GetValue() != "" {
		args.ZoneId = pulumi.StringPtr(spec.ZoneId.GetValue())
	}
	if len(spec.Exclude) > 0 {
		args.Excludes = groupExcludes(spec.Exclude)
	}
	if len(spec.Require) > 0 {
		args.Requires = groupRequires(spec.Require)
	}

	created, err := zerotrustaccessgroup.NewZeroTrustAccessGroup(
		ctx,
		"group",
		args,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create cloudflare zero trust access group")
	}

	ctx.Export(OpGroupId, created.ID())

	return created, nil
}

// riskLevels converts the proto user-risk enum slice to the provider's strings.
func riskLevels(levels []cloudflarezerotrustaccessgroupv1alpha1.AccessRuleUserRiskScore_Level) pulumi.StringArray {
	out := make(pulumi.StringArray, 0, len(levels))
	for _, l := range levels {
		out = append(out, pulumi.String(l.String()))
	}
	return out
}

// groupIncludes maps the access rules onto the provider's include array.
func groupIncludes(rules []*cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule) zerotrustaccessgroup.ZeroTrustAccessGroupIncludeArray {
	out := zerotrustaccessgroup.ZeroTrustAccessGroupIncludeArray{}
	for _, r := range rules {
		e := &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeArgs{}
		switch v := r.Rule.(type) {
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Email:
			e.Email = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeEmailArgs{Email: pulumi.String(v.Email.Email)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_EmailDomain:
			e.EmailDomain = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeEmailDomainArgs{Domain: pulumi.String(v.EmailDomain.Domain)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_EmailList:
			e.EmailList = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeEmailListArgs{Id: pulumi.String(v.EmailList.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Everyone:
			e.Everyone = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeEveryoneArgs{}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Ip:
			e.Ip = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeIpArgs{Ip: pulumi.String(v.Ip.Ip)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_IpList:
			e.IpList = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeIpListArgs{Id: pulumi.String(v.IpList.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Certificate:
			e.Certificate = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeCertificateArgs{}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Group:
			e.Group = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeGroupArgs{Id: pulumi.String(v.Group.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AzureAd:
			e.AzureAd = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeAzureAdArgs{Id: pulumi.String(v.AzureAd.Id), IdentityProviderId: pulumi.String(v.AzureAd.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_GithubOrganization:
			ga := &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeGithubOrganizationArgs{IdentityProviderId: pulumi.String(v.GithubOrganization.IdentityProviderId.GetValue()), Name: pulumi.String(v.GithubOrganization.Name)}
			if v.GithubOrganization.Team != "" {
				ga.Team = pulumi.StringPtr(v.GithubOrganization.Team)
			}
			e.GithubOrganization = ga
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Gsuite:
			e.Gsuite = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeGsuiteArgs{Email: pulumi.String(v.Gsuite.Email), IdentityProviderId: pulumi.String(v.Gsuite.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Okta:
			e.Okta = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeOktaArgs{Name: pulumi.String(v.Okta.Name), IdentityProviderId: pulumi.String(v.Okta.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Saml:
			e.Saml = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeSamlArgs{AttributeName: pulumi.String(v.Saml.AttributeName), AttributeValue: pulumi.String(v.Saml.AttributeValue), IdentityProviderId: pulumi.String(v.Saml.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Oidc:
			e.Oidc = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeOidcArgs{ClaimName: pulumi.String(v.Oidc.ClaimName), ClaimValue: pulumi.String(v.Oidc.ClaimValue), IdentityProviderId: pulumi.String(v.Oidc.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AuthContext:
			e.AuthContext = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeAuthContextArgs{Id: pulumi.String(v.AuthContext.Id), AcId: pulumi.String(v.AuthContext.AcId), IdentityProviderId: pulumi.String(v.AuthContext.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AuthMethod:
			e.AuthMethod = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeAuthMethodArgs{AuthMethod: pulumi.String(v.AuthMethod.AuthMethod)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_CommonName:
			e.CommonName = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeCommonNameArgs{CommonName: pulumi.String(v.CommonName.CommonName)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Geo:
			e.Geo = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeGeoArgs{CountryCode: pulumi.String(v.Geo.CountryCode)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_DevicePosture:
			posture := &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeDevicePostureArgs{IntegrationUid: pulumi.String(v.DevicePosture.IntegrationUid.GetValue())}
			if v.DevicePosture.AccountId != "" {
				posture.AccountId = pulumi.String(v.DevicePosture.AccountId)
			}
			e.DevicePosture = posture
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_ExternalEvaluation:
			e.ExternalEvaluation = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeExternalEvaluationArgs{EvaluateUrl: pulumi.String(v.ExternalEvaluation.EvaluateUrl), KeysUrl: pulumi.String(v.ExternalEvaluation.KeysUrl)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_LoginMethod:
			e.LoginMethod = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeLoginMethodArgs{Id: pulumi.String(v.LoginMethod.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_ServiceToken:
			e.ServiceToken = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeServiceTokenArgs{TokenId: pulumi.String(v.ServiceToken.TokenId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AnyValidServiceToken:
			e.AnyValidServiceToken = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeAnyValidServiceTokenArgs{}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_LinkedAppToken:
			e.LinkedAppToken = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeLinkedAppTokenArgs{AppUid: pulumi.String(v.LinkedAppToken.AppUid.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_UserRiskScore:
			e.UserRiskScore = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeUserRiskScoreArgs{UserRiskScores: riskLevels(v.UserRiskScore.UserRiskScore)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_CloudflareAccountMember:
			member := &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeCloudflareAccountMemberArgs{}
			if v.CloudflareAccountMember.AccountId != "" {
				member.AccountId = pulumi.String(v.CloudflareAccountMember.AccountId)
			}
			e.CloudflareAccountMember = member
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_ServiceTokenTag:
			e.ServiceTokenTag = &zerotrustaccessgroup.ZeroTrustAccessGroupIncludeServiceTokenTagArgs{Key: pulumi.String(v.ServiceTokenTag.Key), Value: pulumi.String(v.ServiceTokenTag.Value)}
		default:
			continue
		}
		out = append(out, e)
	}
	return out
}

// groupExcludes maps the access rules onto the provider's exclude array.
func groupExcludes(rules []*cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule) zerotrustaccessgroup.ZeroTrustAccessGroupExcludeArray {
	out := zerotrustaccessgroup.ZeroTrustAccessGroupExcludeArray{}
	for _, r := range rules {
		e := &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeArgs{}
		switch v := r.Rule.(type) {
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Email:
			e.Email = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeEmailArgs{Email: pulumi.String(v.Email.Email)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_EmailDomain:
			e.EmailDomain = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeEmailDomainArgs{Domain: pulumi.String(v.EmailDomain.Domain)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_EmailList:
			e.EmailList = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeEmailListArgs{Id: pulumi.String(v.EmailList.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Everyone:
			e.Everyone = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeEveryoneArgs{}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Ip:
			e.Ip = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeIpArgs{Ip: pulumi.String(v.Ip.Ip)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_IpList:
			e.IpList = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeIpListArgs{Id: pulumi.String(v.IpList.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Certificate:
			e.Certificate = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeCertificateArgs{}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Group:
			e.Group = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeGroupArgs{Id: pulumi.String(v.Group.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AzureAd:
			e.AzureAd = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeAzureAdArgs{Id: pulumi.String(v.AzureAd.Id), IdentityProviderId: pulumi.String(v.AzureAd.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_GithubOrganization:
			ga := &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeGithubOrganizationArgs{IdentityProviderId: pulumi.String(v.GithubOrganization.IdentityProviderId.GetValue()), Name: pulumi.String(v.GithubOrganization.Name)}
			if v.GithubOrganization.Team != "" {
				ga.Team = pulumi.StringPtr(v.GithubOrganization.Team)
			}
			e.GithubOrganization = ga
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Gsuite:
			e.Gsuite = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeGsuiteArgs{Email: pulumi.String(v.Gsuite.Email), IdentityProviderId: pulumi.String(v.Gsuite.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Okta:
			e.Okta = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeOktaArgs{Name: pulumi.String(v.Okta.Name), IdentityProviderId: pulumi.String(v.Okta.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Saml:
			e.Saml = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeSamlArgs{AttributeName: pulumi.String(v.Saml.AttributeName), AttributeValue: pulumi.String(v.Saml.AttributeValue), IdentityProviderId: pulumi.String(v.Saml.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Oidc:
			e.Oidc = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeOidcArgs{ClaimName: pulumi.String(v.Oidc.ClaimName), ClaimValue: pulumi.String(v.Oidc.ClaimValue), IdentityProviderId: pulumi.String(v.Oidc.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AuthContext:
			e.AuthContext = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeAuthContextArgs{Id: pulumi.String(v.AuthContext.Id), AcId: pulumi.String(v.AuthContext.AcId), IdentityProviderId: pulumi.String(v.AuthContext.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AuthMethod:
			e.AuthMethod = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeAuthMethodArgs{AuthMethod: pulumi.String(v.AuthMethod.AuthMethod)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_CommonName:
			e.CommonName = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeCommonNameArgs{CommonName: pulumi.String(v.CommonName.CommonName)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Geo:
			e.Geo = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeGeoArgs{CountryCode: pulumi.String(v.Geo.CountryCode)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_DevicePosture:
			posture := &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeDevicePostureArgs{IntegrationUid: pulumi.String(v.DevicePosture.IntegrationUid.GetValue())}
			if v.DevicePosture.AccountId != "" {
				posture.AccountId = pulumi.String(v.DevicePosture.AccountId)
			}
			e.DevicePosture = posture
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_ExternalEvaluation:
			e.ExternalEvaluation = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeExternalEvaluationArgs{EvaluateUrl: pulumi.String(v.ExternalEvaluation.EvaluateUrl), KeysUrl: pulumi.String(v.ExternalEvaluation.KeysUrl)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_LoginMethod:
			e.LoginMethod = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeLoginMethodArgs{Id: pulumi.String(v.LoginMethod.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_ServiceToken:
			e.ServiceToken = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeServiceTokenArgs{TokenId: pulumi.String(v.ServiceToken.TokenId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AnyValidServiceToken:
			e.AnyValidServiceToken = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeAnyValidServiceTokenArgs{}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_LinkedAppToken:
			e.LinkedAppToken = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeLinkedAppTokenArgs{AppUid: pulumi.String(v.LinkedAppToken.AppUid.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_UserRiskScore:
			e.UserRiskScore = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeUserRiskScoreArgs{UserRiskScores: riskLevels(v.UserRiskScore.UserRiskScore)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_CloudflareAccountMember:
			member := &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeCloudflareAccountMemberArgs{}
			if v.CloudflareAccountMember.AccountId != "" {
				member.AccountId = pulumi.String(v.CloudflareAccountMember.AccountId)
			}
			e.CloudflareAccountMember = member
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_ServiceTokenTag:
			e.ServiceTokenTag = &zerotrustaccessgroup.ZeroTrustAccessGroupExcludeServiceTokenTagArgs{Key: pulumi.String(v.ServiceTokenTag.Key), Value: pulumi.String(v.ServiceTokenTag.Value)}
		default:
			continue
		}
		out = append(out, e)
	}
	return out
}

// groupRequires maps the access rules onto the provider's require array.
func groupRequires(rules []*cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule) zerotrustaccessgroup.ZeroTrustAccessGroupRequireArray {
	out := zerotrustaccessgroup.ZeroTrustAccessGroupRequireArray{}
	for _, r := range rules {
		e := &zerotrustaccessgroup.ZeroTrustAccessGroupRequireArgs{}
		switch v := r.Rule.(type) {
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Email:
			e.Email = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireEmailArgs{Email: pulumi.String(v.Email.Email)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_EmailDomain:
			e.EmailDomain = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireEmailDomainArgs{Domain: pulumi.String(v.EmailDomain.Domain)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_EmailList:
			e.EmailList = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireEmailListArgs{Id: pulumi.String(v.EmailList.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Everyone:
			e.Everyone = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireEveryoneArgs{}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Ip:
			e.Ip = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireIpArgs{Ip: pulumi.String(v.Ip.Ip)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_IpList:
			e.IpList = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireIpListArgs{Id: pulumi.String(v.IpList.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Certificate:
			e.Certificate = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireCertificateArgs{}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Group:
			e.Group = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireGroupArgs{Id: pulumi.String(v.Group.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AzureAd:
			e.AzureAd = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireAzureAdArgs{Id: pulumi.String(v.AzureAd.Id), IdentityProviderId: pulumi.String(v.AzureAd.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_GithubOrganization:
			ga := &zerotrustaccessgroup.ZeroTrustAccessGroupRequireGithubOrganizationArgs{IdentityProviderId: pulumi.String(v.GithubOrganization.IdentityProviderId.GetValue()), Name: pulumi.String(v.GithubOrganization.Name)}
			if v.GithubOrganization.Team != "" {
				ga.Team = pulumi.StringPtr(v.GithubOrganization.Team)
			}
			e.GithubOrganization = ga
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Gsuite:
			e.Gsuite = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireGsuiteArgs{Email: pulumi.String(v.Gsuite.Email), IdentityProviderId: pulumi.String(v.Gsuite.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Okta:
			e.Okta = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireOktaArgs{Name: pulumi.String(v.Okta.Name), IdentityProviderId: pulumi.String(v.Okta.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Saml:
			e.Saml = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireSamlArgs{AttributeName: pulumi.String(v.Saml.AttributeName), AttributeValue: pulumi.String(v.Saml.AttributeValue), IdentityProviderId: pulumi.String(v.Saml.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Oidc:
			e.Oidc = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireOidcArgs{ClaimName: pulumi.String(v.Oidc.ClaimName), ClaimValue: pulumi.String(v.Oidc.ClaimValue), IdentityProviderId: pulumi.String(v.Oidc.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AuthContext:
			e.AuthContext = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireAuthContextArgs{Id: pulumi.String(v.AuthContext.Id), AcId: pulumi.String(v.AuthContext.AcId), IdentityProviderId: pulumi.String(v.AuthContext.IdentityProviderId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AuthMethod:
			e.AuthMethod = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireAuthMethodArgs{AuthMethod: pulumi.String(v.AuthMethod.AuthMethod)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_CommonName:
			e.CommonName = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireCommonNameArgs{CommonName: pulumi.String(v.CommonName.CommonName)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_Geo:
			e.Geo = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireGeoArgs{CountryCode: pulumi.String(v.Geo.CountryCode)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_DevicePosture:
			posture := &zerotrustaccessgroup.ZeroTrustAccessGroupRequireDevicePostureArgs{IntegrationUid: pulumi.String(v.DevicePosture.IntegrationUid.GetValue())}
			if v.DevicePosture.AccountId != "" {
				posture.AccountId = pulumi.String(v.DevicePosture.AccountId)
			}
			e.DevicePosture = posture
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_ExternalEvaluation:
			e.ExternalEvaluation = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireExternalEvaluationArgs{EvaluateUrl: pulumi.String(v.ExternalEvaluation.EvaluateUrl), KeysUrl: pulumi.String(v.ExternalEvaluation.KeysUrl)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_LoginMethod:
			e.LoginMethod = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireLoginMethodArgs{Id: pulumi.String(v.LoginMethod.Id.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_ServiceToken:
			e.ServiceToken = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireServiceTokenArgs{TokenId: pulumi.String(v.ServiceToken.TokenId.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_AnyValidServiceToken:
			e.AnyValidServiceToken = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireAnyValidServiceTokenArgs{}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_LinkedAppToken:
			e.LinkedAppToken = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireLinkedAppTokenArgs{AppUid: pulumi.String(v.LinkedAppToken.AppUid.GetValue())}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_UserRiskScore:
			e.UserRiskScore = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireUserRiskScoreArgs{UserRiskScores: riskLevels(v.UserRiskScore.UserRiskScore)}
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_CloudflareAccountMember:
			member := &zerotrustaccessgroup.ZeroTrustAccessGroupRequireCloudflareAccountMemberArgs{}
			if v.CloudflareAccountMember.AccountId != "" {
				member.AccountId = pulumi.String(v.CloudflareAccountMember.AccountId)
			}
			e.CloudflareAccountMember = member
		case *cloudflarezerotrustaccessgroupv1alpha1.CloudflareAccessRule_ServiceTokenTag:
			e.ServiceTokenTag = &zerotrustaccessgroup.ZeroTrustAccessGroupRequireServiceTokenTagArgs{Key: pulumi.String(v.ServiceTokenTag.Key), Value: pulumi.String(v.ServiceTokenTag.Value)}
		default:
			continue
		}
		out = append(out, e)
	}
	return out
}
