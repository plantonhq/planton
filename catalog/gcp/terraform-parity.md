---
title: "Terraform Parity"
description: "Measured parity of the GCP catalog against the pinned Terraform provider"
icon: "check-circle"
order: 90
---

<!-- GENERATED FILE -- DO NOT EDIT.
     Rendered from the committed provider schemas, the kind registry, the
     Terraform modules, the per-kind provider-parity manifests, the
     dispositions ledger, and the E2E profiles.
     parameters: provider=gcp ga-schema=google
     Regenerate: make generate-provider-parity-report -->

# GCP Terraform Parity

This catalog is **built for 100% Terraform parity**: every configurable
argument of the pinned Terraform provider is representable through a kind,
and every provider resource carries exactly one recorded disposition --
omission is a decision, never an accident. This page is the measurement,
generated from the same accounting that gates the repository's CI. It makes
no achieved-parity claim: a kind counts as PROVEN only when live end-to-end
runs pass on every IaC engine it runs on, and the tables below show exactly
how far that has progressed.

## Measurement baseline

| | |
|---|---|
| Provider schema (parity baseline) | `google@8.7.0` |
| Supporting schema (pinned by this catalog's modules) | `google-beta@8.7.0` |
| Kinds in the catalog | 187 |
| Distinct provider resources consumed | 313 |
| Spec fields authored across all kinds | 6422 |
| Module pins on `google` | `~> 8.3` × 187 |
| Module pins on `google-beta` | `~> 8.3` × 8 |
| Module pins on `random` | `~> 3.6` × 1 |
| Module pins on `time` | `~> 0.13` × 1 |

The GA provider is the parity baseline. Capability that exists only in a
secondary channel (for Google, the `google-beta` provider) enters per kind
through the admission list (`pkg/providerparity/admissions/`), never
wholesale: one entry per resource per kind, with the reason and where its
promotion to the baseline is tracked. The accounting reads the list -- an
admitted resource is measured against its channel's schema, an unadmitted
secondary-channel resource is a finding, and an admitted resource the
baseline serves at the pin is a stale admission.

## Secondary-channel admissions

| Resource | Channel | Kind | Reason | Promotion tracked at |
|---|---|---|---|---|
| `google_firebase_android_app` | `google-beta` | GcpFirebaseAndroidApp | The Android app registration (projects.androidApps on the Firebase Management API) is published only in the beta provider at the pin -- the GA provider has no code under services/firebase; the kind cannot exist without it. | hashicorp/terraform-provider-google: the appearance of google/services/firebase/resource_firebase_android_app.go (the GA promotion of the firebase service); until then google-beta/services/firebase/ is the only home. |
| `google_firebase_apple_app` | `google-beta` | GcpFirebaseAppleApp | The Apple app registration (projects.iosApps on the Firebase Management API) is published only in the beta provider at the pin -- the GA provider has no code under services/firebase; the kind cannot exist without it. | hashicorp/terraform-provider-google: the appearance of google/services/firebase/resource_firebase_apple_app.go (the GA promotion of the firebase service); until then google-beta/services/firebase/ is the only home. |
| `google_firebase_project` | `google-beta` | GcpFirebaseProject | Firebase enablement (projects.addFirebase on the Firebase Management API) is published only in the beta provider at the pin -- the GA provider has no code under services/firebase; the kind cannot exist without it. | hashicorp/terraform-provider-google: the appearance of google/services/firebase/resource_firebase_project.go (the GA promotion of the firebase service); until then google-beta/services/firebase/ is the only home. |
| `google_firebase_storage_default_bucket` | `google-beta` | GcpFirebaseProject | The default Cloud Storage for Firebase bucket (projects.defaultBucket on the Firebase Storage API) is published only in the beta provider at the pin; the GA provider has no code under services/firebasestorage. | hashicorp/terraform-provider-google: the appearance of google/services/firebasestorage/resource_firebase_storage_default_bucket.go (the GA promotion of the firebasestorage service). |
| `google_firebase_web_app` | `google-beta` | GcpFirebaseWebApp | The web app registration (projects.webApps on the Firebase Management API) is published only in the beta provider at the pin -- the GA provider has no code under services/firebase; the kind cannot exist without it. | hashicorp/terraform-provider-google: the appearance of google/services/firebase/resource_firebase_web_app.go (the GA promotion of the firebase service); until then google-beta/services/firebase/ is the only home. |
| `google_project_service_identity` | `google-beta` | GcpCertManagerIssuanceConfig | The Certificate Manager service agent (services.generateServiceIdentity on the Service Usage v1beta1 API) is created only through the beta provider at the pin -- the GA provider registers no google_project_service_identity. Google refuses an issuance config unless that agent holds roles/privateca.certificateRequester on the pool, and creates the agent only on request, so the kind cannot deploy without it. | hashicorp/terraform-provider-google: google/services/resourcemanager/resource_project_service_identity.go gaining its implementation (at the pin it is an empty generated stub in the GA provider, which follows the Service Usage generateServiceIdentity method reaching v1); until then google-beta/services/resourcemanager/ is its only home. |
| `google_project_service_identity` | `google-beta` | GcpEventarcTrigger | The Eventarc service agent (services.generateServiceIdentity on the Service Usage v1beta1 API) is created only through the beta provider at the pin -- the GA provider registers no google_project_service_identity. Google makes the agent lazily after the API is turned on and refuses a trigger or channel until it is ready, so a kind that did not ask for it would fail its first deploy in a fresh project. | hashicorp/terraform-provider-google: google/services/resourcemanager/resource_project_service_identity.go gaining its implementation (at the pin it is an empty generated stub in the GA provider, which follows the Service Usage generateServiceIdentity method reaching v1); until then google-beta/services/resourcemanager/ is its only home. |
| `google_tpu_v2_queued_resource` | `google-beta` | GcpTpuQueuedResource | The Cloud TPU queued resource (projects.locations.queuedResources on the Cloud TPU API) -- Google's way to wait for scarce TPU capacity -- is published only in the beta provider at the pin; the GA provider has no code under services/tpuv2. | hashicorp/terraform-provider-google: the appearance of google/services/tpuv2/resource_tpu_v2_queued_resource.go (the GA promotion of the tpuv2 service); until then google-beta/services/tpuv2/ is the only home. |
| `google_tpu_v2_vm` | `google-beta` | GcpTpuVm | The Cloud TPU VM (projects.locations.nodes on the Cloud TPU API) is published only in the beta provider at the pin -- the GA provider has no code under services/tpuv2, and the GA google_tpu_node it once had was removed in 7.0.0; the kind cannot exist without it. | hashicorp/terraform-provider-google: the appearance of google/services/tpuv2/resource_tpu_v2_vm.go (the GA promotion of the tpuv2 service); until then google-beta/services/tpuv2/ is the only home. |

## The provider block

Parity covers the provider's own configuration block -- credentials,
role-assumption chains, default tags, endpoint overrides, retry tuning --
under the same total-accounting rule as resources: every configurable,
non-deprecated provider-block argument is matched to a provider-config
field, mapped by recorded judgment, owned by the modules by recorded
judgment, or excluded with a recorded reason -- and arguments set inside
catalog modules' own provider blocks must carry that judgment too.

| Provider-block args | Matched | Mapped | Module-owned | Excluded | Open gaps | Accounted |
|---|---|---|---|---|---|---|
| 208 | 1 | 4 | 3 | 200 | 0 | ✅ |

## Depth: per-kind accounting

Every configurable, non-deprecated provider argument of a kind's consumed
resources must be matched to a spec field, mapped by recorded judgment, or
excluded with a recorded reason -- and every spec field must reach provider
surface. **Accounted** means both directions hold with zero unexplained
gaps. **Proven** means live end-to-end runs passed on every IaC engine the kind runs on.

**170 of 187 kinds are at total accounting; 180 proven live.**

| Kind | Provider args | Matched | Mapped | Excluded | Open gaps | Accounted | Proven |
|---|---|---|---|---|---|---|---|
| GcpAddress | 16 | 14 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpAlloydbCluster | 79 | 46 | 21 | 12 | 0 | ✅ | ✅ pulumi, terraform |
| GcpAlloydbInstance | 30 | 22 | 8 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpAlloydbUser | 8 | 6 | 0 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpApiKey | 13 | 10 | 2 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpArtifactRegistryRepo | 53 | 34 | 12 | 7 | 0 | ✅ | ✅ pulumi, terraform |
| GcpBackendBucket | 29 | 22 | 6 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpBackendService | 226 | 174 | 45 | 5 | 2 | ❌ | ✅ pulumi, terraform |
| GcpBigQueryCapacityCommitment | 9 | 8 | 1 | 0 | 0 | ✅ | — |
| GcpBigQueryConnection | 32 | 22 | 8 | 0 | 3 | ❌ | ✅ pulumi, terraform |
| GcpBigQueryDataset | 39 | 33 | 6 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpBigQueryReservation | 19 | 11 | 8 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpBigQueryReservationGroup | 4 | 2 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpBigQueryTable | 98 | 86 | 12 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpBigtableInstance | 19 | 6 | 13 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpBigtableTable | 23 | 8 | 14 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpBillingBudget | 29 | 24 | 5 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpBinaryAuthorizationAttestor | 20 | 11 | 9 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpBinaryAuthorizationPolicy | 12 | 10 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCertManagerCert | 14 | 10 | 2 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCertManagerDnsAuthorization | 8 | 6 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCertManagerIssuanceConfig | 10 | 7 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCertManagerTrustConfig | 9 | 4 | 5 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCertificateMap | 14 | 4 | 9 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudArmorPolicy | 120 | 26 | 93 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudBuildConnection | 32 | 30 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudBuildRepository | 7 | 4 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudBuildTrigger | 131 | 110 | 18 | 3 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudBuildWorkerPool | 14 | 12 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudComposerEnvironment | 89 | 3 | 67 | 19 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudComposerUserWorkloadsConfigMap | 6 | 4 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudComposerUserWorkloadsSecret | 6 | 4 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudFunction | 75 | 43 | 17 | 15 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudIdentityGroup | 15 | 6 | 8 | 1 | 0 | ✅ | — |
| GcpCloudRun | 153 | 32 | 101 | 14 | 7 | ❌ | ✅ pulumi, terraform |
| GcpCloudRunDomainMapping | 10 | 1 | 9 | 0 | 0 | ✅ | — |
| GcpCloudRunJob | 84 | 10 | 63 | 9 | 2 | ❌ | ✅ pulumi, terraform |
| GcpCloudRunWorkerPool | 97 | 16 | 68 | 13 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudSchedulerJob | 32 | 29 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudSql | 149 | 43 | 99 | 6 | 1 | ❌ | ✅ pulumi, terraform |
| GcpCloudSqlDatabase | 6 | 4 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudSqlUser | 14 | 10 | 2 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpCloudTasksQueue | 29 | 22 | 7 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpColabRuntime | 10 | 7 | 3 | 0 | 0 | ✅ | — |
| GcpColabRuntimeTemplate | 26 | 20 | 6 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpColabSchedule | 58 | 11 | 45 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpComputeDisk | 40 | 18 | 14 | 4 | 4 | ❌ | ✅ pulumi, terraform |
| GcpComputeImage | 41 | 21 | 12 | 8 | 0 | ✅ | ✅ pulumi, terraform |
| GcpComputeInstance | 129 | 50 | 63 | 12 | 4 | ❌ | ✅ pulumi, terraform |
| GcpComputeMig | 423 | 70 | 316 | 29 | 10 | ❌ | ✅ pulumi, terraform |
| GcpDataprocAutoscalingPolicy | 16 | 15 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDataprocCluster | 172 | 89 | 77 | 0 | 12 | ❌ | ✅ pulumi, terraform |
| GcpDatastreamConnectionProfile | 60 | 58 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDatastreamPrivateConnection | 10 | 9 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDatastreamStream | 169 | 160 | 9 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDeliveryPipeline | 123 | 116 | 6 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDeployCustomTargetType | 26 | 24 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDeployPolicy | 39 | 37 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDeployTarget | 33 | 31 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDialogflowCxAgent | 163 | 138 | 15 | 10 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDialogflowCxSecuritySettings | 16 | 14 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDnsRecord | 49 | 43 | 6 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDnsZone | 23 | 18 | 2 | 3 | 0 | ✅ | ✅ pulumi, terraform |
| GcpDocumentAiProcessor | 8 | 5 | 2 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpEventarcMessageBus | 58 | 12 | 44 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpEventarcTrigger | 35 | 22 | 12 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpFilestoreInstance | 36 | 14 | 22 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpFirebaseAndroidApp | 15 | 9 | 4 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpFirebaseAppleApp | 20 | 12 | 5 | 3 | 0 | ✅ | ✅ pulumi, terraform |
| GcpFirebaseProject | 13 | 5 | 8 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpFirebaseWebApp | 17 | 9 | 5 | 3 | 0 | ✅ | ✅ pulumi, terraform |
| GcpFirestoreBackupSchedule | 6 | 4 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpFirestoreDatabase | 15 | 11 | 4 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpFirestoreField | 10 | 9 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpFirestoreIndex | 18 | 16 | 1 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpFirewallRule | 20 | 13 | 7 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpFolder | 5 | 4 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpGcsBucket | 78 | 39 | 31 | 8 | 0 | ✅ | ✅ pulumi, terraform |
| GcpGcsBucketIamMember | 6 | 6 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpGkeCluster | 538 | 63 | 147 | 328 | 0 | ✅ | ✅ pulumi, terraform |
| GcpGkeFleet | 10 | 5 | 2 | 3 | 0 | ✅ | ✅ pulumi, terraform |
| GcpGkeFleetFeature | 126 | 91 | 24 | 11 | 0 | ✅ | ✅ pulumi, terraform |
| GcpGkeFleetMembership | 7 | 4 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpGkeFleetScope | 28 | 15 | 11 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpGkeNodePool | 185 | 129 | 54 | 0 | 3 | ❌ | ✅ pulumi, terraform |
| GcpGkeWorkloadIdentityBinding | 6 | 3 | 0 | 3 | 0 | ✅ | ✅ pulumi, terraform |
| GcpGlobalAddress | 11 | 9 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpGlobalForwardingRule | 51 | 43 | 8 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpHaVpnConnection | 84 | 40 | 25 | 19 | 0 | ✅ | ✅ pulumi, terraform |
| GcpHaVpnGateway | 30 | 11 | 16 | 3 | 0 | ✅ | ✅ pulumi, terraform |
| GcpHealthCheck | 100 | 14 | 86 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpHierarchicalFirewallPolicy | 37 | 29 | 6 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpIamCustomRole | 7 | 6 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpIamDenyPolicy | 13 | 11 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpIamOauthClient | 18 | 12 | 3 | 3 | 0 | ✅ | ✅ pulumi, terraform |
| GcpIdentityPlatformConfig | 55 | 42 | 10 | 3 | 0 | ✅ | ✅ pulumi, terraform |
| GcpIdentityPlatformTenant | 36 | 24 | 6 | 6 | 0 | ✅ | ✅ pulumi, terraform |
| GcpKmsAutokeyConfig | 7 | 5 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpKmsKey | 12 | 10 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpKmsKeyHandle | 4 | 2 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpKmsKeyIamMember | 6 | 6 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpKmsKeyRing | 3 | 1 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpLogBucket | 60 | 38 | 17 | 5 | 0 | ✅ | ✅ pulumi, terraform |
| GcpLogMetric | 23 | 21 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpLoggingSink | 54 | 38 | 16 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpManagedKafkaAcl | 9 | 8 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpManagedKafkaCluster | 15 | 7 | 6 | 1 | 1 | ❌ | ✅ pulumi, terraform |
| GcpManagedKafkaConnectCluster | 10 | 7 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpManagedKafkaConnector | 8 | 7 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpManagedKafkaTopic | 8 | 7 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpManagedSslCertificate | 6 | 2 | 3 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpMemorystoreInstance | 39 | 30 | 6 | 3 | 0 | ✅ | ✅ pulumi, terraform |
| GcpModelArmorFloorSetting | 19 | 13 | 6 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpModelArmorTemplate | 25 | 22 | 2 | 0 | 1 | ❌ | ✅ pulumi, terraform |
| GcpMonitoringAlertPolicy | 70 | 68 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpMonitoringDashboard | 3 | 2 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpMonitoringNotificationChannel | 18 | 9 | 3 | 6 | 0 | ✅ | ✅ pulumi, terraform |
| GcpMonitoringSlo | 53 | 9 | 44 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpMonitoringUptimeCheck | 38 | 33 | 3 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpNetworkEndpointGroup | 28 | 15 | 11 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpNetworkFirewallPolicy | 87 | 63 | 20 | 4 | 0 | ✅ | ✅ pulumi, terraform |
| GcpOrgPolicy | 27 | 1 | 26 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpOrgPolicyCustomConstraint | 9 | 7 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpPlantonRunner | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpPrivateCaCertificate | 59 | 54 | 3 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpPrivateCaCertificateAuthority | 67 | 62 | 3 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpPrivateCaCertificateTemplate | 49 | 45 | 2 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpPrivateCaPool | 57 | 51 | 4 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpProject | 14 | 5 | 5 | 4 | 0 | ✅ | ✅ pulumi, terraform |
| GcpProjectIamMember | 6 | 5 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpPscServiceAttachment | 20 | 14 | 4 | 1 | 1 | ❌ | ✅ pulumi, terraform |
| GcpPubSubSchema | 5 | 3 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpPubSubSubscription | 45 | 42 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpPubSubTopic | 46 | 43 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpPubSubTopicIamMember | 7 | 3 | 0 | 4 | 0 | ✅ | ✅ pulumi, terraform |
| GcpRedisCluster | 36 | 29 | 4 | 3 | 0 | ✅ | ✅ pulumi, terraform |
| GcpRedisClusterEndpointSet | 10 | 2 | 8 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpRedisInstance | 32 | 24 | 6 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpRegionNetworkEndpointGroup | 18 | 16 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpRouterNat | 54 | 28 | 21 | 5 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSccBigQueryExport | 22 | 18 | 3 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSccMuteConfig | 21 | 18 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSccNotificationConfig | 21 | 15 | 6 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSecretManagerSecret | 65 | 35 | 16 | 10 | 4 | ❌ | ✅ pulumi, terraform |
| GcpServerlessVpcConnector | 13 | 9 | 2 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpServiceAccount | 26 | 11 | 5 | 10 | 0 | ✅ | ✅ pulumi, terraform |
| GcpServiceAccountIamMember | 6 | 6 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpServiceConnectionPolicy | 12 | 9 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpServiceNetworkingConnection | 5 | 5 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSharedVpcHost | 2 | 1 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSharedVpcServiceProject | 3 | 1 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSpannerBackupSchedule | 12 | 7 | 5 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSpannerDatabase | 12 | 10 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSpannerInstance | 28 | 21 | 7 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSslCertificate | 19 | 9 | 4 | 6 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSslPolicy | 17 | 13 | 4 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpSubnetwork | 29 | 22 | 7 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpTagBinding | 7 | 5 | 2 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpTagKey | 7 | 6 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpTagValue | 4 | 3 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpTargetHttpProxy | 14 | 10 | 4 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpTargetHttpsProxy | 25 | 21 | 4 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpTpuQueuedResource | 14 | 2 | 11 | 1 | 0 | ✅ | — |
| GcpTpuVm | 31 | 27 | 4 | 0 | 0 | ✅ | — |
| GcpUrlMap | 558 | 124 | 429 | 1 | 4 | ❌ | ✅ pulumi, terraform |
| GcpVectorSearchCollection | 31 | 18 | 13 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiAgentEngine | 104 | 50 | 41 | 13 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiDataset | 7 | 4 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiDeployedIndex | 16 | 12 | 4 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiEndpoint | 19 | 8 | 9 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiFeatureGroup | 16 | 7 | 9 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiFeatureOnlineStore | 28 | 19 | 9 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiIndex | 18 | 5 | 13 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiIndexEndpoint | 13 | 10 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiModelGardenDeployment | 90 | 87 | 3 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiNotebook | 46 | 9 | 36 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiPersistentResource | 23 | 19 | 4 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiRagEngineConfig | 6 | 1 | 5 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiSearchDataConnector | 34 | 27 | 1 | 0 | 6 | ❌ | — |
| GcpVertexAiSearchDataStore | 55 | 23 | 32 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVertexAiSearchEngine | 160 | 124 | 29 | 2 | 5 | ❌ | ✅ pulumi, terraform |
| GcpVertexAiTensorboard | 25 | 11 | 12 | 2 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVpcNetwork | 17 | 10 | 6 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpVpcPeering | 17 | 14 | 2 | 1 | 0 | ✅ | ✅ pulumi, terraform |
| GcpWorkflow | 23 | 10 | 5 | 8 | 0 | ✅ | ✅ pulumi, terraform |
| GcpWorkloadIdentityPool | 16 | 15 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| GcpWorkloadIdentityPoolProvider | 16 | 15 | 1 | 0 | 0 | ✅ | ✅ pulumi, terraform |

## Breadth: every GA resource, one disposition

All resources of `google@8.7.0` land in exactly one class:

| Disposition | Resources | Meaning |
|---|---|---|
| Modeled | 302 | consumed by a kind's Terraform module today |
| IAM-covered | 26 | authoritative per-resource IAM forms (binding, policy) of a resource a kind already grants on additively; deliberately not modeled |
| IAM not offered per resource | 390 | per-resource IAM triplets for resources no kind grants on yet; access goes through a grant at a broader scope (the project or account) |
| Composed | 6 | capability covered through an existing kind's surface rather than a kind of its own |
| Planned | 0 | judged to be covered by a planned kind or planned composition, not built yet |
| Deferred | 575 | deliberately not offered, each with the recorded reason |
| Excluded as deprecated | 68 | deprecated or superseded provider surface |
| UNDISPOSITIONED | 8 | awaiting recorded judgment -- carried loudly in the CI baseline |
| **Total** | **1375** | |

## The enumerated record

The full per-resource record, so the accounting above is verifiable
rather than trusted.

### Modeled (302)

| Resource | Consuming kinds |
|---|---|
| `google_alloydb_cluster` | consumed by GcpAlloydbCluster |
| `google_alloydb_instance` | consumed by GcpAlloydbCluster, GcpAlloydbInstance |
| `google_alloydb_user` | consumed by GcpAlloydbUser |
| `google_apikeys_key` | consumed by GcpApiKey |
| `google_artifact_registry_repository` | consumed by GcpArtifactRegistryRepo |
| `google_artifact_registry_repository_iam_member` | consumed by GcpArtifactRegistryRepo |
| `google_bigquery_capacity_commitment` | consumed by GcpBigQueryCapacityCommitment |
| `google_bigquery_connection` | consumed by GcpBigQueryConnection |
| `google_bigquery_dataset` | consumed by GcpBigQueryDataset |
| `google_bigquery_reservation` | consumed by GcpBigQueryReservation |
| `google_bigquery_reservation_assignment` | consumed by GcpBigQueryReservation |
| `google_bigquery_reservation_group` | consumed by GcpBigQueryReservationGroup |
| `google_bigquery_table` | consumed by GcpBigQueryTable |
| `google_bigtable_gc_policy` | consumed by GcpBigtableTable |
| `google_bigtable_instance` | consumed by GcpBigtableInstance |
| `google_bigtable_table` | consumed by GcpBigtableTable |
| `google_billing_budget` | consumed by GcpBillingBudget |
| `google_binary_authorization_attestor` | consumed by GcpBinaryAuthorizationAttestor |
| `google_binary_authorization_policy` | consumed by GcpBinaryAuthorizationPolicy |
| `google_certificate_manager_certificate` | consumed by GcpCertManagerCert |
| `google_certificate_manager_certificate_issuance_config` | consumed by GcpCertManagerIssuanceConfig |
| `google_certificate_manager_certificate_map` | consumed by GcpCertificateMap |
| `google_certificate_manager_certificate_map_entry` | consumed by GcpCertificateMap |
| `google_certificate_manager_dns_authorization` | consumed by GcpCertManagerDnsAuthorization |
| `google_certificate_manager_trust_config` | consumed by GcpCertManagerTrustConfig |
| `google_cloud_identity_group` | consumed by GcpCloudIdentityGroup |
| `google_cloud_identity_group_membership` | consumed by GcpCloudIdentityGroup |
| `google_cloud_run_domain_mapping` | consumed by GcpCloudRunDomainMapping |
| `google_cloud_run_service_iam_member` | consumed by GcpCloudFunction |
| `google_cloud_run_v2_job` | consumed by GcpCloudRunJob |
| `google_cloud_run_v2_service` | consumed by GcpCloudRun, GcpPlantonRunner |
| `google_cloud_run_v2_service_iam_member` | consumed by GcpCloudRun |
| `google_cloud_run_v2_worker_pool` | consumed by GcpCloudRunWorkerPool |
| `google_cloud_scheduler_job` | consumed by GcpCloudSchedulerJob |
| `google_cloud_tasks_queue` | consumed by GcpCloudTasksQueue |
| `google_cloudbuild_trigger` | consumed by GcpCloudBuildTrigger |
| `google_cloudbuild_worker_pool` | consumed by GcpCloudBuildWorkerPool |
| `google_cloudbuildv2_connection` | consumed by GcpCloudBuildConnection |
| `google_cloudbuildv2_repository` | consumed by GcpCloudBuildRepository |
| `google_clouddeploy_automation` | consumed by GcpDeliveryPipeline |
| `google_clouddeploy_custom_target_type` | consumed by GcpDeployCustomTargetType |
| `google_clouddeploy_delivery_pipeline` | consumed by GcpDeliveryPipeline |
| `google_clouddeploy_deploy_policy` | consumed by GcpDeployPolicy |
| `google_clouddeploy_target` | consumed by GcpDeployTarget |
| `google_cloudfunctions2_function` | consumed by GcpCloudFunction |
| `google_colab_runtime` | consumed by GcpColabRuntime |
| `google_colab_runtime_template` | consumed by GcpColabRuntimeTemplate |
| `google_colab_schedule` | consumed by GcpColabSchedule |
| `google_composer_environment` | consumed by GcpCloudComposerEnvironment |
| `google_composer_user_workloads_config_map` | consumed by GcpCloudComposerUserWorkloadsConfigMap |
| `google_composer_user_workloads_secret` | consumed by GcpCloudComposerUserWorkloadsSecret |
| `google_compute_address` | consumed by GcpAddress |
| `google_compute_autoscaler` | consumed by GcpComputeMig |
| `google_compute_backend_bucket` | consumed by GcpBackendBucket |
| `google_compute_backend_bucket_signed_url_key` | consumed by GcpBackendBucket |
| `google_compute_backend_service` | consumed by GcpBackendService |
| `google_compute_backend_service_signed_url_key` | consumed by GcpBackendService |
| `google_compute_disk` | consumed by GcpComputeDisk |
| `google_compute_external_vpn_gateway` | consumed by GcpHaVpnConnection |
| `google_compute_firewall` | consumed by GcpFirewallRule |
| `google_compute_firewall_policy` | consumed by GcpHierarchicalFirewallPolicy |
| `google_compute_firewall_policy_association` | consumed by GcpHierarchicalFirewallPolicy |
| `google_compute_firewall_policy_rule` | consumed by GcpHierarchicalFirewallPolicy |
| `google_compute_forwarding_rule` | consumed by GcpGlobalForwardingRule |
| `google_compute_global_address` | consumed by GcpGlobalAddress |
| `google_compute_global_forwarding_rule` | consumed by GcpGlobalForwardingRule |
| `google_compute_global_network_endpoint` | consumed by GcpNetworkEndpointGroup |
| `google_compute_global_network_endpoint_group` | consumed by GcpNetworkEndpointGroup |
| `google_compute_ha_vpn_gateway` | consumed by GcpHaVpnGateway |
| `google_compute_health_check` | consumed by GcpHealthCheck |
| `google_compute_image` | consumed by GcpComputeImage |
| `google_compute_instance` | consumed by GcpComputeInstance |
| `google_compute_instance_group_manager` | consumed by GcpComputeMig |
| `google_compute_instance_template` | consumed by GcpComputeMig |
| `google_compute_managed_ssl_certificate` | consumed by GcpManagedSslCertificate |
| `google_compute_network` | consumed by GcpVpcNetwork |
| `google_compute_network_edge_security_service` | consumed by GcpCloudArmorPolicy |
| `google_compute_network_endpoint_group` | consumed by GcpNetworkEndpointGroup |
| `google_compute_network_endpoints` | consumed by GcpNetworkEndpointGroup |
| `google_compute_network_firewall_policy` | consumed by GcpNetworkFirewallPolicy |
| `google_compute_network_firewall_policy_association` | consumed by GcpNetworkFirewallPolicy |
| `google_compute_network_firewall_policy_rule` | consumed by GcpNetworkFirewallPolicy |
| `google_compute_network_peering` | consumed by GcpVpcPeering |
| `google_compute_network_peering_routes_config` | consumed by GcpVpcPeering |
| `google_compute_per_instance_config` | consumed by GcpComputeMig |
| `google_compute_region_autoscaler` | consumed by GcpComputeMig |
| `google_compute_region_backend_service` | consumed by GcpBackendService |
| `google_compute_region_health_check` | consumed by GcpHealthCheck |
| `google_compute_region_instance_group_manager` | consumed by GcpComputeMig |
| `google_compute_region_instance_template` | consumed by GcpComputeMig |
| `google_compute_region_network_endpoint_group` | consumed by GcpRegionNetworkEndpointGroup |
| `google_compute_region_network_firewall_policy` | consumed by GcpNetworkFirewallPolicy |
| `google_compute_region_network_firewall_policy_association` | consumed by GcpNetworkFirewallPolicy |
| `google_compute_region_network_firewall_policy_rule` | consumed by GcpNetworkFirewallPolicy |
| `google_compute_region_per_instance_config` | consumed by GcpComputeMig |
| `google_compute_region_resize_request` | consumed by GcpComputeMig |
| `google_compute_region_security_policy` | consumed by GcpCloudArmorPolicy |
| `google_compute_region_ssl_certificate` | consumed by GcpSslCertificate |
| `google_compute_region_ssl_policy` | consumed by GcpSslPolicy |
| `google_compute_region_target_http_proxy` | consumed by GcpTargetHttpProxy |
| `google_compute_region_target_https_proxy` | consumed by GcpTargetHttpsProxy |
| `google_compute_region_url_map` | consumed by GcpUrlMap |
| `google_compute_resize_request` | consumed by GcpComputeMig |
| `google_compute_router` | consumed by GcpHaVpnGateway, GcpRouterNat |
| `google_compute_router_interface` | consumed by GcpHaVpnConnection |
| `google_compute_router_nat` | consumed by GcpRouterNat |
| `google_compute_router_peer` | consumed by GcpHaVpnConnection |
| `google_compute_security_policy` | consumed by GcpCloudArmorPolicy |
| `google_compute_service_attachment` | consumed by GcpPscServiceAttachment |
| `google_compute_shared_vpc_host_project` | consumed by GcpSharedVpcHost |
| `google_compute_shared_vpc_service_project` | consumed by GcpSharedVpcServiceProject |
| `google_compute_ssl_certificate` | consumed by GcpSslCertificate |
| `google_compute_ssl_policy` | consumed by GcpSslPolicy |
| `google_compute_subnetwork` | consumed by GcpSubnetwork |
| `google_compute_target_http_proxy` | consumed by GcpTargetHttpProxy |
| `google_compute_target_https_proxy` | consumed by GcpTargetHttpsProxy |
| `google_compute_url_map` | consumed by GcpUrlMap |
| `google_compute_vpn_tunnel` | consumed by GcpHaVpnConnection |
| `google_container_analysis_note` | consumed by GcpBinaryAuthorizationAttestor |
| `google_container_analysis_note_iam_member` | consumed by GcpBinaryAuthorizationAttestor |
| `google_container_cluster` | consumed by GcpGkeCluster |
| `google_container_node_pool` | consumed by GcpGkeNodePool |
| `google_dataproc_autoscaling_policy` | consumed by GcpDataprocAutoscalingPolicy |
| `google_dataproc_cluster` | consumed by GcpDataprocCluster |
| `google_datastream_connection_profile` | consumed by GcpDatastreamConnectionProfile |
| `google_datastream_private_connection` | consumed by GcpDatastreamPrivateConnection |
| `google_datastream_stream` | consumed by GcpDatastreamStream |
| `google_dialogflow_cx_agent` | consumed by GcpDialogflowCxAgent |
| `google_dialogflow_cx_environment` | consumed by GcpDialogflowCxAgent |
| `google_dialogflow_cx_generative_settings` | consumed by GcpDialogflowCxAgent |
| `google_dialogflow_cx_security_settings` | consumed by GcpDialogflowCxSecuritySettings |
| `google_dialogflow_cx_tool` | consumed by GcpDialogflowCxAgent |
| `google_dialogflow_cx_tool_version` | consumed by GcpDialogflowCxAgent |
| `google_dialogflow_cx_version` | consumed by GcpDialogflowCxAgent |
| `google_dialogflow_cx_webhook` | consumed by GcpDialogflowCxAgent |
| `google_discovery_engine_assistant` | consumed by GcpVertexAiSearchEngine |
| `google_discovery_engine_chat_engine` | consumed by GcpVertexAiSearchEngine |
| `google_discovery_engine_control` | consumed by GcpVertexAiSearchEngine |
| `google_discovery_engine_data_connector` | consumed by GcpVertexAiSearchDataConnector |
| `google_discovery_engine_data_store` | consumed by GcpVertexAiSearchDataStore |
| `google_discovery_engine_recommendation_engine` | consumed by GcpVertexAiSearchEngine |
| `google_discovery_engine_schema` | consumed by GcpVertexAiSearchDataStore |
| `google_discovery_engine_search_engine` | consumed by GcpVertexAiSearchEngine |
| `google_discovery_engine_serving_config` | consumed by GcpVertexAiSearchEngine |
| `google_discovery_engine_sitemap` | consumed by GcpVertexAiSearchDataStore |
| `google_discovery_engine_target_site` | consumed by GcpVertexAiSearchDataStore |
| `google_discovery_engine_widget_config` | consumed by GcpVertexAiSearchEngine |
| `google_dns_managed_zone` | consumed by GcpDnsZone |
| `google_dns_record_set` | consumed by GcpDnsRecord |
| `google_document_ai_processor` | consumed by GcpDocumentAiProcessor |
| `google_document_ai_processor_default_version` | consumed by GcpDocumentAiProcessor |
| `google_eventarc_channel` | consumed by GcpEventarcTrigger |
| `google_eventarc_enrollment` | consumed by GcpEventarcMessageBus |
| `google_eventarc_google_api_source` | consumed by GcpEventarcMessageBus |
| `google_eventarc_google_channel_config` | consumed by GcpEventarcTrigger |
| `google_eventarc_message_bus` | consumed by GcpEventarcMessageBus |
| `google_eventarc_pipeline` | consumed by GcpEventarcMessageBus |
| `google_eventarc_trigger` | consumed by GcpEventarcTrigger |
| `google_filestore_instance` | consumed by GcpFilestoreInstance |
| `google_firebase_app_check_app_attest_config` | consumed by GcpFirebaseAppleApp |
| `google_firebase_app_check_debug_token` | consumed by GcpFirebaseAndroidApp, GcpFirebaseAppleApp, GcpFirebaseWebApp |
| `google_firebase_app_check_device_check_config` | consumed by GcpFirebaseAppleApp |
| `google_firebase_app_check_play_integrity_config` | consumed by GcpFirebaseAndroidApp |
| `google_firebase_app_check_recaptcha_enterprise_config` | consumed by GcpFirebaseWebApp |
| `google_firebase_app_check_recaptcha_v3_config` | consumed by GcpFirebaseWebApp |
| `google_firebase_app_check_resource_policy` | consumed by GcpFirebaseProject |
| `google_firebase_app_check_service_config` | consumed by GcpFirebaseProject |
| `google_firestore_backup_schedule` | consumed by GcpFirestoreBackupSchedule |
| `google_firestore_database` | consumed by GcpFirestoreDatabase |
| `google_firestore_field` | consumed by GcpFirestoreField |
| `google_firestore_index` | consumed by GcpFirestoreIndex |
| `google_folder` | consumed by GcpFolder |
| `google_gke_hub_feature` | consumed by GcpGkeFleetFeature |
| `google_gke_hub_feature_membership` | consumed by GcpGkeFleetFeature |
| `google_gke_hub_fleet` | consumed by GcpGkeFleet |
| `google_gke_hub_membership` | consumed by GcpGkeFleetMembership |
| `google_gke_hub_membership_binding` | consumed by GcpGkeFleetScope |
| `google_gke_hub_namespace` | consumed by GcpGkeFleetScope |
| `google_gke_hub_scope` | consumed by GcpGkeFleetScope |
| `google_gke_hub_scope_rbac_role_binding` | consumed by GcpGkeFleetScope |
| `google_iam_deny_policy` | consumed by GcpIamDenyPolicy |
| `google_iam_oauth_client` | consumed by GcpIamOauthClient |
| `google_iam_oauth_client_credential` | consumed by GcpIamOauthClient |
| `google_iam_workload_identity_pool` | consumed by GcpWorkloadIdentityPool |
| `google_iam_workload_identity_pool_provider` | consumed by GcpWorkloadIdentityPoolProvider |
| `google_identity_platform_config` | consumed by GcpIdentityPlatformConfig |
| `google_identity_platform_default_supported_idp_config` | consumed by GcpIdentityPlatformConfig |
| `google_identity_platform_inbound_saml_config` | consumed by GcpIdentityPlatformConfig |
| `google_identity_platform_oauth_idp_config` | consumed by GcpIdentityPlatformConfig |
| `google_identity_platform_tenant` | consumed by GcpIdentityPlatformTenant |
| `google_identity_platform_tenant_default_supported_idp_config` | consumed by GcpIdentityPlatformTenant |
| `google_identity_platform_tenant_inbound_saml_config` | consumed by GcpIdentityPlatformTenant |
| `google_identity_platform_tenant_oauth_idp_config` | consumed by GcpIdentityPlatformTenant |
| `google_kms_autokey_config` | consumed by GcpKmsAutokeyConfig |
| `google_kms_crypto_key` | consumed by GcpKmsKey |
| `google_kms_crypto_key_iam_member` | consumed by GcpKmsKeyIamMember |
| `google_kms_key_handle` | consumed by GcpKmsKeyHandle |
| `google_kms_key_ring` | consumed by GcpKmsKeyRing |
| `google_kms_project_autokey_config` | consumed by GcpKmsAutokeyConfig |
| `google_logging_billing_account_bucket_config` | consumed by GcpLogBucket |
| `google_logging_billing_account_sink` | consumed by GcpLoggingSink |
| `google_logging_folder_bucket_config` | consumed by GcpLogBucket |
| `google_logging_folder_settings` | consumed by GcpLogBucket |
| `google_logging_folder_sink` | consumed by GcpLoggingSink |
| `google_logging_linked_dataset` | consumed by GcpLogBucket |
| `google_logging_log_view` | consumed by GcpLogBucket |
| `google_logging_metric` | consumed by GcpLogMetric |
| `google_logging_organization_bucket_config` | consumed by GcpLogBucket |
| `google_logging_organization_settings` | consumed by GcpLogBucket |
| `google_logging_organization_sink` | consumed by GcpLoggingSink |
| `google_logging_project_bucket_config` | consumed by GcpLogBucket |
| `google_logging_project_sink` | consumed by GcpLoggingSink |
| `google_managed_kafka_acl` | consumed by GcpManagedKafkaAcl |
| `google_managed_kafka_cluster` | consumed by GcpManagedKafkaCluster |
| `google_managed_kafka_connect_cluster` | consumed by GcpManagedKafkaConnectCluster |
| `google_managed_kafka_connector` | consumed by GcpManagedKafkaConnector |
| `google_managed_kafka_topic` | consumed by GcpManagedKafkaTopic |
| `google_memorystore_instance` | consumed by GcpMemorystoreInstance |
| `google_model_armor_floorsetting` | consumed by GcpModelArmorFloorSetting |
| `google_model_armor_template` | consumed by GcpModelArmorTemplate |
| `google_monitoring_alert_policy` | consumed by GcpMonitoringAlertPolicy |
| `google_monitoring_custom_service` | consumed by GcpMonitoringSlo |
| `google_monitoring_dashboard` | consumed by GcpMonitoringDashboard |
| `google_monitoring_notification_channel` | consumed by GcpMonitoringNotificationChannel |
| `google_monitoring_service` | consumed by GcpMonitoringSlo |
| `google_monitoring_slo` | consumed by GcpMonitoringSlo |
| `google_monitoring_uptime_check_config` | consumed by GcpMonitoringUptimeCheck |
| `google_network_connectivity_service_connection_policy` | consumed by GcpServiceConnectionPolicy |
| `google_org_policy_custom_constraint` | consumed by GcpOrgPolicyCustomConstraint |
| `google_org_policy_policy` | consumed by GcpOrgPolicy |
| `google_organization_iam_member` | consumed by GcpServiceAccount |
| `google_privateca_ca_pool` | consumed by GcpPrivateCaPool |
| `google_privateca_ca_pool_iam_member` | consumed by GcpCertManagerIssuanceConfig |
| `google_privateca_certificate` | consumed by GcpPrivateCaCertificate |
| `google_privateca_certificate_authority` | consumed by GcpPrivateCaCertificateAuthority |
| `google_privateca_certificate_template` | consumed by GcpPrivateCaCertificateTemplate |
| `google_project` | consumed by GcpProject |
| `google_project_iam_custom_role` | consumed by GcpIamCustomRole |
| `google_project_iam_member` | consumed by GcpProjectIamMember, GcpServiceAccount |
| `google_project_service` | consumed by GcpAddress, GcpAlloydbCluster, GcpAlloydbInstance, GcpAlloydbUser, GcpApiKey, GcpArtifactRegistryRepo, GcpBackendBucket, GcpBackendService, GcpBigQueryCapacityCommitment, GcpBigQueryConnection, GcpBigQueryDataset, GcpBigQueryReservation, GcpBigQueryReservationGroup, GcpBigQueryTable, GcpBigtableInstance, GcpBigtableTable, GcpBinaryAuthorizationAttestor, GcpBinaryAuthorizationPolicy, GcpCertManagerCert, GcpCertManagerDnsAuthorization, GcpCertManagerIssuanceConfig, GcpCertManagerTrustConfig, GcpCertificateMap, GcpCloudArmorPolicy, GcpCloudBuildConnection, GcpCloudBuildTrigger, GcpCloudBuildWorkerPool, GcpCloudComposerEnvironment, GcpCloudFunction, GcpCloudRun, GcpCloudRunDomainMapping, GcpCloudRunJob, GcpCloudRunWorkerPool, GcpCloudSchedulerJob, GcpCloudSql, GcpCloudTasksQueue, GcpColabRuntime, GcpColabRuntimeTemplate, GcpColabSchedule, GcpComputeDisk, GcpComputeImage, GcpComputeInstance, GcpComputeMig, GcpDataprocAutoscalingPolicy, GcpDataprocCluster, GcpDatastreamConnectionProfile, GcpDatastreamPrivateConnection, GcpDeliveryPipeline, GcpDeployCustomTargetType, GcpDeployPolicy, GcpDeployTarget, GcpDialogflowCxAgent, GcpDialogflowCxSecuritySettings, GcpDnsRecord, GcpDnsZone, GcpDocumentAiProcessor, GcpEventarcMessageBus, GcpEventarcTrigger, GcpFilestoreInstance, GcpFirebaseAndroidApp, GcpFirebaseAppleApp, GcpFirebaseProject, GcpFirebaseWebApp, GcpFirestoreBackupSchedule, GcpFirestoreDatabase, GcpFirestoreField, GcpFirestoreIndex, GcpGcsBucket, GcpGkeCluster, GcpGkeFleet, GcpGkeFleetFeature, GcpGkeFleetMembership, GcpGkeFleetScope, GcpGkeNodePool, GcpGlobalAddress, GcpGlobalForwardingRule, GcpHaVpnGateway, GcpHealthCheck, GcpIamOauthClient, GcpIdentityPlatformConfig, GcpIdentityPlatformTenant, GcpKmsAutokeyConfig, GcpKmsKey, GcpKmsKeyHandle, GcpKmsKeyRing, GcpLogBucket, GcpLogMetric, GcpLoggingSink, GcpManagedKafkaCluster, GcpManagedKafkaConnectCluster, GcpManagedSslCertificate, GcpMemorystoreInstance, GcpModelArmorFloorSetting, GcpModelArmorTemplate, GcpMonitoringAlertPolicy, GcpMonitoringDashboard, GcpMonitoringNotificationChannel, GcpMonitoringSlo, GcpMonitoringUptimeCheck, GcpNetworkFirewallPolicy, GcpPlantonRunner, GcpPrivateCaCertificateTemplate, GcpPrivateCaPool, GcpProject, GcpPubSubSchema, GcpPubSubSubscription, GcpPubSubTopic, GcpRedisCluster, GcpRedisInstance, GcpRegionNetworkEndpointGroup, GcpRouterNat, GcpSccBigQueryExport, GcpSccMuteConfig, GcpSccNotificationConfig, GcpSecretManagerSecret, GcpServerlessVpcConnector, GcpServiceConnectionPolicy, GcpServiceNetworkingConnection, GcpSpannerBackupSchedule, GcpSpannerDatabase, GcpSpannerInstance, GcpSslCertificate, GcpSslPolicy, GcpSubnetwork, GcpTargetHttpProxy, GcpTargetHttpsProxy, GcpTpuQueuedResource, GcpTpuVm, GcpUrlMap, GcpVectorSearchCollection, GcpVertexAiAgentEngine, GcpVertexAiDataset, GcpVertexAiEndpoint, GcpVertexAiFeatureGroup, GcpVertexAiFeatureOnlineStore, GcpVertexAiIndex, GcpVertexAiIndexEndpoint, GcpVertexAiModelGardenDeployment, GcpVertexAiNotebook, GcpVertexAiPersistentResource, GcpVertexAiRagEngineConfig, GcpVertexAiSearchDataConnector, GcpVertexAiSearchDataStore, GcpVertexAiSearchEngine, GcpVertexAiTensorboard, GcpVpcNetwork, GcpWorkflow |
| `google_pubsub_schema` | consumed by GcpPubSubSchema |
| `google_pubsub_subscription` | consumed by GcpPubSubSubscription |
| `google_pubsub_topic` | consumed by GcpPubSubTopic |
| `google_pubsub_topic_iam_member` | consumed by GcpPubSubTopicIamMember |
| `google_redis_cluster` | consumed by GcpRedisCluster |
| `google_redis_cluster_user_created_connections` | consumed by GcpRedisClusterEndpointSet |
| `google_redis_instance` | consumed by GcpRedisInstance |
| `google_scc_v2_folder_mute_config` | consumed by GcpSccMuteConfig |
| `google_scc_v2_folder_notification_config` | consumed by GcpSccNotificationConfig |
| `google_scc_v2_folder_scc_big_query_export` | consumed by GcpSccBigQueryExport |
| `google_scc_v2_organization_mute_config` | consumed by GcpSccMuteConfig |
| `google_scc_v2_organization_notification_config` | consumed by GcpSccNotificationConfig |
| `google_scc_v2_organization_scc_big_query_export` | consumed by GcpSccBigQueryExport |
| `google_scc_v2_project_mute_config` | consumed by GcpSccMuteConfig |
| `google_scc_v2_project_notification_config` | consumed by GcpSccNotificationConfig |
| `google_scc_v2_project_scc_big_query_export` | consumed by GcpSccBigQueryExport |
| `google_secret_manager_regional_secret` | consumed by GcpSecretManagerSecret |
| `google_secret_manager_regional_secret_iam_member` | consumed by GcpSecretManagerSecret |
| `google_secret_manager_regional_secret_version` | consumed by GcpSecretManagerSecret |
| `google_secret_manager_secret` | consumed by GcpCloudComposerEnvironment, GcpCloudFunction, GcpCloudRun, GcpCloudRunJob, GcpCloudRunWorkerPool, GcpPlantonRunner, GcpSecretManagerSecret, GcpVertexAiAgentEngine, GcpWorkflow |
| `google_secret_manager_secret_iam_member` | consumed by GcpCloudComposerEnvironment, GcpCloudFunction, GcpCloudRun, GcpCloudRunJob, GcpCloudRunWorkerPool, GcpPlantonRunner, GcpSecretManagerSecret, GcpVertexAiAgentEngine, GcpWorkflow |
| `google_secret_manager_secret_version` | consumed by GcpCloudComposerEnvironment, GcpCloudFunction, GcpCloudRun, GcpCloudRunJob, GcpCloudRunWorkerPool, GcpPlantonRunner, GcpSecretManagerSecret, GcpVertexAiAgentEngine, GcpWorkflow |
| `google_service_account` | consumed by GcpPlantonRunner, GcpServiceAccount |
| `google_service_account_iam_member` | consumed by GcpGkeWorkloadIdentityBinding, GcpServiceAccountIamMember |
| `google_service_account_key` | consumed by GcpServiceAccount |
| `google_service_networking_connection` | consumed by GcpServiceNetworkingConnection |
| `google_spanner_backup_schedule` | consumed by GcpSpannerBackupSchedule |
| `google_spanner_database` | consumed by GcpSpannerDatabase |
| `google_spanner_instance` | consumed by GcpSpannerInstance |
| `google_sql_database` | consumed by GcpCloudSqlDatabase |
| `google_sql_database_instance` | consumed by GcpCloudSql |
| `google_sql_user` | consumed by GcpCloudSqlUser |
| `google_storage_bucket` | consumed by GcpGcsBucket |
| `google_storage_bucket_iam_member` | consumed by GcpGcsBucket, GcpGcsBucketIamMember |
| `google_storage_folder` | consumed by GcpGcsBucket |
| `google_storage_managed_folder` | consumed by GcpGcsBucket |
| `google_storage_notification` | consumed by GcpGcsBucket |
| `google_tags_location_tag_binding` | consumed by GcpTagBinding |
| `google_tags_tag_binding` | consumed by GcpTagBinding |
| `google_tags_tag_key` | consumed by GcpTagKey |
| `google_tags_tag_value` | consumed by GcpTagValue |
| `google_vector_search_collection` | consumed by GcpVectorSearchCollection |
| `google_vector_search_index` | consumed by GcpVectorSearchCollection |
| `google_vertex_ai_dataset` | consumed by GcpVertexAiDataset |
| `google_vertex_ai_endpoint` | consumed by GcpVertexAiEndpoint |
| `google_vertex_ai_endpoint_with_model_garden_deployment` | consumed by GcpVertexAiModelGardenDeployment |
| `google_vertex_ai_feature_group` | consumed by GcpVertexAiFeatureGroup |
| `google_vertex_ai_feature_group_feature` | consumed by GcpVertexAiFeatureGroup |
| `google_vertex_ai_feature_online_store` | consumed by GcpVertexAiFeatureOnlineStore |
| `google_vertex_ai_feature_online_store_featureview` | consumed by GcpVertexAiFeatureOnlineStore |
| `google_vertex_ai_index` | consumed by GcpVertexAiIndex |
| `google_vertex_ai_index_endpoint` | consumed by GcpVertexAiIndexEndpoint |
| `google_vertex_ai_index_endpoint_deployed_index` | consumed by GcpVertexAiDeployedIndex |
| `google_vertex_ai_persistent_resource` | consumed by GcpVertexAiPersistentResource |
| `google_vertex_ai_rag_engine_config` | consumed by GcpVertexAiRagEngineConfig |
| `google_vertex_ai_reasoning_engine` | consumed by GcpVertexAiAgentEngine |
| `google_vertex_ai_tensorboard` | consumed by GcpVertexAiTensorboard |
| `google_vertex_ai_tensorboard_experiment` | consumed by GcpVertexAiTensorboard |
| `google_vertex_ai_tensorboard_run` | consumed by GcpVertexAiTensorboard |
| `google_vpc_access_connector` | consumed by GcpServerlessVpcConnector |
| `google_workbench_instance` | consumed by GcpVertexAiNotebook |
| `google_workflows_workflow` | consumed by GcpWorkflow |

### IAM-covered (26)

| Resource | Detail |
|---|---|
| `google_artifact_registry_repository_iam_binding` | authoritative form of the additive grant GcpArtifactRegistryRepo makes on google_artifact_registry_repository; deliberately not modeled |
| `google_artifact_registry_repository_iam_policy` | authoritative form of the additive grant GcpArtifactRegistryRepo makes on google_artifact_registry_repository; deliberately not modeled |
| `google_cloud_run_service_iam_binding` | authoritative form of the additive grant GcpCloudFunction makes on google_cloud_run_service; deliberately not modeled |
| `google_cloud_run_service_iam_policy` | authoritative form of the additive grant GcpCloudFunction makes on google_cloud_run_service; deliberately not modeled |
| `google_cloud_run_v2_service_iam_binding` | authoritative form of the additive grant GcpCloudRun makes on google_cloud_run_v2_service; deliberately not modeled |
| `google_cloud_run_v2_service_iam_policy` | authoritative form of the additive grant GcpCloudRun makes on google_cloud_run_v2_service; deliberately not modeled |
| `google_container_analysis_note_iam_binding` | authoritative form of the additive grant GcpBinaryAuthorizationAttestor makes on google_container_analysis_note; deliberately not modeled |
| `google_container_analysis_note_iam_policy` | authoritative form of the additive grant GcpBinaryAuthorizationAttestor makes on google_container_analysis_note; deliberately not modeled |
| `google_kms_crypto_key_iam_binding` | authoritative form of the additive grant GcpKmsKeyIamMember makes on google_kms_crypto_key; deliberately not modeled |
| `google_kms_crypto_key_iam_policy` | authoritative form of the additive grant GcpKmsKeyIamMember makes on google_kms_crypto_key; deliberately not modeled |
| `google_organization_iam_binding` | authoritative form of the additive grant GcpServiceAccount makes on google_organization; deliberately not modeled |
| `google_organization_iam_policy` | authoritative form of the additive grant GcpServiceAccount makes on google_organization; deliberately not modeled |
| `google_privateca_ca_pool_iam_binding` | authoritative form of the additive grant GcpCertManagerIssuanceConfig makes on google_privateca_ca_pool; deliberately not modeled |
| `google_privateca_ca_pool_iam_policy` | authoritative form of the additive grant GcpCertManagerIssuanceConfig makes on google_privateca_ca_pool; deliberately not modeled |
| `google_project_iam_binding` | authoritative form of the additive grant GcpProjectIamMember, GcpServiceAccount makes on google_project; deliberately not modeled |
| `google_project_iam_policy` | authoritative form of the additive grant GcpProjectIamMember, GcpServiceAccount makes on google_project; deliberately not modeled |
| `google_pubsub_topic_iam_binding` | authoritative form of the additive grant GcpPubSubTopicIamMember makes on google_pubsub_topic; deliberately not modeled |
| `google_pubsub_topic_iam_policy` | authoritative form of the additive grant GcpPubSubTopicIamMember makes on google_pubsub_topic; deliberately not modeled |
| `google_secret_manager_regional_secret_iam_binding` | authoritative form of the additive grant GcpSecretManagerSecret makes on google_secret_manager_regional_secret; deliberately not modeled |
| `google_secret_manager_regional_secret_iam_policy` | authoritative form of the additive grant GcpSecretManagerSecret makes on google_secret_manager_regional_secret; deliberately not modeled |
| `google_secret_manager_secret_iam_binding` | authoritative form of the additive grant GcpCloudComposerEnvironment, GcpCloudFunction, GcpCloudRun, GcpCloudRunJob, GcpCloudRunWorkerPool, GcpPlantonRunner, GcpSecretManagerSecret, GcpVertexAiAgentEngine, GcpWorkflow makes on google_secret_manager_secret; deliberately not modeled |
| `google_secret_manager_secret_iam_policy` | authoritative form of the additive grant GcpCloudComposerEnvironment, GcpCloudFunction, GcpCloudRun, GcpCloudRunJob, GcpCloudRunWorkerPool, GcpPlantonRunner, GcpSecretManagerSecret, GcpVertexAiAgentEngine, GcpWorkflow makes on google_secret_manager_secret; deliberately not modeled |
| `google_service_account_iam_binding` | authoritative form of the additive grant GcpGkeWorkloadIdentityBinding, GcpServiceAccountIamMember makes on google_service_account; deliberately not modeled |
| `google_service_account_iam_policy` | authoritative form of the additive grant GcpGkeWorkloadIdentityBinding, GcpServiceAccountIamMember makes on google_service_account; deliberately not modeled |
| `google_storage_bucket_iam_binding` | authoritative form of the additive grant GcpGcsBucket, GcpGcsBucketIamMember makes on google_storage_bucket; deliberately not modeled |
| `google_storage_bucket_iam_policy` | authoritative form of the additive grant GcpGcsBucket, GcpGcsBucketIamMember makes on google_storage_bucket; deliberately not modeled |

### IAM not offered per resource (390)

| Resource | Detail |
|---|---|
| `google_access_context_manager_access_policy_iam_binding` | no kind grants on google_access_context_manager_access_policy per resource yet; grant at a broader scope |
| `google_access_context_manager_access_policy_iam_member` | no kind grants on google_access_context_manager_access_policy per resource yet; grant at a broader scope |
| `google_access_context_manager_access_policy_iam_policy` | no kind grants on google_access_context_manager_access_policy per resource yet; grant at a broader scope |
| `google_apigee_environment_iam_binding` | no kind grants on google_apigee_environment per resource yet; grant at a broader scope |
| `google_apigee_environment_iam_member` | no kind grants on google_apigee_environment per resource yet; grant at a broader scope |
| `google_apigee_environment_iam_policy` | no kind grants on google_apigee_environment per resource yet; grant at a broader scope |
| `google_beyondcorp_security_gateway_application_iam_binding` | no kind grants on google_beyondcorp_security_gateway_application per resource yet; grant at a broader scope |
| `google_beyondcorp_security_gateway_application_iam_member` | no kind grants on google_beyondcorp_security_gateway_application per resource yet; grant at a broader scope |
| `google_beyondcorp_security_gateway_application_iam_policy` | no kind grants on google_beyondcorp_security_gateway_application per resource yet; grant at a broader scope |
| `google_beyondcorp_security_gateway_iam_binding` | no kind grants on google_beyondcorp_security_gateway per resource yet; grant at a broader scope |
| `google_beyondcorp_security_gateway_iam_member` | no kind grants on google_beyondcorp_security_gateway per resource yet; grant at a broader scope |
| `google_beyondcorp_security_gateway_iam_policy` | no kind grants on google_beyondcorp_security_gateway per resource yet; grant at a broader scope |
| `google_biglake_hive_catalog_iam_binding` | no kind grants on google_biglake_hive_catalog per resource yet; grant at a broader scope |
| `google_biglake_hive_catalog_iam_member` | no kind grants on google_biglake_hive_catalog per resource yet; grant at a broader scope |
| `google_biglake_hive_catalog_iam_policy` | no kind grants on google_biglake_hive_catalog per resource yet; grant at a broader scope |
| `google_biglake_hive_database_iam_binding` | no kind grants on google_biglake_hive_database per resource yet; grant at a broader scope |
| `google_biglake_hive_database_iam_member` | no kind grants on google_biglake_hive_database per resource yet; grant at a broader scope |
| `google_biglake_hive_database_iam_policy` | no kind grants on google_biglake_hive_database per resource yet; grant at a broader scope |
| `google_biglake_hive_table_iam_binding` | no kind grants on google_biglake_hive_table per resource yet; grant at a broader scope |
| `google_biglake_hive_table_iam_member` | no kind grants on google_biglake_hive_table per resource yet; grant at a broader scope |
| `google_biglake_hive_table_iam_policy` | no kind grants on google_biglake_hive_table per resource yet; grant at a broader scope |
| `google_biglake_iceberg_catalog_iam_binding` | no kind grants on google_biglake_iceberg_catalog per resource yet; grant at a broader scope |
| `google_biglake_iceberg_catalog_iam_member` | no kind grants on google_biglake_iceberg_catalog per resource yet; grant at a broader scope |
| `google_biglake_iceberg_catalog_iam_policy` | no kind grants on google_biglake_iceberg_catalog per resource yet; grant at a broader scope |
| `google_biglake_iceberg_namespace_iam_binding` | no kind grants on google_biglake_iceberg_namespace per resource yet; grant at a broader scope |
| `google_biglake_iceberg_namespace_iam_member` | no kind grants on google_biglake_iceberg_namespace per resource yet; grant at a broader scope |
| `google_biglake_iceberg_namespace_iam_policy` | no kind grants on google_biglake_iceberg_namespace per resource yet; grant at a broader scope |
| `google_biglake_iceberg_table_iam_binding` | no kind grants on google_biglake_iceberg_table per resource yet; grant at a broader scope |
| `google_biglake_iceberg_table_iam_member` | no kind grants on google_biglake_iceberg_table per resource yet; grant at a broader scope |
| `google_biglake_iceberg_table_iam_policy` | no kind grants on google_biglake_iceberg_table per resource yet; grant at a broader scope |
| `google_bigquery_analytics_hub_data_exchange_iam_binding` | no kind grants on google_bigquery_analytics_hub_data_exchange per resource yet; grant at a broader scope |
| `google_bigquery_analytics_hub_data_exchange_iam_member` | no kind grants on google_bigquery_analytics_hub_data_exchange per resource yet; grant at a broader scope |
| `google_bigquery_analytics_hub_data_exchange_iam_policy` | no kind grants on google_bigquery_analytics_hub_data_exchange per resource yet; grant at a broader scope |
| `google_bigquery_analytics_hub_listing_iam_binding` | no kind grants on google_bigquery_analytics_hub_listing per resource yet; grant at a broader scope |
| `google_bigquery_analytics_hub_listing_iam_member` | no kind grants on google_bigquery_analytics_hub_listing per resource yet; grant at a broader scope |
| `google_bigquery_analytics_hub_listing_iam_policy` | no kind grants on google_bigquery_analytics_hub_listing per resource yet; grant at a broader scope |
| `google_bigquery_connection_iam_binding` | no kind grants on google_bigquery_connection per resource yet; grant at a broader scope |
| `google_bigquery_connection_iam_member` | no kind grants on google_bigquery_connection per resource yet; grant at a broader scope |
| `google_bigquery_connection_iam_policy` | no kind grants on google_bigquery_connection per resource yet; grant at a broader scope |
| `google_bigquery_datapolicy_data_policy_iam_binding` | no kind grants on google_bigquery_datapolicy_data_policy per resource yet; grant at a broader scope |
| `google_bigquery_datapolicy_data_policy_iam_member` | no kind grants on google_bigquery_datapolicy_data_policy per resource yet; grant at a broader scope |
| `google_bigquery_datapolicy_data_policy_iam_policy` | no kind grants on google_bigquery_datapolicy_data_policy per resource yet; grant at a broader scope |
| `google_bigquery_datapolicyv2_data_policy_iam_binding` | no kind grants on google_bigquery_datapolicyv2_data_policy per resource yet; grant at a broader scope |
| `google_bigquery_datapolicyv2_data_policy_iam_member` | no kind grants on google_bigquery_datapolicyv2_data_policy per resource yet; grant at a broader scope |
| `google_bigquery_datapolicyv2_data_policy_iam_policy` | no kind grants on google_bigquery_datapolicyv2_data_policy per resource yet; grant at a broader scope |
| `google_bigquery_dataset_iam_binding` | no kind grants on google_bigquery_dataset per resource yet; grant at a broader scope |
| `google_bigquery_dataset_iam_member` | no kind grants on google_bigquery_dataset per resource yet; grant at a broader scope |
| `google_bigquery_dataset_iam_policy` | no kind grants on google_bigquery_dataset per resource yet; grant at a broader scope |
| `google_bigquery_routine_iam_binding` | no kind grants on google_bigquery_routine per resource yet; grant at a broader scope |
| `google_bigquery_routine_iam_member` | no kind grants on google_bigquery_routine per resource yet; grant at a broader scope |
| `google_bigquery_routine_iam_policy` | no kind grants on google_bigquery_routine per resource yet; grant at a broader scope |
| `google_bigquery_table_iam_binding` | no kind grants on google_bigquery_table per resource yet; grant at a broader scope |
| `google_bigquery_table_iam_member` | no kind grants on google_bigquery_table per resource yet; grant at a broader scope |
| `google_bigquery_table_iam_policy` | no kind grants on google_bigquery_table per resource yet; grant at a broader scope |
| `google_bigtable_instance_iam_binding` | no kind grants on google_bigtable_instance per resource yet; grant at a broader scope |
| `google_bigtable_instance_iam_member` | no kind grants on google_bigtable_instance per resource yet; grant at a broader scope |
| `google_bigtable_instance_iam_policy` | no kind grants on google_bigtable_instance per resource yet; grant at a broader scope |
| `google_bigtable_table_iam_binding` | no kind grants on google_bigtable_table per resource yet; grant at a broader scope |
| `google_bigtable_table_iam_member` | no kind grants on google_bigtable_table per resource yet; grant at a broader scope |
| `google_bigtable_table_iam_policy` | no kind grants on google_bigtable_table per resource yet; grant at a broader scope |
| `google_billing_account_iam_binding` | no kind grants on google_billing_account per resource yet; grant at a broader scope |
| `google_billing_account_iam_member` | no kind grants on google_billing_account per resource yet; grant at a broader scope |
| `google_billing_account_iam_policy` | no kind grants on google_billing_account per resource yet; grant at a broader scope |
| `google_binary_authorization_attestor_iam_binding` | no kind grants on google_binary_authorization_attestor per resource yet; grant at a broader scope |
| `google_binary_authorization_attestor_iam_member` | no kind grants on google_binary_authorization_attestor per resource yet; grant at a broader scope |
| `google_binary_authorization_attestor_iam_policy` | no kind grants on google_binary_authorization_attestor per resource yet; grant at a broader scope |
| `google_cloud_run_v2_job_iam_binding` | no kind grants on google_cloud_run_v2_job per resource yet; grant at a broader scope |
| `google_cloud_run_v2_job_iam_member` | no kind grants on google_cloud_run_v2_job per resource yet; grant at a broader scope |
| `google_cloud_run_v2_job_iam_policy` | no kind grants on google_cloud_run_v2_job per resource yet; grant at a broader scope |
| `google_cloud_run_v2_worker_pool_iam_binding` | no kind grants on google_cloud_run_v2_worker_pool per resource yet; grant at a broader scope |
| `google_cloud_run_v2_worker_pool_iam_member` | no kind grants on google_cloud_run_v2_worker_pool per resource yet; grant at a broader scope |
| `google_cloud_run_v2_worker_pool_iam_policy` | no kind grants on google_cloud_run_v2_worker_pool per resource yet; grant at a broader scope |
| `google_cloud_tasks_queue_iam_binding` | no kind grants on google_cloud_tasks_queue per resource yet; grant at a broader scope |
| `google_cloud_tasks_queue_iam_member` | no kind grants on google_cloud_tasks_queue per resource yet; grant at a broader scope |
| `google_cloud_tasks_queue_iam_policy` | no kind grants on google_cloud_tasks_queue per resource yet; grant at a broader scope |
| `google_cloudbuildv2_connection_iam_binding` | no kind grants on google_cloudbuildv2_connection per resource yet; grant at a broader scope |
| `google_cloudbuildv2_connection_iam_member` | no kind grants on google_cloudbuildv2_connection per resource yet; grant at a broader scope |
| `google_cloudbuildv2_connection_iam_policy` | no kind grants on google_cloudbuildv2_connection per resource yet; grant at a broader scope |
| `google_clouddeploy_custom_target_type_iam_binding` | no kind grants on google_clouddeploy_custom_target_type per resource yet; grant at a broader scope |
| `google_clouddeploy_custom_target_type_iam_member` | no kind grants on google_clouddeploy_custom_target_type per resource yet; grant at a broader scope |
| `google_clouddeploy_custom_target_type_iam_policy` | no kind grants on google_clouddeploy_custom_target_type per resource yet; grant at a broader scope |
| `google_clouddeploy_delivery_pipeline_iam_binding` | no kind grants on google_clouddeploy_delivery_pipeline per resource yet; grant at a broader scope |
| `google_clouddeploy_delivery_pipeline_iam_member` | no kind grants on google_clouddeploy_delivery_pipeline per resource yet; grant at a broader scope |
| `google_clouddeploy_delivery_pipeline_iam_policy` | no kind grants on google_clouddeploy_delivery_pipeline per resource yet; grant at a broader scope |
| `google_clouddeploy_target_iam_binding` | no kind grants on google_clouddeploy_target per resource yet; grant at a broader scope |
| `google_clouddeploy_target_iam_member` | no kind grants on google_clouddeploy_target per resource yet; grant at a broader scope |
| `google_clouddeploy_target_iam_policy` | no kind grants on google_clouddeploy_target per resource yet; grant at a broader scope |
| `google_cloudfunctions2_function_iam_binding` | no kind grants on google_cloudfunctions2_function per resource yet; grant at a broader scope |
| `google_cloudfunctions2_function_iam_member` | no kind grants on google_cloudfunctions2_function per resource yet; grant at a broader scope |
| `google_cloudfunctions2_function_iam_policy` | no kind grants on google_cloudfunctions2_function per resource yet; grant at a broader scope |
| `google_cloudfunctions_function_iam_binding` | no kind grants on google_cloudfunctions_function per resource yet; grant at a broader scope |
| `google_cloudfunctions_function_iam_member` | no kind grants on google_cloudfunctions_function per resource yet; grant at a broader scope |
| `google_cloudfunctions_function_iam_policy` | no kind grants on google_cloudfunctions_function per resource yet; grant at a broader scope |
| `google_colab_runtime_template_iam_binding` | no kind grants on google_colab_runtime_template per resource yet; grant at a broader scope |
| `google_colab_runtime_template_iam_member` | no kind grants on google_colab_runtime_template per resource yet; grant at a broader scope |
| `google_colab_runtime_template_iam_policy` | no kind grants on google_colab_runtime_template per resource yet; grant at a broader scope |
| `google_compute_disk_iam_binding` | no kind grants on google_compute_disk per resource yet; grant at a broader scope |
| `google_compute_disk_iam_member` | no kind grants on google_compute_disk per resource yet; grant at a broader scope |
| `google_compute_disk_iam_policy` | no kind grants on google_compute_disk per resource yet; grant at a broader scope |
| `google_compute_firewall_policy_iam_binding` | no kind grants on google_compute_firewall_policy per resource yet; grant at a broader scope |
| `google_compute_firewall_policy_iam_member` | no kind grants on google_compute_firewall_policy per resource yet; grant at a broader scope |
| `google_compute_firewall_policy_iam_policy` | no kind grants on google_compute_firewall_policy per resource yet; grant at a broader scope |
| `google_compute_image_iam_binding` | no kind grants on google_compute_image per resource yet; grant at a broader scope |
| `google_compute_image_iam_member` | no kind grants on google_compute_image per resource yet; grant at a broader scope |
| `google_compute_image_iam_policy` | no kind grants on google_compute_image per resource yet; grant at a broader scope |
| `google_compute_instance_iam_binding` | no kind grants on google_compute_instance per resource yet; grant at a broader scope |
| `google_compute_instance_iam_member` | no kind grants on google_compute_instance per resource yet; grant at a broader scope |
| `google_compute_instance_iam_policy` | no kind grants on google_compute_instance per resource yet; grant at a broader scope |
| `google_compute_instance_template_iam_binding` | no kind grants on google_compute_instance_template per resource yet; grant at a broader scope |
| `google_compute_instance_template_iam_member` | no kind grants on google_compute_instance_template per resource yet; grant at a broader scope |
| `google_compute_instance_template_iam_policy` | no kind grants on google_compute_instance_template per resource yet; grant at a broader scope |
| `google_compute_instant_snapshot_iam_binding` | no kind grants on google_compute_instant_snapshot per resource yet; grant at a broader scope |
| `google_compute_instant_snapshot_iam_member` | no kind grants on google_compute_instant_snapshot per resource yet; grant at a broader scope |
| `google_compute_instant_snapshot_iam_policy` | no kind grants on google_compute_instant_snapshot per resource yet; grant at a broader scope |
| `google_compute_network_firewall_policy_iam_binding` | no kind grants on google_compute_network_firewall_policy per resource yet; grant at a broader scope |
| `google_compute_network_firewall_policy_iam_member` | no kind grants on google_compute_network_firewall_policy per resource yet; grant at a broader scope |
| `google_compute_network_firewall_policy_iam_policy` | no kind grants on google_compute_network_firewall_policy per resource yet; grant at a broader scope |
| `google_compute_region_disk_iam_binding` | no kind grants on google_compute_region_disk per resource yet; grant at a broader scope |
| `google_compute_region_disk_iam_member` | no kind grants on google_compute_region_disk per resource yet; grant at a broader scope |
| `google_compute_region_disk_iam_policy` | no kind grants on google_compute_region_disk per resource yet; grant at a broader scope |
| `google_compute_region_instant_snapshot_iam_binding` | no kind grants on google_compute_region_instant_snapshot per resource yet; grant at a broader scope |
| `google_compute_region_instant_snapshot_iam_member` | no kind grants on google_compute_region_instant_snapshot per resource yet; grant at a broader scope |
| `google_compute_region_instant_snapshot_iam_policy` | no kind grants on google_compute_region_instant_snapshot per resource yet; grant at a broader scope |
| `google_compute_region_network_firewall_policy_iam_binding` | no kind grants on google_compute_region_network_firewall_policy per resource yet; grant at a broader scope |
| `google_compute_region_network_firewall_policy_iam_member` | no kind grants on google_compute_region_network_firewall_policy per resource yet; grant at a broader scope |
| `google_compute_region_network_firewall_policy_iam_policy` | no kind grants on google_compute_region_network_firewall_policy per resource yet; grant at a broader scope |
| `google_compute_snapshot_iam_binding` | no kind grants on google_compute_snapshot per resource yet; grant at a broader scope |
| `google_compute_snapshot_iam_member` | no kind grants on google_compute_snapshot per resource yet; grant at a broader scope |
| `google_compute_snapshot_iam_policy` | no kind grants on google_compute_snapshot per resource yet; grant at a broader scope |
| `google_compute_storage_pool_iam_binding` | no kind grants on google_compute_storage_pool per resource yet; grant at a broader scope |
| `google_compute_storage_pool_iam_member` | no kind grants on google_compute_storage_pool per resource yet; grant at a broader scope |
| `google_compute_storage_pool_iam_policy` | no kind grants on google_compute_storage_pool per resource yet; grant at a broader scope |
| `google_compute_subnetwork_iam_binding` | no kind grants on google_compute_subnetwork per resource yet; grant at a broader scope |
| `google_compute_subnetwork_iam_member` | no kind grants on google_compute_subnetwork per resource yet; grant at a broader scope |
| `google_compute_subnetwork_iam_policy` | no kind grants on google_compute_subnetwork per resource yet; grant at a broader scope |
| `google_data_catalog_entry_group_iam_binding` | no kind grants on google_data_catalog_entry_group per resource yet; grant at a broader scope |
| `google_data_catalog_entry_group_iam_member` | no kind grants on google_data_catalog_entry_group per resource yet; grant at a broader scope |
| `google_data_catalog_entry_group_iam_policy` | no kind grants on google_data_catalog_entry_group per resource yet; grant at a broader scope |
| `google_data_catalog_policy_tag_iam_binding` | no kind grants on google_data_catalog_policy_tag per resource yet; grant at a broader scope |
| `google_data_catalog_policy_tag_iam_member` | no kind grants on google_data_catalog_policy_tag per resource yet; grant at a broader scope |
| `google_data_catalog_policy_tag_iam_policy` | no kind grants on google_data_catalog_policy_tag per resource yet; grant at a broader scope |
| `google_data_catalog_tag_template_iam_binding` | no kind grants on google_data_catalog_tag_template per resource yet; grant at a broader scope |
| `google_data_catalog_tag_template_iam_member` | no kind grants on google_data_catalog_tag_template per resource yet; grant at a broader scope |
| `google_data_catalog_tag_template_iam_policy` | no kind grants on google_data_catalog_tag_template per resource yet; grant at a broader scope |
| `google_data_catalog_taxonomy_iam_binding` | no kind grants on google_data_catalog_taxonomy per resource yet; grant at a broader scope |
| `google_data_catalog_taxonomy_iam_member` | no kind grants on google_data_catalog_taxonomy per resource yet; grant at a broader scope |
| `google_data_catalog_taxonomy_iam_policy` | no kind grants on google_data_catalog_taxonomy per resource yet; grant at a broader scope |
| `google_data_fusion_instance_iam_binding` | no kind grants on google_data_fusion_instance per resource yet; grant at a broader scope |
| `google_data_fusion_instance_iam_member` | no kind grants on google_data_fusion_instance per resource yet; grant at a broader scope |
| `google_data_fusion_instance_iam_policy` | no kind grants on google_data_fusion_instance per resource yet; grant at a broader scope |
| `google_dataform_repository_iam_binding` | no kind grants on google_dataform_repository per resource yet; grant at a broader scope |
| `google_dataform_repository_iam_member` | no kind grants on google_dataform_repository per resource yet; grant at a broader scope |
| `google_dataform_repository_iam_policy` | no kind grants on google_dataform_repository per resource yet; grant at a broader scope |
| `google_dataplex_aspect_type_iam_binding` | no kind grants on google_dataplex_aspect_type per resource yet; grant at a broader scope |
| `google_dataplex_aspect_type_iam_member` | no kind grants on google_dataplex_aspect_type per resource yet; grant at a broader scope |
| `google_dataplex_aspect_type_iam_policy` | no kind grants on google_dataplex_aspect_type per resource yet; grant at a broader scope |
| `google_dataplex_asset_iam_binding` | no kind grants on google_dataplex_asset per resource yet; grant at a broader scope |
| `google_dataplex_asset_iam_member` | no kind grants on google_dataplex_asset per resource yet; grant at a broader scope |
| `google_dataplex_asset_iam_policy` | no kind grants on google_dataplex_asset per resource yet; grant at a broader scope |
| `google_dataplex_data_product_iam_binding` | no kind grants on google_dataplex_data_product per resource yet; grant at a broader scope |
| `google_dataplex_data_product_iam_member` | no kind grants on google_dataplex_data_product per resource yet; grant at a broader scope |
| `google_dataplex_data_product_iam_policy` | no kind grants on google_dataplex_data_product per resource yet; grant at a broader scope |
| `google_dataplex_datascan_iam_binding` | no kind grants on google_dataplex_datascan per resource yet; grant at a broader scope |
| `google_dataplex_datascan_iam_member` | no kind grants on google_dataplex_datascan per resource yet; grant at a broader scope |
| `google_dataplex_datascan_iam_policy` | no kind grants on google_dataplex_datascan per resource yet; grant at a broader scope |
| `google_dataplex_entry_group_iam_binding` | no kind grants on google_dataplex_entry_group per resource yet; grant at a broader scope |
| `google_dataplex_entry_group_iam_member` | no kind grants on google_dataplex_entry_group per resource yet; grant at a broader scope |
| `google_dataplex_entry_group_iam_policy` | no kind grants on google_dataplex_entry_group per resource yet; grant at a broader scope |
| `google_dataplex_entry_type_iam_binding` | no kind grants on google_dataplex_entry_type per resource yet; grant at a broader scope |
| `google_dataplex_entry_type_iam_member` | no kind grants on google_dataplex_entry_type per resource yet; grant at a broader scope |
| `google_dataplex_entry_type_iam_policy` | no kind grants on google_dataplex_entry_type per resource yet; grant at a broader scope |
| `google_dataplex_glossary_iam_binding` | no kind grants on google_dataplex_glossary per resource yet; grant at a broader scope |
| `google_dataplex_glossary_iam_member` | no kind grants on google_dataplex_glossary per resource yet; grant at a broader scope |
| `google_dataplex_glossary_iam_policy` | no kind grants on google_dataplex_glossary per resource yet; grant at a broader scope |
| `google_dataplex_lake_iam_binding` | no kind grants on google_dataplex_lake per resource yet; grant at a broader scope |
| `google_dataplex_lake_iam_member` | no kind grants on google_dataplex_lake per resource yet; grant at a broader scope |
| `google_dataplex_lake_iam_policy` | no kind grants on google_dataplex_lake per resource yet; grant at a broader scope |
| `google_dataplex_task_iam_binding` | no kind grants on google_dataplex_task per resource yet; grant at a broader scope |
| `google_dataplex_task_iam_member` | no kind grants on google_dataplex_task per resource yet; grant at a broader scope |
| `google_dataplex_task_iam_policy` | no kind grants on google_dataplex_task per resource yet; grant at a broader scope |
| `google_dataplex_zone_iam_binding` | no kind grants on google_dataplex_zone per resource yet; grant at a broader scope |
| `google_dataplex_zone_iam_member` | no kind grants on google_dataplex_zone per resource yet; grant at a broader scope |
| `google_dataplex_zone_iam_policy` | no kind grants on google_dataplex_zone per resource yet; grant at a broader scope |
| `google_dataproc_autoscaling_policy_iam_binding` | no kind grants on google_dataproc_autoscaling_policy per resource yet; grant at a broader scope |
| `google_dataproc_autoscaling_policy_iam_member` | no kind grants on google_dataproc_autoscaling_policy per resource yet; grant at a broader scope |
| `google_dataproc_autoscaling_policy_iam_policy` | no kind grants on google_dataproc_autoscaling_policy per resource yet; grant at a broader scope |
| `google_dataproc_cluster_iam_binding` | no kind grants on google_dataproc_cluster per resource yet; grant at a broader scope |
| `google_dataproc_cluster_iam_member` | no kind grants on google_dataproc_cluster per resource yet; grant at a broader scope |
| `google_dataproc_cluster_iam_policy` | no kind grants on google_dataproc_cluster per resource yet; grant at a broader scope |
| `google_dataproc_job_iam_binding` | no kind grants on google_dataproc_job per resource yet; grant at a broader scope |
| `google_dataproc_job_iam_member` | no kind grants on google_dataproc_job per resource yet; grant at a broader scope |
| `google_dataproc_job_iam_policy` | no kind grants on google_dataproc_job per resource yet; grant at a broader scope |
| `google_dataproc_metastore_database_iam_binding` | no kind grants on google_dataproc_metastore_database per resource yet; grant at a broader scope |
| `google_dataproc_metastore_database_iam_member` | no kind grants on google_dataproc_metastore_database per resource yet; grant at a broader scope |
| `google_dataproc_metastore_database_iam_policy` | no kind grants on google_dataproc_metastore_database per resource yet; grant at a broader scope |
| `google_dataproc_metastore_federation_iam_binding` | no kind grants on google_dataproc_metastore_federation per resource yet; grant at a broader scope |
| `google_dataproc_metastore_federation_iam_member` | no kind grants on google_dataproc_metastore_federation per resource yet; grant at a broader scope |
| `google_dataproc_metastore_federation_iam_policy` | no kind grants on google_dataproc_metastore_federation per resource yet; grant at a broader scope |
| `google_dataproc_metastore_service_iam_binding` | no kind grants on google_dataproc_metastore_service per resource yet; grant at a broader scope |
| `google_dataproc_metastore_service_iam_member` | no kind grants on google_dataproc_metastore_service per resource yet; grant at a broader scope |
| `google_dataproc_metastore_service_iam_policy` | no kind grants on google_dataproc_metastore_service per resource yet; grant at a broader scope |
| `google_dataproc_metastore_table_iam_binding` | no kind grants on google_dataproc_metastore_table per resource yet; grant at a broader scope |
| `google_dataproc_metastore_table_iam_member` | no kind grants on google_dataproc_metastore_table per resource yet; grant at a broader scope |
| `google_dataproc_metastore_table_iam_policy` | no kind grants on google_dataproc_metastore_table per resource yet; grant at a broader scope |
| `google_discovery_engine_search_engine_iam_binding` | no kind grants on google_discovery_engine_search_engine per resource yet; grant at a broader scope |
| `google_discovery_engine_search_engine_iam_member` | no kind grants on google_discovery_engine_search_engine per resource yet; grant at a broader scope |
| `google_discovery_engine_search_engine_iam_policy` | no kind grants on google_discovery_engine_search_engine per resource yet; grant at a broader scope |
| `google_dns_managed_zone_iam_binding` | no kind grants on google_dns_managed_zone per resource yet; grant at a broader scope |
| `google_dns_managed_zone_iam_member` | no kind grants on google_dns_managed_zone per resource yet; grant at a broader scope |
| `google_dns_managed_zone_iam_policy` | no kind grants on google_dns_managed_zone per resource yet; grant at a broader scope |
| `google_endpoints_service_consumers_iam_binding` | no kind grants on google_endpoints_service_consumers per resource yet; grant at a broader scope |
| `google_endpoints_service_consumers_iam_member` | no kind grants on google_endpoints_service_consumers per resource yet; grant at a broader scope |
| `google_endpoints_service_consumers_iam_policy` | no kind grants on google_endpoints_service_consumers per resource yet; grant at a broader scope |
| `google_endpoints_service_iam_binding` | no kind grants on google_endpoints_service per resource yet; grant at a broader scope |
| `google_endpoints_service_iam_member` | no kind grants on google_endpoints_service per resource yet; grant at a broader scope |
| `google_endpoints_service_iam_policy` | no kind grants on google_endpoints_service per resource yet; grant at a broader scope |
| `google_eventarc_pipeline_iam_binding` | no kind grants on google_eventarc_pipeline per resource yet; grant at a broader scope |
| `google_eventarc_pipeline_iam_member` | no kind grants on google_eventarc_pipeline per resource yet; grant at a broader scope |
| `google_eventarc_pipeline_iam_policy` | no kind grants on google_eventarc_pipeline per resource yet; grant at a broader scope |
| `google_folder_iam_binding` | no kind grants on google_folder per resource yet; grant at a broader scope |
| `google_folder_iam_member` | no kind grants on google_folder per resource yet; grant at a broader scope |
| `google_folder_iam_policy` | no kind grants on google_folder per resource yet; grant at a broader scope |
| `google_gemini_data_analytics_data_agent_iam_binding` | no kind grants on google_gemini_data_analytics_data_agent per resource yet; grant at a broader scope |
| `google_gemini_data_analytics_data_agent_iam_member` | no kind grants on google_gemini_data_analytics_data_agent per resource yet; grant at a broader scope |
| `google_gemini_data_analytics_data_agent_iam_policy` | no kind grants on google_gemini_data_analytics_data_agent per resource yet; grant at a broader scope |
| `google_gemini_repository_group_iam_binding` | no kind grants on google_gemini_repository_group per resource yet; grant at a broader scope |
| `google_gemini_repository_group_iam_member` | no kind grants on google_gemini_repository_group per resource yet; grant at a broader scope |
| `google_gemini_repository_group_iam_policy` | no kind grants on google_gemini_repository_group per resource yet; grant at a broader scope |
| `google_gke_backup_backup_plan_iam_binding` | no kind grants on google_gke_backup_backup_plan per resource yet; grant at a broader scope |
| `google_gke_backup_backup_plan_iam_member` | no kind grants on google_gke_backup_backup_plan per resource yet; grant at a broader scope |
| `google_gke_backup_backup_plan_iam_policy` | no kind grants on google_gke_backup_backup_plan per resource yet; grant at a broader scope |
| `google_gke_backup_restore_plan_iam_binding` | no kind grants on google_gke_backup_restore_plan per resource yet; grant at a broader scope |
| `google_gke_backup_restore_plan_iam_member` | no kind grants on google_gke_backup_restore_plan per resource yet; grant at a broader scope |
| `google_gke_backup_restore_plan_iam_policy` | no kind grants on google_gke_backup_restore_plan per resource yet; grant at a broader scope |
| `google_gke_hub_feature_iam_binding` | no kind grants on google_gke_hub_feature per resource yet; grant at a broader scope |
| `google_gke_hub_feature_iam_member` | no kind grants on google_gke_hub_feature per resource yet; grant at a broader scope |
| `google_gke_hub_feature_iam_policy` | no kind grants on google_gke_hub_feature per resource yet; grant at a broader scope |
| `google_gke_hub_membership_iam_binding` | no kind grants on google_gke_hub_membership per resource yet; grant at a broader scope |
| `google_gke_hub_membership_iam_member` | no kind grants on google_gke_hub_membership per resource yet; grant at a broader scope |
| `google_gke_hub_membership_iam_policy` | no kind grants on google_gke_hub_membership per resource yet; grant at a broader scope |
| `google_gke_hub_scope_iam_binding` | no kind grants on google_gke_hub_scope per resource yet; grant at a broader scope |
| `google_gke_hub_scope_iam_member` | no kind grants on google_gke_hub_scope per resource yet; grant at a broader scope |
| `google_gke_hub_scope_iam_policy` | no kind grants on google_gke_hub_scope per resource yet; grant at a broader scope |
| `google_healthcare_consent_store_iam_binding` | no kind grants on google_healthcare_consent_store per resource yet; grant at a broader scope |
| `google_healthcare_consent_store_iam_member` | no kind grants on google_healthcare_consent_store per resource yet; grant at a broader scope |
| `google_healthcare_consent_store_iam_policy` | no kind grants on google_healthcare_consent_store per resource yet; grant at a broader scope |
| `google_healthcare_dataset_iam_binding` | no kind grants on google_healthcare_dataset per resource yet; grant at a broader scope |
| `google_healthcare_dataset_iam_member` | no kind grants on google_healthcare_dataset per resource yet; grant at a broader scope |
| `google_healthcare_dataset_iam_policy` | no kind grants on google_healthcare_dataset per resource yet; grant at a broader scope |
| `google_healthcare_dicom_store_iam_binding` | no kind grants on google_healthcare_dicom_store per resource yet; grant at a broader scope |
| `google_healthcare_dicom_store_iam_member` | no kind grants on google_healthcare_dicom_store per resource yet; grant at a broader scope |
| `google_healthcare_dicom_store_iam_policy` | no kind grants on google_healthcare_dicom_store per resource yet; grant at a broader scope |
| `google_healthcare_fhir_store_iam_binding` | no kind grants on google_healthcare_fhir_store per resource yet; grant at a broader scope |
| `google_healthcare_fhir_store_iam_member` | no kind grants on google_healthcare_fhir_store per resource yet; grant at a broader scope |
| `google_healthcare_fhir_store_iam_policy` | no kind grants on google_healthcare_fhir_store per resource yet; grant at a broader scope |
| `google_healthcare_hl7_v2_store_iam_binding` | no kind grants on google_healthcare_hl7_v2_store per resource yet; grant at a broader scope |
| `google_healthcare_hl7_v2_store_iam_member` | no kind grants on google_healthcare_hl7_v2_store per resource yet; grant at a broader scope |
| `google_healthcare_hl7_v2_store_iam_policy` | no kind grants on google_healthcare_hl7_v2_store per resource yet; grant at a broader scope |
| `google_iam_workforce_pool_iam_binding` | no kind grants on google_iam_workforce_pool per resource yet; grant at a broader scope |
| `google_iam_workforce_pool_iam_member` | no kind grants on google_iam_workforce_pool per resource yet; grant at a broader scope |
| `google_iam_workforce_pool_iam_policy` | no kind grants on google_iam_workforce_pool per resource yet; grant at a broader scope |
| `google_iam_workload_identity_pool_iam_binding` | no kind grants on google_iam_workload_identity_pool per resource yet; grant at a broader scope |
| `google_iam_workload_identity_pool_iam_member` | no kind grants on google_iam_workload_identity_pool per resource yet; grant at a broader scope |
| `google_iam_workload_identity_pool_iam_policy` | no kind grants on google_iam_workload_identity_pool per resource yet; grant at a broader scope |
| `google_iap_agent_registry_agent_iam_binding` | no kind grants on google_iap_agent_registry_agent per resource yet; grant at a broader scope |
| `google_iap_agent_registry_agent_iam_member` | no kind grants on google_iap_agent_registry_agent per resource yet; grant at a broader scope |
| `google_iap_agent_registry_agent_iam_policy` | no kind grants on google_iap_agent_registry_agent per resource yet; grant at a broader scope |
| `google_iap_agent_registry_endpoint_iam_binding` | no kind grants on google_iap_agent_registry_endpoint per resource yet; grant at a broader scope |
| `google_iap_agent_registry_endpoint_iam_member` | no kind grants on google_iap_agent_registry_endpoint per resource yet; grant at a broader scope |
| `google_iap_agent_registry_endpoint_iam_policy` | no kind grants on google_iap_agent_registry_endpoint per resource yet; grant at a broader scope |
| `google_iap_agent_registry_iam_binding` | no kind grants on google_iap_agent_registry per resource yet; grant at a broader scope |
| `google_iap_agent_registry_iam_member` | no kind grants on google_iap_agent_registry per resource yet; grant at a broader scope |
| `google_iap_agent_registry_iam_policy` | no kind grants on google_iap_agent_registry per resource yet; grant at a broader scope |
| `google_iap_agent_registry_mcp_server_iam_binding` | no kind grants on google_iap_agent_registry_mcp_server per resource yet; grant at a broader scope |
| `google_iap_agent_registry_mcp_server_iam_member` | no kind grants on google_iap_agent_registry_mcp_server per resource yet; grant at a broader scope |
| `google_iap_agent_registry_mcp_server_iam_policy` | no kind grants on google_iap_agent_registry_mcp_server per resource yet; grant at a broader scope |
| `google_iap_app_engine_service_iam_binding` | no kind grants on google_iap_app_engine_service per resource yet; grant at a broader scope |
| `google_iap_app_engine_service_iam_member` | no kind grants on google_iap_app_engine_service per resource yet; grant at a broader scope |
| `google_iap_app_engine_service_iam_policy` | no kind grants on google_iap_app_engine_service per resource yet; grant at a broader scope |
| `google_iap_app_engine_version_iam_binding` | no kind grants on google_iap_app_engine_version per resource yet; grant at a broader scope |
| `google_iap_app_engine_version_iam_member` | no kind grants on google_iap_app_engine_version per resource yet; grant at a broader scope |
| `google_iap_app_engine_version_iam_policy` | no kind grants on google_iap_app_engine_version per resource yet; grant at a broader scope |
| `google_iap_location_web_iam_binding` | no kind grants on google_iap_location_web per resource yet; grant at a broader scope |
| `google_iap_location_web_iam_member` | no kind grants on google_iap_location_web per resource yet; grant at a broader scope |
| `google_iap_location_web_iam_policy` | no kind grants on google_iap_location_web per resource yet; grant at a broader scope |
| `google_iap_tunnel_dest_group_iam_binding` | no kind grants on google_iap_tunnel_dest_group per resource yet; grant at a broader scope |
| `google_iap_tunnel_dest_group_iam_member` | no kind grants on google_iap_tunnel_dest_group per resource yet; grant at a broader scope |
| `google_iap_tunnel_dest_group_iam_policy` | no kind grants on google_iap_tunnel_dest_group per resource yet; grant at a broader scope |
| `google_iap_tunnel_iam_binding` | no kind grants on google_iap_tunnel per resource yet; grant at a broader scope |
| `google_iap_tunnel_iam_member` | no kind grants on google_iap_tunnel per resource yet; grant at a broader scope |
| `google_iap_tunnel_iam_policy` | no kind grants on google_iap_tunnel per resource yet; grant at a broader scope |
| `google_iap_tunnel_instance_iam_binding` | no kind grants on google_iap_tunnel_instance per resource yet; grant at a broader scope |
| `google_iap_tunnel_instance_iam_member` | no kind grants on google_iap_tunnel_instance per resource yet; grant at a broader scope |
| `google_iap_tunnel_instance_iam_policy` | no kind grants on google_iap_tunnel_instance per resource yet; grant at a broader scope |
| `google_iap_web_backend_service_iam_binding` | no kind grants on google_iap_web_backend_service per resource yet; grant at a broader scope |
| `google_iap_web_backend_service_iam_member` | no kind grants on google_iap_web_backend_service per resource yet; grant at a broader scope |
| `google_iap_web_backend_service_iam_policy` | no kind grants on google_iap_web_backend_service per resource yet; grant at a broader scope |
| `google_iap_web_cloud_run_service_iam_binding` | no kind grants on google_iap_web_cloud_run_service per resource yet; grant at a broader scope |
| `google_iap_web_cloud_run_service_iam_member` | no kind grants on google_iap_web_cloud_run_service per resource yet; grant at a broader scope |
| `google_iap_web_cloud_run_service_iam_policy` | no kind grants on google_iap_web_cloud_run_service per resource yet; grant at a broader scope |
| `google_iap_web_forwarding_rule_service_iam_binding` | no kind grants on google_iap_web_forwarding_rule_service per resource yet; grant at a broader scope |
| `google_iap_web_forwarding_rule_service_iam_member` | no kind grants on google_iap_web_forwarding_rule_service per resource yet; grant at a broader scope |
| `google_iap_web_forwarding_rule_service_iam_policy` | no kind grants on google_iap_web_forwarding_rule_service per resource yet; grant at a broader scope |
| `google_iap_web_iam_binding` | no kind grants on google_iap_web per resource yet; grant at a broader scope |
| `google_iap_web_iam_member` | no kind grants on google_iap_web per resource yet; grant at a broader scope |
| `google_iap_web_iam_policy` | no kind grants on google_iap_web per resource yet; grant at a broader scope |
| `google_iap_web_region_backend_service_iam_binding` | no kind grants on google_iap_web_region_backend_service per resource yet; grant at a broader scope |
| `google_iap_web_region_backend_service_iam_member` | no kind grants on google_iap_web_region_backend_service per resource yet; grant at a broader scope |
| `google_iap_web_region_backend_service_iam_policy` | no kind grants on google_iap_web_region_backend_service per resource yet; grant at a broader scope |
| `google_iap_web_region_forwarding_rule_service_iam_binding` | no kind grants on google_iap_web_region_forwarding_rule_service per resource yet; grant at a broader scope |
| `google_iap_web_region_forwarding_rule_service_iam_member` | no kind grants on google_iap_web_region_forwarding_rule_service per resource yet; grant at a broader scope |
| `google_iap_web_region_forwarding_rule_service_iam_policy` | no kind grants on google_iap_web_region_forwarding_rule_service per resource yet; grant at a broader scope |
| `google_iap_web_type_app_engine_iam_binding` | no kind grants on google_iap_web_type_app_engine per resource yet; grant at a broader scope |
| `google_iap_web_type_app_engine_iam_member` | no kind grants on google_iap_web_type_app_engine per resource yet; grant at a broader scope |
| `google_iap_web_type_app_engine_iam_policy` | no kind grants on google_iap_web_type_app_engine per resource yet; grant at a broader scope |
| `google_iap_web_type_compute_iam_binding` | no kind grants on google_iap_web_type_compute per resource yet; grant at a broader scope |
| `google_iap_web_type_compute_iam_member` | no kind grants on google_iap_web_type_compute per resource yet; grant at a broader scope |
| `google_iap_web_type_compute_iam_policy` | no kind grants on google_iap_web_type_compute per resource yet; grant at a broader scope |
| `google_kms_ekm_connection_iam_binding` | no kind grants on google_kms_ekm_connection per resource yet; grant at a broader scope |
| `google_kms_ekm_connection_iam_member` | no kind grants on google_kms_ekm_connection per resource yet; grant at a broader scope |
| `google_kms_ekm_connection_iam_policy` | no kind grants on google_kms_ekm_connection per resource yet; grant at a broader scope |
| `google_kms_key_ring_iam_binding` | no kind grants on google_kms_key_ring per resource yet; grant at a broader scope |
| `google_kms_key_ring_iam_member` | no kind grants on google_kms_key_ring per resource yet; grant at a broader scope |
| `google_kms_key_ring_iam_policy` | no kind grants on google_kms_key_ring per resource yet; grant at a broader scope |
| `google_logging_log_view_iam_binding` | no kind grants on google_logging_log_view per resource yet; grant at a broader scope |
| `google_logging_log_view_iam_member` | no kind grants on google_logging_log_view per resource yet; grant at a broader scope |
| `google_logging_log_view_iam_policy` | no kind grants on google_logging_log_view per resource yet; grant at a broader scope |
| `google_network_connectivity_hub_iam_binding` | no kind grants on google_network_connectivity_hub per resource yet; grant at a broader scope |
| `google_network_connectivity_hub_iam_member` | no kind grants on google_network_connectivity_hub per resource yet; grant at a broader scope |
| `google_network_connectivity_hub_iam_policy` | no kind grants on google_network_connectivity_hub per resource yet; grant at a broader scope |
| `google_network_security_address_group_iam_binding` | no kind grants on google_network_security_address_group per resource yet; grant at a broader scope |
| `google_network_security_address_group_iam_member` | no kind grants on google_network_security_address_group per resource yet; grant at a broader scope |
| `google_network_security_address_group_iam_policy` | no kind grants on google_network_security_address_group per resource yet; grant at a broader scope |
| `google_privateca_certificate_template_iam_binding` | no kind grants on google_privateca_certificate_template per resource yet; grant at a broader scope |
| `google_privateca_certificate_template_iam_member` | no kind grants on google_privateca_certificate_template per resource yet; grant at a broader scope |
| `google_privateca_certificate_template_iam_policy` | no kind grants on google_privateca_certificate_template per resource yet; grant at a broader scope |
| `google_pubsub_schema_iam_binding` | no kind grants on google_pubsub_schema per resource yet; grant at a broader scope |
| `google_pubsub_schema_iam_member` | no kind grants on google_pubsub_schema per resource yet; grant at a broader scope |
| `google_pubsub_schema_iam_policy` | no kind grants on google_pubsub_schema per resource yet; grant at a broader scope |
| `google_pubsub_subscription_iam_binding` | no kind grants on google_pubsub_subscription per resource yet; grant at a broader scope |
| `google_pubsub_subscription_iam_member` | no kind grants on google_pubsub_subscription per resource yet; grant at a broader scope |
| `google_pubsub_subscription_iam_policy` | no kind grants on google_pubsub_subscription per resource yet; grant at a broader scope |
| `google_scc_source_iam_binding` | no kind grants on google_scc_source per resource yet; grant at a broader scope |
| `google_scc_source_iam_member` | no kind grants on google_scc_source per resource yet; grant at a broader scope |
| `google_scc_source_iam_policy` | no kind grants on google_scc_source per resource yet; grant at a broader scope |
| `google_scc_v2_organization_source_iam_binding` | no kind grants on google_scc_v2_organization_source per resource yet; grant at a broader scope |
| `google_scc_v2_organization_source_iam_member` | no kind grants on google_scc_v2_organization_source per resource yet; grant at a broader scope |
| `google_scc_v2_organization_source_iam_policy` | no kind grants on google_scc_v2_organization_source per resource yet; grant at a broader scope |
| `google_secure_source_manager_instance_iam_binding` | no kind grants on google_secure_source_manager_instance per resource yet; grant at a broader scope |
| `google_secure_source_manager_instance_iam_member` | no kind grants on google_secure_source_manager_instance per resource yet; grant at a broader scope |
| `google_secure_source_manager_instance_iam_policy` | no kind grants on google_secure_source_manager_instance per resource yet; grant at a broader scope |
| `google_secure_source_manager_repository_iam_binding` | no kind grants on google_secure_source_manager_repository per resource yet; grant at a broader scope |
| `google_secure_source_manager_repository_iam_member` | no kind grants on google_secure_source_manager_repository per resource yet; grant at a broader scope |
| `google_secure_source_manager_repository_iam_policy` | no kind grants on google_secure_source_manager_repository per resource yet; grant at a broader scope |
| `google_service_directory_namespace_iam_binding` | no kind grants on google_service_directory_namespace per resource yet; grant at a broader scope |
| `google_service_directory_namespace_iam_member` | no kind grants on google_service_directory_namespace per resource yet; grant at a broader scope |
| `google_service_directory_namespace_iam_policy` | no kind grants on google_service_directory_namespace per resource yet; grant at a broader scope |
| `google_service_directory_service_iam_binding` | no kind grants on google_service_directory_service per resource yet; grant at a broader scope |
| `google_service_directory_service_iam_member` | no kind grants on google_service_directory_service per resource yet; grant at a broader scope |
| `google_service_directory_service_iam_policy` | no kind grants on google_service_directory_service per resource yet; grant at a broader scope |
| `google_sourcerepo_repository_iam_binding` | no kind grants on google_sourcerepo_repository per resource yet; grant at a broader scope |
| `google_sourcerepo_repository_iam_member` | no kind grants on google_sourcerepo_repository per resource yet; grant at a broader scope |
| `google_sourcerepo_repository_iam_policy` | no kind grants on google_sourcerepo_repository per resource yet; grant at a broader scope |
| `google_spanner_database_iam_binding` | no kind grants on google_spanner_database per resource yet; grant at a broader scope |
| `google_spanner_database_iam_member` | no kind grants on google_spanner_database per resource yet; grant at a broader scope |
| `google_spanner_database_iam_policy` | no kind grants on google_spanner_database per resource yet; grant at a broader scope |
| `google_spanner_instance_iam_binding` | no kind grants on google_spanner_instance per resource yet; grant at a broader scope |
| `google_spanner_instance_iam_member` | no kind grants on google_spanner_instance per resource yet; grant at a broader scope |
| `google_spanner_instance_iam_policy` | no kind grants on google_spanner_instance per resource yet; grant at a broader scope |
| `google_storage_managed_folder_iam_binding` | no kind grants on google_storage_managed_folder per resource yet; grant at a broader scope |
| `google_storage_managed_folder_iam_member` | no kind grants on google_storage_managed_folder per resource yet; grant at a broader scope |
| `google_storage_managed_folder_iam_policy` | no kind grants on google_storage_managed_folder per resource yet; grant at a broader scope |
| `google_tags_tag_key_iam_binding` | no kind grants on google_tags_tag_key per resource yet; grant at a broader scope |
| `google_tags_tag_key_iam_member` | no kind grants on google_tags_tag_key per resource yet; grant at a broader scope |
| `google_tags_tag_key_iam_policy` | no kind grants on google_tags_tag_key per resource yet; grant at a broader scope |
| `google_tags_tag_value_iam_binding` | no kind grants on google_tags_tag_value per resource yet; grant at a broader scope |
| `google_tags_tag_value_iam_member` | no kind grants on google_tags_tag_value per resource yet; grant at a broader scope |
| `google_tags_tag_value_iam_policy` | no kind grants on google_tags_tag_value per resource yet; grant at a broader scope |
| `google_vertex_ai_reasoning_engine_iam_binding` | no kind grants on google_vertex_ai_reasoning_engine per resource yet; grant at a broader scope |
| `google_vertex_ai_reasoning_engine_iam_member` | no kind grants on google_vertex_ai_reasoning_engine per resource yet; grant at a broader scope |
| `google_vertex_ai_reasoning_engine_iam_policy` | no kind grants on google_vertex_ai_reasoning_engine per resource yet; grant at a broader scope |
| `google_workbench_instance_iam_binding` | no kind grants on google_workbench_instance per resource yet; grant at a broader scope |
| `google_workbench_instance_iam_member` | no kind grants on google_workbench_instance per resource yet; grant at a broader scope |
| `google_workbench_instance_iam_policy` | no kind grants on google_workbench_instance per resource yet; grant at a broader scope |
| `google_workstations_workstation_config_iam_binding` | no kind grants on google_workstations_workstation_config per resource yet; grant at a broader scope |
| `google_workstations_workstation_config_iam_member` | no kind grants on google_workstations_workstation_config per resource yet; grant at a broader scope |
| `google_workstations_workstation_config_iam_policy` | no kind grants on google_workstations_workstation_config per resource yet; grant at a broader scope |
| `google_workstations_workstation_iam_binding` | no kind grants on google_workstations_workstation per resource yet; grant at a broader scope |
| `google_workstations_workstation_iam_member` | no kind grants on google_workstations_workstation per resource yet; grant at a broader scope |
| `google_workstations_workstation_iam_policy` | no kind grants on google_workstations_workstation per resource yet; grant at a broader scope |

### Composed (6)

| Resource | Recorded reason |
|---|---|
| `google_bigquery_dataset_access` | the GcpBigQueryDataset spec models dataset access entries directly on the dataset, which is this standalone resource's entire surface |
| `google_logging_billing_account_exclusion` | GcpLoggingSink models sink exclusions inline (spec.exclusions); this standalone resource manages the same surface on the scope's console-managed _Default sink |
| `google_logging_folder_exclusion` | GcpLoggingSink models sink exclusions inline (spec.exclusions); this standalone resource manages the same surface on the scope's console-managed _Default sink |
| `google_logging_organization_exclusion` | GcpLoggingSink models sink exclusions inline (spec.exclusions); this standalone resource manages the same surface on the scope's console-managed _Default sink |
| `google_logging_project_exclusion` | GcpLoggingSink models sink exclusions inline (spec.exclusions); this standalone resource manages the same surface on the scope's console-managed _Default sink |
| `google_project_iam_member_remove` | declarative member removal is inherent to the additive iam_members reconciliation on the IAM member kinds (GcpProjectIamMember); a dedicated removal escape hatch is redundant |

### Deferred (575)

| Resource | Recorded reason |
|---|---|
| `google_access_context_manager_access_level` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_access_level_condition` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_access_levels` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_access_policy` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_authorized_orgs_desc` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_egress_policy` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_gcp_user_access_binding` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_ingress_policy` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_service_perimeter` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_service_perimeter_dry_run_egress_policy` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_service_perimeter_dry_run_ingress_policy` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_service_perimeter_dry_run_resource` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_service_perimeter_egress_policy` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_service_perimeter_ingress_policy` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_service_perimeter_resource` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_access_context_manager_service_perimeters` | VPC Service Controls surface judged as an access-policy/access-level/service-perimeter kind family; deferred pending demand |
| `google_active_directory_domain` | Managed Microsoft AD judged as a managed-domain kind (with domain trusts composed); deferred pending demand |
| `google_active_directory_domain_trust` | Managed Microsoft AD judged as a managed-domain kind (with domain trusts composed); deferred pending demand |
| `google_agent_identity_auth_provider` | agent-platform identity surfaces are emerging and pre-consolidation; deferred pending demand |
| `google_agent_registry_binding` | agent-platform registry surfaces are emerging and pre-consolidation; deferred pending demand |
| `google_agent_registry_service` | agent-platform registry surfaces are emerging and pre-consolidation; deferred pending demand |
| `google_agentic_applications_analyst_agent_persona` | Agentic Applications analyst personas are a conversational-analytics specialty; deferred pending demand |
| `google_alloydb_backup` | judged to fold into the existing GcpAlloyDbCluster kind's spec (on-demand backups); the composition is not built |
| `google_apigee_addons_config` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_api` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_api_deployment` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_api_product` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_app_group` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_control_plane_access` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_data_collector` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_datastore` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_developer` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_developer_app` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_dns_zone` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_endpoint_attachment` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_env_keystore` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_env_references` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_envgroup` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_envgroup_attachment` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_environment` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_environment_addons_config` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_environment_api_revision_deployment` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_environment_debugmask` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_environment_keyvaluemaps` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_environment_keyvaluemaps_entries` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_flowhook` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_instance` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_instance_attachment` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_keystores_aliases_key_cert_file` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_keystores_aliases_pkcs12` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_keystores_aliases_self_signed_cert` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_nat_address` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_organization` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_security_action` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_security_feedback` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_security_monitoring_condition` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_security_profile_v2` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_sharedflow` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_sharedflow_deployment` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_space` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_sync_authorization` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apigee_target_server` | Apigee API management is a named niche family (an eventual ~8-10 kind family: organization, environment, environment group, instance, proxies/products/developers/apps); deferred pending demand |
| `google_apihub_api_hub_instance` | API Hub is a new service and pairs with the Apigee deferral; deferred pending demand |
| `google_apihub_curation` | API Hub is a new service and pairs with the Apigee deferral; deferred pending demand |
| `google_apihub_host_project_registration` | API Hub is a new service and pairs with the Apigee deferral; deferred pending demand |
| `google_apihub_plugin` | API Hub is a new service and pairs with the Apigee deferral; deferred pending demand |
| `google_apihub_plugin_instance` | API Hub is a new service and pairs with the Apigee deferral; deferred pending demand |
| `google_apihub_runtime_project_attachment` | API Hub governance attachments are a specialty; deferred pending demand |
| `google_apphub_application` | App Hub is an organizing overlay with low IaC demand today; deferred |
| `google_apphub_boundary` | App Hub is an organizing overlay with low IaC demand today; deferred |
| `google_apphub_service` | App Hub is an organizing overlay with low IaC demand today; deferred |
| `google_apphub_service_project_attachment` | App Hub is an organizing overlay with low IaC demand today; deferred |
| `google_apphub_workload` | App Hub is an organizing overlay with low IaC demand today; deferred |
| `google_artifact_registry_project_config` | judged to fold into the existing GcpArtifactRegistryRepo kind's spec (project-level config and cleanup rules); the composition is not built |
| `google_artifact_registry_rule` | judged to fold into the existing GcpArtifactRegistryRepo kind's spec (project-level config and cleanup rules); the composition is not built |
| `google_assured_workloads_workload` | Assured Workloads compliance folders are a regulated-industry specialty; deferred |
| `google_backup_dr_backup_plan` | Backup and DR judged as backup-vault and backup-plan kinds with companions composed; deferred pending demand |
| `google_backup_dr_backup_plan_association` | Backup and DR judged as backup-vault and backup-plan kinds with companions composed; deferred pending demand |
| `google_backup_dr_backup_vault` | Backup and DR judged as backup-vault and backup-plan kinds with companions composed; deferred pending demand |
| `google_backup_dr_management_server` | Backup and DR judged as backup-vault and backup-plan kinds with companions composed; deferred pending demand |
| `google_backup_dr_restore_workload` | Backup and DR judged as backup-vault and backup-plan kinds with companions composed; deferred pending demand |
| `google_backup_dr_service_config` | Backup and DR judged as backup-vault and backup-plan kinds with companions composed; deferred pending demand |
| `google_beyondcorp_security_gateway` | BeyondCorp app connectors are a zero-trust specialty; deferred |
| `google_beyondcorp_security_gateway_application` | BeyondCorp app connectors are a zero-trust specialty; deferred |
| `google_biglake_catalog` | BigLake catalog metadata is emerging; revisit with lakehouse demand |
| `google_biglake_database` | BigLake catalog metadata is emerging; revisit with lakehouse demand |
| `google_biglake_hive_catalog` | BigLake Hive metastore catalogs, databases, and tables are a lakehouse metastore specialty; deferred pending demand |
| `google_biglake_hive_database` | BigLake Hive metastore catalogs, databases, and tables are a lakehouse metastore specialty; deferred pending demand |
| `google_biglake_hive_table` | BigLake Hive metastore catalogs, databases, and tables are a lakehouse metastore specialty; deferred pending demand |
| `google_biglake_iceberg_catalog` | BigLake catalog metadata is emerging; revisit with lakehouse demand |
| `google_biglake_iceberg_namespace` | BigLake catalog metadata is emerging; revisit with lakehouse demand |
| `google_biglake_iceberg_table` | BigLake catalog metadata is emerging; revisit with lakehouse demand |
| `google_biglake_table` | BigLake catalog metadata is emerging; revisit with lakehouse demand |
| `google_bigquery_analytics_hub_data_exchange` | Analytics Hub judged as data-exchange and listing kinds (subscriptions composed); deferred pending demand |
| `google_bigquery_analytics_hub_listing` | Analytics Hub judged as data-exchange and listing kinds (subscriptions composed); deferred pending demand |
| `google_bigquery_analytics_hub_listing_subscription` | Analytics Hub judged as data-exchange and listing kinds (subscriptions composed); deferred pending demand |
| `google_bigquery_analytics_hub_query_template` | Analytics Hub judged as data-exchange and listing kinds (subscriptions composed); deferred pending demand |
| `google_bigquery_bi_reservation` | candidate kind -- BI Engine's in-memory acceleration capacity, a singleton per project and location billed per GiB, a different product from slot reservations (GcpBigQueryReservation); nothing in the catalog references it, so it would be its own small kind (size, preferred tables) when demand appears |
| `google_bigquery_data_transfer_config` | judged to deserve a GcpBigQueryDataTransfer kind (scheduled queries and SaaS ingestion); deferred pending demand |
| `google_bigquery_data_transfer_data_source_enrollment` | BigQuery Data Transfer enrollment is a console-set-once switch beside the transfer configs, which are themselves deferred |
| `google_bigquery_datapolicyv2_data_policy` | BigQuery data policies judged as a data-policy kind on the v2 API; deferred pending demand |
| `google_bigquery_job` | BigQuery jobs are imperative one-shot operations, a poor declarative fit |
| `google_bigquery_routine` | judged to fold into the existing GcpBigQueryDataset kind's spec (stored routines); the composition is not built |
| `google_bigquery_row_access_policy` | judged to fold into the existing GcpBigQueryTable kind's spec (row-level access policies); the composition is not built |
| `google_bigtable_app_profile` | judged to fold into the existing GcpBigtableInstance kind's spec (app profiles); the composition is not built |
| `google_bigtable_authorized_view` | judged to fold into the existing GcpBigtableTable kind's spec (views and schema bundles); the composition is not built |
| `google_bigtable_logical_view` | judged to fold into the existing GcpBigtableTable kind's spec (views and schema bundles); the composition is not built |
| `google_bigtable_materialized_view` | judged to fold into the existing GcpBigtableTable kind's spec (views and schema bundles); the composition is not built |
| `google_bigtable_schema_bundle` | judged to fold into the existing GcpBigtableTable kind's spec (views and schema bundles); the composition is not built |
| `google_billing_project_info` | judged to fold into the existing GcpProject kind's spec (billing-account link); the composition is not built |
| `google_billing_subaccount` | billing subaccounts serve resellers; deferred |
| `google_ces_agent` | Customer Engagement Suite conversational-agent authoring is a specialty family; deferred pending demand |
| `google_ces_app` | Customer Engagement Suite conversational-agent authoring is a specialty family; deferred pending demand |
| `google_ces_app_root_agent_association` | Customer Engagement Suite conversational-agent authoring is a specialty family; deferred pending demand |
| `google_ces_app_version` | Customer Engagement Suite conversational-agent authoring is a specialty family; deferred pending demand |
| `google_ces_deployment` | Customer Engagement Suite conversational-agent authoring is a specialty family; deferred pending demand |
| `google_ces_example` | Customer Engagement Suite conversational-agent authoring is a specialty family; deferred pending demand |
| `google_ces_guardrail` | Customer Engagement Suite conversational-agent authoring is a specialty family; deferred pending demand |
| `google_ces_tool` | Customer Engagement Suite conversational-agent authoring is a specialty family; deferred pending demand |
| `google_ces_toolset` | Customer Engagement Suite conversational-agent authoring is a specialty family; deferred pending demand |
| `google_chronicle_big_query_export` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_case_close_definition` | Chronicle SecOps SOAR case definitions are a security-operations specialty; deferred |
| `google_chronicle_case_stage_definition` | Chronicle SecOps SOAR case definitions are a security-operations specialty; deferred |
| `google_chronicle_case_tag_definition` | Chronicle SecOps SOAR case definitions are a security-operations specialty; deferred |
| `google_chronicle_custom_list` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_dashboard_chart` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_data_access_label` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_data_access_scope` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_data_export` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_data_table` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_data_table_row` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_environment` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_environment_group` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_feed` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_findings_refinement` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_findings_refinement_deployment` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_native_dashboard` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_parser` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_parser_extension` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_reference_list` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_retrohunt` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_rule` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_rule_deployment` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_chronicle_soar_network` | Chronicle SecOps SOAR networks are a security-operations specialty; deferred |
| `google_chronicle_watchlist` | Chronicle SecOps is a named niche family (an eventual ~8 kind family); deferred pending demand |
| `google_cloud_asset_folder_feed` | Cloud Asset feeds judged as one feed kind with project/folder/organization scope; deferred pending demand |
| `google_cloud_asset_organization_feed` | Cloud Asset feeds judged as one feed kind with project/folder/organization scope; deferred pending demand |
| `google_cloud_asset_project_feed` | Cloud Asset feeds judged as one feed kind with project/folder/organization scope; deferred pending demand |
| `google_cloud_ids_endpoint` | Cloud IDS is superseded in practice by NGFW intrusion features; deferred |
| `google_cloud_quotas_quota_adjuster_settings` | quota preferences are rarely IaC-managed; deferred |
| `google_cloud_quotas_quota_preference` | quota preferences are rarely IaC-managed; deferred |
| `google_cloud_security_compliance_cloud_control` | Compliance Manager frameworks are org-governance surface; deferred pending demand |
| `google_cloud_security_compliance_framework` | Compliance Manager frameworks are org-governance surface; deferred pending demand |
| `google_cloud_security_compliance_framework_deployment` | Compliance Manager frameworks are org-governance surface; deferred pending demand |
| `google_cloud_support_support_event_subscription` | Cloud Support event subscriptions are operational tooling, not provisioned infrastructure; deferred |
| `google_clouddomains_registration` | domain registration through IaC is rare; deferred |
| `google_colab_notebook_execution` | a one-shot notebook run: every argument is immutable and the resource completes rather than lives, so it is an action, not infrastructure -- the recurring form is GcpColabSchedule's notebook_execution_job arm |
| `google_compute_attached_disk` | judged to fold into the existing GcpComputeInstance kind's spec (attached disks, from-template creation, and instance settings); the composition is not built |
| `google_compute_bulk_per_instance_config` | batch-stamping named instances into a managed instance group is not bridged by the pinned Pulumi SDK, and the capability is reachable through the per-instance configuration surface the managed-instance-group kind models; re-evaluate when the Pulumi bridge ships the resource |
| `google_compute_cross_site_network` | Cross-Site Interconnect (cross-site networks, wire groups) is specialty networking; deferred pending demand |
| `google_compute_disk_async_replication` | judged to fold into the existing GcpComputeDisk kind's spec (snapshots, regional disks, resource policies, and async replication); the composition is not built |
| `google_compute_disk_resource_policy_attachment` | judged to fold into the existing GcpComputeDisk kind's spec (snapshots, regional disks, resource policies, and async replication); the composition is not built |
| `google_compute_firewall_policy_with_rules` | the all-in-one variant of the policy GcpHierarchicalFirewallPolicy composes from the policy, rule, and association resources; two shapes for one policy would give the catalog two truths |
| `google_compute_global_vm_extension_policy` | VM extension policies are emerging fleet tooling; deferred pending demand |
| `google_compute_instance_from_template` | judged to fold into the existing GcpComputeInstance kind's spec (attached disks, from-template creation, and instance settings); the composition is not built |
| `google_compute_instance_group` | hand-rolled static VM pools exist to serve as load-balancer backends; the capability composes with the backend-service kind's group edge when demand appears, and managed instance groups manage their own membership |
| `google_compute_instance_group_membership` | per-instance membership in a hand-rolled static VM pool; composes with the backend-service kind's group edge when demand appears, and managed instance groups manage their own membership |
| `google_compute_instance_group_named_port` | attaches a named port to an instance group so a backend service can address it by name; composes with the backend-service kind's group edge when demand appears |
| `google_compute_instance_settings` | judged to fold into the existing GcpComputeInstance kind's spec (attached disks, from-template creation, and instance settings); the composition is not built |
| `google_compute_instant_snapshot` | judged to fold into the existing GcpComputeDisk kind's spec (snapshots, regional disks, resource policies, and async replication); the composition is not built |
| `google_compute_interconnect` | physical interconnects, sole-tenancy nodes, capacity reservations, packet mirroring, and public IP prefixes are niche surfaces; deferred |
| `google_compute_interconnect_attachment` | judged to deserve an interconnect-attachment kind; deferred pending demand |
| `google_compute_interconnect_attachment_group` | physical interconnects, sole-tenancy nodes, capacity reservations, packet mirroring, and public IP prefixes are niche surfaces; deferred |
| `google_compute_interconnect_group` | physical interconnects, sole-tenancy nodes, capacity reservations, packet mirroring, and public IP prefixes are niche surfaces; deferred |
| `google_compute_network_attachment` | judged to fold into the existing GcpVpcNetwork kind's spec (static routes and network attachments); the composition is not built |
| `google_compute_network_endpoint` | superseded by composition -- GcpNetworkEndpointGroup writes a zonal group's membership as one set through google_compute_network_endpoints (the manifest's list is the membership), so the per-endpoint resource has no separate role in the catalog |
| `google_compute_network_firewall_policy_with_rules` | the all-in-one variant of the policy GcpNetworkFirewallPolicy composes from the policy, rule, and association resources; two shapes for one policy would give the catalog two truths |
| `google_compute_node_group` | physical interconnects, sole-tenancy nodes, capacity reservations, packet mirroring, and public IP prefixes are niche surfaces; deferred |
| `google_compute_node_template` | physical interconnects, sole-tenancy nodes, capacity reservations, packet mirroring, and public IP prefixes are niche surfaces; deferred |
| `google_compute_organization_security_policy` | organization security policies are org-admin surface (hierarchical firewall policies are the project-reachable path); deferred pending demand |
| `google_compute_organization_security_policy_association` | organization security policies are org-admin surface (hierarchical firewall policies are the project-reachable path); deferred pending demand |
| `google_compute_organization_security_policy_rule` | organization security policies are org-admin surface (hierarchical firewall policies are the project-reachable path); deferred pending demand |
| `google_compute_packet_mirroring` | physical interconnects, sole-tenancy nodes, capacity reservations, packet mirroring, and public IP prefixes are niche surfaces; deferred |
| `google_compute_preview_feature` | preview-feature opt-ins are not durable infrastructure; deferred |
| `google_compute_project_cloud_armor_tier` | judged to fold into the existing GcpProject kind's spec (project-level compute defaults and metadata); the composition is not built |
| `google_compute_project_default_network_tier` | judged to fold into the existing GcpProject kind's spec (project-level compute defaults and metadata); the composition is not built |
| `google_compute_project_metadata` | judged to fold into the existing GcpProject kind's spec (project-level compute defaults and metadata); the composition is not built |
| `google_compute_project_metadata_item` | judged to fold into the existing GcpProject kind's spec (project-level compute defaults and metadata); the composition is not built |
| `google_compute_public_advertised_prefix` | physical interconnects, sole-tenancy nodes, capacity reservations, packet mirroring, and public IP prefixes are niche surfaces; deferred |
| `google_compute_public_delegated_prefix` | physical interconnects, sole-tenancy nodes, capacity reservations, packet mirroring, and public IP prefixes are niche surfaces; deferred |
| `google_compute_region_commitment` | physical interconnects, sole-tenancy nodes, capacity reservations, packet mirroring, and public IP prefixes are niche surfaces; deferred |
| `google_compute_region_composite_health_check` | composite health-check aggregation is emerging load-balancing surface; deferred pending demand |
| `google_compute_region_disk` | judged to fold into the existing GcpComputeDisk kind's spec (snapshots, regional disks, resource policies, and async replication); the composition is not built |
| `google_compute_region_disk_resource_policy_attachment` | judged to fold into the existing GcpComputeDisk kind's spec (snapshots, regional disks, resource policies, and async replication); the composition is not built |
| `google_compute_region_health_aggregation_policy` | composite health-check aggregation is emerging load-balancing surface; deferred pending demand |
| `google_compute_region_health_source` | composite health-check aggregation is emerging load-balancing surface; deferred pending demand |
| `google_compute_region_instant_snapshot` | judged to fold into the existing GcpComputeDisk kind's spec (snapshots, regional disks, resource policies, and async replication); the composition is not built |
| `google_compute_region_network_endpoint` | regional/internal L7 load-balancer surface; deferred pending demand — the preferred shape is folding each regional variant into its owning global kind (the SSL-policy one-kind-both-variants grain) once those kinds' live proofs settle, never a facade kind duplicating already-consumed resources |
| `google_compute_region_network_firewall_policy_with_rules` | the all-in-one variant of the policy GcpNetworkFirewallPolicy composes from the policy, rule, and association resources; two shapes for one policy would give the catalog two truths |
| `google_compute_region_security_policy_rule` | superseded by composition -- GcpCloudArmorPolicy carries its rules inline on both the global and the regional security policy (spec.rules), so the standalone rule resource has no separate role in the catalog |
| `google_compute_region_target_tcp_proxy` | regional/internal L7 load-balancer surface; deferred pending demand — the preferred shape is folding each regional variant into its owning global kind (the SSL-policy one-kind-both-variants grain) once those kinds' live proofs settle, never a facade kind duplicating already-consumed resources |
| `google_compute_reservation` | physical interconnects, sole-tenancy nodes, capacity reservations, packet mirroring, and public IP prefixes are niche surfaces; deferred |
| `google_compute_resource_policy` | judged to fold into the existing GcpComputeDisk kind's spec (snapshots, regional disks, resource policies, and async replication); the composition is not built |
| `google_compute_resource_policy_attachment` | judged to fold into the existing GcpComputeDisk kind's spec (snapshots, regional disks, resource policies, and async replication); the composition is not built |
| `google_compute_rollout_plan` | compute rollout plans are emerging release tooling; deferred pending demand |
| `google_compute_route` | judged to fold into the existing GcpVpcNetwork kind's spec (static routes and network attachments); the composition is not built |
| `google_compute_router_named_set` | judged to fold into the existing GcpRouterNat kind and the router family's specs; the composition is not built |
| `google_compute_router_nat_address` | judged to fold into the existing GcpRouterNat kind and the router family's specs; the composition is not built |
| `google_compute_router_route_policy` | BGP import/export route policies on a Cloud Router; GcpHaVpnConnection sessions reference policies by name (import_policies / export_policies) and the policy resource itself is its own kind on the first ask |
| `google_compute_security_policy_rule` | superseded by composition -- GcpCloudArmorPolicy carries its rules inline on both the global and the regional security policy (spec.rules), so the standalone rule resource has no separate role in the catalog |
| `google_compute_snapshot` | judged to fold into the existing GcpComputeDisk kind's spec (snapshots, regional disks, resource policies, and async replication); the composition is not built |
| `google_compute_snapshot_settings` | judged to fold into the existing GcpComputeDisk kind's spec (snapshots, regional disks, resource policies, and async replication); the composition is not built |
| `google_compute_storage_pool` | judged to deserve a Hyperdisk storage-pool kind; deferred pending demand |
| `google_compute_target_grpc_proxy` | TCP/SSL/gRPC proxy-based load-balancer variants; deferred pending demand — the HTTP(S) proxy path is modeled by the target-proxy kinds, and non-HTTP proxy load balancers carry no recorded ask |
| `google_compute_target_instance` | physical interconnects, sole-tenancy nodes, capacity reservations, packet mirroring, and public IP prefixes are niche surfaces; deferred |
| `google_compute_target_ssl_proxy` | TCP/SSL/gRPC proxy-based load-balancer variants; deferred pending demand — the HTTP(S) proxy path is modeled by the target-proxy kinds, and non-HTTP proxy load balancers carry no recorded ask |
| `google_compute_target_tcp_proxy` | TCP/SSL/gRPC proxy-based load-balancer variants; deferred pending demand — the HTTP(S) proxy path is modeled by the target-proxy kinds, and non-HTTP proxy load balancers carry no recorded ask |
| `google_compute_wire_group` | Cross-Site Interconnect (cross-site networks, wire groups) is specialty networking; deferred pending demand |
| `google_compute_zone_vm_extension_policy` | VM extension policies are emerging fleet tooling; deferred pending demand |
| `google_config_deployment` | Infrastructure Manager deployments are themselves IaC orchestration, not catalog surface; deferred |
| `google_contact_center_insights_analysis_rule` | Contact Center AI Insights is a specialty; deferred |
| `google_contact_center_insights_assessment_rule` | Contact Center AI Insights is a specialty; deferred |
| `google_contact_center_insights_auto_labeling_rule` | Contact Center AI Insights is a specialty; deferred |
| `google_contact_center_insights_encryption_spec` | Contact Center AI Insights is a specialty; deferred |
| `google_contact_center_insights_qa_question` | Contact Center AI Insights is a specialty; deferred |
| `google_contact_center_insights_qa_scorecard` | Contact Center AI Insights is a specialty; deferred |
| `google_contact_center_insights_qa_scorecard_revision` | Contact Center AI Insights is a specialty; deferred |
| `google_contact_center_insights_view` | Contact Center AI Insights is a specialty; deferred |
| `google_container_analysis_occurrence` | an occurrence (a Binary Authorization attestation among them) is data a build or scanning pipeline writes per image digest against a note GcpBinaryAuthorizationAttestor owns; data-plane, not infrastructure |
| `google_container_attached_cluster` | attached and multi-cloud GKE clusters (AWS/Azure) are a specialty; deferred |
| `google_container_aws_cluster` | attached and multi-cloud GKE clusters (AWS/Azure) are a specialty; deferred |
| `google_container_aws_node_pool` | attached and multi-cloud GKE clusters (AWS/Azure) are a specialty; deferred |
| `google_container_azure_client` | attached and multi-cloud GKE clusters (AWS/Azure) are a specialty; deferred |
| `google_container_azure_cluster` | attached and multi-cloud GKE clusters (AWS/Azure) are a specialty; deferred |
| `google_container_azure_node_pool` | attached and multi-cloud GKE clusters (AWS/Azure) are a specialty; deferred |
| `google_data_fusion_instance` | judged to deserve a GcpDataFusionInstance kind; deferred pending demand |
| `google_data_lineage_config` | data lineage config folds into the Dataplex governance family judgment; deferred pending demand |
| `google_data_loss_prevention_content_policy` | Sensitive Data Protection is a data-governance specialty judged as its own kind family; deferred pending demand |
| `google_data_loss_prevention_deidentify_template` | Cloud DLP judged as template and job-trigger kinds (stored info types and discovery configs composed); deferred pending demand |
| `google_data_loss_prevention_discovery_config` | Cloud DLP judged as template and job-trigger kinds (stored info types and discovery configs composed); deferred pending demand |
| `google_data_loss_prevention_inspect_template` | Cloud DLP judged as template and job-trigger kinds (stored info types and discovery configs composed); deferred pending demand |
| `google_data_loss_prevention_job_trigger` | Cloud DLP judged as template and job-trigger kinds (stored info types and discovery configs composed); deferred pending demand |
| `google_data_loss_prevention_stored_info_type` | Cloud DLP judged as template and job-trigger kinds (stored info types and discovery configs composed); deferred pending demand |
| `google_data_pipeline_pipeline` | Data Pipelines is a thin wrapper with low usage; deferred |
| `google_database_migration_service_connection_profile` | Database Migration Service is episodic migration tooling, not steady-state infrastructure; deferred |
| `google_database_migration_service_migration_job` | Database Migration Service is episodic migration tooling, not steady-state infrastructure; deferred |
| `google_database_migration_service_private_connection` | Database Migration Service is episodic migration tooling, not steady-state infrastructure; deferred |
| `google_dataflow_job` | judged to deserve a GcpDataflowJob kind (long-running streaming pipelines); deferred pending demand |
| `google_dataform_folder` | folds into a Dataform repository kind whose core resource is beta-only at the pin and would enter through the google-beta admission list; deferred pending demand |
| `google_dataform_repository` | Dataform repositories are a data-transformation specialty judged as its own kind family; deferred pending demand |
| `google_dataform_team_folder` | folds into a Dataform repository kind whose core resource is beta-only at the pin and would enter through the google-beta admission list; deferred pending demand |
| `google_dataplex_aspect_type` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_asset` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_data_product` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_data_product_data_asset` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_datascan` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_entry` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_entry_group` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_entry_link` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_entry_type` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_glossary` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_glossary_category` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_glossary_term` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_lake` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_metadata_feed` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_task` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataplex_zone` | Dataplex data governance judged as a ~6 kind family (lake, zone, asset, datascan, catalog entries, glossary); deferred pending demand |
| `google_dataproc_batch` | Dataproc batches and jobs are imperative run-once workloads; deferred |
| `google_dataproc_gdc_application_environment` | Dataproc on GDC (Distributed Cloud) is a niche; deferred |
| `google_dataproc_gdc_service_instance` | Dataproc on GDC (Distributed Cloud) is a niche; deferred |
| `google_dataproc_gdc_spark_application` | Dataproc on GDC (Distributed Cloud) is a niche; deferred |
| `google_dataproc_job` | Dataproc batches and jobs are imperative run-once workloads; deferred |
| `google_dataproc_metastore_federation` | judged to deserve a GcpDataprocMetastore kind (federations composed); deferred pending demand |
| `google_dataproc_metastore_service` | judged to deserve a GcpDataprocMetastore kind (federations composed); deferred pending demand |
| `google_dataproc_session_template` | judged to fold into the existing Dataproc kinds' specs (workflow and session templates); the composition is not built |
| `google_dataproc_workflow_template` | judged to fold into the existing Dataproc kinds' specs (workflow and session templates); the composition is not built |
| `google_developer_connect_account_connector` | candidate kind: a Developer Connect account connector (per-user OAuth access to a code host for Developer Connect and Gemini Code Assist); no Cloud Build counterpart, built when demand appears |
| `google_developer_connect_connection` | candidate kind: Developer Connect's own code-host connection (GitHub, GitLab, Bitbucket, and generic HTTP hosts), parallel to GcpCloudBuildConnection; built when demand appears |
| `google_developer_connect_git_repository_link` | candidate companion kind of a Developer Connect connection (a linked repository, the GcpCloudBuildRepository analogue); GcpCloudBuildTrigger.developer_connect_event_config takes a link by name until it exists |
| `google_developer_connect_insights_config` | candidate kind: Developer Connect insights (delivery metadata linking builds and runtimes back to repositories); no Cloud Build counterpart, built when demand appears |
| `google_dialogflow_cx_entity_type` | conversation content authored in the Dialogflow CX console (or restored from GitHub), not infrastructure; GcpDialogflowCxAgent models the agent and the infrastructure this content refers to by name -- webhooks, tools, versions, environments, generative settings |
| `google_dialogflow_cx_flow` | conversation content authored in the Dialogflow CX console (or restored from GitHub), not infrastructure; GcpDialogflowCxAgent models the agent and the infrastructure this content refers to by name -- webhooks, tools, versions, environments, generative settings |
| `google_dialogflow_cx_generator` | conversation content authored in the Dialogflow CX console (or restored from GitHub), not infrastructure; GcpDialogflowCxAgent models the agent and the infrastructure this content refers to by name -- webhooks, tools, versions, environments, generative settings |
| `google_dialogflow_cx_intent` | conversation content authored in the Dialogflow CX console (or restored from GitHub), not infrastructure; GcpDialogflowCxAgent models the agent and the infrastructure this content refers to by name -- webhooks, tools, versions, environments, generative settings |
| `google_dialogflow_cx_page` | conversation content authored in the Dialogflow CX console (or restored from GitHub), not infrastructure; GcpDialogflowCxAgent models the agent and the infrastructure this content refers to by name -- webhooks, tools, versions, environments, generative settings |
| `google_dialogflow_cx_playbook` | conversation content authored in the Dialogflow CX console (or restored from GitHub), not infrastructure; GcpDialogflowCxAgent models the agent and the infrastructure this content refers to by name -- webhooks, tools, versions, environments, generative settings |
| `google_dialogflow_cx_test_case` | a conversation test case replays turns against console-authored flows and pages and records the results; it exercises conversation content, not infrastructure, and lives with that content |
| `google_dialogflow_encryption_spec` | the per-project, per-location customer-managed encryption key for Dialogflow -- CX agents included -- initialized once through the v2 encryptionSpec API; a candidate kind of its own (a location singleton holding one immutable kms_key), outside GcpDialogflowCxAgent, whose agents inherit it |
| `google_discovery_engine_acl_config` | a per-location singleton that names the identity provider ACL-enabled data stores enforce (GcpVertexAiSearchDataStore.acl_enabled); PATCH-only and never deleted; a candidate kind of its own -- a location-scoped identity setting, not a property of any one store |
| `google_discovery_engine_cmek_config` | a per-location CMEK registration that data stores and engines then reference by kms_key_name (both modeled as GcpKmsKey references); a candidate kind of its own -- a location-scoped key registration, not a property of any one store or engine |
| `google_discovery_engine_license_config` | Gemini Enterprise licensing -- a per-location subscription (tier, seat count, term) with one argument the pinned pulumi-gcp SDK lacks (last_user_update_time); a candidate kind beside google_discovery_engine_user_store, forged together when license administration is demanded |
| `google_discovery_engine_user_store` | Gemini Enterprise licensing -- the per-location user store that assigns license configs to users; PATCH-only and never deleted; a candidate kind beside google_discovery_engine_license_config, forged together when license administration is demanded |
| `google_dns_policy` | judged to fold into the existing GcpVpcNetwork kind's spec (per-network DNS server policy); the composition is not built |
| `google_dns_response_policy` | judged to deserve a GcpDnsResponsePolicy kind (DNS firewall, rules composed); deferred pending demand |
| `google_dns_response_policy_rule` | judged to deserve a GcpDnsResponsePolicy kind (DNS firewall, rules composed); deferred pending demand |
| `google_document_ai_schema` | a Document AI schema is only a container (display name and labels) for the schema versions a custom extractor is trained against, and those versions have no resource at the pin -- a candidate companion of GcpDocumentAiProcessor when they arrive |
| `google_edgecontainer_cluster` | Distributed Cloud Edge is a niche; deferred |
| `google_edgecontainer_node_pool` | Distributed Cloud Edge is a niche; deferred |
| `google_edgecontainer_vpn_connection` | Distributed Cloud Edge is a niche; deferred |
| `google_edgenetwork_interconnect_attachment` | Distributed Cloud Edge is a niche; deferred |
| `google_edgenetwork_network` | Distributed Cloud Edge is a niche; deferred |
| `google_edgenetwork_subnet` | Distributed Cloud Edge is a niche; deferred |
| `google_essential_contacts_contact` | judged to deserve a GcpEssentialContact kind (organization hygiene); deferred pending demand |
| `google_filestore_backup` | judged to fold into the existing GcpFilestoreInstance kind's spec (backups and snapshots); the composition is not built |
| `google_filestore_snapshot` | judged to fold into the existing GcpFilestoreInstance kind's spec (backups and snapshots); the composition is not built |
| `google_firebase_app_hosting_backend` | Firebase App Hosting judged as a backend kind (builds, traffic, and domains composed); deferred pending demand |
| `google_firebase_app_hosting_build` | Firebase App Hosting judged as a backend kind (builds, traffic, and domains composed); deferred pending demand |
| `google_firebase_app_hosting_default_domain` | Firebase App Hosting judged as a backend kind (builds, traffic, and domains composed); deferred pending demand |
| `google_firebase_app_hosting_domain` | Firebase App Hosting judged as a backend kind (builds, traffic, and domains composed); deferred pending demand |
| `google_firebase_app_hosting_traffic` | Firebase App Hosting judged as a backend kind (builds, traffic, and domains composed); deferred pending demand |
| `google_firebase_data_connect_service` | Firebase Data Connect is new; deferred |
| `google_firebase_remote_config_remote_config` | console-authored application content (feature-flag values with conditions, rollouts, and A/B tests operated from the Firebase console), the same class as firestore_document -- the catalog models infrastructure state, and declaring flag values would turn every console rollout into drift; deferred |
| `google_firebaserules_release` | judged to fold into the Firestore database and Firebase storage kinds (security rules); the composition is not built |
| `google_firebaserules_ruleset` | judged to fold into the Firestore database and Firebase storage kinds (security rules); the composition is not built |
| `google_firestore_change_stream` | Firestore change streams are a data-plane consumer configured beside the database kind; deferred pending demand |
| `google_firestore_document` | Firestore documents are data-plane content, not infrastructure |
| `google_firestore_user_creds` | Firestore user credentials are data-plane auth material, not infrastructure; deferred |
| `google_folder_access_approval_settings` | Access Approval settings judged as one kind with project/folder/organization scope; deferred pending demand |
| `google_folder_iam_audit_config` | IAM audit-config surface judged to fold into the project/folder/organization kinds when admitted; not expressible through the additive iam_members pattern today |
| `google_gemini_code_repository_index` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gemini_code_tools_setting` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gemini_code_tools_setting_binding` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gemini_data_sharing_with_google_setting` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gemini_data_sharing_with_google_setting_binding` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gemini_gda_observability_setting` | Gemini Data Analytics observability settings are a console-set-once administrative toggle, not a per-environment resource |
| `google_gemini_gda_observability_setting_binding` | Gemini Data Analytics observability settings are a console-set-once administrative toggle, not a per-environment resource |
| `google_gemini_gemini_gcp_enablement_setting` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gemini_gemini_gcp_enablement_setting_binding` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gemini_logging_setting` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gemini_logging_setting_binding` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gemini_release_channel_setting` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gemini_release_channel_setting_binding` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gemini_repository_group` | Gemini Code Assist admin settings are a niche; deferred |
| `google_gke_backup_backup_channel` | Backup for GKE judged as backup-plan and restore-plan kinds (channels composed); deferred pending demand |
| `google_gke_backup_backup_plan` | Backup for GKE judged as backup-plan and restore-plan kinds (channels composed); deferred pending demand |
| `google_gke_backup_restore_channel` | Backup for GKE judged as backup-plan and restore-plan kinds (channels composed); deferred pending demand |
| `google_gke_backup_restore_plan` | Backup for GKE judged as backup-plan and restore-plan kinds (channels composed); deferred pending demand |
| `google_gke_hub_rollout_sequence` | candidate kind -- an upgrade order across several fleet host projects; its minimum-version fields force-upgrade every matching cluster after create (the provider waits on the sequence, then calls upgrade with force), so it is its own kind with dedicated-fleet proofs when demand appears; GcpGkeFleetFeature's clusterupgrade block covers upgrade sequencing behind an upstream fleet today |
| `google_gkeonprem_bare_metal_admin_cluster` | GKE on-prem (bare metal and VMware) clusters are a niche class; deferred |
| `google_gkeonprem_bare_metal_cluster` | GKE on-prem (bare metal and VMware) clusters are a niche class; deferred |
| `google_gkeonprem_bare_metal_node_pool` | GKE on-prem (bare metal and VMware) clusters are a niche class; deferred |
| `google_gkeonprem_vmware_admin_cluster` | GKE on-prem (bare metal and VMware) clusters are a niche class; deferred |
| `google_gkeonprem_vmware_cluster` | GKE on-prem (bare metal and VMware) clusters are a niche class; deferred |
| `google_gkeonprem_vmware_node_pool` | GKE on-prem (bare metal and VMware) clusters are a niche class; deferred |
| `google_healthcare_consent_store` | Cloud Healthcare (FHIR/DICOM/HL7) is an industry vertical (an eventual ~5 kind family); deferred pending demand |
| `google_healthcare_dataset` | Cloud Healthcare (FHIR/DICOM/HL7) is an industry vertical (an eventual ~5 kind family); deferred pending demand |
| `google_healthcare_dicom_store` | Cloud Healthcare (FHIR/DICOM/HL7) is an industry vertical (an eventual ~5 kind family); deferred pending demand |
| `google_healthcare_fhir_store` | Cloud Healthcare (FHIR/DICOM/HL7) is an industry vertical (an eventual ~5 kind family); deferred pending demand |
| `google_healthcare_hl7_v2_store` | Cloud Healthcare (FHIR/DICOM/HL7) is an industry vertical (an eventual ~5 kind family); deferred pending demand |
| `google_healthcare_pipeline_job` | Cloud Healthcare (FHIR/DICOM/HL7) is an industry vertical (an eventual ~5 kind family); deferred pending demand |
| `google_healthcare_workspace` | Cloud Healthcare (FHIR/DICOM/HL7) is an industry vertical (an eventual ~5 kind family); deferred pending demand |
| `google_hypercomputecluster_cluster` | Hypercompute Cluster AI-supercomputing is a specialty; deferred pending demand |
| `google_iam_folder_access_policy` | Principal Access Boundary policies are an organization-governance specialty judged as its own kind family; deferred pending demand |
| `google_iam_folders_policy_binding` | judged to deserve a GcpPrincipalAccessBoundaryPolicy kind (scope bindings composed); deferred pending demand |
| `google_iam_organization_access_policy` | Principal Access Boundary policies are an organization-governance specialty judged as its own kind family; deferred pending demand |
| `google_iam_organizations_policy_binding` | judged to deserve a GcpPrincipalAccessBoundaryPolicy kind (scope bindings composed); deferred pending demand |
| `google_iam_principal_access_boundary_policy` | judged to deserve a GcpPrincipalAccessBoundaryPolicy kind (scope bindings composed); deferred pending demand |
| `google_iam_project_access_policy` | Principal Access Boundary policies are an organization-governance specialty judged as its own kind family; deferred pending demand |
| `google_iam_projects_policy_binding` | judged to deserve a GcpPrincipalAccessBoundaryPolicy kind (scope bindings composed); deferred pending demand |
| `google_iam_workforce_pool` | workforce identity federation judged as workforce-pool and provider kinds (provider keys composed); deferred pending demand |
| `google_iam_workforce_pool_provider` | workforce identity federation judged as workforce-pool and provider kinds (provider keys composed); deferred pending demand |
| `google_iam_workforce_pool_provider_key` | workforce identity federation judged as workforce-pool and provider kinds (provider keys composed); deferred pending demand |
| `google_iam_workforce_pool_provider_scim_tenant` | workforce identity federation judged as workforce-pool and provider kinds (provider keys composed); deferred pending demand |
| `google_iam_workforce_pool_provider_scim_token` | workforce identity federation judged as workforce-pool and provider kinds (provider keys composed); deferred pending demand |
| `google_iam_workload_identity_pool_managed_identity` | judged to fold into the existing GcpWorkloadIdentityPool kind's spec (namespaces and managed identities); the composition is not built |
| `google_iam_workload_identity_pool_namespace` | judged to fold into the existing GcpWorkloadIdentityPool kind's spec (namespaces and managed identities); the composition is not built |
| `google_iap_settings` | per-resource IAP tuning; deferred pending demand — IAP on load balancers is enabled through the backend-service kinds' iap block, and the IAP OAuth Admin surface that once anchored a dedicated kind was shut down by Google (the brand/client resources are provider-deprecated) |
| `google_iap_tunnel_dest_group` | IAP TCP tunneling destination groups; deferred pending demand — no recorded ask, and the IAP OAuth Admin surface that once anchored a dedicated kind was shut down by Google |
| `google_integration_connectors_connection` | Application Integration is a niche; deferred |
| `google_integration_connectors_endpoint_attachment` | Application Integration is a niche; deferred |
| `google_integration_connectors_managed_zone` | Application Integration is a niche; deferred |
| `google_integrations_auth_config` | Application Integration is a niche; deferred |
| `google_integrations_client` | Application Integration is a niche; deferred |
| `google_kms_crypto_key_version` | judged to fold into the existing GcpKmsKey kind's spec (key versions); the composition is not built |
| `google_kms_ekm_connection` | external key manager connections are a specialty; deferred |
| `google_kms_key_ring_import_job` | judged to fold into the existing GcpKmsKeyRing kind's spec (import jobs); the composition is not built |
| `google_kms_secret_ciphertext` | secret ciphertext is an imperative encrypt operation, a poor declarative fit |
| `google_license_manager_configuration` | License Manager is a specialty; deferred pending demand |
| `google_logging_log_scope` | log scopes are console conveniences, rarely IaC-managed; deferred |
| `google_logging_saved_query` | saved queries are console artifacts, not provisioned infrastructure; deferred |
| `google_looker_instance` | judged to deserve a GcpLookerInstance kind; deferred pending demand |
| `google_lustre_instance` | Managed Lustre is an HPC niche; deferred |
| `google_memcache_instance` | Memorystore Memcached is fading relative to Redis/Valkey; deferred |
| `google_memorystore_acl_policy` | a Memorystore ACL policy is a standalone object instances attach by name and share; the instance's acl_policy argument is the reference, the policy itself is a candidate kind on the first ask |
| `google_memorystore_instance_desired_user_created_endpoints` | registers consumer-built PSC connections on a Memorystore (Valkey) instance; it cannot fold into GcpMemorystoreInstance because every connection names a forwarding rule that targets the instance's own service attachment (a fold would depend on its own output) -- the companion-kind shape is GcpRedisClusterEndpointSet, and the Valkey twin is a candidate kind on the first ask |
| `google_migration_center_assets_export_job` | Migration Center assessment tooling is episodic; deferred |
| `google_migration_center_discovery_client` | Migration Center assessment tooling is episodic; deferred |
| `google_migration_center_group` | Migration Center assessment tooling is episodic; deferred |
| `google_migration_center_import_data_file` | Migration Center assessment tooling is episodic; deferred |
| `google_migration_center_import_job` | Migration Center assessment tooling is episodic; deferred |
| `google_migration_center_preference_set` | Migration Center assessment tooling is episodic; deferred |
| `google_migration_center_report` | Migration Center assessment tooling is episodic; deferred |
| `google_migration_center_report_config` | Migration Center assessment tooling is episodic; deferred |
| `google_migration_center_settings` | Migration Center assessment tooling is episodic; deferred |
| `google_migration_center_source` | Migration Center assessment tooling is episodic; deferred |
| `google_monitoring_group` | monitoring groups are a separate grouping resource with no adopter ask; GcpMonitoringAlertPolicy and GcpMonitoringUptimeCheck reference existing groups by ID -- revisit with a grouping-focused ask |
| `google_monitoring_metric_descriptor` | metric descriptors are rarely hand-managed; deferred |
| `google_monitoring_monitored_project` | metrics-scope membership is organization-level observability plumbing with no adopter ask; revisit with a multi-project-monitoring ask |
| `google_monitoring_snooze` | alert snoozes are an operational action with a start and end time, not durable infrastructure; deferred |
| `google_netapp_active_directory` | NetApp Volumes judged as storage-pool, volume, backup-vault, and backup-policy kinds (companions composed); deferred pending demand |
| `google_netapp_backup` | NetApp Volumes judged as storage-pool, volume, backup-vault, and backup-policy kinds (companions composed); deferred pending demand |
| `google_netapp_backup_policy` | NetApp Volumes judged as storage-pool, volume, backup-vault, and backup-policy kinds (companions composed); deferred pending demand |
| `google_netapp_backup_vault` | NetApp Volumes judged as storage-pool, volume, backup-vault, and backup-policy kinds (companions composed); deferred pending demand |
| `google_netapp_host_group` | NetApp Volumes judged as storage-pool, volume, backup-vault, and backup-policy kinds (companions composed); deferred pending demand |
| `google_netapp_kmsconfig` | NetApp Volumes judged as storage-pool, volume, backup-vault, and backup-policy kinds (companions composed); deferred pending demand |
| `google_netapp_storage_pool` | NetApp Volumes judged as storage-pool, volume, backup-vault, and backup-policy kinds (companions composed); deferred pending demand |
| `google_netapp_volume` | NetApp Volumes judged as storage-pool, volume, backup-vault, and backup-policy kinds (companions composed); deferred pending demand |
| `google_netapp_volume_quota_rule` | NetApp Volumes judged as storage-pool, volume, backup-vault, and backup-policy kinds (companions composed); deferred pending demand |
| `google_netapp_volume_replication` | NetApp Volumes judged as storage-pool, volume, backup-vault, and backup-policy kinds (companions composed); deferred pending demand |
| `google_netapp_volume_snapshot` | NetApp Volumes judged as storage-pool, volume, backup-vault, and backup-policy kinds (companions composed); deferred pending demand |
| `google_network_connectivity_destination` | Network Connectivity Center judged as hub, spoke, and policy-based-route kinds (groups composed); deferred pending demand |
| `google_network_connectivity_gateway_advertised_route` | Network Connectivity Center judged as hub, spoke, and policy-based-route kinds (groups composed); deferred pending demand |
| `google_network_connectivity_group` | Network Connectivity Center judged as hub, spoke, and policy-based-route kinds (groups composed); deferred pending demand |
| `google_network_connectivity_hub` | Network Connectivity Center judged as hub, spoke, and policy-based-route kinds (groups composed); deferred pending demand |
| `google_network_connectivity_internal_range` | judged to fold into the existing GcpVpcNetwork kind's spec (internal ranges); the composition is not built |
| `google_network_connectivity_multicloud_data_transfer_config` | Network Connectivity Center judged as hub, spoke, and policy-based-route kinds (groups composed); deferred pending demand |
| `google_network_connectivity_policy_based_route` | Network Connectivity Center judged as hub, spoke, and policy-based-route kinds (groups composed); deferred pending demand |
| `google_network_connectivity_regional_endpoint` | regional endpoints are new Network Connectivity surface; deferred |
| `google_network_connectivity_spoke` | Network Connectivity Center judged as hub, spoke, and policy-based-route kinds (groups composed); deferred pending demand |
| `google_network_connectivity_transport` | Network Connectivity Center judged as hub, spoke, and policy-based-route kinds (groups composed); deferred pending demand |
| `google_network_management_connectivity_test` | connectivity tests are diagnostics, not infrastructure; deferred |
| `google_network_management_network_monitoring_provider` | Network Management third-party monitoring providers are a network-observability specialty; deferred pending demand |
| `google_network_management_organization_vpc_flow_logs_config` | organization-scoped VPC flow-logs config is org-admin surface; deferred pending demand |
| `google_network_management_vpc_flow_logs_config` | judged to fold into the VPC network family's specs (VPC flow-logs configuration); the composition is not built |
| `google_network_security_address_group` | its own kind on the first ask: GcpHierarchicalFirewallPolicy and GcpNetworkFirewallPolicy rules name address groups by their resource name as literals (match.src_address_groups / dest_address_groups), which becomes a reference the day the kind exists |
| `google_network_security_authz_policy` | authorization and backend-authentication policies attach to the modeled load-balancer chain; judged to fold into the owning kinds (GcpBackendService and its proxy family) when demand appears; deferred |
| `google_network_security_backend_authentication_config` | authorization and backend-authentication policies attach to the modeled load-balancer chain; judged to fold into the owning kinds (GcpBackendService and its proxy family) when demand appears; deferred |
| `google_network_security_client_tls_policy` | NGFW and TLS policy surface judged as firewall-endpoint, security-profile, address-group, and TLS-policy kinds; deferred pending demand |
| `google_network_security_dns_threat_detector` | NGFW and TLS policy surface judged as firewall-endpoint, security-profile, address-group, and TLS-policy kinds; deferred pending demand |
| `google_network_security_firewall_endpoint` | NGFW and TLS policy surface judged as firewall-endpoint, security-profile, address-group, and TLS-policy kinds; deferred pending demand |
| `google_network_security_firewall_endpoint_association` | NGFW and TLS policy surface judged as firewall-endpoint, security-profile, address-group, and TLS-policy kinds; deferred pending demand |
| `google_network_security_gateway_security_policy` | Secure Web Gateway and TLS inspection are a specialty; deferred |
| `google_network_security_gateway_security_policy_rule` | Secure Web Gateway and TLS inspection are a specialty; deferred |
| `google_network_security_intercept_deployment` | packet intercept and mirroring v2 surface is new; deferred |
| `google_network_security_intercept_deployment_group` | packet intercept and mirroring v2 surface is new; deferred |
| `google_network_security_intercept_endpoint_group` | packet intercept and mirroring v2 surface is new; deferred |
| `google_network_security_intercept_endpoint_group_association` | packet intercept and mirroring v2 surface is new; deferred |
| `google_network_security_mirroring_deployment` | packet intercept and mirroring v2 surface is new; deferred |
| `google_network_security_mirroring_deployment_group` | packet intercept and mirroring v2 surface is new; deferred |
| `google_network_security_mirroring_endpoint` | NGFW and TLS policy surface judged as firewall-endpoint, security-profile, address-group, and TLS-policy kinds; deferred pending demand |
| `google_network_security_mirroring_endpoint_group` | packet intercept and mirroring v2 surface is new; deferred |
| `google_network_security_mirroring_endpoint_group_association` | packet intercept and mirroring v2 surface is new; deferred |
| `google_network_security_security_profile` | NGFW and TLS policy surface judged as firewall-endpoint, security-profile, address-group, and TLS-policy kinds; deferred pending demand |
| `google_network_security_security_profile_group` | its own kind on the first ask: GcpHierarchicalFirewallPolicy and GcpNetworkFirewallPolicy rules with action apply_security_profile_group name the group by its resource URL as a literal (security_profile_group), which becomes a reference the day the kind exists |
| `google_network_security_server_tls_policy` | NGFW and TLS policy surface judged as firewall-endpoint, security-profile, address-group, and TLS-policy kinds; deferred pending demand |
| `google_network_security_tls_inspection_policy` | Secure Web Gateway and TLS inspection are a specialty; deferred |
| `google_network_security_ull_mirroring_collector` | NGFW and TLS policy surface judged as firewall-endpoint, security-profile, address-group, and TLS-policy kinds; deferred pending demand |
| `google_network_security_ull_mirroring_collector_rule` | NGFW and TLS policy surface judged as firewall-endpoint, security-profile, address-group, and TLS-policy kinds; deferred pending demand |
| `google_network_security_ull_mirroring_engine` | NGFW and TLS policy surface judged as firewall-endpoint, security-profile, address-group, and TLS-policy kinds; deferred pending demand |
| `google_network_security_url_lists` | Secure Web Gateway and TLS inspection are a specialty; deferred |
| `google_network_services_agent_gateway` | agent gateways are emerging network-services surface; deferred pending demand |
| `google_network_services_authz_extension` | service extensions and callouts attach to the modeled load-balancer chain; judged to fold into the owning kinds (GcpUrlMap, GcpBackendService, and their proxy family) when demand appears; deferred |
| `google_network_services_edge_cache_keyset` | Media CDN is allowlist-only; deferred |
| `google_network_services_edge_cache_origin` | Media CDN is allowlist-only; deferred |
| `google_network_services_edge_cache_service` | Media CDN is allowlist-only; deferred |
| `google_network_services_endpoint_policy` | Cloud Service Mesh resources; the Kubernetes-native path is preferred today; deferred |
| `google_network_services_gateway` | Cloud Service Mesh resources; the Kubernetes-native path is preferred today; deferred |
| `google_network_services_grpc_route` | Cloud Service Mesh resources; the Kubernetes-native path is preferred today; deferred |
| `google_network_services_http_route` | Cloud Service Mesh resources; the Kubernetes-native path is preferred today; deferred |
| `google_network_services_lb_edge_extension` | service extensions and callouts attach to the modeled load-balancer chain; judged to fold into the owning kinds (GcpUrlMap, GcpBackendService, and their proxy family) when demand appears; deferred |
| `google_network_services_lb_route_extension` | service extensions and callouts attach to the modeled load-balancer chain; judged to fold into the owning kinds (GcpUrlMap, GcpBackendService, and their proxy family) when demand appears; deferred |
| `google_network_services_lb_traffic_extension` | service extensions and callouts attach to the modeled load-balancer chain; judged to fold into the owning kinds (GcpUrlMap, GcpBackendService, and their proxy family) when demand appears; deferred |
| `google_network_services_mesh` | Cloud Service Mesh resources; the Kubernetes-native path is preferred today; deferred |
| `google_network_services_multicast_consumer_association` | Multicast networking is specialty; deferred pending demand |
| `google_network_services_multicast_domain` | Multicast networking is specialty; deferred pending demand |
| `google_network_services_multicast_domain_activation` | Multicast networking is specialty; deferred pending demand |
| `google_network_services_multicast_domain_group` | Multicast networking is specialty; deferred pending demand |
| `google_network_services_multicast_group_consumer_activation` | Multicast networking is specialty; deferred pending demand |
| `google_network_services_multicast_group_producer_activation` | Multicast networking is specialty; deferred pending demand |
| `google_network_services_multicast_group_range` | Multicast networking is specialty; deferred pending demand |
| `google_network_services_multicast_group_range_activation` | Multicast networking is specialty; deferred pending demand |
| `google_network_services_multicast_producer_association` | Multicast networking is specialty; deferred pending demand |
| `google_network_services_tcp_route` | Cloud Service Mesh resources; the Kubernetes-native path is preferred today; deferred |
| `google_network_services_tls_route` | Cloud Service Mesh resources; the Kubernetes-native path is preferred today; deferred |
| `google_network_services_wasm_plugin` | service extensions and callouts attach to the modeled load-balancer chain; judged to fold into the owning kinds (GcpUrlMap, GcpBackendService, and their proxy family) when demand appears; deferred |
| `google_observability_bucket` | Cloud Observability analytics buckets, links, and settings are a new observability-storage surface judged as its own kind family; deferred pending demand |
| `google_observability_folder_settings` | Cloud Observability analytics buckets, links, and settings are a new observability-storage surface judged as its own kind family; deferred pending demand |
| `google_observability_link` | Cloud Observability analytics buckets, links, and settings are a new observability-storage surface judged as its own kind family; deferred pending demand |
| `google_observability_organization_settings` | Cloud Observability analytics buckets, links, and settings are a new observability-storage surface judged as its own kind family; deferred pending demand |
| `google_observability_project_settings` | Cloud Observability analytics buckets, links, and settings are a new observability-storage surface judged as its own kind family; deferred pending demand |
| `google_observability_trace_scope` | observability scopes are console organization, not provisioned infrastructure; deferred |
| `google_oracle_database_autonomous_database` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_oracle_database_cloud_exadata_infrastructure` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_oracle_database_cloud_exadata_infrastructure_exascale_config` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_oracle_database_cloud_vm_cluster` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_oracle_database_db_system` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_oracle_database_exadb_vm_cluster` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_oracle_database_exascale_db_storage_vault` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_oracle_database_goldengate_connection` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_oracle_database_goldengate_connection_assignment` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_oracle_database_goldengate_deployment` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_oracle_database_odb_network` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_oracle_database_odb_subnet` | Oracle Database at Google Cloud is a named niche family (an eventual ~6 kind family); deferred pending demand |
| `google_organization_access_approval_settings` | Access Approval settings judged as one kind with project/folder/organization scope; deferred pending demand |
| `google_organization_iam_audit_config` | IAM audit-config surface judged to fold into the project/folder/organization kinds when admitted; not expressible through the additive iam_members pattern today |
| `google_organization_iam_custom_role` | judged to fold into the existing GcpIamCustomRole kind's spec (organization scope); the composition is not built |
| `google_os_config_os_policy_assignment` | OS Config judged as OS-policy-assignment and patch-deployment kinds; deferred pending demand |
| `google_os_config_patch_deployment` | OS Config judged as OS-policy-assignment and patch-deployment kinds; deferred pending demand |
| `google_os_config_v2_policy_orchestrator` | policy orchestrators fold into the OS policy kind when it is admitted; deferred |
| `google_os_config_v2_policy_orchestrator_for_folder` | policy orchestrators fold into the OS policy kind when it is admitted; deferred |
| `google_os_config_v2_policy_orchestrator_for_organization` | policy orchestrators fold into the OS policy kind when it is admitted; deferred |
| `google_os_login_ssh_public_key` | per-user SSH keys are user data, not platform infrastructure; deferred |
| `google_parallelstore_instance` | Parallelstore is an HPC niche; deferred |
| `google_parameter_manager_parameter` | Parameter Manager judged as one parameter kind with versions composed and regional variants as a location flag (the Secret Manager pattern); deferred pending demand |
| `google_parameter_manager_parameter_version` | Parameter Manager judged as one parameter kind with versions composed and regional variants as a location flag (the Secret Manager pattern); deferred pending demand |
| `google_parameter_manager_regional_parameter` | Parameter Manager judged as one parameter kind with versions composed and regional variants as a location flag (the Secret Manager pattern); deferred pending demand |
| `google_parameter_manager_regional_parameter_version` | Parameter Manager judged as one parameter kind with versions composed and regional variants as a location flag (the Secret Manager pattern); deferred pending demand |
| `google_privileged_access_manager_entitlement` | judged to deserve a just-in-time privileged-access entitlement kind; deferred pending demand |
| `google_project_access_approval_settings` | Access Approval settings judged as one kind with project/folder/organization scope; deferred pending demand |
| `google_project_default_service_accounts` | judged to fold into the existing GcpProject kind's spec (default service-account posture); the composition is not built |
| `google_project_iam_audit_config` | IAM audit-config surface judged to fold into the project/folder/organization kinds when admitted; not expressible through the additive iam_members pattern today |
| `google_project_usage_export_bucket` | judged to fold into the existing GcpProject kind's spec (compute usage-export bucket); the composition is not built |
| `google_public_ca_external_account_key` | ACME external account keys are a niche; deferred |
| `google_recaptcha_enterprise_key` | judged to deserve a GcpRecaptchaKey kind; deferred pending demand |
| `google_redis_cluster_acl_policy` | a Memorystore for Redis Cluster ACL policy is a standalone object clusters attach by name and share; GcpRedisCluster's acl_policy field is the reference (a validated resource name), and the policy itself is a candidate kind on the first ask -- built together with google_memorystore_acl_policy, its Valkey twin |
| `google_resource_manager_capability` | Resource Manager capabilities are org-admin toggles; deferred pending demand |
| `google_resource_manager_lien` | judged to fold into the existing GcpProject kind's spec (liens); the composition is not built |
| `google_scc_management_folder_security_health_analytics_custom_module` | SCC Management custom modules judged as SHA and ETD custom-module kinds with scope selectors; deferred pending demand |
| `google_scc_management_organization_event_threat_detection_custom_module` | SCC Management custom modules judged as SHA and ETD custom-module kinds with scope selectors; deferred pending demand |
| `google_scc_management_organization_security_health_analytics_custom_module` | SCC Management custom modules judged as SHA and ETD custom-module kinds with scope selectors; deferred pending demand |
| `google_scc_management_project_security_health_analytics_custom_module` | SCC Management custom modules judged as SHA and ETD custom-module kinds with scope selectors; deferred pending demand |
| `google_scc_notification_service_account` | the Security Command Center notification service account is an organization-level, set-once identity beside the notification configs; deferred |
| `google_scc_v2_organization_source` | a custom Security Command Center findings source a third-party integration writes findings into; a candidate kind of its own, unrelated to the notification, mute, and export kinds; deferred pending demand |
| `google_secure_source_manager_branch_rule` | Secure Source Manager is a niche; deferred |
| `google_secure_source_manager_hook` | Secure Source Manager is a niche; deferred |
| `google_secure_source_manager_instance` | Secure Source Manager is a niche; deferred |
| `google_secure_source_manager_repository` | Secure Source Manager is a niche; deferred |
| `google_securityposture_posture` | Security Posture deployments are new; deferred |
| `google_securityposture_posture_deployment` | Security Posture deployments are new; deferred |
| `google_service_directory_endpoint` | Service Directory judged as namespace, service, and endpoint kinds; modest usage today; deferred pending demand |
| `google_service_directory_namespace` | Service Directory judged as namespace, service, and endpoint kinds; modest usage today; deferred pending demand |
| `google_service_directory_service` | Service Directory judged as namespace, service, and endpoint kinds; modest usage today; deferred pending demand |
| `google_service_networking_peered_dns_domain` | judged to fold into the existing GcpServiceNetworkingConnection kind's spec (peered DNS domains and VPC service controls); the composition is not built |
| `google_service_networking_vpc_service_controls` | judged to fold into the existing GcpServiceNetworkingConnection kind's spec (peered DNS domains and VPC service controls); the composition is not built |
| `google_site_verification_owner` | site verification is a niche; deferred |
| `google_site_verification_web_resource` | site verification is a niche; deferred |
| `google_spanner_instance_config` | judged to fold into the existing GcpSpannerInstance kind's spec (custom instance configs and partitions); the composition is not built |
| `google_spanner_instance_partition` | judged to fold into the existing GcpSpannerInstance kind's spec (custom instance configs and partitions); the composition is not built |
| `google_sql_provision_script` | Cloud SQL provision scripts are data-plane bootstrap, not infrastructure shape; deferred |
| `google_sql_source_representation_instance` | source representation instances serve episodic migrations; deferred |
| `google_sql_ssl_cert` | judged to fold into the existing GcpCloudSql kind's spec (client SSL certificates); the composition is not built |
| `google_storage_anywhere_cache` | Anywhere Cache is a niche; deferred |
| `google_storage_batch_operations_job` | batch object operations are imperative; deferred |
| `google_storage_bucket_object` | bucket objects carry application content (file contents or a local file path read on the provisioning runner) rather than infrastructure configuration; content uploads belong to deployment pipelines, not infrastructure state — revisit with a content-pipeline ask |
| `google_storage_control_folder_intelligence_config` | storage intelligence configs are new; deferred |
| `google_storage_control_organization_intelligence_config` | storage intelligence configs are new; deferred |
| `google_storage_control_project_intelligence_config` | storage intelligence configs are new; deferred |
| `google_storage_ftp_server` | Cloud Storage FTP servers and users are a legacy-protocol gateway specialty; deferred pending demand |
| `google_storage_ftp_user` | Cloud Storage FTP servers and users are a legacy-protocol gateway specialty; deferred pending demand |
| `google_storage_hmac_key` | mints a long-lived S3-interoperability credential whose secret lands in provisioning state, and it is project/service-account scoped rather than a bucket child; belongs to a credential-management flow, not the bucket kind — revisit with an interoperability-credential ask |
| `google_storage_insights_dataset_config` | storage inventory reports are a niche; deferred |
| `google_storage_insights_report_config` | storage inventory reports are a niche; deferred |
| `google_storage_transfer_agent_pool` | judged to deserve a GcpStorageTransferJob kind (agent pools composed); deferred pending demand |
| `google_storage_transfer_job` | judged to deserve a GcpStorageTransferJob kind (agent pools composed); deferred pending demand |
| `google_transcoder_job` | media transcoding jobs are imperative and a niche; deferred |
| `google_transcoder_job_template` | media transcoding jobs are imperative and a niche; deferred |
| `google_vector_search_data_object` | data-plane writes into a collection (rows, not infrastructure); the collection and its indexes are GcpVectorSearchCollection, and applications write objects through the Vector Search API |
| `google_vertex_ai_cache_config` | a per-project singleton with one switch (disable Gemini context caching); a candidate for a project-level Vertex AI settings kind, not a building block of its own |
| `google_vertex_ai_deployment_resource_pool` | judged to fold into the existing GcpVertexAiEndpoint kind's spec (deployment resource pools and Model Garden deployments); the composition is not built |
| `google_vertex_ai_evaluation_metric` | Vertex AI custom evaluation metrics are an ML-evaluation specialty; deferred pending demand |
| `google_vertex_ai_rag_corpus` | a RAG Engine corpus is its own kind (GcpVertexAiRagCorpus), built the day pulumi-gcp bridges provider 8.x: the resource arrived in provider 8.3 and has no type in the pinned pulumi-gcp SDK, and a kind is never one-engine; its registry number and prefix are reserved |
| `google_vertex_ai_semantic_governance_policy_engine` | a per-location singleton that places agent-governance gateways behind Private Service Connect; a candidate kind of its own once agent governance has demand, shaped like the RAG Engine config (location-scoped, PATCH-created) |
| `google_vmwareengine_cluster` | VMware Engine is a named niche family (an eventual ~5 kind family); deferred pending demand |
| `google_vmwareengine_datastore` | VMware Engine is a named niche family (an eventual ~5 kind family); deferred pending demand |
| `google_vmwareengine_external_access_rule` | VMware Engine is a named niche family (an eventual ~5 kind family); deferred pending demand |
| `google_vmwareengine_external_address` | VMware Engine is a named niche family (an eventual ~5 kind family); deferred pending demand |
| `google_vmwareengine_network` | VMware Engine is a named niche family (an eventual ~5 kind family); deferred pending demand |
| `google_vmwareengine_network_peering` | VMware Engine is a named niche family (an eventual ~5 kind family); deferred pending demand |
| `google_vmwareengine_network_policy` | VMware Engine is a named niche family (an eventual ~5 kind family); deferred pending demand |
| `google_vmwareengine_private_cloud` | VMware Engine is a named niche family (an eventual ~5 kind family); deferred pending demand |
| `google_vmwareengine_subnet` | VMware Engine is a named niche family (an eventual ~5 kind family); deferred pending demand |
| `google_workload_identity_service_agent` | service agents are auto-provisioned by service enablement; deferred |
| `google_workstations_workstation` | Cloud Workstations judged as workstation-cluster (with config) and workstation kinds; deferred pending demand |
| `google_workstations_workstation_cluster` | Cloud Workstations judged as workstation-cluster (with config) and workstation kinds; deferred pending demand |
| `google_workstations_workstation_config` | Cloud Workstations judged as workstation-cluster (with config) and workstation kinds; deferred pending demand |

### Excluded as deprecated (68)

| Resource | Recorded reason |
|---|---|
| `google_app_engine_application` | App Engine is a legacy PaaS surface superseded by Cloud Run (containers) and Firebase App Hosting (web apps) |
| `google_app_engine_application_url_dispatch_rules` | App Engine is a legacy PaaS surface superseded by Cloud Run (containers) and Firebase App Hosting (web apps) |
| `google_app_engine_domain_mapping` | App Engine is a legacy PaaS surface superseded by Cloud Run (containers) and Firebase App Hosting (web apps) |
| `google_app_engine_firewall_rule` | App Engine is a legacy PaaS surface superseded by Cloud Run (containers) and Firebase App Hosting (web apps) |
| `google_app_engine_flexible_app_version` | App Engine is a legacy PaaS surface superseded by Cloud Run (containers) and Firebase App Hosting (web apps) |
| `google_app_engine_service_network_settings` | App Engine is a legacy PaaS surface superseded by Cloud Run (containers) and Firebase App Hosting (web apps) |
| `google_app_engine_service_split_traffic` | App Engine is a legacy PaaS surface superseded by Cloud Run (containers) and Firebase App Hosting (web apps) |
| `google_app_engine_standard_app_version` | App Engine is a legacy PaaS surface superseded by Cloud Run (containers) and Firebase App Hosting (web apps) |
| `google_bigquery_datapolicy_data_policy` | superseded by the BigQuery Data Policy v2 API |
| `google_blockchain_node_engine_blockchain_nodes` | Blockchain Node Engine is sunset by Google |
| `google_cloud_run_service` | first-generation Knative-serving Cloud Run resource, superseded by the v2 API (modeled by GcpCloudRun) |
| `google_cloudbuild_bitbucket_server_config` | first-generation Bitbucket Server integration, superseded by Cloud Build v2 connections |
| `google_cloudfunctions_function` | first-generation Cloud Functions, superseded by Cloud Functions 2nd gen (modeled by GcpCloudFunction) |
| `google_compute_http_health_check` | legacy HTTP/HTTPS health checks, superseded by google_compute_health_check (modeled by GcpHealthCheck) |
| `google_compute_https_health_check` | legacy HTTP/HTTPS health checks, superseded by google_compute_health_check (modeled by GcpHealthCheck) |
| `google_compute_target_pool` | legacy network load-balancing target pools, superseded by regional backend services |
| `google_compute_vpn_gateway` | Classic VPN gateway, superseded by HA VPN |
| `google_container_registry` | deprecated in the provider schema |
| `google_data_catalog_entry` | deprecated in the provider schema |
| `google_data_catalog_entry_group` | deprecated in the provider schema |
| `google_data_catalog_policy_tag` | Data Catalog is deprecated by Google, superseded by Dataplex Catalog |
| `google_data_catalog_tag` | deprecated in the provider schema |
| `google_data_catalog_tag_template` | deprecated in the provider schema |
| `google_data_catalog_taxonomy` | Data Catalog is deprecated by Google, superseded by Dataplex Catalog |
| `google_deployment_manager_deployment` | Deployment Manager is legacy and sunsetting; competing IaC deployment engines are out of scope by design |
| `google_dialogflow_agent` | Dialogflow ES is superseded by Dialogflow CX; the ES API is in maintenance |
| `google_dialogflow_conversation_profile` | Dialogflow ES is superseded by Dialogflow CX; the ES API is in maintenance |
| `google_dialogflow_entity_type` | Dialogflow ES is superseded by Dialogflow CX; the ES API is in maintenance |
| `google_dialogflow_environment` | Dialogflow ES is superseded by Dialogflow CX; the ES API is in maintenance |
| `google_dialogflow_fulfillment` | Dialogflow ES is superseded by Dialogflow CX; the ES API is in maintenance |
| `google_dialogflow_generator` | Dialogflow ES is superseded by Dialogflow CX; the ES API is in maintenance |
| `google_dialogflow_intent` | Dialogflow ES is superseded by Dialogflow CX; the ES API is in maintenance |
| `google_dialogflow_sip_trunk` | Dialogflow ES is superseded by Dialogflow CX; the ES API is in maintenance |
| `google_dialogflow_version` | Dialogflow ES is superseded by Dialogflow CX; the ES API is in maintenance |
| `google_document_ai_warehouse_document_schema` | Document AI Warehouse is deprecated by Google |
| `google_document_ai_warehouse_location` | Document AI Warehouse is deprecated by Google |
| `google_endpoints_service` | Cloud Endpoints with ESP is a legacy surface; Google recommends API Gateway |
| `google_folder_organization_policy` | legacy organization-policy resources superseded by the Organization Policy API (google_org_policy_policy) |
| `google_iam_access_boundary_policy` | superseded by principal access boundary policies (google_iam_principal_access_boundary_policy) |
| `google_network_services_service_binding` | deprecated in the provider schema |
| `google_organization_policy` | legacy organization-policy resources superseded by the Organization Policy API (google_org_policy_policy) |
| `google_project_organization_policy` | legacy organization-policy resources superseded by the Organization Policy API (google_org_policy_policy) |
| `google_pubsub_lite_reservation` | deprecated in the provider schema |
| `google_pubsub_lite_subscription` | deprecated in the provider schema |
| `google_pubsub_lite_topic` | deprecated in the provider schema |
| `google_scc_event_threat_detection_custom_module` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_folder_custom_module` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_folder_notification_config` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_folder_scc_big_query_export` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_mute_config` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_notification_config` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_organization_custom_module` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_organization_scc_big_query_export` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_project_custom_module` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_project_notification_config` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_project_scc_big_query_export` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_source` | Security Command Center v1 API surface, superseded by the SCC v2 and SCC Management APIs (equivalents exist for every resource) |
| `google_scc_v2_organization_scc_big_query_exports` | deprecated in the provider schema |
| `google_sourcerepo_repository` | Cloud Source Repositories is closed to new customers and sunsetting |
| `google_storage_bucket_access_control` | legacy per-object ACL model, superseded by uniform bucket-level IAM (the GcpGcsBucket kind's iam_members) |
| `google_storage_bucket_acl` | legacy per-object ACL model, superseded by uniform bucket-level IAM (the GcpGcsBucket kind's iam_members) |
| `google_storage_default_object_access_control` | legacy per-object ACL model, superseded by uniform bucket-level IAM (the GcpGcsBucket kind's iam_members) |
| `google_storage_default_object_acl` | legacy per-object ACL model, superseded by uniform bucket-level IAM (the GcpGcsBucket kind's iam_members) |
| `google_storage_object_access_control` | legacy per-object ACL model, superseded by uniform bucket-level IAM (the GcpGcsBucket kind's iam_members) |
| `google_storage_object_acl` | legacy per-object ACL model, superseded by uniform bucket-level IAM (the GcpGcsBucket kind's iam_members) |
| `google_vertex_ai_featurestore` | legacy Vertex AI Featurestore, superseded by feature groups and feature online stores |
| `google_vertex_ai_featurestore_entitytype` | legacy Vertex AI Featurestore, superseded by feature groups and feature online stores |
| `google_vertex_ai_featurestore_entitytype_feature` | legacy Vertex AI Featurestore, superseded by feature groups and feature online stores |
