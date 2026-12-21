package failure

import "testing"

// Each case is a refusal text the repository records from a real run (the
// manifests' notes, the e2e README, the platform's provider-reason tests),
// framed as the engines print it.
func TestCloudRefusalsNameThePermissionAndItsKind(t *testing.T) {
	cases := []struct {
		name, output      string
		cloud, permission string
		kind              RefusalKind
		resource          string
	}{
		{
			name:   "aws, a missing action",
			output: "Error: creating RDS DB Instance (db1): operation error RDS: CreateDBInstance, https response error StatusCode: 403, RequestID: 1, api error AccessDenied: User: arn:aws:sts::123:assumed-role/planton/x is not authorized to perform: rds:AddTagsToResource on resource: arn:aws:rds:us-east-1:123:db:db1 because no identity-based policy allows the rds:AddTagsToResource action",
			cloud:  "aws", permission: "rds:AddTagsToResource", kind: RefusalPlain, resource: "arn:aws:rds:us-east-1:123:db:db1",
		},
		{
			name:   "aws, an explicit deny",
			output: "api error AccessDenied: User: arn:aws:sts::123:assumed-role/planton/x is not authorized to perform: s3:PutBucketPolicy on resource: \"arn:aws:s3:::b\" with an explicit deny in a service control policy",
			cloud:  "aws", permission: "s3:PutBucketPolicy", kind: RefusalExplicitDeny, resource: "arn:aws:s3:::b",
		},
		{
			name:   "aws, an encoded EC2 refusal",
			output: "api error UnauthorizedOperation: You are not authorized to perform this operation. Encoded authorization failure message: abc",
			cloud:  "aws", kind: RefusalUnnamed,
		},
		{
			name:   "gcp, a named permission",
			output: "Error: Error creating PipelineJob: googleapi: Error 403: Permission 'aiplatform.pipelineJobs.create' denied on resource '//aiplatform.googleapis.com/projects/p/locations/us-central1' (or it may not exist).",
			cloud:  "gcp", permission: "aiplatform.pipelineJobs.create", kind: RefusalPlain,
		},
		{
			name:   "gcp, an IAM permission on a resource",
			output: "googleapi: Error 403: IAM permission 'iam.serviceAccounts.actAs' on 'projects/-/serviceAccounts/run@p.iam.gserviceaccount.com' denied",
			cloud:  "gcp", permission: "iam.serviceAccounts.actAs", kind: RefusalPlain, resource: "projects/-/serviceAccounts/run@p.iam.gserviceaccount.com",
		},
		{
			name:   "gcp, the structured reason",
			output: "rpc error: code = PermissionDenied desc = error details: reason = IAM_PERMISSION_DENIED domain = cloudkms.googleapis.com metadata = map[permission:cloudkms.cryptoKeyVersions.useToDecrypt]",
			cloud:  "gcp", permission: "cloudkms.cryptoKeyVersions.useToDecrypt", kind: RefusalPlain,
		},
		{
			name:   "gcp, a bare refusal",
			output: "googleapi: Error 403: The caller does not have permission, forbidden",
			cloud:  "gcp", kind: RefusalUnnamed,
		},
		{
			name:   "azure, a missing action",
			output: "AuthorizationFailed: The client 'abc' with object id 'abc' does not have authorization to perform action 'Microsoft.ContainerRegistry/registries/write' over scope '/subscriptions/s/resourceGroups/rg/providers/Microsoft.ContainerRegistry/registries/r' or the scope is invalid.",
			cloud:  "azure", permission: "Microsoft.ContainerRegistry/registries/write", kind: RefusalPlain,
			resource: "/subscriptions/s/resourceGroups/rg/providers/Microsoft.ContainerRegistry/registries/r",
		},
		{
			name:   "azure, a policy",
			output: "RequestDisallowedByPolicy: Resource 'st1' was disallowed by policy. Policy identifiers: '[{\"policyAssignment\":{\"name\":\"deny-public\"}}]'.",
			cloud:  "azure", kind: RefusalPolicy,
		},
		{
			name:   "cloudflare",
			output: "Error: failed to enable email routing: Authentication error (10000)",
			cloud:  "cloudflare", kind: RefusalUnnamed,
		},
		{
			name:   "digitalocean",
			output: "Error: Error creating uptime check: POST https://api.digitalocean.com/v2/uptime/checks: 403 You are not authorized to perform this operation",
			cloud:  "digitalocean", kind: RefusalUnnamed,
		},
		{
			name:   "auth0",
			output: "Error: 403 Forbidden: Insufficient scope, expected any of: create:client_grants",
			cloud:  "auth0", permission: "create:client_grants", kind: RefusalPlain,
		},
		{
			name:   "kubernetes",
			output: `pods "x" is forbidden: User "system:serviceaccount:a:b" cannot create resource "pods" in API group "" in the namespace "ns"`,
			cloud:  "kubernetes", permission: "/pods:create", kind: RefusalPlain,
		},
		{
			// The API server's own text for a chart whose ClusterRole grants
			// more than the installer holds.
			name:   "kubernetes escalation on a cluster role",
			output: `Error: clusterroles.rbac.authorization.k8s.io "cert-manager-controller-issuers" is forbidden: user "system:serviceaccount:planton-e2e-identities:lane-kubernetescertmanager-terraform-a1" (groups=["system:serviceaccounts" "system:serviceaccounts:planton-e2e-identities" "system:authenticated"]) is attempting to grant RBAC permissions not currently held: {APIGroups:["cert-manager.io"], Resources:["issuers"], Verbs:["update"]}`,
			cloud:  "kubernetes", permission: "rbac.authorization.k8s.io/clusterroles:escalate", kind: RefusalPlain,
		},
		{
			name:   "kubernetes escalation on a role binding",
			output: `rolebindings.rbac.authorization.k8s.io "keda-operator" is forbidden: user "system:serviceaccount:a:b" (groups=["system:serviceaccounts" "system:authenticated"]) is attempting to grant RBAC permissions not currently held: {APIGroups:["coordination.k8s.io"], Resources:["leases"], Verbs:["get" "update"]}`,
			cloud:  "kubernetes", permission: "rbac.authorization.k8s.io/roles:bind", kind: RefusalPlain,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			failures := Explain(tc.output)
			if len(failures) != 1 || failures[0].Refusal == nil {
				t.Fatalf("got %d failures, want one cloud refusal: %+v", len(failures), failures)
			}
			r := failures[0].Refusal
			if r.Cloud != tc.cloud || r.Permission != tc.permission || r.Kind != tc.kind || r.Resource != tc.resource {
				t.Fatalf("got %+v, want cloud %s permission %q kind %s resource %q", r, tc.cloud, tc.permission, tc.kind, tc.resource)
			}
		})
	}
}

