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
	// operation error Organizations: CreateOrganizationalUnit, https response error StatusCode: 400, RequestID: 5, AccessDeniedException: You don't have permissions to access this resource.
	// Some services (AWS Organizations among them) refuse without naming the
	// action. The SDK's frame still names the service and the operation. STS
	// is left out: a refused credential exchange is a trust fault, never a
	// missing permission.
	awsAccessDeniedPattern = regexp.MustCompile(`operation error ([\w ]+): (\w+), https response error StatusCode: 4\d\d, RequestID: [\w-]+, (?:api error )?AccessDenied(?:Exception)?: [^\n]{0,160}`)

	// Permission 'aiplatform.pipelineJobs.create' denied on resource ...
	// Permission 'firebasestorage.googleapis.com/defaultBucket.create' denied on resource ...
	// IAM permission 'iam.serviceAccounts.actAs' on 'projects/-/serviceAccounts/x' denied
	// reason = IAM_PERMISSION_DENIED ... metadata = map[permission:cloudkms.cryptoKeyVersions.useToDecrypt]
	gcpPermissionDeniedPattern = regexp.MustCompile(`(?:IAM )?[Pp]ermission '((?:[\w-]+\.googleapis\.com/)?[\w.]+)'(?: on '([^']+)')? denied(?: on resource '([^']+)')?`)
	gcpIamPermissionDeniedMeta = regexp.MustCompile(`IAM_PERMISSION_DENIED.{0,300}?permission:((?:[\w-]+\.googleapis\.com/)?[\w.]+)`)
	// Error 403: User not authorized to perform this action. Details: [ { "@type": "type.googleapis.com/google.rpc.ErrorInfo", "domain": "iam.googleapis.com", "metadata": { "permission": "pubsub.schemas.get", "resource": "projects/1/schemas/s" }, "reason": "IAM_PERMISSION_DENIED" } ]
	// The JSON form of the same ErrorInfo names the permission before the
	// reason, so the plain-text pattern above never reaches it.
	gcpErrorInfoPermissionDenied = regexp.MustCompile(`"permission":\s*"((?:[\w-]+\.googleapis\.com/)?[\w.]+)"(?:,\s*"resource":\s*"([^"]+)")?[^{}]*\}\s*,\s*"reason":\s*"IAM_PERMISSION_DENIED"`)
	// Error 403: Caller does not have the required IAM permission(s) to access the BigQuery source: bq://p.d.t.
	gcpCallerNoPermissionPattern = regexp.MustCompile(`The caller does not have permission|Caller does not have the required IAM permission\(s\)`)
	// Error 403: The principal (user or service account) lacks IAM permission "cloudtasks.queues.create" for the resource "projects/p/locations/l" (or the resource may not exist).
	gcpLacksPermissionPattern = regexp.MustCompile(`lacks IAM permission "((?:[\w-]+\.googleapis\.com/)?[\w.]+)"(?: for the resource "([^"]+)")?`)
	// Some APIs name a permission by its service host; IAM grants
	// firebasestorage.googleapis.com/defaultBucket.create as
	// firebasestorage.defaultBucket.create.
	gcpServiceHostPermission = regexp.MustCompile(`^([\w-]+)\.googleapis\.com/([\w.]+)$`)

	// AuthorizationFailed: The client 'x' with object id 'y' does not have authorization to perform action 'Microsoft.Storage/storageAccounts/write' over scope '/subscriptions/...' or the scope is invalid.
	azureAuthorizationPattern = regexp.MustCompile(`does not have authorization to perform action '([^']+)'(?: over scope '([^']+)')?`)
	// LinkedAuthorizationFailed: The client 'x' with object id 'y' has permission to perform action 'Microsoft.Compute/snapshots/write' on scope '...'; however, it does not have permission to perform action(s) 'Microsoft.Compute/disks/beginGetAccess/action' on the linked scope(s) '/subscriptions/.../disks/d' (respectively) or the linked scope(s) are invalid.
	// Several actions and scopes come comma-separated, paired in order.
	azureLinkedAuthorizationPattern = regexp.MustCompile(`does not have permission to perform action\(s\) '([^']+)' on the linked scope\(s\) '([^']+)'`)
	// Unable to verify access to resource /subscriptions/.../storageAccounts/x. Please try again in a few minutes.
	// Event Grid (and others) answer a missing read on a linked resource with
	// this 500, naming the resource but no permission.
	azureUnverifiedAccessPattern = regexp.MustCompile(`Unable to verify access to resource '?(\S+?)'?\.?\s+Please try again`)
	azurePolicyPattern           = regexp.MustCompile(`RequestDisallowedByPolicy\W.{0,200}?(?:disallowed by policy|Policy identifiers?)`)

	// Authentication error (10000)
	// Unauthorized to access requested resource (9109)
	// 403 request is not authorized (the rulesets API, when the token lacks
	// the phase's permission group)
	cloudflareAuthPattern = regexp.MustCompile(`Authentication error \(10000\)|10000 Authentication error|"code":\s?10000|Unauthorized to access requested resource|\(9109\)|"code":\s?9109|\b403 Forbidden\b[\s\S]{0,200}?"?request is not authorized`)

	// 403 You are not authorized to perform this operation
	// 403 (request "<request id>") You are not authorized to perform this operation
	// godo puts the request id, when the API sent one, between the status and
	// the message.
	// 403 (request "<id>") insufficient permissions to perform this operation. Following additional permisisions are needed droplet:read
	// ("permisisions" is DigitalOcean's own spelling.)
	digitalOceanAdditionalScopesPattern = regexp.MustCompile(`(?i)\b403\b[^\n]*?additional \w+ are needed:?\s+([a-z_]+:[a-z_]+(?:[ ,]+(?:and )?[a-z_]+:[a-z_]+)*)`)
	// 403 (request "<id>") user must have domain:read and domain:update scopes to create Lets encrypt certificate
	digitalOceanMustHaveScopesPattern = regexp.MustCompile(`(?i)\b403\b[^\n]*?must have ([a-z_]+:[a-z_]+(?:[ ,]+(?:and )?[a-z_]+:[a-z_]+)*) scopes?`)
	// 403 (request "<id>") you do not have the required permissions to assign these resources
	digitalOceanRequiredPermissionsPattern = regexp.MustCompile(`(?i)\b403\b[^\n]{0,80}do not have the required permissions`)
	digitalOceanForbiddenPattern           = regexp.MustCompile(`(?i)\b403\b(?: \(request "[^"\n]*"\))?[^\n]{0,40}you are not authorized`)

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
	if m := awsAccessDeniedPattern.FindStringSubmatch(text); m != nil && m[1] != "STS" {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "aws", Kind: RefusalUnnamed}, "AWS", m[0])
	}
	return nil
}

