---
title: A Production Kubernetes Cluster -- One KubernetesCluster in the Cloud's Own Words
description: How an agent gets a person a production EKS, GKE or AKS cluster in their own cloud account -- one KubernetesCluster manifest in that cloud's words, never a hand-composed chart -- what to ask and what Planton decides, the manifest per cloud with its real field names, the plan to show and the yes to ask for, following it to Ready, the person's own kubectl, changing, updating, destroying, deleting or letting go of it later, a request in a protected environment, and the worries people raise (what it creates, what the add-ons may do, cost, how to remove it). Read when someone asks for a Kubernetes cluster on AWS, Google Cloud or Azure, asks to change or remove one Planton built, or a stack refuses a change because a Kubernetes Cluster owns it.
---

# A Production Kubernetes Cluster

When someone asks for a production Kubernetes cluster on AWS, Google Cloud or Azure, write one `KubernetesCluster` in that cloud's words and show its plan. Never compose a chart for it. Planton renders its own chart for that cloud from the manifest and builds the result as an infra stack the cluster owns: a network across zones, the cluster, autoscaled nodes, the add-ons every production cluster needs, and an HTTPS edge with a certificate and DNS, all at production defaults.

Compose a chart of your own only for what the cluster doesn't offer (a cloud other than these three, a second node group, a service mesh setting the spec has no knob for), or when the person wants to manage the cluster's stack themselves: then they Let Go of it (below) and it becomes their own stack.

## Ask only what Planton can't choose

| Ask | Why |
|---|---|
| The name | It becomes the cluster's name in the cloud and its stack's name. Lowercase letters, digits and hyphens, at most 40, starting with a letter. Fixed once created |
| The environment | Where it lives (`metadata.env`); the environment's grants and protection govern it |
| The region | Fixed once created: a cluster in another region is a new cluster |
| The services domain | Services answer at `https://<name>.<servicesDomain>`. Always a subdomain the cluster owns, such as `apps.acme.com`, never the company's own domain: the cluster creates the subdomain's DNS zone and the parent zone gains one NS record, so every record `acme.com` holds stays as it is. A two-label domain is refused |
| A certificate email | Where Let's Encrypt sends expiry notices: a shared mailbox, never a person's |
| On Azure, the admin group | The object ID of the Entra ID group whose members administer the cluster. It is the only way in, for the team and for the connection Planton signs in with, which must be a member |

Everything else takes its production default. Offer a knob only when the person raises what it controls. The cloud connection is the environment's default for that cloud unless the person names one (`spec.connection`); if the environment has none, connect the cloud first (`infra.connecting-clouds.md`).

## The manifest, per cloud

Field names are the API's, in camelCase. Every knob shown with a value below is that knob's default.

```yaml
apiVersion: infra-hub.planton.ai/v1alpha1
kind: KubernetesCluster
metadata:
  org: acme
  env: prod
  name: acme-prod-eks
spec:
  servicesDomain: apps.acme.com
  certificateEmail: platform@acme.com
  # certificateAuthority: lets_encrypt   # lets_encrypt_staging only for clusters made and destroyed in tests
  eks:
    region: us-east-1
```

```yaml
spec:
  servicesDomain: apps.globex.dev
  certificateEmail: platform@globex.dev
  gke:
    region: europe-west1
```

```yaml
spec:
  servicesDomain: apps.initech.io
  certificateEmail: platform@initech.io
  aks:
    region: uksouth                      # a region with availability zones
    adminGroupObjectId: f209403a-87a2-4db5-85c4-bee89522756b
```

Exactly one of `eks`, `gke` or `aks`. The knobs, as each cloud's console groups them (`planton explain KubernetesCluster` gives each one's sentence offline):

