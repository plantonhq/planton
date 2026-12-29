package failure

import (
	"reflect"
	"strings"
	"testing"
)

// obstacleOf is the one obstacle Explain reads in output, or nil.
func obstacleOf(t *testing.T, output string) *CloudObstacle {
	t.Helper()
	var found *CloudObstacle
	for _, f := range Explain(output) {
		if f.Obstacle == nil {
			continue
		}
		if found != nil {
			t.Fatalf("two obstacles read in %q: %+v and %+v", output, found, f.Obstacle)
		}
		if f.Obstacle.Answer == "" || !strings.Contains(collapse(output), f.Obstacle.Answer) {
			t.Fatalf("the answer %q is not the cloud's own words in %q", f.Obstacle.Answer, output)
		}
		read := *f.Obstacle
		read.Answer = ""
		found = &read
	}
	return found
}

// Each case is a cloud's answer as the engines print it: the AKS zone
// refusal, the GKE 409 and Azure's read-back after create come from real
// cluster runs (the Kubernetes Cluster charts' run log); the rest are the
// clouds' documented error codes in the providers' frames.
func TestCloudObstaclesNameWhatStoppedTheDeploy(t *testing.T) {
	cases := []struct {
		name, output string
		want         *CloudObstacle
	}{
		{
			name:   "azure, a zone the region doesn't offer (an AKS create)",
			output: "Error: creating Kubernetes Cluster (Subscription: \"s\"\nResource Group Name: \"aks7-rg\"\nKubernetes Cluster Name: \"aks7\"): performing CreateOrUpdate: unexpected status 400 (400 Bad Request) with response: {\"code\": \"AvailabilityZoneNotSupported\", \"message\": \"Preflight validation check for resource(s) for container service aks7 in resource group aks7-rg failed. Message: The zone(s) '2' for resource 'system' is not supported. The supported zones for location 'eastus2' are '1,3,4'\"}",
			want:   &CloudObstacle{Cloud: "azure", Kind: ObstacleCapacity, Resource: "zone 2", Location: "eastus2"},
		},
		{
			name:   "azure, a VM size out of capacity",
			output: "Error: creating Kubernetes Cluster: unexpected status 400 (400 Bad Request) with error: SkuNotAvailable: The requested VM size for resource 'Following SKUs have failed for Capacity Restrictions: Standard_D4s_v5' is currently not available in location 'eastus2'. Please try another size or deploy to a different location or different zone.",
			want:   &CloudObstacle{Cloud: "azure", Kind: ObstacleCapacity, Resource: "Standard_D4s_v5", Location: "eastus2"},
		},
		{
			name:   "aws, an instance type out of capacity in a zone",
			output: "Error: waiting for EKS Node Group (eks1:general) create: unexpected state 'CREATE_FAILED', wanted target 'ACTIVE'. last error: i-0: AsgInstanceLaunchFailures: Could not launch On-Demand Instances. InsufficientInstanceCapacity - We currently do not have sufficient m6i.large capacity in the Availability Zone you requested (us-east-1e).",
			want:   &CloudObstacle{Cloud: "aws", Kind: ObstacleCapacity, Resource: "m6i.large", Location: "us-east-1e"},
		},
		{
			name:   "aws, an EKS control plane zone without capacity",
			output: "Error: creating EKS Cluster (eks1): operation error EKS: CreateCluster, https response error StatusCode: 400, RequestID: 1, UnsupportedAvailabilityZoneException: Cannot create cluster 'eks1' because us-east-1e, the targeted availability zone, does not currently have sufficient capacity to support the cluster.",
			want:   &CloudObstacle{Cloud: "aws", Kind: ObstacleCapacity, Resource: "zone us-east-1e", Location: "us-east-1e"},
		},
		{
			name:   "gcp, a zone out of stock",
			output: "Error: error creating NodePool: googleapi: Error 503: The zone 'projects/p/zones/us-central1-a' does not have enough resources available to fulfill the request. '(resource type:compute)'., ZONE_RESOURCE_POOL_EXHAUSTED",
			want:   &CloudObstacle{Cloud: "gcp", Kind: ObstacleCapacity, Location: "us-central1-a"},
		},
		{
			name:   "azure, the regional cores quota",
			output: "Error: creating Linux Virtual Machine: unexpected status 409 (409 Conflict) with error: OperationNotAllowed: Operation could not be completed as it results in exceeding approved Total Regional Cores quota. Additional details - Location: eastus2, Current Limit: 10, Current Usage: 8, Additional Required: 8, (Minimum) New Limit Required: 16. Code=\"QuotaExceeded\"",
			want:   &CloudObstacle{Cloud: "azure", Kind: ObstacleQuota, Resource: "Total Regional Cores", Location: "eastus2"},
		},
		{
			name:   "azure, AKS's vCPU quota",
			output: "Error: creating Kubernetes Cluster: unexpected status 400 (400 Bad Request) with response: {\"code\": \"ErrCode_InsufficientVCPUQuota\", \"message\": \"Insufficient regional vcpu quota left for location eastus2. left regional vcpu quota 4, requested quota 12.\"}",
			want:   &CloudObstacle{Cloud: "azure", Kind: ObstacleQuota, Resource: "regional vcpu", Location: "eastus2"},
		},
		{
			name:   "gcp, a CPU quota (a 403, never a permission)",
			output: "Error: error creating NodePool: googleapi: Error 403: Quota 'CPUS' exceeded.  Limit: 24.0 in region us-central1., quotaExceeded",
			want:   &CloudObstacle{Cloud: "gcp", Kind: ObstacleQuota, Resource: "CPUS", Location: "us-central1"},
		},
		{
			name:   "aws, the vCPU limit",
			output: "Error: creating EC2 Instance: operation error EC2: RunInstances, https response error StatusCode: 400, RequestID: 1, api error VcpuLimitExceeded: You have requested more vCPU capacity than your current vCPU limit of 32 allows for the instance bucket that the specified instance type belongs to.",
			want:   &CloudObstacle{Cloud: "aws", Kind: ObstacleQuota, Resource: "VcpuLimitExceeded"},
		},
		{
			name:   "aws, the Elastic IP limit",
			output: "Error: creating EC2 EIP: operation error EC2: AllocateAddress, https response error StatusCode: 400, RequestID: 1, api error AddressLimitExceeded: The maximum number of addresses has been reached.",
			want:   &CloudObstacle{Cloud: "aws", Kind: ObstacleQuota, Resource: "AddressLimitExceeded"},
		},
		{
			name:   "gcp, a cluster left from an earlier attempt (gke1 r2)",
			output: "Error: googleapi: Error 409: Already exists: projects/planton-e2e-lane/locations/us-central1/clusters/gke1., alreadyExists",
			want:   &CloudObstacle{Cloud: "gcp", Kind: ObstacleNameTaken},
		},
		{
			name:   "azure, a resource group the state doesn't hold",
			output: "Error: A resource with the ID \"/subscriptions/s/resourceGroups/aks7-rg\" already exists - to be managed via Terraform this resource needs to be imported into the State. Please see the resource documentation for \"azurerm_resource_group\" for more information.",
			want:   &CloudObstacle{Cloud: "azure", Kind: ObstacleNameTaken, Resource: "/subscriptions/s/resourceGroups/aks7-rg"},
		},
		{
			name:   "aws, a bucket the account already owns",
			output: "Error: creating S3 Bucket (my-data-bucket): operation error S3: CreateBucket, BucketAlreadyOwnedByYou: Your previous request to create the named bucket succeeded",
			want:   &CloudObstacle{Cloud: "aws", Kind: ObstacleNameTaken, Resource: "my-data-bucket"},
		},
		{
			name:   "aws, an AlreadyExists code",
			output: "Error: creating ECR Repository (team/app): RepositoryAlreadyExistsException: The repository with name team/app already exists in the registry",
			want:   &CloudObstacle{Cloud: "aws", Kind: ObstacleNameTaken, Resource: "team/app"},
		},
		{
			name:   "any provider, a quoted name",
			output: "error: resource 'my-fn' already exists",
			want:   &CloudObstacle{Kind: ObstacleNameTaken, Resource: "my-fn"},
		},
		{
			name:   "any provider, no name",
			output: "The specified bucket already exists.",
			want:   &CloudObstacle{Kind: ObstacleNameTaken},
		},
		{
			name:   "aws, a VPC a workload's load balancer still uses",
			output: "Error: deleting EC2 VPC (vpc-0a1b): operation error EC2: DeleteVpc, https response error StatusCode: 400, RequestID: 1, api error DependencyViolation: The vpc 'vpc-0a1b' has dependencies and cannot be deleted.",
			want:   &CloudObstacle{Cloud: "aws", Kind: ObstacleInUse, Resource: "vpc-0a1b"},
		},
		{
			name:   "aws, a resource in use on delete (never told to import)",
			output: "Error: deleting EKS Node Group (eks1:general): operation error EKS: DeleteNodegroup, https response error StatusCode: 409, RequestID: 1, ResourceInUseException: Nodegroup cannot be deleted because it is currently in use",
			want:   &CloudObstacle{Cloud: "aws", Kind: ObstacleInUse, Resource: "eks1:general"},
		},
		{
			name:   "gcp, a network still used",
			output: "Error: Error waiting for Deleting Network: The network resource 'projects/p/global/networks/gke1' is already being used by 'projects/p/global/firewalls/k8s-fw-a1'",
			want:   &CloudObstacle{Cloud: "gcp", Kind: ObstacleInUse, Resource: "projects/p/global/networks/gke1"},
		},
		{
			name:   "azure, a subnet still used",
			output: "Error: deleting Subnet: unexpected status 400 (400 Bad Request) with error: InUseSubnetCannotBeDeleted: Subnet nodes is in use by /subscriptions/s/resourceGroups/mc_aks7/providers/Microsoft.Network/networkInterfaces/nic1/ipConfigurations/ipconfig1 and cannot be deleted.",
			want:   &CloudObstacle{Cloud: "azure", Kind: ObstacleInUse},
		},
		{
			name:   "azure, reading back what it just made (aks7 again)",
			output: "Error: retrieving Public I P Address (Subscription: \"s\"\nResource Group Name: \"aks7-rg\"\nPublic I P Addresses Name: \"aks7-nat\"): unexpected status 404 (404 Not Found) with error: ResourceNotFound: The Resource 'Microsoft.Network/publicIPAddresses/aks7-nat' under resource group 'aks7-rg' was not found.",
			want:   &CloudObstacle{Cloud: "azure", Kind: ObstacleNotReady},
		},
		{
			name:   "azure, another operation in progress",
			output: "Error: updating Subnet: unexpected status 409 (409 Conflict) with error: AnotherOperationInProgress: Another operation on this or dependent resource is in progress.",
			want:   &CloudObstacle{Cloud: "azure", Kind: ObstacleNotReady},
		},
		{
			name:   "aws, throttling",
			output: "Error: reading EC2 Subnets: operation error EC2: DescribeSubnets, https response error StatusCode: 503, RequestID: 1, api error RequestLimitExceeded: Request limit exceeded.",
			want:   &CloudObstacle{Kind: ObstacleNotReady},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := obstacleOf(t, c.output)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestAQuotaIsNeverAPermission(t *testing.T) {
	for _, f := range Explain("Error: googleapi: Error 403: Quota 'CPUS' exceeded.  Limit: 24.0 in region us-central1., quotaExceeded") {
		if f.Refusal != nil {
			t.Fatalf("a quota read as a refused permission: %+v", f.Refusal)
		}
	}
}

func TestUnrelatedFailuresAreNoObstacle(t *testing.T) {
	for _, output := range []string{
		"Error: creating S3 Bucket (b): AccessDenied",
		`attribute "cluster_arn" is required`,
		"Error: Invalid value for variable",
		"",
	} {
		if got := obstacleOf(t, output); got != nil {
			t.Errorf("%q read as %+v", output, got)
		}
	}
}

func TestAnObstacleSaysWhatToDoInThreeParts(t *testing.T) {
	failures := Explain("Error: googleapi: Error 403: Quota 'CPUS' exceeded.  Limit: 24.0 in region us-central1., quotaExceeded")
	if len(failures) != 1 {
		t.Fatalf("want one explanation, got %d", len(failures))
	}
	text := failures[0].Error()
	for _, want := range []string{"observed: Google Cloud stopped the deploy", "CPUs quota in us-central1 is used up", "next step: ask Google Cloud for a higher CPUs quota"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q lacks %q", text, want)
		}
	}
}

// What an obstacle names is said as the cloud's console says it; the obstacle keeps the cloud's own
// string, which an import or a quota request takes.
func TestAnObstacleNamesWhatTheCloudNamedInItsConsolesWords(t *testing.T) {
	cases := map[[2]string]string{
		{"aws", "AddressLimitExceeded"}:   "Elastic IP addresses",
		{"aws", "ServiceQuotaExceeded"}:   "ServiceQuotaExceeded",
		{"gcp", "CPUS"}:                   "CPUs",
		{"gcp", "CPUS_ALL_REGIONS"}:       "CPUs (all regions)",
		{"gcp", "N2_CPUS"}:                "N2 CPUs",
		{"azure", "Total Regional Cores"}: "Total Regional vCPUs",
		{"azure", "regional vcpu"}:        "Total Regional vCPUs",
	}
	for in, want := range cases {
		if got := quotaName(in[0], in[1]); got != want {
			t.Errorf("quotaName(%q, %q) = %q, want %q", in[0], in[1], got, want)
		}
	}
	for in, want := range map[string]string{
		"/subscriptions/s/resourceGroups/aks7-rg":                                              "Resource Group aks7-rg",
		"/subscriptions/s/resourceGroups/rg/providers/Microsoft.Network/publicIPAddresses/pip": "Public IP Address pip",
		"projects/p/global/networks/gke1":                                                      "Network gke1",
		"vpc-0a1b":                                                                             "vpc-0a1b",
		"eks1:general":                                                                         "eks1:general",
	} {
		if got := resourceName(in); got != want {
			t.Errorf("resourceName(%q) = %q, want %q", in, got, want)
		}
	}
	text := Explain("Error: A resource with the ID \"/subscriptions/s/resourceGroups/aks7-rg\" already exists - to be managed via Terraform this resource needs to be imported into the State.")[0].Error()
	if !strings.Contains(text, "Resource Group aks7-rg already exists") {
		t.Errorf("%q names the resource group by its ID", text)
	}
}
