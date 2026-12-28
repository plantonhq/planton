# importmap — import-ID recipes, loaded and resolved

State import needs two pieces of knowledge per resource: **which address**
the engine tracks it under, and **which identifier** the provider imports it
by. Addresses are never authored — the engine enumerates them per spec at
import time (a read-only preview lists them), which handles
module-constructed names, repeated (`for_each`/`count`) resources, and
conditional resources by construction. Only the identifier knowledge is
authored, in two tiers:

| Tier | Kind | Location | Owns |
|------|------|----------|------|
| Provider | `ProviderImportCatalog` | `catalog/{provider}/aa_import/catalog.yaml` | Import-ID **format** per resource type (`"{bucket}"`, `"{vpc_id}"`) — or, for types whose upstream provider ships no importer, the recorded `not_importable_upstream_reason` — plus `config_only_attributes`, attributes that exist only in IaC configuration and can never round-trip through import |
| Kind | `CatalogKindImportMap` | `{kind}/v1/iac/import-map.yaml` | The **value source** per `{placeholder}`: metadata.name (optionally with a literal suffix or prefix, for convention-named satellites like `<name>-hpa` and provider-composed IDs like `table/<name>`), a spec field, an output, a pasted ARN's part, the enumerated address's instance key, or a module-hardcoded literal (a typed-CR module's apiVersion/kind) — with "where to find this" guidance for anything only the user can supply |

An id_format has two optionality forms, with deliberately different literal
handling: `{name?}` renders as the empty string when unresolved and KEEPS its
surrounding literal delimiters (the DynamoDB `index:{index_name?}/` shape),
while a bracketed segment group like `[//{namespace}]` disappears WHOLESALE —
delimiters included — when its placeholder does not resolve. The group form
exists for composed IDs whose provider rejects a trailing delimiter:
`kubectl_manifest` imports namespaced CRs as
`apiVersion//kind//name//namespace` and cluster-scoped CRs as the 3-part
`apiVersion//kind//name`, never with a trailing `//`.

When a module declares SEVERAL resources of one type whose ID placeholders
carry different values (a control-plane module installing multiple Helm
releases — each release's `{release_name}` is a different constant), a value
declaration can be scoped to one Terraform logical resource name via
`tofu_resource_name`. At resolve time the declaration scoped to the address's
logical name wins; addresses without a scoped declaration fall back to the
unscoped declaration of the same placeholder. The offline conformance guard
rejects a scope that names no real module resource (a typo'd scope would
otherwise silently fall back and import the wrong resource).

A module that applies a MULTI-GVK manifest bundle through one `for_each`
resource (a release-manifest operator install) keys its instances by each
document's own composed identity — `apiVersion//kind//name[//namespace]` —
and derives every composed-ID placeholder from a segment of the key itself
via `from_address_key_segment` (0-based, `//`-delimited; an index past the
key's segment count resolves empty, so the namespace group drops for
cluster-scoped documents). Per-document literals cannot serve there: the
bundle spans many apiVersion/kind pairs. Single-GVK typed-CR modules keep
their literal declarations — the segment arm exists for the bundle class.

A keyed satellite whose import ID is CLOUD-GENERATED — the instance key is
config-time identity but the ID is assigned at creation (a VPC secondary
CIDR's `vpc-cidr-assoc-...` association id keyed by the CIDR, a KMS grant's
generated grant id keyed by list position) — derives via
`from_output_keyed_by_address`: the module exports a map output keyed
by the SAME key as the resource's `for_each` instances, and the enumerated
address selects the entry (the flattened `<output>.<address key>` lookup).
`from_address_key` cannot serve these (the key is not the ID), and a plain
`from_output` cannot either (one static key cannot vary per
instance). The offline guard requires the named output field to exist on
the kind's Outputs AND be a map; keep a `where_to_find` paste fallback
for fresh adoption, where no prior deploy's outputs exist. The offline
guard refuses a value without one (`ValidateAdoptable`).

An import ID that IS secret material — the canonical case is a
`random_password` resource, whose provider import ID is the password value
itself — derives through `from_cluster_secret_key`: the module materialized
the value into a convention-named Kubernetes Secret
(`<metadata.name><name_suffix>`, the `from_metadata_name_suffix` naming
convention), and a cluster-connected resolving context reads the declared
key from it — exactly the recipe the row's `where_to_find` gives a human.
It is read in an adoption as well (`ForAdoption` clears only Planton's
recorded outputs), because the importer reads the cluster the resource runs
in, as the `where_to_find` would. Secret material is never asked of a person:
`PlanImport` drops a typed value for a Secret-derived name, and a row whose
Secret can't be read says why. The resolved value feeds the import operation
and is never logged or persisted.

Both are proto-backed KRM documents (`iac.planton.dev/v1`, protos under
`iac/`), parsed through `pkg/protobufyaml` like the E2E
profiles.

## One loop resolves every import

`PlanImport` is the one place import IDs are worked out. A platform's import
plan and its import, and the catalog's live round trip that proves each
recipe, all run it, so a proven recipe vouches for the code a person's import
runs. It takes a kind's `CatalogKindImportRecipe` (the map joined with the
provider rows for its module's types, `NewRecipe`; the catalog bundle ships
one per kind under `importrecipes/`), the rows an engine plans to create
(`TofuRow` for an OpenTofu address; a Pulumi caller passes the type token and
name it reads from the URN) and one `ResolveContext`, and answers each row in
one of six states:

| State | Meaning |
|---|---|
| `RowImports` | Every required value resolved; `ID` is the import ID, `Hidden` when built from secret material (never display, log or record it) |
| `RowNeedsValues` | Values a person reads in their cloud are missing; `Plan.ValueRequests` names each once, with its `where_to_find` and whether an ARN fills it |
| `RowRecreated` | The provider ships no importer and its create converges (`not_importable_upstream_reason`); the first deploy writes it again in place |
| `RowGivesID` | No recipe answers the row (no row for its type); it imports only by an ID given for its address |
| `RowSecretUnreadable` | Its ID is built from a cluster Secret that couldn't be read (`Reason` in words, the cluster's own words in `Detail`; a reader wraps `ErrSecretNotFound` for "isn't there"); secret material is never typed, so it waits for the Secret |
| `RowCannotBeAdopted` | No importer and the cloud assigns the ID (`cloud_assigns_id`): re-creating it would make a second one, so the import must not go ahead (`Plan.Ready` is false) |

`TofuRow` skips data sources, module-nested addresses and OpenTofu trackers
(`terraform_data`), which an import creates on its own. `ArnParts` reads a
pasted ARN into the parts `from_arn_part` names.

## Correctness is machine-proven, never review-trusted

- **Offline** (`conformance_test.go`, runs in `make test`): every resource
  type a mapped kind's OpenTofu module declares has an id_format;
  every placeholder those formats reference is declared by the kind
  map; `from_spec_field` paths resolve to scalar leaves on the kind's spec
  proto; `from_output` keys are real Outputs fields.
- **Live** (the E2E `IMPORT-RT` phase, opt-in via
  `PLANTON_E2E_IMPORT_ROUNDTRIP=1`): deploy the fixture, set its state
  aside, re-import every resource *blind* through these recipes, and
  require the follow-up plan to propose no real change — in-place updates
  are tolerated only for declared `config_only_attributes`. One
  framework-owned pruning happens before declarations apply: attributes the
  plan itself marks WHOLLY unknown post-apply (`after_unknown` literal true —
  plugin-framework providers recompute `id`/`metadata`-class computed
  attributes on every in-place update) are never treated as drift; partially
  unknown objects and all known drift stay under the oracle
  (e.g. `aws_s3_bucket.force_destroy`, engine delete behavior with no
  cloud-side existence) and `write_normalized_attributes`. A tolerance may
  be a dotted sub-path (`"spec.update_strategy"`) when a provider's importer
  fails to read back one nested block — the oracle then prunes exactly that
  sub-path from both plan sides and requires the remainder identical, so
  sibling drift still fails. The destroy that follows runs through the
  re-imported state, proving it fully owns the resources.

A resource type whose upstream provider ships NO importer at the pinned
version declares `not_importable_upstream_reason` in the provider catalog
instead of an `id_format` (mutually exclusive; the conformance guard
enforces exactly one). The canonical case is
`aws_appautoscaling_scheduled_action`: its target and policy siblings both
carry an import handler, the scheduled action does not. The round-trip
skips these addresses at import and proves the ADOPTER'S contract for them
instead — the post-import plan proposes re-creating exactly those
resources, and the reconcile-apply executes it. That is honest only when
the type's create path CONVERGES on an existing provider resource (an
upsert-style Put, as PutScheduledAction is); a type whose create would
conflict with its own survivor needs different treatment, and the live
lane is what verifies the convergence.

A module's own `terraform_data` tracker is recorded the same way, although
OpenTofu can import one: an imported tracker gets its id and never its
input, so the first apply after import would see the tracked values change
and replace the object the tracker guards. Left out of the import, it is
created on that first apply and the object is untouched. The Stripe catalog
records it for the payment link's line-item tracker, which forces a
replacement when a line item's price or quantity changes (changes the
provider accepts and can't send).

A kind map may additionally declare `import_normalized` entries — the
narrowest tolerance vocabulary, scoped to ONE of the module's own logical
resources and ONE dotted sub-path each, with a mandatory reason. It exists
for values that cannot round-trip BY PROVIDER CONSTRUCTION rather than by
importer read-back gaps: the canonical case is a Secret data key wiring
`random_password`'s `bcrypt_hash`, which the random provider recomputes with
a fresh salt on import — the first post-adoption apply rewrites the key to
an equivalent hash of the same password, a functional no-op. Provider-wide
classes stay in the catalog; a kind's own irreducible normalization lives in
the kind's map, beside the resource it describes.

Sub-path grammar (shared by catalog sub-paths and `import_normalized`
paths): segments are dot-separated, and a segment whose KEY itself
contains dots is written bracket-quoted — `data["password.db"]` —
because a plain dotted path would walk `data → password → db` and never
match the real key (Kubernetes Secret data keys like htpasswd file
names are the canonical case; proven live on a blind round-trip that
failed its declared tolerance until the grammar could express the key).

**REPLACES are never tolerable — and one class of config can only plan a
replace after import.** Every tolerance above covers in-place updates; a
post-import plan proposing destroy+create always fails the oracle, because
silently "passing" a plan that would destroy the adopted resource is worse
than any recipe bug. A scenario whose config carries **write-only ForceNew
SECRETS** (first live case: a container group's secure environment
variables) sits exactly there: the blind import necessarily lacks the
secret, the config supplies it, the attribute forces replacement — and
`ignore_changes` must never paper it over, because rotating such a secret
is SUPPOSED to replace the resource. Such a scenario opts out of the
round-trip with the reason-carrying manifest annotation
`planton.dev/e2e-import-roundtrip-skip: "<why>"` (an empty value does not
skip; the runner prints the reason into the lane log), while the kind's
recipes stay enrolled and prove on its secret-free scenarios. The kind's
user docs must teach the adoption consequence: the first apply after
importing a secret-bearing instance replaces it once, converging to the
manifest's secrets.

## Enrollment is the file itself

The import-map file's presence is the single enrollment signal everywhere:
the offline conformance guard auto-discovers every
`{kind}/v1/iac/import-map.yaml` (`DiscoverCatalogKindImportMaps`), the
E2E round-trip gate keys off the same file, and the catalog bundle joins
the same file into the kind's import recipe, which a platform's import
resolves from. There is
deliberately no allowlist: an authored map that ships to users while
dodging validation — or passes validation while never shipping — is a
divergence this single signal makes impossible.

**The merge discipline that keeps the ledger honest: a new or changed
import map does not merge without a green live round-trip lane.** The
offline guard proves recipes are well-formed; only the live lane proves
they are CORRECT (they import the real resource, not a plausible one).

## Live-proven ledger

The round-trip lane is the only honest enforcement of "proven" — this
table is the human-readable record of which kinds have run it, so a reader
never has to guess which maps are correctness-proven versus merely
well-formed. A recipe for a resource no scenario deploys is offline-validated
only (noted per row); the lane proves exactly what the fixtures exercise.

