package failure

import (
	"strings"
	"testing"
)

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
			name:   "aws, a service that refuses without naming the action",
			output: "[ERROR] creating Organizations Organizational Unit (RefusalWalk): operation error Organizations: CreateOrganizationalUnit, https response error StatusCode: 400, RequestID: 55ecfb09-e000-4a33-a94b-294f3b10fa7f, AccessDeniedException: You don't have permissions to access this resource.",
			cloud:  "aws", kind: RefusalUnnamed,
		},
		{
			name:   "gcp, a permission refused on an organization",
			output: "Error: Error creating TagKey: googleapi: Error 403: Permission 'resourcemanager.tagKeys.create' denied on resource '//cloudresourcemanager.googleapis.com/organizations/123456789012' (or it may not exist).",
			cloud:  "gcp", permission: "resourcemanager.tagKeys.create", kind: RefusalPlain, resource: "//cloudresourcemanager.googleapis.com/organizations/123456789012",
		},
		{
			name:   "gcp, a named permission",
			output: "Error: Error creating PipelineJob: googleapi: Error 403: Permission 'aiplatform.pipelineJobs.create' denied on resource '//aiplatform.googleapis.com/projects/p/locations/us-central1' (or it may not exist).",
			cloud:  "gcp", permission: "aiplatform.pipelineJobs.create", kind: RefusalPlain, resource: "//aiplatform.googleapis.com/projects/p/locations/us-central1",
		},
		{
			name:   "gcp, a permission named by its service host",
			output: "Error: Error creating DefaultBucket: googleapi: Error 403: Permission 'firebasestorage.googleapis.com/defaultBucket.create' denied on resource '//cloudresourcemanager.googleapis.com/projects/acme-sandbox-123' (or it may not exist).",
			cloud:  "gcp", permission: "firebasestorage.defaultBucket.create", kind: RefusalPlain, resource: "//cloudresourcemanager.googleapis.com/projects/acme-sandbox-123",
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
			name:   "gcp, a principal that lacks an IAM permission",
			output: `Error: Error creating Queue: googleapi: Error 403: The principal (user or service account) lacks IAM permission "cloudtasks.queues.create" for the resource "projects/acme-sandbox-123/locations/us-central1" (or the resource may not exist).`,
			cloud:  "gcp", permission: "cloudtasks.queues.create", kind: RefusalPlain, resource: "projects/acme-sandbox-123/locations/us-central1",
		},
		{
			name:   "gcp, a bare refusal",
			output: "googleapi: Error 403: The caller does not have permission, forbidden",
			cloud:  "gcp", kind: RefusalUnnamed,
		},
		{
			name:   "azure, a linked resource it could not verify access to",
			output: "Error: creating System Topic: unexpected status 500 (500 Internal Server Error) with error: InternalServerError: Unable to verify access to resource /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/acmelogs. Please try again in a few minutes.",
			cloud:  "azure", kind: RefusalUnnamed,
			resource: "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/acmelogs",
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
			name:   "digitalocean, additional scopes named",
			output: `Error: Error creating firewall: POST https://api.digitalocean.com/v2/firewalls: 403 (request "4f6b2a1c-9d3e-4b8a-a7c2-1e5f0d9b3c71") insufficient permissions to perform this operation. Following additional permisisions are needed droplet:read`,
			cloud:  "digitalocean", permission: "droplet:read", kind: RefusalPlain,
		},
		{
			name:   "digitalocean, the scopes a Let's Encrypt certificate needs",
			output: `Error: Error creating certificate: POST https://api.digitalocean.com/v2/certificates: 403 (request "4f6b2a1c-9d3e-4b8a-a7c2-1e5f0d9b3c71") user must have domain:read and domain:update scopes to create Lets encrypt certificate`,
			cloud:  "digitalocean", permission: "domain:read", kind: RefusalPlain,
		},
		{
			name:   "digitalocean, assigning resources to a project",
			output: `Error: Error assigning resources: POST https://api.digitalocean.com/v2/projects/0f3b6e1a-2c4d-4e5f-8a9b-1c2d3e4f5a6b/resources: 403 (request "4f6b2a1c-9d3e-4b8a-a7c2-1e5f0d9b3c71") you do not have the required permissions to assign these resources`,
			cloud:  "digitalocean", kind: RefusalUnnamed,
		},
		{
			name:   "cloudflare, code 9109",
			output: "Error: failed to make http request: GET \"https://api.cloudflare.com/client/v4/accounts/abc/tokens\": 403 Forbidden {\"success\":false,\"errors\":[{\"code\":9109,\"message\":\"Unauthorized to access requested resource\"}]}",
			cloud:  "cloudflare", kind: RefusalUnnamed,
		},
		{
			name:   "cloudflare, a ruleset phase without its permission group",
			output: "Error: POST \"https://api.cloudflare.com/client/v4/zones/0123456789abcdef0123456789abcdef/rulesets\":\n403 Forbidden {\n  \"result\": null,\n  \"success\": false,\n  \"errors\": [\n    {\n      \"message\": \"request is not authorized\"\n    }\n  ],\n  \"messages\": []\n}",
			cloud:  "cloudflare", kind: RefusalUnnamed,
		},
		{
			name:   "digitalocean",
			output: "Error: Error creating uptime check: POST https://api.digitalocean.com/v2/uptime/checks: 403 You are not authorized to perform this operation",
			cloud:  "digitalocean", kind: RefusalUnnamed,
		},
		{
			name:   "digitalocean with a request id",
			output: `Error: Error creating VPC: POST https://api.digitalocean.com/v2/vpcs: 403 (request "4f6b2a1c-9d3e-4b8a-a7c2-1e5f0d9b3c71") You are not authorized to perform this operation`,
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

// A linked-scope refusal names the action refused on another resource the
// request links to. The texts are real lane outputs with the accounts'
// identifiers replaced.
func TestAzureLinkedScopeRefusalsNameTheLinkedAction(t *testing.T) {
	const (
		sub = "/subscriptions/11111111-2222-3333-4444-555555555555"
		rg  = sub + "/resourceGroups/rg-acme"
	)
	refusal := func(action, scope, refusedActions, linkedScopes string) string {
		return "with error: LinkedAuthorizationFailed: The client '00000000-aaaa-bbbb-cccc-000000000001' with object id '00000000-aaaa-bbbb-cccc-000000000002' has permission to perform action '" + action + "' on scope '" + scope + "'; however, it does not have permission to perform action(s) '" + refusedActions + "' on the linked scope(s) '" + linkedScopes + "' (respectively) or the linked scope(s) are invalid."
	}
	cases := []struct {
		name, output, permission, resource string
	}{
		{
			name: "a bare read on the linked resource group",
			output: "Error: creating or updating Monitor Activity Log Alert (Subscription: \"11111111-2222-3333-4444-555555555555\"\nResource Group Name: \"rg-acme\"\nActivity Log Alert Name: \"acme-alert\"): unexpected status 403 (403 Forbidden) " +
				refusal("Microsoft.Insights/activityLogAlerts/write", rg+"/providers/Microsoft.Insights/activityLogAlerts/acme-alert", "/read", rg) +
				"\n\n  with azurerm_monitor_activity_log_alert.main,\n  on main.tf line 6, in resource \"azurerm_monitor_activity_log_alert\" \"main\":",
			permission: "Microsoft.Resources/subscriptions/resourceGroups/read", resource: rg,
		},
		{
			name: "a disk's access for a snapshot",
			output: "Error: creating Snapshot (Subscription: \"11111111-2222-3333-4444-555555555555\"\nResource Group Name: \"rg-acme\"\nSnapshot Name: \"acme-snap\"): performing CreateOrUpdate: unexpected status 403 (403 Forbidden) " +
				refusal("Microsoft.Compute/snapshots/write", rg+"/providers/Microsoft.Compute/snapshots/acme-snap", "Microsoft.Compute/disks/beginGetAccess/action", rg+"/providers/Microsoft.Compute/disks/acme-disk"),
			permission: "Microsoft.Compute/disks/beginGetAccess/action", resource: rg + "/providers/Microsoft.Compute/disks/acme-disk",
		},
		{
			name: "a public IP for a DNS alias record",
			output: "Error: creating/updating DNS A Record \"@\" (Zone \"acme.example.com\" / Resource Group \"rg-acme\"): unexpected status 403 (403 Forbidden) " +
				refusal("Microsoft.Network/dnsZones/A/write", rg+"/providers/Microsoft.Network/dnsZones/acme.example.com/A/@", "Microsoft.Network/publicIPAddresses/read", rg+"/providers/Microsoft.Network/publicIPAddresses/acme-pip"),
			permission: "Microsoft.Network/publicIPAddresses/read", resource: rg + "/providers/Microsoft.Network/publicIPAddresses/acme-pip",
		},
		{
			name: "an IP group joined by a firewall rule collection group",
			output: "Error: creating Rule Collection Group (Subscription: \"11111111-2222-3333-4444-555555555555\"\nResource Group Name: \"rg-acme\"\nFirewall Policy Name: \"acme-fwpolicy\"\nRule Collection Group Name: \"acme-rcg\"): performing CreateOrUpdate: unexpected status 403 (403 Forbidden) " +
				refusal("Microsoft.Network/firewallPolicies/ruleCollectionGroups/write", rg+"/providers/Microsoft.Network/firewallPolicies/acme-fwpolicy/ruleCollectionGroups/acme-rcg", "Microsoft.Network/ipGroups/join/action", rg+"/providers/Microsoft.Network/ipGroups/acme-ipg"),
			permission: "Microsoft.Network/ipGroups/join/action", resource: rg + "/providers/Microsoft.Network/ipGroups/acme-ipg",
		},
		{
			name: "a storage account's approval for a private endpoint",
			output: "Error: creating Private Endpoint (Subscription: \"11111111-2222-3333-4444-555555555555\"\nResource Group Name: \"rg-acme\"\nPrivate Endpoint Name: \"acme-pe\"): unexpected status 403 (403 Forbidden) " +
				refusal("Microsoft.Network/privateEndpoints/write", rg+"/providers/Microsoft.Network/privateEndpoints/acme-pe", "Microsoft.Storage/storageAccounts/PrivateEndpointConnectionsApproval/action", rg+"/providers/Microsoft.Storage/storageAccounts/acmestorage"),
			permission: "Microsoft.Storage/storageAccounts/PrivateEndpointConnectionsApproval/action", resource: rg + "/providers/Microsoft.Storage/storageAccounts/acmestorage",
		},
		{
			// Azure's own capital W is kept.
			name: "an app service plan scaled by an autoscale setting",
			output: "Error: creating Autoscale Setting (Subscription: \"11111111-2222-3333-4444-555555555555\"\nResource Group Name: \"rg-acme\"\nAutoscale Setting Name: \"acme-autoscale\"): unexpected status 403 (403 Forbidden) " +
				refusal("Microsoft.Insights/autoScaleSettings/write", rg+"/providers/Microsoft.Insights/autoScaleSettings/acme-autoscale", "Microsoft.Web/serverFarms/Write", rg+"/providers/Microsoft.Web/serverFarms/acme-plan"),
			permission: "Microsoft.Web/serverFarms/Write", resource: rg + "/providers/Microsoft.Web/serverFarms/acme-plan",
		},
		{
			name: "a workspace's shared keys for a data collection rule",
			output: "Error: creating Data Collection Rule (Subscription: \"11111111-2222-3333-4444-555555555555\"\nResource Group Name: \"rg-acme\"\nData Collection Rule Name: \"acme-dcr\"): unexpected status 403 (403 Forbidden) " +
				refusal("Microsoft.Insights/dataCollectionRules/write", rg+"/providers/Microsoft.Insights/dataCollectionRules/acme-dcr", "Microsoft.OperationalInsights/workspaces/sharedKeys/action", rg+"/providers/Microsoft.OperationalInsights/workspaces/acme-law"),
			permission: "Microsoft.OperationalInsights/workspaces/sharedKeys/action", resource: rg + "/providers/Microsoft.OperationalInsights/workspaces/acme-law",
		},
		{
			// Several actions pair with their scopes in order; the first is read.
			name:       "several linked actions",
			output:     refusal("Microsoft.Network/firewallPolicies/ruleCollectionGroups/write", rg+"/providers/Microsoft.Network/firewallPolicies/p/ruleCollectionGroups/g", "/read,Microsoft.Network/ipGroups/join/action", rg+"/providers/Microsoft.Network/firewallPolicies/p/ruleCollectionGroups/other,"+rg+"/providers/Microsoft.Network/ipGroups/ipg"),
			permission: "Microsoft.Network/firewallPolicies/ruleCollectionGroups/read", resource: rg + "/providers/Microsoft.Network/firewallPolicies/p/ruleCollectionGroups/other",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			failures := Explain(tc.output)
			if len(failures) != 1 || failures[0].Refusal == nil {
				t.Fatalf("got %d failures, want one cloud refusal: %+v", len(failures), failures)
			}
			r := failures[0].Refusal
			if r.Cloud != "azure" || r.Permission != tc.permission || r.Kind != RefusalPlain || r.Resource != tc.resource {
				t.Fatalf("got %+v, want azure permission %q kind plain resource %q", r, tc.permission, tc.resource)
			}
		})
	}
}