// A refusal of the connection's own sign-in is a trust fault the runner
// reports on its own; it is never read as a missing deploy permission.
func TestCredentialExchangeRefusalsAreNotDeployRefusals(t *testing.T) {
	for _, output := range []string{
		"operation error STS: AssumeRoleWithWebIdentity, api error AccessDenied: Not authorized to perform sts:AssumeRoleWithWebIdentity",
		"User: arn:aws:sts::1:assumed-role/a/b is not authorized to perform: sts:AssumeRole on resource: arn:aws:iam::1:role/planton",
		"googleapi: Error 403: Permission 'iam.serviceAccounts.getAccessToken' denied on resource (or it may not exist).",
		"AADSTS700213: No matching federated identity record found for presented assertion subject",
	} {
		for _, f := range Explain(output) {
			if f.Refusal != nil {
				t.Fatalf("%q read as a deploy refusal: %+v", output, f.Refusal)
			}
		}
	}
}

func TestARefusalExplanationIsNotRepeated(t *testing.T) {
	first := Explain("is not authorized to perform: rds:CreateDBInstance on resource: arn:aws:rds:x because no identity-based policy allows it")
	if len(first) != 1 {
		t.Fatalf("got %d", len(first))
	}
	if again := Explain(first[0].Error()); len(again) != 0 {
		t.Fatalf("an output that already carries the explanation was explained again: %+v", again)
	}
}