| Kind | Live round-trip | Tolerated declared updates / notes |
|-----------|-----------------|------------------------------------|
| `awsalb` | 2026-12-24, `minimal` (asks for `load_balancer_arn`, `api_arn`) | tolerated settings: see the catalog rows |
| `awsapigatewayaccountsettings` | 2026-12-23, `logging-role` (asks for `account_id`) | tolerated settings: see the catalog rows |
| `awsappsyncapi` | 2026-12-23, `events-core`, `graphql-core` (asks for `api_id`, `api_key_id`, `function_id`) | tolerated settings: see the catalog rows |
| `awsathenaworkgroup` | 2026-12-25, `managed-results`, `s3-results-full-surface`, `spark-monitoring` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsauroradsql` | 2026-12-24, `single-region` (asks for `dsql_cluster_identifier`) | tolerated settings: see the catalog rows |
| `awsautoscalinggroup` | 2026-12-24, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsbackupframework` | 2026-12-22, `coverage-audit` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsbackupplan` | 2026-12-24, `daily-tagged-plan` (asks for `plan_id`, `selection_id`) | tolerated settings: see the catalog rows |
| `awsbackupreportplan` | 2026-12-22, `daily-job-report` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsbackuprestoretestingplan` | 2026-12-22, `weekly-drills` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsbackupsettings` | 2026-12-23, `region-opt-ins` (asks for `region`) | tolerated settings: see the catalog rows |
| `awsbackupvault` | 2026-12-23, `air-gapped-minimal`, `standard-vault-full` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsbatchcomputeenvironment` | 2026-12-23, `fargate-full` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsbatchjobdefinition` | 2026-12-25, `ec2-container`, `eks-pod` (asks for `job_definition_arn`) | tolerated settings: see the catalog rows |
| `awsbatchjobqueue` | 2026-12-23, `single-environment` (asks for `job_queue_arn`) | tolerated settings: see the catalog rows |
| `awsbatchschedulingpolicy` | 2026-12-23, `fair-share` (asks for `scheduling_policy_arn`) | tolerated settings: see the catalog rows |
| `awsbedrockagentcoreevaluation` | 2026-12-25, `full-surface`, `minimal` (asks for `evaluator_id`, `harness_id`) | tolerated settings: see the catalog rows |
| `awsbedrockagentcoregateway` | 2026-12-25, `full-surface`, `minimal` (asks for `gateway_id`, `target_id`) | tolerated settings: see the catalog rows |
| `awsbedrockagentcoreidentity` | 2026-12-25, `full-surface`, `minimal` (asks for `policy_engine_id`, `policy_id`) | tolerated settings: see the catalog rows |
| `awsbedrockagentcorememory` | 2026-12-24, `full-surface`, `minimal` (asks for `memory_id`, `memory_strategy_id`) | tolerated settings: see the catalog rows |
| `awsbedrockagentcoreruntime` | 2026-12-25, `full-surface`, `minimal` (asks for `agent_runtime_id`, `resource_arn`) | tolerated settings: see the catalog rows |
| `awsbedrockagentcoretokenvault` | 2026-12-25, `customer-managed-cmk`, `service-managed` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsbedrockagentcoretools` | 2026-12-24, `full-surface`, `minimal` (asks for `browser_id`, `profile_id`, `code_interpreter_id`) | tolerated settings: see the catalog rows |
| `awsbedrockflow` | 2026-12-24, `full-surface`, `minimal` (asks for `flow_id`) | tolerated settings: see the catalog rows |
| `awsbedrockguardrail` | 2026-12-24, `full-surface`, `minimal` (asks for `guardrail_id`, `guardrail_arn`, `version`) | tolerated settings: see the catalog rows |
| `awsbedrockinferenceprofile` | 2026-12-25, `minimal` (asks for `inference_profile_id`) | tolerated settings: see the catalog rows |
| `awsbedrockinvocationlogging` | 2026-12-24, `cloudwatch-delivery`, `full-delivery` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsbedrockknowledgebase` | 2026-12-24, `full-surface`, `minimal` (asks for `data_source_id`, `knowledge_base_id`) | tolerated settings: see the catalog rows |
| `awsbedrockprompt` | 2026-12-24, `full-surface`, `minimal` (asks for `prompt_id`) | tolerated settings: see the catalog rows |
| `awsbudget` | 2026-12-22, `cost-guardrail` (asks for `account_id`, `action_id`) | tolerated settings: see the catalog rows |
| `awscertmanagercert` | 2026-12-23, `minimal` (asks for `certificate_arn`) | tolerated settings: see the catalog rows |
| `awsclientvpn` | 2026-12-25, `composed-association`, `endpoint-only` (asks for `client_vpn_endpoint_id`, `client_vpn_association_id`) | tolerated settings: see the catalog rows |
| `awscloudfront` | 2026-12-23, `minimal` (asks for `distribution_id`) | tolerated settings: see the catalog rows |
| `awscloudmapnamespace` | 2026-12-23, `http-min`, `private-dns-full`, `public-dns-health` (asks for `namespace_id`, `instance_service_id`, `service_id`) | tolerated settings: see the catalog rows |
| `awscloudtrail` | 2026-12-25, `full-surface` (asks for `trail_arn`) | tolerated settings: see the catalog rows |
| `awscloudwatchalarm` | 2026-12-22, `error-rate-metric-math` (nothing asked for) | tolerated settings: see the catalog rows |
| `awscloudwatchcompositealarm` | 2026-12-22, `suppressed-single-alarm` (nothing asked for) | tolerated settings: see the catalog rows |
| `awscloudwatchdashboard` | 2026-12-22, `service-dashboard` (nothing asked for) | tolerated settings: see the catalog rows |
| `awscloudwatchlogaccountpolicy` | 2026-12-22, `field-index` (nothing asked for) | tolerated settings: see the catalog rows |
| `awscloudwatchloganomalydetector` | 2026-12-22, `log-group-detector` (asks for `anomaly_detector_arn`) | tolerated settings: see the catalog rows |
| `awscloudwatchlogdelivery` | 2026-12-22, `cross-account-sink`, `vended-pipeline` (asks for `delivery_id`) | tolerated settings: see the catalog rows |
| `awscloudwatchloggroup` | 2026-12-22, `full-surface` (asks for `log_group_arn`) | tolerated settings: see the catalog rows |
| `awscloudwatchlogresourcepolicy` | 2026-12-24, `service-grant` (asks for `policy_id`) | tolerated settings: see the catalog rows |
| `awscloudwatchsynthetics` | 2026-12-22, `heartbeat-canary` (asks for `canary_arn`) | tolerated settings: see the catalog rows |
| `awscodebuildproject` | 2026-12-23, `full-surface` (asks for `resource_arn`) | tolerated settings: see the catalog rows |
| `awscodepipeline` | 2026-12-22, `s3-codebuild-chain` (nothing asked for) | tolerated settings: see the catalog rows |
| `awscognitoidentityprovider` | 2026-12-23, `apple-login`, `google-social-login`, `oidc-login`, `saml-login` (nothing asked for) | tolerated settings: see the catalog rows |
| `awscognitoresourceserver` | 2026-12-22, `api-scopes` (nothing asked for) | tolerated settings: see the catalog rows |
| `awscognitouserpool` | 2026-12-22, `full-surface-pool` (asks for `user_pool_id`) | tolerated settings: see the catalog rows |
| `awscognitouserpoolclient` | 2026-12-23, `oauth-web-client` (asks for `client_id`) | tolerated settings: see the catalog rows |
| `awsconfigaggregator` | 2026-12-23, `both-arms` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsconfigconformancepack` | 2026-12-22, `account-pack` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsconfigrecorder` | 2026-12-22, `recording-posture` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsconfigrule` | 2026-12-22, `custom-policy-rule`, `managed-rule` (nothing asked for) | tolerated settings: see the catalog rows |
| `awscostanomalymonitor` | 2026-12-23, `tagged-spend-monitor` (asks for `monitor_arn`, `subscription_arn`) | tolerated settings: see the catalog rows |
| `awscostcategory` | 2026-12-22, `cost-center` (asks for `cost_category_arn`) | tolerated settings: see the catalog rows |
| `awsdlmlifecyclepolicy` | 2026-12-23, `daily-volume-backups` (asks for `policy_id`) | tolerated settings: see the catalog rows |
| `awsdocumentdb` | 2026-12-25, `managed-password` (asks for `db_cluster_instance_identifier`) | tolerated settings: see the catalog rows |
| `awsdynamodb` | 2026-12-24, `on-demand-full-surface`, `provisioned-autoscaled` (asks for `table_arn`) | tolerated settings: see the catalog rows |
| `awsebssnapshot` | 2026-12-23, `volume-snapshot` (asks for `snapshot_id`) | tolerated settings: see the catalog rows |
| `awsebsvolume` | 2026-12-23, `attached-data-volume` (asks for `volume_id`) | tolerated settings: see the catalog rows |
| `awsec2instance` | 2026-12-23, `minimal` (asks for `instance_id`) | tolerated settings: see the catalog rows |
| `awsecrregistrysettings` | 2026-12-22, `registry-posture` (asks for `registry_id`) | tolerated settings: see the catalog rows |
| `awsecrrepo` | 2026-12-22, `full-surface` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsecscluster` | 2026-12-25, `ec2-capacity`, `fargate`, `managed-instances` (asks for `capacity_provider_arn`) | tolerated settings: see the catalog rows |
| `awsecsexpressgatewayservice` | 2026-12-25, `minimal`, `with-secrets` (asks for `service_arn`, `secret_arn`, `version_id`) | tolerated settings: see the catalog rows |
| `awsecsservice` | 2026-12-24, `autoscaled`, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsecstaskdefinition` | 2026-12-24, `minimal`, `with-secret-env` (asks for `task_definition_arn`, `secret_arn`, `version_id`) | tolerated settings: see the catalog rows |
| `awsefsaccesspoint` | 2026-12-23, `app-data` (asks for `access_point_id`) | tolerated settings: see the catalog rows |
| `awsegressonlyinternetgateway` | 2026-12-23, `minimal` (asks for `egress_only_internet_gateway_id`) | tolerated settings: see the catalog rows |
| `awseksaccessentry` | 2026-12-24, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awseksaddon` | 2026-12-25, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsekscluster` | 2026-12-25, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awseksfargateprofile` | 2026-12-25, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awseksnodegroup` | 2026-12-25, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awselasticacheuser` | 2026-12-24, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awselasticacheusergroup` | 2026-12-23, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awselasticfilesystem` | 2026-12-23, `full-surface` (asks for `file_system_id`, `mount_target_id`) | tolerated settings: see the catalog rows |
| `awselasticip` | 2026-12-22, `associated`, `minimal` (asks for `allocation_id`) | tolerated settings: see the catalog rows |
| `awseventbridgeapidestination` | 2026-12-22, `webhook` (nothing asked for) | tolerated settings: see the catalog rows |
| `awseventbridgebus` | 2026-12-24, `production-bus` (nothing asked for) | tolerated settings: see the catalog rows |
| `awseventbridgepipe` | 2026-12-22, `sqs-to-sqs` (nothing asked for) | tolerated settings: see the catalog rows |
| `awseventbridgerule` | 2026-12-22, `pattern-sqs-targets` (nothing asked for) | tolerated settings: see the catalog rows |
| `awseventbridgescheduler` | 2026-12-22, `rate-to-sqs` (asks for `group_name`) | tolerated settings: see the catalog rows |
| `awsglobalaccelerator` | 2026-12-22, `eip-endpoint-composed`, `minimal` (asks for `accelerator_arn`, `endpoint_group_arn`, `accelerator_listener_arn`) | tolerated settings: see the catalog rows |
| `awsgluecatalogdatabase` | 2026-12-22, `full-surface` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsguardduty` | 2026-12-23, `full-surface` (asks for `detector_id`, `ip_set_id`, `destination_id`, `threat_intel_set_id`) | tolerated settings: see the catalog rows |
| `awsguarddutymalwareprotectionplan` | 2026-12-22, `bucket-protection` (asks for `malware_protection_plan_id`) | tolerated settings: see the catalog rows |
| `awshttpapidomain` | 2026-12-23, `mapped-domain` (asks for `api_mapping_id`) | tolerated settings: see the catalog rows |
| `awshttpapigateway` | 2026-12-23, `lambda-and-proxy-routes` (asks for `api_id`, `integration_id`, `route_id`) | tolerated settings: see the catalog rows |
| `awshttpapivpclink` | 2026-12-23, `two-az-link` (asks for `vpc_link_id`) | tolerated settings: see the catalog rows |
| `awsiamaccountsettings` | 2026-12-22, `password-policy-and-sts` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsiamgroup` | 2026-12-22, `group-with-policies` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsiaminstanceprofile` | 2026-12-22, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsiamoidcprovider` | 2026-12-22, `minimal` (asks for `oidc_provider_arn`) | tolerated settings: see the catalog rows |
| `awsiampolicy` | 2026-12-22, `minimal` (asks for `policy_arn`) | tolerated settings: see the catalog rows |
| `awsiamrole` | 2026-12-22, `minimal`, `oidc-trust` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsiamsamlprovider` | 2026-12-22, `corporate-idp` (asks for `provider_arn`) | tolerated settings: see the catalog rows |
| `awsiamuser` | 2026-12-22, `minimal` (asks for `access_key_id`) | tolerated settings: see the catalog rows |
| `awsinternetgateway` | 2026-12-22, `minimal` (asks for `internet_gateway_id`) | tolerated settings: see the catalog rows |
| `awskinesisfirehose` | 2026-12-24, `extended-s3-chain`, `splunk-processors` (asks for `delivery_stream_arn`) | tolerated settings: see the catalog rows |
| `awskinesisstream` | 2026-12-22, `full-surface` (asks for `resource_arn`) | tolerated settings: see the catalog rows |
| `awskinesisstreamconsumer` | 2026-12-22, `enhanced-fan-out-chain` (asks for `consumer_arn`) | tolerated settings: see the catalog rows |
| `awskmskey` | 2026-12-22, `minimal` (asks for `kms_key_id`, `grant_id`) | tolerated settings: see the catalog rows |
| `awslambda` | 2026-12-23, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awslambdaeventsourcemapping` | 2026-12-23, `sqs-worker` (asks for `event_source_mapping_uuid`) | tolerated settings: see the catalog rows |
| `awslambdalayer` | 2026-12-23, `shared-utils` (asks for `layer_version_arn`, `layer_arn`, `layer_version`) | tolerated settings: see the catalog rows |
| `awslaunchtemplate` | 2026-12-23, `minimal` (asks for `launch_template_id`) | tolerated settings: see the catalog rows |
| `awslblistener` | 2026-12-23, `minimal` (asks for `listener_arn`) | tolerated settings: see the catalog rows |
| `awslblistenerrule` | 2026-12-23, `minimal` (asks for `listener_rule_arn`) | tolerated settings: see the catalog rows |
| `awslbtargetgroup` | 2026-12-22, `minimal` (asks for `target_group_arn`) | tolerated settings: see the catalog rows |
| `awsmanagedprefixlist` | 2026-12-22, `office-cidrs` (asks for `prefix_list_id`) | tolerated settings: see the catalog rows |
| `awsmanagedprometheus` | 2026-12-25, `full-workspace` (asks for `workspace_id`, `anomaly_detector_id`, `namespace_arn`) | tolerated settings: see the catalog rows |
| `awsmanagedprometheusscraper` | 2026-12-25, `vpc-scraper` (asks for `scraper_id`) | tolerated settings: see the catalog rows |
| `awsmemcachedelasticache` | 2026-12-23, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsmemorydbacl` | 2026-12-23, `user-membership` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsmemorydbuser` | 2026-12-24, `iam-user`, `password-user` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsnatgateway` | 2026-12-22, `minimal`, `regional` (asks for `nat_gateway_id`) | tolerated settings: see the catalog rows |
| `awsneptunecluster` | 2026-12-24, `serverless` (asks for `db_cluster_instance_identifier`) | tolerated settings: see the catalog rows |
| `awsnetworkacl` | 2026-12-22, `subnet-firewall` (asks for `network_acl_id`) | tolerated settings: see the catalog rows |
| `awsnlb` | 2026-12-23, `minimal` (asks for `load_balancer_arn`) | tolerated settings: see the catalog rows |
| `awsopensearchdomain` | 2026-12-24, `public-single-node` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsopensearchserverlesscollection` | 2026-12-24, `full-surface` (asks for `collection_id`) | tolerated settings: see the catalog rows |
| `awsplantonrunner` | 2026-12-24, `minimal` (asks for `task_definition_arn`, `secret_arn`, `version_id`, `security_group_id`) | tolerated settings: see the catalog rows |
| `awsprivateca` | 2026-12-23, `short-lived-root` (asks for `issued_certificate_arn`, `certificate_authority_arn`) | tolerated settings: see the catalog rows |
| `awsrdscluster` | 2026-12-25, `serverless-v2` (asks for `db_cluster_endpoint_identifier`, `db_cluster_instance_identifier`) | tolerated settings: see the catalog rows |
| `awsrdsinstance` | 2026-12-25, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsrdsproxy` | 2026-12-23, `postgres-instance` (asks for `db_proxy_name`, `target_group_name`, `target_type`, `target_rds_resource_id`) | tolerated settings: see the catalog rows |
| `awsrediselasticache` | 2026-12-24, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsredshiftcluster` | 2026-12-25, `managed-password` (asks for `usage_limit_id`) | tolerated settings: see the catalog rows |
| `awsredshiftserverlessnamespace` | 2026-12-25, `managed-password` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsredshiftserverlessworkgroup` | 2026-12-25, `base-capacity` (asks for `usage_limit_id`) | tolerated settings: see the catalog rows |
| `awsrestapidomain` | 2026-12-23, `mapped-domain` (asks for `domain_name`) | tolerated settings: see the catalog rows |
| `awsrestapigateway` | 2026-12-23, `full-surface`, `minimal` (asks for `rest_api_id`, `authorizer_id`, `resource_id`, `http_method`, `status_code`, `stage_name`) | tolerated settings: see the catalog rows |
| `awsrestapiusageplan` | 2026-12-23, `full-surface` (asks for `api_key_id`, `usage_plan_id`, `usage_plan_key_id`) | tolerated settings: see the catalog rows |
| `awsrestapivpclink` | 2026-12-23, `nlb-link` (asks for `vpc_link_id`) | tolerated settings: see the catalog rows |
| `awsroute53dnsrecord` | 2026-12-22, `weighted-a-record` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsroute53healthcheck` | 2026-12-23, `calculated-aggregate`, `http-default-port`, `https-endpoint` (asks for `health_check_id`) | tolerated settings: see the catalog rows |
| `awsroute53resolverendpoint` | 2026-12-23, `inbound-min`, `outbound-forward-full` (asks for `endpoint_id`, `rule_id`, `rule_association_id`) | tolerated settings: see the catalog rows |
| `awsroute53resolverfirewall` | 2026-12-23, `full-surface` (asks for `domain_list_id`, `rule_group_id`, `rule_match_id`, `firewall_association_id`) | tolerated settings: see the catalog rows |
| `awsroute53resolverquerylog` | 2026-12-23, `cloudwatch-destination` (asks for `query_log_config_id`, `query_log_association_id`) | tolerated settings: see the catalog rows |
| `awsroute53zone` | 2026-12-22, `private-vpc`, `public-zone` (asks for `hosted_zone_id`) | tolerated settings: see the catalog rows |
| `awss3bucket` | 2026-12-23, `full-surface`, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awss3directorybucket` | 2026-12-22, `express-scratch` (asks for `bucket_name`) | tolerated settings: see the catalog rows |
| `awss3objectset` | 2026-12-22, `full-surface`, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awss3tablebucket` | 2026-12-22, `iceberg-analytics` (asks for `table_bucket_arn`) | tolerated settings: see the catalog rows |
| `awss3vectorbucket` | 2026-12-22, `kb-embeddings` (asks for `index_arn`, `vector_bucket_arn`) | tolerated settings: see the catalog rows |
| `awssagemakerdomain` | 2026-12-25, `full-surface`, `minimal` (asks for `sagemaker_domain_id`, `space_arn`, `user_profile_arn`) | tolerated settings: see the catalog rows |
| `awssagemakerendpoint` | 2026-12-24, `full-surface`, `minimal` (asks for `endpoint_name`, `endpoint_config_name`) | tolerated settings: see the catalog rows |
| `awssagemakerfeaturegroup` | 2026-12-25, `full-surface`, `minimal` (asks for `feature_group_name`) | tolerated settings: see the catalog rows |
| `awssagemakerimage` | 2026-12-24, `full-surface`, `minimal` (asks for `image_name`) | tolerated settings: see the catalog rows |
| `awssagemakermlflowapp` | 2026-12-25, `full-surface`, `minimal` (asks for `app_arn`) | tolerated settings: see the catalog rows |
| `awssagemakermlflowserver` | 2026-12-25, `full-surface` (asks for `tracking_server_name`) | tolerated settings: see the catalog rows |
| `awssagemakermodel` | 2026-12-24, `full-surface`, `minimal` (asks for `model_name`) | tolerated settings: see the catalog rows |
| `awssagemakermodelregistry` | 2026-12-24, `full-surface`, `minimal` (asks for `model_package_group_name`) | tolerated settings: see the catalog rows |
| `awssagemakernotebookinstance` | 2026-12-24, `full-surface`, `minimal` (asks for `notebook_instance_name`, `lifecycle_config_name`) | tolerated settings: see the catalog rows |
| `awssagemakerpipeline` | 2026-12-24, `full-surface`, `minimal` (asks for `pipeline_name`) | tolerated settings: see the catalog rows |
| `awssecretsmanagersecret` | 2026-12-22, `full-surface`, `minimal` (asks for `secret_arn`, `version_id`) | tolerated settings: see the catalog rows |
| `awssecuritygroup` | 2026-12-23, `rules-rich` (asks for `security_group_id`) | tolerated settings: see the catalog rows |
| `awsserverlesselasticache` | 2026-12-24, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awssesaccountsettings` | 2026-12-22, `suppression-and-vdm` (asks for `account_id`) | tolerated settings: see the catalog rows |
| `awssesconfigurationset` | 2026-12-22, `event-destinations`, `minimal` (nothing asked for) | tolerated settings: see the catalog rows |
| `awssesemailidentity` | 2026-12-22, `domain-easy-dkim` (nothing asked for) | tolerated settings: see the catalog rows |
| `awssnssubscription` | 2026-12-22, `sqs-fanout` (asks for `subscription_arn`) | tolerated settings: see the catalog rows |
| `awssnstopic` | 2026-12-22, `standard-topic` (asks for `topic_arn`) | tolerated settings: see the catalog rows |
| `awssqsqueue` | 2026-12-22, `fifo-full-surface`, `standard-opt-out` (asks for `queue_url`) | tolerated settings: see the catalog rows |
| `awsssmassociation` | 2026-12-22, `tagged-patch-scan` (asks for `association_id`) | tolerated settings: see the catalog rows |
| `awsssmdocument` | 2026-12-22, `command-document` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsssmmaintenancewindow` | 2026-12-23, `disabled-patch-window` (asks for `window_id`, `target_id`, `task_id`) | tolerated settings: see the catalog rows |
| `awsssmparameter` | 2026-12-22, `plain-config`, `secure-string` (nothing asked for) | tolerated settings: see the catalog rows |
| `awsssmpatchbaseline` | 2026-12-23, `rocky-security-baseline` (asks for `baseline_id`) | tolerated settings: see the catalog rows |
| `awsstepfunction` | 2026-12-23, `standard-published` (asks for `state_machine_alias_arn`, `state_machine_arn`) | tolerated settings: see the catalog rows |
| `awssubnet` | 2026-12-23, `minimal`, `routed` (asks for `subnet_id`, `route_table_id`) | tolerated settings: see the catalog rows |
| `awstransitgateway` | 2026-12-23, `full-dial-hub` (asks for `transit_gateway_id`) | tolerated settings: see the catalog rows |
| `awstransitgatewayroutetable` | 2026-12-22, `isolated-domain` (asks for `transit_gateway_route_table_id`) | tolerated settings: see the catalog rows |
| `awstransitgatewayvpcattachment` | 2026-12-23, `two-az-attachment` (asks for `transit_gateway_attachment_id`) | tolerated settings: see the catalog rows |
| `awsvpc` | 2026-12-22, `minimal` (asks for `vpc_id`, `cidr_association_id`) | tolerated settings: see the catalog rows |
| `awsvpcendpoint` | 2026-12-22, `gateway-s3`, `interface-sts` (asks for `vpc_endpoint_id`) | tolerated settings: see the catalog rows |
| `awsvpcpeering` | 2026-12-22, `auto-accept` (asks for `peering_connection_id`) | tolerated settings: see the catalog rows |
| `awswafipset` | 2026-12-22, `office-allowlist` (asks for `ip_set_id`) | tolerated settings: see the catalog rows |
| `awswafregexpatternset` | 2026-12-22, `scanner-probes` (asks for `regex_pattern_set_id`) | tolerated settings: see the catalog rows |
| `awswafwebacl` | 2026-12-23, `full-surface` (asks for `web_acl_id`) | tolerated settings: see the catalog rows |
| `kubernetesdeployment` | 2026-07-21, all 13 scenarios (workload + service + HPA + PDB + env Secret + created namespace) | `kubernetes_deployment_v1.wait_for_rollout`, `kubernetes_service_v1.wait_for_load_balancer`, `kubernetes_secret_v1.wait_for_service_account_token` (config-only) |
| `kubernetesstatefulset` | 2026-07-21, all 13 scenarios | same config-only knobs; `kubernetes_stateful_set_v1` `spec.update_strategy` (write-normalized dotted sub-path: the provider importer does not read the block back) |
| `kubernetesdaemonset` | 2026-07-21, all 5 scenarios | `kubernetes_daemon_set_v1.wait_for_rollout` (config-only) |
| `kubernetesjob` | 2026-07-21, all 5 scenarios | — |
| `kubernetescronjob` | 2026-07-21, all 4 scenarios | — |
| `kubernetesservice` | 2026-07-21, all 13 scenarios | `kubernetes_service_v1.wait_for_load_balancer` (config-only) |
| `kubernetesingress` | 2026-07-21, all 4 scenarios (incl. the composed real-backend fixture) | `kubernetes_ingress_v1.wait_for_load_balancer` (config-only) |
| `kubernetesnetworkpolicy` | 2026-07-21, all 4 scenarios | — |
| `kubernetespersistentvolumeclaim` | 2026-07-22, all 3 scenarios (incl. the composed StorageClass fixture and the pinned-empty-class static-binding shape) | `kubernetes_persistent_volume_claim_v1.wait_until_bound` (config-only; deliberately false in the module) |
| `kubernetesstorageclass` | 2026-07-22, both scenarios | — |
| `kubernetesresourcequota` | 2026-07-22, all 3 scenarios (governed-namespace proves the quota + companion LimitRange pair) | — |
| `kubernetespriorityclass` | 2026-07-22, both scenarios | — |
| `kubernetespoddisruptionbudget` | 2026-07-22, both scenarios | — |
| `kuberneteshorizontalpodautoscaler` | 2026-07-22, all 3 scenarios (incl. the composed Deployment target fixture) | — |
| `kubernetescertmanager` | 2026-07-22, both scenarios (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kuberneteshelmrelease` | 2026-07-22, all 3 scenarios (HTTPS repo, OCI registry, values-override). The module-owned CRD rows (`helm_crds`: the chart's `crds/` directory, derived from the pinned chart at plan time and keyed by each CRD's own name as cluster-scoped 3-part composed IDs; empty for a chart without one, absent when `crds.install` is false) are declared and offline-validated; a CRD-bearing round-trip lane has not yet exercised them live. | `helm_release` install-time attributes (repository, values/set/set_sensitive, lifecycle knobs — Helm does not persist how a release was installed; provider-documented, declared config-only) + `kubectl_manifest` provider-side knobs incl. `apply_only` on the CRD rows (config-only). Computed attributes the plan marks wholly after-unknown (id, metadata) are pruned by the oracle itself, not declared. |
| `kubernetesexternaldns` | 2026-07-22, all 3 scenarios (Helm release + created namespace; the credential-Secret arms are exercised offline by the hack manifest — the kind lanes run credential-less by design) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesexternalsecretsoperator` | 2026-07-22, both scenarios (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesingressnginx` | 2026-07-22, all 3 scenarios (Helm release + created namespace; multi-instance scenario re-imports alongside a live sibling controller) | `helm_release` install-time attributes (config-only, see the catalog row); the module's controller-Service data source is a read, not an imported resource |
| `kubernetesmetricsserver` | 2026-07-22, both scenarios (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesgatewayclass` | 2026-07-22, both scenarios (the composed 3-part cluster-scoped ID — the `[//{namespace}]` segment group drops) | `kubectl_manifest` provider-side knobs (config-only) + `yaml_body`/`yaml_body_parsed` (write-normalized: the importer stores the stripped live object), see the catalog row |
| `kubernetesgateway` | 2026-07-22, all 3 scenarios (incl. the composed GatewayClass-fixture FK) | same `kubectl_manifest` tolerances |
| `kuberneteslistenerset` | 2026-07-22, both scenarios (incl. the composed Gateway-fixture parent FK) | same `kubectl_manifest` tolerances |
| `kuberneteshttproute` | 2026-07-22, all 3 scenarios (incl. the composed Gateway + Service fixture chain) | same `kubectl_manifest` tolerances |
| `kubernetesgrpcroute` | 2026-07-22, both scenarios | same `kubectl_manifest` tolerances |
| `kubernetestcproute` | 2026-07-22, both scenarios | same `kubectl_manifest` tolerances |
| `kubernetesudproute` | 2026-07-22, both scenarios | same `kubectl_manifest` tolerances |
| `kubernetestlsroute` | 2026-07-22, both scenarios | same `kubectl_manifest` tolerances |
| `kubernetesreferencegrant` | 2026-07-22, both scenarios | same `kubectl_manifest` tolerances |
| `kubernetesclusterissuer` | 2026-07-22, self-signed scenario (cluster-scoped 3-part composed ID) | same `kubectl_manifest` tolerances; credential Secrets derive blind via `from_address_key` (the module keys them by Secret name) — the self-signed scenario materializes none, so those recipes are offline-validated only |
| `kubernetesissuer` | 2026-07-22, self-signed + composed CA-chain scenarios | same `kubectl_manifest` tolerances; credential-Secret recipes offline-validated only (see `kubernetesclusterissuer`) |
| `kubernetescertificate` | 2026-07-22, minimal + full-surface scenarios (real issuance fixture chain) | same `kubectl_manifest` tolerances |
| `kubernetesclustersecretstore` | 2026-07-22, fake-backend scenario (cluster-scoped 3-part composed ID) | same `kubectl_manifest` tolerances; the conditional `<name>-credentials` Secret derives via `from_address_key` / `from_metadata_name_suffix` — the fake backend declares no credentials, so that recipe is offline-validated only |
| `kubernetessecretstore` | 2026-07-22, fake-backend scenario | same as `kubernetesclustersecretstore` |
| `kubernetesexternalsecret` | 2026-07-22, both scenarios (incl. the real sync-loop fixture chain) | same `kubectl_manifest` tolerances |
| `kubernetesistio` | 2026-07-22, minimal + ambient scenarios (20 resources: FOUR `tofu_resource_name`-scoped Helm releases incl. the ambient cni/ztunnel pair, 15 module-owned CRDs blind-derived via `from_address_key` — the module keys each `kubectl_manifest` by the CRD's own name — and the created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) + `kubectl_manifest` tolerances |
| `kubernetesdestinationrule` | 2026-07-22, minimal scenario | same `kubectl_manifest` tolerances |
| `kubernetesserviceentry` | 2026-07-22, minimal scenario | same `kubectl_manifest` tolerances |
| `kubernetespeerauthentication` | 2026-07-22, minimal scenario | same `kubectl_manifest` tolerances |
| `kubernetesrequestauthentication` | 2026-07-22, minimal scenario | same `kubectl_manifest` tolerances |
| `kubernetesauthorizationpolicy` | 2026-07-22, minimal + behavioral-deny scenarios (re-imported alongside a live mesh) | same `kubectl_manifest` tolerances |
| `kubernetestelemetry` | 2026-07-22, minimal scenario | same `kubectl_manifest` tolerances |
| `kubernetesenvoyfilter` | 2026-07-22, minimal scenario | same `kubectl_manifest` tolerances |
| `kubernetesprometheusrule` | 2026-10-02, minimal scenario (4-part namespaced composed ID; re-imported alongside the live prerequisite stack) | same `kubectl_manifest` tolerances |
| `kubernetesservicemonitor` | 2026-10-04, minimal scenario (4-part namespaced composed ID; re-imported alongside the live prerequisite stack) | same `kubectl_manifest` tolerances |
| `kubernetespodmonitor` | 2026-10-04, minimal scenario (4-part namespaced composed ID; re-imported alongside the live prerequisite stack) | same `kubectl_manifest` tolerances |
| `kubernetescilium` | 2026-07-23, both scenarios on the cilium-cni cluster profile (Helm release; kube-system installs import no namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kuberneteskeda` | 2026-07-23, both scenarios (Helm release + created namespace; behavioral-scaling re-imports with the live scale-target fixture present) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesbackendtlspolicy` | 2026-07-23, all 3 scenarios (4-part namespaced composed ID; composed-target resolves the Service-fixture FK) | same `kubectl_manifest` tolerances |
| `kubernetesclusterautoscaler` | 2026-07-23, minimal scenario on the kwok arm (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesvelero` | 2026-07-23, both scenarios (Helm release + created namespace; behavioral re-imports alongside the live MinIO fixture) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetescloudnativepgoperator` | 2026-07-23, both scenarios (two tofu_resource_name-scoped Helm releases — operator + Barman Cloud plugin — plus the created namespace; the plugin scenario re-imports alongside the live cert-manager fixture) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetespostgres` | 2026-07-23, all three scenarios (composed 4-part IDs for the Cluster / ObjectStore / ScheduledBackup CRs, for_each Secrets via from_address_key, count-indexed singleton Secrets via scoped from_metadata_name_suffix — the with-backup lane's 10-resource blind re-import is the largest kubectl_manifest family proven to date) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kubernetesstrimzikafkaoperator` | 2026-07-23, both scenarios (Helm release + created namespace; tuned-full re-imports alongside its watched-namespace fixtures) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kuberneteskafka` | 2026-07-23, all three scenarios (two tofu_resource_name-scoped kubectl_manifest families — the Kafka CR singleton and the pool-name-keyed KafkaNodePool for_each — plus the count-indexed metrics ConfigMap via scoped from_metadata_name_suffix and the created namespace; the durability lane re-imports a live 3-node cluster) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kuberneteskafkatopic` | 2026-07-23, both scenarios (4-part namespaced composed ID; the scenarios resolve the kafka_cluster FK against a live fixture cluster) | same `kubectl_manifest` tolerances |
| `kuberneteskafkauser` | 2026-07-23, both scenarios (4-part namespaced composed ID; behavioral-auth re-imports alongside the operator-generated credentials Secret, which is deliberately outside the module's state) | same `kubectl_manifest` tolerances |
| `kubernetesvalkey` | 2026-07-23, all three scenarios (Helm release + created namespace; the `-auth` Secret row on the auth-declaring lanes — declared ACL passwords materialize it) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesperconamysqloperator` | 2026-07-23, both scenarios (Helm release + created namespace + the module-owned PXC validating-webhook row on the widened-watch arm, fixed cluster-scoped name) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesmysql` | 2026-07-23, all three scenarios (the namespaced 4-part composed ID for the PerconaXtraDBCluster CR + declared user-password Secrets + the anchor namespace; the durability lane's round-trip caught the operators' co-owned `percona.com/<cluster>-<user>-hash` rotation annotations — both engines now ignore annotation drift on exactly those Secrets) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kubernetesperconamongooperator` | 2026-07-23, both scenarios (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesmongodb` | 2026-07-23, all three scenarios (the namespaced 4-part composed ID for the PerconaServerMongoDB CR + declared user-password Secrets + the anchor namespace; the co-owned rotation-annotation drift ignored — see `kubernetesmysql`) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kuberneteskafkaconnect` | 2026-07-24, all three scenarios (the namespaced 4-part composed ID for the KafkaConnect CR + the metrics ConfigMap + the anchor namespace; re-imported alongside the live fixture cluster) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kuberneteskafkaconnector` | 2026-07-24, both scenarios (the namespaced 4-part composed ID; the data-flow lane re-imports alongside the live self-mirror pipe) | same `kubectl_manifest` tolerances |
| `kuberneteskafkamirrormaker2` | 2026-07-24, both scenarios (the namespaced 4-part composed ID for the KafkaMirrorMaker2 CR + the metrics ConfigMap + the anchor namespace; re-imported alongside the live two-cluster migration fixtures) | same `kubectl_manifest` tolerances |
| `kuberneteskarapace` | 2026-07-24, both scenarios (module-owned typed manifests — the registry and REST-proxy Deployment/Service pairs keyed per resource — plus the conditional SASL-password Secret and the anchor namespace) | typed-resource config-only knobs (rollout waits; see the catalog rows) |
| `kuberneteskafkaui` | 2026-07-24, both scenarios (Helm release + the console credentials Secret + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesopensearch` | 2026-07-24, scenario lanes within the search wave's nine blind round-trip lanes (the namespaced 4-part composed ID for the OpenSearchCluster CR + the anchor namespace; re-imported alongside the live operator fixture) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kubernetessolr` | 2026-07-24, scenario lanes within the search wave's nine blind round-trip lanes (the namespaced 4-part composed ID for the SolrCloud CR + the anchor namespace; re-imported alongside the live operator fixture) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kubernetesneo4j` | 2026-07-24, scenario lanes within the search wave's nine blind round-trip lanes (Helm release + the `-auth` Secret via scoped suffix + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesaltinityoperator` | 2026-07-25, both scenarios (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesclickhouse` | 2026-07-25, all three scenarios — the FIRST two-GVK composed-ID map: the ClickHouseInstallation plus the `-keeper`-suffixed ClickHouseKeeperInstallation via scoped `from_metadata_name_suffix`, the `-clickhouse-auth` Secret, and the anchor namespace | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kubernetesseaweedfs` | 2026-07-25, all three scenarios (Helm release + created namespace + the `-admin-auth` console Secret via scoped suffix and its `random_password` companion — the FIRST secret-material import by VALUE via `from_cluster_secret_key`, secret IDs redacted from progress output) | `helm_release` install-time attributes (config-only, see the catalog row); `random_password` generation-shape args ignored by module design (imported credentials never regenerate) |
| `kubernetesqdrant` | 2026-07-25, all three scenarios (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesrabbitmqoperator` | 2026-07-25, both scenarios (the 16-document release-manifest bundle blind-imported via `from_address_key_segment` — the FIRST multi-GVK bundle import) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kubernetesrabbitmq` | 2026-07-25, all three scenarios (the namespaced 4-part composed ID for the RabbitmqCluster CR + the anchor namespace; re-imported alongside the live operator fixture) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kuberneteskubeprometheusstack` | 2026-07-25, all three scenarios (Helm release + created namespace; the alerting lane re-imports with the operator-reconciled StatefulSets live) | `helm_release` install-time attributes (config-only, see the catalog row); the count-indexed `<name>-remote-write-auth` Secret is not composed by any scenario (none declares remote-write basic auth), offline-validated only |
| `kubernetesgrafana` | 2026-07-25, all three scenarios (Helm release + created namespace; behavioral-persistence re-imports alongside the live PVC-backed dashboard) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesloki` | 2026-07-25, all three scenarios (Helm release + created namespace; full-surface re-imports with the gateway auth-guarded in multi-tenant mode) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetestempo` | 2026-07-25, all three scenarios (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetessignoz` | 2026-07-26, all three scenarios (Helm release + created namespace; re-imported alongside the live composed-ClickHouse fixture chain — the module owns no credential Secret) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesargocd` | 2026-07-26, all three scenarios (Helm release + created namespace; the behavioral-gitops lane re-imports with the live Application and kept CRDs present) | `helm_release` install-time attributes (config-only, see the catalog row); the application-owned `argocd-initial-admin-secret` is deliberately outside the module's state — no row exists for it |
| `kubernetesargoworkflows` | 2026-07-26, all three scenarios (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row); workflow credentials are references the module never owns — no Secret rows |
| `kubernetestemporal` | 2026-07-26, all three scenarios (Helm release + anchor namespace; re-imported alongside the live composed-Postgres fixture chain) | `helm_release` install-time attributes (config-only, see the catalog row); every database credential is a reference the module never owns — no Secret rows |
| `kubernetesnats` | 2026-07-26, all three scenarios — the FIRST live exercise of the keyed-collection secret import: the per-user `random_password` collection re-imports via `from_cluster_secret_key` + `key_from_address_key` (each password read from the auth Secret under its own username key, secret IDs redacted from progress output) plus the count-indexed `-auth` Secret and the created namespace | `helm_release` install-time attributes (config-only, see the catalog row); `random_password` generation-shape args ignored by module design (imported credentials never regenerate) |
| `kubernetestektonoperator` | 2026-07-26, both scenarios (the 41-document multi-GVK bundle blind-imported across all three ordered resource groups via `from_address_key_segment` — the composed-ID segments serve every group identically) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row); the round-trip's reconcile-apply restores them into state before destroy |
| `kubernetestekton` | 2026-07-26, all three scenarios (the cluster-scoped 3-part literal composed ID `operator.tekton.dev/v1alpha1//TektonConfig//config`; re-imported alongside the live operator fixture) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kubernetesgharunnerscalesetcontroller` | 2026-07-26, both scenarios (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesgharunnerscaleset` | 2026-07-26, minimal scenario (Helm release + created namespace + the count-indexed `-github-auth` Secret on the declared-PAT arm); the behavioral-github lane's re-import awaits the owner-arranged GitHub credentials (the scenario's required-env skip) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kuberneteskyverno` | 2026-08-01, all three scenarios (Helm release + the module-owned webhook-GC sentinel ConfigMap + created namespace; no Secret rows — the engine's webhook certificates are runtime-generated and travel with the release) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesgatekeeper` | 2026-08-01, all three scenarios (Helm release + created namespace; no Secret rows — the webhook cert Secret is chart-owned and travels with the release). The lane caught the namespace-label ownership defect: the chart's post-install hook stamps the exemption label onto the module-owned namespace, so the module must declare it or every post-import plan (and day-2 apply) strips it | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kuberneteskeycloakoperator` | 2026-08-01, both scenarios (the 20-document release-manifest bundle blind-imported across all three ordered resource groups — namespace, workloads, CRDs — via `from_address_key_segment`; the namespaced AND cluster-wide variants both re-imported) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row); the round-trip's reconcile-apply restores them into state before destroy |
| `kuberneteskeycloak` | 2026-08-01, all three scenarios (the namespaced 4-part composed ID `k8s.keycloak.org/v2beta1//Keycloak//<ns>//<name>`; re-imported alongside the live operator + composed-Postgres fixture chain; the operator-generated `<name>-initial-admin` Secret is deliberately outside the module's state — no row exists for it) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kubernetesopenbao` | 2026-08-01, all four scenarios (Helm release + created namespace; dev/standalone/single-replica-Raft shapes all re-imported). The conditional `<name>-seal-credentials` Secret row is offline-validated only — no lane scenario declares a static-credential seal arm (real KMS credentials have no kind stand-in; the deferred-E2E ledger carries the unblock) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesopenfga` | 2026-08-01, both scenarios — including the LIVE exercise of the conditional `<name>-authn-keys` Secret row on the full-surface lane (inline preshared keys materialize the Secret; the memory-arm lane re-imports release + namespace only) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesgofeatureflag` | 2026-10-05, minimal (Helm release + the module-owned `-env` Secret + the `-flag-reader` Role and RoleBinding keyed by namespace through `from_address_key`; the prerequisite namespace and flag-file fixture re-imported in their own lanes) | `helm_release` install-time attributes (config-only, see the catalog row); the ServiceMonitor `kubectl_manifest` row is offline-validated only (the kind cluster carries no Prometheus Operator CRDs) |
| `kubernetesgofeatureflagflagfile` | 2026-10-05, minimal (the rendered ConfigMap) | - |
| `kubernetesflagd` | 2026-10-05, minimal (the `-sources` Secret, ServiceAccount, Deployment, Service and PodDisruptionBudget) | `kubernetes_deployment_v1.wait_for_rollout` and `kubernetes_secret_v1.wait_for_service_account_token` (config-only, see the catalog rows); the HPA, FeatureFlag-reader Role/RoleBinding and ServiceMonitor rows are offline-validated only (no lane scenario declares those arms on the kind cluster) |
| `kubernetesflagdflagfile` | 2026-10-05, minimal (the rendered ConfigMap) | - |
| `kubernetesharbor` | 2026-08-01, all four scenarios (12 resources each on the internal-arm lanes: release + module-owned admin/internal Secrets + SEVEN `random_password` companions imported by VALUE via `from_cluster_secret_key` — six scoped keys on `-internal-auth`, the admin on `-admin-auth`, the internal-database password read from the CHART-created `<name>-database` Secret; the full-surface lane re-imported alongside the live composed-Postgres fixture; the anchor-namespace row conditional on `create_namespace`). The conditional `redis_auth`/`storage_auth` rows are LIVE-proven on the composed-storage lane (declared external-cache password + S3 credentials against live Valkey + SeaweedFS fixtures materialize both Secrets; blind-imported by suffix alongside the release) | `helm_release` install-time attributes + `kubernetes_secret_v1.wait_for_service_account_token` (config-only, see the catalog rows); `internal_auth` `data.REGISTRY_HTPASSWD` — the FIRST `import_normalized` kind-map declaration (random_password's `bcrypt_hash` re-salts on import; sibling keys verified identical by the oracle) |
| `kubernetesoteloperator` | 2026-08-01, both scenarios (Helm release + created namespace + the module-owned CRDs — derived from the pinned chart, so the set follows `chart_version`; four at the default pin — as cluster-scoped 3-part composed IDs keyed by each CRD's own name; re-imported over CRDs kept by previous lanes — the adoption path itself) | `helm_release` install-time attributes + `kubectl_manifest` provider-side knobs incl. `apply_only` (config-only, see the catalog rows) |
| `kubernetesotelcollector` | 2026-08-01, all three scenarios (the namespaced 4-part composed ID `opentelemetry.io/v1beta1//OpenTelemetryCollector//<ns>//<name>`; re-imported alongside the live operator fixture chain; everything the operator creates from the CR is operator-owned — no rows exist for it) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kubernetesopensearchoperator` | 2026-08-01, both scenarios (Helm release + created namespace + the module-owned CRDs — derived from the pinned chart, so the set follows `chart_version`; nine at 2.7.0, ten at 2.8.0 — as cluster-scoped 3-part composed IDs keyed by each CRD's own name; re-imported OVER CRDs kept by previous installs — the adoption path itself) | `helm_release` install-time attributes + `kubectl_manifest` provider-side knobs incl. `apply_only` (config-only, see the catalog rows) |
| `kubernetessolroperator` | 2026-08-01, both scenarios (Helm release + created namespace + the module-owned CRDs derived from the pinned chart — three solr.apache.org from the chart's `crds/` directory plus the bundled zookeeper-operator's ZookeeperCluster rendered behind its own switch — as cluster-scoped 3-part composed IDs keyed by each CRD's own name; re-imported over kept CRDs) | `helm_release` install-time attributes + `kubectl_manifest` provider-side knobs incl. `apply_only` (config-only, see the catalog rows) |
| `kubernetesairflow` | 2026-08-02, all three scenarios (Helm release + anchor namespace + the module-owned credential/connection Secret family — the FIRST live `random_bytes` import: the fernet key re-imported by VALUE via `from_cluster_secret_key` alongside the api/webserver/jwt key and admin-credential rows; the full-surface lane's Celery/Redis/PgBouncer arms materialized the redis-password, broker/result-backend/metadata/log-read connection and pgbouncer config/stats rows against the live composed-Postgres fixture) | `helm_release` install-time attributes + `kubernetes_secret_v1.wait_for_service_account_token` (config-only, see the catalog rows); `random_password`/`random_bytes` generation-shape args ignored by module design |
| `kubernetessparkoperator` | 2026-08-02, scenario lanes within the compute-engines wave's blind TF round-trips (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kuberneteskuberayoperator` | 2026-08-02, scenario lanes within the compute-engines wave's blind TF round-trips (Helm release + created namespace) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesraycluster` | 2026-08-02, scenario lanes within the compute-engines wave's blind TF round-trips (the namespaced 4-part composed ID `ray.io/v1//RayCluster//<ns>//<name>` + the anchor namespace; re-imported alongside the live operator fixture) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kubernetesflinkoperator` | 2026-08-02, scenario lanes within the compute-engines wave's blind TF round-trips (Helm release + created namespace + the `for_each` watch-namespace rows via `from_address_key` — the row was ADDED mid-proof when the lanes caught the module-owned watch namespaces missing from the map, then proven on the re-run; the conditional `-webhook-keystore` Secret + its `random_password` companion ride the webhook-enabled lanes) | `helm_release` install-time attributes (config-only, see the catalog row) |
| `kubernetesflinkdeployment` | 2026-08-02, scenario lanes within the compute-engines wave's blind TF round-trips (the namespaced 4-part composed ID `flink.apache.org/v1beta1//FlinkDeployment//<ns>//<name>` + the anchor namespace; the recovery lane's round-trip re-imported alongside the live operator + SeaweedFS fixture chain) | `kubectl_manifest` provider-side knobs (config-only, see the catalog row) |
| `kubernetesjupyterhub` | 2026-08-02, all three scenarios (Helm release + created namespace + the `-auth` shared-password Secret with its `random_password` companion imported by VALUE via `from_cluster_secret_key`; the full-surface round-trip covered the conditional `-hub-secret` and `-read-anchor` rows) | `helm_release` install-time attributes + `kubernetes_secret_v1.wait_for_service_account_token` (config-only, see the catalog rows); `random_password` generation-shape args ignored by module design |
| `kubernetesmlflow` | 2026-08-02, all three scenarios (8–9 resources each on the module's TYPED shape — Deployment + Service + anchor namespace + the data/artifacts PVCs + the composed `-backend-uri`/`-auth-config` Secrets, recomposed identically post-adoption — with the admin password AND the boot-required Flask CSRF key imported by VALUE via `from_cluster_secret_key`; re-imported alongside the live composed Postgres + SeaweedFS fixture chain) | typed-resource config-only knobs (rollout/bind waits, see the catalog rows); `random_password` generation-shape args ignored by module design |
| `kubernetestrino` | 2026-08-02, all three scenarios (5 resources each: Helm release + the module-owned `-auth`/`-internal` Secrets + BOTH `random_password` companions imported by VALUE via `from_cluster_secret_key`; the full-surface lane re-imported alongside the live composed-Postgres fixture) | `helm_release` install-time attributes + `kubernetes_secret_v1.wait_for_service_account_token` (config-only, see the catalog rows); `auth` `data["password.db"]` — the `import_normalized` bcrypt re-salt row, and the FIRST bracket-quoted sub-path segment (the Secret key itself contains a dot, which a plain dotted path cannot express — the grammar gained the segment form on this lane) |
| `kubernetessuperset` | 2026-08-02, all three scenarios (6 resources each: Helm release + the always-owned `-env` Secret — its generated keys recomposed identically after adoption, zero drift — + the conditional `-secret-key`/`-admin-auth` Secrets + BOTH `random_password` companions imported by VALUE via `from_cluster_secret_key`; the full-surface lane re-imported alongside the live composed Postgres + AUTHED Valkey fixture chain) | `helm_release` install-time attributes + `kubernetes_secret_v1.wait_for_service_account_token` (config-only, see the catalog rows); the ws-JWT random's row is offline-validated only (no lane scenario declares the websockets arm — the deferred-E2E ledger carries the unblock) |
| `kuberneteslocust` | 2026-08-04, all three scenarios (6–7 resources each: Helm release + the `-locustfile` script ConfigMap — the `-lib` row joining on the full-surface lane's lib-modules arm — + the `-web-auth` login-backend ConfigMap + the `-auth` Secret + BOTH `random_password` companions imported by VALUE via `from_cluster_secret_key`, the login password and the Flask session-signing key; re-imported alongside the live podinfo target fixture) | `helm_release` install-time attributes + `kubernetes_secret_v1.wait_for_service_account_token` (config-only, see the catalog rows); the anchor-namespace row is offline-validated only (every lane joins the fixture-owned namespace — no scenario declares `create_namespace`); `random_password` generation-shape args ignored by module design |
| `kubernetesstigmer` | 2026-11-23, minimal (5 resources blind: the operator Helm release, its namespace, the model-key Secret, the restore check's record and the Stigmer through `kubectl_manifest`'s composed identity) | `helm_release` and `kubectl_manifest` install-time attributes, `kubernetes_secret_v1.wait_for_service_account_token` (config-only); the restore check and the cleanup wait are `terraform_data`, re-created on the first apply after adoption (the check runs once). The other Secrets' rows (object store, database, Temporal, SMTP, license, extra env) are offline-validated only until the lanes that declare them run the round trip |
| `digitaloceanvpc` | 2026-09-15, both scenarios (`{vpc_id}` UUID; the `minimal` lane proves the Optional+Computed `ip_range` reads back with no diff after a blind import) | — |
| `digitaloceanvolume` | 2026-09-15, both scenarios (`{volume_id}` UUID). The `full` lane is the live proof of the modules' `ignore_changes` on the create-only trio: the blind import leaves `snapshot_id` / `initial_filesystem_type` / `initial_filesystem_label` empty, the config re-supplies them, and the plan is clean — a `config_only_attributes` tolerance alone could never pass it, because the provider marks them ForceNew and the oracle refuses replaces | the create-only trio, ignored by module design (declared in the catalog for the raw-resource adopter) |
| `digitaloceancontainerregistry` | 2026-09-15, both scenarios (`{registry_name}` — a NAME-addressed import; the `full` lane also exercised `not_importable_upstream_reason` on `digitalocean_container_registry_docker_credentials`: skipped at import, re-created by the reconcile-apply, which re-mints the credential) | docker-credentials re-create (declared not importable upstream: the passthrough importer's Read requires `registry_name` from prior state at v2.99.1) |
| `digitaloceancertificate` | 2026-12-22, the `lets-encrypt` scenario (`{certificate_name}` — the resource id IS the name; it needs a domain delegated to the account, `PLANTON_E2E_DIGITALOCEAN_DELEGATED_DOMAIN`). `minimal`, a custom certificate, skips the round-trip by annotation: the PEM trio is write-only AND ForceNew, so the only post-import plan is a replace, which is correct behaviour for secret material and must not be papered over | — |
| `digitaloceandroplet` | 2026-09-16, both scenarios (`{droplet_id}` integer id; the provider's importer seeds `image` from the live slug and `resize_disk` as true). The `full` lane is the live proof of the modules' `ignore_changes` on `ssh_keys` / `user_data` / `droplet_agent`: all three are ForceNew and never read back, so without it the first post-import plan was a droplet REPLACE — a `config_only_attributes` tolerance alone could never pass it. 2026-09-18, the `private` scenario (`public_networking = false`): LOSSLESS with zero tolerances — Read sets `public_networking` from the live droplet, so the blind import held `false` and the plan was empty | `digitalocean_droplet.graceful_shutdown` (config-only, re-applied in place) and `resize_disk` (write-normalized: the importer seeds true against a configured false); the create-only trio, ignored by module design (declared in the catalog for the raw-resource adopter) |
| `digitaloceanfirewall` | 2026-09-16, both scenarios (`{firewall_id}` UUID; the `full` lane re-imported a firewall with droplet-id AND tag targeting plus a rule-level source tag; the `minimal` lane the rules-rich shape with `port_range: all` and an icmp rule) | — (the declared `inbound_rule.port_range` / `outbound_rule.port_range` write-normalization did not fire: authored `all` and the icmp no-port form read back byte-identical) |
| `digitaloceandnszone` | 2026-09-16, both scenarios (`{domain_name}` — a NAME-addressed import — plus every inline record as `{domain},{record_id}` with the record id derived BLIND via `from_output_keyed_by_address` over the module's `record_ids` map output keyed `<name>-<recIdx>-<valIdx>`; the `full` lane re-imported 9 resources — the domain and eight records across A/CNAME/MX/TXT/SRV/CAA — with a clean plan). The `full` lane is also the live proof of the modules' `ignore_changes` on the ForceNew, never-read-back `ip_address`: without it the first post-import plan was a ZONE replace | `ip_address`, ignored by module design (declared in the catalog for the raw-resource adopter) |
| `digitaloceandnsrecord` | 2026-09-16, all three scenarios (the two-part `{domain},{record_id}`, both halves from outputs; A, SRV with the presence trio and a custom TTL, and CAA with `flags: 0` — the explicit zero the provider drops on create and the API defaults to 0 agreed after import) | — (the declared `value` trailing-dot write-normalization did not fire: the scenarios author the dotted FQDN the API reports back, which is also the only form that is idempotent) |
| `digitaloceansshkey` | 2026-09-16, the single scenario (`{ssh_key_id}` — the NUMERIC id only; a fingerprint would fail the provider's `strconv.Atoi` in Read) | — (lossless: name, public_key, and fingerprint read back byte-identical, exactly as the provider's own `ImportStateVerify` test says) |
| `digitaloceanproject` | 2026-09-16, both scenarios (`{project_id}` UUID; the `full` lane re-imported a project with description, purpose, a lowercase `staging` environment, and one droplet member by URN) | — (the declared `environment` write-normalization did not fire on the plan: state holds `Staging` against the lowercase config, but the provider's case-insensitive diff-suppress made the post-import plan a no-op; the record stays because state really does differ from config) |
| `digitaloceanloadbalancer` | 2026-09-16, both scenarios (`{load_balancer_id}` UUID; the `full` lane re-imported a tag-targeted balancer with a real member behind the tag, an LB-level firewall, cookie sticky sessions, tuned health check, PROXY protocol, keepalive, idle-timeout, and `size_unit`; the `minimal` lane the region-default-VPC shape) | — (none of the declared tolerances fired: `size`/`size_unit` read back as the configured unit, and `network`/`network_stack`/`tls_cipher_policy` were unset on both sides) |
| `digitaloceankubernetescluster` | 2026-09-17, both scenarios (`{cluster_id}` UUID; the `hardened` lane re-imported a cluster with a control-plane firewall, maintenance policy, autoscaler tuning, the routing-agent addon, and an autoscaling default pool with labels, a taint, and tags; the `minimal` lane the one-node shape). Lossless: the provider filters its own `terraform:default-node-pool` marker out of the pool tags on read, and its `node_count` diff-suppress against `actual_node_count` means the unpopulated `node_count` after a blind import produces no plan | — (none of the declared config-only tolerances fired: `destroy_all_associated_resources`, `kubeconfig_expire_seconds`, and `registry_integration` were unset on both sides) |
| `digitaloceanuptimecheck` | 2026-09-16, both scenarios (`{check_id}` UUID plus every composed alert row as `{check_id},{alert_id}` with the alert id derived BLIND via `from_output_keyed_by_address` over the module's `alert_ids` map output keyed `<idx>-<alert_name>`; the `alerted` lane re-imported 3 resources — the check, a down row, a latency row — with a clean plan). Lossless BY DESIGN: the modules send the threshold/comparison values DigitalOcean forces on down/down_global/ssl_expiry rows, so nothing normalizes; the earlier `threshold` write-normalized tolerance was retired with that design | — |
| `digitaloceanmonitoralert` | 2026-09-16, both scenarios (`{alert_id}` UUID — the resource id, since the provider's own `uuid` attribute is never written at the pin; the `tag-targeted` lane's `entities` read back as an empty list, so the watched materialization class did not appear) | — |
| `digitaloceanapp` | 2026-09-16, all three scenarios (`{app_id}` UUID; the `alerted` lane re-imported an app carrying an app-level and a kind alert rule; the `composed` lane a service plus a worker). The provider's Read flattens the whole App spec, so the only tolerated update is the provider-local `deployment_per_page` pagination knob | `digitalocean_app.deployment_per_page` (config-only, never sent to the API). Alert DESTINATIONS are never read back by the provider and would surface as an update on any import -- the kind records that as a provider-defect deferral and its scenarios do not set them |
| `digitaloceanfunction` | 2026-09-16, the single scenario (`{app_id}` UUID derived from the `function_id` output -- the kind has no resource of its own; it re-imported the App Platform app that hosts the functions component, built from a public git source) | `digitalocean_app.deployment_per_page` (config-only) |
| `digitaloceancdn` | 2026-09-16, both scenarios (`{cdn_id}` UUID; the `configured` lane re-imported an endpoint with an explicit `ttl`, the `minimal` lane the provider-default 3600 read-back) | — (lossless: origin, ttl, and endpoint read back exactly; no certificate on either lane -- the certificate + custom-domain arm is an environmental-gate deferral) |
| `digitaloceanspaceskey` | **offline-validated only** (map conformance-green; `{access_key}`). Both scenarios skip the round-trip by annotation: `digitalocean_spaces_key` ships NO importer at the provider pin, and the `secret_key` exists only in the create response, so no import could ever restore it -- and the `not_importable_upstream_reason` form was deliberately NOT used, because its reconcile-apply re-CREATES the resource, which for a key mints a SECOND access key and orphans the first (the catalog row records the missing importer; re-evaluate on a pin bump that adds one) | — |
| `digitaloceankubernetesnodepool` | 2026-09-17, both scenarios (`{node_pool_id}` bare UUID -- the provider's importer recovers the owning cluster by scanning the account, and it found the pool under the fixture cluster on both lanes; the `full` lane re-imported an autoscaling 1-2 pool with two labels, a `PreferNoSchedule` taint, and two user tags beside the six Planton identity tags). Lossless: every tag read back exactly as sent (the provider filters only its own `k8s:`/`terraform:` machinery tags), labels and the taint read back verbatim, and `node_count` produced no plan because the provider suppresses its diff against `actual_node_count` (1 on both lanes) | — (the map declares no tolerances and none was needed) |
| `digitaloceandatabasecluster` | 2026-09-17, all three scenarios (`{cluster_id}` UUID from the output; the `minimal` lane a single-node PostgreSQL 16, the `valkey` lane a Valkey 8 cluster with an eviction policy, the `mysql-full` lane a VPC-attached MySQL 8.4 cluster with custom storage, a maintenance window, sql_mode, and a user tag beside the six Planton identity tags) | `minimal`: nothing -- lossless (every unconditionally read-back attribute agreed: tags exactly as sent, `storage_size_mib`, the Optional+Computed `private_network_uuid`/`project_id` that populate from the region's default VPC and the default project). `valkey`: `eviction_policy` alone. `mysql-full`: `maintenance_window` and `sql_mode` -- exactly the declared write-normalized attributes (the provider's Read fetches each only when already in state, so a blind import leaves them empty and the first plan re-asserts the configured value as a server-side no-op); `backup_restore` stayed unexercised (a deferred arm); `storage_autoscale` joined `mysql-full` on 2026-09-18 and fired alongside the other two on that lane's blind round-trip -- the same `GetOk`-guarded Read class, tolerated as the declared write-normalized attribute |
| `digitaloceandatabasedb` | 2026-09-17, the `minimal` scenario (`{cluster_id},{database_name}` composite, both from the outputs; a logical database on the PostgreSQL cluster fixture) | nothing -- lossless (the resource has two create-only arguments and the provider's Read is a bare existence check) |
| `digitaloceandatabaseuser` | 2026-09-17, both scenarios (`{cluster_id},{user_name}` composite from the outputs; `minimal` a PostgreSQL user declaring `settings: {}`, `mysql-auth` a MySQL user with `mysql_native_password` and no settings) | `minimal`: `settings` alone -- the declared config-only attribute (the provider stores settings only from the create response and never reads them back, so the blind import left the attribute empty and the first plan re-asserted the configured empty block, a 201 no-op on PostgreSQL). `mysql-auth`: nothing -- lossless (a MySQL manifest declares no settings, and the API would refuse a settings update there; `mysql_auth_plugin` read back as sent) |
| `digitaloceandatabaseconnectionpool` | 2026-09-17, both scenarios (`{cluster_id},{pool_name}` composite from the outputs; `minimal` a transaction pool as doadmin, `inbound-user` a session pool with the user omitted) | nothing on either -- lossless (every argument is create-only upstream and reads back exactly as sent; the omitted `user` reads back empty and stable) |
| `digitaloceandatabasefirewall` | 2026-09-17, both scenarios (the BARE `{cluster_id}` from the output -- the provider mints a random state id that is never compared; `minimal` three IPv4 shapes, `full` an IPv4 rule plus a Droplet by reference) | nothing on either -- lossless (the rule set reads back as an unordered set with server-side uuid/created_at noise the provider ignores; the declared `port_range`-style normalization does not exist on this resource) |
| `digitaloceandatabasereplica` | 2026-09-17, both scenarios on Terraform (`{cluster_id},{replica_name}` composite from the outputs; `minimal` and `sized` on the PostgreSQL cluster fixture -- `size`, `storage_size_mib`, and all eight tags read back exactly as sent) | nothing -- lossless on both |
| `digitaloceanbucket` | 2026-09-17, both scenarios (`{region},{bucket_name}` composite from the `region` and `bucket_id` outputs; the `full` lane re-imported 3 resources -- the bucket plus its CORS configuration and policy satellites, all on the same composite; the `minimal` lane the one-resource, provider-default-region bucket whose `region` output read back `nyc3`) | `force_destroy` (the importer hardcodes it to false; the `full` lane's configured `true` re-planned as the one in-place update) and `acl` (write-only; Read never calls GetBucketAcl) on both lanes -- exactly the two declared config-only tolerances and nothing else; the declared `policy` write-normalization never fired because the configured JSON already matched the provider's normalized read-back |
| `digitaloceandropletautoscalepool` | 2026-09-16, both scenarios on Terraform (`{pool_id}` UUID; blind re-import, then a plan whose ONLY change is the declared image normalization). The kind itself is NOT proven -- its destroy fails on an upstream waiter defect -- but the round-trip evidence stands | `droplet_template.image` (write-normalized: the API reads the configured slug back as a numeric image id, so the first post-import plan updates it back to the slug; re-sending the identical template is a no-op on DigitalOcean's side -- measured, no member roll). `droplet_template.public_networking` (config-only, dead on write) did not fire |
| `digitaloceandatabasekafkatopic` | 2026-09-17, both scenarios on Terraform (`{cluster_id},{topic_name}` composite from the outputs; a topic on the Basic-plan Kafka fixture) | `partition_count` on both lanes -- the ONLY tolerated diff (`0 -> 3`): the provider's Read echoes the value already in state, which is empty after an import, and the reconcile-apply's equal-count update is an API no-op. The whole config block, `min_insync_replicas` included, read back exactly as sent, so the previously declared write-normalized tolerance for it was retired from the catalog |
| `digitaloceandatabasekafkaschema` | 2026-09-17, the single scenario on Terraform -- the type is declared `not_importable_upstream_reason` (the importer restores only `cluster_id` at the pin), so the runner skipped the import and the reconcile-apply RE-REGISTERED the subject; the plan after it was clean | the re-create itself, tolerated as not-importable-upstream: safe for this type because an identical re-register answers 201 with the same schema id and version (measured), where the same form would mint a second Spaces key |
| `digitaloceanreservedip` | 2026-09-17, all three scenarios on Terraform (`{reserved_ip_address}` bare address for both families; the `ipv6-assigned` lane also re-imported `digitalocean_reserved_ipv6_assignment` blind by `{ip},{droplet_id}` with `droplet_id` derived from the reference-resolved spec -- 2 resources on that lane) | nothing -- lossless on all three; the declared config-only `droplet_id` never fired because the importer restores an attached droplet |
| `digitaloceanvpcpeering` | 2026-09-17, the single scenario on Terraform (`{peering_id}` UUID passthrough; a dual-VPC-fixture scenario) | nothing -- lossless |
| `stripewebhookendpoint` | 2026-10-01, all three scenarios on OpenTofu against the test sandbox (`{webhook_endpoint_id}` plain id) | nothing -- lossless; the imported state carries no signing secret (Stripe returns it only at creation), which the zero-diff oracle never compares |
| `stripeeventdestination` | 2026-10-01, all three scenarios on OpenTofu (thin and snapshot webhook destinations; a snapshot destination's id is a `we_` id) | `webhook_endpoint.url` (write-normalized sub-path, in the catalog): the v2 API returns it only with `include`, and the provider reads with the include list in state, which an import leaves empty |
| `stripepaymentmethodconfiguration` | 2026-10-01, the single scenario on OpenTofu | nothing -- lossless |
| `stripepaymentmethoddomain` | 2026-10-01, both scenarios on OpenTofu (run-named `example.com` subdomains register; forgotten on destroy) | nothing -- lossless |
| `striperadarvaluelist` | 2026-10-01, all three scenarios on OpenTofu (the list and every item blind, the items by value through the keyed `item_ids` output) | nothing -- lossless once the module sends string, email and country values lowered, the way Stripe stores them |
| `stripeproduct` | 2026-10-01, all three scenarios on OpenTofu (the `features` lane re-imported each feature link blind as `{product_id}/{product_feature_id}`) | nothing -- lossless |
| `stripeprice` | 2026-10-01, all four scenarios on OpenTofu (graduated tiers in two currencies, customer-chosen and metered prices) | `currency_options` (write-normalized, in the catalog): Stripe returns it only when a read expands it, and the provider expands only tiers. A flat-fee tier never carries a zero unit amount, which the provider reads back without and would replace the price for |
| `stripeentitlementfeature` | 2026-10-01, the single scenario on OpenTofu | nothing -- lossless |
| `stripecoupon` | 2026-12-22, all four scenarios on OpenTofu (`{coupon_id}`; product-restricted and multi-currency coupons) | the module's `terraform_data` tracker is not importable, and a missing tracker replaces the coupon, so the import creates it on its own before the plan. Stripe never returns a coupon's products or other-currency amounts to the provider's read, so a difference there never shows |
| `stripeshippingrate` | 2026-10-01, both scenarios on OpenTofu | `fixed_amount.currency_options` (write-normalized sub-path, in the catalog): returned only when a read expands it |
| `stripetaxrate` | 2026-10-01, both scenarios on OpenTofu | nothing -- lossless |
| `stripetaxregistration` | 2026-10-01, both scenarios on OpenTofu (India simplified; Texas state sales tax with an election) | nothing -- lossless; a registration Stripe fills with defaults plans nothing after import |
| `stripebillingmeter` | 2026-10-01, both scenarios on OpenTofu (the meter and each alert blind; alerts keyed by title through `alert_ids`) | nothing -- lossless once the module always sends both payload keys, which Stripe fills when omitted |
| `stripepaymentlink` | 2026-12-22, both scenarios on OpenTofu (`{payment_link_id}`) | the line-item `terraform_data` tracker, created before the plan for the same reason as `stripecoupon` |
| `stripebillingportalconfiguration` | 2026-10-01, both scenarios on OpenTofu (`minimal` and `every-feature`) | nothing -- lossless; subscription updates are refused by validation, since Stripe requires switchable products whenever they are on, returns them only when a read expands them, and the pinned provider rejects its own create when they are set |
| `stripepromotioncode` | 2026-10-01, both scenarios on OpenTofu, on a StripeCoupon prerequisite | nothing -- lossless; minimums in other currencies are refused by validation for the same reason |
| `openfgastore` | 2026-12-22, on OpenTofu against a local OpenFGA v1.23.1 (`minimal`); id `{store_id}` | nothing -- lossless |
| `auth0action` | 2026-12-22, on OpenTofu under exactly the declared scopes (`bound-to-trigger`, `minimal`); ids `{action_id}`, `{trigger}::{action_id}` | `deploy` (config-only): never read back, so the first apply deploys once more. Secrets are never returned and are sent again |
| `auth0branding` | 2026-12-22, on OpenTofu under exactly the declared scopes (`minimal`, `theme`); ids `{branding_id}`, `{theme_id}` | nothing -- lossless |
| `auth0client` | 2026-12-22, on OpenTofu under exactly the declared scopes (`api-access`, `minimal`); ids `{client_id}`, `{client_grant_id}` | nothing -- lossless; the grants are keyed by position in `api_grants` |
| `auth0clientfrommetadatadocument` | 2026-12-22, on OpenTofu under exactly the declared scopes (`full-settings`, `minimal`); ids `{client_id}` | `external_client_id_version` (config-only). `minimal` skips the import: it leaves out a description Auth0 holds, so the plan clears it |
| `auth0connection` | 2026-12-22, on OpenTofu under exactly the declared scopes (`email-code-at-signup`, `enabled-for-an-application`, `minimal`, `sign-in-with-apple`); ids `{connection_id}` | `show_as_button` (config-only): read back only for enterprise connections |
| `auth0customdomain` | 2026-12-22, on OpenTofu under exactly the declared scopes (`minimal`); ids `{custom_domain_id}` | nothing -- lossless |
| `auth0customdomainverification` | 2026-12-22, on OpenTofu under exactly the declared scopes (`minimal`); ids `{custom_domain_id}` | nothing -- lossless |
| `auth0emailprovider` | 2026-12-22, on OpenTofu under exactly the declared scopes (`custom-action`, `minimal`); ids `{email_provider_import_id}` | `credentials` (config-only): Auth0 never returns them |
| `auth0emailtemplate` | 2026-12-22, on OpenTofu under exactly the declared scopes (`minimal`); ids `{template}` | nothing -- lossless |
| `auth0eventstream` | 2026-12-22, on OpenTofu under exactly the declared scopes (`minimal`); ids `{event_stream_id}` | the webhook token and password (config-only): Auth0 never returns them |
| `auth0prompt` | 2026-12-22, on OpenTofu under exactly the declared scopes (`device-biometrics-first`, `minimal`); ids `{prompt_id}` | nothing -- lossless |
| `auth0promptcustomtext` | 2026-12-22, on OpenTofu under exactly the declared scopes (`minimal`, `multi-screen`); ids `{prompt}::{language}` | nothing -- lossless |
| `auth0resourceserver` | 2026-12-22, on OpenTofu under exactly the declared scopes (`minimal`, `third-party-access`); ids `{resource_server_id}`, `{resource_server_identifier}`, `{client_grant_id}` | nothing -- lossless |
| `auth0role` | 2026-12-22, on OpenTofu under exactly the declared scopes (`minimal`, `with-permissions`); ids `{role_id}` | nothing -- lossless |
| `auth0tenantsettings` | 2026-12-22, on OpenTofu under exactly the declared scopes (`default-domain`, `minimal`, `rich`); ids `{tenant_id}`, `{custom_domain_default_id}` | nothing in `default-domain` and `rich`. `minimal` skips the import: it leaves out `default_redirection_uri`, which the tenant holds, so the plan clears it |
| `auth0user` | 2026-12-22, on OpenTofu under exactly the declared scopes (`minimal`, `with-roles-and-permissions`); ids `{user_id}`, and `{password_value}` for a generated password | `password` (config-only): Auth0 never returns it, so the first apply sends it again. A person's existing password is left alone only when the spec sets `passwordless: true` |
| `azurecontainerappcustomdomain` | **offline-validated only**: its live lane is deferred, for the reason in its `e2e/profile.yaml` | — |
| `azurecontainerappenvironmentmanagedcertificate` | **offline-validated only**: its live lane is deferred, for the reason in its `e2e/profile.yaml` | — |
| `azurediskencryptionset` | **offline-validated only**: its live lane is deferred, for the reason in its `e2e/profile.yaml` | — |
| `azureeventhubcluster` | **offline-validated only**: its live lane is deferred, for the reason in its `e2e/profile.yaml` | — |
| `azureeventhubnamespacecustomermanagedkey` | **offline-validated only**: its live lane is deferred, for the reason in its `e2e/profile.yaml` | — |
| `azurefrontdoorsecret` | **offline-validated only**: its live lane is deferred, for the reason in its `e2e/profile.yaml` | — |
| `azuremanagedredis` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremanagedredisaccesspolicyassignment` | 2026-12-25, identity-grant-chain (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremanagedredisgeoreplication` | **offline-validated only**: its live lane is deferred, for the reason in its `e2e/profile.yaml` | — |
| `azureredislinkedserver` | **offline-validated only**: its live lane is deferred, for the reason in its `e2e/profile.yaml` | — |
| `azureservicebusdisasterrecoveryconfig` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpiamcustomrole` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpfirewallrule` | 2026-12-22, `deny-egress-logged`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpworkloadidentitypoolprovider` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpbillingbudget` | 2026-12-22, `last-period-forecast`, `minimal` (asks for `budget_name`) | provider-only settings (config-only, see the catalog rows) |
| `azureresourcegroup` | 2026-12-21, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureroleassignment` | 2026-12-21, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpworkloadidentitypool` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpkmskeyiammember` | 2026-12-22, `conditional-cmek-grant` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcptagkey` | 2026-12-22, `dynamic-values`, `minimal` (asks for `tag_key_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcptagvalue` | 2026-12-22, `minimal` (asks for `tag_value_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcptagbinding` | 2026-12-22, `minimal`, `project-by-id` (asks for `tag_binding_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpnetworkendpointgroup` | 2026-12-22, `global-internet-fqdn`, `zonal-vm-endpoint` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcppscserviceattachment` | 2026-12-22, `accept-automatic`, `accept-manual` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpredisclusterendpointset` | 2026-12-22, `two-connections` (asks for `cluster_name`) | provider-only settings (config-only, see the catalog rows) |
| `azureapplicationinsightsstandardwebtest` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureapplicationsecuritygroup` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefederatedidentitycredential` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefirewallpolicy` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureipgroup` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurekeyvault` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurekeyvaultcertificate` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurekeyvaultkey` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurelocalnetworkgateway` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremanageddisk` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurenetworksecuritygroup` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureprivatednszone` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureprivatednszonevirtualnetworklink` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurepublicip` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurepublicipprefix` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureroledefinition` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureroutetable` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureuserassignedidentity` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevirtualnetwork` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevirtualnetworkpeering` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurewebapplicationfirewallpolicy` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpfolder` | 2026-12-22, `minimal`, `nested` (asks for `folder_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcphierarchicalfirewallpolicy` | 2026-12-22, `folder-parent-by-reference`, `threat-intel-geo` (asks for `firewall_policy`) | provider-only settings (config-only, see the catalog rows) |
| `gcporgpolicy` | 2026-12-22, `list-values`, `managed-dry-run`, `minimal` (asks for `policy_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcporgpolicycustomconstraint` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpsharedvpcserviceproject` | 2026-12-22, `detach-on-destroy` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpproject` | 2026-12-22, `folder-by-reference`, `organization-by-literal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpvertexaideployedindex` | 2026-12-22, `automatic-public` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudcomposeruserworkloadsconfigmap` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpmanagedkafkatopic` | 2026-12-22, `compacted-configs`, `minimal` (asks for `topic_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpmanagedkafkaconnector` | 2026-12-22, `pubsub-sink` (asks for `connector_name`) | provider-only settings (config-only, see the catalog rows) |
| `azureapplicationinsights` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureavailabilityset` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurebackuppolicyvm` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecognitiveaccountproject` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecomputegallery` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecontainerinstance` | 2026-12-22, full-shape, minimal, private-subnet (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecontainerregistry` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurednszone` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventgriddomain` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventgriddomaintopic` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureloadbalancer` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremonitoractivitylogalert` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuresubnet` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpprivatecacertificateauthority` | 2026-12-22, `self-signed-root`, `subordinate-by-reference` (asks for `certificate_authority_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudsqldatabase` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `azuredisksnapshot` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurednsrecord` | 2026-12-22, alias-a, cname-ref, minimal, srv, txt-ref (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventgridnamespace` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventgridnamespacetopic` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventgridtopic` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventhubauthorizationrule` | 2026-12-22, hub-scope, namespace-scope (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventhubconsumergroup` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventhubnamespace` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventhubschemagroup` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefirewallpolicyrulecollectiongroup` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefrontdoorfirewallpolicy` | 2026-12-22, minimal, premium-managed-rules (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurekeyvaultsecret` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureloganalyticsworkspace` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureprivateendpoint` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpaddress` | 2026-12-22, `internal-subnetwork`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpglobaladdress` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpapikey` | 2026-12-22, `minimal`, `restricted-android` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcphealthcheck` | 2026-12-22, `grpc-tls`, `minimal`, `regional` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpmanagedsslcertificate` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpsslpolicy` | 2026-12-22, `minimal`, `regional` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpregionnetworkendpointgroup` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpserviceaccount` | 2026-12-22, `minimal`, `user-managed-key` (asks for `email`, `member`) | provider-only settings (config-only, see the catalog rows) |
| `gcpserviceaccountiammember` | 2026-12-22, `token-creator-self` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpprojectiammember` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpkmskeyring` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcppubsubtopic` | 2026-12-22, `minimal`, `schema-validated` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcppubsubsubscription` | 2026-12-22, `basic-pull`, `reliable-pull` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcploggingsink` | 2026-12-22, `minimal`, `pubsub-stream` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcplogmetric` | 2026-12-22, `bucket-scoped`, `distribution`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpmonitoringdashboard` | 2026-12-22, `minimal`, `multi-widget` (asks for `dashboard_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpmonitoringuptimecheck` | 2026-12-22, `minimal`, `tcp-port` (asks for `uptime_check_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpbigquerydataset` | 2026-12-22, `access-entries`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudschedulerjob` | 2026-12-22, `http-target-oidc`, `pubsub-target` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpeventarctrigger` | 2026-12-22, `minimal`, `workflow-destination` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpdataprocautoscalingpolicy` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `azuredataprotectionbackupvault` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventhub` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefunctionappflexconsumption` | 2026-12-22, identity-auth, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurelinuxwebapp` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremonitoractiongroup` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremonitordatacollectionrule` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureprivatednsrecord` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureprivatelinkservice` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurestorageaccount` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurestorageencryptionscope` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpfirestoredatabase` | 2026-12-22, `enterprise`, `enterprise-realtime`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpfirestoreindex` | 2026-12-22, `enterprise`, `minimal` (asks for `index_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpspannerinstance` | 2026-12-22, `autoscaling`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpbigtabletable` | 2026-12-22, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpfilestoreinstance` | 2026-12-22, `basic` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpserverlessvpcconnector` | 2026-12-22, `network-arm`, `subnet-arm` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `azureeventgridsystemtopic` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremonitorautoscalesetting` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremssqlserver` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureservicebusnamespace` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureservicebusqueue` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureservicebussubscription` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureservicebustopic` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureserviceplan` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurestoragecontainer` | 2026-12-22, encryption-scope, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurestoragedatalakegen2filesystem` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurestorageobjectreplication` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuretrafficmanagerendpoint` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuretrafficmanagerprofile` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevirtualwan` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevpnserverconfiguration` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcprouternat` | 2026-12-23, `auto-allocate`, `manual-static-ip` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpdnsrecord` | 2026-12-23, `a-record` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcertificatemap` | 2026-12-23, `hostname-entry`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcertmanagercert` | 2026-12-23, `managed-dns-auth` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcertmanagerdnsauthorization` | 2026-12-23, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpiamoauthclient` | 2026-12-23, `confidential-credential`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpmonitoringalertpolicy` | 2026-12-23, `log-match-rate-limited`, `minimal` (asks for `policy_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpeventarcmessagebus` | 2026-12-23, `minimal`, `routed` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpmonitoringnotificationchannel` | 2026-12-23, `disabled-with-metadata`, `minimal` (asks for `channel_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpbigquerytable` | 2026-12-23, `literal-view`, `partitioned-native` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpalloydbinstance` | 2026-12-23, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `azureaifoundryproject` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurebackuppolicyfileshare` | 2026-12-22, hourly-vault-standard, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefunctionapp` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremonitordiagnosticsetting` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremonitormetricalert` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremonitorscheduledqueryalert` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremssqlelasticpool` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremysqlflexibleserver` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurenetworkwatcherflowlog` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurepostgresqlflexibleserver` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurestoragelocaluser` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurestoragequeue` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurestorageshare` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevpnsite` | 2026-12-22, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpvpcpeering` | 2026-12-23, `consensus-dual-stack-flags`, `independent-flags`, `routes-config-existing-peering` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpfirebaseproject` | 2026-12-23, `app-check`, `default-bucket`, `minimal` (asks for `service_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpidentityplatformconfig` | 2026-12-23, `minimal`, `multi-tenant-providers` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpfirestorebackupschedule` | 2026-12-23, `minimal` (asks for `schedule_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpspannerbackupschedule` | 2026-12-23, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpserviceconnectionpolicy` | 2026-12-23, `memorystore-policy` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpservicenetworkingconnection` | 2026-12-23, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpidentityplatformtenant` | 2026-12-23, `minimal`, `oidc-provider` (asks for `tenant_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpvertexaiendpoint` | 2026-12-23, `dedicated-endpoint`, `minimal` (asks for `endpoint_name`) | provider-only settings (config-only, see the catalog rows) |
| `azurebackupcontainerstorageaccount` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuredatafactory` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuredatafactorydataflow` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuredatafactorypipeline` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuredataprotectionbackuppolicy` | 2026-12-23, blob-dual-store, kubernetes-nested-retention, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureexpressroutecircuit` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureexpressroutecircuitpeering` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefrontdoorcustomdomain` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefrontdoorendpoint` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefrontdoororigin` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefrontdoororigingroup` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremssqldatabase` | 2026-12-23, minimal, pool-attach (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremssqlfailovergroup` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevirtualmachinescaleset` | 2026-12-23, flexible, uniform (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcphavpngateway` | 2026-12-23, `custom-advertisement` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpprivatecacertificatetemplate` | 2026-12-23, `minimal`, `tls-server` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpsubnetwork` | 2026-12-23, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpmanagedkafkaconnectcluster` | 2026-12-23, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpmanagedkafkaacl` | 2026-12-23, `topic-read-write` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpglobalforwardingrule` | 2026-12-23, `internal-passthrough-nlb`, `minimal`, `regional-external-alb` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcomputeinstance` | 2026-12-23, `features`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpdeliverypipeline` | 2026-12-23, `automation-set`, `cloud-run-canary`, `two-stage-promote` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpartifactregistryrepo` | 2026-12-23, `docker-standard`, `remote-docker-hub` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpbackendservice` | 2026-12-23, `internal-passthrough-nlb`, `minimal`, `neg-backend`, `regional-external-managed` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpnetworkfirewallpolicy` | 2026-12-23, `goto-next-and-logging`, `regional`, `secure-tags` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `azureapplicationgateway` | 2026-12-23, minimal, waf-attach (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecognitivedeployment` | 2026-12-23, minimal, pinned (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecontainerapp` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecontainerappjob` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventgrideventsubscription` | 2026-12-23, minimal, system-topic (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureeventhubdisasterrecoveryconfig` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefrontdoorprofile` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefrontdoorruleset` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremachinelearningbatchendpoint` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremachinelearningcomputeinstance` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremachinelearningdatastore` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureplantonrunner` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurerecoveryservicesvault` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuresearchservice` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureservicebusauthorizationrule` | 2026-12-23, namespace-scope, queue-scope, topic-scope (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpmanagedkafkacluster` | 2026-12-24, `broker-capacity-and-rebalance`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpmemorystoreinstance` | 2026-12-24, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpgkefleetmembership` | 2026-12-24, `register-gke-cluster` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpgkefleetscope` | 2026-12-24, `bind-fleet-registered-cluster`, `team-namespaces-and-access` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpvectorsearchcollection` | 2026-12-24, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `azureaifoundry` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefrontdoorsecuritypolicy` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremachinelearningcomputecluster` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremachinelearningonlineendpoint` | 2026-12-23, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpbackendbucket` | 2026-12-24, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudtasksqueue` | 2026-12-24, `http-target-oidc`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcomputedisk` | 2026-12-24, `features`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpalloydbcluster` | 2026-12-24, `minimal` (asks for `cluster`) | provider-only settings (config-only, see the catalog rows) |
| `gcpalloydbuser` | 2026-12-24, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpgkeworkloadidentitybinding` | 2026-12-24, `minimal` (asks for `member`, `service_account_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudcomposeruserworkloadssecret` | 2026-12-24, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpbigtableinstance` | 2026-12-24, `autoscaling`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpredisinstance` | 2026-12-24, `basic-direct-peering`, `private-service-access` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpgkenodepool` | 2026-12-24, `autoscaling-spot`, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `azureakscluster` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureaksnodepool` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurebastionhost` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecontainerappenvironment` | 2026-12-24, minimal, minimal.to (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecontainerappenvironmentdaprcomponent` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecontainerappenvironmentstorage` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuredatafactorydataset` | 2026-12-24, azure-blob-flat, custom-excel-blob, delimited-text-blob, sql-table-by-id (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremachinelearningbatchdeployment` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurestoragetable` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpgkecluster` | 2026-12-24, `autopilot`, `minimal`, `private-cluster` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpfirebasewebapp` | 2026-12-24, `debug-token`, `minimal` (asks for `app_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpdatastreamconnectionprofile` | 2026-12-24, `bigquery`, `gcs`, `postgresql-unvalidated` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpbigqueryreservation` | 2026-12-24, `autoscale-with-assignment`, `in-group` (asks for `assignment_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudcomposerenvironment` | 2026-12-24, `small` (asks for `member`, `secret_id`, `secret_version`) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudfunction` | 2026-12-24, `http-minimal`, `vpc-connector-egress`, `with-secret-env` (asks for `member`, `secret_id`, `secret_version`) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudrunjob` | 2026-12-24, `minimal`, `with-secret-env` (asks for `member`, `secret_id`, `secret_version`) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudrunworkerpool` | 2026-12-24, `minimal`, `vpc-egress`, `with-secret-env` (asks for `member`, `secret_id`, `secret_version`) | provider-only settings (config-only, see the catalog rows) |
| `gcpdialogflowcxagent` | 2026-12-24, `minimal`, `version-and-environment`, `webhooks-and-tools`, `with-security-settings` (asks for `agent_id`, `agent_name`, `environment_id`, `flow_version_name`, `tool_id`, `tool_version_name`, `webhook_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpfirebaseandroidapp` | 2026-12-24, `minimal`, `play-integrity`, `with-api-key` (asks for `app_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpfirebaseappleapp` | 2026-12-24, `app-attest`, `minimal` (asks for `app_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpvertexaisearchengine` | 2026-12-24, `chat-agent-creation`, `recommendation-generic`, `search-controls-and-widget`, `search-minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `azurecomputegalleryimage` | 2026-12-24, minimal, version-from-snapshot (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecosmosdbaccount` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuredatafactorytrigger` | 2026-12-24, blob-event, custom-event, schedule, tumbling-window (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefirewall` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremonitordatacollectionruleassociation` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurenatgateway` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureprivatednsresolvervirtualnetworklink` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpcomputeimage` | 2026-12-24, `from-disk`, `from-public-image` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpdeploycustomtargettype` | 2026-12-24, `container-tasks`, `skaffold-actions` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpdeploypolicy` | 2026-12-24, `suspended-freeze` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpdeploytarget` | 2026-12-24, `cloud-run-target`, `custom-target`, `execution-configs`, `multi-target` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpdialogflowcxsecuritysettings` | 2026-12-24, `audio-export`, `minimal` (asks for `security_settings_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpkmskeyhandle` | 2026-12-24, `storage-bucket-key` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpmodelarmortemplate` | 2026-12-24, `minimal`, `sdp-and-metadata` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpprivatecapool` | 2026-12-24, `devops-minimal`, `enterprise-policy` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpvertexainotebook` | 2026-12-24, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpvertexairagengineconfig` | 2026-12-24, `basic` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpbigqueryreservationgroup` | 2026-12-24, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpbinaryauthorizationpolicy` | 2026-12-24, `second-project-dry-run` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcertmanagertrustconfig` | 2026-12-24, `self-signed-anchor` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudrun` | 2026-12-24, `minimal`, `own-identity`, `with-secret-env` (asks for `member`, `secret_id`, `secret_version`) | provider-only settings (config-only, see the catalog rows) |
| `gcpcolabruntimetemplate` | 2026-12-24, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpdocumentaiprocessor` | 2026-12-24, `form-parser-eu`, `ocr` (asks for `processor_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpgcsbucketiammember` | 2026-12-24, `sink-writer` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpgkefleet` | 2026-12-24, `second-project-defaults` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpkmsautokeyconfig` | 2026-12-24, `project-same-project-storage` (asks for `autokey_config_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpmodelarmorfloorsetting` | 2026-12-24, `project-inspect-only` (asks for `floor_setting_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcppubsubtopiciammember` | 2026-12-24, `service-account-subscriber`, `sink-publisher` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpsccmuteconfig` | 2026-12-24, `project-dynamic` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpsccnotificationconfig` | 2026-12-24, `project-to-topic` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpvpcnetwork` | 2026-12-24, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpvertexaifeatureonlinestore` | 2026-12-24, `bigtable-registry-view` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudbuildconnection` | 2026-12-24, `github-connection` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpgcsbucket` | 2026-12-24, `features`, `folders`, `minimal`, `notifications` (asks for `notification_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpgkefleetfeature` | 2026-12-24, `configmanagement-fleet-default`, `multiclusterservicediscovery`, `policycontroller-membership-config` (asks for `service`) | provider-only settings (config-only, see the catalog rows) |
| `gcpsccbigqueryexport` | 2026-12-24, `project-to-dataset` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcolabschedule` | 2026-12-24, `notebook-gcs` (asks for `schedule_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcpiamdenypolicy` | 2026-12-24, `minimal` (asks for `deny_policy`) | provider-only settings (config-only, see the catalog rows) |
| `gcpsharedvpchost` | 2026-12-24, `project-by-literal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudbuildtrigger` | 2026-12-24, `pubsub-inline-build`, `webhook-secret`, `worker-pool-build` (asks for `trigger_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudbuildworkerpool` | 2026-12-24, `default-pool` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpdnszone` | 2026-12-24, `private-vpc`, `public-zone` (asks for `zone_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpplantonrunner` | 2026-12-24, `minimal` (asks for `email`, `member`, `secret_version`) | provider-only settings (config-only, see the catalog rows) |
| `gcpvertexaitensorboard` | 2026-12-24, `experiments-and-runs`, `minimal` (asks for `tensorboard_id`) | provider-only settings (config-only, see the catalog rows) |
| `gcptargethttpproxy` | 2026-12-24, `minimal`, `regional` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcptargethttpsproxy` | 2026-12-24, `hardened-frontend`, `minimal`, `regional` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpurlmap` | 2026-12-24, `features`, `minimal`, `regional` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpbigqueryconnection` | 2026-12-24, both scenarios (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpbinaryauthorizationattestor` | 2026-12-24, `kms-signer-created-note`, `pgp-created-note` (asks for `member`, `note_name`) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudarmorpolicy` | 2026-12-24, `basic-allowlist`, `regional-waf` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `azurebackupprotectedvm` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuredatafactoryintegrationruntime` | 2026-12-24, azure-dataflow-vnet, self-hosted-bridge, ssis-stopped (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuredatafactorylinkedservice` | 2026-12-24, blob-managed-identity, key-vault, web-anonymous (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureprivatednsresolver` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureprivatednsresolverforwardingruleset` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevirtualhub` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevirtualhubconnection` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevirtualmachine` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevirtualnetworkgateway` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevirtualnetworkgatewayconnection` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `gcpsecretmanagersecret` | 2026-12-25, `disable-destroy-window`, `minimal`, `regional` (asks for `secret_version`) | provider-only settings (config-only, see the catalog rows) |
| `gcpvertexaifeaturegroup` | 2026-12-25, `bigquery-source` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudsql` | 2026-12-25, `private-postgres`, `public-postgres` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpkmskey` | 2026-12-25, `symmetric-rotation` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpvertexaiagentengine` | 2026-12-25, `memory-bank-secrets`, `minimal` (asks for `member`, `reasoning_engine_id`, `secret_id`, `secret_version`) | provider-only settings (config-only, see the catalog rows) |
| `gcpvertexaisearchdatastore` | 2026-12-25, `custom-schema-and-parsing`, `minimal`, `website-basic-site-search` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcppubsubschema` | 2026-12-25, `minimal` (nothing asked for) | provider-only settings (config-only, see the catalog rows) |
| `gcpcloudsqluser` | 2026-12-25, `iam-service-account`, `minimal` (asks for `user_name`) | provider-only settings (config-only, see the catalog rows) |
| `azurecosmosdbmongodatabase` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecosmosdbsqldatabase` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecosmosdbsqlroleassignment` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecosmosdbsqlroledefinition` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuredataprotectionbackupinstance` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureexpressrouteport` | 2026-12-24, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurefrontdoorroute` | 2026-12-24, minimal, rule-set-attach (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurenetworkinterface` | 2026-12-24, lb-membership, minimal, two-ip-configurations (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azureexpressroutegateway` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremongocluster` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevpngateway` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurevpngatewayconnection` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurebackupprotectedfileshare` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecontainerappenvironmentcertificate` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecosmosdbmongocollection` | 2026-12-25, mongo-chain (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurecosmosdbsqlcontainer` | 2026-12-25, sql-chain (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremachinelearningonlinedeployment` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremachinelearningworkspace` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azuremongoclusteruser` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurepointtositevpngateway` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurerediscache` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurerediscacheaccesspolicy` | 2026-12-25, minimal (adopted with OpenTofu, Planton's own outputs withheld) | — |
| `azurerediscacheaccesspolicyassignment` | 2026-12-25, custom-policy-chain (adopted with OpenTofu, Planton's own outputs withheld) | — |

Kinds where an import map is **deliberately not applicable** (recorded so
absence is never mistaken for an oversight):

| Kind | Why no import map |
|-----------|-------------------|
| `kubernetesmanifest` | The kind's state is arbitrary user YAML — there is no per-kind resource schema for a blind round-trip oracle to compare against; each deployment's resource set is defined by the manifest itself. Adopting existing raw resources is done by pasting their YAML into `spec.manifest_yaml` and applying (server-side apply takes ownership of unmanaged fields). |
| `kubernetesgatewayapicrds` (and other multi-document CRD-bundle installers) | The module applies a fetched multi-document bundle with one `kubectl_manifest` per document, keyed by the SPLIT INDEX — a positional key, never identity. The composed import ID needs each document's own apiVersion/kind/name triple, and no single derivation can honestly feed three placeholders per positional address. Adopting an existing CRD install is done by applying over it (server-side apply with force_conflicts takes ownership). |
| `kubernetesistiobasecrds` | Same multi-document CRD-bundle class as `kubernetesgatewayapicrds` — the istio/base CRD bundle applies one `kubectl_manifest` per split document, positionally keyed. |
| Cloudflare, 53 kinds | 2026-12-22, OpenTofu 1.13.1 with provider 5.30.0; each kind's result is in its `e2e/proof.yaml` | `cloudflareaccountapitoken` proven on 2026-12-23, after its module stopped hashing a value Cloudflare never returns. Not proven: `cloudflareorigincacertificate` and `cloudflareauthenticatedoriginpullscertificate` (skipped, the reason is in the proof). `cloudflare_ruleset` is importable by zone only, and Access applications, groups, identity providers, service tokens and IP access rules by account only. |

## Adding a kind

1. Add the kind's resource types (with import-ID formats, or
   `not_importable_upstream_reason` for importer-less types) to the
   provider catalog if absent; declare any config-only attributes. When a
   type is listable via Cloud Control (`aws cloudcontrol list-resources
   --type-name ...` succeeds without extra parameters -- verify
   empirically, never assume), also declare its `cloud_control_type_name`:
   it is the scan-side correspondence account scanning and the mapping
   eval harness (`pkg/iac/mappingeval`) translate through.
2. Author `{kind}/v1/iac/import-map.yaml` naming each placeholder's
   derivations (prefer derivable sources; `where_to_find` is mandatory when
   nothing a person's own resource holds derives it: no derivations at all,
   or only `from_output`, `from_output_keyed_by_address` and
   `from_cluster_secret_key`, which read what a Planton deploy produced and
   resolve empty on adoption. The offline guard refuses such a value,
   `ValidateAdoptable` beside `ClearedByAdoption` and `ForAdoption`). The file's presence enrolls the kind in every
   check — nothing else to register.
3. Run the live round-trip lane
   (`PLANTON_E2E_IMPORT_ROUNDTRIP=1 go test -tags=e2e -run Test<Kind>_Terraform ./e2e/...`)
   before merging, and record the result in the ledger above.
