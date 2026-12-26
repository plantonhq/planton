# Kubernetes Workloads and Their Cluster

Every resource whose kind starts with `Kubernetes` (`KubernetesIstio`,
`KubernetesCertManager`, `KubernetesDeployment`, `KubernetesGatewayApiCrds`,
…) deploys INTO a cluster, and it reaches that cluster through a **Kubernetes
provider connection** — a platform record carrying the cluster's endpoint and
credentials.

How a resource's connection resolves, in order:

1. Explicit spec value (`spec.provider_info.connection`) — rarely used in charts.
2. The `planton.dev/connection` **annotation** — the same-chart mechanism.
   Value is the org-scoped connection slug.
3. The environment's default Kubernetes connection.
4. The organization's default Kubernetes connection.

The platform keeps the DEFAULT arm loaded: when a cluster deploys through
Planton, its materialized connection is authorized org-wide and becomes the
organization's default Kubernetes connection if none exists yet. The same
happens when a user connects an existing cluster through the desktop. So the
connection question has exactly one decision, made before writing any
Kubernetes manifest: **is the cluster IN this chart, or not?**

## Scenario 1 — the chart creates the cluster too (one-run composition)

The platform automatically creates ("materializes") a Kubernetes provider
connection when a cluster resource (e.g. `AwsEksCluster`) finishes deploying —
before any dependent node is released. Here the workloads DO annotate: the
binding to the chart's own cluster must be deterministic, and the default
binding cannot promise that (the organization may already run another cluster
whose connection holds the default). The chart's job is to make the
connection's name and the workloads' annotation agree, and the pattern that
makes disagreement impossible is ONE values param used on BOTH ends:

```yaml
# values.yaml
params:
  - name: connection_name
    description: Name of the Kubernetes connection published for this cluster
    value: my-cluster

# templates/cluster.yaml — the PRODUCER declares the connection's name
apiVersion: aws.planton.dev/v1alpha1
kind: AwsEksCluster
metadata:
  name: "{{ values.env }}-cluster"
  annotations:
    planton.dev/connection-name: "{{ values.env }}-{{ values.connection_name }}"
spec:
  …

# templates/kubernetes/istio.yaml — every CONSUMER references the same expression
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesIstio
metadata:
  name: "{{ values.env }}-istio"
  annotations:
    planton.dev/connection: "{{ values.env }}-{{ values.connection_name }}"
  relationships:
    - kind: AwsEksCluster
      name: "{{ values.env }}-cluster"
      type: runs_on
spec:
  …
```

Rules of the pattern:

- `planton.dev/connection-name` (on the cluster) sets the published
  connection's name **literally** — nothing is prepended. Always embed
  `{{ values.env }}` in the value: connections are org-scoped, and two
  environments deploying the same chart must not collide. A collision with a
  connection the cluster did not create fails the deploy loudly.
- `planton.dev/connection` (on each workload) must render to the **identical
  string**. Using the same values expression on both ends guarantees it.
- Without the `connection-name` annotation, the platform publishes the
  connection at `<env>-<cluster resource metadata.name>` — you will see this
  legacy formula in older charts, where the workload annotations re-derive it
  (`"{{ values.env }}-{{ values.cluster_name }}"` against a cluster named
  without an env prefix). Prefer the explicit `connection-name` pattern in new
  charts; it composes cleanly with env-prefixed resource names.
- The published connection reaches only the environments the cloud
  connection it signs in through may use. A deploy through it into any other
  environment is refused before anything runs, naming the cloud connection and
  the `planton connection auth create` command that authorizes it. It becomes
  the Kubernetes default where that cloud connection reaches and no default
  exists yet, so workloads without an explicit connection land on the cluster
  of their own environment class.

## Scenario 2 — the cluster already exists

When the user deploys onto a cluster that is NOT in this chart, **write no
connection wiring at all** — no annotation, no connection param. The cluster's
connection (materialized when it deployed through Planton, or created when the
user connected it) is the organization's default Kubernetes binding, and the
platform resolves it for every Kubernetes resource that carries no annotation.
A `cluster_connection`-style param here is invented ceremony: it makes the
user hand-carry a value the platform already knows — the exact failure class
the references-before-params check exists to prevent, in connection form.

In this scenario the workloads also need no `runs_on` relationship to a
cluster — the cluster is not in this chart's graph.

