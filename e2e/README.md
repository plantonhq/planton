# Planton E2E Test Framework

End-to-end tests that deploy real infrastructure using Planton IaC modules and
verify the results against real providers.

## What This Framework Does

Every Planton kind ships with Pulumi and Terraform modules that create
cloud infrastructure. These E2E tests prove that those modules actually work by
executing the full lifecycle against real providers:

1. **VALIDATE** -- load the manifest and build the IaC input
2. **DEPLOY** -- run the IaC module (Pulumi up or Terraform apply)
3. **VERIFY-OUT** -- check that outputs are populated
4. **VERIFY-RES** -- confirm resources exist using provider-native tools
5. **DESTROY** -- tear down all created resources
6. **VERIFY-CLN** -- confirm resources are gone

If any phase fails, the framework still attempts DESTROY to avoid leaking
resources.

When a kind has dependencies (see "Kind Dependencies" below), the
framework wraps this lifecycle with a **DEPENDENCIES-UP** phase before VALIDATE
and a **DEPENDENCIES-DOWN** phase after VERIFY-CLN (teardown in reverse order).

**IDEMPOTENCY phase (per-provider opt-in):** when a provider's E2E profile
sets `assert_apply_idempotency: true`, every lifecycle gains an IDEMPOTENCY
phase right after DEPLOY: the runner re-plans the just-applied configuration
(`terraform plan -detailed-exitcode` must exit 0 / `pulumi preview
--expect-no-changes`) and fails the lane on any pending change. A dirty
second plan means the module and the provider disagree about applied state —
the send-omitted-value and Optional+Computed echo defect classes, which
users otherwise meet as a perpetual diff on every re-apply (first live
catch: the Identity Platform config's server-materialized
`sign_in.phone_number` block). The gate covers the kind under test
only; prerequisite fixtures belong to other kinds' contracts. Arm it per
provider after the catalog's known no-op re-plan classes are burned down.

**REFRESH-CLEAN phase (per-kind opt-in):** when a kind's E2E profile sets
`assert_refresh_clean: true`, every lifecycle gains a REFRESH-CLEAN phase
right after VERIFY-RES. A refresh right after the apply (`tofu plan
-refresh-only`, `pulumi refresh --preview-only`) must report no setting
changed, judged by the rule the platform's drift check reads drift by
(`pkg/iac/driftsettings`): a value only the provider computes is never a
setting. A module whose provider fills in values after a create would
otherwise read "Drifted" after every deploy (first catch: a Cloudflare
Worker's deployment, whose `created_on`, `source` and
`annotations.workers_triggered_by` the provider writes on its next read).
When the provider's harness implements `provider.OutOfBandChanger`, the
phase then changes one declared setting through the provider's API, requires
the refresh to report it, and applies to put it back. Arm it kind by kind as
each is proven.

**The gate also catches OUTPUT-ONLY drift — an exported attribute whose
read-back form differs from its apply-time form.** `terraform plan
-detailed-exitcode` exits 2 for a plan whose only change is `Changes to
Outputs` (zero resource changes), and some provider attributes are stored
as the user's input at apply but read back normalized on the first refresh
— typically a short name flipping to the fully qualified resource path
(twice-seen: an Eventarc trigger's `name`, a Spanner instance's `config`
flipping to `projects/{p}/instanceConfigs/{c}`). The resource itself
re-plans clean (the provider diff-suppresses the attribute); only the
module OUTPUT drifts, which users meet as a perpetual "changes to outputs"
on every re-apply. The remedy is never to silence the gate: export a
module-derived value (built from spec/identity), or normalize the
attribute to the form the output contract documents — in BOTH engines, so
outputs stay byte-identical.

## Directory Layout

### Kind E2E Structure

Test scenarios, profiles, and fixtures live **next to their kinds** at the
kind root's `e2e/` level:

```
catalog/{provider}/{kind}/
  e2e/
    manifest.yaml          <-- the canonical validated example manifest
    profile.yaml           <-- E2E profile (tier, status, provisioners, timeout)
    scenarios/             <-- test scenario manifests
      minimal.yaml
      with-probes.yaml
      with-hpa.yaml
    prerequisite.yaml      <-- optional: this kind's install profile, used when it
                               is itself a prerequisite of another kind
  iac/
    pulumi/                <-- Pulumi module
    tf/                    <-- Terraform module
  v1alpha1/
    spec.proto
```

### Provider Harness Structure

Each cloud provider has a harness that manages test infrastructure and
verification, plus a provider-level E2E profile:

```
catalog/{provider}/aa_e2e/
  profile.yaml             <-- Provider E2E profile (credentials, substrate, tools)
  harness.go               <-- Provider lifecycle (setup/teardown)
  verify/                  <-- Resource verification logic
```

For Kubernetes, the harness creates a `kind` cluster and uses `kubectl` for
verification.

## Kind Dependencies

Some kinds need other resources installed before they can be applied -- an
operator that owns their CRD, or the CRDs themselves. The harness deploys these
dependencies before the kind under test and tears them down in reverse
order afterward, resolved by `ResolveDependencies`
([dependencies.go](framework/runner/dependencies.go)) from the proto registry.
Each dependency deploys on its own kind's engine, whatever engine the lane under
test runs: on Pulumi when the kind has a Pulumi module (every kind that declares
no engines), otherwise on the HCL lane in a disposable working copy of its
`iac/tf` module with local state -- so an OpenTofu-only kind (every Stripe kind)
can be a prerequisite. The HCL arm runs the lane's binary, so a kind that
declares OpenTofu alone is refused under `PLANTON_E2E_TF_BINARY=terraform`, as
its own lane is. When an HCL dependency's destroy fails, its working copy is
kept and named in the error: it holds the only record of what is still live.

Each kind declares its prerequisites in the proto registry
(`CatalogKindMeta.prerequisites` in `catalog_kind.proto`). The
harness resolves them transitively and installs each one using, in order of
preference, a consumer-scoped override at the consuming kind's
`e2e/prerequisites/<dep>.yaml` (for when the same prerequisite kind needs a
different install shape per consumer — e.g. GcpGlobalAddress as an EXTERNAL
VIP for a forwarding rule vs an INTERNAL VPC_PEERING range for a service
networking connection), then the dependency's `e2e/prerequisite.yaml` (its
published install profile), then its `e2e/scenarios/minimal.yaml`. Declaring
`prerequisites: [X]` is all that is needed -- no per-kind wiring.

**Transitive prerequisites resolve against the kind under test, not against
intermediate dependencies.** If kind A depends on B and B depends on C, the install
manifest for C is looked up under A's `e2e/prerequisites/c.yaml` (then C's published
profile), NOT under B's consumer-scoped overrides. So when B's install profile
references a specifically shaped C (e.g. a GKE cluster prerequisite referencing a
subnetwork with named secondary ranges), the consuming kind A must ship its own
consumer-scoped copy of that transitive prerequisite with matching `metadata.name`s —
B's consumer-scoped shape does not carry over.

**Cloud SQL chain note:** `GcpCloudSql` declares
`prerequisites: [GcpServiceNetworkingConnection]`, so every instance/database/user
scenario transitively installs VPC → VPC_PEERING range → connection before the
instance. The Cloud SQL kinds ship consumer-scoped overrides for those three
prerequisites with `${E2E_RUN_ID}` in the cloud-side VPC and address names (fixed
`metadata.name` for FK resolution) so parallel runs and stale orphans from a
half-finished teardown do not 409 on recreate.

**Agent Substrate chain note:** the worker pool, sandbox config and CSI
driver config kinds declare `prerequisites: [KubernetesAgentSubstrate]`, whose
published install profile names `KubernetesNamespace, KubernetesSeaweedFs,
KubernetesSecret` in its annotation, in that deploy order: the Secrets the
control plane reads must be in `ate-system` before it starts. Install-manifest
edges must be kind names, so each consuming kind ships consumer-scoped copies
of the control plane's namespace, store and store-key fixtures under its own
`e2e/prerequisites/`, with the `metadata.name`s the profile references.

*Example:* every Gateway API kind declares `KubernetesGatewayApiCrds`, so the
harness installs the Gateway API CRDs (experimental channel, version-pinned)
before applying a GatewayClass / Gateway / route / ReferenceGrant. The Tier 3
operator-dependent kinds (Postgres, Kafka, ...) likewise declare their
operator kind, which installs from the operator's `scenarios/minimal.yaml`.

### Dependency lifecycle robustness (asynchronous producer cleanup)

Two behaviors in the runner exist because cloud-side cleanup is not always
synchronous with the IaC engine's view of it (first hit: the Cloud SQL →
service networking connection chain):

- **Dependency destroys retry with backoff** (6 attempts, 60s apart, in
  [dependencies.go](framework/runner/dependencies.go)). Deleting a Cloud SQL
  instance returns minutes before the service producer releases its hold on
  the service networking connection; until then the connection destroy fails
  with "Producer services are still using this connection". Skipping past
  that failure is worse than an orphan: the framework would then force-delete
  the VPC, stranding a producer-side connection record that poisons the next
  scenario's same-named prerequisite chain (its connection create silently
  attaches to the stale record and no peering ever materializes).
  **A prerequisite whose producer release is measured in TENS OF MINUTES
  can declare its own wider budget** via `planton.dev/e2e-teardown-attempts:
  "N"` on its install manifest (total attempts, same 60s spacing) — the
  global default stays tight so genuinely failed teardowns keep reporting
  fast. Know the class boundary before reaching for it: the Cloud SQL
  chain's connection hold, historically ~4 minutes, was live-measured
  UNRELEASED after 43 minutes of solo-verified retries (2026-08-12) — for
  an EPHEMERAL fixture chain that unbounded wait buys nothing, so the
  fixture instead sets `deletionPolicy: ABANDON` on the connection: the
  teardown succeeds instantly, the (scenario+run-scoped, never-reused) VPC
  delete clears the consumer-side peering, and the producer record is
  unreachable, unbillable residue GCP reaps on its own schedule — the
  undeletable-classes zero-orphan posture, chosen at the fixture, never
  forced on customers (the kind's own DELETE semantics stay live-proven).
  The ghost-poisoning above was ALSO live-confirmed the same day: after a
  budget-exhausted teardown force-deleted the VPC, the NEXT scenario's
  same-named fresh chain deployed clean but its connection teardown failed
  "still using" with zero producer instances ever attached — the fix is
  scenario-scoped cloud-side names (`${E2E_SCENARIO}` beside
  `${E2E_RUN_ID}`) on the chain's VPC and range, so no scenario ever
  recreates a predecessor's name.
- **Pulumi dependency deploys run `pulumi up --refresh`** ([pulumi.go](framework/runner/pulumi.go)).
  (An HCL dependency needs no refresh: it deploys fresh, in its own working
  copy, for every scenario.) Pulumi dependency stacks are keyed by run id, so every scenario in a run reuses the
  same stack name; if an earlier scenario's teardown half-completed, stale
  state would otherwise make a later `up` a silent no-op while the actual
  provider resource is gone.

The SCENARIO's own DESTROY phase (distinct from the fixture-chain teardown
above) is single-attempt by default — a destroy failure is usually a real
module or provider bug and must fail loudly. A scenario whose resource class
carries a CLOUD-SIDE delete guard (the provider's DELETE is refused for a
bounded window no matter how correct the module is) opts into bounded destroy
retries with the reason-carrying `planton.dev/e2e-destroy-retry` annotation
on the scenario manifest ([runner.go](framework/runner/runner.go): full
destroy re-runs 60s apart under a 15-minute budget, each retry printing the
declared reason into the lane log). First user: Cloudflare email-routing
destination addresses, whose delete answers 400 code 2032 "created too
recently" until ~10 minutes after create (measured 2026-08-26: refused at
9m14s, accepted at 10m15s). An empty annotation value does not opt in —
state the guard, its error signature, and the measured window.

The deploy side has the same twin, `planton.dev/e2e-deploy-retry`, for a
create the cloud refuses for a while after something it depends on was
created, with no state a module could wait on, and which the kind's GUIDE
already tells a person to re-apply (a full deploy re-runs 60s apart under a
6-minute budget). First user: a Vertex AI Search filter or boost control,
which Google refuses with "Unsupported field" for a field its data store's
new schema indexes on four first applies in six, and accepts the same apply a
minute later.

**Run ONE live-lane process at a time per provider account.** Two `go test`
processes hammering the same provider API concurrently can push a create into
the retry path of the provider's HTTP client: the first POST lands
server-side but the client sees a transient error, the automatic retry POSTs
again, and a non-idempotent create answers "already exists" (Cloudflare zone
error 1061, live-caught 2026-08-26 when two engine lanes ran as parallel
processes) — the lane then fails its OWN fixture create against its own
run-scoped name, which looks impossible from the log. Keep processes
sequential.

Inside one process, a provider's test may run kinds side by side; GCP does
(`runner.LaneScheduler`, bounded by the provider profile's
`max_concurrent_tests`). Three things make that safe, and a new provider that
adopts it needs all three:

- **Each kind gets its own run id** (`runner.LaneRunID`, the same eight
  characters as the process's). A fixture file is shared: a prerequisite
  resolves from the producing kind's `prerequisite.yaml` or
  `scenarios/minimal.yaml` whichever kind composes it, so with one id per
  process two kinds expand its `${E2E_RUN_ID}` to the same name at the same
  moment. A test that stages something under a run-id name before the runner
  starts (GCP's Cloud Function source bucket) names it with the kind's id.
- **A kind whose files fix a name runs alone.** `runner.LaneAdmissionFor`
  reads every document a kind's lanes deploy -- its scenarios and their
  prerequisite chains -- and a document with no `${E2E_RUN_ID}` sends the
  kind to run with nothing else running, naming the file. The check is
  textual and per document; a document that tokenizes one name but fixes
  another passes it, so tokenize by reading the file. A document that
  creates nothing under a name of its own (a service networking peering on
  a run-scoped network, a database user named by a run-scoped service
  account, connections registered on a run-scoped cluster) says so with
  `planton.dev/e2e-names-nothing: "<why>"` and passes; the reason is the
  review, so a document that does name something never carries it.
- **Singletons and scarce quota take a class.** A scenario annotated
  `planton.dev/e2e-exclusive: <class>` never runs beside another kind naming
  the same class, and a kind's two engines take turns in it. GCP's classes:
  - `gcp-project-vcpus`: the VM-running kinds (GKE clusters and node pools,
    Dataproc, Compute instances and managed instance groups, Workbench
    notebooks, Colab runtimes). The lane project holds few vCPUs across all
    regions -- read `CPUS_ALL_REGIONS` live, it moves as the project ages --
    so they run one at a time.
  - `gcp-rag-engine-config`: a location's one RAG Engine configuration.
  - `gcp-model-armor`: the project's one Model Armor floor and the templates
    it constrains.
  - `gcp-fleet-second-project`: the second project's one fleet and every
    feature, scope and membership written into it.
  - `gcp-vertex-gpu-serving`: Model Garden deployments, because the project
    serves two GPUs of a type.
  - `gcp-bigquery-project-assignment`: a project's query jobs go to one
    reservation at a time.
  - `gcp-autokey`, `gcp-binauthz-policy`: a project's one Autokey
    configuration (and the key handles that need it), and its one Binary
    Authorization policy.
  - `gcp-network-pairs`: the kinds whose lanes hold two networks each,
    against the project's five.

  A Kubernetes class:
  - `percona-mongodb-crds`: the Percona MongoDB operator and the four kinds
    that install it as a prerequisite. The operator's definitions are
    cluster-wide, every one of these kinds installs or changes them, and the
    operator's refusal scenarios prove no definition was written: run beside
    one another, one kind's install reads as another's write.

  A kind takes its classes before its slot, so kinds queued behind a class
  never hold the slots the other kinds run in.

Pulumi stacks are created with `--no-select` and never selected (every
command names its stack), because selecting writes one record per module
folder that every lane deploying from it shares; stack names carry the whole
engine-scoped run id. Each lane's progress lines go through its own test log,
so `go test -v` labels them by lane.

The concurrency inside the process meets the same API retry class the rule
above describes: an "already exists" on a lane's OWN run-scoped name is that
signature, not a module defect. Re-run the lane alone before concluding
anything from it.

Verifiers that read a resource through a *different* API than the one that
created it should poll briefly before declaring it absent (see the
service-networking-connection verifier: the peering is created via the
Service Networking API but read back through the Compute API, and that
cross-API view is eventually consistent).

**Dependency stack names are digest-capped — never truncate a stack name at a
call site.** `GenerateStackName` caps names at 50 chars by replacing the tail
with a short digest of the full name, because the tail is exactly where
uniqueness lives (a multi-instance install profile's `-a`/`-b`/`-c` instance
suffix and the run id). The live-caught failure class this kills: three
same-kind install-profile instances whose names truncated identically shared
ONE dependency stack, so each successive `pulumi up` silently REPLACED the
previous instance's provider resource — the kind under test then failed
with a stale resolved reference ("InvalidSubnet ... does not exist" moments
after the fixture "deployed and verified"), and teardown destroyed one stack
then burned its full retry budget on "no stack named" ghosts. That signature
— a fixture that verified cleanly, a component create rejecting the fixture's
id, and repeated "no stack named <truncated-name>" destroys — means stack-name
collision, not a module defect.

**Undeletable resource classes redefine "zero orphans".** Some GCP resources
have NO delete API — KMS key rings and crypto keys are the canonical class:
destroy removes a ring from state only, and destroys a key's *versions*
(disabling rotation) while the key object persists forever. For these
classes: (1) every cloud-side name MUST carry `${E2E_RUN_ID}` — the leftover
objects are permanent, so a fixed name can never deploy twice; (2) the
verifier's absent-check asserts the honest destroyed posture (all key
versions `DESTROYED`/`DESTROY_SCHEDULED`, rotation off) instead of absence;
(3) the post-run sweep expectation is "no ACTIVE material", not "no objects"
— run-scoped rings/keys accumulate in the test project as inert, zero-cost
residue by GCP design. Do not hand-sweep them; there is nothing to sweep.
(4) A kind whose PREREQUISITE is undeletable gets ONE live scenario:
prerequisites redeploy per scenario with the same engine-scoped run id, so
a second scenario re-creates the just-"destroyed" (state-only) prerequisite
and 409s on its own leftover. Fold the arms into one scenario and record
the rest as offline-proven.

**Deletes that finalize asynchronously make FIXED cloud-side names 409 across
engines.** Some control planes acknowledge a delete before the name is
actually reusable (first hit: Cloud Scheduler jobs — the destroy returns, the
verifier's GET already 404s, yet a create of the same name minutes later can
still 409 `already exists`; Cloud Tasks goes further and documents a queue-ID
reservation of up to 7 days after deletion). The dual-engine runner recreates
every scenario back-to-back under both engines, so any scenario whose
cloud-side name is FIXED — including one that deliberately omits the explicit
name to prove the metadata.name fallback — sits exactly in this window. The
rule: the fallback-proof scenario carries `${E2E_RUN_ID}` in `metadata.name`
itself (the fallback then makes it the cloud-side name, proving the contract
without a fixed identifier); everything else carries the token in the spec's
explicit name field.

**Identifier classes that forbid hyphens take the `${E2E_RUN_ID_UNDERSCORE}`
token.** The engine-scoped run id carries a hyphenated engine suffix
(`-p`/`-t`), so the plain token cannot be embedded in fields whose character
class is letters/numbers/underscores only (first hit: a Vertex AI
`deployed_index_id`, which must start with a letter and forbids hyphens).
The runner expands `${E2E_RUN_ID_UNDERSCORE}` with every hyphen replaced by
an underscore ([tokens.go](framework/runner/tokens.go)); use it whenever a
run-scoped identifier lives in an underscore-only field. A field that takes
letters and digits only (an organization policy custom constraint's name)
takes `${E2E_RUN_ID_ALNUM}`, the run id with its hyphens removed. Do NOT fall
back to a fixed identifier to dodge the character class — see the next
paragraph for why that 400s.

**Dates a provider bounds take the run-clock token,
`${E2E_UNIX_TIME_PLUS:<offset>}`.** It expands to a Unix timestamp in
seconds: the lane's start plus the offset, written as days and then a Go
duration, either part optional (`30d`, `365d`, `1m10s`, `90m`). The clock is
read once when the lane starts and passed to every expansion in it, so the
scenario, its prerequisites and its second act all name the same instant, a
second act that repeats the token changes nothing, and a lane that runs late
in a long process still measures from its own start. A literal date is wrong either way once the provider bounds
it: Stripe refuses a promotion code's expiry or a tax registration's start
more than five years ahead (a far literal is refused today), and a near one
fails the day it passes. An object that destroy only forgets, and that the
vendor holds one of per place, must be left ended by the lane that made it:
Stripe keeps one tax registration per country or state until it has ended
(even a scheduled one blocks the next), so the tax-registration scenarios
start a minute after the lane and expire seconds later, and the next run
finds the place free. The base `e2e/manifest.yaml` is parsed as a typed example and takes no
token in a number field; it carries a near-future literal with a note on the
range the provider takes ([tokens.go](framework/runner/tokens.go)).

**Some holds are keyed by a user-chosen SUB-resource ID and survive deleting
the parent.** A Vertex AI DeployedIndex that is in a failed state or still
undeploying holds its user-chosen `deployed_index_id` with a 400 ("It will
be deleted automatically, please retry again later or use a different ID")
— and the hold survives DELETING THE PARENT index endpoint, so neither the
dual-engine back-to-back recreate nor a fresh prerequisite chain escapes a
fixed ID. This is a distinct class from the fixed-NAME 409s above: the held
identifier is a spec field, not a resource name, so the run-scoped token
must go into the spec field itself (`deployedIndexId:
planton_oss_e2e_${E2E_RUN_ID_UNDERSCORE}` — the live-proven shape).

**Retries cannot cover releases the cloud documents in HOURS.** The retry
budget is bounded (~6 minutes) on purpose: some cloud-side holds outlive any
reasonable wait — a direct-VPC Cloud Run service leaves a serverless address
reservation (`serverless-ipv4-*`) in its subnetwork for **1-2 hours** after
the service is destroyed, and until GCP garbage-collects it the subnetwork
destroy fails with `resourceInUseByAnotherResource` (the reservation itself
cannot be deleted — it is held by the serverless service agent). A scenario
whose prerequisite teardown depends on such a release must NOT run live:
record it as an E2E exclusion in the kind's `e2e/profile.yaml` with the
specific reason, and prove the surface offline instead. Fixed prerequisite
names make this worse (a stranded subnet collides with the next run), so any
scenario in an async-release blast radius should carry `${E2E_RUN_ID}` in its
prerequisites' cloud-side names. Probe-confirmed 2026-08-11: the hold applies
even to an IDLE service (never scaled, deleted seconds after create) and
equally to Cloud Functions Gen 2 (they run on Cloud Run infrastructure) — do
not expect a short-lived fixture to dodge it, and budget beyond the old
"1-2 hours" figure: the probe's reservation was still held at 2h35m and
released somewhere before the 4h mark. When in doubt, the 10-minute probe
is: scratch VPC + subnet, `gcloud run deploy --network/--subnet`, delete
the service, attempt the subnet delete and read the error.

### Resolving `valueFrom` references in composed scenarios

Before a scenario (or a prerequisite manifest) is applied, the runner resolves
every `valueFrom` reference in the spec against already-deployed
prerequisites ([refresolve.go](framework/runner/refresolve.go)): what each one
exports (`status.outputs.<key>`) and what its manifest declares (`spec.name`,
`metadata.labels.<key>`, read by proto field name), the way the control plane
resolves a reference against the stored resource. Resolution walks the
full spec tree — nested messages, repeated message elements such as
`backends[0].group`, and repeated ref fields themselves (a `repeated
StringValueOrRef` like a target HTTPS proxy's `ssl_certificates` resolves each
list element in place) — and honors an explicit `valueFrom.kind` when the
field has no `default_kind` (e.g. a URL map's `default_service` pointing at
either a backend service or a backend bucket). Top-level refs with a
field-level `default_kind` behave exactly as before; existing manifests are
unchanged.

### Scenario-declared extra fixtures (optional composition seams)

Registry `prerequisites` carry a strict meaning -- the parents a resource cannot
exist without -- and they double as deploy-ordering metadata, so **optional**
composition seams must never be encoded there: adding an optional kind to a
registry prerequisite list would force every downstream kind's fixture chain to
deploy it forever. When a scenario needs to live-prove an optional edge (a
subnet attaching a route table, a NAT gateway associating a public IP, a
network peering to a second network), it declares the extra fixtures itself via
the `planton.dev/e2e-prerequisites` annotation on the scenario manifest:

```yaml
metadata:
  annotations:
    # Kind names install through the kind's standard install profile;
    # repo-relative manifest paths deploy an EXTRA INSTANCE of their declared
    # kind (for scenarios needing more instances than the profiles provide).
    planton.dev/e2e-prerequisites: "AzureRouteTable, AzureNetworkSecurityGroup"
```

Kind-name entries join the registry prerequisite graph and deploy in
topological order, expanded through their own prerequisite edges and
deduplicated against the chain (one resource group serves everything);
entries the chain already deploys are skipped. Manifest-path entries deploy
in listed order after the kind-driven chain, each preceded by any of its own
transitive prerequisites not already deployed -- and always deploy, because
they exist precisely to add another instance; a path entry never substitutes
for the kind's install profile. The ONE exception: a path entry naming the
very FILE the kind-driven chain already resolved (the typical slip:
annotating the consumer-scoped override of a registry prerequisite) is
skipped, because an identical manifest is never a meaningful extra
instance -- before the resolver deduped this, the duplicate deployed one
stack twice and BROKE the Pulumi teardown (the second destroy retries
against a stack the first destroy removed, "no stack named ... found"
through the whole ladder; live-caught 2026-08-26 on a DLM role fixture).
The Terraform path MASKS the class -- destroying an already-empty state
succeeds -- so a duplicate that passes offline TF proofs still fails its
first live Pulumi lane. A scenario that needs a whole chain of its own (a
cluster on its own network, in the second project) ships each link as a
consumer-scoped override (`prerequisites/<kind>.yaml`) and lists the KIND
names: the chain then resolves to those files alone. Listing the same files
by path deploys each one's own registry chain beside it as well -- a
path-declared cluster also brought the registry's network and fixed-name
subnetwork into the lane, which sent the kind to run alone (live-caught
2026-11-21 on the GKE fleet chains). The resolver also honors the same annotation
(kind names only) on each prerequisite's OWN install manifest, ordering the
fixtures an install profile's `value_from` references compose BEFORE the
declaring kind -- recursively and cycle-checked. All fixtures join the same
transitive `value_from` reference resolution the registry chain uses, and
teardown runs in reverse across the merged chain. Every kind that appears in
the annotation needs a verifier and an install profile, exactly like a
registry prerequisite. Each prerequisite is verified the way the scenario
is: with the outputs of every prerequisite deployed before it, so a fixture
whose verifier proves it through what it composes with (a SandboxConfig
through the Agent Substrate control plane's API) proves itself as a fixture
too.

**A prerequisite may belong to another provider.** The runner reads each
prerequisite's provider from its kind's registry metadata: its install
profile and its Pulumi module come from THAT provider's catalog
(`catalog/<its provider>/<kind>/`), and THAT provider's harness verifies it.
A suite whose scenarios compose another provider's kinds lends the runner
that harness in its `TestMain` -- `runner.RegisterDependencyHarness("cloudflare",
cloudflaree2e.NewHarness())` in the Auth0 suite, whose custom-domain
verification waits for a Cloudflare DNS record -- and calls
`runner.TeardownDependencyHarnesses` after the tests. The lent harness is set
up only when a scenario first deploys that provider's kind, so a suite whose
cross-provider scenarios skip (their `e2e-required-env` unset) never needs the
other provider's credentials; a prerequisite of an unregistered provider is
refused naming the call to add. The prerequisite deploys with its provider's
ambient credentials, so the scenario's required environment names what the
lane needs of that provider too.

**A path-declared fixture manifest's own annotation is NEVER read.** "Its
own transitive prerequisites" above means the path entry's KIND-level
registry edges only -- the resolver does not open a path-declared manifest
to read a further `e2e-prerequisites` annotation from it (that reading
happens only for the scenario under test and for install manifests). A
fixture chain that hops through extra instances (an extra instance A whose
`value_from` references another extra instance B, which references fixture
C) must therefore be declared IN FULL on the scenario under test, in
deploy-first order: `"C-kind, path/to/B.yaml, path/to/A.yaml"`. An
annotation left on the intermediate manifest is silently ignored -- the
lane fails at reference resolution with the hop's instance missing, which
reads like a naming defect and is actually a never-resolved fixture.

### Real-cluster lanes: substitute install profiles and resident kinds

Two more scenario annotations exist for lanes on REAL clusters, where the
chain must fit what is already running rather than build everything from
scratch. Both are per-scenario truths; consumer-wide profiles stay untouched.

```yaml
metadata:
  annotations:
    planton.dev/e2e-cluster-profile: "gcp-gke"
    # For THIS scenario, install the named kind from this manifest instead
    # of its consumer-scoped or published profile -- it takes the kind's
    # slot in the chain (a substitute, not an extra instance).
    planton.dev/e2e-prerequisite-install-manifest: "KubernetesCertManager=catalog/kubernetes/<consumer>/e2e/prerequisites/kubernetescertmanager.lane-variant.yaml"
    # These kinds are already on the lane cluster: neither deployed nor
    # torn down, pruned from the chain together with their own edges.
    planton.dev/e2e-resident-prerequisites: "KubernetesCertManager, KubernetesCloudNativePgOperator"
```

`e2e-prerequisite-install-manifest` is `<Kind>=<repo-relative path>` entries.
It exists because a manifest-path entry in `e2e-prerequisites` only ever ADDS
an instance -- a scenario could never say "install this kind DIFFERENTLY
here". A real cluster can need a prerequisite in a shape its consumer-wide
profile does not describe (a kind whose profile creates and owns a namespace
that, on this cluster, belongs to someone else), and no consumer-wide
profile can express a per-lane fact. The substitute's own edges expand
normally and its `e2e-prerequisites` annotation is read like any install
manifest's. The manifest must declare the kind whose slot it takes -- one
declaring another kind would leave the real prerequisite silently missing --
and a kind cannot be both substituted and resident.

`e2e-resident-prerequisites` is a promise about the cluster the scenario
targets (the batch EKS cluster carried its own load-balancer controller; the
GKE management cluster carries cert-manager and CloudNativePG from the
Planton operator), and deploying a second copy beside a resident is exactly
the collision the singleton kinds forbid. The runner cannot verify the
promise, so the Kubernetes entrypoint REFUSES the annotation on any scenario
not pinned to a real-cluster `e2e-cluster-profile` -- nothing is resident on
a cluster the harness creates -- and a false promise fails at deploy with
the missing resident's own error.

A dependency whose deploy FAILS (`pulumi up` or `tofu apply`) is still tracked for teardown: a failed
update may have created any number of resources before erroring, and skipping
its destroy would orphan them -- and, because Azure-style parents refuse to
delete while children exist, a single orphaned fixture (say, a load balancer
holding a frontend in the fixture subnet) blocks the entire reverse teardown
chain behind it. Destroying a stack whose update failed is safe; it removes
whatever was actually created.

### Scenario-declared data-plane setup (the SETUP phase)

Some scenarios need an asset that no catalog kind can create because it is
DATA-PLANE CONTENT inside a fixture, not a control-plane object -- the first
user: Azure ML refuses to provision a managed online deployment without a
registered model, and a model registration is a file upload into the fixture
workspace, unreachable by any fixture manifest. Such a scenario declares a
setup script:

```yaml
metadata:
  annotations:
    planton.dev/e2e-setup-script: "catalog/azure/<kind>/e2e/scenarios/minimal.setup.sh"
```

The filename MUST end in `.setup.sh`. The repo's blanket `*.sh` gitignore would otherwise leave the script only on the machine that wrote it; a matching exception tracks `catalog/**/e2e/scenarios/*.setup.sh`. A different suffix is an untracked file and a broken lane on every fresh checkout.

The runner executes it as the `SETUP` phase -- after DEPENDENCIES-UP and
reference resolution (the fixtures the script seeds into exist), before
VALIDATE (a seeding failure stops the lane before any component deploy). The
script runs via bash from the repo root, once per engine lane, inheriting the
process environment (cloud CLI logins, the harness's `ARM_*`/`PLANTON_E2E_*`
exports) plus `E2E_RUN_ID` (engine-scoped), `E2E_SCENARIO`, and
`E2E_SETUP_OUTPUT` (below). A non-zero exit fails the lane; the dependency
chain still tears down.

**Publishing seeded facts to the manifest under test.** Some facts exist only
AFTER seeding and are exactly what the kind must declare: the storage
path of the backup the script just took, the id of a snapshot it cut, a name
a fixture's controller generated. The script publishes them as `NAME=value`
lines (`NAME` matching `[A-Z][A-Z0-9_]*`) into the file at
`$E2E_SETUP_OUTPUT`, and the scenario manifest references them as
`${E2E_SETUP:NAME}` tokens, expanded after the script returns and before
VALIDATE. Every referenced token must be published (a residual one fails the
lane), values are single-line, and the expanded copy keeps the scenario's
basename so verifier dispatch is unaffected. This is the one channel by
which the data plane may inform the manifest -- the restore proofs' "restore
from THE backup the seed wrote" is the motivating class, and it keeps
committed scenarios honest: no manifest hardcodes a backup name only one run
ever produced.

```bash
# in gke-restore-seed.setup.sh, after the backup reaches ready:
echo "MONGO_BACKUP_DESTINATION=$(kubectl get psmdb-backup "$name" -o jsonpath='{.status.destination}')" >> "$E2E_SETUP_OUTPUT"
```

Rules that keep the seam honest:

- **Control-plane objects never enter here.** Anything a catalog kind can
  create must keep entering through registry prerequisites or the
  `e2e-prerequisites` annotation -- those paths carry the teardown and
  orphan-sweep guarantees a script dodges. The one exception is an adoption
  proof, whose subject must exist outside Planton before the deploy: the
  CloudflareWorker `takeover` scenario uploads, with Cloudflare's own API, the
  Worker its apply then adopts by name. The object is the component under
  test, never a fixture, so the lane's DESTROY deletes it; a lane that fails
  before the adoption leaves it behind under its run-scoped name.
- **Seed ONLY into fixture-owned resources.** There is deliberately no
  teardown pair: everything the script creates must die with the fixture
  chain at DEPENDENCIES-DOWN, or the zero-orphan sweep is lying.
- **Idempotent per lane** (an in-lane retry may re-run it), and any remote
  artifact it fetches is pinned (commit SHA + checksum) so the lane's inputs
  cannot drift under it.
- **Bash 3.2 portable.** The runner invokes `bash`, and macOS ships 3.2 --
  no associative arrays (`declare -A`), no `mapfile`. A `set -u` script
  that uses `[MLmodel]=` as an array key dies as "unbound variable"
  before any fetch (live-caught on the first SETUP-phase lane).

### Failure-mode lanes: a deliberate failure as machine-verified evidence

Some scenarios PROVE by failing: a component deployed with a credential a
real service rejects (the canonical case: a Planton runner appliance with a
fake enrollment token). The framework carries two annotation-activated
shapes, both dispatching to optional harness capabilities
(`provider.DeployFailureVerifier` / `provider.RuntimeCauseVerifier`,
implemented per kind through each provider's verify registry):

- **`planton.dev/e2e-expect-deploy-failure: <class>`** for substrates that
  gate resource creation on workload health (Cloud Run gates service
  creation on first-revision readiness). The lifecycle becomes VALIDATE ->
  DEPLOY-EXPECT-FAIL -> DESTROY -> VERIFY-CLN: the deploy MUST fail, the
  harness classifies the engine error and runs post-mortem assertions
  against the partially-created resource BEFORE destroy, and a deploy that
  unexpectedly SUCCEEDS fails the phase (with the cleanup destroy).
- **`planton.dev/e2e-expected-runtime-failure: <cause>`** for substrates
  that accept the deploy and fail asynchronously (ECS tasks, Container Apps
  replicas, Kubernetes pods). The standard lifecycle gains a VERIFY-CAUSE
  phase after VERIFY-RES.

The evidence bar is CAUSE-PINNING with the provider's own APIs -- "everything
worked except exactly the thing the scenario sabotaged", never a bare
tolerance of any failure. The runner appliance's lanes are the worked
example on all four substrates, and their first runs justified the bar
loudly: the arm caught a reserved `PORT` env rejected by Cloud Run, a
Cloud-Run `command` field silently REPLACING the image entrypoint
("Application exec likely failed" with zero container logs), an image
entrypoint that baked the subcommand and broke every consumer's argv, and a
Fargate fixture topology with no egress (ResourceInitializationError before
the container ever starts) -- every one invisible to provisioning-level
verification. Two authoring rules earned there: an expected-deploy-failure
harness implementation must STORE the manifest-derived identity after its
post-mortem (VERIFY-CLN has no VerifyDeployed state to reuse), and
runtime-cause classifiers should fail IMMEDIATELY on recognizable
wrong-cause states (pull failures) rather than polling them into a timeout.

### Lifecycle lanes: proving a kind's second act

The standard lifecycle proves one install. Some promises are about what
happens NEXT -- a version bump re-applies what the module owns, a destroy
keeps what it must keep and the next install re-adopts it, a change the
module must refuse is refused before anything is touched, an object
someone deleted in the vendor's console comes back the way the GUIDE says.
Four annotations on a scenario extend the lifecycle; each reuses the same
engine input binding the first deploy used, so a second manifest reaches
the engine exactly the way the first did (a fresh IaC input for Pulumi, a
regenerated tfvars in the same working directory for Terraform):

- **`planton.dev/e2e-upgrade-manifest: <file beside the scenario>`** adds
  UPGRADE -> VERIFY-UPGRADED after VERIFY-RES: the second manifest (same
  `metadata.name`, changed fields) is deployed against the same stack, then
  the kind's verifier runs against the SECOND manifest, so a verifier that
  reads its expectations from the manifest (a chart version, a replica
  count) proves the upgrade took. DESTROY and VERIFY-CLN then run against
  the upgraded state.
- **`planton.dev/e2e-expect-upgrade-failure: <class>`** (with the upgrade
  manifest) turns the second deploy into UPGRADE-EXPECT-FAIL: it MUST fail,
  the harness's `DeployFailureVerifier` pins the class (the second manifest
  is on the context, so the verifier reads the refused values from it), and
  the FIRST manifest's inputs are restored before DESTROY so the teardown
  matches what was built.
- **`planton.dev/e2e-reinstall: "true"`** appends REINSTALL ->
  VERIFY-REINSTALLED -> DESTROY-AGAIN -> VERIFY-CLN-AGAIN after the first
  VERIFY-CLN: the same manifest deployed onto a cluster that may still
  carry what the first install deliberately kept. Naming a second-act file
  instead of `"true"` reinstalls that manifest, verified against itself
  with the first act's manifest on the context: a restore from the first
  install's backup, for software that runs one install per cluster and so
  cannot restore into a second one beside the first (KubernetesStigmer's
  `bucket-and-restore`).

- **`planton.dev/e2e-out-of-band-delete: <recovery>`** adds
  OUT-OF-BAND-DELETE -> DRIFT-PLAN -> RECOVER -> VERIFY-RECOVERED after
  VERIFY-RES (and the import round-trip): the harness deletes the deployed
  object through the vendor's own API (`provider.OutOfBandDeleter`,
  confirming it reads back absent), the engine plans against the stale
  state, and the outcome must match the recovery the GUIDE teaches.
  `recreates` means the plan proposes creating the object again and a plain
  apply brings it back; `forget:<address>[,<address>...]` means the plan
  FAILS on the missing object (a provider without "not found" handling) and
  the recovery forgets those addresses (`state rm`) before the apply. A
  mismatch names the GUIDE sentence that is wrong. HCL lanes only: a Pulumi
  lane carrying it is refused, never skipped.

The second-act manifest carries **`planton.dev/e2e-second-act: <first-act
file>`** so discovery never runs it as a lane of its own; it is reachable
only through the first act's annotation. The runner prepares it the way it
prepared the first act: it is found beside the scenario as authored, its
tokens expand to the FIRST act's run id and scenario slug (so a name built
from them names the same object), and its references resolve against the
same deployed prerequisites. During the second act the context carries the
first act's manifest path too (`provider.FirstActManifestPathKey`), so a
verifier can compare what the upgrade changed. A harness that can tell
from the vendor's own ids whether an object kept its identity reads
**`planton.dev/e2e-expect-upgrade: in-place | replaced`** from the second
manifest: in place, the object keeps its id (and any signing secret);
replaced, a new object exists and the old one meets the kind's delete truth
(the Stripe harness requires the annotation on every second act, so an
upgrade is never passed unjudged). Every kind on the catalog's CRD
primitive runs the same five shapes (the OpenTelemetry, Solr and OpenSearch
operators, and the generic Helm release on a CRD-bearing chart): `minimal`
keeps its CRDs and reinstalls onto them, the cleanup lane turns keep off so
the shared cluster is left clean, `upgrade` bumps the chart and checks the
CRDs' source-version stamp moved, `version-not-published` is refused at
deploy, `downgrade-refused` is refused at upgrade -- and the shared
refusal verifier (`verify.helmCRDLifecycle`) asserts the three-part
message (what was observed, what it means, the next step) on both engines.
The failure classes a scenario may name are `chart-version-not-published`,
`crd-schema-downgrade`, `helm-managed-crds` (a chart that templates
CRDs without Helm's keep mark, refused by the generic Helm kind unless the
spec accepts it), `chart-repository-unreachable` (the repository host does
not resolve from where the plan runs), `crd-owned-elsewhere` (a CRD the
module would apply already exists without the module's stamp; the refusal
names its owner and the verifier checks the CRD gained no stamp), and
`crd-apply-denied` (the deploy's identity may not write CRDs; the refusal
names the identity, the verb, and the module's `iac/permissions.yaml`, and
the verifier checks no CRD was stamped at the lane's version). The generic
Helm kind's chart is arbitrary, so its scenarios declare the CRDs they
expect the module to own (or a refusal to name) with
**`planton.dev/e2e-expect-crds: <comma-separated CRD names>`**; a scenario
on a chart without CRDs omits it.

Two of those classes need something only a lane can stage. The
owned-elsewhere lane plants its foreign CRD through a `KubernetesManifest`
fixture declared in `e2e-prerequisites` (a stub definition with the real
CRD's name and none of the module's stamps, standing in for a colleague's
`kubectl apply`), so the fixture chain deletes it at teardown and no
teardown script exists; it uses a chart no other lane keeps CRDs for on the
shared cluster (metacontroller), because a kept CRD would be re-adopted,
not refused. The denied lane runs as a different identity, below.

A kind that pins its release and installs under upstream's fixed names
(the agent-sandbox controller) has no chart-version lanes, and every lane
writes the same definition names, so exactly ONE lane may keep
definitions behind: `minimal`, core only, which keeps the one definition
the core install carries. Every lane that installs more turns keep off,
which leaves the remaining names free for the owned-elsewhere lane to
plant. Such kinds add three failure classes, asserted in three parts by
their own verifier: `workload-owned-elsewhere` (a Deployment under a fixed
name exists without the kind's `planton.dev/kind` label; the verifier
checks it gained none), `namespace-missing` (`create_namespace` is off and
the namespace's owner has not created it), and `namespace-owned-elsewhere`
(`create_namespace` is on and someone else created the namespace). Their
fixtures are a `KubernetesManifest` planting the other installation's
Deployment and a `KubernetesNamespace` owning the namespace.

Before the verifier sees a deploy error, the runner passes the engine's
output through `pkg/failure.Explain` (the same step the CLI takes): a
module refuses in place wherever HCL can see the fact, and a failure that
kills the read itself (an unresolvable host, an API server answering
Forbidden) arrives as the provider's raw text and is explained by the
layer that runs the engine. Lanes therefore assert the exact text a CLI
user reads, on both engines. A classifier compares words with every run of
whitespace collapsed to one space: OpenTofu wraps a precondition's message
at 80 columns, so a phrase the Pulumi lane reads on one line arrives split
across two.

A refusal of something a kind KEEPS on uninstall (a definition its chart
stamps `helm.sh/resource-policy: keep`) cannot be staged by planting a
stand-in under the kept object's name: once any earlier lane kept it, the
Pulumi `KubernetesManifest` fixture refuses to create over it ("already
exists") while OpenTofu's server-side apply takes it over, so the lane
passes on one engine and not the other, and only in some orders. Stage it
from the lane's own install instead, as a refused second act
(KubernetesStigmer's `operator-namespace-moved` moves the operator to
another namespace in place, which makes the kept definition another
release's).

### Deploying as a different identity: `planton.dev/e2e-identity`

A scenario may deploy as an identity the harness creates for it instead of
the harness's own administrative credentials:

```yaml
metadata:
  annotations:
    planton.dev/e2e-identity: "declared"
    # or, withholding named verbs from one resource (the core group is ""):
    planton.dev/e2e-identity: "declared-minus:apiextensions.k8s.io/customresourcedefinitions:create,update,patch,delete"
```

The value is provider-interpreted (`provider.IdentityProvisioner`). The
Kubernetes harness builds a ServiceAccount bound, through one ClusterRole,
to exactly the rules the kind's `iac/permissions.yaml` declares
(`declared`), or those rules with the named verbs withheld
(`declared-minus`), mints a short-lived token, and hands the lane a
`self_managed` provider configuration that authenticates as it. The
configuration reaches both engines through the same iac-input path a
console deploy uses (Pulumi through the IaC input; Terraform as
`KUBECONFIG`/`KUBE_CONFIG_PATH` written into the lane's working directory).
The Pulumi subprocesses that deploy, re-plan and destroy the kind also get
the same `KUBECONFIG`, after everything they inherit, so a resource on the
program's default provider runs as the lane's identity too. The test
process's environment never changes, and the fixture chain keeps the
harness's posture. The IDENTITY phase runs after SETUP and before
VALIDATE; the identity's objects are removed after the lane, whatever its
verdict. Rules bind cluster-wide whether the permissions file marks them
cluster scoped or not (the lane's namespace does not exist before the
deploy that creates it), so the identity is exact in verbs and resources
and wider than production only in scope. A withhold that another declared
rule grants anyway is refused up front: the generic Helm kind honestly
declares a wildcard for the arbitrary chart it installs, so a denied lane
must live on a typed kind whose rules are exact (the OpenSearch operator
carries `crds-apply-denied`). `declared` alone is how a kind proves its
least-privilege claim by running under it.

The Cloudflare harness accepts `connection-with-r2`: the credential a
Cloudflare connection carrying R2 keys resolves to, the harness's API token
plus an owner-arranged R2 key pair (`PLANTON_E2E_CLOUDFLARE_R2_ACCESS_KEY_ID`
/ `PLANTON_E2E_CLOUDFLARE_R2_SECRET_ACCESS_KEY`; Cloudflare mints R2 keys only
in its dashboard). Pulumi receives the pair as `provider_config.r2` and
OpenTofu as `TF_VAR_r2_*`, exactly as a console deploy delivers it, so a
kind that reads R2 objects through the S3 API (the Worker's r2 bundle)
is proven on the product path rather than on whatever `AWS_*` credentials the
machine holds. A scenario declaring it lists those variables in
`planton.dev/e2e-required-env`.

The GCP harness accepts `declared`: the kind under test runs as a service
account holding exactly what its `iac/permissions.yaml` grants for the
scenario, which is what the catalog means by `proven` ("an identity holding
exactly these permissions -- nothing more -- deployed and destroyed this kind",
and updated it where the proof records an update act). For each lane it

- picks every group with no condition, plus each conditional group whose
  spec field the scenario's manifest, or its second act, sets (one identity
  deploys both acts, so a feature only the upgrade turns on is granted from
  the start; the runner reads the lifecycle annotations before IDENTITY and
  hands the harness the prepared second act as
  `provider.SecondActManifestPathKey`) (`permissions.ConditionNeeded`,
  the rule the platform's runner policy reads from one shared case table) --
  tighter than a customer's connection, which is granted the conditional
  groups too, so a passing lane also proves where each condition is drawn;
- grants each group where it reaches, as a connection's setup does, since a
  role on a project cannot hold a permission Google authorizes above it.
  `target` groups go on the project the kind targets; `organization` groups
  on the test organization (`PLANTON_E2E_GCP_ORGANIZATION_ID`); and
  `billing_account` groups on the test billing account
  (`PLANTON_E2E_GCP_BILLING_ACCOUNT_ID`). A scenario whose grant reaches
  either lists its variable in `planton.dev/e2e-required-env`, so it skips
  without one; a lane that gets this far without it fails naming the
  variable;
- refuses, before anything is created, a permission Google keeps out of
  custom roles (the group must name its predefined role) and a billing
  account group that names no predefined role (a billing account takes
  custom roles only from the organization that owns it, which need not be
  the harness's);
- writes the kind's standing custom role, `plantonE2eDeclared<Kind>` (plus
  `C` and a short hash when the scenario turns conditional groups on), to
  exactly the permissions of the groups that name no predefined role -- on
  the project for `target`, on the organization for `organization` (Google
  authorizes those permissions only on an organization or a folder, and a
  folder cannot hold a custom role). Each is rewritten before every lane and
  never deleted, so a manifest fix takes effect on the next lane and
  Google's role caps and deleted-id hold never bite;
- turns on, in the harness's project, the manifest's
  `caller_project_services` (Service Usage `batchEnable`, only what is off).
  Google bills a call on a resource in no project -- an organization policy,
  a budget -- to the caller's own project, and the lane account lives in the
  harness's; a customer's connection setup turns the same list on in the
  connection's project;
- creates a lane account `pe2e-<hash>` (the full lane in its display name)
  in the harness's project, and binds on each scope its custom role and the
  groups' named predefined roles. The project is the harness's own, or the
  ones the scenario names with `planton.dev/e2e-identity-project` (a token
  such as `${E2E_ENV:PLANTON_E2E_GCP_SECOND_PROJECT_ID}`, or two
  comma-separated for a kind that acts on both, as a Shared VPC attachment
  does; each must be a test project), where the custom role is written too, because Google binds a
  project's custom role only inside that project. It mints a key, and waits
  until Google answers, for the account itself, every granted permission on
  every scope (each scope's own `testIamPermissions`: the project's, the
  organization's, the billing account's), the custom roles' permissions and
  those the manifest lists for each predefined role alike. The wait is up to
  five minutes, ten when the lane is granted above the project (Google
  gives a grant "typically 2 minutes, potentially 7 minutes or longer"), and
  ends only once the key has been accepted for a full minute without one
  refusal, each check with a fresh token. A key minted seconds ago is
  refused at the token endpoint with `invalid_grant` ("Invalid JWT
  Signature"), and acceptance is not monotonic: measured, a key that had
  just answered was refused by the engine's next token fetch, so one
  success is not enough;
- hands the key to both engines as the lane's `GcpProviderConfig`, and to
  the Pulumi subprocesses that deploy, re-plan and destroy the kind as
  `GOOGLE_CREDENTIALS` after everything inherited, so a default provider in a
  program cannot fall back to the harness's credential (Terraform already
  receives it that way). A `GOOGLE_OAUTH_ACCESS_TOKEN` in the test process
  would outrank the key in both engines, so the lane refuses to start with
  one set;
- removes the bindings on every scope and deletes the account after the
  lane, whatever the verdict. `TestMain` removes what a killed process left
  before the first lane, since one test process per account means anything
  already there is a leftover: every `pe2e-` account, any binding naming one
  or a deleted principal in either test project and in the test
  organization (the harness owns those policies), and any binding naming a
  lane account, deleted or not, on the test billing account (which pays for
  others too, so anyone else's deleted principal stays).

The harness's own account therefore needs, beyond the test projects: on the
test organization, to set its IAM policy, write custom roles and read its
logs; on the test billing account, to set its IAM policy and read its logs.

**A declared lane's update is judged: in place, or replaced.** The catalog's
`updated` means the kind's objects were changed, not deleted and created
again (a replacement proves create and delete twice and never the update
permissions). So every GCP second act carries
`planton.dev/e2e-expect-upgrade: in-place | replaced`, and a declared lane
whose second act omits it is refused before anything is minted. At
VERIFY-UPGRADED the harness reads, for the lane's account alone, the Admin
Activity audit log of every scope the identity was granted on (the project,
the organization, the billing account) and of every folder and project the
kind's outputs name (a `folder_id`, a `project_id`, a `folders/N` value):
Google writes a change where the changed object lives, a folder's rename in
the folder's own log and a new project's in that project's. Fixtures deploy
as the harness, so every entry is the kind under test. The resource names the
account created before VERIFY-RES are the kind's objects; during the upgrade,
any of those deleted or created again means replaced, and any other write
(a patch, a set, `addRule`, `attachNetworkEndpoints`, `updatePeering`) means
in place. Silence is never a verdict: with no entry three minutes after the
upgrade the lane fails as "update not judged" -- the second act's change
never reached Google, usually a field the module does not send. A kind whose
create, update and destroy are one call (a project-singleton policy) has no
created name to lose, so any write reads in place, which is true of a
singleton; a kind whose every field replaces carries no second act, and its
profile says so. A kind Google keeps no Admin Activity entry for -- measured,
never assumed: Security Command Center logs no notification-config call, not
even the create -- carries `planton.dev/e2e-upgrade-unaudited: <reason>` on
its second act; the lane then says the update was not judged from the log,
and the engine's plan and the verifier's read stand.

**What the provider makes on a lane's behalf is released before the
fixtures go.** Some kinds make Google create objects neither engine knows:
a Dialogflow agent's data-store tool makes Discovery Engine create a chat
engine that outlives the agent and keeps holding the store; a KMS key handle
makes Autokey create an HSM key that bills monthly. A scenario names the
class with `planton.dev/e2e-release-dependents: <class>`; the runner calls
the harness (`provider.DependentsReleaser`) after the kind's last destroy and
before DEPENDENCIES-DOWN, on every path, as the RELEASE-DEPENDENTS phase.
The harness finds the objects by what this lane deployed (its run-scoped
names), never by listing a type, so lanes side by side never release each
other's. The GCP classes are in `catalog/gcp/aa_e2e/dependents.go`: Autokey's key,
the Dialogflow agent a chat engine creates (which outlives the engine and
keeps its display name taken), and the extra chat engines a Dialogflow data
store tool makes (which outlive the agent and keep its store from being
deleted), and the model a Model Garden deployment uploads into the Model
Registry (destroying the deployment deletes its endpoint, never the model;
Google's service agent uploads it, so the release finds it by the lane's
window, which the deployments' exclusive class keeps to one lane). Cloud
Asset Inventory indexes none of the Dialogflow objects, so the sweep cannot
see them; the release is the only net.

**What holds a fixture after its users are gone is removed before its
destroy.** A harness implementing `provider.DependencyTeardownPreparer` is
called before every destroy attempt of each fixture, with the fixture's kind
and outputs. The GCP harness deletes, before a subnetwork's destroy, every
network attachment on it that serves no endpoint: deleting a Managed Kafka
Connect cluster leaves the attachment Google made for its workers, which
held its subnetwork for more than 25 minutes (measured 2026-11-21). An
attachment still serving an endpoint is never touched.

**An owner's step the cloud requires before a destroy is taken before it.**
A scenario names it with `planton.dev/e2e-prepare-destroy: <class>`; the
runner calls the harness (`provider.DestroyPreparer`) before every destroy
attempt of the kind under test (DESTROY, the cleanup destroy after a failed
phase, DESTROY-AGAIN and each declared retry), with the resolved first act
on the context, so it holds when the deploy failed before any output
existed. An unknown class, or a harness without the capability, fails the
destroy. The GCP class `consensus-peering` requests the removal of a
CONSENSUS VPC peering on both networks and waits for `DELETE_ACKNOWLEDGED`:
Google deletes such a peering only after both owners ask, and neither
provider asks, so the harness takes the step the kind's GUIDE gives the
customer, and the lane proves that teardown.

**VERIFY-CLEAN re-reads for two minutes.** A delete can finish before a read
sees it (Dialogflow answered a security setting's read half a second after
its destroy succeeded), so the GCP harness reads a destroyed kind's absence
again every ten seconds for up to two minutes; a resource still there after
that is a real leftover. Teaching
the customer what the provider leaves is the kind's GUIDE's job.

A kind's manifest flips from `derived` to `proven` only for what a passing
declared run showed: every group the lanes granted, on the engines the kind's
proof record (`e2e/proof.yaml`) names, with the kind deployed and destroyed.
The prover writes both (below); neither is edited by hand. The update is an
`e2e-upgrade-manifest` act (above) for each in-place update the kind takes
(a description, a label), so the manifest's update permissions are exercised.
The runner reads that act's own plan before applying it and the proof records
what it did (`update_act`: `in_place`, `replaced`, or `none` when no second act
ran or its plan changed nothing); the catalog's verdict says it in a sentence,
so a kind with no update act reads verified with "No run updated it".
A kind with nothing to update in place (every field replaces it) proves by
deploy and destroy, and its notes say so. A conditional group no passing
scenario granted stays `derived`.

A 403 for a permission the lane's role holds is propagation until shown
otherwise: Dialogflow, Datastream, Discovery Engine and Cloud Deploy check
grants through their own caches and can lag Resource Manager by a minute or
more past the key's settle (measured on all of them). The runner retries
such a deploy, or update act, every minute for up to six
(`provider.GrantPropagationJudge`; the GCP harness reads both of Google's
wordings, "Permission 'p' denied" and "IAM permission 'p' on '...' denied",
against the lane's granted set), and says so on the lane's log. Only a 403
for a permission the role does not hold fails at once: that is a manifest
question.

Two cluster facts the lanes must respect. Kept CRDs are cluster-scoped and
outlive their lane, so a lane that leaves CRDs at a HIGHER version than a
later lane pins would make that later lane's install a refused downgrade,
in whatever order the lanes happen to run: every lane that raises the
version turns `keepOnUninstall` off so it leaves the cluster as it found
it, and the one lane that keeps its CRDs pins the LOWEST version any lane
of that kind installs (one step below the default when the upgrade lane
starts there). And the Kubernetes `TestMain` isolates Helm's repository
configuration and cache per run (`runner.IsolateHelmEnvironment`): Helm
consults the machine's repository list even for a URL-addressed chart, and a
stale entry there fails every render and install with "no cached repo
found" -- a laptop's `helm repo add` from months ago must never fail a lane.

### A kind node caches `:latest` -- a re-pushed tag needs the cache cleared

The local kind cluster persists across suite runs and its containerd keeps
pulled images. When a lane's image rides a MOVING tag (the runner's
`:latest`) and the tag is re-pushed mid-session, the next lane silently
runs the STALE cached image (recognize it by a suspiciously fast DEPLOY);
`docker exec <kind-node> crictl rmi <image:tag>` clears it, and the re-run
pulls fresh. Real clouds resolve tags at create and are not exposed.

### Bare polymorphic references need an explicit `kind:` in scenario valueFrom

Reference resolution determines the referenced kind from the `valueFrom.kind`
field, falling back to the spec field's `default_kind` annotation. A **bare
polymorphic reference** (a `StringValueOrRef` deliberately carrying NO
`default_kind` because no kind dominates -- alias-record targets, diagnostic
setting targets, metric-alert scopes) has no fallback, and the resolver leaves
a kind-less reference on such a field UNTOUCHED rather than erroring. The
module then receives an unresolved ref, sends nothing (or an empty string),
and the failure surfaces at DEPLOY as a provider validation error that reads
like a module defect ("one of either X or Y must be specified"). In scenario
manifests, every reference on a bare polymorphic field must therefore carry
the explicit `kind:` alongside `name:` and `fieldPath:` -- no offline gate
catches the omission, because the manifest validates and the plan renders
without it.

### Proving a kind's permissions: prove mode and `make e2e-prove`

`make e2e-prove provider=<provider> [kinds=a,b] [timeout=600m] [tofu=<dir>]`
(`tools/e2eprove`) proves a provider's kinds with the lanes they already have.
It runs the provider's OpenTofu lanes with `PLANTON_E2E_PROVE=1` and writes,
for every kind whose proving scenarios all passed, `e2e/proof.yaml`
(`qa/catalogkindproofrecord/v1`: the engine, the module digest the lanes
started on, the groups and permissions they held, the scenarios, the import
round-trip's result) and the groups' `proven` flags, in place
(`pkg/iac/permissions/provenancewrite`). A group no longer held goes back to
`derived`. Everything else lands under `build/e2e-prove/<provider>-<time>/`, and
nothing is committed:

- `refused.yaml`: each kind a cloud refused, with the permission it named. Add
  it to the kind's `iac/permissions.yaml` and prove the kind again.
- `broken.yaml`: every other failure, with its last lines.
- `skipped.yaml`: every kind the run did not prove, with the reason: its
  profile's status, another session's uncommitted edits, a module that changed
  while the run was proving it, scenarios that are all excluded.
- `lanes.jsonl`: `go test -json` whole; the terminal prints one line per
  finished lane.

Every kind of the provider ends in exactly one of the proven list and those
three files.

**The shared checkout.** A kind whose folder holds uncommitted edits is
skipped, never proven: a proof names the bytes it ran. A dirty Go file that
every lane compiles (the harness, a shared package, the provider's `aa_`
folders) refuses the whole run, naming the file. Another provider's dirty kind,
and a dirty non-Go file outside a kind (a root `.proto` whose `.pb.go` is
clean), are only noted.

**A long provider runs in batches.** Lanes run one after another (Kubernetes'
take three to six minutes each), so size a batch with `kinds=` to fit its
`timeout=`; a timeout panics the test binary and loses the lane in flight.
Pass `tofu=` a directory holding the OpenTofu release customers' runners pin,
so the proof is made on the engine they run. A Kubernetes run deploys into its
own kind cluster, `planton-e2e-prove`, apart from the `planton-e2e` default
the platform's testbed shares; delete it when the last batch is done.

**A change that asks the cloud for nothing new is re-attested, not re-run.**
`go run ./tools/e2eprove --provider <provider> --reattest <rule> [--kinds a,b]
[--dry-run]` reads each kind's module at the commit that wrote its proof and
today's, undoes the named change on both, and compares them file by file
(whitespace and comments aside). A kind they match keeps its proof against
today's module, its import recipe re-attested the same way, and its `source`
says it was re-attested, by which change, and when it last ran live. Any other
difference is listed as live, with the first line that differs, and goes to
`make e2e-prove`. The rules (`tools/e2eprove/reattest.go`, `inertChange`):
`comments` (a module's comments alone), `delete-wait` (a `timeouts` block,
and the import catalog's `timeouts` config-only entry) and `label-rename` (an
identity-key rename, its key map given by `--rename-map`). A rule may only undo
a construct that makes no call to the cloud; a new kind of harmless change gets
a rule and its tests the day it is needed. One live batch confirms a new rule's
change on a provider before the rest are re-attested, except `comments`, whose
change OpenTofu never reads. A proof is never re-stamped by hand.

**Pending kinds.** A kind whose profile reads `pending_proof` runs in prove
mode (`runner.ProfileSkipReason`): this is the first live run it waits for.
Prove mode runs OpenTofu only, so the closing summary lists such kinds and
their profiles are settled by hand.

Prove mode, in the runner (`e2e/framework/runner/prove.go`):

- **Every scenario deploys as `declared`** unless it names another identity;
  no scenario file changes. A scenario that expects a failure, or deploys as
  `declared-minus:` or `connection-with-r2`, proves nothing about sufficiency
  and is excluded (its result file says why).
- **OpenTofu only.** It is the engine a kind deploys with unless a manifest
  names Pulumi, so the proof states the engine and the catalog's verdict says
  "not verified on Pulumi" for the other.
- **The import round-trip runs as an adoption.** Planton's outputs are
  withheld; only the values whose recipe carries a `where_to_find` (what a
  person reads from their cloud) are supplied, from the lane's outputs. A value
  only a Planton output can give fails the round-trip, and the offline
  import-map guard (`TestImportMapConformance`) refuses it before any run. An import failure never
  fails the permission proof: the deployed state is put back and the lane goes
  on to update and destroy as its declared identity.
- **A refused run is cleaned up as the harness**, since the declared identity
  may lack exactly the delete; a refused destroy is the finding, and the
  harness still removes what the lane made.

Each harness's declared identity, and what its own identity needs:

| Provider | The declared identity | The harness needs |
|---|---|---|
| GCP | a lane service account and standing custom roles (above) | the test organization's IAM and roles; Google caps custom roles at 300 per project and organization |
| AWS | an IAM user `pe2e-<hash>` with the held statements as managed policies and one access key | IAM user and policy writes; statements that reach AWS Organizations are refused |
| Azure | an app registration `pe2e-<hash>` with a custom role at the subscription and a six-hour secret | Entra Application Developer (or Application.ReadWrite.All) and role writes on the subscription |
| Cloudflare | an account token `pe2e-<hash>` from the held permission groups at their scopes | Account API Tokens Write |
| Auth0 | a machine-to-machine application `pe2e-<hash>` granted the held scopes | create:clients, create:client_grants, delete:clients |
| DigitalOcean, Stripe | a credential minted by hand once per kind, held in the vault item `planton.e2e.declared.<kind>` (field `credential`) | `op` signed in; neither provider mints scoped credentials through its API |
| Kubernetes | a ServiceAccount bound to the held rules (above): a conditional rule only when the scenario sets its field | the kind cluster |
| OpenFGA | the pre-shared key of the test process's own local server (`openfga/openfga` in Docker); OpenFGA's keys carry no scopes, so the key is exactly what every kind's manifest declares | Docker; nothing is minted, so nothing is left to remove |

Every harness removes its `pe2e-` identities a killed run left, in `TestMain`.
Kubernetes needs no audit reader in prove mode: the silent hang on a refused
list or watch is pulumi-kubernetes' informers, and OpenTofu's provider polls
the one object with `get` and fails on the API server's 403 at once.

## E2E Profiles

Profiles are KRM-style YAML files (`apiVersion: qa.planton.dev/v1`) that
declare how E2E tests are executed. The CI workflow reads these profiles to
dynamically generate the test matrix -- no hardcoded kind lists.

### Provider Profile (`aa_e2e/profile.yaml`)

Configures provider-wide E2E behavior:

```yaml
apiVersion: qa.planton.dev/v1
kind: ProviderE2EProfile
metadata:
  name: kubernetes
spec:
  credential_approach: none
  test_substrate: kind
  default_cost_class: free_local
  default_schedule_lane: weekly
  required_tools: [kind, kubectl, pulumi, tofu]
  github_environment: e2e-kubernetes
  max_concurrent_tests: 8
```

### Kind Profile (`e2e/profile.yaml`)

Declares a kind's E2E readiness:

```yaml
apiVersion: qa.planton.dev/v1
kind: CatalogKindE2EProfile
metadata:
  name: kubernetesvalkey
spec:
  tier: 1
  status: green
  validated_provisioners: [pulumi, terraform]
  timeout_minutes: 25
```

Status values:
- **green** -- passes on CI, included in scheduled runs
- **deferred** -- known failure with documented reason, skipped in CI
- **skip** -- intentionally excluded (needs cloud credentials, etc.)
- **stub** -- module is a stub with no real deployment logic
- **real_cluster** -- every lane needs an externally provided real cluster (the kind cannot run on a local kind cluster at all, e.g. its custom resource definition is served only by a managed cloud cluster); skipped with its `deferred_reason` unless `PLANTON_E2E_KUBECONFIG` names one, and runs in the real-cluster batches (`catalog/kubernetes/aa_e2e/realcluster/`)
- **pending_proof** -- fully authored and offline-validated, live lanes not yet run; skipped everywhere until a proving session runs them and flips the profile (`validated_provisioners` stays empty meanwhile). The flip also changes the public provider-parity page, which reads each profile's status (`pkg/providerparity/e2eproof.go`): commit it with `make e2e-matrix` and `make generate-provider-parity-report` run, or `lint.provider-parity` fails

The status is enforced at two layers: CI matrices are built from `planton
e2e discover` filters, and the provider test runners load the kind's
profile and `t.Skip` any non-green kind (with the profile's
`deferred_reason` in the skip message) -- so a full-provider suite run
never fails on a documented deferral.

Live lanes run on the quota the test account already holds; no lane ever
requests a quota increase. A scenario whose shape needs more than a fresh
account's default quota moves to a default-quota shape that proves the same
thing (an authoring fix, as the SageMaker lesson below explains). When no
such shape exists, the kind is `deferred` and its `deferred_reason` opens
with `not performed: quota` and names the metric, the region and the limit
the test account holds.

## Discovering Kinds

The `planton e2e discover` CLI command scans profiles and displays kind
readiness:

```bash
# Interactive TUI (default in terminal)
planton e2e discover --provider kubernetes

# Plain table (default when piped)
planton e2e discover --provider kubernetes --output table

# GitHub Actions matrix JSON (for CI consumption)
planton e2e discover --provider kubernetes --output github-matrix

# Filter to GREEN Pulumi Tier 1 only
planton e2e discover --provider kubernetes --status green --tier 1 --provisioner pulumi
```

## Running Tests

Prerequisites: Docker running, `kind`, `kubectl` installed, plus at least one
of `pulumi` (for Pulumi E2E) or `tofu`/`terraform` (for Terraform E2E).

```bash
# All Kubernetes E2E tests (Pulumi + Terraform, all tiers)
make e2e-test-kubernetes

# Pulumi-only, single kind
make e2e-test-kind kind=KubernetesNamespace_Pulumi

# Terraform-only, Tier 1
make e2e-test-kubernetes-terraform-tier1

# Terraform-only, single kind
go test -tags=e2e -timeout=30m -v -count=1 \
  -run "TestKubernetesNamespace_Terraform/minimal$" ./e2e/...
```

### Pulumi CLI minimum version: the destroy path passes `--run-program`

The runner's `pulumi destroy` invocations pass `--run-program` (it keeps the
program available during destroy so BeforeDelete/AfterDelete resource hooks
fire). Older Pulumi CLIs do not know the flag, and the failure mode is nasty:
every phase up to and including VERIFY-RES passes, then DESTROY fails
instantly with `unknown flag: --run-program` -- so the lane fails AFTER
creating real provider resources, whose stack state lives in the run's temp
backend and is discarded when the process exits. The resources must then be
swept by hand (`az group list` / the provider's own list commands) before a
re-run. Verified live: v3.137.0 fails exactly this way; v3.256.0 works.
Check `pulumi destroy --help | grep run-program` before the first lane on
any machine, and upgrade the CLI rather than editing the runner -- the flag
is load-bearing for delete-hook correctness.

### Sensitive outputs: the Pulumi output reader passes `--show-secrets`

The runner reads Pulumi outputs with `pulumi stack output --json
--show-secrets`. The flag is load-bearing: without it Pulumi masks every
secret output as the literal string `[secret]`, which corrupts a
sensitive SCALAR output silently (the sentinel populates the proto field
and counts as verified) and fails a sensitive MAP output's JSON parse
with `invalid character 's' looking for beginning of value` (first live
hit: a name-keyed `authorization_keys` map — the transform skipped the
field and VERIFY-OUT under-reported N-1/N populated). The Terraform path
reads real values (`terraform output -json` includes sensitive outputs),
so the flag keeps both engines' verification bar identical. Dependency
output capture rides the same helper, so without the flag a scenario's
`value_from` reference to a FIXTURE's sensitive output resolves to the
sentinel and deploys silently wrong. Runner code never prints raw output
values (counts and names only), so unmasked values stay out of logs —
keep it that way when touching output-path logging.

### Terraform binary selection

Terraform E2E defaults to `tofu` (OpenTofu), matching the Planton CLI.
To use HashiCorp Terraform instead:

```bash
PLANTON_E2E_TF_BINARY=terraform make e2e-test-kubernetes-terraform-tier1
```

### Background suite lanes: smoke-check the launch, never trust nohup blindly

Long real-cloud suites are best launched as background processes writing to a
log file (a crashed observer then loses only observation, never the run). One
failure mode recurs: a `nohup`-spawned child of a short-lived shell can be
reaped with its parent BEFORE the suite starts, leaving a zero-byte log and no
error -- the launch "succeeds" and nothing runs. After launching any background
lane, smoke-check it within a minute: the PID must still be alive AND the log
must be non-empty (the harness prints its authentication line first). If the
process is gone with an empty log, relaunch under a supervised/managed shell
rather than retrying `nohup` from another transient shell.

A harder grain of the same class under agent tooling (live-caught
2026-08-13, twice in one hour): detachment does NOT guarantee survival.
Both a plain `&` child AND a double-forked `(nohup ... &)` process were
killed when the agent tool-shell that launched them was cleaned up -- one
died mid-scenario minutes after launch (orphaning a half-deployed
resource outside any engine state), the other silently stopped an
evidence watcher between lanes. The reliable shape is the agent harness's
own MANAGED background terminal (the launch stays the foreground command
of a persistent session the harness supervises), where both survived the
full session. Signature of the class: a lane log that simply stops
mid-phase with no `ok`/`FAIL` trailer and no error, while an identical
managed relaunch runs clean.

### `AzureCLICredential: signal: killed` is host starvation, not Azure

The Azure verifiers authenticate through the ambient `az` login, which
shells out to `az account get-access-token` on every credential refresh.
On a machine under extreme CPU load (observed live: 1-minute load average
in the hundreds while a concurrent whole-tree build ran on the same host),
that child process can be killed by the OS or its watchdog before it
answers, and the lane fails with
`verify-exists failed ...: AzureCLICredential: signal: killed` -- typically
on a fixture that deploys fine, minutes into a slow dependency chain. This
is a MACHINE class, not a credential or module defect: `az account show`
still works once load recedes. The tell to check is `uptime` -- if the
1-minute load average is far above the core count, wait for the spike to
pass (do not relaunch into it; the retry burns the whole chain again), then
re-run only the failed scenario. Memory can read healthy throughout; CPU
scheduler starvation alone is enough to trigger it.

### Long-running Azure kinds (AKS)

AKS clusters take roughly 5–10 minutes to create and a similar time to delete.
Catalog kind E2E profiles for `azureakscluster` and `azureaksnodepool` set
`timeout_minutes: 60–75`. When invoking tests directly, size `-timeout` beyond
the default 30m:

```bash
go test -tags=e2e -timeout=90m -v -count=1 \
  -run 'TestAzureAksCluster_Pulumi/minimal' ./e2e/azure/...
```

### Long-running Azure kinds (VPN gateways)

Classic virtual network gateways are the suite's slowest single
resource: measured live (VpnGw1AZ, eastus), the create ran **36m** and
the delete **15m** — a full single-engine lane (fixture chain up, deploy,
verify, destroy, verify-gone, chain down) totals **~60m**. Budget
`-timeout=120m` per engine, and budget the SAME cycle inside any lane
whose prerequisite chain deploys the fixture VPN gateway (the gateway
connection's does). Lanes for gateways in the same VNet must run
SEQUENTIALLY — ARM allows one VPN-type gateway per VNet, so the scenario
gateway and the fixture gateway can never coexist.

Burstable VM sizes in `eastus` may support only availability zone `1` — multi-zone
lists fail with `AvailabilityZoneNotSupported`. AKS E2E scenarios in this repo
use `zones: ["1"]` for the test subscription.

### Long-running Azure kinds (ExpressRoute circuits)

An ExpressRoute circuit CREATE is a slow ARM long-running operation:
measured live at **~17-19 minutes** per create (Equinix / "Washington
DC", 50 Mbps metered, Standard SKU -- consistent across four
consecutive creates on both engines), while the delete completes in a
minute or two. Budget it in every lane whose prerequisite chain deploys
the fixture circuit (the circuit-peering lane pays it inside
DEPENDENCIES-UP), and note the peering's own DELETE runs ~7-8 minutes.
The circuit-family kind profiles carry `timeout_minutes: 45` for
exactly this class.

### Long-running Azure kinds (Virtual WAN hubs)

A Virtual WAN hub create is dominated by its managed router reaching a
Provisioned routing state: measured live (Standard hub, eastus/eastus2),
the create ran **17-35 minutes** (plain fixture hub 17-20m; a hub whose
scenario composes a route map ran ~35m -- the route-map child ALONE ran
**~17 minutes**, because the provider polls the router state before and
after the child create) and the delete **11-15 minutes**. A full
single-engine hub lane totals **~50 minutes**; budget `-timeout=120m`
per engine. Budget the SAME hub cycle inside any lane whose prerequisite
chain deploys the fixture hub -- the hub-connection, ExpressRoute-gateway,
and vWAN VPN-gateway families all pay ~17-20m up and ~13m down for the
fixture before their own resource starts. One hub per region per WAN:
scenario hubs must live in a different region than the fixture hub
(eastus2 vs eastus in this repo) so overlapping lanes can never collide.

### Long-running Azure kinds (ExpressRoute gateways in vWAN hubs)

An ExpressRoute gateway in a Virtual WAN hub is the vWAN family's second
slow class: measured live (one scale unit, eastus), the create ran
**~27 minutes** and the delete **~13 minutes**, and the gateway bills
(~$0.42/hr per scale unit) from creation. Its lane also pays the full
fixture-hub cycle first (see above) -- a single-engine lane totals
**~70-75 minutes**; budget `-timeout=180m` per engine.

### Long-running Azure kinds (vWAN VPN gateways)

A site-to-site VPN gateway in a Virtual WAN hub is the vWAN family's
third slow class: measured live (one scale unit, eastus, consistent
across four consecutive creates on both engines), the create ran
**32-36 minutes** and the delete **11-13 minutes**, and the gateway
bills (~$0.36/hr per scale unit) from creation. Its lane also pays the
full fixture-hub cycle first (see the Virtual WAN hubs section) -- a
single-engine gateway lane totals **~80 minutes**; budget
`-timeout=180m` per engine (more with the import round-trip enabled).
The VPN-gateway-connection lane pays the ENTIRE family inside
DEPENDENCIES-UP (hub ~18m + gateway ~36m deploy-and-verify) before its
own minutes-fast tunnel -- its lane totals ~90 minutes per engine;
budget `-timeout=210m`. ARM allows ONE VPN gateway per hub: the
fixture gateway occupies the fixture hub's slot, so the gateway and
connection lanes must run SEQUENTIALLY, and a wedged gateway teardown
blocks every subsequent lane needing that slot until swept.

### Long-running Azure kinds (point-to-site VPN gateways)

A point-to-site VPN gateway in a Virtual WAN hub is the vWAN family's
fourth slow class, timing-identical to its site-to-site sibling:
measured live (one scale unit, eastus, consistent across both
engines), the create ran **32-33 minutes** and the delete **11-14
minutes**, and the gateway bills (~$0.36/hr per scale unit) from
creation. Its lane pays the fixture-hub cycle first (hub ~17-23m up,
~14m down) plus a seconds-fast fixture VPN server configuration -- a
single-engine lane totals **~80 minutes**; budget `-timeout=180m` per
engine (240m with the import round-trip enabled). ARM allows ONE P2S
gateway per hub -- a slot SEPARATE from the hub's site-to-site VPN
gateway slot, so a P2S lane and an S2S lane never collide on the slot,
but two P2S lanes sharing a fixture hub must run SEQUENTIALLY, and a
wedged gateway teardown blocks the hub's P2S slot AND the hub's own
deletion until swept.

### Long-running Azure kinds (ML managed online deployments)

A managed online deployment provisions a real VM (no scale-to-zero).
Measured live (one Standard_F2s_v2, eastus, both engines): create
**17-18 minutes**, delete **~6 minutes**. The lane also pays the
fixture workspace chain plus a fixture endpoint (~10-12 min up,
~8 min down) and a SETUP-phase model registration (~20 s). A
single-engine lane totals **~42-44 minutes**; budget `-timeout=90m`
per engine. The instance bills from provisioning to destroy.

Azure's MFE can answer the create LRO with `InternalServerError`
("Internal error. Please see troubleshooting guide") in under a
minute -- `percentComplete: 0`, no field detail. The same body
succeeds on retry (and succeeded on the other engine minutes
earlier). Treat that 500 as a transient service fault: wait out
the failed lane's teardown, retry once, do not debug the module.
A second identical 500 is the finding (quota, image-build, or a
real body defect) and gets its own recorded boundary.

### A dirty `e2e/profile.yaml` on a shared checkout is a LIVE proof lane's state

The proof workflow flips a kind's profile `pending_proof` -> `green`
immediately before its lanes and keeps the flip UNCOMMITTED until the
session's wrap-up commit -- so on a checkout shared by concurrent agent
sessions, an uncommitted `status: green` on a pending-proof kind is
the signature of a proof lane running RIGHT NOW, not stray drift. A
concurrent session that discards it (observed live: an authoring session's
wrap-up reset the flip mid-lane) makes the proof session's next lane
silently skip with "profile status is pending_proof". Before discarding
any dirty profile you did not edit, check for a live proof session; the
proof session guards itself by re-checking the profile status right before
each lane launch.

### Offer-restricted services on free/PAYG subscriptions (probe, don't roulette)

Some Azure database services restrict provisioning PER REGION on free-tier
and new pay-as-you-go subscriptions: the ARM API returns
`LocationIsOfferRestricted` (PostgreSQL/MySQL Flexible Server) or
`ProvisioningDisabled` (Microsoft.Sql logical servers) in the restricted
regions. Verified on the test subscription: `eastus`, `eastus2`, and
`westus2` are blocked for PostgreSQL while `westus3`, `centralus`,
`canadacentral`, `northeurope`, and `uksouth` are clean — the restriction
is REGIONAL, not subscription-wide, so do not record a deferral after two
failures; find a clean region instead.

For PostgreSQL the per-region flag is queryable UP FRONT — probe before
picking (or moving) a scenario region:

```bash
az rest --method get \
  --url "https://management.azure.com/subscriptions/{sub}/providers/Microsoft.DBforPostgreSQL/locations/{region}/capabilities?api-version=2024-08-01" \
  --query "value[0].restricted"   # "Disabled" == provisioning allowed
```

Each RDBMS carries its OWN restriction footprint — do not assume they
match. Verified live on the test subscription: `westus3` is clean for
PostgreSQL but blocked for MySQL (`ProvisionNotSupportedForRegion`),
while `westus2` is blocked for PostgreSQL but clean for MySQL. MySQL's
capabilities endpoint is itself the probe, just with a different signal:
a restricted region answers 500 `InternalServerError`, a usable region
returns its edition ladder:

```bash
az rest --method get \
  --url "https://management.azure.com/subscriptions/{sub}/providers/Microsoft.DBforMySQL/locations/{region}/capabilities?api-version=2023-12-30" \
  --query "value[0].supportedFlexibleServerEditions[].name"
```

Microsoft.Sql has no public equivalent — fall back to one live attempt.
Verified on the test subscription: `eastus` is blocked for Microsoft.Sql
logical servers (`ProvisioningDisabled`) while `westus3` and `centralus`
are clean.

Microsoft.Sql adds its own TRANSIENT failure shape on top of the
restriction class: a logical-server create in a CLEAN region can return
`OperationTimedOut` ("The operation timed out and automatically rolled
back. Please retry the operation."). The rollback is asynchronous — for
several minutes afterward the half-created server is invisible to
`az sql server show`/`az resource list` yet still blocks its resource
group's deletion (`ResourceDeletionFailed`), and an explicit
`az sql server delete` answers `DropLogicalServerAlreadyInProgress`. A
`pulumi destroy` of the resource-group stack issued during that window
can hang far past the RG-delete norm. Treat it as transient: kill the
hung destroy if needed, wait for the in-progress drop to finish (the RG
delete then succeeds), and retry the lane — do not debug the module.
A server may live in a different region than its resource group, so the
shared fixture RG serves unchanged when a scenario pins a different
region. True subscription-wide gates do exist (the quota-increase link
in the ARM error is the fix) — but conclude that only after a
probe-verified clean region also fails.

App Service adds its own shape: new PAYG subscriptions carry ZERO
Basic-tier VM quota in some regions, and the rejection is a misleading
`401 Unauthorized` whose body says "Operation cannot be completed
without additional quota ... Current Limit (B1 VMs): 0" — a quota
signal wearing an auth status code, not a credential problem. The
restriction is per-region (verified on the test subscription: `eastus`
blocked, `westus3` clean) and the cheap probe is a one-off
`az appservice plan create --sku B1` in a throwaway resource group. An
App Service PLAN pins the region for every app on it — apps must live
in their plan's region — so re-regioning an app scenario means
re-regioning its plan fixture (the fixture resource group serves
unchanged; a plan may live in a different region than its group).

Cosmos DB adds a THIRD failure shape to this class: transient CAPACITY
rejection rather than offer restriction. `eastus` answered
`ServiceUnavailable` ("high demand in East US region for the zonal
redundant (Availability Zones) accounts") for a plain single-region
account that never asked for zones — Azure routes new accounts through
zonal placement internally, so the error hits non-zonal manifests too.
There is no up-front probe (the provider `locations` list still
advertises the region); treat `ServiceUnavailable` on Cosmos account
creation as a region-capacity signal and move the scenario-local
accounts to a quieter region (`westus3` verified clean) instead of
recording a deferral or filing quota requests.

Cosmos DB SQL data-plane RBAC (`cosmosdb_sql_role_assignment`) adds a
Pulumi-module constraint azurerm does not surface: pulumi-azure enforces
a 24-character logical resource name on `SqlRoleAssignment`, and when
the Azure `name` (a GUID) is unset it autogenerates from that logical
name — producing invalid non-UUID values like `mainaa5aa87`. Forge the
Pulumi module to (1) use a short logical name (`"main"`, mirroring the
Terraform module's single resource) and (2) generate an explicit UUID
for the Azure `name` when the spec does not pin one, matching azurerm's
create-time UUID generation. The sibling `SqlRoleDefinition` needs the
same explicit-GUID treatment for `role_definition_id` when unset; its
logical name can stay on `metadata.name`.

### Plan-gated Cloudflare products: probe the wall, run on an operator-arranged paid zone

Several Cloudflare products refuse EVERY create on a free-plan zone, each
with its own error shape (all measured live 2026-08-27): Snippets answer a
code-less "snippets are not allowed", standalone Health Checks answer 400
code 1002 "health checks disabled for zone", Waiting Rooms answer 400 code
1034 "Zone not entitled to this functionality". Two disciplines: (1) probe
the wall on BOTH a throwaway zone and the operator's sanctioned ACTIVE zone
before concluding -- the same refusal on both proves plan tier, a
difference proves delegation state (the DNSSEC precedent); (2) when the
operator arranges a paid-plan zone, the lanes run on it through the
env-gated arm (`planton.dev/e2e-required-env` +
`${E2E_ENV:PLANTON_E2E_CLOUDFLARE_ZONE_ID}`) -- run-scoped fixture zones
are always free-plan, so a registry zone prerequisite cannot carry a
paid-product lane, and any registry-installed fixture of a plan-gated kind
(the snippet fixture consumed by snippet rules) must itself reference the
env-injected zone. Products the account's plans cannot reach stay recorded
entitlement deferrals with the plan named as the unblock.

Five refinements to the same class (all measured live 2026-08-27):

- **The entitlement refusal can wear QUOTA clothing.** Logpush job creation
  below Enterprise answers 403 code 1004 "creating a new job (for
  http_requests dataset) is not allowed: exceeded max jobs allowed" -- on
  zones carrying ZERO jobs, Free and Pro alike. A plan without the product
  entitlement has a job quota of zero, so the "quota exceeded" message IS
  the plan wall. Read a quota message on a fresh fixture as an entitlement
  suspect and settle it with one probe on the sanctioned paid zone.
- **A full-WRITE token policy is not full access: some product families
  split read from write.** The harness token carries every write
  permission group and its creates/deletes succeed everywhere -- but Web
  Analytics (RUM) reads answer 403 code 10000 "Authentication error" under
  it: `Account Settings Write` creates sites while reading them back needs
  the separate `Account Settings Read` group (probe-proven by minting a
  temporary token with just that group). Consequences: a 403 on a READ
  under a write-loaded token is a missing READ GROUP suspect before it is
  a user-actor-endpoint suspect -- distinguish them by probing with a
  purpose-built temporary token (cheap, self-cleaning, and decisive),
  because the two diagnoses have opposite outcomes (a token edit vs an
  honest deferral). Terraform providers need the read side for EVERY
  refresh, so a read-walled family breaks mid-lane with orphans that only
  direct API DELETEs (writes -- which still work) can sweep.

- **`editable=true` in the zone-settings list is NOT a write guarantee.**
  The flag describes the settings class's plan-editability; a setting can
  still carry a separate product gate. `ciphers` reads editable=true on a
  Free zone yet every write answers 400 code 1023 "Advanced Certificate
  Manager is required". Probe the WRITE, not the read, before calling a
  setting free.
- **Per-zone SUBSCRIPTIONS gate independently of plan tier.** Advanced
  Certificate Manager gates Total TLS and every per-hostname TLS override
  with 401 code 1450 on Free and Pro zones alike -- upgrading the plan
  does not open them; only the per-zone ACM subscription does. Name the
  subscription (not a plan) as the unblock in these deferrals.
- **A pending zone can answer 400 code 1000 "Invalid zone identifier" for
  a setting that does not exist until activation** (`auto_origin_tls_kex`).
  The zone id is fine -- the same write succeeds on an ACTIVE zone. Treat
  1000-on-a-fresh-fixture-zone as a delegation-state suspect, not an id
  bug, and settle it with one write probe on the sanctioned active zone.
- **Product ENROLLMENT gates fire before everything -- even reads -- and
  neither plan tier nor a subscription opens them** (measured live
  2026-08-28). Cloudflare for SaaS answers 400 code 1404 "No quota has
  been allocated for this zone or for this account" on custom-hostname
  creates AND the bare LIST, identically on a pending fixture zone and the
  active Pro zone; the fallback-origin PUT answers its own 400 code 1456
  "This feature is available with SSL for SaaS". The unblock is a
  dashboard enrollment on the zone (SSL/TLS -> Custom Hostnames, card on
  file; free tier included), not a plan upgrade -- name the enrollment as
  the unblock, and expect the gate to mask every downstream risk (the
  fallback origin's documented token-PUT 403 cannot even fire until the
  enrollment opens the surface).
- **The delegation-state wall can wear an OWNERSHIP message.** Origin CA
  certificate requests for a hostname under a PENDING zone answer 400
  code 1010 "This zone is either not part of your account, or you do not
  have access to it" -- even though the zone IS on the account; the
  identical request for an ACTIVE-zone hostname succeeds with the same
  token (probe-proven both ways, 2026-08-28). Same discipline as the
  1000 class: settle ownership-flavored refusals on fresh fixture zones
  with one probe against the sanctioned active zone.

### Settings-singleton verifiers: pick a surface that answers on every plan

A settings-family verifier probes ONE endpoint as the family's existence
surface, and that endpoint must answer on the cheapest zone a lane can
run on. The natural-looking choice can be read-gated: Cloudflare's
`cache_reserve` GET answers 400 code 1135 "not available for your plan
type" on Free AND Pro zones, so a verifier registered on it would fail
every honest verify phase against a free fixture zone. Probe the
verifier's own GET on a free zone before registering (the cache-settings
verifier probes `cache/tiered_cache_smart_topology_enable`, measured
answering editable:true on every plan even before any write).

### No-op-destroy singletons on a SHARED zone: write the default value

An env-gated arm that manages a no-op-destroy singleton on the operator's
sanctioned (shared, long-lived) zone abandons whatever it wrote when the
lane destroys. The hygiene idiom: declare Cloudflare's DEFAULT value in
the scenario -- the lane still proves the full lifecycle (deploy, verify,
idempotency, blind import round-trip, destroy) while the shared zone ends
exactly as it started. Never write a non-default value to a no-op-destroy
surface on a zone the lane does not own.


### Long-running Azure kinds (Bastion hosts)

A Bastion host is the ~10-minute duration class outside gateways:
measured live (BASIC SKU, eastus, dedicated AzureBastionSubnet), the
create ran **10-14 minutes** (13m33s Pulumi, 9m59s Terraform) and the
delete **6-9 minutes** (6m16s / 8m41s), and the host bills (~$0.19/h)
from creation. A full single-engine lane (fixture chain up, deploy,
verify, destroy, verify-gone, chain down) totals **~35-45 minutes**
because the shared subnet and address install profiles deploy every
document (~13 fixture deploys at ~1 minute each) before the host
starts; budget `-timeout=90m` per engine (120m with the import
round-trip enabled).

### Private DNS Resolver family: serialized lanes, ~16-minute class

The Private DNS Resolver family (resolver, forwarding ruleset, virtual
network link) is a hard-serialization family: Azure allows ONE resolver
per virtual network and ONE endpoint per delegated subnet, and every
lane in the family -- the resolver's own smoke AND the fixture resolver
the ruleset/link chains deploy -- anchors the same fixture network and
delegated subnets. **Never run any two of this family's lanes
concurrently**, and never use the `make e2e-test-kind` wrapper for
the resolver (its unanchored `-run "Test.*AzurePrivateDnsResolver"`
regex matches all three kinds' test entries at once); use exact
anchored filters like `-run 'TestAzurePrivateDnsResolver_Pulumi$'`.
Measured live (eastus, both engines): every lane in the family lands in
a tight **~15.5-17.5 minute** band -- resolver deploy 2m40s-3m08s and
destroy ~2m30s (endpoint deletes poll past ARM's first answer), ruleset
and link deploys/destroys 20-35 SECONDS each, with the ~7-8 minute
fixture chain up and down dominating everything. Budget `-timeout=90m`
per lane; endpoints bill hourly (cents for a lane-length life),
everything else is free at rest.

### Silently dropped fixture-chain deletes after resolver-endpoint teardowns: the resurfacing resource group

Twice in one proof session, the lane teardown following a fixture
RESOLVER destroy reported every dependency destroyed -- `pulumi
destroy` succeeded per stack, no retries consumed -- while Azure kept
the fixture VNet, most of its subnets, and the resource group. The
delete-side signature to recognize:

- The engines' subnet/VNet/RG deletes are ACCEPTED (destroy exits
  clean) but ARM never runs them -- the session-055
  DeleteThenPoll-returned-success-with-no-delete-job class, here hitting
  the network chain within minutes of the resolver's endpoint deletes
  (whose subnet-association cleanup lags server-side).
- The resource group can RESURFACE: an `az group list` probe right
  after teardown read clean, and a minute later the RG was back
  (provisioningState `Succeeded`) holding the VNet -- ARM hid it during
  the accepted-then-failed group delete. Probe AGAIN ~90 seconds later
  before trusting a clean read between this family's lanes.
- Nothing genuinely refuses deletion: an explicit
  `az group delete -n <fixture-rg> --yes` clears the whole chain in
  ~1-4 minutes, first try.

The next lane fails loud and cheap at DEPENDENCIES-UP (`a resource with
the ID ... already exists`, ~17s in) -- that gate working as designed.
The remedy is environmental, never a module edit: delete the fixture
resource group explicitly, re-probe after the resurface window, re-run
the failed lane. Both occurrences' re-runs passed with zero changes.

The trigger is NOT resolver-specific: the same signature (teardown
reports every dependency destroyed, the fixture RG later answers
`az group list` again, the next lane's fixture create collides) fired
after a plain Container App Environment chain teardown whose
DEPENDENCIES-DOWN passed cleanly. Treat it as a general Azure
delete-side class on fixture resource groups; the remedy is identical
and the explicit group delete has cleared it first-try every time.

### Bare `ServiceUnavailable` on an ARM create LRO: transient, retry the lane once

Some ARM operations fail their create's long-running poll with a bare
`ServiceUnavailable` -- empty error code, message "The service is
unavailable now. Please retry the request later." -- minutes after the
resource reads as materializing (a mid-poll GET saw it `Updating`).
First live member: a Network Watcher flow log create with Traffic
Analytics polled 12 minutes into that answer, Azure rolled the
half-created flow log back cleanly (NotFound moments later, nothing
stranded), and the IDENTICAL manifest created in 36 seconds on the
retry. This is the ML MFE `InternalServerError` class wearing a 503:
treat the first occurrence as a transient service fault -- wait out the
failed lane's teardown, verify the half-created resource rolled back
(flow logs live under the watcher in `NetworkWatcherRG`, NOT the
fixture resource group, so check there), and retry once before touching
the module. A second identical failure is the finding.

### Front Door: fast creates, ~18-minute profile deletes

Azure Front Door (Standard/Premium) inverts the usual timing profile:
every resource in the family CREATES in seconds-to-minutes (profile
~1-2 min; endpoints, origin groups, origins, and routes each well under
a minute), but PROFILE DELETION runs ~18 minutes wall time (verified
live on both engines; the service tears the global edge deployment down
before ARM confirms). Consequences for scenario budgeting:

- Any scenario whose chain includes a Front Door profile fixture costs
  ~20-27 minutes per engine, dominated entirely by the fixture teardown.
  Child-resource deletes inside a live profile are fast; it is only the
  profile itself that is slow.
- Deleting the fixture RESOURCE GROUP does not dodge this: the RG delete
  waits on the profile delete inside it.
- Estimate a full family suite accordingly (10 dual-engine runs measured
  ~3.7 h total) rather than assuming CDN-family resources are cheap
  because they create quickly.

### Vendor-catalog IDs in fixtures: look them up, never infer them

When a scenario (or preset, or hack manifest) carries an ID from a
provider-curated catalog -- a managed WAF rule ID, a curated rule-set
name/version, any value whose legal vocabulary lives server-side -- look
the real IDs up before writing the fixture; a plausible-looking ID
passes every offline gate (the schema types it as a free string) and
fails only at live apply. The lookup sources, in order: the service's
own catalog API (e.g. Azure's
`GET .../providers/Microsoft.Network/frontDoorWebApplicationFirewallManagedRuleSets`
lists every rule group and rule ID per set version) and the provider
clone's acceptance-test fixtures. The trap that motivated this: Azure
bot-manager rule IDs carry a `Bot` prefix (`Bot300700`) while the
default-rule-set IDs are bare numerics (`942100`) -- an inferred bare
`300700` was rejected by ARM on both engines with "managed rule IDs are
not supported".

### Angle-bracket placeholders in canonical manifests fail the offline plan gate

A kind's `e2e/manifest.yaml` is the canonical validated example — refgen's
Example source AND an offline-plan fixture — so every reference-shaped
value in it must be syntactically REAL, never a `<placeholder>`. Provider
schemas validate resource-identifier syntax at plan time (the AWS provider
runs `ValidARN` on every ARN-typed argument), so `value: "<sns-topic-arn>"`
passes proto validation (a free string) and fails the offline `tofu plan`
with "invalid ARN: arn: invalid prefix". Use realistic well-formed values
(`arn:aws:sns:us-west-2:123456789012:order-events`,
`subnet-0a1b2c3d4e5f60001`) — they document the expected shape for users
and agents, and they keep the manifest a working plan fixture. The same
rule already governs presets; the trap here is that a manifest predating
the offline gate can hide placeholders for years.

### Placeholder domains in receiver/endpoint URLs are server-validated

When a fixture (or preset, or hack manifest) carries a URL the SERVICE
will call back to -- a notification webhook, an alert receiver, an
integration endpoint -- do not use documentation placeholder domains.
Some services validate the URI server-side at create and reject blocked
domains outright: Azure Monitor action groups return 400
`WebhookServiceUriBlocked` for webhook receivers on `example.com`, on
both engines, while every offline gate passes (the receiver URL fields
are sensitive-annotated and deliberately carry no value rules, so the
schema cannot screen domains). Use a real domain the fixture plausibly owns
(the project's own domain works; the service does not probe the URL at
create, it only screens the domain). Presets and hack manifests should
carry a domain-you-own shape (e.g. `hooks.yourcompany.com`) so users
never copy a blocked placeholder.

### A stale local `az` CLI silently drops new API surface (false-negative evidence)

When a lane captures evidence with `az` on a NEWLY-modeled field and the
field reads back ABSENT while its same-wave siblings are present, verify
the CLI's own API model knows the field before treating the absence as a
module or provider defect. The installed CLI's bundled service models lag
new provider surface, and unknown response members are silently
discarded -- a false negative that pattern-matches an engine silent-drop
bug and burns diagnosis time (the AWS section's CloudFront
`CacheTagConfig` incident is the worked example, with the skeleton-probe
technique). Prefer evidence readers whose model is pinned WITH the repo:
the engine's own refresh/plan diff, or a probe through the repo's pinned
Azure SDK. The class is the sibling of the stale-installed-`planton`
binary lesson -- stale local tooling produces false readings in both
directions.

### Vendor-constant casing: an SDK constant's Go identifier is not its wire value

When a module maps a spec enum to a provider's string vocabulary, read
the SDK constant's STRING VALUE, never its Go identifier -- the two can
differ in casing, and provider schemas validate case-sensitively (e.g.
azurerm's `StringInSlice(..., false)`). The trap that motivated this:
the frontdoor SDK declares `TransformTypeURLDecode TransformType =
"UrlDecode"` -- an identifier-derived `"URLDecode"` passes every offline
gate that does not render a plan and fails at plan time on both
engines. Two defenses: (1) verify every enum map row against the SDK
constants file (or the provider schema's validator list), and (2) make
sure at least one scenario or hack manifest exercises every mapping row
whose casing is irregular, so the offline plan gate and the live suite
keep it covered -- a mapping row no fixture uses is dead code that
validation cannot see.

### Service-created default sub-resources cannot be adopted declaratively

Some Azure services auto-create a well-known child resource the moment a
parent exists -- Service Bus subscriptions get a catch-all filter rule
named `$Default`, and similar service-created defaults exist elsewhere.
It is tempting to model "replace the default" as declaring a resource
with the same name, expecting ARM's CreateOrUpdate to upsert it. That
never reaches ARM: both engines' azurerm create paths run an
import-existence check first and fail with "a resource with the ID ...
already exists -- needs to be imported" (live-confirmed on both engines;
the check exists precisely so Terraform-model tools never silently adopt
state they did not create). The honest modeling: reserve the
service-created name in the spec (a CEL rejecting it with a message that
teaches the alternative), document declared siblings as ADDITIVE
alongside the default, and teach the one-time out-of-band removal (an
`az` CLI delete) where restrictive behavior is wanted. No offline gate
catches this class -- the plan renders fine and only the live create
collides -- so treat every "declare over a service-created default"
design as suspect until a live run proves it.

### Provider-accepted values can be SERVER-RETIRED: SKU consolidations reject at create

The pinned provider's static vocabulary lags Azure's retirement schedule,
so a value every offline gate accepts can be rejected by ARM at create
with a retirement error. Live-confirmed classes on the VPN gateway
family: `NonAzSkusNotAllowedForVPNGateway` (new non-AZ VpnGw1-5 creates
blocked since 2025-11-01 -- only the AZ tiers and BASIC remain
creatable) and, chained behind it,
`VmssVpnGatewayPublicIpsMustHaveZonesConfigured` (an AZ-SKU gateway
demands ZONES on its Standard public IP -- a no-zone fixture address
that served the non-AZ world fails the AZ world). When a create rejects
with a retirement-class error: fix the SPEC (retire the values with
reserved numbers/names per the catalog's removal-hygiene precedent),
move scenarios/fixtures/presets to the successor values, and land the
retirement on the kind's user surfaces -- never band-aid just the
scenario. Retirements also arrive in CHAINS: re-run the lane after each
fix expecting the next constraint in the family to surface.

### Some ARM contracts exist ONLY server-side: budget one live probe for the flagship combination

The azurerm provider is the completeness floor, but it is NOT a complete
map of ARM's rejection surface: some cross-field contracts appear in no
schema validator, no CustomizeDiff, and no create-path check -- they live
only in ARM's regional service. Example (live-confirmed): a firewall
attached to a firewall policy must not carry firewall-level DNS
parameters -- ARM rejects the create with
`AzureFirewallDNSConfigNotAllowedForVhubOrVnetWithPolicy` ("DNS
configuration should be managed by policy"), yet the provider happily
plans and sends the combination. The consequence for scenario design:
make the FIRST live scenario for a kind exercise the flagship FIELD
COMBINATION users will actually deploy (here: policy-attached firewall
plus every side-channel knob the policy also owns), because a
source-diff of the provider cannot prove combinations the provider never
validates. When such a rejection surfaces, front-load it as a spec CEL
(with the ARM error code in the message trail), fix the scenario, and
record the contract in the kind docs -- the next kind in the
same service family should check for sibling "managed by the parent"
exclusions up front.

### Create-only fields the provider never reads back make blind imports plan a REPLACE

A provider's Read function is not guaranteed to populate every argument
it accepts at create -- some create-only inputs (a snapshot's
`source_resource_id`/`source_uri` at the azurerm v5 pin is the
live-caught case) are simply never set from the ARM response. On the
normal apply path nothing surfaces: the value persists in state from
the apply, so even the IDEMPOTENCY re-plan stays clean. The blind
import round-trip is the ONLY gate that catches it: a fresh import
holds a null for the field, the config supplies a value, and when the
field is ForceNew the post-import plan proposes destroy+create -- which
the round-trip oracle rightly refuses (replaces always fail; declared
tolerances cover in-place updates only). The remedy is NEVER a
tolerance: make the field create-time-only as a CONTRACT -- lifecycle
`ignore_changes` in BOTH engines, the spec field comment rewritten to
teach that edits are ignored and a new capture is a new resource, and
the kind's GUIDE carrying the operational judgment. For artifact-class
kinds (snapshots, images) this is also the safer contract: a ForceNew
source edit would silently DELETE the artifact and recapture from
current state. Check the provider's Read function (does it `d.Set` the
field?) the moment a round-trip reports a replace on a create-only
argument. Second AWS instance: `aws_acmpca_certificate`'s five
issue-request arguments (csr, signing_algorithm, template_arn,
validity, api_passthrough — upstream's own import test ignores the
full set). The stakes are maximal there: the blind round-trip planned
a delete+create on the CA's own ACTIVATION certificate — re-issuing a
trust anchor adopters pin by fingerprint — and the install resource
cascaded. Note a `config_only_attributes` declaration CANNOT absorb
this class (tolerances cover in-place diffs; these fields force
replaces) — the module-side ignore is the only honest fix, after which
the tolerance is dead weight and gets retired.

A third class turns a tolerated in-place diff into a replacement through the module's own wiring: the CASCADE. An importer that writes stand-ins (a setting with no cloud side at its schema default, the desired document as the live object) leaves an in-place diff the tolerances accept, and `replace_triggered_by` on that resource replaces every waiter it names, while `force_new` replaces the resource itself. First measured on `kubectl_manifest` (the four rollout-waiting workload kinds, the Job, the CloudNativePG series backup, two operators' readiness gates). The stand-in can be dangerous as well as noisy: the importer writes `apply_only = false`, and the provider's delete reads it from the state, so replacing a rollout waiter that applies the workload a second time would delete the workload. No tolerance can absorb a replace, and dropping the trigger breaks what it is for, so the import records the configured values over the importer's stand-ins (`pkg/iac/tofu/importsettle`, shape 4): the settings always, and the manifest when the live object holds every field it sets. A live object that really differs keeps its manifest, and the plan shows the difference.

The SECRET sub-class takes the OPPOSITE remedy. When the never-read-back
ForceNew field is a write-only SECRET (first live case: a container
group's secure environment variables), `ignore_changes` is wrong --
rotating the secret is SUPPOSED to replace the resource, and ignoring it
turns rotation into a silent no-op. There the truth is that a
secret-bearing config can only plan a one-time replace after any import;
the secret-bearing SCENARIO opts out of the round-trip with the
reason-carrying `planton.dev/e2e-import-roundtrip-skip` annotation, the
recipes keep proving on the kind's secret-free scenarios, and the kind's
docs teach the one-time convergence replace after adoption. Choose by
asking "should editing this field replace the resource?" -- no
(immutable creation history) means ignore_changes; yes (rotatable
secret) means the annotation.

The annotation's second structural class: a SINGLETON COMPANION with no
upstream importer whose re-create the cloud REFUSES while the live object
exists. A not-importable type normally rides the catalog's
`not_importable_upstream_reason` -- the round-trip skips its import and
proves the adopter's re-create path instead -- but that tolerance is
honest only for upsert-convergent creates (idempotent PUTs). "No upstream
importer" includes an importer that EXISTS but cannot run: measured
2026-08-27, cloudflare_snippet's ImportState seeds identity only and the
resource's Read then dereferences a pointer field tagged no_refresh that
only a create populates -- every imported snippet panics the provider
("Plugin did not respond"). A crashing importer is declared with the
same machine field, evidence in the reason, and the upsert-adopt path
carries the proof (snippet create is an upsert by name). When the
create is a plain POST and the service enforces one-per-parent, the
re-create is rejected with the object still live, so NO recipe can
converge: the companion-bearing scenario opts out with the annotation
(reason naming the measured error), the parent's importer keeps proving
on a companion-free scenario, and the kind's docs teach the real adoption
path (delete the live companion first, or leave it managed outside).
First users, both measured 2026-08-26: Cloudflare queue consumers --
POST `.../consumers` answers 400 code 11004 "already has a consumer"
(one consumer per queue by design) -- and Cloudflare R2 bucket event
notifications -- the per-queue PUT MERGES rules instead of replacing
them, so an identical re-put answers 400 code 11020 "rules have invalid
overlap".

### The Stainless decode-over-prior-state asymmetry: import-only diffs in BOTH directions

Auto-generated (Stainless-style) providers decode API responses OVER the
prior model, so an attribute the GET omits keeps whatever the state
already held. On the create path that means the configured value
survives every refresh -- the IDEMPOTENCY re-plan stays clean and
nothing looks wrong. On the import path there IS no prior value, so the
same attribute lands null, and the post-import plan shows an in-place
update the normal lifecycle never produces. The MIRROR direction also
exists: an attribute the GET ECHOES (a server default like `false`)
gets restored on import where a guarded module deliberately omitted it,
and the plan proposes "unsetting" it. Both directions are the
import-restore gap class: no module fix is right (the writes are no-ops
against the cloud's real state), the remedy is a
`write_normalized_attributes` declaration on the provider catalog row
citing the upstream import test's own `ImportStateVerifyIgnore` list,
plus a GUIDE note teaching adopters the one-time first-apply update.
First measured users (Cloudflare v5.23.0, live 2026-08-26): Access group
`is_default` and Access policy `approval_required`/`isolation_required`/
`purpose_justification_required` (omitted-by-GET direction); Access
application `auto_redirect_to_identity`/`enable_binding_cookie`/
`options_preflight_bypass` (echoed-by-GET direction). The upstream ignore
list is the map: check it during the PRE-LANE pass and declare from
measurement, never blanket-tolerate.

### The create response omits computed attributes the GET returns: the read-after-create class (module-fixable)

Some Cloudflare create endpoints answer with a MINIMAL body (the alerting
webhook POST returns only `{id}`; the Web Analytics site POST omits the
`ruleset` object -- both measured by direct POST-then-GET, 2026-08-27),
while the resource GET returns the full body. Auto-generated providers
decode create responses without a read-after-create, so every computed
attribute the create response omitted sits NULL in state until the first
refresh backfills it. Three failure shapes, worst first: (1) a module
expression dereferencing the attribute (`resource.ruleset.id` feeding a
folded child resource) HARD-FAILS the apply; (2) an output riding the
attribute ships EMPTY on first deploy on both engines -- a wrong output,
not just noise; (3) on Terraform, the first refresh backfills the value
and flips the output, failing the strict idempotency re-plan with a
"Changes to Outputs"-only diff. The fix is module-side and cross-engine: a
read-after-create (Terraform data source keyed by the created resource's
id; the Pulumi Lookup...Output invoke) carries those attributes instead of
the resource -- and on Pulumi the lookup results need explicit
`pulumi.ToSecret` re-marking, because `AdditionalSecretOutputs` on the
resource does not cover lookup results. Diagnose in one probe: direct API
POST, inspect the create response body, GET the object, diff the two.
First measured users: `cloudflare_notification_policy_webhooks` (`type`),
`cloudflare_web_analytics_site` (`snippet`).

The same diagnosis can uncover a sharper sibling truth: a null sub-object
may be IDENTITY-DEPENDENT rather than read-dependent. The Web Analytics
site's `ruleset` is not omitted-by-create -- it NEVER exists for
host-identified sites and ALWAYS exists (create response included) for
zone-linked ones, which makes any host+rules configuration structurally
undeployable (the rules attach to the ruleset). That class is fixed in the
SPEC (a CEL wall forbidding the impossible combination, taught on the
fields) plus null-safe outputs -- not by a read-after-create, which cannot
conjure an object the API never creates. Run the probe on BOTH identity
variants before concluding which class you have.

### A transitioning phase is never an output: the async-phase-output class

Distinct from the read-after-create class above (where a stable value
merely arrives late): some resources carry a status attribute that
GENUINELY TRANSITIONS server-side after create (a certificate deployment
moving pending_deployment -> active seconds later). Exporting it as a
output makes strict idempotency structurally unpassable -- the
refresh after the transition flips the output, `-detailed-exitcode`
answers 2 on a "Changes to Outputs"-only diff, and a real customer sees a
phantom pending change on every plan after the transition. No
read-after-create fixes it (the create-time read captures the WRONG
phase), and no catalog tolerance can absorb an idempotency failure. The
fix is contract-level, in both engines: transitioning phases are not
deployment facts, so they are not outputs -- drop the output and
teach readers to query the provider's API for live phase. Outputs carry
only values that are stable once the apply returns (ids, names, expiry
timestamps). First measured user (live 2026-08-28):
`cloudflare_authenticated_origin_pulls_hostname_certificate` `status`
(the sibling `cloudflare_custom_ssl` `status` is the same class).

The class LURKS in kinds authored before the lesson existed: a
pre-lane verification pass caught it dormant in three certificate/SaaS
kinds (certificate pack, custom hostname, fallback origin) authored
weeks before the first live measurement. Before running any kind's
first lanes, grep its outputs for phase-named fields (`status`,
`state`, `phase`) whose provider docs describe an asynchronous
transition, and remove them proto-side (reserve the field number and
name) BEFORE the lane measures the failure for you. One honest nuance:
a phase output survives live proof when the transition never happens
inside a lane (a run-scoped zone's `status` stays `pending` for the
lane's whole life) -- that green is real but conditional on the
fixture's lifecycle, so leave proven kinds alone and catch the class in
kinds that have not yet run.

The class is not only enum-shaped phases -- it has a DIAGNOSTIC-LIST
form and a SCALAR form, both measured live 2026-08-29: a custom
hostname's `verification_errors` list deploys EMPTY and the server
appends "zone is not active yet" seconds later (the failing re-plan is
"Changes to Outputs"-only, with the resource itself converged), and a
certificate pack's `primary_certificate` is absent in the create
response, reads "0" seconds later, and becomes the real certificate id
as issuance progresses. The phase-name grep therefore under-catches:
audit every output whose value the SERVER can move without a config
change (error/warning lists, progress counters, ids of objects the
service creates asynchronously). A watched-and-cleared suspect list is
not a defect record -- the first lane decides; these two were left in
deliberately by the session that removed the `status` outputs, and the
next session's first lane convicted both.

### Multi-line ${E2E_ENV:...} values render as quoted YAML scalars, whole-value position only

Scenario token expansion is plain text substitution -- which corrupts the
manifest the first time an env value spans lines (PEM certificate/key
material: the second line lands outside the field's YAML scalar and
parsing fails at load). The framework renders a multi-line env value as a
double-quoted single-line YAML scalar (`\n` escapes) instead, and ONLY
when the token occupies a whole mapping value (`certificates:
${E2E_ENV:...}`); any other placement (mid-string, inside a block
scalar) has no safe mechanical rendering and fails loudly at expansion.
Authoring rule: give a PEM-carrying field the token as its entire value,
never compose it into a larger string. Single-line values keep
byte-identical plain substitution. Shell corollary: `$(cat cert.pem)`
strips the trailing newline -- harmless where modules canonicalize (the
mTLS certificate store), but keep it in mind when a service is
byte-exact about PEM form.

### Computed attributes without state-preserving plan modifiers: the perpetual re-plan class

Some auto-generated resources ship Computed (and Computed+Optional)
attributes with NO `UseStateForUnknown`-style plan modifiers, and pair that
with an API that echoes only the fields you sent. The combination is a
resource that CANNOT pass a refresh-inclusive idempotent plan on any
configuration shape: null computed members re-plan as "(known after apply)"
forever, and the first one inside a config-provided nested object turns
every plan into an in-place update. Know the two non-fixes before burning a
lane on them (both measured live 2026-08-26): sending the field explicitly
does not converge (the API accepts-and-drops the write, and the create
path's computed decode nulls it right back), and `lifecycle.ignore_changes`
cannot help (it filters the CONFIG merge, while this unknown is planned by
the PROVIDER afterward). Diagnose with three probes -- config shape absent /
empty-object / populated, plus a direct API POST-then-GET to see the sparse
echo -- and if all drift, the honest outcome is a DEFERRAL on the upstream
defect, never a weakened idempotency gate. First measured user:
`cloudflare_zero_trust_gateway_policy` at v5.23.0 (upstream issue #7106;
every shape drifts via `rule_settings.ignore_cname_category_matches` and
friends). Second measured user (live 2026-08-27): `cloudflare_ai_gateway` --
the WRITE-ONLY-BODY variant, where the API accepts whole object surfaces on
write but no read EVER returns them (`otel`/`spend_limits`; probe by direct
POST-then-GET) while the provider models them computed_optional and
refreshes them, so the unknown-flip fires even on configurations that never
set the fields, and a SET value is worse (refresh nulls state, planning a
REAL update forever). Its folded sibling `cloudflare_ai_gateway_dynamic_routing`
escalates the same asymmetry into a perpetual DESTROY-AND-RECREATE: the read
returns the graph only under a response path the provider never consults
(`version.data`), and the un-restorable attribute is RequiresReplace. Both
remedies re-measured non-fixing there, matching #7106. Contrast with the
decode-over-prior-state class above: that one is
import-only and tolerable by declaration; this one breaks the NORMAL
lifecycle and no catalog declaration can absorb an idempotency failure.
When only SOME of a resource's attributes are in this class, the deferral
still takes the whole kind on the affected engine -- but fix the honest
echo classes first (always-send booleans, server-default coalesces): the
diagnosis is only clean once every config-carried diff is dead and the
surviving drift is provably the provider's own unknown promotion.

### A PURE-computed attribute planning a phantom update: the ignore-changes class (module-fixable)

The fixable sibling of the perpetual re-plan class above. Some auto-generated
resources ship ONE pure-Computed attribute (never user-set, stable
server-side) with no `UseStateForUnknown` modifier, and the provider proposes
an in-place update on EVERY plan solely to re-mark it "(known after apply)" --
with a clean refresh (`plan -refresh-only` reports no changes) and zero config
drift. Two things distinguish it from the deferral class: the attribute is
NEVER SENT (pure computed, so ignoring it cannot mask a real write), and
`ignore_changes` DOES fix it (the unknown is the framework's computed-null
promotion on that one attribute, not a provider-planned value under a config
merge). The remedy is `lifecycle.ignore_changes` on exactly that attribute in
the Terraform module AND `pulumi.IgnoreChanges` on the same property in the
Pulumi module -- the BRIDGED provider surfaces the same phantom update in
previews (a preview never refreshes, but it DOES run the provider's plan
against stored state, so "Pulumi previews hide refresh drift" is NOT immunity
to this class). The output still reads the real value from state.
First measured user (live 2026-08-27, v5.23.0):
`cloudflare_zero_trust_device_default_profile.policy_id` -- both engines
measured drifting, both converged by the ignore.

A second, judgment-heavier member (live 2026-08-29):
`cloudflare_custom_hostname.ssl.certificate_authority`. Not pure-computed --
the field is USER-SETTABLE, but only on Enterprise (400 code 1459 rejects an
explicit value on any other plan, probe-measured), and when unset the server
assigns a CA AT RANDOM per create (consecutive identical creates measured
`ssl_com` then `google`), so config can never mirror the stored value and
always-send / server-default-coalesce fixes are impossible. The deciding
evidence for the scoped ignore was UPSTREAM'S OWN acceptance tests: every
ssl-bearing config in the provider's test suite wraps
`ignore_changes = [ssl.certificate_authority, ...]` -- the provider's authors
know the attribute cannot converge. When you mirror that recipe, document the
one real trade-off ON THE SPEC FIELD: an in-place change of the ignored field
no longer applies (here: Enterprise users changing CA must recreate). Never
widen the ignore beyond the attributes upstream's own tests convict.

### Settings endpoints that REJECT identical writes: the no-op-write wall (probe before reusing the write-the-default discipline)

The shared-zone discipline for no-op-destroy settings ("write the default
value -- prove the lifecycle while leaving the zone as found") silently
assumes the endpoint ACCEPTS a write that changes nothing. Not all do:
Cloudflare's Total TLS configure answers 400 code 1467 "No state between
current settings and new settings has changed" to a value identical to the
stored record (measured live 2026-08-29 -- the zone's first-ever configure
of the as-found value succeeded because it CREATED the record, and the
identical rewrite minutes later was refused, so the trap fires only from
the second run onward). A write-the-default arm on such an endpoint is
green exactly once and then fails every re-run at deploy. The re-runnable
shape is a REAL-CHANGE arm with a documented restore duty: write a value
that differs from the captured baseline, and restore the baseline
out-of-band after EACH engine's lane (also BETWEEN engines -- the second
engine's identical write hits the same wall). Contrast the zone-settings
PATCH surfaces and the kex toggle, which tolerate identical rewrites
(measured across many lanes) -- the wall is per-endpoint, so probe the
rewrite before designing the arm.

### The canonical LOCK decides the engine, not the pin RANGE -- and an upstream "fix" can change the failure mode

Every Terraform module here carries a committed `.terraform.lock.hcl`
pinning the exact provider build -- its projection of the catalog's
canonical lock, `catalog/_providers/.terraform.lock.hcl`; the `~> X.Y`
constraint in provider.tf only bounds what a DELIBERATE
`make lock-providers upgrade=<provider>` may select. Two traps measured live
2026-08-29 on `cloudflare_hostname_tls_setting`: (1) a defect fix released
within the pin range (v5.24.0 fixing the v5.23.0 Read) is NOT in your lane
-- the lock still selects v5.23.0 from the shared plugin cache, so verify
defect claims against the LOCKED version and record unblocks as "a release
carrying the fix + the canonical pin bump", never "already fixed upstream";
and (2) before citing a newer release as the unblock, RUN it once in a
disposable workdir (copy the module, drop the lock, pin the exact version)
-- v5.24.0's rewritten Read turned out to GET a per-hostname path Cloudflare
answers with 405 Method Not Allowed, replacing v5.23.0's silent
state-zeroing with a hard refresh error: the failure mode changed, the
defect did not close, and an unblock recorded from the diff alone would
have been false.

### IMPORT-ONLY convergence gaps: schema defaults and API auto-marks that refresh forgives but import does not

A lane can pass DEPLOY and the refresh-inclusive IDEMPOTENCY plan on every
scenario and still fail the blind import round-trip with a genuine in-place
update -- because Optional+Computed semantics forgive an omitted config
against a refreshed state (prior value kept, no diff) while the post-import
plan compares the raw imported read against the config's DEFAULTS. Two
measured shapes (live 2026-08-28, `cloudflare_load_balancer` at v5.23.0/24.0):
(1) the provider's schema `Default` differs from the API's CANONICAL stored
value -- `steering_policy` defaults to `""` while the API stores `"off"` (or
`"geo"` with geo-pool maps), so an omitted policy re-plans `"off" -> null`
only after import; contrast `session_affinity`, whose default `"none"` equals
the canonical echo and never diffs. (2) the API AUTO-MARKS a member inside a
list attribute -- a `fixed_response` rule is stored with `terminates: true`,
so a module that omits `terminates` re-plans the whole `rules` list only
after import. Both are MODULE-FIXABLE by sending the canonical value
explicitly (mirror the API's documented mapping; send `terminates: true`
exactly when the rule carries a `fixed_response`) -- prefer that over a
catalog tolerance, because these are real steering semantics a tolerance
would blind the oracle to. Diagnosis note: ONE real diff makes the provider's
plan flip every other Optional+Computed attribute to "(known after apply)",
so the round-trip oracle's changed-list looks enormous -- find the entries
whose before/after are concrete values (not unknown-flips), fix those, and
the rest of the list collapses to a no-op. Related teardown hazard: a failed
import round-trip aborts the lane BEFORE its DESTROY phase, so the deployed
object outlives the lane and can block fixture teardown (a live load
balancer holds its pool -- the pool's delete 400s until the zone cascade
removes the LB); sweep the account after any import-RT failure instead of
trusting retry exhaustion.

A settings-singleton trap for capture-and-restore lanes. Auto-generated
schemas may attach a static default (`stringdefault.StaticString("")`) to an
Optional field, so ANY apply that omits the field actively writes the empty
value -- resetting live account state the scenario never mentioned. Measured
live 2026-08-27: a default-WARP-profile apply that omitted `tunnel_protocol`
blanked the account's `masque` setting to `""`. Two duties follow: the
VERIFY-CLN restore diff must compare EVERY field of the captured body against
the live read (a restore that only re-asserts the fields the scenarios set
silently ships the reset), and the spec field that carries such a default
must teach that unset means reset-to-default, never leave-untouched.

### Computed-optional attributes with RAW model types: the unknown-crash class (module-fixable)

A sibling of the perpetual re-plan class, but FIXABLE module-side. Some
auto-generated resources declare an attribute `Optional+Computed` with a
customfield type in the SCHEMA while the Go MODEL types it as a raw pointer
or raw slice that cannot hold "unknown". A config that leaves the attribute
null plans it as unknown (computed-null promotion), and the apply CRASHES
decoding the plan into the model: `Value Conversion Error ... Received
unknown value, however the target type cannot handle unknown values`. The
offline bar never sees it -- plan alone doesn't run the conversion. The
remedy is a module-side coalesce to the attribute's DOCUMENTED server
default so the planned value stays known (an explicit `{mode = "inherit"}`
where omission means inherit; an empty list where absence means
no-restriction) -- semantics unchanged, crash unreachable. Diagnose by
reading the resource's model.go: any `computed_optional` field typed
`*Model` / `*[]*Model` instead of `customfield.NestedObject[...]` is a
carrier. First measured user (live 2026-08-26, unfixed through v5.24.0 and
provider main): `cloudflare_zero_trust_dns_location` (`max_ttl`, top-level
`networks`, and every endpoint `networks`).

### Empty lists the API drops on read: [] beats null, real rows beat both

The companion trap to the unknown-crash class: after coalescing a null list
to `[]` to keep the plan known, the refresh may STILL drift when the API
omits empty lists from its read answer -- state refreshes the list to null,
config re-asserts `[]`, and the re-plan proposes a cosmetic `+ networks =
[]` forever. No module change can fix a refresh decode. The hierarchy: a
scenario (or customer config) that declares REAL rows is drift-free and
proves more; `[]` is the correct module behavior anyway (a cosmetic no-op
diff beats an apply crash); document the permanent-diff wall on the spec
field and GUIDE so nobody reads the diff as their own bug. First measured
user (live 2026-08-26): the DNS location's endpoint `networks` lists.

### Singletons by ACCRETION: the first object becomes an undeletable account default

Some Cloudflare families auto-promote the first object ever created on an
account to a mandatory account default that the API then refuses to delete
(error 1217) or demote in place (error 1216) -- the default can only be
MOVED by promoting another object, so the account can never return to zero
objects. A lane running on a previously-empty account trips this on
whichever scenario runs first: its destroy fails, and the "orphan" cannot
be swept by any API call. The honest pattern: park the default on ONE
permanent, clearly-named placeholder object (created once, named for what
it is, recorded), after which every run-scoped object creates as
non-default and lifecycles cleanly. Never point the placeholder dance at a
customer account without teaching it in the kind's GUIDE -- customers hit
the same wall on their first object. First measured user (live 2026-08-26):
Gateway DNS locations (`gateway/locations`). The DELETABLE mirror of this
class (measured 2026-08-27): an AUTO-PROVISIONED default container occupying
a hard singleton slot -- the Secrets Store's `default_secrets_store` fills
the account's only slot (a second create answers 1003
maximum_stores_exceeded) even on accounts that never used the product. When
the auto-provisioned object is verifiably EMPTY, the honest lane pattern is
delete-to-free-the-slot under owner approval, run the run-scoped lifecycles,
and recreate the same-named container at session end (the recreated id
differs -- record it); when it is not empty, it is production state and the
kinds defer.

### Terraform outputs: never null-guard a partially-sensitive object

An output expression like `x.scim_config != null ? x.scim_config.base_url :
null` fails at APPLY time with "Output refers to sensitive values" whenever
ANY member of the object is schema-sensitive: comparing the whole object
yields a sensitive boolean, and a sensitive condition taints the entire
conditional -- even though the selected leaf is not sensitive. Plan does not
evaluate output sensitivity, so the offline bar cannot catch it; it fires on
the first live apply. Write `try(x.scim_config.base_url, null)` instead --
direct leaf access carries only the leaf's own sensitivity and degrades to
null when the object is absent. First measured user (live 2026-08-26): the
Cloudflare Access identity provider's `scim_base_url` output (`scim_config`
carries the sensitive `secret` member).

### VERIFY-CLN is per-id; only a NAME-based census catches duplicate-create leaks

The verify-destroyed phase GETs the stack's recorded object id and can pass
honestly while a LEAKED DUPLICATE of the same object survives under a
different id (measured 2026-08-28: an account-token Pulumi lane passed
every phase including VERIFY-CLN, yet the end-of-session census found a
second ACTIVE token carrying the same run-scoped name and an id the stack
never knew -- most plausibly a create retry that succeeded twice). The
end-of-session sweep must therefore census by RUN-SCOPED NAME across every
object family the session touched, never only re-check the ids the lanes
verified; anything wearing a run id that the lanes did not destroy is an
orphan to delete by API.

### The round-trip's plan echo prints sensitive output VALUES to the local test log

The IMPORT-RT phase's oracle plan runs through terratest's default
logger, and `tofu show -json` exposes sensitive outputs in plaintext
(`prior_state`/`planned_values` carry the real values -- only the
`sensitive` flag marks them). Run-scoped throwaway credentials (tunnel
run tokens and the like) die with their objects at DESTROY, so the local
log exposure is inert for lanes built on run-scoped fixtures -- but
never point a round-trip-enabled lane at a long-lived credential
expecting log hygiene, and treat captured lane logs as
credential-bearing until the run's objects are destroyed.

### Revoke-is-not-delete surfaces, and the every-dispatch rule for new absence shapes

Origin CA certificates never 404: destroy is a REVOKE, and the revoked
certificate keeps answering GET 200 with its full body plus `revoked_at`
set, indefinitely (measured live 2026-08-28 -- revoked certificates from
hours earlier still answer). The verifier's `RevokedAt` envelope probe
reads a non-empty `result.revoked_at` as absence, the fourth absence
shape after `deleted_at` (tunnels), `is_deleted` (Workflows), and the
status enums (certificate packs / custom hostnames).

The lesson that cost an hour of misdiagnosis when this shape landed: **a
new `EnvelopePresence` field must join EVERY dispatch site, including the
client's fast-path guard** -- the short-circuit that returns "present" on
any 2xx when no absence shape is requested. A shape missing from that
guard is silently bypassed: the probe never parses the body, every
destroy reports a false "still exists", and the failure masquerades as
server-side propagation lag (this shipped once and was chased through
fresh-connection and cache-busting theories before the two-line direct
client probe against a known-revoked id exposed it). When a new absence
shape misbehaves, FIRST prove the client parses it -- one `go run` with
the real client against a known-absent object -- before theorizing about
the cloud.


### Echo maps built from resource state are PARTIAL mid-import -- eager indexing kills the import

Terraform modules that export import-derivation echo maps (for_each keys
-> resource ids) typically build them FROM the resource instances
(`{ for p, r in aws_x.this : p => r.id }`). At plan/apply the map is
total -- every instance is in the graph -- but during a blind round-trip
`tofu import` adds instances ONE AT A TIME, and evaluating a local that
eagerly indexes the partial map for every config key hard-errors the
import with "Invalid index" (live-caught on the REST gateway's path
tree: importing `/health` evaluated the echo map's `/orders` entry
before `/orders` was imported). The remedy is `try(map[key], null)` at
the echo-map CONSUMPTION sites with a comment teaching why the try() is
load-bearing -- the null entries heal as the remaining imports land, and
the key can never be genuinely missing at plan time because map and
consumer derive from the same spec. Resource-config references to the
same maps are safe without try() (imports evaluate the target resource's
config against the planned graph, not state); only locals-fed OUTPUTS
evaluate against partial state.

### Engine-side trigger arguments make a resource honestly not-importable even when an importer ships

A resource whose behavior-bearing argument is ENGINE-side metadata the
cloud never stores (the API Gateway deployment's `triggers` redeploy
hash is the live-caught case; upstream's own docs say "the `triggers`
argument cannot be imported") can never survive a blind round-trip: the
import holds null, the config supplies the hash, and `triggers` forces
replacement -- a guaranteed replace no tolerance may cover. The honest
declaration is `not_importable_upstream_reason` (skip-and-recreate) even
though an importer EXISTS upstream: the adopter's contract is that the
first reconcile-apply mints a fresh instance from the adopted definition
(for deployments, a behavioral no-op that repoints the stage). State the
importer-exists-but nuance in the reason text -- the field name says
"upstream" but the class is "cannot round-trip by construction", and the
next reader deserves the distinction.

### "no stack named ..." for a fixture that just deployed: backend state loss, not a module defect

When a scenario fails at DEPENDENCIES-UP with `failed to read outputs for
dependency ...: no stack named '<stack>' found` -- for a fixture whose
`pulumi up` just returned success (or one that "deployed and verified"
moments earlier, then fails teardown the same way) -- the suite's LOCAL
PULUMI FILE BACKEND has lost its stack state mid-run. Nothing is wrong
with the module, the manifest, or the cloud: the resources were created,
but the state tracking them vanished. The backend lives in a per-run temp
directory (`TestMain` creates it with `os.MkdirTemp`), so it is exposed to
anything that disturbs temp storage on the host. Diagnose by the
signature: SEVERAL stacks of the same scenario reporting "no stack named"
at once -- including ones that already deployed and verified cleanly (a
real per-stack failure never spreads to unrelated stacks) -- and an
identical re-run passing end to end. On a SINGLE-fixture chain the
"several stacks" half of the signature collapses to one: the fixture's
`pulumi up` succeeds and the output read seconds later reports "no stack
named" for that same stack (seen live on the runner appliance's RG-only
chain; the identical re-run passed end to end). The exposure is worst on
a shared workstation -- another program's suite churning host temp
storage is exactly the disturbance this class feeds on.

Recovery: the stackless fixtures' destroys were skipped, so sweep the
cloud for the failed run's fixtures before re-running. A same-named
fixture RESOURCE GROUP in a later scenario can mask the orphans -- ARM's
resource-group PUT is an upsert, so the later run's fixture "creates" the
existing group and its teardown then deletes it, orphans included -- but
never rely on that; sweep explicitly (`az group list`, plus the service's
own list for account-level orphans).

### A second "no stack named" cause: uniquifying suffixes truncated off stack names (fixed in the runner)

The same "no stack named" signature at DEPENDENCY destroy -- for stacks
whose deploys all "deployed and verified" -- once had a different cause
than backend state loss: stack names were blindly truncated to a length
cap AFTER their uniquifying suffixes (an install profile's per-document
index, the run id) were appended, so every document of a long-named
multi-document profile collapsed onto ONE shared stack name. Each
document's `pulumi up` then silently REPLACED the previous document's
resources (each "deployed and verified" against a sibling's grave --
the gateway subnet was gone by the time the gateway deployed), the
first destroy removed the shared stack, and every later destroy failed
"no stack named". `GenerateStackName` now enforces the cap by replacing
the tail with a short hash of the full composed name (deterministic,
collision-free -- see `stackname_test.go`); never reintroduce a blind
`name[:N]` truncation on stack names, and treat "several same-kind
dependencies destroy-failing on ONE shared name" as this class, not
state loss.

### How the Terraform path works

The Terraform runner uses [Terratest](https://github.com/gruntwork-io/terratest)
as its execution layer. For each test scenario:

1. The TF module (`iac/tf/`) is copied to a temp directory
2. `terraform.tfvars` is generated from the manifest proto via `ProtoToTFVars()`
3. `backend.tf` is written with a local backend
4. Provider env vars are extracted from the iac-input YAML by the same loader the CLI and the platform runner use. For Kubernetes lanes there is no provider config, so the loader's local-workflow branch hands the Terraform providers the harness's own `KUBECONFIG` under the names they read (`KUBE_CONFIG_PATH`, `KUBE_CTX`); the harness adds nothing of its own, so a green lane proves what a laptop gets
5. Terratest runs `tofu init` + `tofu apply` with built-in transient error retry
6. The same kubectl verifiers validate the deployed infrastructure
7. Terratest runs `tofu destroy`
8. The same kubectl verifiers confirm cleanup
9. The temp directory is removed

## CI Workflow

The `e2e-kubernetes.yaml` GitHub Actions workflow runs the E2E pipeline. **Paused (2026-09-17, GitHub Actions budget):** every `e2e-*.yaml` workflow in this repository is manual-dispatch only; the weekly schedule and the pull-request build-check are retired verbatim in each file's header so they can be restored when the budget allows. The pipeline, when dispatched:

1. **build-check** -- compiles E2E code + go vet
2. **discover** -- reads the committed `.github/e2e-matrix-kubernetes.json`
   (regenerated from the `green` profiles by `make e2e-matrix`, which runs
   `planton e2e discover --status green --output github-matrix`) and applies
   the dispatch's tier and provisioner filters, so a profile moved to `green`
   reaches CI only with a regenerated matrix
3. **e2e** -- dynamic matrix of (tier x provisioner) cells, each with its own
   kind cluster, using `gotestsum` for JUnit output
4. **summary** -- aggregates JUnit XML into GitHub Step Summary

To trigger manually: Actions > e2e-kubernetes > Run workflow > select branch.

## AWS E2E

AWS tests live under `e2e/aws/` and verify through the AWS SDK against a real
test account. Credentials are keyless: the harness probes the AMBIENT
credential chain (`sts:GetCallerIdentity`) — locally an AWS SSO session, in
CI the OIDC role.

```bash
AWS_PROFILE=planton-aws-e2e go test -tags=e2e -timeout=45m -v -count=1 \
  -run '^TestAwsIamRole_(Pulumi|Terraform)$' ./e2e/aws/...
```

**Preflight the chain the harness actually reads.** `aws sts
get-caller-identity --profile <name>` proving a NAMED profile valid says
nothing about the ambient chain the SDK resolves — a stale default profile
fails the harness with `InvalidClientTokenId` minutes after the named-profile
preflight passed. Export `AWS_PROFILE` for the test process (as above) so the
CLI preflight, the harness, and both engines' providers all resolve the same
identity, and preflight with that same environment.

**A passing CLI preflight can still hide an expired SSO REFRESH token.** The
CLI serves `get-caller-identity` from its cached SSO access token, but the Go
SDK inside the harness refreshes the token itself — and when the sso-session's
refresh token has expired, the harness fails its very first call with
`InvalidGrantException` ("refresh cached SSO token failed") seconds after the
CLI preflight passed on the same profile. The signature is exactly that pair:
CLI preflight green, harness Setup red with InvalidGrantException. The fix is
a fresh `aws sso login --sso-session <name>` (a browser approval); re-run the
preflight afterward and start the lanes while the session is young rather
than letting a stale login sit ahead of a multi-hour suite.

**A mid-run token death is rescuable IN PLACE — do not kill a retrying
lane.** When the refresh token dies while a lane is running (live hit
2026-08-12: the fixture chain's Pulumi provider looped on "Failed to refresh
cached SSO credentials" between dependency deploys), a fresh `aws sso login`
writes a new token into the shared SSO cache and the running process's SDK
picks it up on its next refresh — the lane recovers and proceeds without a
restart. Trigger the login immediately and let the lane's own retries absorb
the gap; kill and re-run only if the retries exhaust first, and expect the
failed run's teardown to ALSO have failed on credentials — sweep its fixture
chain before relaunching (deployed dependencies stay cloud-side when
DEPENDENCIES-DOWN never got usable credentials).

The rescue's granularity is PER PROCESS, not per lane (live hit
2026-08-13): a `pulumi destroy` SPAWNED while the token was dead can wedge
inside its provider-configure refresh loop and never consult the fresh
cache — observed hung 40+ minutes after the login landed, while sibling
CLI calls succeeded. When a dependency-teardown retry ladder is cycling
and one attempt's child process outlives its plausible runtime, kill THAT
process (SIGKILL if needed — destroys are state-safe to interrupt) and
let the ladder's next attempt relaunch with a fresh process that reads
the new token. Killing the hung child is the in-place rescue; killing the
lane is still the last resort.

Timing observed live (us-west-2): IAM/EIP/Cognito lanes run 30-90s per
engine; a zonal NAT gateway scenario ~7 min per engine end-to-end (create
~2 min, delete ~1 min, fixture chain ~1.5 min up + ~2 min down); a regional
NAT gateway is the same order; an NLB scenario ~6 min per engine (create
2-3 min, delete similar). Budget `-timeout` for scenarios × engines plus the
import round-trip when `PLANTON_E2E_IMPORT_ROUNDTRIP=1` is set (it re-imports
and re-plans every resource, roughly doubling a kind's Terraform lane).

**Probe Service Quotas BEFORE any instance-backed SageMaker lane — most
endpoint instance quotas default to ZERO on every account.** The per-type
`... for endpoint usage` quota is 0 by AWS DEFAULT for nearly every
instance family (ml.m5.large and ml.c6i.large included — verified against
`get-aws-default-service-quota`, 2026-08-25): CreateEndpoint fails with
ResourceLimitExceeded and no module or fixture change can fix it. The
entry-level exceptions whose default is 2 are ml.t2.\* (x86) and
ml.m6g.large (Graviton — only for arm64 images); serverless needs no
per-type quota (defaults: 5 endpoints / 10 concurrency per region), and
notebook `ml.t3.medium` defaults healthy. A scenario that is supposed to
run on any fresh account must therefore ride a default-quota type — a
quota-blocked type in a canonical scenario is an authoring defect, not an
environment deferral (the endpoint full-surface scenario was re-pointed
ml.m5.large → ml.t2.medium on exactly this). Probe with
`aws service-quotas list-service-quotas --service-code sagemaker` and
check the DEFAULT (not just the applied value) before concluding a type
is portable: an applied nonzero value can be an account-specific grant.

**When a ValidationException NAMES a regex, the spec's pattern must MIRROR
it exactly — never re-derive the character class from convention.** AWS's
maintenance-window day tokens looked like the uppercase `DDD:HH:MM`
convention siblings use (EKS, ElastiCache accept `sun:23:00`/`mon:...`
lowercase), but SageMaker's MLflow APIs reject `TUE:03:30` with a 400
naming their exact contract: `(Mon|Tue|Wed|Thu|Fri|Sat|Sun):([01]\d|2[0-3]):([0-5]\d)`
— MIXED-case days (live hit 2026-08-25; the kind's own CEL had taught the
uppercase form, so every manifest obeying the spec failed at create). When
a create error quotes the service regex, copy it into the spec pattern
verbatim and add the rejected casing as an explicit invalid-case spec
test; casing conventions do not transfer across AWS service families.

**A CreateModel 400 naming the sagemaker.amazonaws.com service-principal
grant means WRONG REGISTRY ACCOUNT, not a fixable policy.** AWS's prebuilt
framework images live in per-region registry ACCOUNTS (scikit-learn/
XGBoost library: us-west-2 = 246618743249, us-west-1 = 746614075791), and
a cross-region transposition fails CreateModel with "The repository of
your image ... does not grant ecr:GetDownloadUrlForLayer, ecr:BatchGetImage,
ecr:BatchCheckLayerAvailability permission to sagemaker.amazonaws.com
service principal" — which reads like a repo-policy problem on a repo you
could never edit anyway (live hit 2026-08-25, identical 400 both engines).
The fix is the scenario/manifest literal; derive accounts from the pinned
provider's `prebuilt_ecr_image_data_source.go` region maps or the
sagemaker-python-sdk image_uri_config files, never from another region's
example.

**Server-side-only AWS contracts: budget one live probe before a module
debugging spiral.** Some AWS create/update contracts appear in no provider
schema, validator, or CustomizeDiff — they live only in the service (the
Azure section's "ARM contracts exist ONLY server-side" class, AWS edition).
First hits: on ECS Managed Instances, CreateCapacityProvider requires
security groups in the network configuration (the provider schema marks
them optional), and PutClusterCapacityProviders neither attaches nor
detaches MI providers (AWS binds them to their cluster at create) yet
rejects a PUT that merely NAMES one still in its seconds-long PROVISIONING
window; on API Gateway custom domains, CreateApiMapping rejects HTTP-API
mappings on rule-mode domains, and CreateRoutingRule rejects everything
but REST-protocol targets ("Only the REST protocol type is supported" —
that one IS in the provider's website doc, three times, while the schema
types api_id as a plain string: read the resource's DOC page during
design, not only its schema); on SageMaker endpoints, CreateEndpoint
rejects a RollingUpdatePolicy DeploymentConfig when the fleet is a single
instance ("Cannot update endpoint with single instance using
RollingUpdatePolicy ... use BlueGreenUpdatePolicy or removing
DeploymentConfig" — 2026-08-25; the kind's CEL now front-loads the
single-variant case), and an endpoint whose model has NO artifacts parks
at Failed after ~20 minutes ("Unable to successfully stand up your model
within the allotted 180 second timeout" — an artifact-less framework
container passes CreateModel but can never answer ping health checks, so
an ENDPOINT fixture model must be SERVABLE: the harness stages a
~650-byte XGBoost booster via the endpoint's consumer-scoped object-set
override), and note the failed-create endpoint STRANDS cloud-side outside
the engine's state (Pulumi never registered it, the stack destroy missed
it, and the sibling engine's same-name create then 409s "Cannot create
already existing endpoint" — delete the Failed endpoint explicitly before
any relaunch); on RDS, AddRoleToDBCluster/AddRoleToDBInstance
validate that the associated role's trust policy allows rds.amazonaws.com
to assume it and 400 InvalidParameterValue otherwise ("IAM role ARN value
is invalid or does not include the required permissions") — a composed
role fixture therefore needs the RDS-trusting shape (consumer-scoped
override), and note the error names the generic AWS_ROLE_INTEGRATION
class even when a feature_name WAS sent: the trust check runs first, so
the message is not evidence the feature name was dropped; on Route 53,
CreateHealthCheck rejects reserved/documentation IP addresses
("InvalidInput: IPv4 address 192.0.2.1 is forbidden" — the RFC 5737
TEST-NET ranges included, and DISABLED does not exempt the check), so an
endpoint-check fixture must place its placeholder in `fqdn`, never in
`ip_address` (AWS resolves domains at probe time and a disabled check
never probes — the domain placeholder deploys cleanly); on SageMaker,
CreateSpace rejects a space idle timeout wherever idle shutdown resolves
DISABLED for the space through the domain/owner-profile inheritance chain
("Idle Shutdown is disabled for this space, SpaceIdleSettings cannot be set
for this space" — identical 400 on both engines, 2026-08-13: a scenario that
proves the defined-but-disabled profile plane must NOT also set an idle
timeout on a space that profile owns; cross-RESOURCE contracts like this
live in no provider schema, so scenario design must resolve the inheritance
chain by hand — the kind's spec now CEL-rejects the in-manifest
contradiction); on Bedrock guardrails, CreateGuardrail rejects a
STANDARD policy tier without cross-region inference ("Can't configure
guardrail policy tier. Enable cross-Region inference..." — 2026-08-13;
the pairing probe also settled that the API accepts the
geography-qualified profile id "us.guardrail.v1:0" directly while the
PROVIDER's schema demands an ARN — provider-stricter-than-API, the
inverse of the usual gap — so the modules compose the account-scoped
ARN from a caller-identity lookup and committed manifests never embed
an account id); on
Bedrock inference profiles, CreateInferenceProfile rejects a
foundation-model source whose model supports only INFERENCE_PROFILE
invocation ("The provided foundation model does not support On Demand
inference" — the Nova family and most 2025+ models; probe a model's arms
with `list-foundation-models --by-inference-type ON_DEMAND` before
fixing a scenario source); on CloudWatch Logs account policies,
PutAccountPolicy accepts `selectionCriteria` ONLY for
SUBSCRIPTION_FILTER_POLICY in the one grammar `LogGroupName NOT IN
["..."]` — every criteria string on the other four types fails
"Invalid selection criteria provided" (2026-08-25; a five-variant $0
probe settled it — the prefix form some AWS material shows is
rejected too, so the other types are account-wide, period); on
CloudWatch Logs cross-account destinations, PutDestinationPolicy
requires AWS principals as BARE ACCOUNT IDs — the usual
`arn:aws:iam::<id>:root` spelling fails "Principal section of policy
contains ARN instead of account ID" (2026-08-25, identical both
engines; upstream's own test spells `"000000000000"`) — and the bare
id must stay a STRING: an unquoted YAML id parses as a number and the
service then fails "Error occurred while parsing accessPolicy ...
using IAM grammar" (quote it, the sibling of the y-key class); on
Managed Prometheus scrapers, CreateScraper requires at least TWO
subnets ("Number of subnets must be at least 2" — 2026-08-25; the
spec's min_items now mirrors it); and on Managed Prometheus resource
policies, PutResourcePolicy requires every statement's Resource to be
exactly the workspace's own ARN ("Resource in policy does not match
workspace resource ARN" — 2026-08-25; the AgentCore-runtime fix shape
applies: both modules compose the ARN after create and manifests
never carry Resource). When a lane fails with a 4xx the offline
gates never produced, probe the contract directly with the AWS CLI on
throwaway resources (the default VPC makes MI-class probes fixture-free)
before touching the module — ten minutes of probing settled both the
defect and the correct design.

**Parent-serializing control planes: conflict-sensitivity is
PER-OPERATION — probe it, and treat a single probe success as
non-immunity.** Redshift Serverless holds a per-workgroup operation
lock, and the visible failure is 400 `ConflictException` ("An operation
is running on the serverless workgroup") on a satellite operation
seconds after the workgroup went available. Three traps inside the
class, all live-caught in one session: (1) ordering satellite groups
serially is NOT enough, because an operation holds the lock
ASYNCHRONOUSLY after its call returns — a usage-limit create/delete
returns in <1s but flips the workgroup to MODIFYING for ~15-30s
afterward, so the "serialized" next call still conflicts; (2) the
sensitivity is per-operation — CLI probes on throwaway resources
(default-VPC subnets, ~$0, ten minutes) showed usage-limit create/delete
are conflict-immune while endpoint-access create AND delete are
conflict-sensitive; (3) a probe that PASSES once does not prove
immunity — the endpoint DELETE passed a 2-second-gap probe and then
failed the identical crossing in the real lane (the async window's
onset varies); only a conflict OBSERVED proves sensitivity, and repeated
lane greens are what prove a crossing safe. The fix shape that survived:
conflict-sensitive creates first (on the provider-waiter-fresh idle
parent), immune calls last, and the destroy crossing protected
per-engine — Pulumi rides the parent's cascading, conflict-retried
delete via `DeletedWith` (AWS cascades live endpoint accesses;
live-probed), Terraform crosses behind a `time_sleep` destroy settle.
The provider (v6.58.0) retries the conflict only on the workgroup's own
delete/update — never on satellites (upstream gap, recorded). A
provisioned Redshift cluster does NOT serialize this way (its
satellites apply concurrently, live-proven) — never generalize the
class across a service family without evidence.

**Values that advance monotonically across same-name recreates cannot be
pinned literally in scenarios.** Lambda never reuses version numbers for a
function NAME — a recreated function's first publish CONTINUES the deleted
predecessor's numbering. The dual-engine runner recreates every fixed-name
scenario back-to-back, so an alias pinned to version "1" passes on the
first engine (publishes 1) and 404s at CreateAlias on the second (publishes
2): "Function not found ...:function:<name>:1". Point scenario aliases at
"$LATEST" (deterministic regardless of history) and prove the publish arm
through the version OUTPUT, which carries whatever number AWS actually
assigned. The class is any property whose value depends on a name's
history rather than the current resource.

**A sibling of the same class: some services RETAIN per-resource settings
across delete/recreate of the same name — never read a fixed-name
scenario's echo as the service's default.** SES retains an email
identity's feedback-forwarding value keyed by the identity NAME, surviving
DeleteEmailIdentity and re-creation (live-verified 2026-08-12: a fresh
name echoes FeedbackForwardingStatus=true — AWS's default — while the
fixed e2e domain echoes false, inherited from earlier lanes whose feedback
satellite's DESTROY reset it; the provider's satellite delete writes the
API's unset/zero value). Two consequences: (1) an evidence claim about a
service DEFAULT must be probed on a FRESH name (a three-call CLI probe —
create, get, delete — settles it), because a fixed-name scenario's echo is
history-dependent; (2) a provider whose attribute-satellite delete writes
a zero value plants that value permanently on the name — expect
"unmanaged" reads on long-lived fixed-name fixtures to reflect the LAST
manager, not the service default.

**Settings whose revert path validates the PREVIOUS state need that old
dependency ALIVE at revert time — a per-lane fixture cannot carry them.**
The AgentCore token vault is the canonical case (live-caught 2026-08-24):
SetTokenVaultCMK validates the OLD key's state on EVERY write, so
reverting a CustomerManagedKey vault to ServiceManagedKey fails with "Old
KMS Key validation failed ... expected KeyState:ENABLED" once the old key
is disabled or in its deletion window. A chain-deployed KMS fixture dies
into exactly that window at the CMK lane's DEPENDENCIES-DOWN, wedging the
shared account's vault before the revert lane runs. The lane shape for
this class is a STANDING fixture (the S3 Vectors seam):
`aa_e2e.EnsureTokenVaultKMSKeyFixture` keeps one alias-addressed key
(`alias/planton-e2e-acetv`, ~USD 1/month) ENABLED across lanes and runs,
self-healing a key found mid-deletion (cancel + re-enable — the same
recipe that un-wedges a stranded vault: cancel-key-deletion, enable-key,
apply ServiceManagedKey, re-schedule).

**Services WRITE zero-byte permission-check canaries into policy-granted
buckets at CONFIGURE time — and the canaries outlive the configuration.**
Bedrock invocation logging is the canonical case (live-caught
2026-08-24): PutModelInvocationLoggingConfiguration validates the bucket
policy by writing `amazon-bedrock-logs-permission-check` objects under
EVERY configured S3 prefix (archive AND CloudWatch large-data spillover)
with zero model invocations ever made, and deleting the configuration
does not remove them. Second instance (2026-08-25): CreateTrail writes
zero-byte `AWSLogs/` prefix markers into the trail's delivery bucket
before any event is ever delivered, and they survive the trail's
delete. Any bucket fixture a service configuration ever
points at must ship `forceDestroy: true` or its DEPENDENCIES-DOWN fails
BucketNotEmpty — that failure is this class, not a leaked lane resource.

**Services ASSUME the manifest's execution role at CREATE time and
probe bucket ACL verbs — role fixtures need the service's own
managed-policy verb set, not just object read/write.** SageMaker
Feature Store is the canonical case (live-caught 2026-08-25, Q36):
CreateFeatureGroup assumes the spec's role_arn and calls
s3:GetBucketAcl on the offline-store bucket before creating anything
(writes also carry s3:PutObjectAcl — the exact pair AWS's
AmazonSageMakerFeatureStoreAccess managed policy grants). A role
fixture granting only object verbs plus GetBucketLocation fails the
create on BOTH engines with ValidationException "Invalid S3Uri"
wrapping the S3 AccessDenied — the bucket exists and the URI is fine;
the words are misdirection. When a lane's create names a role AND a
bucket, read the service's own managed policy for that feature and
grant the fixture role that verb set verbatim.

**Some AWS APIs MASK not-found as AccessDeniedException — a verifier's
absent-check must learn the service's real gone-signal.** AWS Backup's
DescribeBackupVault is the canonical case (live-probed 2026-08-25): a
deleted (or never-existing) vault name answers 403 "Insufficient
privileges to perform this action", never ResourceNotFoundException —
under credentials that describe an EXISTING vault fine. A verify-absent
that only accepts ResourceNotFound fails every clean teardown of such a
kind. Accepting the masked signal is safe when VerifyExists uses the
SAME call earlier in the lane: real permission loss fails loudly there.
Probe the pair (describe an existing resource, then a nonexistent name)
before writing the verifier's absent arm for a new AWS service.

**Cloud Map-linked Route 53 health checks are undeletable drain, not
orphans.** Health checks Cloud Map creates for health-checked
instances carry `LinkedService: servicediscovery.amazonaws.com`, and
DeleteHealthCheck refuses them with AccessDenied naming the owning
service — even after that service is deleted (live-probed
2026-08-26). AWS's own cleanup sweeps them minutes after the parents
die. A zero-orphan sweep treats lingering linked checks like the FSR
"disabling" reads and KMS scheduled deletions: verify every check is
LinkedService-owned and its parent is gone, then move on.

**S3 Express wraps a deleted directory bucket's not-found inside a
CREDENTIAL error — `errors.As` never reaches it.** Every S3 Express
(directory bucket) operation acquires session credentials via
CreateSession first, so HeadBucket on a deleted bucket fails as
"get identity: get credentials: operation error S3: CreateSession,
... 404 ... NoSuchBucket" (live-caught 2026-08-26, identical both
engines — the destroy had fully succeeded). The credential-acquisition
wrapper chain does not unwrap to a `smithy.APIError`, so the typed
match that works for a standard bucket's 404 silently misses; the
verifier must ALSO match the gone-code textually (`strings.Contains`
on "NoSuchBucket" — the same fallback the bedrock and backup verifiers
use). This is the unmodeled-not-found class's third face: typed
exception missing (Synthetics GetCanary), masked as AccessDenied
(Backup), and wrapped in a credential path (S3 Express).

**The `${E2E_ENV:...}` token expander scans the WHOLE manifest —
comments included.** A fixture comment that quotes the token syntax
with an empty variable name (writing the literal token shape as prose)
fails the manifest at deploy with "invalid environment token"
(live-caught 2026-08-25 on the GuardDuty KMS fixture's own
documentation comment). Name the token in prose; never write the
`${...}` shape in a comment unless it is a complete, valid token.

**Manifests parse under YAML 1.2 rules — only `true`/`false` are
booleans, and duplicate mapping keys are load errors.** The manifest
loader's YAML-to-JSON step (`pkg/protobufyaml`) keeps `y`, `n`, `yes`,
`no`, `on`, and `off` as ordinary strings in both key and value
position, so a CloudWatch dashboard widget authored `y: 2` reaches AWS
exactly as written and `country: NO` stays the string `NO`. History
worth knowing when diagnosing old records: the loader spoke YAML 1.1
until 2026-08-29, which silently rewrote a bare `y` key to `"true"`
(live-caught 2026-08-25 — PutDashboard 400'd with the misdirecting
"Should have property y when property x is present" while the engine's
plan showed `+ true = 2`). Quoting those tokens remains legal and
harmless; it is no longer required. Pasted JSON is always safe (JSON
keys are quoted by definition). One behavior the 1.2 loader ADDS: a
manifest that repeats a mapping key now fails loudly at load instead
of silently keeping the last value.

**A kind whose manifests can deploy OFF the ambient region must export
`region` in its outputs — the harness verifies where the outputs
say, not where the scenario deployed.** The harness's VerifyDeployed
resolves the verifier's region from `outputs["region"]`; when the
output is absent the SDK falls back to the ambient region, and a
fixture or scenario deployed elsewhere fails verification with
misleading errors (NoSuchConfigurationRecorder for a healthy us-east-2
recorder; NoSuchConformancePack for a healthy us-east-2 pack —
live-caught 2026-08-25, twice in one session). Any regional
settings-singleton or fixture-serving kind that region-isolated lanes
compose off-ambient needs the output; the kind's own same-region lane
passing proves nothing about this gap.

**AWS can PRE-OCCUPY an account singleton — census the occupant before
designing a create lane, because the collision is unavoidable, not
schedulable.** The known account-singleton classes (one
FIELD_INDEX_POLICY per region, one Config recorder, one default DLM
policy per type) are collision risks BETWEEN lanes — serialization
fixes them. A distinct sub-class exists where AWS ITSELF creates the
singleton occupant: every account that enabled Cost Explorer on or
after 2023-03-27 carries an auto-created DIMENSIONAL/SERVICE anomaly
monitor ("Default-Services-Monitor"), so CreateAnomalyMonitor for that
shape fails with "ValidationException: Limit exceeded on dimensional
spend monitor creation" on effectively EVERY modern account, ours
included (live-caught 2026-08-25, identical on both engines). No
serialization or re-run helps; a canonical scenario riding such a
shape is an authoring defect (the zero-default-quota class, cost
edition). The fix is scenario-level: ride a non-singleton arm (the
CUSTOM monitor), record the pre-occupied arm as deliberately
unexercised with its unblock in the profile, and teach adopters to
IMPORT the auto-created occupant (the kinds' import maps already
derive it). Census probe: `aws ce get-anomaly-monitors` — an occupant
created near the account's Cost Explorer enablement date is AWS's,
not an orphan; never sweep it.

**Raw-JSON Expression documents must be authored in the provider's
CANONICAL STORED form — copy the upstream test's document byte shape
verbatim, nulls and all.** Two normalizations compose on `ce:`
Expression strings (anomaly monitors' monitor_specification; expect
the same on sibling ce: surfaces), each alone enough to fail the
idempotency gate with a proposed replacement (both live-caught
2026-08-25 in one lane): (1) the provider re-marshals the SDK's
Expression struct on read, emitting EVERY member with `null` for
unused ones — and null-vs-absent is not JSON-equivalent to
`SuppressEquivalentJSONDiffs`, so a sparse document (only the members
you use) never matches state; (2) CE echoes user cost-allocation tag
keys back `user:`-prefixed (`aws:` for AWS-generated), so an
unprefixed key never matches either. The upstream acceptance test
spells the fully-populated document with `user:CostCenter` for exactly
these reasons — deviating from the tested form to "clean it up" is how
this class ships. Second family (2026-08-25): AMP's resource-policy
stored form collapses a single-element `Action` array to the scalar
string — an IAM-shaped document authored `"Action": ["aps:RemoteWrite"]`
re-imports as `"Action": "aps:RemoteWrite"` and the round-trip plans an
update the semantic-equality type does not suppress; author the string
form. The general rule for any raw-JSON-string attribute:
the canonical form is whatever the provider's READ path re-marshals,
not the minimal document AWS accepts at create.

**Server-side MATERIALIZED FAMILIES break post-apply plan idempotency —
send what AWS materializes, or declare what it fills in.** Three shapes
of one class, all live-caught 2026-08-25 under the armed idempotency
gate: (1) GuardDuty materializes a detector feature's FULL sub-toggle
family (RUNTIME_MONITORING's trio) with undeclared members DISABLED —
the modules now always send the complete family, declared values over
explicit DISABLED (the fix lives in the module because the family is a
small pinned enum). (2) AWS Backup region settings echo the region's
FULL resource-type opt-in map — the provider owns the whole map, so the
only idempotent manifest declares every type (the fix lives in the
MANIFEST because the map is the spec surface; the spec comment teaches
it). (3) Backup Audit Manager materializes a scope-less resource
control's default all-supported-types scope, and the pinned provider
ships no diff suppression — scenarios declare the scope explicitly
(upstream's own acceptance tests only exercise the scoped form; the
default list grows with AWS, so hardcoding it in a module would freeze
semantics — upstream gap recorded). A fourth instance (2026-08-25,
Q43): Cost Explorer materializes a cost category rule's `type` as
`REGULAR` when omitted — both modules now always send it, declared
value over the REGULAR default (a single pinned enum value: the
module-always-send shape). Choose the fix shape by where the
truth lives: pinned enum → module always-send; spec-surface map →
manifest completeness; growing service default → explicit declaration
plus teaching.

**Cross-region satellites deleted ASYNCHRONOUSLY by the service are an
orphan class the primary-region check never sees.** Secrets Manager is the
canonical case (live-caught 2026-08-13): RemoveRegionsFromReplication only
REQUESTS replica deletion — AWS performs it asynchronously (~40-90s,
probed) — and the provider deletes the primary immediately after, without
waiting. Usually the deletion completes anyway, but a force-deleted
primary (recovery window 0) can outrun it and strand the replica as a
live standalone secret in ITS region. Three grains: (1) verify-absent for
such kinds must check the SATELLITE regions, recorded at exists-time (the
AWS secret verifier keeps an ARN→replica-regions map across the
lifecycle — the stateless per-region probe cannot know them after the
primary is gone); (2) the strand REJECTS a direct delete ("Operation not
permitted on a replica secret") even with its primary deleted — recover
with stop-replication-to-replica in the replica's region, then delete;
(3) a stranded ex-replica BLOCKS the same name's next replication with a
status-only failure ("currently replicated to <region> with a different
arn") that force_overwrite does not clear and NO engine surfaces at apply
(the provider has no replication waiter in either direction) — so
verify-exists must poll every declared replica to InSync, or a green
deploy carries a dead replica claim; (4) a SWEPT replica can be
RE-MATERIALIZED by the deleted primary's replication machinery tens of
minutes later (observed live: fresh CreatedDate 40+ min after the
promote-and-delete sweep, PrimaryRegion pointing at the long-deleted
primary) — the end-of-session sweep must RE-CHECK replica regions after
a settle, not just once. Scenario design: a replicated fixed-name
scenario sits in all these traps across the dual-engine recreate —
run-scope the name and destroy with a recovery window.

**A 4xx from a create call does not mean nothing was created — sweep before
re-running.** Some AWS creates are not atomic: the service materializes the
resource, then validates a later parameter and answers 4xx (first hit:
CreateFunction with `publish_to` in a region where `$LATEST.PUBLISHED` has
not rolled out — the 400 named the parameter, yet the function came up
Active). The engine treats the create as failed, so the resource exists
OUTSIDE engine state: the lane's own destroy cannot remove it, and the
dual-engine runner's second engine then fails its create with a 409
"already exist" on the fixed cloud-side name. The 400-then-409 pair across
engines IS the signature; the recovery is deleting the half-created
resource with the CLI before re-running — and the arm that triggered the
rejection gets trimmed with a recorded deferral, not retried against the
same endpoint.

**Mid-rollout parameters can be ACCEPTED-BUT-INERT — a create accepting a
new parameter is not proof the feature rolled out.** The same feature's
second live contact (Lambda `publish_to`, us-west-2, 2026-08-13, two days
after the rejection above): CreateFunction ACCEPTED
`PublishTo: LATEST_PUBLISHED` with a clean 201, yet the `$LATEST.PUBLISHED`
qualifier answered ResourceNotFoundException after publishing versions
through BOTH the explicit publish-version path and update-code
`--publish` — the head pointer never materialized — while UpdateFunctionCode
still rejected the identical value with the original
InvalidParameterValueException. Rollouts are per-OPERATION and acceptance
is not activation. Before re-arming a deferred arm whose unblock condition
is "the region accepts it": probe the feature's OBSERVABLE EFFECT (here,
the qualifier resolving after a publish on a fresh throwaway function),
never the create call's status code alone — and probe the sibling
operations too, because a divergent reject (update rejecting what create
accepts) is itself the mid-rollout signature.

**ECS Managed Instances provider deletion can FAIL SILENTLY, and the
cluster cannot delete until every MI provider is INACTIVE.**
`delete-capacity-provider` answers DEPROVISIONING even when the delete is
doomed: minutes later the provider bounces back to ACTIVE with
`updateStatus: DELETE_FAILED` ("Cannot remove capacity provider. It is
either part of the default strategy or has non stopped tasks") when the
cluster's default strategy still names it. Clear the strategy first
(`put-cluster-capacity-providers` with a strategy that does not name it),
then delete — an unreferenced provider deprovisions in about a minute —
and only then delete the cluster (`DeleteCluster` fails with "Cluster
cannot be deleted while Cluster Scoped Capacity Providers are attached"
until then). Module destroys are safe on both counts — the association
resource (which owns the strategy) destroys before the providers, and the
provider's delete path waits — but MANUAL sweeps (CLI probes, orphan
cleanup) must follow that order and check `updateStatus` for
DELETE_FAILED rather than trusting the delete call's answer. A zero-orphan
sweep that finds an ECS cluster lingering should check its capacity
providers' status before suspecting a failed teardown.

**A committed fixed S3 bucket name is a lane time bomb — the namespace is
global and this repo is public.** A scenario's fixed bucket name can be
claimed by ANY AWS account (the repo publishes it), and a recently-deleted
name can sit in a propagation window where CreateBucket answers 409
`BucketAlreadyExists` while HeadBucket answers 404 and `list-buckets`
proves the account owns nothing by that name (live-hit 2026-08-11: the
awss3bucket full-surface name 409'd across retries with no visible owner).
The signature is exactly that 404-but-409 pair; the recovery is NOT
waiting out the window but making the class impossible: put
`${E2E_RUN_ID}` in the scenario's metadata.name so every run's bucket name
is globally fresh. S3 is the recorded exception to the
names-stay-stable token guidance — its cloud identifier IS the metadata
name (the module derives the bucket name from it) — legitimate only for
scenarios no prerequisite chain references by name. **S3 Tables has the
same class with a sharper signature**: a just-deleted table bucket's
name answers CreateTableBucket with 409 ConflictException "The bucket
is in a transitional state because of a previous deletion attempt"
(live-caught 2026-08-26 — the second engine's create collided with the
first engine's teardown seconds earlier; the run id's engine suffix is
exactly what makes the run-scoped name immune). Directory buckets do
NOT hold the window — a back-to-back same-name recreate succeeded live
— and vector buckets were not observed either way.

**Fixed-name shared fixtures collide across CONCURRENT sessions on one
account.** IAM roles are account-global and the shared install profiles
(e.g. the 13-role `awsiamrole` prerequisite set) use fixed names by
design, so two sessions' lanes composing the same fixture race:
the second `CreateRole` fails 409 `EntityAlreadyExists` while the first
session's lane holds the deployment (its teardown removes the set at
DEPENDENCIES-DOWN). Diagnose with the role's `CreateDate` (minutes old =
a live sibling lane, not an orphan) before deleting ANYTHING — deleting a
concurrent lane's live fixture wrecks that lane's destroy. The recovery
is to wait for the holder's teardown window (poll `get-role` until
NoSuchEntity) and launch immediately; the collision recurs at most until
the sibling session's lanes finish. Kinds that expose no creation
timestamp (an SNS topic, say) cannot use the CreateDate test — there the
diagnosis is process evidence: with no concurrent session holding lanes,
an already-existing fixed-name fixture is an orphan of an earlier
interrupted teardown; delete it by CLI and re-run.

**Before diagnosing a cloud-side anomaly, rule out a SIBLING EXECUTION of
your own lane.** A lane launch that your tooling REPORTS as failed can
still have spawned (live hit 2026-08-12: a launcher errored on argument
validation after forking — the "failed" lane deployed its fixture chain
minutes later), and an interrupted supervising shell can kill a lane
mid-DEPENDENCIES-DOWN, stranding the whole fixture chain. The signatures:
already-exists 409s on fixed-name fixtures nothing should hold, evidence
watchers capturing MORE resource lifecycles than your lanes explain, a
lane log growing after its process "finished", or two `ok`/`FAIL` package
trailers in one log file. The checks are cheap and decisive: `ps` for
`go test`/`aws.test`, `lsof` on the lane log, and RUN-header/trailer
counts in the log. This is the session-level "an interrupted session is
alive until its window is CLOSED" rule at process granularity — and a
killed-mid-teardown lane means a manual dependency-ordered sweep
(attachment before gateway, subnets before VPC) before any relaunch.

**The ps check is a HARD PRE-LAUNCH GATE, not just a diagnosis aid — and
it must gate, not merely print.** Second and third live hits of the class
(2026-08-13): an agent-tooling launcher reported a lane invocation
complete-with-failure after 23 seconds while the invocation's `go test`
kept running for TEN MORE MINUTES (deploying and destroying the full
13-role IAM fixture set), and a relaunch issued on the strength of that
false completion collided 409 with the invisible sibling's live fixtures;
later the same day one launched command produced TWO complete trailer
sets in one log file — two full executions, which stayed green only
because they shared run-scoped dependency stacks. Binding rules: (1)
before ANY lane launch or relaunch, run `ps` for the exact `-run` pattern
and let a non-empty result BLOCK the launch (a chained command that
prints the count and proceeds anyway is not a check — the same
gate-vs-print failure the lock protocol records); (2) after every
launch, verify exactly ONE `go test` driver + ONE `*.test` binary exist
for the pattern; (3) count `^ok |^FAIL` package trailers in the lane log
before citing it as evidence — two trailer sets means two executions and
the log's phases interleave; (4) in a PERSISTENT/stateful agent shell, the
gate must block by SKIPPING the launch (an `if` that simply does not run
it), never by `exit` — an `exit` kills the shell itself, agent tooling
restarts it and can RE-RUN the whole chain, and the re-execution races the
first (two live hits 2026-08-13: a "blocked" gate report belonged to the
duplicate execution while the first was already running the lanes; the
truth is always the process table + the log file, never the launcher's
printed verdict).

**A re-executed launch can TRUNCATE its own log, making the first
execution invisible — anchor forensics on cloud-side timestamps, not the
log.** The duplicate-execution class above (one launch, two runs) has a
harder grain when the lane command pipes through `tee` WITHOUT `-a`: the
re-execution truncates the shared log file, so the trailer count reads ONE
and the log looks like a single clean run — while the first execution's
fixtures are live in the cloud, colliding 409 with the second's and
stranding orphans when the first dies teardown-less (live hit 2026-08-13:
a Bedrock flow lane's first execution created the fixed-name MANAGED-KB
prerequisite six minutes before the reported execution's own start, which
then failed 409 against it; the stranded KB outlived both). The signature
is an provider resource whose `createdAt` PRECEDES the reported command's
possible start window. Defenses: pipe lane logs through `tee -a` with a
per-launch header line (echo a timestamped RUN marker before `go test`) so
a truncation-invisible predecessor cannot exist, and treat any
fixture-collision 409 as unattributed until the resource's create time is
checked against the launch window.

**When an authoring session holds the checkout, run proof lanes from a
dedicated detached worktree at the proven HEAD — and never sync edits
into it while a lane runs.** A live authoring session's in-flight edits
to shared packages (the verify package, `go.mod`) can leave the main
tree uncompilable for `go test` at any moment; `git worktree add
--detach <path> HEAD` gives the lanes the last committed (proven) tree,
with the proof session's own files copied in. Two hard rules from the
first live use (2026-08-14): (1) copy files into the worktree ONLY
between lanes — a stub synced mid-run broke the running lane's own
DESTROY, because `pulumi destroy` recompiles the module program against
the tree as it stands and a new CEL rejected the in-flight iac-input
(the never-edit-what-a-lane-reads class via the sync side door); and
(2) the main tree stays the record tree — profile flips and spec/module
fixes land there first and copy over, so the wrap commit never depends
on worktree state. Expect a sibling's commit to overwrite YOUR
uncommitted edits to shared files (import catalog, verifier map) —
re-apply on top after their commit lands; the worktree copy keeps the
lanes honest meanwhile.

**A stale AWS CLI silently DROPS new API surface from its output — verify
the CLI's model before diagnosing a missing field.** The CLI parses
responses against its bundled service model and discards members it does
not know, so evidence gathered with `aws <svc> get-*` can show a
just-modeled field as absent while the provider resource carries it (live
hit 2026-08-12: `get-distribution-config` from aws-cli 2.33.24 omitted
CloudFront's `CacheTagConfig` — same-wave `ResponseCompletionTimeout` and
`IpAddressType` appeared fine — while the Terraform destroy-refresh read
the header back through the provider's own SDK, proving it landed; the
false negative briefly looked like a Pulumi-engine silent drop). Before
treating a missing field in CLI output as a module or provider defect,
check whether the CLI even knows it:
`aws <svc> <create-op> --generate-cli-skeleton | grep <Field>`. When the
model is stale, read the evidence through this repo's own pinned
`aws-sdk-go-v2` (a `go doc` check plus a small probe) or through the
engine's refresh diff — the same stale-local-tooling class as the
installed `planton` binary misreporting new spec fields (use the
working-tree CLI). **Check the OUTPUT skeleton, not just the input one**
(`--generate-cli-skeleton output` on the describe/get op): the two halves
of the CLI's model update independently, and a CLI that ACCEPTS a new
field on create can still DROP it from describe output (live hit
2026-08-12: aws-cli 2.33.24 knew `TargetControlPort` in
`create-target-group` input while `describe-target-groups` output
silently omitted it — the pinned elbv2 SDK read it fine).

**Short-lived resources need a PRE-ARMED evidence watcher, not an
after-the-fact probe.** Target groups, IAM objects, and other
seconds-scale resources are deployed, verified, and destroyed faster
than a human-in-the-loop probe can react — a mid-lane evidence capture
attempted after noticing the deploy line typically answers NotFound
(live hit 2026-08-12: a target group's whole lifecycle ran in ~70s and
the first probe missed the window). Start a background poller BEFORE
launching the lane — poll the resource's fixed cloud-side name (or its
`planton.dev/id` tag) every few seconds, capture the evidence
calls the moment it exists, and let it idle through both engines' windows
so each lane's instance is sampled independently. The poller doubles as
per-engine attribution: two capture blocks with different resource IDs
prove BOTH engines' instances carried the arm.

Four watcher-authoring traps, all live-caught 2026-08-13: (0) **zsh
RESERVED parameters carry setter semantics** — assigning `GID` (also
`UID`, `EUID`, `USERNAME`) in a zsh watcher script attempts to change
the process's group id and kills the script with "failed to change
group ID: operation not permitted"; a watcher log that contains only
its header line with the process gone is this class — name loop
variables defensively (`G_ID`), same family as the `:s`/`:l` modifier
trap below. (1) **watch
the name the MODULE derives, not metadata.name** — some kinds name their
provider resource from a spec field (ECR's `spec.repository_name`), and a
watcher armed on metadata.name polls a resource that never exists,
producing an all-NotFound log that looks like a timing miss (28 clean
iterations, zero captures — beyond plausible bad luck is the signature;
read the module's locals before arming). (2) **In zsh, BRACE every
variable expansion that a colon follows inside a composed ARN** —
`"$ACCT:stateMachine:x"` silently applies the history-style `:s`
substitution modifier and `"$ARN:live"` the `:l` lowercase modifier,
mangling the ARN into a shape the service rejects (or worse, a DIFFERENT
valid ARN); write `"${ACCT}:stateMachine:x"` / `"${ARN}:live"`. (3)
**Size the poll interval to the resource's ALIVE window, and keep the
loop single-purpose** — a multi-service loop whose per-iteration API
latency exceeds a seconds-scale resource's lifetime misses every window;
give sub-minute kinds a dedicated 1-2s watcher and re-run their
minutes-cheap lanes when a window was missed (the re-run doubles as a
repeatability proof).

**Destroy-ORDER claims need the engine's own log, never a poller.** A
polling watcher cannot order two deletions that land inside one poll
interval (live hit 2026-08-12: an event archive and its bus both went
absent within one 5s window, leaving the archive-before-bus ordering
unprovable from the watcher alone). Terraform's destroy log states the
order explicitly per resource ("Destruction complete" lines); Pulumi
guarantees child-before-parent structurally when the module parents the
dependent resource (`pulumi.Parent`). Cite those; keep the watcher for
per-engine attribute evidence, not sequencing.

**A change-deduping watcher must RE-ARM on absence, or the second
engine's instance is silently skipped.** Deduping captures by snapshot
hash keeps the evidence file readable, but kinds with no status
transitions in their describe output (a CodePipeline pipeline, a
CodeBuild project — fully-formed on first describe, byte-identical
across engines on a fixed name) produce ONE capture for two engines:
the dual-engine runner destroys and recreates the same-named resource,
and the second instance's snapshot hashes identically to the first
(live hit 2026-08-12: the pipeline watcher captured only the Pulumi
window; the Terraform window's evidence had to be recovered from the
destroy-refresh in the lane log). Clear the dedupe hash whenever the
probe answers NotFound — the absence between lanes is exactly the
engine boundary — so each engine's instance captures even when the
payloads match. Status-cycling kinds (caches: creating → available →
deleting) mask this bug by hashing differently anyway; do not conclude
from them that a watcher is correct. Two hardenings that make the class
structurally impossible (live-proven 2026-08-12): capture RAW snapshots
continuously and dedupe at ANALYSIS time instead of capture time — the
raw file is cheap for a lane-length window and nothing is lost to a
buggy live dedupe — and key the analysis on a per-instance discriminator
rather than the config payload: `creationTime`/`CreateDate` when the
kind reports one (a fixed-name log group's two engine windows hash
identically but carry distinct creation times), or the AWS-generated ID
when the kind mints one per create (health checks, Cognito clients —
those need no re-arm at all).

## GCP E2E

GCP tests live under `e2e/gcp/` and use the shared `aa_e2e` harness with
real GCP API verification. Set `E2E_GCP_PROJECT` to a dedicated test project
with Application Default Credentials.

```bash
E2E_GCP_PROJECT=planton-e2e go test -tags=e2e -timeout=120m -v ./e2e/gcp/...
```

**Owner-arranged tokens: what a GCP lane needs beyond the test project.**
The harness exports two tokens itself at `Setup`:
`PLANTON_E2E_GCP_PROJECT_ID` (the resolved test project, for the few kinds
that must name their project in the spec) and `PLANTON_E2E_GCS_AGENT_EMAIL`
(the project's Cloud Storage service agent). Every other
`${E2E_ENV:PLANTON_E2E_...}` token in a GCP scenario names something an
operator arranges outside the harness -- a second project, an organization,
a billing account, a third-party installation -- and the scenario declares
it in its `planton.dev/e2e-required-env` annotation (comma-separated). A
lane whose environment lacks a declared token SKIPS with the token named
(`runner.ScenarioMissingRequiredEnv`), an honest deferral; the same lane
runs live wherever the operator exports it. A token a scenario uses but
does not declare fails expansion loudly instead of skipping, so a scenario
declares every owner-arranged token it reads. Prerequisite fixtures deployed
inside such a scenario inherit its declaration.

| Token | What the operator arranges | Kinds whose scenarios read it |
|---|---|---|
| `PLANTON_E2E_GCP_PROJECT_NUMBER` | the test project's number (the webhook trigger grants Cloud Build's service agent by number) | `GcpCloudBuildTrigger` |
| `PLANTON_E2E_GCP_SECOND_PROJECT_ID` | a second project the identity administers (fleets, shared VPC service projects, a Binary Authorization policy that must never be the harness project's own) | `GcpGkeFleet`, `GcpGkeFleetFeature`, `GcpGkeFleetMembership`, `GcpGkeFleetScope`, `GcpSharedVpcServiceProject`, `GcpBinaryAuthorizationPolicy` |
| `PLANTON_E2E_GCP_ORGANIZATION_ID` | a test organization holding the harness project (and the second project), where the harness account can set the IAM policy, write custom roles and read the Admin Activity log; a declared lane's identity is granted there the groups that reach the organization (their predefined roles, and an organization custom role for the rest), and the sweep reads it for lane leftovers | `GcpFolder`, `GcpOrgPolicy`, `GcpOrgPolicyCustomConstraint`, `GcpHierarchicalFirewallPolicy`, `GcpIamDenyPolicy`, `GcpProject`, `GcpSharedVpcHost`, `GcpSharedVpcServiceProject` |
| `PLANTON_E2E_GCP_SHARED_VPC_DETACH_BY_HAND` | an operator's promise to detach the second project from the harness project by hand after the lane: the abandon arm leaves the attachment by design, and Google will not disable a host that has one | `GcpSharedVpcServiceProject` (the abandon arm) |
| `PLANTON_E2E_GCP_SCC_PROJECT_ID` | a project with Security Command Center activated | `GcpSccNotificationConfig`, `GcpSccMuteConfig`, `GcpSccBigQueryExport` |
| `PLANTON_E2E_GCP_BILLING_ACCOUNT_ID` | a billing account where the harness account can set the IAM policy and read the Admin Activity log; a declared lane's identity is bound there to the predefined role of each group that reaches the billing account (`roles/billing.costsManager` for budgets), and the sweep reads it for lane budgets and bindings | `GcpBillingBudget` |
| `PLANTON_E2E_GCP_CLOUD_ARMOR_ENTERPRISE` | set (any value) only when the harness project is enrolled in Cloud Armor Enterprise; Google creates a `CLOUD_ARMOR_NETWORK` policy nowhere else | `GcpCloudArmorPolicy` (`regional-network-standard`) |
| `PLANTON_E2E_GCP_CLOUD_IDENTITY_CUSTOMER_ID` | a Cloud Identity customer where the identity is a Groups Admin | `GcpCloudIdentityGroup` |
| `PLANTON_E2E_VERIFIED_DOMAIN` | a domain verified for the identity (group email addresses, Cloud Run domain mappings) | `GcpCloudIdentityGroup`, `GcpCloudRunDomainMapping` |
| `PLANTON_E2E_GCP_COLAB_RUNTIME_USER` | the email a Colab Enterprise runtime is assigned to | `GcpColabRuntime` |
| `PLANTON_E2E_GCP_GITHUB_APP_INSTALLATION_ID` | the Cloud Build GitHub App installed on a test organization or account | `GcpCloudBuildConnection`, `GcpCloudBuildRepository` |
| `PLANTON_E2E_GCP_GITHUB_TOKEN_SECRET_VERSION` | a Secret Manager secret version holding that account's OAuth token, readable by the Cloud Build service agent; the secret carries the label `planton-e2e-standing` (its value says what it is for), which the sweep leaves in place with everything under it | `GcpCloudBuildConnection`, `GcpCloudBuildRepository` |
| `PLANTON_E2E_GCP_GITHUB_REPO_URI` | a repository the installation can read | `GcpCloudBuildRepository` |
| `PLANTON_E2E_RUNNER_ENDPOINT` | a Planton control plane a runner can join, as `host:port` | `GcpPlantonRunner` |
| `PLANTON_E2E_RUNNER_TOKEN` | a throwaway runner token that control plane issued | `GcpPlantonRunner` |
| `PLANTON_E2E_RUNNER_VERSION` | the runner version that control plane serves, so the lane runs its own runner | `GcpPlantonRunner` |
| `PLANTON_E2E_GCP_SERVICE_NETWORKING_VPC` | a VPC with an existing private services access peering (the routes-config form edits a peering Google created) | `GcpVpcPeering` |
| `PLANTON_E2E_GCP_VPN_PEER_IP_0`, `PLANTON_E2E_GCP_VPN_PEER_IP_1` | the two public interface addresses of an external VPN device | `GcpHaVpnConnection` |

**The organization-scoped kinds run in a process of their own.** Their
lanes need the harness project inside the test organization, so that process
sets `E2E_GCP_PROJECT` and `PLANTON_E2E_GCP_SECOND_PROJECT_ID` to the
organization's two projects and `PLANTON_E2E_GCP_ORGANIZATION_ID` to it, and
runs only after the other process ends (one test process per account). It
never carries `PLANTON_E2E_GCP_BILLING_ACCOUNT_ID`: the start-up cleanup
rewrites the IAM policy of every billing account it is given, and no
organization-scoped kind needs one.

Each kind's `e2e/profile.yaml` says which of its lanes need these and why.

**ADC preflight must assert a NON-EMPTY token, not just exit code 0:** with a
stale-but-present ADC file, `gcloud auth application-default print-access-token`
can exit 0 while printing an EMPTY token (observed live on a credential file
whose refresh token had aged out) — so `print-access-token >/dev/null && echo OK`
false-passes and the failure surfaces minutes later inside a lane. A machine
preflight should capture the token, assert it is non-empty, and make one live
API call with it (e.g. GET the test project via Cloud Resource Manager). The
harness `Setup` itself fail-fasts correctly — this trap only bites pre-session
checks that trust the exit code.

**Read-after-delete is eventually consistent on several GCP APIs — poll,
never single-GET, in VERIFY-CLN.** Two live-caught members so far: IAM
service accounts (a GET within seconds of a successful
`serviceAccounts.delete` can still answer 200 from a stale replica —
destroy succeeded, VERIFY-CLN 1.5s later still saw the account, while an
identical cycle minutes earlier read 404 immediately) and Cloud Run
domain mappings (the regional Knative API kept answering 200 for ~40s
after the provider's destroy returned clean — the poll passed at 43.5s).
Both verifiers poll for up to 90s at 10s intervals; the SA verifier
additionally treats 403 as a recently-deleted signal alongside 404. When
a new kind's VERIFY-CLN fails with "still exists" seconds after a clean
destroy, probe the object manually before touching module code — if it
is gone minutes later, the kind is a new member of this class and its
verifier needs the poll posture, not the modules a fix.

**Backend contract:** every scenario's test context must carry the run-scoped
Pulumi file backend URL — even Terraform scenarios, because a prerequisite
deploys via Pulumi whenever its kind has a Pulumi module. (A provider whose
kinds are all HCL-only, such as Stripe, prepares no backend.) An empty backend URL silently falls
back to the machine's ambient `pulumi login`, coupling runs to developer
state that can vanish mid-run (e.g. a stale `/tmp` backend).

**Timeout guidance:** scenarios with private services access prerequisite chains
(VPC → global address → service networking connection) or Memorystore
create/destroy need substantial headroom. Budget **≥35m per PSA-backed scenario**
and **≥90m** when batching multiple PSA or Memorystore scenarios in one `go test`
run — Redis instance destroy alone can exceed 15 minutes. GKE clusters are the
slowest resources in the harness: a control-plane create runs 10-25 minutes and
a destroy 5-10, per scenario per engine — budget **≥150m** when batching the
GKE cluster scenarios across both engines. Dataproc clusters boot real VMs:
budget **≥90m** when batching multiple cluster scenarios across both engines.
Cloud Composer environments are the longest single resource: a create runs
25-45 minutes and a destroy 10-15, per scenario per engine — budget **≥240m**
for a both-engines batch, and the same for any kind whose chain installs an
environment as a prerequisite (the user-workloads Secret/ConfigMap).

**Managed services that VALIDATE runtime identity at create:** some control
planes reject creation unless the workload identity already holds the right
role — Dataproc requires the VM service account to hold `roles/dataproc.worker`
(hardened projects grant the default compute service account nothing), and
Composer 3 requires an explicitly specified workloads service account holding
`roles/composer.worker`. Model the identity as a registry prerequisite with a
consumer-scoped `GcpServiceAccount` profile carrying the additive grant in
`project_iam_roles` — a plain SA prerequisite without the grant fails the
scenario at create with a permissions error, not at verify.

**Test-side data staging (kinds whose deploy needs pre-existing object bytes):**
Some resources cannot apply until a blob already exists in cloud storage — Gen
2 Cloud Functions read their source from GCS at deploy time, and object bytes
cannot be expressed as IaC. The runner has no hook between prerequisite deploy
and the scenario apply, and `valueFrom` resolution only touches
`StringValueOrRef` fields (not plain-string bucket/object paths). The pattern is:
check in a minimal source tree under `e2e/fixtures/`, and in the test
entrypoint (before calling the runner) zip it and upload to a run-scoped bucket
whose name uses the same engine-scoped `${E2E_RUN_ID}` expansion the runner
applies (`runner.EngineScopedRunID`). Register cleanup on the test handle — the
harness `Teardown` is a no-op by design. See `e2e/gcp/gcp_test.go`
`stageCloudFunctionSource` and `gcpcloudfunction/e2e/scenarios/*.yaml`.
Serverless VPC Access connectors are slow: budget **≥15m per connector scenario**
(CREATING → READY is typically 5-10 minutes). Cloud Functions Gen 2 deploys
(including Cloud Build) need **≥20m per scenario**.

**One manifest per prerequisite kind — scenarios needing TWO instances of the
same kind cannot express the second live.** The dependency resolver installs
each prerequisite kind from exactly one manifest (consumer-scoped override,
else the published profile, else the minimal scenario), so a scenario that
composes two instances of one kind — e.g. a Pub/Sub subscription whose parent
topic AND dead-letter topic are distinct topics — can only resolve the first
by reference. Prove the second-instance arm with the offline converter plan
(the reference-resolution mechanism is identical to the live-proven first
instance) and record the exclusion, rather than pointing both references at
one instance (semantically wrong) or hand-rolling a second install path.

**Reservation-window resources need consumer-unique AND scenario-unique
prerequisite names:** `${E2E_RUN_ID}` makes cloud-side names unique per run
— but two scenario chains in the SAME run that install the same
prerequisite profile still produce the same name, and for resource classes
that reserve a deleted ID for minutes after destroy (Firestore database
IDs are held ~3-5 minutes), the second chain's create collides with the
first chain's just-deleted ghost ("not available ... retry in N seconds").
Two grains of the same trap:
- *Multiple consumers* chaining one prerequisite kind: give each consumer a
  consumer-scoped override whose cloud-side name embeds the consumer
  (e.g. `e2e-fsidx-db-...` vs `e2e-fsbs-db-...`).
- *Multiple scenarios of ONE kind*: the kind's own override redeploys per
  scenario, so even a consumer-unique run-scoped name is deleted and
  recreated at every scenario boundary. Embed `${E2E_SCENARIO}` (expanded
  to the running scenario's slug) alongside the run id
  (`e2e-fsidx-db-${E2E_SCENARIO}-${E2E_RUN_ID}`) so no name is ever
  recreated within a run.

**Same-kind dependency stacks and the 50-character bound:** dependency
stack names carry the manifest name precisely so two instances of one kind
get two stacks — and the name bound is enforced by a uniqueness-preserving
truncation (`boundStackName`: readable head + stable hash of the full
name). This is load-bearing: a plain head-truncate once collapsed a
two-database Firestore chain onto ONE stack (the kind slug alone is 20
characters), so the second fixture's `up` silently REPLACED the first and
teardown destroyed the shared stack once, then failed `no stack named` on
the other. A `no stack named` error during DEPENDENCIES-DOWN therefore has
TWO known causes: backend state loss mid-run (see the Azure section) and —
if two same-kind dependencies' stack names agree — a truncation collision
in a modified stack-naming path.

**Identity-derived cloud IDs need run-scoped metadata names:** when a module
derives the cloud-side resource ID deterministically from the resource
identity (org/env/metadata.name — Vertex AI endpoints were first) AND the
service reserves deleted IDs (a destroyed endpoint's numeric ID 409s on
recreate while its GET returns 404), a fixed `metadata.name` makes the
scenario single-shot: the second engine — deriving the byte-identical ID —
collides with the first engine's ghost. Put `${E2E_RUN_ID}` in
`metadata.name` itself, an explicit exception to the fixed-name rule that is
only legal for leaf kinds nothing FK-references (prerequisite resolution
keys off metadata names). Record the exception in the scenario comment.
Corollary: such a cross-engine collision is itself the strongest live proof
that both engines derive the same ID.

**Validate every scenario and prerequisite manifest offline before the first
live run:** manifests load through `protojson.Unmarshal`, which hard-rejects
unknown fields — a mistyped field name (`subnetwork` for `subnet`,
`network` for `vpcSelfLink`) fails at manifest load after minutes of
prerequisite deploys. `planton validate <manifest>` (with `${E2E_RUN_ID}`
text-substituted) catches this in seconds; run it on every new scenario,
prerequisite, and preset YAML as part of the offline gate.

**Offline fixture-integrity gate (FK resolvability):** a `valueFrom` that
names a prerequisite the chain never deploys — or an ambiguous name among
several instances of the same kind — fails only deep into a live run (or
worse, silently: an unresolvable ref is left untouched, and DEPLOY fails as
a provider validation error that reads like a module defect). The gate at
`e2e/framework/runner/fixtureintegrity.go` (`TestCatalogFixtureIntegrity`)
replays `ResolveDependencies` + `forEachRefField` statically against every
committed scenario, with no cloud and no credentials. It mirrors
`lookupRefValue` one for one — including the sole-instance fallback (a
topology-named reference still resolves when exactly one instance of the
kind exists; that is design, not a defect). Pre-existing findings live in
`fixture_integrity_baseline.yaml` and only ever burn down; a new finding is
a manifest fix, never a new baseline entry. Run it with
`go test ./e2e/framework/runner/ -run TestCatalogFixtureIntegrity`.
Kinds whose profile records `status: deferred` are skipped by the
catalog walk: a deferral is the kind's own record that its lanes cannot run
(some wall-class prerequisites are structurally unshippable — e.g. an AWS
Organization fixture would mutate the shared account irreversibly), so the
gate asserts only what the kind's records claim. It re-arms automatically
when the profile leaves `deferred` — exactly when the chain must work. A
missing or unreadable profile never earns the skip.

**Inherited fixture orphans 409 the whole chain — sweep the fixture
families, not just the kinds' own objects:** prerequisite fixtures use
FIXED names by design (FK resolution keys off `metadata.name`), so a
leftover fixture from ANY earlier era — a crashed run, a pre-harness
experiment — collides with a fresh chain as `Error 409: already exists`
at DEPENDENCIES-UP, from a run-scoped backend that has no state for it.
Live-caught with a month-old `planton-oss-e2e-gcphc-prereq` health check
plus its backend service and a serverless NEG: three sequential 409s,
each surfacing only after the previous one was cleared. The fix is
always to DELETE the leftover (a pre-existing fixture object is by
definition unmanaged — no lane is running when a session starts), and
the honest end-of-session sweep must enumerate every fixture FAMILY the
session's chains deployed (for LB chains: health checks, backend
services, NEGs, URL maps, proxies, addresses), not only the proven
kinds' own resource classes.

**Named image families are a staleness trap in scenarios:** GCP retires
image families (the deep-learning-VM notebook families like
`common-cpu-notebooks` no longer resolve), and a scenario pinned to one
fails live years after it was written. Prefer the service's default image
(omit the image block) in E2E scenarios and presets; pin a family only when
the arm under test requires it, and prefer the service's maintained family
(e.g. `cloud-notebooks-managed/workbench-instances`) over frozen ones.

**First-ever API activation outruns in-module enablement:** every module
enables its service APIs with a dependency edge before creating resources,
and that is sufficient for a project where the API has been active before.
But the FIRST-ever activation of a service on a project propagates slowly —
the create call can land minutes before the activation is visible and fail
with a 403 "API has not been used in project ... before or it is disabled",
even though the enablement resource completed. When a new service family
first joins the harness, pre-enable its APIs on the test project once
(`gcloud services enable <api> --project <test-project>`) before the first
live run; from then on the in-module enablement carries every future run.

**The same class has a SERVICE-AGENT flavor:** some services also provision
a per-project service agent asynchronously after enablement, and the first
create can race it — Workflows rejects with 400 "Workflows service agent
does not exist" minutes after the API itself reads ENABLED (live-caught:
the very next scenario, 40 seconds later, passed). Alongside the API
pre-enable, pre-provision the agent explicitly and idempotently via
Service Usage (`POST .../v1beta1/projects/{p}/services/{api}:generateServiceIdentity`
— also the right pre-step for Eventarc's P4SA); a failure of this shape on
a first-ever run is environmental, never a module defect — re-run before
touching code.

**Fleet-backed managed services can fail on ZONAL CAPACITY, wearing an
"internal error" mask:** a Serverless VPC Access connector create failed
repeatedly with `Error code 13 ... VPC Access connector failed to get
healthy. Please check GCE quotas, logs and org policies and recreate` while
quotas, IAM, and org policies were all verified healthy. The truth was in
the AUDIT LOG: every `v1.compute.instances.insert` for the connector's
managed `aet-*` fleet failed with `ZONE_RESOURCE_POOL_EXHAUSTED` across
us-central1-b/c/f — a GCP-side stockout of the zonal machine pools, hit for
e2-micro AND e2-standard-4 in the same window, while the identical connector
went READY in us-east1 minutes later. The diagnostic recipe: query Cloud
Logging for `severity>=WARNING resource.type="gce_instance"` in the failure
window and read the insert errors — never debug the module first. The fix
is regional: a self-contained fixture chain (the connector's own VPC/subnet)
moves to a quieter region; a chain shared with other kinds records the
deferral with the stockout evidence instead. A failed connector also
CASCADES: its dead fleet's auto-created `aet-*` firewalls and instance
groups hold the VPC/subnetwork against deletion past the framework's
6×60s teardown retries, so sweep connectors (state ERROR) FIRST, wait for
GCP to reap the fleet, then delete subnets and networks.

The same class has a GKE-CREATE flavor that needs no audit-log query — the
create error itself carries `[GCE_STOCKOUT]` verbatim: a Standard cluster
create boots TRANSIENT default-pool instances (one per zone on a regional
cluster) even when the module removes the default pool, and the cluster
create fails after ~35 minutes of IGM waiting ("Not all instances running
in IGM ... [GCE_STOCKOUT] ... does not have enough resources available")
when any zone is stocked out. A zonal cluster in the same region can pass
minutes earlier while the regional shape fails — regional spreads across
three zones, so ONE exhausted zone fails the whole create. The fix is the
same regional relocation, and because clusters must be region-matched to
their subnetwork fixture, the kind's WHOLE chain (all scenarios + the
consumer-scoped subnetwork + the cluster install profile, including
same-shaped copies under consuming kinds) moves together.

The class also has a DATAPROC flavor, and auto-zone placement does NOT
dodge it: with no zone pinned, Dataproc's own placement still chose the
exhausted us-central1-a and the create failed with
ZONE_RESOURCE_POOL_EXHAUSTED / "does not have enough resources" on
e2-standard-2 (live-hit 2026-08-12; single-node AND multi-node shapes
alike). Same response: relocate the kind's whole region-matched chain.

**Some GCP APIs require a quota project on user-credential calls:** the
Identity Toolkit API (Identity Platform) rejects calls made with plain
user ADC — 403 "requires a quota project, which is not set by default" —
and the Terraform provider sends the `X-Goog-User-Project` header ONLY
when `user_project_override` is armed in the provider config (the ADC
file's own `quota_project_id` is NOT honored by the provider transport;
live-verified). Kinds whose APIs carry this requirement wire
`user_project_override = true` in their TF provider block and build their
Pulumi provider via `pulumigoogleprovider.GetWithUserProjectOverride` —
a module-level, customer-facing fix, never a harness export. The
verifier side takes the same posture explicitly: the harness builds every
typed client and its REST client with `option.WithQuotaProject(<test
project>)`. The Go client libraries would otherwise fall back to the ADC
file's own `quota_project_id`, and a fresh `gcloud auth
application-default login` leaves that field EMPTY whenever the account
cannot bill quota to gcloud's configured project (live-hit 2026-09-17:
the API Keys API answered 403 "requires a quota project" to the very
first verifier-shaped probe) — so neither the modules nor the verifiers
depend on what a credentials file happens to carry.

**Once-only initialization singletons need an adopt arm for every lane
after the first:** some project singletons initialize exactly once EVER —
Identity Platform's `initializeAuth` hard-fails a second call with 400
"Identity Platform has already been enabled for this project"
(live-verified), and destroy only abandons. The first live lane spends
the project's single create; every later lane (the same engine's second
scenario, the other engine, every prerequisite chain) must ADOPT instead.
The catalog pattern is a spec-level `adopt_existing` switch (TF: a
for_each-gated `import` block on the deterministic singleton ID; Pulumi:
a conditional `pulumi.Import` resource option) with the kind's e2e
fixtures arming it permanently once the test project is initialized —
Pulumi's import matches because the modules only specify spec-driven
inputs, and Terraform's config-driven import applies spec drift as an
update in the same apply.

**Typed-client gaps in the pinned Google API line:** a brand-new GCP service
may have no typed client in the repo's pinned `google.golang.org/api`
version (Memorystore for Valkey was first). Do not bump the shared
dependency mid-kind for one verifier — the harness carries an
ADC-authenticated plain HTTP client (`Services.RestClient`) for exactly
this: probe the service's documented REST GET path and decode the few
fields the posture assertions need. Swap to the typed client whenever the
dependency is next upgraded for its own reasons.

**Shell harnesses can DOUBLE-SPAWN a lane invocation — and an interrupted
invocation orphans the second spawn's fixtures.** Four-times-observed
signature: one launch produces TWO OR MORE `go test` processes with
different run ids; the first runs to a clean PASS while the second either
409s on the first's fixtures or — if the invocation is interrupted/killed —
dies mid-scenario with its run-scoped chain undestroyed. The third
observation adds two facts: it strikes WITHOUT any interrupt (a chained
`go test ... && go test ...` command was doubled whole, both siblings ran
to clean completion), and the collision surface includes the SHARED module
source directories — the sibling's dependency deploy overwrote the kind's
`iac-input.yaml` between a lane's apply and its IDEMPOTENCY preview, so
the preview compiled against the sibling's prerequisite manifest and
reported a bogus replace (a different cloud-side name from a run id no
logged lane used is the tell). The fourth observation adds a SERIAL
flavor with two new tells: a single un-chained invocation was spawned
THREE times back-to-back (edges overlapping), and because the launch
piped through `tee` without `-a`, each respawn TRUNCATED the log — the
surviving file and the reported wall-clock describe only the LAST spawn,
so the invocation looks singular unless you reconstruct from the cloud
audit log (query the service's create/delete methods for the window and
group by the run-id embedded in resource names; every run id beyond the
logged one is a phantom spawn). Mitigations: launch ONE `go test`
invocation per shell command (never chain lanes — a doubled chain
multiplies the overlap window), and smoke-check for a sibling process
right after launch.
When killing a sibling spawn, kill its PROCESS GROUP (`kill -- -<pgid>`),
not just the `go test`/test-binary PIDs: an in-flight `pulumi up` child
survives a parent-only kill and COMPLETES its deploy minutes later,
leaving a fully-created orphan chain (live-observed: a killed secret
lane's surviving child finished a 20-minute Composer environment create
with nobody left to destroy it).
Diagnosis and recovery:
before sweeping anything after a lane failure or interrupt, `ps` for a
concurrent sibling process (a live sibling's "orphans" are its own
resources mid-teardown — racing it corrupts both runs); once no process
remains, sweep BY RUN ID — list each fixture family and delete objects
whose names carry a run-id suffix that matches no logged lane (creation
timestamps from the audit log date the dead spawn precisely).

**Run GCP e2e batches in ONE `go test` process at a time.** Two processes
share every Pulumi module folder and each one's run ids are blind to the
other's, so a second process collides on names and stacks the first holds
(409 already-exists, cross-contaminated stacks). Inside one process the
framework runs kinds side by side safely (the concurrency notes above).

**Sweep a dedicated test project by its inventory.** In a project only the
lanes use, an orphan is anything that is not standing, whatever its name.
`PLANTON_E2E_GCP_SWEEP=1 go test -tags e2e ./e2e/gcp -run '^TestSweep$'`
(under the harness's key) lists every resource Cloud Asset Inventory finds in
the project, and in `PLANTON_E2E_GCP_SECOND_PROJECT_ID` when set, minus what
stands there on purpose (the project, its services and billing link, the
harness's account and key, the declared roles, Google's default accounts, the
two log routes, Cloud Build's bucket), plus every IAM binding naming a lane
account or a deleted principal, and fails on any line. Asset Inventory keeps a
deleted resource in its index for minutes to hours (measured: lane accounts,
their keys and tag keys and values deleted ten minutes earlier were all still
listed), so a candidate whose type the sweep reads live (`liveReaders` in
`sweep_test.go`) is read through its own API and reported only if it is still
there. Every Compute Engine type shares one reader, since Compute names a
resource by the same path in Asset Inventory and in its REST API; a Cloud KMS
key version reads as gone once it is destroyed or scheduled for destruction,
and the key rings, keys, key handles and Autokey configurations Cloud KMS
never deletes stand. So do the objects Google makes once per project or
region: Cloud Functions' `gcf-v2-sources-*` bucket and `gcf-artifacts`
repository, Dataplex's `@`-named system entry groups, and the project's one
Binary Authorization policy. Binary Authorization attestors, Security
Command Center notification configs and Secret Manager secrets are read
live by name. Any other type that first shows up stale is added
there. Asset Inventory names
a service account key by its account's unique id, not its email. A type it
does not index relies on the lane's own VERIFY-CLEAN phase. Delete a leftover through its kind's module, or with
`gcloud` for the special classes below.

The test organization and the test billing account are swept too when
their variables are set, but neither is the lanes' alone, so there a
leftover is what carries a lane's name (`planton-e2e`, `planton-oss-e2e`,
`plantonE2e`) or a lane's account. In the organization: folders and projects
(Resource Manager lists only ACTIVE ones, so anything waiting out its 30 days
in DELETE_REQUESTED counts as gone), custom constraints and the
organization policies that use them, and hierarchical firewall policies, on
the organization and every folder under it; deny policies on the
organization; and IAM bindings naming a lane account or a deleted
principal. In the test projects, which are the lanes' own, every
organization policy and deny policy set on the project, and a Shared VPC
host left enabled. On the billing account: budgets by display name, and
bindings naming a lane account, deleted or not. The organization's standing
`plantonE2eDeclared*` roles stand, as the projects' do.

**Intra-cluster firewall is part of a multi-node cluster's minimum
composition on a custom VPC:** custom-mode VPCs have no default firewall
rules, and managed multi-node clusters (Dataproc among them) refuse to reach
RUNNING because master↔worker traffic is dropped — the create hangs, then
times out, rather than failing fast. Model an intra-cluster `GcpFirewallRule`
(allow ingress within the VPC/subnet) as a registry prerequisite for such
kinds, exactly like the identity and networking prerequisites.

**Dataproc's regional staging/temp buckets persist and carry per-creator
ACLs:** Dataproc auto-creates `dataproc-staging-<region>-<project#>-<hash>`
and `dataproc-temp-...` buckets (a deterministic name per project+region) and
reuses them across runs; it never deletes them. If an earlier run created them
under a since-deleted VM service account, a later run's identity can be locked
out ("Permissions are missing ... on the staging_bucket") even with correct
project-level IAM, because the bucket's fine-grained ACLs still name the old
principal. When a Dataproc live batch fails on bucket permissions after an
identity change, delete the leftover `dataproc-staging-*`/`dataproc-temp-*`
buckets so Dataproc recreates them fresh under the current identity, then
rerun. (The `roles/dataproc.worker` role already carries the full
`storage.buckets.get` + `storage.objects.*` set a custom VM identity needs.)

## DigitalOcean E2E

DigitalOcean tests live under `e2e/digitalocean/` and use the
`catalog/digitalocean/aa_e2e` harness with real REST-API verification
(godo). Credentials are the provider's own environment names, read by the
harness and BOTH engines alike: `DIGITALOCEAN_TOKEN` (a full-access API
token), plus `SPACES_ACCESS_KEY_ID` / `SPACES_SECRET_ACCESS_KEY` for the
Spaces bucket lanes only. No region variable — region is a property of each
manifest's spec.

```bash
go test -tags=e2e -timeout=30m -v -count=1 -run 'TestDigitalOceanVpc_Pulumi$' ./e2e/digitalocean
PLANTON_E2E_IMPORT_ROUNDTRIP=1 go test -tags=e2e -timeout=30m -v -count=1 -run 'TestDigitalOceanVpc_Terraform$' ./e2e/digitalocean
```

Anchor the `-run` pattern with `$`: `TestDigitalOceanVpc` is a prefix of
`TestDigitalOceanVpcPeering`, and the same holds for every kind whose name
prefixes another's.

**Seed every lane region's default VPC before the first lane — a fresh
account has none, and the first VPC created in a region becomes the
undeletable default.** DigitalOcean does not pre-create default VPCs; the
first VPC created in a region with none becomes that region's default, and
`DELETE /v2/vpcs/{id}` on a default answers `403 Can not delete default
VPCs`. Measured on the very first live lane of a new account: the Vpc
kind's `full` scenario deployed, verified, and then its destroy failed and
stranded the VPC as nyc3's default (the `minimal` scenario, created
second, destroyed cleanly). Preparation is a one-time account step: for
every region the lanes use (`rg -o 'region: \w+' catalog/digitalocean/*/e2e`),
`POST /v2/vpcs` a plain `default-<region>` (DigitalOcean's own naming; let
it assign the range) and `PATCH /v2/vpcs/{id}` with `{"default": true}` —
the flag is computed for IaC but the API does accept that one write.
Recovery from a stranded default is the same sequence followed by deleting
the stranded VPC. The harness `Setup` deliberately stays read-only, so this
lives in the account-setup runbook, not in code.

**Read-after-delete is eventually consistent — the harness polls absence,
verifiers stay single-probe.** A GET a second after a successful volume
DELETE still answered 200; it read 404 a few seconds later. The DigitalOcean
harness handles the class once, in `VerifyDestroyed`: a verifier returns the
typed `verify.StillExistsError` when the API still answers, and only that
error is re-probed (2s apart, 60s budget); credentials, rate limits, and
broken lookups still fail the phase on the first probe. New verifiers
return `&StillExistsError{Kind, ID}` for "not gone yet" and wrap
everything else as a genuine error — never a bare `Errorf` for the lingering
case, or the poll cannot see it.

**A Terraform credential variable with no default breaks every
environment-authenticated run.** The DigitalOcean tofu modules take the
token as `var.digitalocean_token`; declared required, the first Terraform
lane failed at apply with "No value for required variable" because the
E2E IaC input carries no provider config (both engines are meant to read
the ambient environment). The contract is now `default = null`: a null
token makes the provider fall back to its own `DIGITALOCEAN_TOKEN` /
`DIGITALOCEAN_ACCESS_TOKEN` defaults, exactly as the Pulumi bridge does, so
the platform's `TF_VAR_digitalocean_token` path and a developer shell both
work. The Spaces pair already followed this shape; a new token-taking
provider module should start there.

**The lock names the release a session proves, not the pin.** The modules
pin `~> 2.99`, while each module's committed `.terraform.lock.hcl` selects
one exact `digitalocean/digitalocean` release for every run, and the design
floor and every schema reading are v2.99.1. "Proven at the pin" therefore
means proven at the locked release; the session record names it, and moving
to a newer release is a deliberate `make lock-providers upgrade=digitalocean`.

**Import round-trip classes met on the first kinds.** (1) Create-only
initialization arguments that are `ForceNew` and never read back
(`digitalocean_volume`'s `initial_filesystem_type` / `_label` /
`snapshot_id`) can NOT be made round-trip-clean by a `config_only_attributes`
tolerance — the oracle refuses the replace the provider plans. The volume
modules `ignore_changes` the trio in both engines instead (post-create they
mean nothing, and ignoring them is what keeps an adopted data volume from
being destroyed on its first apply); the round-trip then passes on the
formatted scenario as live proof. (2) Write-only secret material that is
`ForceNew` (`digitalocean_certificate`'s PEM trio) keeps the reason-carrying
`planton.dev/e2e-import-roundtrip-skip` annotation — rotating it is
supposed to replace. (3) A resource type whose upstream importer is
defective (`digitalocean_container_registry_docker_credentials`) is excluded
ONLY by `not_importable_upstream_reason` in the provider import catalog;
a prose "excluded" beside an `id_format` is not machine-honored and the
runner will try the import. The round-trip then skips it and tolerates its
re-create through the reconcile-apply (the credential is re-minted).

**Names that are unique per account or per region carry `${E2E_RUN_ID}`.**
VPC names (account), volume names (region), certificate names (account),
and registry names (globally) all do now; the runner appends an
engine-scoped suffix (`-p` / `-t`) so the two engines' lanes never
collide either. `planton validate-manifest` on a raw scenario file fails
for exactly these fields (the token is not a valid name until expanded) —
the runner's VALIDATE phase is the gate that matters.

**Environmental gates use `planton.dev/e2e-required-env` — and the
provider test file must enforce it.** The certificate kind's Let's Encrypt
arm needs a domain delegated to the account's DNS, declared as
`PLANTON_E2E_DIGITALOCEAN_DELEGATED_DOMAIN` and referenced through
`${E2E_ENV:...}`; unset, both lanes report the skip with the variable
named. The check that makes the annotation real is the
`runner.ScenarioMissingRequiredEnv` block in `e2e/digitalocean/digitalocean_test.go`
(the same block GCP and Cloudflare carry) — without it the scenario runs
live and fails at the API.

**One container registry per account.** `GET /v2/registry` must answer 404
before a registry lane starts; the two scenarios and the two engines run
strictly one at a time.

**The idempotency gate is armed, and the provider test file is what makes
it real.** `catalog/digitalocean/aa_e2e/profile.yaml` sets
`assert_apply_idempotency: true` from the second live session on, and every
lane since carries an IDEMPOTENCY phase (a second plan or preview right
after DEPLOY must propose nothing). The switch is inert unless the provider
test file reads it — `e2e/digitalocean/digitalocean_test.go` loads the
provider profile in `TestMain` and copies the flag into every
`KindTestContext`, exactly as the GCP, AWS, Azure, and Cloudflare test
files do. The first armed run proved why: without the wiring the profile
claimed a gate that never ran, and with it the very first lane caught the
backups perma-diff below. A new provider test file must copy both blocks
(required-env skip and idempotency flag), not one.

**Droplet backups re-plan forever — a provider read defect, not a module
one.** `digitalocean_droplet` decides `backups` from the droplet's
`features` list, and DigitalOcean's current backup system no longer lists
`"backups"` there (three live probes: `POST /v2/droplets` with `backups:
true`, with and without a `backup_policy`, never showed the feature within
four minutes of `active`, while `GET /v2/droplets/{id}/backups/policy`
answered `backup_enabled: true` with the applied window and an
`enable_backups` action had completed). So the first preview after apply
proposes `backups: false → true` on every run. Upstream:
digitalocean/terraform-provider-digitalocean#1525. The droplet `full`
scenario therefore does not exercise `enableBackups` (a recorded deferral on
its profile, unblocked by a provider release that reads the policy
endpoint), and the kind's docs tell customers the noise is harmless and
where the truth lives.

**Firewalls never create tags.** `POST /v2/firewalls` naming a tag no
resource carries fails `422 tag <name> does not exist` — Droplets (and
volumes) create tags implicitly when they declare them, firewalls do not.
The firewall `full` scenario targets the fixture Droplet's own Planton
identity tag (`planton_dev_name:<fixture name>`), the one tag guaranteed to
exist once the fixture is up; a scenario that wants a tag of its own must
put it on a Droplet first.

**DigitalOcean's DNS API deadlocks on concurrent record writes to one
domain.** Parallel `POST /v2/domains/{d}/records` calls fail one of the
batch with `422 Error 1213 (40001): Deadlock found when trying to get
lock; try restarting transaction` — measured 1 in 8 on a fresh domain and
again after a 15-second settle, so it is concurrency, not zone
initialization, and the provider does not retry 422s. The zone modules
serialize their inline records: Pulumi through an explicit dependency
chain, Terraform through the provider's `requests_per_second = 1` static
limit (a `for_each` resource has no other serialization lever). Standalone
`DigitalOceanDnsRecord` instances applied concurrently against one domain
from separate stacks can still collide — the record kind's GUIDE says so
and points at inline records for zones with many records.

**Hostname record values must be written with the trailing dot (or
zone-relative).** The provider appends `.` to every CNAME/MX/NS/SRV/CAA
(non-`iodef`) value it reads back and its DiffSuppress forgives only the
dotted FQDN or the zone-relative spelling; a bare `letsencrypt.org` is a
perpetual in-place update. Both DNS kinds' spec comments, GUIDEs, and
scenarios now carry the dotted form; the idempotency gate is the proof.

**One TTL per hostname.** DigitalOcean harmonizes TTLs across records
sharing a fully-qualified name and rewrites stragglers server-side (the
provider only warns), and the zone's create-only `ip_address` seed record
joins the apex A set. The zone `full` scenario puts its custom-TTL arm on a
uniquely named record for that reason.

**Two more create-only ForceNew never-read-back sets, handled like the
volume trio.** `digitalocean_droplet`'s `ssh_keys` / `user_data` /
`droplet_agent` and `digitalocean_domain`'s `ip_address` are ForceNew and
never read back, so a blind import followed by an apply planned a
destroy-and-recreate of a running droplet and of a whole DNS zone. Both
modules `ignore_changes` them in both engines (they mean nothing after
creation), the spec comments say so, and the round-trips are the live
proof. When a kind's import map lists a `config_only_attributes` tolerance,
check the provider schema for `ForceNew` on the same argument — that
combination can never round-trip and needs the module-level fix.

**Inline child resources import blind through a keyed map output.** The
zone's inline records import as `{domain},{record_id}`; the record ids are
not derivable from spec or metadata, so the zone exports `record_ids`
keyed by the same key both engines use for each record
(`<name>-<recIdx>-<valIdx>`), and the import map derives `record_id` with
`from_output_keyed_by_address` — the `awsvpc` / `awskmskey` pattern.
Nine resources round-tripped blind on the first run.

**Tags outlive the resources that created them, and unset-region Droplets
seed default VPCs.** Two residue classes the sweep must know: (1) every
implicitly created tag (`planton_dev_*` labels, `planton-e2e`, `env:e2e`)
stays on the account after its resources are gone — free, but not ours to
leave; the session-end sweep lists `GET /v2/tags` and deletes the ones the
lanes created. (2) A Droplet created with no region lands wherever
DigitalOcean has capacity, and if that region had no default VPC yet,
DigitalOcean creates one on the fly (`default-tor1`, `default-blr1`,
`default-lon1`, and `default-sfo2` appeared this way across one session's
droplet lanes; `default-nyc2`, `default-sgp1`, and `default-sfo3` across the
next's) — undeletable, free, and DigitalOcean's own naming, so the
seeded-defaults list simply grows; record the new regions rather than
fighting them.

**Alert email goes only to verified team members — the recipient is an
environment variable, never a committed address.** Both alerting APIs
(`POST /v2/monitoring/alerts` and `POST /v2/uptime/checks/{id}/alerts`)
reject any email that is not a verified member of the team owning the
account — `email is not verified` / `invalid email` — so a scenario cannot
carry a made-up address, and it must not carry a person's real one either.
The alert scenarios read `${E2E_ENV:PLANTON_E2E_DIGITALOCEAN_ALERT_EMAIL}`
behind `planton.dev/e2e-required-env` (the certificate's delegated-domain
shape): each operator exports their own verified address next to the
token, and the lanes skip honestly on a machine that has not. The
provider's own acceptance test dodges the same rule by reading the account
data source's email.

**Alert policies and load balancers store tags as selectors; firewalls
demand them.** A `digitalocean_monitor_alert` or a `digitalocean_loadbalancer`
naming a tag no resource carries is accepted (HTTP 200 / 201) and creates
nothing in `/v2/tags` — the policy watches nothing and the balancer's
`droplet_ids` stays empty until a Droplet wears the tag — while a firewall
naming the same tag fails `422 tag ... does not exist`. Three DigitalOcean
APIs, two rules; the kind docs on each side say which. The alert's
tag-only scenario therefore runs fixture-free with a run-scoped tag on
purpose. The load balancer's tag scenario goes the other way on purpose:
an accepted-but-memberless tag would deploy green and prove nothing, so
its `full` scenario deploys a scenario-local droplet fixture
(`e2e/fixtures/droplet-nyc3.yaml` — region-pinned to the balancer's region,
joined to the same VPC fixture, carrying the tag) and the lane's live
`GET` shows the fixture's id in `droplet_ids`. Load-balancer and
database-cluster names are unique per account (`422 There is already a
load balancer with that name` / `422 cluster name is not available`), so
both kinds' scenarios carry `${E2E_RUN_ID}`.

**A load balancer can sit in `new` past the provider's 10-minute waiter,
and deleting it then leaves a ghost VPC member.** Measured once in three
`full`-scenario creates on one day (the identical request went `active`
in under two minutes the other two times, and the status page showed no
incident): the Terraform apply failed `timeout while waiting for state to
become 'active' (last state: 'new')`, the harness destroyed the balancer
(204, then 404 on GET), and the fixture VPC's teardown then failed six
times with `409 Can not delete VPC with members` — `GET
/v2/vpcs/{id}/members` still listed `do:loadbalancer:<the deleted id>`
with an empty name. The ghost cleared on DigitalOcean's side roughly 45
minutes later and the VPC deleted normally. Two consequences for the
harness: (1) a stranded fixture VPC holds the fixture's NAME, and VPC
names are unique per account, so every later lane that installs the
fixture fails at DEPENDENCIES-UP until it is gone — `PATCH /v2/vpcs/{id}`
with a new name frees the fixture name immediately, and the renamed VPC
is deleted in the session sweep once its member list is empty; (2) the
dependency teardown's six one-minute retries (~17 minutes with the
Pulumi timeouts) can exhaust a `go test -timeout` sized for the happy
path and kill the NEXT scenario mid-create, leaving a real orphan — size
the timeout for the failure path (45 minutes for a two-scenario kind), and
after any timed-out run list the account before re-running.

**Managed-database engine versions are a live offer list, the database
API caps a cluster's combined tags at 255 characters, and its `422
cluster name is not available` has meant three different failures.** `GET /v2/databases/options` names the versions DigitalOcean
will create per engine today (2026-09-16: `pg` 15–18, `mysql` `8.4` only,
`valkey` `8`, `kafka` `3.9`/`4.2`, `opensearch` `2.19`/`3.3`/`3.6`,
`mongodb` `7.0`/`8.0`; `redis` is gone — `engine: redis` fails
`422 region 'nyc3' is not valid`, DigitalOcean's way of saying "offered
nowhere"). A version off the list fails `422 invalid cluster engine
version` at create, so read the options endpoint before a lane and keep
fixtures on a currently offered version. Cluster names are unique per
account and the default quota is 10 clusters (`412 maximum clusters
reached`); a deleted cluster 404s within a second. The 422 "name is not
available" is honest for a real duplicate, but the same text comes back
for a brand-new name in two more cases, both measured with curl against
the exact body godo sends: (1) a request whose COMBINED TAGS are too long
— on 2026-09-16 this came back as the misreported "name is not
available"; by 2026-09-17 the API named it (`422 combined tags cannot
exceed 255 characters`), and eight probes pinned the rule exactly: the tag
names joined by commas may be at most 255 characters (six tags summing to
250 pass and 251 fail; three tags summing to 253 pass and 254 fail; colons
count as one character; the tag count matters only through the commas).
The six Planton label tags carry `metadata.name` twice (`planton_dev_name:`
and `planton_dev_id:`), so the `planton-oss-e2e-<kind>-<scenario>` names
of a long kind blow the budget by themselves (the database cluster's
`minimal` joined to 257) — database scenarios use the kind's id prefix
instead (`planton-oss-e2e-dodb-min`, the shape the AWS catalog already
uses for long kinds), and both database-cluster modules check the budget
before creating anything. An honest validation 422 of this class creates
nothing and poisons nothing (an untagged control created immediately
after one); (2) any create in the minutes after a create that FAILED
part-way, tagged or not — such a failure poisoned the account for a few
minutes and left a ghost cluster (404 on GET, absent from the list, still
listed in `GET /v2/vpcs/{id}/members` as a `do:dbaas:` URN with an empty
name, which blocks the VPC's deletion and holds its CIDR — `422 This
range/size overlaps with another VPC network` on the next fixture install
even after the VPC is renamed; one such ghost was still listed 58 hours
later). A cluster that is created and deleted cleanly leaves its VPC at
once (the fixture VPC tore down in 10–16 s on both VPC-attached lanes).
Probe the database API patiently: one create at a time, never a second
attempt inside a failing window, delete a probe only after it reads
`online`, and after any 422 list `/v2/databases` and `/v2/tags` to tell a
validation refusal (nothing created) from a partial create; never
probe-create databases while a database lane is running. Managed
clusters reached `online` in 33–81 s as bare API probes and the provider's
create wait ran 3m53s–5m21s inside the lanes. One more database residue
class for the sweep:
DigitalOcean auto-creates THREE alert policies for every cluster that
reaches `online` (`v1/dbaas/alerts/cpu_alerts`, `memory_utilization_alerts`,
`disk_utilization_alerts`, `compare: GreaterThan 90 over 5m`, emailing a
team member) and they outlive the cluster's deletion, still pointing at
the deleted UUID — `GET /v2/monitoring/alerts` listed 51 after one
session's probes; `DELETE /v2/monitoring/alerts/{uuid}` clears them.

**Probe required-ness and forced values against the API before the lane —
the provider's schema is not the contract.** `digitalocean_uptime_alert`
marks `period`, `threshold`, and `comparison` Optional; the API requires
`period` on every type (`missing required field 'period'`), FORCES
`threshold: 1, comparison: less_than` on `down` / `down_global` whatever
was sent (an explicit `3 / greater_than` reads back `1 / less_than`), and
forces `less_than` on `ssl_expiry`. None of that is visible offline: plans
render, validate passes, presets ship — and the first apply either fails
or re-plans forever. The fix landed at the spec (required `period`; the
forced fields forbidden on the types that force them) and in both modules
(send the API's own values), so the round trip is lossless with zero
tolerances. Five API calls before the lane found all of it; make them.
Two more of the class, both found by one probe cluster before a scenario
gained the arm: the database `storage_autoscale` create refuses an
`increment_gib` above the size slug's maximum plan storage (`422 storage
autoscale increment 50 must not be greater than maximum plan size 30` on
`db-s-1vcpu-1gb`), and the cluster body's `storage_autoscale` is ALWAYS
null -- the settings live at `GET /v2/databases/{id}/autoscale` (the
provider's Read falls back to it), reading back exactly as sent. And give
every probe `curl` a `--max-time`: a probe loop without one hung a session
for an hour on a stalled connection while the probe cluster kept billing.

**The Uptime API's "gone" is 403, not 404.** `GET /v2/uptime/checks/{id}`
(and its alerts) answer `403 you are not authorized to access this
resource` for any check the account does not own — deleted seconds ago or
never created — while every other DigitalOcean API in the catalog 404s.
The uptime verifier reads 403 as absence, scoped to that API only, and it
is safe because the lane created the very id it probes (a bad token would
have failed DEPLOY). The provider handles only 404, so a check deleted out
of band errors every subsequent plan until removed from state by hand —
recorded in the kind's GUIDE as the customer-facing consequence, and
reported upstream as digitalocean/terraform-provider-digitalocean#1609 after a
first-hand `tofu plan` reproduction at v2.101.1.

**SSH key material is the account-level identity — a fixture and a
scenario must not share a key body.** `POST /v2/account/keys` deduplicates
on the public key (`SSH Key is already in use on your account`), and
`${E2E_RUN_ID}` cannot rescue it because material is not a name. The
SshKey kind ships `e2e/prerequisite.yaml` with a distinct throwaway pair
for its consumers (the autoscale pool), separate from `scenarios/minimal.yaml`;
a new key-bearing fixture generates its own material, never copies.

**A kind's headline promise belongs in its verifier, read from outputs.**
Where a scenario's whole point is a behavior — "destroy relocates members,
never destroys them", "one alert object per row" — the outputs carry the
claim (`resource_urns`, the keyed `alert_ids` map) and an `OutputsVerifier`
asserts it against the API at deploy AND at destroy (dependency fixtures
are torn down only after VERIFY-CLN, so relocated members are still there
to be found). `StringSliceOutput` / `StringMapOutput` beside `StringOutput`
coerce the list and map output shapes with the same numeric care.

**App Platform regions are datacenter GROUPS, not droplet slugs.** The
App API places an app in `nyc`, `ams`, `fra`, `sfo`, `sgp`, `blr`, `tor`,
`lon`, `syd`, `atl`, `ric`, or `mkc` (`GET /v2/apps/regions`; `nyc` covers
nyc1 and nyc3). It ACCEPTS a droplet slug such as `nyc3` and silently
stores `nyc`, so a spec typed with the droplet-region enum passes every
offline gate and then re-plans on every apply on both engines (first
contact, 2026-09-16: all three App scenarios failed the idempotency gate
on `~spec` for exactly this). The App and Function specs now carry their
own `DigitalOceanAppRegion` enum; any future kind that composes
`digitalocean_app` must use it, never `DigitalOceanRegion`.

**App Platform names: one API rule for apps AND components, and apps are
account-unique.** `POST /v2/apps/propose` is a validate-only endpoint
(creates nothing, prices the spec, and reports `app_name_available`) — use
it as the free first probe for any App Platform question. Measured: app
names AND every component name must match `^[a-z][a-z0-9-]{0,30}[a-z0-9]$`
(2–32, letter-first; `9abc`, `Hello_World`, and `web.1` are all rejected
with the field named), and a 43-character name is rejected at 32. Both
kinds validate every name with that pattern, and every App Platform
scenario's `appName` carries `${E2E_RUN_ID}` (the longest is 30 of 32
characters with the engine suffix). A kind that composes a provider
resource carrying its own validated, account-unique name exposes that name
on its spec — the Function kind used to derive it from `metadata.name`,
which no e2e metadata name could satisfy.

**A functions component reads `project.yml` from `source_dir`, and the
sample's is at the repo root.** DigitalOcean's
`sample-functions-nodejs-helloworld` keeps `project.yml` at the root with
the code under `packages/`; its own deploy template uses `source_dir: /`.
Every shipped example pointed at `packages/`, which would have failed the
build minutes into the deploy (the API validates nothing about the
directory). Leave the field unset for a root `project.yml`; both modules
omit it rather than send an empty string. A git-source build reached
ACTIVE in ~80 seconds on both engines; image deploys in 25–50 seconds.

**Alert destinations on `digitalocean_app` are write-only at v2.99.1 — a
provider defect (unchanged through v2.101.1; tracked as
digitalocean/terraform-provider-digitalocean#1606), recorded, never tolerated.** The provider applies email /
Slack destinations through `UpdateAlertDestinations` after the spec is
saved, but `flattenAppAlerts` never reads them back, so a refreshed plan
proposes `+ destinations` on every alert forever, and because any `spec`
diff is an `Apps.Update`, every apply redeploys the app. Measured live on
the Terraform lane (with refresh); Pulumi's no-refresh preview stayed
quiet, which is exactly the asymmetry the idempotency notes above warn
about. Handled as the droplet-backups class: the arm stays modeled and
wired on both engines, the scenarios do not set it, the profile records
the deferral with its unblock condition, and the kind docs tell customers
to set destinations on Pulumi stacks or manage them in the control panel.
Never `ignore_changes` on destinations — they are genuinely mutable. The
same read-back class hits `envs[].secret` (the API returns secrets
encrypted; upstream #869), documented on both kinds.

**A PARITY-EXCEPTION guard is a claim about a specific SDK version — re-verify
every guard on every pin bump.** The App module guarded six arms as Pulumi
SDK gaps at v4.49.0; four of them (`maintenance`, `vpc` as a one-element
`vpcs` list, ingress `authority`, alert `destinations` on app-level and all
component alerts) had closed at the v4.53.0 pin the tree carried for a
month, so Pulumi customers got a hard error for settings Terraform
customers had all along. At the next bump (v4.53.0 → v4.79.1) every one of
the 21 guards then in the tree had closed -- ten on the DOKS cluster, three
on the App, two each on the droplet and load balancer, one each on the node
pool and database cluster -- and two of them still named a pin two bumps
old. Check the SDK's `pulumiTypes.go` and the resource's `*Args` struct on
disk for each guarded field before a lane, wire what closed, and name the
verified version in the guards that remain. And a bridge bump UN-PROVES
every Pulumi lane until it re-runs: the bridge and the provider it embeds
are exactly what changed under every Pulumi module, while the Terraform
lanes prove provider logic the bump never touched. After the bump, re-run
at least one flagship scenario per proven kind on Pulumi, and the full
dual-engine lane (round-trip included) for every scenario that gained a
newly wired arm -- the re-proof of 20 kinds at v4.79.1 ran green first
time on 19 and caught a real class on the 20th (the project below).

**A provider's declared timeout is a knob the module sizes from measured
behavior, never a constant to trust.** `digitalocean_project`'s Delete
relocates members to the default project and then retries the DELETE
through `412 cannot delete a project with resources` -- but only for the
resource's delete timeout, whose provider default is three minutes.
DigitalOcean applies the relocation asynchronously with a lag that varies:
four destroys in one session read the project empty in ~6 s, ~14 s, ~30 s,
and once NOT within 180 s, so that destroy failed with the member already
moved and an empty, free project left behind (a second destroy deletes it
in seconds). The provider's code is identical from v2.67.0 through
v2.101.1; the lag is the API's (reported upstream as
digitalocean/terraform-provider-digitalocean#1608 -- the default is tight and
the resource docs never mention the `timeouts` block). Both modules now carry a ten-minute delete
timeout (Terraform `timeouts { delete = "10m" }`, Pulumi
`CustomTimeouts{Delete: "10m"}` -- the bridge honors it for SDKv2
resources that declare `Timeouts`), and the Terraform round-trip stayed
lossless because a timeouts block is not an imported attribute. When a
lane fails inside a provider's retry loop, read the resource's
`Timeouts` before blaming the module or the API: if the timeout is
declared, sizing it is the module's job.

**An attribute a controller owns after creation must not be in the
configuration, and a fresh resource cannot prove that.** DOKS's
`node_count` on an autoscaled pool is the class: the provider writes the
LIVE count back into `node_count` on every read (whenever the attribute is
in config), its `DiffSuppressFunc` hides the difference only while the
stated count equals the live one, and Update re-sends the stated count --
so a manifest that states `nodeCount: 1` with `autoScale: true` fights the
autoscaler on every apply. Both DOKS kinds were live-proven idempotent with
exactly that shape, because on every earlier lane the autoscaler had not
acted before the gate ran; the first cluster whose addons overflowed one
node scaled to two within minutes and both engines planned `node_count
2 -> 1`. The contract is now the provider's own: an autoscaled pool sends
no count (the spec rejects both together; the pool starts at `min_nodes`).
The harness lesson: when a provider's Read copies a live value into a
configurable attribute, the idempotency gate on a freshly created resource
is blind until the controller moves the value -- read the resource's Read
and `DiffSuppressFunc` for live-value write-backs at pre-flight, and treat
"passed on a fresh resource" as no proof for controller-owned attributes.

**A version-gated addon fails the WHOLE create, honestly.** DigitalOcean
refuses a DOKS cluster create that enables the P2P OCI registry plugin on
a version below 1.36.0-do.2 with a validation 422 naming the floor; nothing
is created and the fixture tears down clean. Probe `GET
/v2/kubernetes/options` for the offered lines and read the API's
per-feature floors before pinning a scenario's version; a scenario that
asserts an addon toggle pins a version where the asserted value DIFFERS
from that version's default (the CoreDNS autoscaler defaults off through
1.35 and on from 1.36), or a module that silently dropped the block would
still read back the default and pass.

**The default project's membership list can name resources that no longer
exist.** `GET /v2/projects/{default}/resources` listed two
`do:loadbalancer:<id>` URNs whose balancers answered 404 -- ghosts of
balancers deleted days earlier. Nothing bills and nothing can be deleted;
the sweep counts real resources from their own endpoints and treats a
membership URN as a claim to verify, never as an orphan.

**Dry-run a pin bump before landing it, and know that the bump is never
one provider's alone.** Copy `go.mod`/`go.sum` aside, `GOWORK=off go get
-modfile=<copy> <sdk>@<version>`, `GOWORK=off go mod tidy -modfile=<copy>`,
then build every package that imports the SDK with `GOWORK=off go build
-modfile=<copy> -o /dev/null <pkg>` -- the live tree's sources against the
new dependency list, nothing in the repo touched. `GOWORK=off` is required:
the repository runs in Go workspace mode and `-modfile` is refused there
(a fallback to a plain `go build` would silently "pass" against the OLD
pin). Skip the tidy and every build fails `missing go.sum entry` for
modules the new core SDK drags in. Discover the build set by grep
(`rg -l "<sdk-import-path>" --type go`), never by counting kinds -- the
shared provider builder under `pkg/iac/pulumi/pulumimodule/provider/`
imports the SDK too. And read the bridge's own `sdk/go.mod` at the target
tag: a provider SDK bump routinely raises the core `pulumi/pulumi/sdk/v3`
shared by every provider's Pulumi module in the repo (v4.79.1 required
v3.259.0 over the tree's v3.256.0, dragging five new indirect modules), so
the real bump runs `make bazel-mod-tidy` and its blast radius is the whole
Pulumi surface, not one catalog directory.

**Never cap a lane's output pipeline.** `go test ... | tee log | rg ... |
head -N` stalls the whole lane when `head` exits: the broken pipe blocks
`go test` on its next write, mid-phase, with the resource still alive (one
App sat ACTIVE for six minutes inside a hung `tofu import` until the lane
was interrupted and the app deleted by hand). Redirect the lane to a file
and grep the file afterwards.

**A write-once secret is proven by USING it, never by reading it back.**
DigitalOcean returns a Spaces key's `secret_key` only in the create
response; no later GET carries it, so an engine that lost it at create has
shipped an unusable key and no existence check could tell. The Spaces key
verifier signs one S3 `ListBuckets` with the captured pair: the S3 plane's
error code classifies the SECRET, not the grant (`InvalidAccessKeyId` /
`SignatureDoesNotMatch` mean the pair is wrong; `AccessDenied` means the
signature was accepted and only the grant scope refused, which still proves
the secret). Measured: a freshly minted pair is accepted within two seconds
of the create response, so the probe is one call, not a poll. Pulumi outputs
reach the verifier decrypted because the runner reads them with
`--show-secrets`. The same key has NO importer upstream, and the
`not_importable_upstream_reason` form was deliberately not used: its
reconcile-apply re-CREATES the resource, which for a key mints a SECOND
access key and orphans the first. The scenario-level
`planton.dev/e2e-import-roundtrip-skip` is the honest form for any
provider-minted credential whose re-create would leak.

**Nested import tolerances are written `block.leaf`, never `block.0.leaf`.**
The round-trip runner prunes declared sub-paths element-wise through the
block LIST (`droplet_template.image` matches `droplet_template[i].image`); a
`.0.` index segment is compared against map keys and never matches, so the
tolerance silently does not fire and the lane fails on the very diff it was
meant to tolerate. And a tolerance that lives only in a catalog row's
`notes:` is prose -- the runner honors `config_only_attributes` and
`write_normalized_attributes` alone. Because the reconcile-apply really
applies tolerated updates, measure what the API does with the re-sent value
before tolerating it (the autoscale pool's image slug re-send was measured
a no-op on DigitalOcean's side -- no member roll, no history event).

**`digitalocean_droplet_autoscale` destroy fails on an upstream waiter
defect (provider v2.100.1 through v2.101.1 and upstream `main`; bridges
v4.53.0 through v4.80.1; tracked as
digitalocean/terraform-provider-digitalocean#1605) -- the kind is NOT
provable at any current pin.** After the dangerous DELETE (godo sets `X-Dangerous: true`; a
bare curl without it is a 400) the API reports the pool `deleting` for
several seconds while it terminates the members, the provider's refresh
returns that status verbatim, and its delete waiter accepts only
`OK` -> `Not Found`, so `unexpected state 'deleting'` fails every destroy
5-7 seconds in (5 of 5 lanes, both engines, both scenarios; the fifth
re-measured on Terraform at v2.101.1 on 2026-09-19 with every earlier
phase green). DigitalOcean completes the deletion anyway: pool and member
droplet both answer a real HTTP 404 (the body reads "autoscale group with
id ... not found") -- within ~10 seconds on four lanes, ~70 seconds on the
fifth, so the deletion's own duration is variable and can approach the
waiter's one-minute timeout. Check a new provider release against the
waiter's source (`Pending`/`Target` in the delete `StateChangeConf` of
`digitalocean/dropletautoscale/resource_droplet_autoscale.go`), never
against its release notes: v2.101.0 and v2.101.1 each shipped an unrelated
change and left the waiter byte-identical, and a bridge bump that embeds
such a release un-proves every Pulumi lane while buying this kind nothing.
Everything before destroy is green on both engines. The lane
consequence: a failed DESTROY skips VERIFY-CLN, the dependency teardown
then deletes the fixture SSH key while the deleting pool's template still
references it, and the NEXT scenario's fixture create of the SAME key
material answers `422 SSH Key is already in use` (an immediate re-create
after a clean delete is accepted in under a second -- the collision is the
deleting pool, not a lag). Run the pool's scenarios one at a time with a
minute between them until the upstream fix lands. Sweep pools, then
droplets, then tags after any pool lane.

**Autoscale pool read-back, measured.** `POST /v2/droplets/autoscale` (the
path is `/autoscale`, not `/autoscale_pools`) with `vpc_uuid` unset stores
the region's DEFAULT VPC and reads it back; `project_id` unset reads back
empty; `image` reads back as the numeric id; `ssh_keys` read back as the
ids sent; a static config reads back only `target_number_instances` (no
cooldown default). The provider's template `vpc_uuid` is Optional but NOT
Computed (the droplet's is Optional+Computed, which is why the Droplet kind
never met this), so both modules resolve the region's default VPC (`data
"digitalocean_vpc" { region }` / `LookupVpc{Region}`) and send it explicitly
-- the manifest stays simple and the refreshed plan is clean. The API
reports the pool `active` at +1s and the first member `active` at ~+33s, so
a pool verifier must assert the members, not the pool status. Member
droplets carry nothing that links them to their pool (name
`<pool-name>-<uuid>-NNN`, the template's tags), so the verifier remembers
the member ids it saw at deploy and probes each at destroy -- the harness's
one stateful verifier, with its promotion trigger in the file comment.

**Spaces bucket listing lags a deleted bucket by a few seconds.** A
`ListBuckets` right after `DeleteBucket` can still show the name; a
`DeleteBucket` retry then answers `NoSuchBucket`. Sweep buckets last and
re-list before calling one orphaned.

**DOKS version slugs rotate; scenarios pin a MINOR prefix.**
`GET /v2/kubernetes/options` lists three creatable minors with ONE patch
slug each, and the patch slugs are retired every few weeks -- a scenario
written with a full slug fails `422` a month later without anyone touching
it (the Kubernetes cluster kind's scenarios shipped `1.33.1-do.3`; by
first contact the offer was `1.34.10-do.5` / `1.35.7-do.5` / `1.36.3-do.5`).
Both engines accept the minor prefix (`"1.35"`), DigitalOcean resolves it
to the current patch, the read-back is the full slug, and both modules
`ignore_changes` the version (the provider ForceNews a config version
lower than live), so the prefix never diffs: idempotency and the blind
import round-trip were both clean with it. Same rule as the database
engine versions: point at the live offer list, date the examples, and never
write a patch slug into a scenario, preset, or doc example.

**A DOKS cluster is gone in seconds; its VPC membership clears in ~2
minutes.** DESTROY finished in 2-10 s on both engines and the cluster
answered 404 at once, but its worker droplets stayed listed in
`GET /v2/vpcs/{id}/members` while DigitalOcean tore them down, so the
fixture VPC's teardown attempt 1/6 failed `409 Can not delete VPC with
members` on every lane and attempt 2 (one minute later) succeeded. Expect
`DEPENDENCIES-DOWN` to take 2-3 minutes after a cluster lane and read the
first 409 as this lag, not as the hours-long ghost class a failed database
create leaves. Size `go test -timeout` for two cluster lifecycles plus the
retry loop (75 minutes per scenario is comfortable); run the cluster
scenarios one at a time.

**When a ghost member holds the fixture VPC's range, MOVE the range.** A
stranded VPC keeps its CIDR as long as DigitalOcean lists the ghost (a
failed database create's `do:dbaas:` member was still listed 29 hours
later), and the next fixture install on the same range fails `422 This
range/size overlaps`. Rename the stranded VPC so the fixture's NAME is free
(done at the time), then move the Vpc install fixture
(`catalog/digitalocean/digitaloceanvpc/e2e/prerequisite.yaml`) to the next
unused /24 in the 10.6x block -- every other e2e VPC in the catalog pins its
own /24, so check them before choosing -- and delete the stranded VPC in a
later sweep once its member list is empty. Never block a lane waiting for
the ghost to clear; the fixture header records the rule.

**DOKS clusters report no control-plane IPv4.** `ipv4_address` read back
empty on both engines on a single-replica 1.35 cluster (not only on HA
clusters, as the field's history suggested); the API server is reachable
only through the endpoint hostname. An empty `ipv4_address` output is the
normal shape, so a verifier must not treat it as unpopulated -- the cluster
verifier asserts it only when claimed, alongside the endpoint, URN, default
pool id, and both subnets.

**A node-pool lane is three lifecycles deep; budget ~12 minutes and run one
scenario at a time.** Every `digitaloceankubernetesnodepool` scenario
deploys the Vpc fixture, then the cluster fixture (the cluster kind's
`minimal` profile, 5-5.5 minutes), then the pool. Measured on all four
lanes: `DEPENDENCIES-UP` 5-5.5 min, pool `DEPLOY` 1.5-2 min (the provider's
create waiter returns only once every node is `running`), pool `DESTROY`
70-80 s (the nodes drain and terminate before the API reports the pool
gone), `DEPENDENCIES-DOWN` ~3.5 min including the fixture VPC's one expected
`409` retry while the cluster's droplets leave the VPC. `-timeout 75m` per
scenario is comfortable; two scenarios in one `go test` would share that
budget and one bad teardown loop would kill the other lane.

**A node pool's members are never outputs -- verify health live instead.**
DOKS replaces pool nodes by design (autoscaling, upgrades, auto-repair), so
the kind exports only `node_pool_id` and `cluster_id`; the direct
`GET /v2/kubernetes/clusters/{cluster_id}/node_pools/{id}` proves both
outputs in one call and the same response carries every node's status,
which the verifier asserts is `running` for every node with at least one
present. Never assert the node COUNT against a configured number -- an
autoscaled pool drifts between its bounds on purpose, and `node_count` is
diff-suppressed against `actual_node_count` on read (measured: the
autoscaling `full` pool round-tripped blind with no plan at all).

**Pool tags read back exactly as sent; only DOKS's own machinery tags are
filtered.** The `full` lane's eight tags (two user tags including a
colon-form `env:e2e`, six Planton identity tags) all read back on both
engines, and the provider's `FilterTags` strips only `k8s:*` and
`terraform:*`. Sweep those four DOKS-created tags (`k8s`, `k8s:<cluster id>`,
`k8s:worker`, `terraform:default-node-pool`) at session end as the cluster
lanes already do; the pool adds none of its own.

**Spaces: a bucket addressed through the WRONG regional endpoint answers
404, not a redirect -- so the verifier proves the region at deploy.**
Measured with the Spaces pair: `HEAD https://ams3.digitaloceanspaces.com/<nyc3
bucket>` is `404`, exactly what a deleted bucket answers. A module that
exported a wrong `region` would therefore pass VERIFY-CLN for a bucket that
still exists. The bucket verifier closes that hole by asserting the `region`
output against `GetBucketLocation` (Spaces returns the region slug as the
LocationConstraint, measured `nyc3`) at VERIFY-RES; only then is the
destroy-side 404 trustworthy. It also asserts `urn` (`do:space:<name>`),
`endpoint`, and `bucket_domain_name` against DigitalOcean's fixed shapes.
The provider's `endpoint` attribute is the bare region HOST
(`nyc3.digitaloceanspaces.com`) -- no scheme, no bucket name -- and the
kind's contract says so; the first verifier draft assumed an `https://`
prefix and failed both Pulumi lanes on that assumption alone, which is what
a wiring assertion is for.

**Bucket satellites round-trip on the bucket's own composite, and exactly
the declared tolerances fire.** The `full` lane re-imported three resources
(`digitalocean_spaces_bucket`, `_cors_configuration`, `_policy`) all as
`{region},{bucket_name}`; the post-import plan proposed one in-place update
on the bucket carrying `force_destroy false -> true` (the importer hardcodes
it) and the write-only `acl`, both declared config-only in
`aa_import/catalog.yaml`, and nothing on CORS, versioning, or lifecycle. The
declared `policy` write-normalization never fired -- the configured JSON
already matched the provider's normalized read-back. A bucket with no
region exported `region: nyc3` (the provider's default) and imported on it.
Buckets create in 6-14 s and answer 404 within a second of a `DESTROY`
that took 3-10 s.

**Database satellite lanes: every scenario pays for its own cluster.** The
runner deploys prerequisites per scenario, so a satellite kind with two
scenarios on two engines is FOUR cluster creates (4m30s-5m45s each,
~$0.02/hour), and a scenario that adds a manifest-path cluster fixture
(the user kind's `mysql-auth`) deploys its two clusters one after the other
(~9m30s-10m of `DEPENDENCIES-UP`). The satellite operations themselves are
2-10 s. Budget `-timeout 60m` per ordinary lane, run ONE scenario per
`go test`, and keep the lane in the FOREGROUND of a shell the tool owns: a
lane started as a backgrounded subshell (`( go test ... ) &`) was reaped
with its parent mid-`DEPENDENCIES-UP`, leaving the fixture cluster alive
with no owner (deleted by hand) -- the same silent-kill class as a capped
output pipeline, from the other side.

**DigitalOcean's auto-created `v1/dbaas/alerts/*` policies appear MINUTES
after a cluster is online, so a sweep right after a lane can find none and
the next find six.** Sweep between lanes for hygiene, but the session-end
sweep is the one that counts; a read replica mints its own three as well.

**The replica endpoint enforces the same combined-tags cap as the cluster
create, honestly.** `POST /v2/databases/{id}/replicas` with six tags
joining to 256 characters answers `422 combined tags cannot exceed 255
characters` and creates nothing (the replica list stays empty, no tag is
minted); 255 passes. The replica kind carries the cluster's twin guard
from that measurement, and both replica scenarios moved to the id-prefix
name shape (`planton-oss-e2e-dodbrep-*`) -- the full kind name joined to
257 exactly like the cluster's did, because the two kind names are the
same length. Measured on the same probe: a `db-s-1vcpu-2gb` replica of a
10 GiB primary with `storage_size_mib: 30720` is accepted and reads back
as sent; the replica reads `forking` at create and `online` in 6-7 min
with no 412 on a six-minute-old primary; it 404s within 4 s of its
delete; its tags outlive it (sweep class).

**A read replica is its own cluster to DigitalOcean, with its own EMPTY
firewall.** The replica's UUID answers `GET /v2/databases/{replica_id}`
directly, does not appear in `GET /v2/databases`, and carries its own
trusted-sources list: a primary with one `ip_addr` rule had a fresh
replica reading `rules: []`, and a rule PUT on the replica's UUID landed
on the replica alone. The firewall and replica kinds both teach a second
`DigitalOceanDatabaseFirewall` per replica with `cluster` pointing at the
replica's `replica_id` (an explicit `valueFrom.kind` overrides the
field's default kind). That composition is measured by API, not yet by a
lane.

**The database firewall accepts IPv4 only.** An IPv6 address and an IPv6
prefix both answer `422 invalid rule with type IP_ADDR because: invalid ip
format`; a bare IPv4 and its `/32` both pass and read back exactly as
written. The firewall `minimal` scenario shipped an IPv6 rule and failed
at DEPLOY on the first lane; the spec's `ipRules` rule is now
`isIp(4) || isIpPrefix(4)` so the class fails at validation. The kind's
destroy contract held live: after `DESTROY` the live rule list is EMPTY
(the verifier asserts that, never a 404), and the bare `{cluster_id}`
import round-trips lossless on both scenarios.

**A database user's `settings` read-back is ENGINE-specific, and the
manifest must say which engine it is on.** The provider stores `settings`
only from the create response and never refreshes it. A PostgreSQL user's
create answers with `settings: {pg_allow_replication: false}`, stored as
one empty settings block, so a PostgreSQL manifest WITHOUT `settings`
failed the idempotency gate on both engines (`-settings`); a MySQL user's
create answers with no settings object at all, so an always-sent empty
block failed the MySQL lane the same way in reverse (`+settings`) -- and
`PUT /v2/databases/{id}/users/{name}` with `settings: {}` on a MySQL
cluster is REFUSED (`422 operation is not supported for this cluster
type`), which would have made every post-import apply error. The modules
cannot infer the engine from a cluster UUID, so the manifest carries the
knowledge: PostgreSQL users declare `settings: {}`, MySQL users leave it
out, Kafka/OpenSearch users declare their ACLs. With that shape both
scenarios pass the gate on both engines; the PostgreSQL round-trip
tolerates exactly the declared config-only `settings` (the re-assert is a
201 no-op on PostgreSQL), the MySQL round-trip is lossless. The API's GET
does return `settings` for PostgreSQL users -- it is the provider's Read
that ignores it, so this is an upstream read-back defect with an
engine-dependent shape, not something a module can hide (reported as
digitalocean/terraform-provider-digitalocean#1610).

**Idempotency-gate diffs on the satellites were all first-contact
read-back classes, none of them module wiring.** Db, connection pool, and
firewall passed the gate on the first green DEPLOY on both engines; their
round-trips were lossless; the pool's omitted `user` reads back stable and
its empty `password` output on the inbound-user shape is the documented
contract.

**Kafka fixtures: read the eligible sizes from the Kafka layouts, not the
generic size list, and remember the schema registry is a plan feature.**
`GET /v2/databases/options` publishes per-engine `layouts` -- Kafka's 3-node
layout starts at `db-s-2vcpu-4gb` (the smallest generic database size,
`db-s-2vcpu-2gb`, is not Kafka-eligible; measured 2026-09-17), and the
version list was `3.9`/`4.2`. A Basic-plan Kafka cluster serves topics but
has NO schema registry: every `/schema-registry` call answers `412 schema
registry is disabled for this cluster`, and asking it to enable the toggle
(`PATCH /v2/databases/{id}/config {"config":{"schema_registry":true}}`)
answers `422 schema registry not supported for current plan`. A General
Purpose cluster (`gd-2vcpu-8gb` x 3 is the smallest) comes with the registry
ENABLED and its config endpoint answering 200. So the topic kind rides a
Basic fixture and the schema kind rides its own General Purpose fixture --
two differently named clusters, which also ends the serialization the two
kinds needed while they shared one name. Each Kafka lane is two cluster
creates (the PostgreSQL registry prerequisite ~5 min plus the Kafka fixture
9.5-12 min) for ~12.5 min of lane; a Basic Kafka fixture is ~$0.22/hour, a
General Purpose one ~$0.30/hour.

**A create that answers `accepted` with no body is a panic in an older
provider -- check which upstream the Pulumi bridge embeds before blaming a
module.** DigitalOcean creates Kafka topics asynchronously and answers
`{"id":"accepted","message":"topic is still provisioning"}` with no topic
object; the topic is readable a moment later (the provider's Create at
v2.99.1+ derives the id from the request and waits until GET succeeds).
Older provider code dereferenced the response's topic and panics
(`resource_database_kafka_topic.go:318`, a nil pointer inside the bridged
provider -- `Bridged provider panic ... method=Create`). The Pulumi bridge
pins its own upstream: pulumi-digitalocean v4.53.0 embeds provider v2.67.0,
so the topic's Pulumi lane could not pass at that pin while the Terraform
lane (floating to v2.101.0) passed clean; the first bridge carrying the fix
is v4.78.1 (= v2.99.1) and v4.79.1 embeds v2.100.1. The definitive map from
a bridge tag to an upstream version is the bridge's `upstream` git
submodule commit at that tag (`gh api
"repos/pulumi/pulumi-digitalocean/contents/upstream?ref=<tag>"`), compared
against the provider's tags -- release notes are a readable second source.
Record such a lane as blocked at the pin -- never as a module defect, never
as a waiver -- and unblock it with the pin bump, not a workaround.

**The Kafka schema registry canonicalizes JSON schemas; the provider stores
that text verbatim; the modules must canonicalize too.** A registered Avro
or JSON Schema reads back with object keys sorted and no whitespace
(`{"fields":[...],"name":"E2eProbe","type":"record"}` for a schema sent as
`{"type":"record","name":...}`), and the provider's Read writes that
canonical text into state, so a manifest in any other key order re-plans a
REPLACE on every refreshed Terraform plan (every argument is create-only).
Both modules render JSON-typed schemas through their JSON encoders
(`jsonencode(jsondecode(...))` / `encoding/json`), which produce the same
sorted-key compact form -- the scenario's schema is deliberately written in
human key order and Terraform's refreshed idempotency plan read "No
changes". Protobuf schemas are text: the registry reformats them (a blank
line after the `syntax` line) and nothing module-side can absorb that -- a
recorded provider caveat. Registering a subject whose definition the
registry already holds answers 201 with the SAME schema id and version, so
the `not_importable_upstream_reason` form (skip the import, let the
reconcile-apply re-register) is safe for this type where it was not for
the Spaces key.

**The v6 reservation's read-after-create can 404 for a moment, and the
provider treats that as "gone" -- the harness's eventual-consistency retry
then creates ANOTHER one.** Terraform reports `Provider produced
inconsistent result after apply: root object was present, but now absent`
on `digitalocean_reserved_ipv6`; the reservation exists but is not in
state, and each retried apply reserves a fresh address (one lane: three
consecutive failures ~7 s apart, then success, three orphaned IPv6
addresses swept by hand). Not reproducible by API alone (four creates, six
immediate GETs each, all 200) -- an intermittent index lag. After any lane
that logged that error, list `GET /v2/reserved_ipv6` before calling the
sweep clean; the runner's retry is what passes the lane, and it is also what
leaks. The v4 reservation has the same Create shape and never failed here.
Tracked upstream as digitalocean/terraform-provider-digitalocean#1607; upstream PR
#1600 adds the readability wait to the v4 resource only, so watch both.
The v6 assignment DOES round-trip blind (`{ip},{droplet_id}` -- the importer
parses the pair and mints its own id), so an assignment's synthetic
timestamped id is not, by itself, a reason to exclude a type from the
round-trip.

**Apply-time status outputs came off two more kinds at proof time.** The
topic's `state` and the peering's `status` were retired via `reserved`
before their first lane (the autoscale pool's `status` precedent): a status
captured at apply time can only ever read "active"/"ACTIVE" and goes stale
the moment the cloud moves the resource, and both verifiers already read
live status. A queued kind that still exports one is a pre-flight fix, not a
lane finding.

**Peering names are unique per team and a delete passes through DELETING
before the name is free** -- the peering scenario's name carries
`${E2E_RUN_ID}` for the same reason cluster and balancer names do. A
dual-fixture-of-one-kind scenario (the registry prerequisite's VPC plus a
scenario-declared second VPC) deploys in the expected order and resolves
both references by name; nothing in the runner needed to change.

**The same lane command can be launched twice by the tooling -- read the log
for TWO `=== RUN` headers before trusting a PASS.** A duplicated launch of
the peering lane interleaved two runs in one log: the second run's fixture
VPC collided with the first's (`422 a VPC with the same name already
exists`) and failed at DEPENDENCIES-UP while the first passed every phase.
When a log shows interleaved runs, re-run the lane alone into a fresh log;
never cite the interleaved one.

## Build Tag Isolation

All E2E test files use `//go:build e2e`. This means:

- `go test ./...` and `make test` never trigger E2E tests
- `go build ./...` never compiles E2E test binaries
- You must pass `-tags=e2e` explicitly to run them

The framework packages under `e2e/framework/` have **no** build tag -- they are
ordinary Go libraries that get compiled normally. Only the test files that
create real infrastructure are gated.

## How Verification Works

The framework does not hardcode resource names. Instead, it parses each test
manifest at runtime to extract the resource name, namespace, and kind, then
builds the appropriate verification dynamically. This means adding a new test
scenario is as simple as dropping a YAML file into the kind's
`e2e/scenarios/` folder -- no Go code changes needed.

### Projection kinds: every field reads back

A projection kind (its spec mirrors one custom resource) is only proven when
every field its scenario sets is on the live object, because an API server
silently prunes a key its definition does not serve.
`proveProjectionReadback` (`catalog/kubernetes/aa_e2e/verify/projectionreadback.go`)
renders the scenario through the projection both engines apply and requires
the rendered spec to be CONTAINED in the live spec, value for value, with the
declared labels and annotations on the object. Containment rather than
equality: the server writes its definition's defaults into the stored object
(a custom resource embedding a pod carries many, inside list items), and an
exact comparison would need a hand-kept copy of upstream's defaults. Kinds
whose stored spec carries only a short, fixed default list (the
ServiceMonitor and PodMonitor) compare exactly, defaults applied. Every
projection lane runs the read-back first, then its behavioral proof.

The same rendering is checked offline for every kind with a pinned
definition: `TestProjection_RenderedExamplesValidateAgainstServedSchema`
(`pkg/kubernetes/manifestprojection`) runs each scenario and `e2e/manifest.yaml`
through the API server's own pruning and validation code, so a lane never
discovers a pruned key or a value in the wrong form for the first time.

A family of resources whose operator is a catalog kind ships the operator's
`e2e/prerequisite.yaml` tuned for them. The agent-sandbox controller's turns
the extensions on (templates, warm pools and claims need them), keeps no
definitions (the controller's own lanes need the names free), and raises the
warm-candidate wait so a claim applied moments after its pool fixture binds a
ready member deterministically instead of racing the cold path.

## Adding a New Test Scenario

1. Create a YAML manifest in `{kind}/e2e/scenarios/` with a descriptive
   filename
2. Use a unique `metadata.name` (and unique namespace if the kind creates
   one) to avoid collisions with other scenarios
3. Run `make e2e-test-kind kind={KindName}` to verify it works
4. That's it -- the framework discovers and runs it automatically

## Adding a New Kind

1. Create the IaC modules (`iac/pulumi/`, `iac/tf/`)
2. Create `e2e/profile.yaml` with the kind's E2E profile
3. Create at least `e2e/scenarios/minimal.yaml` with a minimal test manifest
4. If the kind needs other resources installed first, declare them as
   `prerequisites` on the kind in `catalog_kind.proto` (the harness
   installs them automatically -- see "Kind Dependencies").
5. Add a `Test{KindName}_{Provisioner}` function in the appropriate test
   file (e.g., `kubernetes_test.go`), and -- if the kind name does not
   PascalCase trivially -- a `toPascalCase` entry in
   `pkg/e2e/profile/discover.go` so the CI matrix regex matches it
6. The CI workflow picks up the new kind automatically from the profile

> **A kind with scenarios, a verifier, and a `pending_proof` profile is still unrunnable without step 5.** Shipping `e2e/scenarios/`, a registered verifier, and an import map is not enough: `go test -run 'Test{Kind}_...'` matches zero tests until the two `Test{Kind}_{Pulumi,Terraform}` wrappers exist in the provider's `e2e/{provider}/{provider}_test.go`. First caught on a kind whose only live exercise for weeks was as a chained VIP fixture; caught again on a wave-closing kind that shipped the full offline bar (scenarios, verifier, profile) and omitted only the two wrappers -- `discover` listed it `pending_proof` while no `-run` filter could ever start a lane. A BUILD.bazel `srcs` miss on a new verifier file is the sibling class (gazelle-managed -- run `make gazelle`, never hand-edit). The cheap structural fix is an offline gate that diffs each provider's tier-1 profiles against its test-entry list the same way `TestCatalogFixtureIntegrity` guards prerequisite chains; that spans every provider harness, so it is a framework proposal, not a mid-proof edit. Until it exists, the authoring checklist's step 5 is load-bearing: grep the test file for the kind name before enqueueing.
>
> A prerequisite-only kind still needs steps 3 and 5 to be provable. A kind consumed by other kinds' chains gets deployed and verified as a FIXTURE (its `prerequisite.yaml` + registered verifier), which makes it easy to believe it is covered -- but fixture duty proves another kind's lane, not this one's. Scenario discovery reads ONLY `e2e/scenarios/` (`DiscoverTestScenarios` returns nil when the directory is absent, and the runner then skips), and the canonical `e2e/manifest.yaml` is a documented example and offline-plan fixture that never runs live.

## Adding a New Provider

1. Create `catalog/{provider}/aa_e2e/` with harness, verify
   files, and `profile.yaml`
2. Implement the `provider.Harness` interface (Setup, Teardown, VerifyDeployed,
   VerifyDestroyed)
3. Add a test entry point in `e2e/` that creates the harness and discovers
   scenarios for that provider
4. Add Makefile targets
5. Create `.github/workflows/e2e-{provider}.yaml` with the appropriate trigger
   schedule and credential configuration

### Real-cloud harness Setup: validate credentials and export preconditions

For a real-cloud provider (`test_substrate: real_cloud`), the framework builds
every IaC input with a **nil provider config**, so the IaC modules resolve
credentials from the SDK's ambient chain (a keyless CLI/SSO login locally, OIDC
federation in CI) rather than from a stored secret. The harness `Setup` therefore
owns two responsibilities beyond wiring verifiers:

- **Fail fast on credentials.** Probe the ambient chain with a zero-permission,
  side-effect-free identity call (e.g. AWS `sts:GetCallerIdentity`; Azure: acquire
  a management token) so a missing/expired login is reported before any deploy.
- **Export the environment preconditions both engines need.** The Terraform path's
  provider block is empty and the Pulumi builders leave unset args to env-var
  fallbacks, so any value the provider cannot infer must be exported into the
  process environment (the Pulumi runner inherits `os.Environ()`; the Terraform
  path layers extracted vars on top of it). Two categories recur:
  - *Identity/scope the provider cannot infer* — e.g. Azure `azurerm` v4 no longer
    infers the subscription, so the harness must export `ARM_SUBSCRIPTION_ID`.
  - *Test-environment behavior that differs from production defaults* — e.g. the
    Azure providers auto-register a broad set of resource providers at init and
    fire the registrations concurrently, which returns HTTP 409 on a subscription
    whose providers are not yet registered. Resource-provider registration is a
    one-time subscription bootstrap, orthogonal to whether a module creates its
    resource correctly (the contract E2E validates), so the harness opts out for
    the ephemeral run via `ARM_SKIP_PROVIDER_REGISTRATION=true`. Keep such opt-outs
    scoped to the harness and documented, so the test stays honest about what it
    proves.
  - *Because of that opt-out, a kind whose ARM namespace has never been used on
    the subscription fails its FIRST live run with a 409
    `MissingSubscriptionRegistration`* (e.g. `Microsoft.App` before the first
    Container Apps run). The fix is the same one-time subscription bootstrap the
    opt-out defers: `az provider register --namespace <ns>` (registration takes
    a minute or two; poll `az provider show -n <ns>` until `Registered`), then
    re-run. Expect this once per new resource-provider family, never per kind.

### Authoring verifiers and prerequisite fixtures

- **Never call `ctx.Export` inside an `ApplyT` callback in a Pulumi module.**
  Apply callbacks run on output-resolution goroutines, and the exports map
  they write is the same map the SDK's end-of-program output
  marshaling reads — a data race that kills the whole program with
  `fatal error: concurrent map read and map write`, timing-dependent and
  therefore FLAKY (first hit: the subnetwork module's per-index
  secondary-range exports crashed one chain deploy and passed the next,
  identical code). A module that needs per-element export keys derives each
  key's index space from the spec (known before the program returns) and
  registers every export synchronously with a value DERIVED via `ApplyT`
  (`ctx.Export(key, out.ApplyT(...))` is safe — it is the export
  registration itself that must stay on the program goroutine). When a
  fixture deploy dies this way mid-chain, the created provider resource
  usually IS recorded in the run-scoped stack state, so the next scenario's
  `up --refresh` adopts it — but the failed scenario's own teardown can
  strand it against the chain's parent (a VPC refusing deletion while the
  crashed subnet exists) until a later scenario's teardown sweeps both.
- **Never name a verifier (or any production `.go` file) with a `_test.go`
  suffix.** Go treats every file ending in `_test.go` as a test file and
  excludes it from the normal package build, so a verifier in, say,
  `foo_web_test.go` compiles fine under `go test` but is INVISIBLE to
  `go build` — the registration in `verifier.go` then fails with a
  bewildering "undefined: fooVerifier" even though the type is plainly
  defined. Name such files to avoid the suffix (e.g.
  `application_insights_standard_webtest.go`, not `..._web_test.go`).
- **Every kind that appears in another kind's `kind_meta.prerequisites` needs its
  own verifier registered in the provider harness** — the dependency deployer
  verifies each fixture right after installing it, so a missing verifier fails the
  composed scenario at DEPENDENCIES-UP with "no verifier registered", not at the
  kind under test. Wiring a new composed kind therefore means wiring
  verifiers for its whole prerequisite chain (plus a `prerequisite.yaml` or minimal
  scenario for each prerequisite).
- **Prefer a GET-by-ID existence probe over a HEAD unless the service is known to
  support HEAD.** ARM's generic `CheckExistenceByID` (HEAD) is not implemented by
  every resource provider — e.g. `Microsoft.ManagedIdentity` answers HEAD with
  405 Method Not Allowed while GET works fine. A GET with the typed 404 as the
  absence signal works everywhere; treat every non-404 failure as a real error so
  auth/network problems never masquerade as "absent".
- **Data-plane resources need a data-plane grant AND sometimes a data-plane
  verifier.** Some resources live behind a service's own endpoint rather than the
  control plane (e.g. Azure Key Vault keys/certificates behind
  `{vault}.vault.azure.net`): the deploying credential needs an explicit
  data-plane authorization even when it owns the subscription. Grant it once at
  the subscription scope as an idempotent harness-Setup bootstrap rather than
  per-ephemeral-resource — data-plane RBAC takes minutes to propagate, so a
  per-run grant makes every scenario race its own authorization. For
  verification, check whether the control plane exposes a read proxy first
  (Azure vault KEYS have one; CERTIFICATES do not) and fall back to the service's
  data-plane SDK only when it does not.
- **Some services access customer resources with the PROVIDER'S OWN service
  principal, which needs its own bootstrap.** E.g. Azure Front Door reads
  customer Key Vaults for bring-your-own TLS certificates as the
  `Microsoft.AzureFrontDoor-Cdn` enterprise application (a well-known,
  tenant-invariant app id) — NOT as the deploying credential. Two one-time
  steps, both idempotent harness-Setup bootstraps in the same class as the
  test-principal grant above: (1) the principal may not exist in a fresh
  tenant until instantiated (`az ad sp create --id <well-known-app-id>`;
  resolve with `az ad sp show` first — create fails when it already exists),
  and (2) it needs the read role granted at the subscription scope
  (`--assignee-principal-type ServicePrincipal`). Without both, the dependent
  resource's create fails with an access-denied error naming the vault, which
  looks like a module defect but is tenant bootstrap.
- **Azure auto-creates `NetworkWatcherRG` the first time a virtual network
  exists in a region** -- it appears mid-run without any manifest creating it
  and survives every teardown (it is subscription furniture, not a test
  orphan). The zero-orphan sweep should recognize it, and deleting it at
  session end is safe and keeps the zero-resource-group baseline exact:
  Azure recreates it on demand the next time a VNet appears.
- **Soft-delete/retention services add an orphan class the resource list does not
  show.** A destroyed Azure Key Vault lingers soft-deleted (its globally unique
  name stays reserved) unless purged; both IaC engines purge on destroy by
  default, but an interrupted run can strand one. The zero-orphan sweep for such
  services must check the recycle bin too (`az keyvault list-deleted`), and
  scenarios should keep purge protection OFF so teardown can actually purge.
  Expect destroys to be slow (a vault purge runs ~10 minutes) and size test
  timeouts accordingly.
- **ML workspaces are the same soft-delete class, with two extra twists.**
  Destroy is a soft delete (the name stays reserved) unless the provider
  features flag `machine_learning.purge_soft_deleted_workspace_on_destroy`
  is on -- the provider default is OFF (unlike Key Vault, which defaults
  ON). Both Planton workspace modules enable the flag (Terraform in the
  kind's `provider.tf`; Pulumi via `pulumiazureprovider.GetWithFeatures`).
  There is no CLI or REST listing of ML ghosts (`az ml workspace list`
  has no `--archived` / soft-delete flag; Resource Graph indexes active
  resources only). The portal's Azure Machine Learning "Recently deleted"
  view is the one listing surface. Dual-engine lanes with a fixed name
  prove the purge: the second engine recreates the same name after the
  first engine's destroy. An interrupted run can still strand a ghost;
  purge it with `az ml workspace delete --name … --resource-group … --yes --permanently-delete`.
  First `az ml` on a machine without the `ml` extension hangs forever on
  a dynamic-install prompt no non-interactive shell can answer -- install
  it explicitly (`az extension add --name ml`) before any sweep.
  The class covers the whole workspace FAMILY: AI Foundry hubs and
  projects are ML workspaces at ARM (kind "Hub" / "Project") and ghost
  the same way. The hub resource honors the purge features flag (the
  hub module enables it, dual-engine fixed-name recreate proven); the
  PROJECT resource has NO purge seam -- its delete never consults the
  flag, so setting it in a project module is a silent no-op. Measured
  live: a project ghost does not block recreating the same name (the
  hub's purge sweeps its children's ghosts); a stranded standalone
  project ghost, should one ever surface, is a portal-only purge.
- **Recovery Services protected-item deletes are asynchronous BEYOND the
  engine's poller, and can silently never land.** Measured live (session 055,
  VM protection): after a `pulumi destroy` the provider reported successful,
  ARM reads kept answering 200 on the item for minutes (a smoke item has ZERO
  recovery points, so a landed delete removes it outright -- the 14-day
  soft-delete ghost class only applies to items WITH recovery points). One
  run went further: the provider's DeleteThenPoll returned success while the
  vault ran NO DeleteBackupData job at all -- the item survived ACTIVE, still
  policy-attached, indefinitely. A surviving active item then wedges the whole
  teardown chain: the policy delete fails `BMSUserErrorPolicyObjectInUse`, the
  vault delete fails `BMSUserErrorVaultDeletionNotAllowed`, and the resource
  group destroy hangs until the test binary's timeout panics (eating the
  stage summary). The absence bar these verifiers use: a bounded poll (10
  min) where 404 is absent, a 200 with
  `properties.isScheduledForDeferredDelete: true` is ALSO absent (the azurerm
  provider's own ghost bar), and an item still active at the deadline fails
  honestly. Manual recovery for the dropped-delete flake:
  `az backup protection disable --delete-backup-data true --yes` with
  FRIENDLY names (`--container-name <vm-name> --item-name <vm-name>` -- the
  full semicolon container ID fails `BMSUserErrorContainerNameIncorrectFormat`
  from the CLI) lands in seconds, then vault and RG delete normally. The
  orphan sweep owns the recycle-bin listing (`az backup item list
  --backup-management-type AzureIaaSVM` on any surviving vault); the modules
  deliberately leave the provider's `recover_soft_deleted_backup_protected_vm`
  feature off (silently adopting ghost recovery points is not smoke-lane
  behavior). The FILE-SHARE sibling measured the same read-lag class
  (session 056: VERIFY-CLN saw a 200 seconds after a clean destroy; the item
  cleared before the registration's unregister, which succeeded) -- both
  protected-item verifiers now share the bounded-poll absence bar.
- **A registered storage account's DoNotDelete lock blocks deleting its
  SHARES, and prerequisite ORDER is the fix.** Azure Backup locks a storage
  account while it is registered with a vault (AzureBackupContainerStorageAccount);
  the lock's scope covers children, so deleting ANY file share in the account
  -- protected or not -- fails `ScopeLocked` naming the account. Measured
  live (session 056): the protected-file-share lane's teardown deleted the
  share fixture BEFORE unregistering (destroy reverses deploy order, and the
  registration was listed first in the kind's registry prerequisites) and
  409-looped for 11 minutes. The fix is the prerequisite ORDER on
  `AzureBackupProtectedFileShare` -- the share lists BEFORE the registration,
  so teardown unregisters first (lock released), then deletes the share; the
  reorder is commented in `catalog_kind.proto` as load-bearing. The
  general rule: when a prerequisite kind LOCKS another prerequisite's
  resources while alive (registrations, guards, attachments), the locking
  kind must list LAST among its siblings so it dies first.
- **A workspace managed VNet (approved-outbound + provision-on-creation)
  is a new medium-slow AND fragile class.** Create of the workspace object
  is ~1 min; adding the managed VNet plus a private-endpoint outbound
  rule stretches create to ~20 min and then destroy 409-loops
  (`privateEndpointConnectionProxies/validate` failing, workspace delete
  returning `InternalServerError` / 409) for 40+ minutes without the
  workspace ever leaving `Succeeded`. Even without the PE rule, ARM can
  roll the workspace back mid-create (`Bad request to get identity
  secret: The workspace identity has been deleted`). The smoke lane
  therefore proves the workspace OBJECT on the default network; the
  managed-network arm stays offline-proven. Size timeouts at 90 min if
  you re-open that arm, and do not debug a 409-loop as a module defect.
- **Application Insights leaves an "Application Insights Smart Detection"
  action group in the resource group after the Insights component is
  deleted.** The Azure provider's default
  `prevent_deletion_if_contains_resources = true` then refuses to delete
  the group. Planton's Azure resource-group modules flip that flag off
  so destroy means ARM-delete the group (the same contract as
  `az group delete`). Do not "fix" this by deleting the action group
  from a sweep script and leaving the flag on -- the next Insights
  fixture will plant it again.
- **Some ARM resources have no true delete — destroy flips a state field and the
  object stays GETtable, so verify-absent must be STATE-AWARE, not 404-based.**
  An Azure Storage encryption scope is the canonical case: "delete" PATCHes
  `properties.state` to `Disabled`, a GET keeps answering 200, and the name stays
  reserved inside its parent (recreating the same name re-enables it). A plain
  GET-with-typed-404 probe reports such a resource as still-existing after a
  clean destroy and fails the run spuriously. Check the provider's own Read/Delete
  source for state-flip semantics when writing a verifier: if delete is a
  soft-disable, the verifier must read the state field and treat the disabled
  value as absent (mirroring the provider's own removed-from-state behavior),
  and verify-exists should require the ENABLED state, not mere presence. No
  recycle-bin sweep exists for this class — the object intentionally persists;
  parent teardown is what actually removes it.
- **A sibling of the state-flip class: some association resources have NO ARM
  object at all — their state lives in a property of the resources they
  associate.** An Azure Managed Redis geo-replication group is the canonical
  case: creating it links existing databases (no new ARM object; the resource ID
  is just the managing cluster's ID) and destroying it unlinks them (nothing is
  deleted, so a 404 probe can NEVER pass verify-absent — and verify-exists
  against the resource ID would pass even when the association never took
  effect). The verifier must GET the carrying resource and read the association
  property (here `properties.geoReplication.linkedDatabases` on the managing
  default database): verify-exists requires the association to be genuinely
  established, verify-absent requires it collapsed. Read the provider's Read
  source to find which resource carries the property.
- **Never let sequential scenarios destroy and recreate the same globally unique
  parent name.** When a kind's registry prerequisite chain deploys a fixture
  whose name is globally unique (an Azure SQL logical server, a Key Vault),
  every scenario of a multi-scenario kind tears the fixture down and the
  next scenario recreates it — and Azure can hold the just-deleted name long
  enough that the recreate hangs indefinitely (a `Microsoft.Sql/servers` create
  stuck 20+ minutes with no write in the activity log). Give each scenario its
  own uniquely named parent instead: declare the parent through the
  `e2e-prerequisites` annotation with a scenario-local manifest (kept
  OUTSIDE `e2e/scenarios/`, which the discoverer treats as test cases), and
  drop the registry prerequisite if it would force the shared fixture chain in
  anyway. Registry prerequisites are for parents a kind cannot exist without
  AND that are safe to recreate per scenario. The post-delete name hold is
  SERVICE-SPECIFIC: SQL logical servers hold the name after the delete
  returns, while Azure Cache for Redis frees the name the moment its (slow,
  several-minute) delete completes — same-name recreates across sequential
  engine runs verified live. Scenario-local parents are still the right shape
  for very expensive fixtures regardless of name-hold behavior: a Redis cache
  runs 15-40 minutes per creation, and a scenario that owns its parent never
  serializes against another scenario recreating a shared one.
- **The tfvars wire format drops zero-valued proto fields — TF object attributes
  where zero is meaningful must be `optional()` with the zero default.**
  `ProtoToTFVars()` serializes from protojson, which omits scalar zeros
  (proto3 implicit presence). A required attribute like
  `per_database_settings.min_capacity = number` then fails
  `terraform apply` with "attribute is required" whenever the manifest
  legitimately sets `0`. Declare such attributes
  `optional(number, 0)` so the dropped zero round-trips.

## Architecture

```
e2e/
  e2e_test.go             -- TestMain: shared infrastructure lifecycle
  kubernetes_test.go      -- Kubernetes test entry points (per-kind)
  framework/
    runner/               -- 6-phase lifecycle engine, Pulumi/Terraform execution
    provider/             -- Harness interface definition
    discovery/            -- Filesystem scanner for kinds and scenarios
    reporter/             -- JSON + Markdown report generation

pkg/e2e/profile/          -- E2E profile loader and discovery
  loader.go               -- YAML→proto loading for provider and kind profiles
  discover.go             -- Profile scanning, filtering, GitHub matrix generation
  paths.go                -- Well-known filesystem paths

qa/      -- Proto schema for E2E profiles (KRM-style)
  shared/                 -- Shared enums (CostClass)
  providere2eprofile/v1/  -- ProviderE2EProfile KRM API
  catalogkinde2eprofile/v1/ -- CatalogKindE2EProfile KRM API
```

The framework is engine-agnostic. The runner supports both Pulumi and Terraform
execution paths. Each kind test runs through the same lifecycle regardless
of which engine is used.