// GcpRefusedPermissions returns the IAM permissions Google's refusals in an
// error or engine output name, in the order they appear and once each, in
// the spelling IAM grants them (a service-host form is normalised). The
// credential-exchange permissions are included; nil when none is named.
func GcpRefusedPermissions(output string) []string {
	var permissions []string
	seen := map[string]bool{}
	for _, r := range gcpRefusals(collapse(output)) {
		if !seen[r.permission] {
			seen[r.permission] = true
			permissions = append(permissions, r.permission)
		}
	}
	return permissions
}

type gcpRefusal struct{ permission, resource, raw string }

// gcpRefusals reads every refusal that names a permission: the quoted
// wordings first, then the structured reason. A refusal Google says it made
// to the service's own account (a service agent reading a secret on the
// caller's behalf) is not the caller's, so it is left out: the fix is a
// grant to that service account, never a line in the kind's manifest.
func gcpRefusals(text string) []gcpRefusal {
	var refusals []gcpRefusal
	for _, loc := range gcpPermissionDeniedPattern.FindAllStringSubmatchIndex(text, -1) {
		if gcpServiceAgentDenial(text, loc[0], loc[1]) {
			continue
		}
		m := submatches(text, loc)
		resource := m[2]
		if resource == "" {
			// "denied on resource '…'": where the call was, which tells a
			// project's grant from an organization's.
			resource = m[3]
		}
		refusals = append(refusals, gcpRefusal{permission: gcpIamPermission(m[1]), resource: resource, raw: m[0]})
	}
	for _, m := range gcpIamPermissionDeniedMeta.FindAllStringSubmatch(text, -1) {
		refusals = append(refusals, gcpRefusal{permission: gcpIamPermission(m[1]), raw: m[0]})
	}
	for _, m := range gcpErrorInfoPermissionDenied.FindAllStringSubmatch(text, -1) {
		refusals = append(refusals, gcpRefusal{permission: gcpIamPermission(m[1]), resource: m[2], raw: m[0]})
	}
	for _, m := range gcpLacksPermissionPattern.FindAllStringSubmatch(text, -1) {
		refusals = append(refusals, gcpRefusal{permission: gcpIamPermission(m[1]), resource: m[2], raw: m[0]})
	}
	return refusals
}

func gcpIamPermission(named string) string {
	if m := gcpServiceHostPermission.FindStringSubmatch(named); m != nil {
		return m[1] + "." + m[2]
	}
	return named
}

