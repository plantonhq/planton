package failure

import (
	"fmt"
	"regexp"
	"strings"
)

// CloudRefusal is the structured half of a cloud refusing a deploy's call for
// want of a permission. Explain fills it beside the three-part text, and the
// runner carries it onto the infra job, where the control plane decides whose
// refusal it is: a gap in the kind's permission list, the connection's grant,
// or the customer's own policy.
type CloudRefusal struct {
	// Cloud is the provider that refused: aws, gcp, azure, cloudflare,
	// digitalocean, auth0 or kubernetes.
	Cloud string
	// Permission is the action, permission, scope or verb the cloud named,
	// in its own spelling; empty when the cloud named none.
	Permission string
	Kind       RefusalKind
	// Resource is what the call was on, when the cloud named it.
	Resource string
}

// RefusalKind says what refused the call.
type RefusalKind string

const (
	// RefusalPlain: the identity does not hold the permission.
	RefusalPlain RefusalKind = "plain"
	// RefusalExplicitDeny: an explicit deny (an AWS service control policy,
	// permissions boundary or deny statement) refused it whatever the
	// identity holds.
	RefusalExplicitDeny RefusalKind = "explicit_deny"
	// RefusalPolicy: a governance policy of the account (Azure Policy)
	// refused the request itself.
	RefusalPolicy RefusalKind = "policy"
	// RefusalUnnamed: the cloud refused without naming the permission.
	RefusalUnnamed RefusalKind = "unnamed"
)

// signatureCloudRefusal is the fragment of every cloud refusal's observation
// Explain looks for before speaking.
const signatureCloudRefusal = "refused a call the deploy made"

// CloudPermissionRefused: a cloud refused a call the deploy made with the
// connection's identity. The Meaning names the three places a missing
// permission can come from; the platform tells them apart on the job, where
// it knows the kind's list and the connection's grant.
func CloudPermissionRefused(r *CloudRefusal, cloudName, raw string) *Failure {
	what := "a permission it did not name"
	if r.Permission != "" {
		what = r.Permission
	}
	on := ""
	if r.Resource != "" {
		on = " on " + r.Resource
	}
	observed := fmt.Sprintf("%s %s: the identity was refused %s%s (%s answered: %s)", cloudName, signatureCloudRefusal, what, on, cloudName, raw)
	switch r.Kind {
	case RefusalExplicitDeny:
		return &Failure{Observed: observed, Refusal: r,
			Meaning:  fmt.Sprintf("an explicit deny in the account (a service control policy, a permissions boundary or a deny statement) refuses %s whatever the identity is granted", what),
			NextStep: fmt.Sprintf("ask whoever owns the account's policies to allow %s for this identity; granting it to the identity alone changes nothing", what)}
	case RefusalPolicy:
		return &Failure{Observed: observed, Refusal: r,
			Meaning:  "a policy assigned in the account refuses this request itself, whatever the identity holds",
			NextStep: "read the policy the refusal names and ask whoever assigns policies in the account to exempt the resource, or change the manifest so the request complies"}
	case RefusalUnnamed:
		return &Failure{Observed: observed, Refusal: r,
			Meaning:  "the identity the connection deploys as lacks a permission this call needs, but the cloud did not say which",
			NextStep: "compare the kind's iac/permissions.yaml with what the connection's identity holds (Verify on the connection reports both); if every listed permission is held, the list misses one: report it to Planton with the job's id"}
	}
	return &Failure{Observed: observed, Refusal: r,
		Meaning:  fmt.Sprintf("the identity the connection deploys as does not hold %s: either the kind's permission list (its iac/permissions.yaml) misses it, or this connection's grant does not give it", what),
		NextStep: fmt.Sprintf("if the kind's iac/permissions.yaml lists %s, update the connection's grant and run its setup again; if it does not, the list has a gap: report it to Planton with the job's id", what)}
}