**The multi-cluster exception, by name.** The default binding points at ONE
cluster. When the organization runs several and the user's words name a
specific one that may not be the default ("deploy this to the staging
cluster"), ground the intended cluster's connection slug with the CLI (list
the org's Kubernetes provider connections) and annotate the workloads with
that literal slug — an explicit, grounded choice, never a param the user must
fill:

```yaml
# only when the org runs multiple clusters AND the target is not the default:
metadata:
  annotations:
    planton.dev/connection: staging-cluster   # grounded via the CLI, never guessed
```

## Scenario 3 — connect a cluster Planton didn't build

The person has an EKS, GKE or AKS cluster made outside Planton and wants Planton to deploy into it. Connect it once; after that it is Scenario 2.

The cluster connection stores no credential. It names the person's AWS, Google Cloud or Azure connection, and Planton signs in to the cluster as that connection's identity. So the cloud connection comes first (`infra.connecting-clouds.md`); a dedicated key for one cluster is a cloud connection holding that key, named here.

1. **Read the cluster** from the person's own cloud CLI, which is already signed in: `aws eks describe-cluster --name <cluster> --region <region>` (`cluster.endpoint`, `cluster.certificateAuthority.data`, `cluster.accessConfig.authenticationMode`), `gcloud container clusters describe <cluster> --location <location> --project <project>` (`endpoint`, `masterAuth.clusterCaCertificate`), `az aks show --name <cluster> --resource-group <group>` (`fqdn`), and for AKS the certificate with `az aks get-credentials --name <cluster> --resource-group <group> --file - | grep certificate-authority-data`. Where the agent has Planton's MCP tools, `list_aws_account_resources` (type `AWS::EKS::Cluster`), `list_gcp_gke_clusters` and `list_azure_subscription_resources` (type `Microsoft.ContainerService/managedClusters`) list the clusters the cloud connection itself sees, with the same values. An AKS cluster that signs in with local accounts only can't be connected this way: it connects through a runner inside the cluster (`planton connect kubernetes detect --context <ctx> --runner <runner>`).
2. **Write the connection** and `planton apply -f <file>` (outside any chart):

```yaml
apiVersion: connect.planton.ai/v1alpha1
kind: KubernetesProviderConnection
metadata:
  name: checkout-prod
  slug: checkout-prod
  org: <org>
spec:
  provider: aws_eks            # or gcp_gke, azure_aks
  authMode: inline
  awsEks:
    clusterName: { value: checkout-prod }
    clusterEndpoint: { value: https://<id>.gr7.us-west-2.eks.amazonaws.com }
    clusterCaData: { value: <base64 CA> }
    region: { value: us-west-2 }
    awsProviderConnection: aws-prod
  # runner: <runner>   # when the cloud connection signs in on a runner, or only a runner can reach the API server
```

   GKE and AKS take the same shape with their own block, every value but the connection's slug wrapped in `{ value: … }`:

```yaml
  provider: gcp_gke
  gcpGke:
    clusterEndpoint: { value: 34.118.0.10 }     # gcloud's bare IP is accepted as it is
    clusterCaData: { value: <masterAuth.clusterCaCertificate> }
    gcpProviderConnection: gcp-data
    projectId: { value: acme-data }             # the cluster's project
    location: { value: us-central1 }
    clusterName: { value: analytics-gke }
---
  provider: azure_aks
  azureAks:
    clusterEndpoint: { value: <fqdn> }
    clusterCaData: { value: <certificate-authority-data> }
    azureProviderConnection: azure-prod
    subscriptionId: { value: <subscription-id> }
    resourceGroup: { value: payments }
    clusterName: { value: payments-aks }
```

   The certificate is the base64 text exactly as the cloud prints it. The API server needs a runner that can reach it when the cloud says it is private or open only to listed addresses: EKS `resourcesVpcConfig.endpointPublicAccess` false, or `publicAccessCidrs` other than `0.0.0.0/0`; GKE `privateClusterConfig.enablePrivateEndpoint` true, or `masterAuthorizedNetworksConfig.enabled`; AKS `apiServerAccessProfile.enablePrivateCluster` true, or `authorizedIpRanges` set. Planton can't check a runner against an allow-list, so the person names the runner they know is allowed.

   Planton checks the cloud connection it names: it must exist ("… which does not exist in organization '<org>' — create that connection first, or point this connection at one that exists."), the person must be allowed to use it (a permission refusal naming "sign in through the connection '<slug>'", whose fix is asking for access to that connection), and when it signs in on a runner the cluster connection must name that same runner ("The connection '<slug>' signs in on runner '<runner>', which holds its credentials, so this connection must run there too: set its runner to '<runner>'."). A private API server, or one open only to listed addresses, needs `spec.runner` naming a runner that can reach it.
3. **Let the identity in.** The cluster decides who gets in; Planton grants itself nothing. Give the person the one command for their cloud, with the cloud connection's identity filled in (`planton connection get aws <slug>`, `gcp` or `azure`, or its page's Signs In As):
   - EKS with access entries: `aws eks create-access-entry --cluster-name <cluster> --region <region> --principal-arn <role-arn>`, then `aws eks associate-access-policy --cluster-name <cluster> --region <region> --principal-arn <role-arn> --policy-arn arn:aws:eks::aws:cluster-access-policy/AmazonEKSClusterAdminPolicy --access-scope type=cluster`. A cluster still on the `aws-auth` ConfigMap (`authenticationMode: CONFIG_MAP`) takes `eksctl create iamidentitymapping --cluster <cluster> --region <region> --arn <role-arn> --username planton --group system:masters`, or turns access entries on first (`aws eks update-cluster-config --name <cluster> --region <region> --access-config authenticationMode=API_AND_CONFIG_MAP`, which AWS never turns back).
   - GKE: `gcloud projects add-iam-policy-binding <project> --member=serviceAccount:<email> --role=roles/container.clusterViewer`, then, signed in to the cluster with the person's own access (`gcloud container clusters get-credentials <cluster> --location <location> --project <project>`), `kubectl create clusterrolebinding planton-admin --clusterrole=cluster-admin --user=<email>`.
   - AKS: add the connection's service principal to one of the cluster's admin groups (`az ad group member add --group <group> --member-id <principal-object-id>`), or, with Azure RBAC for Kubernetes on, give it `Azure Kubernetes Service RBAC Cluster Admin` on the cluster.
   This is cluster admin, Secrets included: say so before the person runs it.