func explainGcpRefusal(text string) *Failure {
	for _, r := range gcpRefusals(text) {
		if !isCredentialExchange(r.permission) {
			return CloudPermissionRefused(&CloudRefusal{Cloud: "gcp", Permission: r.permission, Resource: r.resource, Kind: RefusalPlain}, "Google Cloud", r.raw)
		}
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
	if m := azureLinkedAuthorizationPattern.FindStringSubmatch(text); m != nil {
		permission, scope := azureLinkedRefusal(m[1], m[2])
		return CloudPermissionRefused(&CloudRefusal{Cloud: "azure", Permission: permission, Resource: scope, Kind: RefusalPlain}, "Azure", m[0])
	}
	if m := azureUnverifiedAccessPattern.FindStringSubmatch(text); m != nil {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "azure", Resource: m[1], Kind: RefusalUnnamed}, "Azure", m[0])
	}
	return nil
}

// azureLinkedRefusal reads the first refused action of a linked-scope
// refusal and the linked scope it pairs with. A bare action ('/read') is on
// the linked scope itself, so the scope's resource type is put before it.
func azureLinkedRefusal(actions, scopes string) (permission, scope string) {
	action := strings.TrimSpace(strings.Split(actions, ",")[0])
	scope = strings.TrimSpace(strings.Split(scopes, ",")[0])
	if strings.HasPrefix(action, "/") {
		if resourceType := azureScopeResourceType(scope); resourceType != "" {
			action = resourceType + action
		}
	}
	return action, scope
}

// azureScopeResourceType names the resource type of an Azure scope:
// Microsoft.Resources/subscriptions/resourceGroups for a resource group,
// Microsoft.Network/firewallPolicies/ruleCollectionGroups for a child
// resource. The last provider segment wins, as an extension resource sits
// under another resource's scope.
func azureScopeResourceType(scope string) string {
	parts := strings.Split(strings.Trim(scope, "/"), "/")
	for i := len(parts) - 2; i >= 0; i-- {
		if !strings.EqualFold(parts[i], "providers") {
			continue
		}
		rest := parts[i+1:]
		if len(rest) < 2 {
			return ""
		}
		resourceType := rest[0]
		for j := 1; j < len(rest); j += 2 {
			resourceType += "/" + rest[j]
		}
		return resourceType
	}
	switch {
	case len(parts) == 4 && strings.EqualFold(parts[0], "subscriptions") && strings.EqualFold(parts[2], "resourceGroups"):
		return "Microsoft.Resources/subscriptions/resourceGroups"
	case len(parts) == 2 && strings.EqualFold(parts[0], "subscriptions"):
		return "Microsoft.Resources/subscriptions"
	}
	return ""
}

func explainCloudflareRefusal(text string) *Failure {
	if raw := cloudflareAuthPattern.FindString(text); raw != "" {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "cloudflare", Kind: RefusalUnnamed}, "Cloudflare", raw)
	}
	return nil
}

func explainDigitalOceanRefusal(text string) *Failure {
	for _, pattern := range []*regexp.Regexp{digitalOceanAdditionalScopesPattern, digitalOceanMustHaveScopesPattern} {
		if m := pattern.FindStringSubmatch(text); m != nil {
			// The first scope named; the raw text carries the rest.
			scope := regexp.MustCompile(`[a-z_]+:[a-z_]+`).FindString(m[1])
			return CloudPermissionRefused(&CloudRefusal{Cloud: "digitalocean", Permission: scope, Kind: RefusalPlain}, "DigitalOcean", m[0])
		}
	}
	if raw := digitalOceanRequiredPermissionsPattern.FindString(text); raw != "" {
		return CloudPermissionRefused(&CloudRefusal{Cloud: "digitalocean", Kind: RefusalUnnamed}, "DigitalOcean", raw)
	}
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

// gcpServiceAgentWording is how Google says a refusal was made to the
// service's own account rather than to the caller: Datastream's
// "Datastream service account doesn't have the required permissions" with
// reason PASSWORD_SECRET_ACCESS_DENIED, and the generic "service agent".
var gcpServiceAgentWording = regexp.MustCompile(`(?i)service account doesn't have the required permissions|service agent|_SECRET_ACCESS_DENIED"`)

// gcpServiceAgentDenial reports whether the refusal at text[start:end] sits
// inside an error Google says it made to the service's own account. It reads
// only the error around the match (the surrounding few hundred characters),
// so a caller refusal elsewhere in the same output is still read.
func gcpServiceAgentDenial(text string, start, end int) bool {
	from, to := start-600, end+600
	if from < 0 {
		from = 0
	}
	if to > len(text) {
		to = len(text)
	}
	return gcpServiceAgentWording.MatchString(text[from:to])
}

// submatches turns a FindAllStringSubmatchIndex entry into its strings; an
// unmatched optional group reads "".
func submatches(text string, loc []int) []string {
	out := make([]string, len(loc)/2)
	for i := range out {
		if loc[2*i] >= 0 {
			out[i] = text[loc[2*i]:loc[2*i+1]]
		}
	}
	return out
}