func TestAzureScopeResourceType(t *testing.T) {
	const rg = "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-acme"
	for scope, want := range map[string]string{
		"/subscriptions/11111111-2222-3333-4444-555555555555": "Microsoft.Resources/subscriptions",
		rg: "Microsoft.Resources/subscriptions/resourceGroups",
		rg + "/providers/Microsoft.Network/ipGroups/ipg":                                                        "Microsoft.Network/ipGroups",
		rg + "/providers/Microsoft.Network/firewallPolicies/p/ruleCollectionGroups/g":                           "Microsoft.Network/firewallPolicies/ruleCollectionGroups",
		rg + "/providers/Microsoft.Network/dnsZones/acme.example.com/A/@":                                       "Microsoft.Network/dnsZones/A",
		rg + "/providers/Microsoft.Storage/storageAccounts/s/providers/Microsoft.Insights/diagnosticSettings/d": "Microsoft.Insights/diagnosticSettings",
		"/providers/Microsoft.Management/managementGroups/mg":                                                   "Microsoft.Management/managementGroups",
		"not-a-scope": "",
	} {
		if got := azureScopeResourceType(scope); got != want {
			t.Errorf("%s: got %q, want %q", scope, got, want)
		}
	}
}

// Failures of the same lanes that are not permission refusals.
func TestAzureFailuresThatAreNotRefusals(t *testing.T) {
	for _, output := range []string{
		"Error: creating Rai Blocklist (Subscription: \"11111111-2222-3333-4444-555555555555\"\nResource Group Name: \"rg-acme\"\nAccount Name: \"acme-cogacc\"\nRai Blocklist Name: \"acme-blocked-terms\"): unexpected status 500 (500 Internal Server Error) with error: InternalServerError: Failed to create blocklist. Error countered when creating blocklist.",
		"Error: terraform re-plan reported pending changes after apply (idempotency violation, exit code 2)",
	} {
		for _, f := range Explain(output) {
			if f.Refusal != nil {
				t.Fatalf("%q read as a refusal: %+v", output, f.Refusal)
			}
		}
	}
}