var (
	// User: arn:aws:sts::1:assumed-role/planton/x is not authorized to perform: rds:AddTagsToResource on resource: arn:aws:rds:... because no identity-based policy allows the rds:AddTagsToResource action
	// ... is not authorized to perform: s3:PutBucketPolicy on resource: "arn:aws:s3:::b" with an explicit deny in a service control policy
	awsNotAuthorizedPattern = regexp.MustCompile(`is not authorized to perform: ([\w-]+:[\w*]+)(?: on resource: "?([^\s"]+)"?)?(.{0,120})`)
	awsUnauthorizedPattern  = regexp.MustCompile(`UnauthorizedOperation: You are not authorized to perform this operation`)

	// Permission 'aiplatform.pipelineJobs.create' denied on resource ...
	// IAM permission 'iam.serviceAccounts.actAs' on 'projects/-/serviceAccounts/x' denied
	// reason = IAM_PERMISSION_DENIED ... metadata = map[permission:cloudkms.cryptoKeyVersions.useToDecrypt]
	gcpPermissionDeniedPattern   = regexp.MustCompile(`(?:IAM )?[Pp]ermission '([\w.]+)'(?: on '([^']+)')? denied`)
	gcpIamPermissionDeniedMeta   = regexp.MustCompile(`IAM_PERMISSION_DENIED.{0,300}?permission:([\w.]+)`)
	gcpCallerNoPermissionPattern = regexp.MustCompile(`The caller does not have permission`)

	// AuthorizationFailed: The client 'x' with object id 'y' does not have authorization to perform action 'Microsoft.Storage/storageAccounts/write' over scope '/subscriptions/...' or the scope is invalid.
	azureAuthorizationPattern = regexp.MustCompile(`does not have authorization to perform action '([^']+)'(?: over scope '([^']+)')?`)
	azurePolicyPattern        = regexp.MustCompile(`RequestDisallowedByPolicy\W.{0,200}?(?:disallowed by policy|Policy identifiers?)`)

	// Authentication error (10000)
	cloudflareAuthPattern = regexp.MustCompile(`Authentication error \(10000\)|10000 Authentication error|"code":\s?10000`)

	// 403 You are not authorized to perform this operation
	digitalOceanForbiddenPattern = regexp.MustCompile(`(?i)\b403\b[^\n]{0,40}not authorized`)

	// 403 Forbidden: Insufficient scope, expected any of: create:client_grants
	auth0InsufficientScopePattern = regexp.MustCompile(`Insufficient scope, expected any of: ([\w:]+)`)
)

// credentialExchangePermissions are permissions whose refusal is the
// connection's sign-in failing, never a deploy call: the runner reads those
// as trust faults (a keyless trust or an impersonation grant that is
// missing), not as a gap in a kind's list.
var credentialExchangePermissions = []string{
	"sts:AssumeRole", "sts:AssumeRoleWithWebIdentity", "sts:GetCallerIdentity",
	"iam.serviceAccounts.getAccessToken", "iam.serviceAccounts.getOpenIdToken",
}

func isCredentialExchange(permission string) bool {
	for _, p := range credentialExchangePermissions {
		if permission == p {
			return true
		}
	}
	return false
}

func explainAwsRefusal(text string) *Failure {
	if m := awsNotAuthorizedPattern.FindStringSubmatch(text); m != nil {
		if isCredentialExchange(m[1]) {
			return nil
		}
		kind := RefusalPlain
		if strings.Contains(m[3], "explicit deny") {
			kind = RefusalExplicitDeny
		}
		return CloudPermissionRefused(&CloudRefusal{Cloud: "aws", Permission: m[1], Resource: m[2], Kind: kind}, "AWS", m[0])
	}
	if raw := awsUnauthorizedPattern.FindString(text); raw != "" {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "aws", Kind: RefusalUnnamed}, "AWS", raw)
	}
	return nil
}

func explainGcpRefusal(text string) *Failure {
	if m := gcpPermissionDeniedPattern.FindStringSubmatch(text); m != nil && !isCredentialExchange(m[1]) {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "gcp", Permission: m[1], Resource: m[2], Kind: RefusalPlain}, "Google Cloud", m[0])
	}
	if m := gcpIamPermissionDeniedMeta.FindStringSubmatch(text); m != nil && !isCredentialExchange(m[1]) {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "gcp", Permission: m[1], Kind: RefusalPlain}, "Google Cloud", m[0])
	}
	if raw := gcpCallerNoPermissionPattern.FindString(text); raw != "" {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "gcp", Kind: RefusalUnnamed}, "Google Cloud", raw)
	}
	return nil
}

func explainAzureRefusal(text string) *Failure {
	if raw := azurePolicyPattern.FindString(text); raw != "" {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "azure", Kind: RefusalPolicy}, "Azure", raw)
	}
	if m := azureAuthorizationPattern.FindStringSubmatch(text); m != nil {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "azure", Permission: m[1], Resource: m[2], Kind: RefusalPlain}, "Azure", m[0])
	}
	return nil
}

func explainCloudflareRefusal(text string) *Failure {
	if raw := cloudflareAuthPattern.FindString(text); raw != "" {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "cloudflare", Kind: RefusalUnnamed}, "Cloudflare", raw)
	}
	return nil
}

func explainDigitalOceanRefusal(text string) *Failure {
	if raw := digitalOceanForbiddenPattern.FindString(text); raw != "" {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "digitalocean", Kind: RefusalUnnamed}, "DigitalOcean", raw)
	}
	return nil
}

func explainAuth0Refusal(text string) *Failure {
	if m := auth0InsufficientScopePattern.FindStringSubmatch(text); m != nil {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "auth0", Permission: m[1], Kind: RefusalPlain}, "Auth0", m[0])
	}
	return nil
}