| Cloud | Knobs and defaults |
|---|---|
| `eks` | Cluster: `kubernetesVersion` (EKS's default), `supportType` (`standard`; `extended` bills EKS's extended-support fee), `zonalShift` (true), `deletionProtection` (true). Networking: `vpcCidr` (10.0.0.0/16), `zones` (letters after the region, two or three; a, b, c), `privateSubnetCidrs`, `publicSubnetCidrs` (one per zone, in zone order), `singleNatGateway` (false: one NAT gateway per zone), `publicAccessCidrs` (empty: any address, every request signed in through AWS IAM). Compute: `nodeInstanceTypes` (m6i.large), `nodeCapacityType` (`on_demand` or `spot`), `nodeAmiType` (AL2023_x86_64_STANDARD), `nodeDiskSizeGb` (100), `nodeMinSize` (3), `nodeMaxSize` (6), `nodeAutoRepair` (true). Access: `clusterAdminArns` (IAM role or user ARNs made cluster admins). Observability: `controlPlaneLogTypes` (audit and authenticator). `addOnPolicies` (`externalDns`, `certManager`, `clusterAutoscaler`: all three or none, below) |
| `gke` | `releaseChannel` (`regular`; `rapid`, `stable`), `maintenanceWindowStartUtc` (03:00, a daily four-hour window), `authorizedNetworks` (empty), `securityPosture` (`basic`; `enterprise` is billed, `disabled`), `managedPrometheus` (true, billed per sample), `costAllocation` (true), `deletionProtection` (true), `nodeCidr` (10.0.0.0/20), `podsCidr` (10.4.0.0/14), `servicesCidr` (10.8.0.0/20), `nodeMachineType` (n2-standard-4), `nodeDiskType` (pd-balanced), `nodeDiskSizeGb` (100), `nodeMinPerZone` (1), `nodeMaxPerZone` (5), `nodeSpot` (false) |
| `aks` | `kubernetesVersion` (AKS's default), `skuTier` (`standard`, the 99.95% SLA; `free` for tests, `premium`), `zones` ("1", "2", "3"), `azurePolicy` (true), `automaticUpgradeChannel` (`patch`; `stable`, `rapid`), `maintenanceDay` (SUNDAY), `maintenanceStartUtc` (03:00), `logRetentionDays` (30), `vnetCidr` (10.40.0.0/16), `nodeSubnetCidr` (10.40.0.0/20), `podCidr` (10.244.0.0/16), `serviceCidr` (10.0.0.0/16), `dnsServiceIp` (10.0.0.10), `systemNodeVmSize` (Standard_D4s_v5), `systemNodeMinCount` (3), `systemNodeMaxCount` (5), `userNodeVmSize` (Standard_D4s_v5), `userNodeMinCount` (2), `userNodeMaxCount` (10) |

**Two kinds of permanence.** A knob the cloud fixes at creation is refused on a live cluster: the region and the network ranges on every cloud, the zones on EKS and AKS, and the DNS service address on AKS. A change to one is a new cluster. A knob whose change replaces nodes is allowed, and the plan warns on its row that the nodes drain and new ones join: EKS `nodeInstanceTypes`, `nodeCapacityType`, `nodeAmiType`, `nodeDiskSizeGb`; GKE `nodeMachineType`, `nodeDiskType`, `nodeDiskSizeGb`, `nodeSpot`; AKS `systemNodeVmSize`, `userNodeVmSize`. Say the warning to the person before they agree.

The spec offers only what Planton's chart builds. Auto Mode, Autopilot and node auto-provisioning are not offered: say so plainly if asked, and offer the default node group or pool, or a chart of their own.

## The loop: explain, plan, ask, narrate, explain the result

Creating a cluster spends money in the person's own account and grants add-ons permissions there, so the person stays informed and in control the whole way.

1. **Explain before anything.** Say what Planton will create (the table under "What Planton creates", in their cloud's row), that the plan prices it and checks the connection's permissions before anything runs, and that nothing is spent until they say yes.
2. **Plan, writing nothing.** `planton infra cluster plan -f cluster.yaml`, or `plan_kubernetes_cluster` with the manifest. Show the person:
   - the header (new or not, the cloud and region, Planton's chart);
   - what it reaches beyond its own resources (`reaches`: environments that will deploy to it by default; for a Destroy, its connection, namespaces and services). Name each;
   - the rows: what it creates, changes, replaces or destroys. A Replace is destroyed and created again, so name it like a Destroy;
   - the cost: quote the plan's cost statement as written, with what it leaves out. Never compute a figure yourself;
   - the permissions it adds, and whether the connection holds them;
   - the environment's monthly limit, and whether an approver must review it.
   An empty digest means it can't be applied as it stands; the plan says why. Fix that first.
3. **Ask once, for exactly this plan.** Their yes is to this plan, by its digest. Under their word to carry on without asking, apply and afterwards say exactly what was destroyed or replaced.
4. **Apply.** `planton infra cluster apply -f cluster.yaml --plan-digest <d> -m "<why, in their words>"`, or `apply_kubernetes_cluster_plan` with the same manifest, the `plan_digest` and `confirm: true`. The platform plans again and applies only while the fresh plan is the one they saw; otherwise plan again and show the new plan.
5. **Narrate the steps.** The CLI follows the cluster's steps in the cloud's own words until it is Ready. On the tool arm, call `get_kubernetes_cluster` every minute or two and tell the person the step that runs and how long it usually takes ("Creating cluster, 9m so far, usually 13m"). A first create takes tens of minutes; Connecting is always the last step.
6. **Explain the result.** Ready means the cluster and its add-ons run. Services answer at their addresses once the services domain is delegated: read `serving.delegation`, and while it says `missing`, give the person the one NS record it names. Say where services will answer (`https://<name>.<servicesDomain>`), the connection's name, and how the person reaches it themselves (below).

`planton apply -f cluster.yaml` is the one-call door: it applies at once only a plan that destroys, replaces and adopts nothing, and never in a protected environment. For a new cluster, still plan first and show it: the person should see the cost before the money is spent.

## In a protected environment: a request

The plan says `review_required`. Applying files a request instead, and nothing changes in the cloud until an approver approves exactly this plan. A message is required (`-m`, or `message`): ask the person to describe the change, since approvers read it first. The cluster reads Awaiting Approval; hand the person the request's review page. Approving is a person's decision: never approve a request your own person started. A first request that is rejected, withdrawn or lapses leaves the cluster reading Not Created; plan it again (`planton infra cluster apply <name>`) or delete it.

## Their own kubectl

Planton stores no kubeconfig and hands none out. The cloud's own CLI mints one for the person's own identity. `planton infra cluster status <name>` prints the command, and `get_kubernetes_cluster` returns it as `kubectl_command`:

```bash
aws eks update-kubeconfig --name acme-prod-eks --region us-east-1
gcloud container clusters get-credentials globex-prod --region europe-west1 --project <project>
az aks get-credentials --resource-group <rg> --name initech-prod   # then: kubelogin convert-kubeconfig -l azurecli
```

Run it for the person when they ask, then `kubectl get nodes` as the first proof. Who it works for: on EKS the connection that created the cluster and every ARN in `clusterAdminArns`; on AKS the members of the admin group; on GKE whoever holds a Kubernetes Engine role on the project through Google IAM (the spec grants none itself). `planton kubectl` reaches the cluster without any cloud access, through Planton (`cloud.kubernetes-clusters.md`).

## Deploy the first service onto it

The cluster's environment already knows where its services answer. When the cluster's front door comes up, Planton gives that environment `spec.platformServingDomain`: the services domain and the Gateway behind it (`gateway/<name>-edge`). The person writes nothing. A serving domain the environment declares itself (`spec.servingDomain`) always wins, and `platformServingDomain` is the platform's to write: a manifest never sets it.

So a service deployed into that environment answers at `https://<service>.<servicesDomain>` with no hostname written anywhere:

- **Through Service Hub's guided setup,** creating the service or adding the environment on its Configuration tab, a Kubernetes service with a port gets its route written for it (Public Address, the default; Inside the Cluster Only writes none). A service set up before the cluster gets its route the next time its configuration is saved.
- **In a manifest the agent writes,** the environment entry holds the `KubernetesDeployment` and, beside it, a `KubernetesHttpRoute` with `hostnames` and `parentRefs` both left empty. The deploy fills the hostname from the environment's domain and the parent from its Gateway. The route's backend points at the Deployment's Service by reference; its port is the container's, because the Deployment's Service exposes each container port unchanged:

```yaml
- apiVersion: kubernetes.planton.dev/v1alpha1
  kind: KubernetesDeployment
  metadata: {name: checkout-prod, env: prod}
  spec:
    namespace: {value: checkout}
    createNamespace: true
    container:
      app:
        ports: [{name: http, containerPort: 8080}]   # the image stays empty: the deploy fills the one Service Hub built
- apiVersion: kubernetes.planton.dev/v1alpha1
  kind: KubernetesHttpRoute
  metadata: {name: checkout-prod, env: prod}
  spec:
    namespace: {value: checkout}
    hostnames: []
    parentRefs: []
    rules:
      - backendRefs:
          - name:
              valueFrom: {kind: KubernetesDeployment, name: checkout-prod, fieldPath: status.outputs.service}
            port: 8080
```

The certificate is the cluster's wildcard, and it issues only once the services domain is delegated. Read `serving.delegation` from `get_kubernetes_cluster` (or `planton infra cluster status`): `delegated` means the only wait is the record ExternalDNS writes, about a minute; `missing` means the person adds the one NS record it gives (`record_name` under `parent_zone`, the values in `name_servers`) where that zone's DNS is managed, and the certificate issues after. When `serving.delegation` says `elsewhere`, the parent zone hands the domain to other name servers. The person replaces that NS record with the ones `serving` names; never add a second. `not_yet_public` means the record is in, and public resolvers catch up by `clears_at`. Never a workaround. Read the deployment's `domain_serving` check as `service.serving-domains.md` teaches. Only the environment the cluster lives in gets its address: other environments that deploy to the cluster by default get no address of their own (`serving.deploys_here` names them), because two environments under one wildcard would give a service the same name twice.

## Later: change, update, reconcile, destroy, delete, let go, retry

Every later change is a plan you show first, then apply on their yes, exactly as above.

| The person wants | Do |
|---|---|
| A different knob | Edit the manifest, then `plan -f` and `apply -f` (or the tools with the manifest). A fixed knob is refused in a sentence that says why |
| Planton's newer chart | `planton infra cluster update <name> --to-latest` (`source: chart_move`). Offer it when the status shows a newer version. The Kubernetes version is a knob, not an Update |
| To undo changes made in the cloud outside Planton | `planton infra cluster reconcile <name>` (`source: reconcile`) |
| To take it out of the cloud | Deletion protection is on by default, and the platform refuses a Destroy while it is: set `deletionProtection: false`, plan and apply that, then `planton infra cluster destroy <name>` (`source: removal`). The plan names everything that goes, including what deploys there. A Keep on the cluster itself is refused. The record stays, reading Destroyed |
| To remove the record | `planton infra cluster delete <name>` after a Destroy: refused while anything still runs in the cloud or a run or request is open |
| To manage the stack themselves | `planton infra cluster let-go <name>`: the stack becomes their own ordinary infra stack, the cluster's record goes, and nothing in the cloud changes. It asks once; it's their decision |
| To resume a failed create or change | Tell them the failure's step, the cloud's reason and what to do next. Once the cause is fixed, `planton infra cluster retry <name>` reruns from what failed |

The moves (`update`, `reconcile`, `destroy`) plan, show, ask once and apply; `--dry-run` stops at the plan and ends on the apply command named by digest.

**A stack a cluster owns refuses direct changes.** A plan, apply, rerun, undeploy, purge, delete or promotion of that stack, or a change to one of its resources, is refused: "Infra stack 'acme-prod-eks' in 'prod' is Kubernetes Cluster 'acme-prod-eks', so it changes only through that cluster". Relay it and use the cluster's commands, or Let Go if the person wants the stack. Never work around it. Checking the stack for drift stays open.

## The commands and tools

```
planton infra cluster plan -f <file>                 # what applying would do; writes nothing
planton infra cluster apply (-f <file> | <name>) -m "<why>" --plan-digest <d>
                                                     # applies exactly the plan shown and follows it to Ready;
                                                     # --yes or the digest consents; --keep / --adopt Kind/name
planton infra cluster status <name> [-w]             # where it stands, its steps, the kubectl command
planton infra cluster update <name> --to-latest      # Planton's newest chart
planton infra cluster reconcile <name>               # put back what changed outside Planton
planton infra cluster destroy <name>                 # out of the cloud; the record stays
planton infra cluster delete <name>                  # remove the record once nothing runs
planton infra cluster let-go <name>                  # the stack becomes the team's own
planton infra cluster retry <name>                   # rerun a failed run from what failed
planton apply -f <file>                              # one call; nothing destroyed, never in a protected environment
```

`--env` names the environment for a cluster by name; a file names its own (`metadata.env`). `status` exits 0 ready (or, without `-w`, still moving), 1 failed or never created, 3 awaiting approval or not found.

| Tool | Use |
|---|---|
| `plan_kubernetes_cluster` | `org`, `env`, `name`, and `manifest` (the document or its spec) or `source` (`chart_move`, `reconcile`, `removal`). Read-only |
| `apply_kubernetes_cluster_plan` | The same inputs, `plan_digest`, `confirm`, `message` when an approver reviews it, `keep` and `adopt` rows. Destructive: their yes first |
| `get_kubernetes_cluster` | By `id`, or `org`, `env` and `name`: the phase, steps, failure, waiting request, connection, version, chart, `kubectl_command`, `serving`. Call it again to follow; there is no streaming tool |

## What Planton creates

| Cloud | In the person's account |
|---|---|
| EKS | A VPC across Availability Zones with public and private subnets and a NAT gateway in each, the cluster (access entries, audit logs, deletion protection), a managed node group the cluster autoscaler grows, metrics-server and the EBS CSI driver, and the edge: Istio on Gateway API behind a Network Load Balancer, a Let's Encrypt wildcard certificate for `*.<servicesDomain>`, ExternalDNS writing the cluster's own Route 53 zone |
| GKE | A VPC network and subnet with Cloud NAT, a regional Standard cluster with private nodes, Dataplane V2 and Workload Identity, a node pool the autoscaler grows, and the edge: GKE's Gateway controller, cert-manager with a Let's Encrypt wildcard certificate, ExternalDNS writing the cluster's own Cloud DNS zone |
| AKS | A resource group, a virtual network with a NAT gateway, a Log Analytics workspace for Container Insights, the cluster with a system and a user node pool across zones and Entra ID sign-in through the admin group, and the edge: Istio on Gateway API, cert-manager with a Let's Encrypt wildcard certificate, ExternalDNS writing the cluster's own Azure DNS zone |

Every cluster publishes a Kubernetes connection, which Planton's dashboard, `planton kubectl` and service deploys reach it through. A cluster becomes the Kubernetes default of the environment it's built in, unless that environment already has its own; the plan's reaches name any services that move.

## The common worries, answered truthfully

| The person asks | The answer |
|---|---|
| "What will this create, and can I see it first?" | The table above, in their cloud's row, and the plan's rows name every resource before anything runs. Nothing is created until they say yes to that plan |
| "What will it cost?" | The plan's cost statement, quoted as written: what the cluster costs each month, and what that figure leaves out (data through NAT and load balancers, log ingestion, volumes and load balancers their workloads create later). The control plane fee, the nodes and the NAT gateways are most of it. Never quote a number the plan didn't give. Cheaper knobs exist (`singleNatGateway`, Spot, smaller nodes, AKS `free` tier for tests); each trades away resilience, so say what it trades |
| "What can the add-ons do in my account?" | Each add-on gets only what it needs. ExternalDNS changes records only under the services domain; cert-manager answers only the DNS challenge for it; the EKS cluster autoscaler resizes only this cluster's node groups. On Google Cloud ExternalDNS and cert-manager sign in as their own Kubernetes service accounts (no key) with the DNS role on the project, since Cloud DNS grants nothing narrower and the services zone is the only zone the cluster makes there. On Azure each runs as its own managed identity holding DNS Zone Contributor on the services zone only. The plan shows each grant with its reason |
| "Our connection can't create IAM roles freely. Is that a problem?" | On AWS and Azure, Cluster add-on permissions lets the connection write the add-ons' roles only inside a fence the cloud enforces (`infra.connecting-clouds.md`, "Cluster add-on permissions: the fence"); it's the person's choice, made on the connection, never mid-create. On AWS without it, they create the three policies themselves from the plan's commands and name them in `addOnPolicies`, and the add-ons' roles attach those instead |
| "Does Planton keep a kubeconfig or a key to my cluster?" | No. The published connection signs in through the cloud connection, keyless where the cloud allows, and a person's own kubectl goes through their own cloud sign-in |
| "Will this touch my company's domain?" | No record it already holds changes. The cluster creates the services subdomain's own zone; the parent zone needs one NS record for that subdomain, listing the new zone's name servers. Read the plan: if it doesn't create that record, the person adds it in their DNS, and the certificate can only be issued once it exists. `get_kubernetes_cluster`'s `serving.delegation` gives the exact record and whether public DNS sees it yet |
| "Can my team change it in the console or by hand?" | Through the cluster, always: every change is a plan with its cost and permissions, and in a protected environment a request. The cluster's stack refuses direct edits so the two never disagree. A change made in the cloud by hand shows as drift and Reconcile puts it back |
| "How do I get rid of it?" | Turn deletion protection off and apply, then Destroy: every resource goes and the plan names what deployed there. Then Delete removes the record. Or Let Go keeps everything running as their own stack |
| "What if creating it fails halfway?" | The status names the step, the cloud's own reason and what to do. What applied stays applied; Retry reruns from what failed |

## What never to do

- Never compose a chart for a cluster the spec can build, and never install Planton's cluster as a chart.
- Never apply a cluster before the person saw its plan and said yes, and never compute its cost yourself.
- Never put a company's own domain in `servicesDomain`.
- Never change a cluster's stack or its resources through `planton infra stack` or component commands; use the cluster's own, or Let Go on the person's word.
- Never turn deletion protection off as a side step: it's its own plan, shown and agreed.
- Never hand out or store a kubeconfig; run the cloud's own command for the person.