func TestGcpRefusedPermissionsAreReadInIamSpelling(t *testing.T) {
	cases := []struct {
		output string
		want   []string
	}{
		{"googleapi: Error 403: Permission 'firebasestorage.googleapis.com/defaultBucket.create' denied on resource '//cloudresourcemanager.googleapis.com/projects/acme-sandbox-123' (or it may not exist).", []string{"firebasestorage.defaultBucket.create"}},
		{"googleapi: Error 403: IAM permission 'dialogflow.tools.get' on 'projects/p/locations/global/agents/a/tools/t' denied.", []string{"dialogflow.tools.get"}},
		{"reason = IAM_PERMISSION_DENIED domain = cloudkms.googleapis.com metadata = map[permission:cloudkms.cryptoKeyVersions.useToDecrypt]", []string{"cloudkms.cryptoKeyVersions.useToDecrypt"}},
		{`Error: Error when reading or editing PubsubSchema "projects/p/schemas/s": googleapi: Error 403: User not authorized to perform this action.
Details:
[
  {
    "@type": "type.googleapis.com/google.rpc.ErrorInfo",
    "domain": "iam.googleapis.com",
    "metadata": {
      "permission": "pubsub.schemas.get",
      "resource": "projects/251259095399/schemas/s@e15744ff"
    },
    "reason": "IAM_PERMISSION_DENIED"
  }
]`, []string{"pubsub.schemas.get"}},
		{"Permission 'a.b.create' denied on resource 'x'. Permission 'a.b.create' denied on resource 'y'. Permission 'iam.serviceAccounts.getAccessToken' denied on resource (or it may not exist).", []string{"a.b.create", "iam.serviceAccounts.getAccessToken"}},
		{"googleapi: Error 403: The caller does not have permission, forbidden", nil},
		{"Error creating FeatureGroup: googleapi: Error 403: Caller does not have the required IAM permission(s) to access the BigQuery source: bq://p.d.t. Grant the caller access to this resource, or use a resource owned by your project.", nil},
	}
	for _, c := range cases {
		got := GcpRefusedPermissions(c.output)
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("%q: got %v, want %v", c.output, got, c.want)
		}
	}
}