4. **Let environments use it.** A connection applied by hand is authorized nowhere and is no environment's default yet, unlike one Planton publishes for a cluster it built. Authorize it and, where it should be the cluster workloads land on, make it the default: `planton connection auth create --provider kubernetes --connection <slug> --scope environment --environments <env>` and `planton connection default set --provider kubernetes --connection <slug> --env <env>`.
5. **Check it.** The cluster's dashboard (`<console>/<org>/kubernetes/<slug>`) lists its namespaces once the cluster admits the identity, and says so when it doesn't. Nothing checks the sign-in at apply time: apply checks only the cloud connection it names.

In the console the same thing is the Kubernetes connection form's Amazon EKS, Google GKE or Azure AKS card: pick the cloud connection, pick the cluster from what it sees, and it gives the commands above.

## Ordering — a separate concern from credentials

`metadata.relationships` entries create REAL dependency edges in the deploy
graph: a resource with a `runs_on` or `depends_on` relationship does not start
until its target succeeds. The connection annotation carries the credentials,
and the platform reads it for placement too: a workload whose annotation names
the connection the cluster publishes draws inside that cluster and waits for
the cluster itself. It does not wait for the nodes, so both are still required
in Scenario 1:

- **Every Kubernetes workload gets a `runs_on` relationship** to the in-chart
  cluster resource (`kind` + the cluster's exact `metadata.name` expression).
- **When the chart has a node group** (e.g. `AwsEksNodeGroup`), anything that
  schedules pods (operators, deployments, Helm-backed addons) should `runs_on`
  the NODE GROUP instead — a cluster with zero nodes accepts the install but
  pods never start and the deploy times out. CRD-only kinds (e.g.
  `KubernetesGatewayApiCrds`) may target the cluster directly.
- **Chain the Kubernetes resources among themselves with `depends_on`** in
  their real order: CRDs → the operator that serves them → the instances that
  use them. Example: `KubernetesGatewayApiCrds` ← `KubernetesIstio` ←
  `KubernetesGatewayClass`.

## Never render a connection manifest inside a chart

Charts render catalog objects only. A `KubernetesProviderConnection` document
in templates fails the build ("UNSUPPORTED CATALOG KIND") — connections
are org-scoped, authorization-bearing records the platform materializes or
users create; they never belong in templates.

## Self-check before finishing any chart with Kubernetes kinds

1. The cluster is IN this chart → every `Kubernetes*` resource carries
   `planton.dev/connection`, the cluster carries `planton.dev/connection-name`,
   and both ends use the same values expression.
2. The cluster is NOT in this chart → no connection annotation and no
   connection param anywhere (unless the multi-cluster exception applied, in
   which case the annotation carries a CLI-grounded literal slug).
3. Every workload has a `runs_on` relationship (node group when pods are
   scheduled and one exists; cluster otherwise) — same-chart clusters only.
4. Kubernetes resources are `depends_on`-chained in dependency order
   (CRDs → operators → instances).
5. `planton chart build` is green — but note the build cannot verify
   connection wiring at all; this self-check is what protects the deploy.
