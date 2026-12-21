# Wiring Resources Together

Charts rarely stand alone — a VPC feeds subnets, subnets feed a cluster, a
cluster feeds add-ons. Planton resolves these links at deploy time using a
dependency graph built from your references.

This file covers values that RESOURCES produce (`valueFrom`). Values that
OPERATORS manage — credentials and org/env config — are the other reference
family, `$var`/`$secret` (`infra.config-references.md`). One test tells them
apart: if deploying something creates the value, wire `valueFrom`; if a
person or team owns the value, reference it from the config manager.

References are not fenced by the chart: at deploy time a reference resolves
against everything deployed in the organization and environment, so a chart
can wire to resources another chart created. The "References cross chart
boundaries" section below is the judgment that prevents the single worst
wiring failure — asking the user to hand-copy a value the platform already
knows.

## valueFrom — the primary wiring mechanism

When resource B needs an ID or ARN that resource A creates after deployment,
never paste a literal. Reference A's output:

```yaml
spec:
  vpcId:
    valueFrom:
      kind: AwsVpc
      name: "{{ values.env }}-vpc"
      fieldPath: status.outputs.vpc_id
```

Rules:

- **kind** — PascalCase catalog kind of the producer.
- **name** — must match the producer's `metadata.name` exactly (including
  template expressions — both sides must render to the same string).
- **fieldPath** — `status.outputs.<outputName>`. Both snake_case
  (`status.outputs.vpc_id`) and camelCase (`status.outputs.vpcId`) are
  accepted: the validator tries the exact proto field name first, then
  converts camelCase to snake_case. The schema report's `outputs[]` lists
  the camelCase names; presets mostly write snake_case. Either resolves
  to the same output — pick one style per chart and stay consistent.

Fields typed `string | valueFrom` in the schema report accept either a plain
string or the `valueFrom` block above.

### Which kinds a field accepts

The schema report and the kind reference page list, for each such
field, the kinds it composes from and the output each one gives
(`references: AwsS3Bucket (status.outputs.bucket_arn), AwsCloudwatchLogGroup
(status.outputs.log_group_arn), ...`). Read them there:

- A field with one listed kind is its default: `kind:` and `fieldPath:` may
  be left out.
- A field with several listed kinds needs `kind:`; `fieldPath:` may be left
  out when that kind is listed once, and must name one of its outputs when it
  is listed more than once (a GCP subnetwork's primary range or one of its
  secondary ranges: `status.outputs.secondary_ranges.0.ip_cidr_range` --
  appending a list index or map key to a listed output is fine).
- Naming a listed kind with a different output is refused: the listed output
  is the one the kind is proven to consume (an ARN, not a name).
- A kind the field does not list still works with an explicit `kind:` and
  `fieldPath:` when the value fits.

A reference whose grain matters is split into named arms rather than a
selector: an External Secret's store is `storeRef.secretStore.name` or
`storeRef.clusterSecretStore.name`; a cert-manager issuer is
`...issuer.name` or `...clusterIssuer.name`. Pick the arm, and its kind is
implied.

### A secret output (a credential the producer generates)

Some outputs are secrets the producer creates: an Auth0 client's
`client_secret`, an AWS IAM user's `secret_access_key`, a registry's
`admin_password`. The kind's reference page marks them `(sensitive)`
in its Outputs table. On Planton such an output never holds the value: the
deploy stores it in the organization's secret store and the output holds a
reference (`$secret/@<env>/<kind>-outputs-<name>/<output>`), which the
runner resolves wherever another resource reads it. So:

- Wire it with `valueFrom` like any output, but only into a SENSITIVE field
  (a workload's `env.secrets[]`, a `(sensitive)` spec field). A `valueFrom`
  of a secret output in a plain field (`env.variables`) is refused before
  anything is created, naming the field.
- Never ask the user to copy the value into a `$secret` by hand; the
  platform already keeps it there.
- Deleting the producer is refused while a resource still reads its secret,
  naming the reader; destroy or re-point the reader first.

### Nested valueFrom

Some fields nest the reference one level deeper (e.g. route targets):

```yaml
routes:
  - destinationCidrBlock: 0.0.0.0/0
    targetType: internet_gateway
    targetId:
      valueFrom:
        kind: AwsInternetGateway
        name: "{{ values.env }}-igw"
        fieldPath: status.outputs.internet_gateway_id
```

## Finding output field paths

The planton-infra-catalog skill answers this class fastest: the producer
kind's reference page lists every output leaf in its `## Outputs` table,
and its `## References` / `## Referenced By` tables answer the wiring
question in BOTH directions — what this kind can point at, and what can
point at it — a class no schema dump carries (`reference-graph.yaml` for
catalog-wide edges). One or two file reads usually settle both the leaf
and the wiring direction.

When no catalog pack is reachable, or to drill one leaf's exact contract:

1. Run `planton explain <ProducerKind> -o json`.
2. Read the `outputs` array — each entry's `name` is the leaf under
   `status.outputs.`.
3. When the organization's own charts are reachable inside your filesystem
   boundary (a checkout or workspace you were given carries them),
   cross-check by grepping their `valueFrom` blocks for that kind. Never go
   looking beyond the boundary — the explain report alone is sufficient.

Build errors for bad references are explicit: `Invalid valueFrom references:
Field 'no_such_output' not found in …Outputs for kind: …` — fix the
`fieldPath` leaf to match the schema report, not the provider's API docs.

## References cross chart boundaries — look before you expose a param

Deploy-time resolution is a lookup over the organization and environment's
whole deployed estate — kind + resource name (+ environment), never "is the
producer in this chart". A resource in one chart can therefore reference a
VPC, a cluster, a gateway, or a zone that a DIFFERENT chart deploys — in
this workspace, or one deployed weeks ago.

**The rule: a value some other resource produces is wired by reference,
never collected from the user.** Exposing a param whose value the user must
copy out of another chart or the console ("paste the gateway id here") makes
the user do the platform's job — it is the failure class this section
exists to prevent. Before ANY param whose value is an id, ARN, endpoint, or
name that infrastructure produces, run this check in order:

1. **This chart** — the producer is here: plain `valueFrom`, same as always.
2. **The workspace's other charts** — the producer lives in a sibling chart
   of this workspace: write the same `valueFrom`, with `name` matching the
   producer's `metadata.name` expression (see the naming nuance below).
3. **The org's existing estate** — the producer was deployed by an earlier
   chart or by hand: ground it with the CLI (`planton search
   infra-components --all-envs`, whose KIND column names each deployed
   resource's kind; `planton get <kind> <name>`; `planton infra stack
   list`) and reference the real deployed name.
4. **Only when all three come up empty** is a param honest — and even then,
   prefer a param that names the RESOURCE (`vpc_name`) feeding a `valueFrom`
   expression over a param that carries a raw id the user must go find.

### Cross-chart mechanics (what changes, what does not)

- **The block is identical** — `kind`, `name`, `fieldPath`; nothing marks a
  reference as cross-chart. The DAG treats an out-of-chart producer as an
  external reference node: it deploys nothing and creates no ordering edge.
- **Names must match the DEPLOYED name.** When both charts deploy into the
  same environment and both write env-prefixed names, the SAME expression on
  both sides renders identically — the shared chart's
  `"{{ values.env }}-cluster"` is exactly what the app chart's reference
  renders to. Reference names are slug-normalized the same way resource
  names are: every run of characters that is not a lowercase letter or digit
  becomes one hyphen, dots and underscores included (a zone named
  `example.com` is matched as `example-com`, a name `db_main` as `db-main`),
  so reference the name as authored and let the platform normalize.
- **`env` reaches across environments.** A reference resolves in the
  deploying environment by default; set `env` explicitly to consume a
  producer that lives in another environment (a shared cluster in `shared`
  consumed by an app in `dev`).
- **Ordering is YOUR duty across charts.** Inside one chart the reference
  creates the deploy-order edge; across charts there is no edge — the
  producer must already be deployed when the consumer deploys. Compose
  producers-first, finish and deploy the shared chart before the app chart,
  and say the order out loud when handing off.
- **Only `string | valueFrom` fields carry references** (the explain report
  and the kind's reference page mark them). A plain string field cannot
  hold a reference — for those, ground the literal with the CLI rather than
  asking the user.
- **The build validates the reference's SHAPE, not its target's existence**:
  kind known, field path real on that kind. A green build does not prove the
  producer is deployed — the deploy resolves it, so name the assumption when
  the producer lives outside the workspace.

### Worked example — the shared gateway

A shared-infrastructure chart deploys the cluster and its gateway; an app chart
routes `api.example.com` through that gateway. The app chart never asks the
user for the gateway's identity — its route references it:

```yaml
# app chart, templates/route.yaml — the Gateway lives in the SHARED-INFRASTRUCTURE chart
spec:
  parentRefs:
    - name:
        valueFrom:
          kind: KubernetesGateway
          name: "{{ values.env }}-gateway"   # the shared chart's exact name expression
          fieldPath: status.outputs.gateway_name
```

The same shape wires an app's security group to a shared VPC
(`kind: AwsVpc … fieldPath: status.outputs.vpc_id`), a workload's DNS to a
shared zone, an app database to a shared subnet group. If you catch yourself
writing a param called `vpc_id`, `cluster_arn`, or `gateway_host` — stop;
that is a reference.

## DAG semantics

The platform builds a directed acyclic graph from two edge sources — every
`valueFrom` link AND every `metadata.relationships` entry — and deploys
resources in topological order.

Implications for chart authors:

- A producer inside the chart gets a real ordering edge. A producer OUTSIDE
  the chart renders as an external reference node — no manifest, no edge —
  and resolves at deploy time from the org's deployed estate, so it must
  already exist by then (see "References cross chart boundaries" above).
- Circular references fail at build time.
- Resources with no incoming references start first, in parallel — at most
  four resources hold work at once per run, so a wide layer fills the four
  slots and the rest start as slots free up.
- Undeploy walks the same graph in reverse: each resource is destroyed only
  after everything that consumes it, so a cluster outlives the workloads on
  it.
- An edge waits for the producer's deploy, and a deploy ends when its apply
  does. A kind whose apply waits for its resource to be usable says so in
  its reference page (a database cluster waits until it reports ready). A
  run handed to an operator (a database backup, a restore) is different:
  its module's apply returns once the operator accepts it, and the run's
  outcome is the object's status. A kind that declares its run outcome (a
  MongoDB backup or restore) has its deploy end with that outcome: the job
  shows the run running, succeeds when it is ready, and fails with the
  operator's reason when it fails, so a consumer ordered after it starts only
  once the run worked (`get_infra_job` carries the outcome in
  `status.run_outcome`). A failed run is never retried under its name:
  change its spec, or declare a new one. A live migration is not a run (it
  syncs until someone finalizes it): it counts as deployed once the
  operator accepts it, so put the work that needs its result in a later run,
  and start it once its status reads what the kind's reference says (a
  ClusterSync's `status.state`). The order resources appear in a chart file sets no
  order; only the edges above do.

## metadata.relationships — real ordering edges

Relationships create REAL dependency edges: a resource with a `runs_on` or
`depends_on` relationship does not start until its target has deployed
successfully.

```yaml
metadata:
  name: "{{ values.env }}-istio"
  relationships:
    - kind: AwsEksCluster            # PascalCase kind of the target
      name: "{{ values.env }}-cluster"  # target's exact metadata.name
      type: runs_on                  # runs_on | depends_on | uses | managed_by
```

The `name` must match the target's `metadata.name` exactly (same template
expression on both sides). Choosing between the two mechanisms:

- **`valueFrom`** when a spec field needs a value the producer creates — it
  carries the data AND the edge.
- **`relationships`** when the dependency is real but no spec field carries a
  value — the canonical case is Kubernetes workloads that must wait for their
  cluster (see `infra.kubernetes-on-cluster.md`), or an operator that must install
  before the instances it serves.

A relationship never substitutes for `valueFrom` when a spec field needs the
actual value.

## metadata.group — the author's concern, drawn as a tray

`metadata.group` is a slash path naming a concern (`infrastructure/networking`,
`platform/certificates`). It draws as a tray inside the room its members live
in and never affects deploy order. The platform already draws accounts,
networks, and clusters, so a group never restates them; a tray of one is not
drawn. When to use it and how it composes: `infra.diagrams.md`.

Relationship types change the picture too: only `runs_on` can place a resource
inside its target; the others draw a line (`infra.diagrams.md`).

## Common wiring mistakes

| Mistake | Fix |
|---------|-----|
| Hardcoded VPC ID, or any ID a resource in the boundary creates | valueFrom to the creating resource. An ID nothing in the boundary creates -- the AWS account, Google Cloud project, or Azure subscription a connection opens -- stays a literal or a param |
| A param collecting another resource's output (`vpc_id`, `gateway_host`) | The references-before-params check above — wire it, in-chart or cross-chart |
| Mismatched name between producer and consumer | Same template expression on both sides |
| Wrong output leaf (`vpc_id` vs `vpcId`) | Schema report (a grep of the organization's charts only when they are in your boundary) |
| Referencing a conditionally omitted resource | Wrap the consumer in the same `{% if %}` or ensure the producer always renders |