func TestAGoogleRefusalOfABigQuerySourceReadsAsUnnamed(t *testing.T) {
	text := "Error creating FeatureGroup: googleapi: Error 403: Caller does not have the required IAM permission(s) to access the BigQuery source: bq://p.d.t. Grant the caller access to this resource, or use a resource owned by your project."
	for _, f := range Explain(text) {
		if f.Refusal != nil && f.Refusal.Cloud == "gcp" && f.Refusal.Kind == RefusalUnnamed {
			return
		}
	}
	t.Fatal("not read as an unnamed Google refusal")
}

func TestAGoogleRefusalMadeToTheServicesOwnAccountIsNotTheCallers(t *testing.T) {
	agent := `Error: Error waiting for Updating Stream: {"@type":"type.googleapis.com/google.rpc.ErrorInfo","domain":"datastream.googleapis.com","metadata":{"message":"The specified secret version doesn't exist or Datastream service account doesn't have the required permissions to access it.","originalMessage":"io.grpc.StatusRuntimeException: PERMISSION_DENIED: Permission 'secretmanager.versions.access' denied on resource (or it may not exist). Remediate access with this Troubleshooter URL or share it with your administrator - https://console.cloud.google.com/iam-admin/troubleshooter/summary;errorId=x .","time":"2026-12-25T07:01:08.728381Z","uuid":"d4ed62ec"},"reason":"PASSWORD_SECRET_ACCESS_DENIED"}`
	if got := GcpRefusedPermissions(agent); got != nil {
		t.Fatalf("a refusal made to Datastream's own service account is not the caller's; got %v", got)
	}
	caller := "Error: Error creating Stream: googleapi: Error 403: Permission 'datastream.streams.create' denied on resource '//datastream.googleapis.com/projects/p/locations/l' (or it may not exist)."
	if got := GcpRefusedPermissions(caller); len(got) != 1 || got[0] != "datastream.streams.create" {
		t.Fatalf("a caller refusal is still read; got %v", got)
	}
}
