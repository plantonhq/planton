/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// PlantonPhase represents the high-level lifecycle phase of a PlantonPlatform deployment.
// +kubebuilder:validation:Enum=Pending;Deploying;Ready;Error;Upgrading
type PlantonPhase string

const (
	PhasePending   PlantonPhase = "Pending"
	PhaseDeploying PlantonPhase = "Deploying"
	PhaseReady     PlantonPhase = "Ready"
	PhaseError     PlantonPhase = "Error"
	PhaseUpgrading PlantonPhase = "Upgrading"
)

// ComponentPhase represents the lifecycle phase of an individual component.
// +kubebuilder:validation:Enum=Pending;Deploying;Ready;Error
type ComponentPhase string

const (
	ComponentPhasePending   ComponentPhase = "Pending"
	ComponentPhaseDeploying ComponentPhase = "Deploying"
	ComponentPhaseReady     ComponentPhase = "Ready"
	ComponentPhaseError     ComponentPhase = "Error"
)

// ComponentReason is the one-word, machine-readable cause behind a
// component's phase. The message beside it says the same thing in a sentence
// a person can act on; the reason is what tooling keys on and what the
// troubleshooting reference is indexed by.
//
// Deliberately NOT an enum on the definition: the adopter upgrades the
// operator before the platform, and an operator writing a reason the
// installed definition's enum lacked would have its status write refused.
// Open strings with documented constants, as the Kubernetes API conventions
// recommend for condition reasons.
type ComponentReason string

const (
	// ComponentReasonHealthy: the component is Ready with nothing to report.
	ComponentReasonHealthy ComponentReason = "Healthy"

	// ComponentReasonWaitingForDependency: a component this one depends on is
	// not Ready yet; the message names it.
	ComponentReasonWaitingForDependency ComponentReason = "WaitingForDependency"

	// ComponentReasonDeploying: objects are applied and nothing has gone
	// wrong yet -- the workload has not reported, or has no pods yet.
	ComponentReasonDeploying ComponentReason = "Deploying"

	// ComponentReasonStartingUp: the workload runs and is not yet answering
	// its health check, with no restarts. Normal in the first minutes of a
	// boot; the message says how long since start and when to worry.
	ComponentReasonStartingUp ComponentReason = "StartingUp"

	// ComponentReasonWaitingForSchema: a one-time schema or migration Job
	// the workload depends on is still running; server pods restarting until
	// it finishes is expected.
	ComponentReasonWaitingForSchema ComponentReason = "WaitingForSchema"

	// ComponentReasonVolumeProvisioning: a volume claim is Pending and
	// nothing says it will not be provisioned -- the provisioner is still
	// working.
	ComponentReasonVolumeProvisioning ComponentReason = "VolumeProvisioning"

	// ComponentReasonVolumeUnprovisionable: a volume claim cannot be
	// provisioned on this cluster (no default StorageClass, a class whose
	// driver is not installed, or the backend's own rejection); the message
	// names the claim and the fix.
	ComponentReasonVolumeUnprovisionable ComponentReason = "VolumeUnprovisionable"

	// ComponentReasonImagePullFailed: a container image cannot be pulled;
	// the message names the image and the registry's own words.
	ComponentReasonImagePullFailed ComponentReason = "ImagePullFailed"

	// ComponentReasonContainerConfigInvalid: a container cannot be created
	// because something it references (a Secret or ConfigMap key) is missing;
	// the message names it.
	ComponentReasonContainerConfigInvalid ComponentReason = "ContainerConfigInvalid"

	// ComponentReasonOutOfMemory: a container was killed for exceeding its
	// memory limit; the message names the limit and the field to raise. It
	// accompanies Ready too: a component serving again after the kill keeps
	// this reason, with when it happened, until a new pod replaces the one
	// that was killed (the kubelet keeps a container's last termination until
	// its next one), so a kill that recovered in a minute is never read as
	// Healthy.
	ComponentReasonOutOfMemory ComponentReason = "OutOfMemory"

	// ComponentReasonCrashLooping: a container keeps exiting; the message
	// carries the restart count, the last exit code, and the log command.
	ComponentReasonCrashLooping ComponentReason = "CrashLooping"

	// ComponentReasonVolumeMountFailed: a pod's volume cannot be attached or
	// mounted; the message relays the kubelet's own words.
	ComponentReasonVolumeMountFailed ComponentReason = "VolumeMountFailed"

	// ComponentReasonUnschedulable: no node can take the pod; the message
	// relays the scheduler's own words (insufficient memory, a taint).
	ComponentReasonUnschedulable ComponentReason = "Unschedulable"

	// ComponentReasonRolloutStalled: the Deployment controller gave up on
	// the rollout (its progress deadline passed).
	ComponentReasonRolloutStalled ComponentReason = "RolloutStalled"

	// ComponentReasonCreateRefused: the API server refused to create the
	// workload's pods (a quota, an admission policy); the message relays
	// the refusal.
	ComponentReasonCreateRefused ComponentReason = "CreateRefused"

	// ComponentReasonJobFailed: a one-time Job the component owns failed;
	// the message relays the Job's own condition.
	ComponentReasonJobFailed ComponentReason = "JobFailed"

	// ComponentReasonConfigurationRefused: the declared configuration cannot
	// be honored as written (a missing referenced Secret, a front door that
	// does not exist); the message names the spec field.
	ComponentReasonConfigurationRefused ComponentReason = "ConfigurationRefused"

	// ComponentReasonReconcileFailed: the operator itself could not apply or
	// read something for this component; the message carries the error.
	ComponentReasonReconcileFailed ComponentReason = "ReconcileFailed"
)

// Condition types for PlantonPlatform.
const (
	// ConditionReady is True when all enabled components are in Ready phase.
	ConditionReady = "Ready"

	// ConditionVersionSupported is True when spec.version names a platform
	// release this operator runs. False stops reconciliation before any object
	// is created: the message says which release is the oldest this operator
	// supports and how to move (the version, or an operator built for it).
	ConditionVersionSupported = "VersionSupported"

	// ConditionResourcesValid is True when every component's effective sizing
	// -- the operator's defaults merged with each resources field -- is one
	// the platform can run. False stops reconciliation before any object is
	// created or changed: the message names each field that cannot be run
	// (a request above its limit, a request under a chart's floor, a Valkey
	// maxMemory not below its memory limit) and the edit that fixes it.
	ConditionResourcesValid = "ResourcesValid"

	// ConditionBackupHealthy is True when the platform database's WAL
	// archiving is continuous and a base backup exists, False when a
	// declared backup is failing or cannot be set up, Unknown while nothing
	// is declared or the first backup is still on its way. Deliberately not
	// an input to Ready: a platform whose backup fails is doing its job and
	// its safety net is not, and the Backup column says so where a person
	// reads first.
	ConditionBackupHealthy = "BackupHealthy"
)

// License delivery modes reported in status.license -- how the key reaches
// the control plane, never whether it verified (live license state is the
// control plane's own entitlements advertisement).
const (
	LicenseModeCommunity = "Community"
	LicenseModeInlineKey = "InlineKey"
	LicenseModeSecretRef = "SecretRef"
)

// Email delivery modes reported in status.email -- which provider arm
// spec.email declares, never whether the relay accepts mail (the control
// plane checks that on demand and reports each verdict in words).
const (
	EmailModeNotConfigured = "NotConfigured"
	EmailModeSMTP          = "SMTP"
	EmailModeResend        = "Resend"
)

// IngressReachability is the one fact about the front door the operator
// cannot observe from inside the cluster: whether the public internet can
// reach it. Everything the platform offers that needs an inbound path from
// the internet -- keyless cloud connections (the cloud fetches the issuer's
// discovery document), GitHub webhook delivery -- derives from this
// declaration, so a wrong "public" fails at the cloud's first fetch and a
// wrong "private" hides doors that would have worked.
//
// "auto" (default): resolved from the door's shape -- a hostname served over
// HTTPS is treated as public, anything else (a plain-HTTP door, a
// port-forward) as private. The shape of every real install; the right
// answer for a hand-written manifest.
// "public": the explicit affirmation the install journey writes after asking
// the person, prefilled from the door's shape.
// "private": the honest word for an HTTPS door only a network can reach --
// split DNS, a corporate CA, an internal load balancer.
// +kubebuilder:validation:Enum=auto;public;private
type IngressReachability string

const (
	IngressReachabilityAuto    IngressReachability = "auto"
	IngressReachabilityPublic  IngressReachability = "public"
	IngressReachabilityPrivate IngressReachability = "private"
)

// ImageSpec allows overriding the container image for a component.
// When not specified, the operator uses its built-in default image repository
// and derives the tag from spec.version.
type ImageSpec struct {
	// repository is the full container image repository
	// (e.g., "ghcr.io/plantonhq/planton/control-plane").
	// +optional
	Repository string `json:"repository,omitempty"`

	// tag overrides the image tag. Defaults to spec.version when empty.
	// +optional
	Tag string `json:"tag,omitempty"`
}

// ComponentResources sizes one of the platform's workloads: what its container
// requests from a node and the most it may use. Every quantity is merged on
// its own with the operator's measured default -- a quantity set here wins, a
// quantity left unset keeps the default -- so raising one memory limit never
// means restating the numbers beside it, and an operator release that
// re-measures a default still reaches every quantity nobody chose. The values
// in effect are reported in status.components.<component>.sizing.
//
// Deliberately not corev1.ResourceRequirements: that type also carries claims
// (dynamic resource allocation), which the operator would accept and then
// ignore -- a field that does nothing is worse than no field -- and the two
// lists alone keep a block the definition repeats for every component small.
//
// A size the platform cannot run (a request above its limit, a request under
// the floor a chart enforces) is refused before anything changes, with the
// field and the fix in the ResourcesValid condition.
type ComponentResources struct {
	// requests is what the scheduler reserves on a node for the container.
	// A quantity left unset keeps the operator's default.
	// +optional
	Requests corev1.ResourceList `json:"requests,omitempty"`

	// limits is the most the container may use; memory above it is an
	// out-of-memory kill. A quantity left unset keeps the operator's default.
	// +optional
	Limits corev1.ResourceList `json:"limits,omitempty"`
}

// Requirements returns the declared quantities in Kubernetes' own form, as
// copies the caller may keep. A nil block declares nothing.
func (r *ComponentResources) Requirements() corev1.ResourceRequirements {
	if r == nil {
		return corev1.ResourceRequirements{}
	}
	return corev1.ResourceRequirements{
		Requests: r.Requests.DeepCopy(),
		Limits:   r.Limits.DeepCopy(),
	}
}

// ControlPlaneSpec configures the Planton control plane monolith deployment.
// The control plane is a Java/Spring Boot application that consolidates all
// backend services (IAM, resource manager, billing, etc.) into a single
// Kubernetes Deployment.
type ControlPlaneSpec struct {
	// image overrides the default container image for the control plane.
	// +optional
	Image *ImageSpec `json:"image,omitempty"`

	// replicas sets the number of control plane pods.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// externalConfigSecretName references a user-created Secret in the same
	// namespace containing external service credentials (Auth0, Stripe,
	// GitHub, etc.). All keys in the Secret are injected as environment
	// variables via envFrom. The control plane will fail to start without
	// this configuration when running with the real (non-placeholder) image.
	// +optional
	ExternalConfigSecretName string `json:"externalConfigSecretName,omitempty"`

	// secretsKeySecretName names a Secret the ADOPTER owns, in the platform's
	// namespace, holding the platform's secrets key: the key-encryption-key
	// that seals every secret the platform keeps in its own database when the
	// bundled vault is off (spec.vault.enabled: false). The operator mints
	// the key into it when it holds none, creates it WITHOUT an owner
	// reference, and never deletes it, so deleting the PlantonPlatform leaves
	// it standing -- deleting the namespace does not. It is the one object
	// that opens a restored database's secrets: keep a copy outside the
	// cluster, and restore it before the platform that reads that database.
	// Required with the vault off once the database is backed up or restored.
	// Empty means the operator keeps the key in a Secret it owns
	// ({platform}-secrets-key), deleted with the platform. Unused while the
	// vault runs.
	// +optional
	SecretsKeySecretName string `json:"secretsKeySecretName,omitempty"`

	// iacModulesVersion overrides the release whose module manifests name
	// the IaC module artifacts the platform runs (both engines: the OpenTofu
	// module zips and the Pulumi module binaries). Unset -- the shape every
	// install should have -- the platform resolves modules at its own catalog
	// release: the same pin its schemas and chart bundle come from, so a kind
	// the platform accepts always has its module published. It selects among
	// published releases and controls nothing else -- deliberately NOT the
	// platform image version (spec.version) and NOT the chart bundle. A
	// release shares every artifact it did not change with the releases
	// before it, so another release is no way around a bad artifact; the
	// release after the fix is. Every value must publish its module manifests
	// under downloads.planton.ai/releases/<version>/modules/, in the format
	// this platform reads, or deploys fail at module download.
	// +kubebuilder:validation:Pattern=`^v\d+\.\d+\.\d+$`
	// +optional
	IacModulesVersion string `json:"iacModulesVersion,omitempty"`

	// serviceAccountAnnotations are applied to the control plane pod's
	// dedicated Kubernetes ServiceAccount. This is the workload-identity seam
	// for the control plane's OWN cloud calls -- ambient-authenticated secret
	// backends (e.g.
	// eks.amazonaws.com/role-arn: <role> on EKS, the GKE/AKS equivalents
	// elsewhere). The ServiceAccount always exists, so adding annotations
	// later is a pure spec edit -- no pod surgery. Distinct from
	// spec.runner.serviceAccountAnnotations, which grants the DEPLOY worker
	// its cloud identity; this grants the platform itself one.
	// +optional
	ServiceAccountAnnotations map[string]string `json:"serviceAccountAnnotations,omitempty"`

	// resources sizes the control plane's container. Defaults to requests of
	// 250m CPU and 1Gi memory with a 6Gi memory limit (the heaviest measured
	// parallel-deploy peak, 4.52Gi, plus 25%). The JVM's heap is 60% of the
	// memory limit (the image runs -XX:MaxRAMPercentage=60), so the limit is
	// the heap: raise it when this component reports OutOfMemory. A quantity you set wins; one
	// you leave unset keeps the default. A CPU limit is allowed, and the
	// operator sets none: a throttled cold start fails its own probes.
	// Changing it rolls the control plane, a new pod ready before the old
	// one stops.
	// +optional
	Resources *ComponentResources `json:"resources,omitempty"`
}

// ConsoleSpec configures the Planton web console deployment.
// The console is a Next.js application that provides the web UI.
type ConsoleSpec struct {
	// image overrides the default container image for the web console.
	// +optional
	Image *ImageSpec `json:"image,omitempty"`

	// replicas sets the number of web console pods.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// externalConfigSecretName references a user-created Secret in the same
	// namespace containing external configuration (Auth0, NextAuth, etc.).
	// All keys in the Secret are injected as environment variables via envFrom.
	// +optional
	ExternalConfigSecretName string `json:"externalConfigSecretName,omitempty"`

	// resources sizes the console's container. Defaults to requests of 250m
	// CPU and 512Mi memory with a 2Gi memory limit: without a request a busy
	// node starves the console into failing its own probes. A quantity you
	// set wins; one you leave unset keeps the default. A CPU limit is
	// allowed, and the operator sets none: page renders are bursty, and
	// throttling them recreates the slowness the probes punish. Changing it
	// rolls the console, a new pod ready before the old one stops.
	// +optional
	Resources *ComponentResources `json:"resources,omitempty"`
}

// RunnerSpec configures the in-cluster Planton runner: the worker pod that
// executes IaC deployments (OpenTofu) for InfraComponents created through the
// platform. Deployed by default -- without it an install can browse the
// catalog but never deploy anything real. The operator seeds everything the
// runner needs (registration, credential, deploy defaults) at control-plane
// boot; no registration ceremony.
type RunnerSpec struct {
	// enabled controls whether the in-cluster runner is deployed. Default
	// true: a Planton that cannot deploy infrastructure is a browsing UI, so
	// opting OUT is the deliberate act (e.g. an install that only uses
	// externally registered runners).
	// +kubebuilder:default=true
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// image overrides the default runner container image.
	// +optional
	Image *ImageSpec `json:"image,omitempty"`

	// storageSize is the persistent volume holding IaC state: the default
	// state backend keeps each resource's OpenTofu state file here. Defaults
	// to spec.storage.size, then 2Gi. Honest limits: state durability equals
	// this volume's durability -- back it up like you would any state file,
	// or graduate to an S3/GCS/Azure/R2 bucket StateBackend (or a Terraform
	// Cloud remote backend) through the console for managed-grade durability.
	// +optional
	StorageSize resource.Quantity `json:"storageSize,omitempty"`

	// storageClassName pins the IaC-state volume to a StorageClass. Defaults
	// to spec.storage.storageClassName, then the cluster default. Applied
	// when the volume is first created; an existing volume keeps its class.
	// +optional
	StorageClassName string `json:"storageClassName,omitempty"`

	// serviceAccountAnnotations are applied to the runner pod's dedicated
	// Kubernetes ServiceAccount. This is the workload-identity seam: annotate
	// with your cloud's binding (EKS "eks.amazonaws.com/role-arn", GKE
	// "iam.gke.io/gcp-service-account", AKS "azure.workload.identity/client-id")
	// and the runner's deploys use that ambient identity -- no cloud keys
	// stored anywhere, in the platform or the cluster.
	// +optional
	ServiceAccountAnnotations map[string]string `json:"serviceAccountAnnotations,omitempty"`

	// cloudCredentialsSecretName references a Secret in the same namespace
	// whose keys are injected into the runner pod as environment variables
	// (e.g. AWS_ACCESS_KEY_ID/AWS_SECRET_ACCESS_KEY). The path for clusters
	// without workload identity: the Secret stays yours, in your cluster --
	// the platform never stores cloud credentials. Prefer
	// serviceAccountAnnotations where the cluster supports it.
	// +optional
	CloudCredentialsSecretName string `json:"cloudCredentialsSecretName,omitempty"`

	// resources sizes the runner's container. Defaults to requests of 100m
	// CPU and 2Gi memory with a 2Gi memory limit; the OpenTofu and Pulumi
	// engines it forks count against the same limit, and the runner starts an
	// engine run only when one fits under it, so keep the memory request equal
	// to the limit.
	// A quantity you set wins; one you leave unset keeps the default. A CPU
	// limit is allowed, and the operator sets none: a plan or apply is never
	// throttled. Changing it restarts the runner (its state volume admits
	// one pod at a time), interrupting a deploy running at that moment.
	// +optional
	Resources *ComponentResources `json:"resources,omitempty"`
}

// BuildSpec configures the pipeline-build capability -- the machinery that
// turns a git push into a container image on this cluster. Enabling it (the
// default) makes the operator install Tekton Pipelines (or detect an existing
// install), point Tekton's CloudEvents sink at the runner's webhook, run the
// runner's pipeline-build worker, and seed this cluster as the platform's
// build destination at control-plane boot. The field is named for the
// CAPABILITY (builds), not the engine (Tekton) -- the same split as
// components.graph/Neo4j.
type BuildSpec struct {
	// enabled controls whether the build capability is deployed. Default
	// true: builds power Service Hub -- an install without them can deploy
	// infrastructure but never build a service from source, which is half
	// the product. Opting OUT is the deliberate act (e.g. an install that
	// only manages infrastructure). Builds also require the runner: with
	// spec.runner disabled, builds follow it off.
	// +kubebuilder:default=true
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// scheduling names the nodes build pods may use. The runner puts it on
	// every PipelineRun's pod template, so every task pod, and the helper pod
	// Tekton uses to keep a run's pods together, lands only there. The usual
	// shape is a dedicated, tainted build node pool, so a burst of builds can
	// never starve the control plane, console and database on the nodes they
	// share. Unset keeps builds wherever the scheduler puts them, which is
	// right for a single-node cluster.
	// +optional
	Scheduling *BuildSchedulingSpec `json:"scheduling,omitempty"`

	// allowPrivilegedSteps lets build steps on this installation run
	// privileged. Off by default: the runner refuses, when it compiles a
	// pipeline, every step, step template or sidecar asking for anything
	// Kubernetes' baseline Pod Security level forbids (privileged, an added
	// capability, hostPath, hostPort, an unmasked /proc, a custom SELinux
	// type, or an Unconfined seccomp or AppArmor profile on a step that names
	// no non-root user). A privileged step's processes can leave its pod, so
	// its memory is outside the build's size.
	// +optional
	AllowPrivilegedSteps bool `json:"allowPrivilegedSteps,omitempty"`

	// largestSize is the largest build size this installation's build
	// machines can hold: small (2 CPUs, 8 GiB), medium (4, 16), large (8, 32)
	// or xlarge (16, 64). A size fits only when a machine's allocatable CPU
	// and memory exceed it. Planton grows no Automatic build past it and
	// refuses a larger pinned size at once. Unset: Planton does not know.
	// +kubebuilder:validation:Enum=small;medium;large;xlarge
	// +optional
	LargestSize string `json:"largestSize,omitempty"`
}

// BuildSchedulingSpec is the node selector and tolerations every build pod
// carries, in Kubernetes' own shapes.
type BuildSchedulingSpec struct {
	// nodeSelector: every listed label must match the node.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// tolerations let build pods onto tainted nodes. A toleration only
	// permits; pair it with nodeSelector so builds go nowhere else.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`
}

// RemoteRunnersSpec configures the remote-runners capability: runners in other
// networks (developer laptops, appliances) pulling this install's deploy work.
// The capability rides the front door: a runner that enrolls from outside is
// advertised the platform hostname's native gRPC address, and the control
// plane serves it both its API calls and its work there. It needs a Gateway
// API front door serving the hostname (a runner speaks native gRPC, which only
// that door carries) -- on any other door the capability stays closed and the
// ingress component's status says why. Named for the CAPABILITY (remote
// runners), not the mechanism.
//
// What is exposed: nothing of the deploy queue itself, which never leaves the
// cluster. The control plane answers a remote runner's work calls on the
// queue's behalf, authenticating the runner's own key on every call and
// admitting it only to its own two queues, the work dispatched to it, and the
// tasks it polled; any other caller, and any other queue method, is refused
// with one sentence saying why.
type RemoteRunnersSpec struct {
	// enabled admits runners outside this cluster and advertises the front
	// door's address to them. Default false: an install that has not chosen
	// this admits only its in-cluster runner, and a runner that asks to enroll
	// from outside is refused with the reason -- never handed an address it
	// cannot reach.
	// +kubebuilder:default=false
	// +optional
	Enabled *bool `json:"enabled,omitempty"`
}

// ObservabilitySpec says where the platform's traces go.
type ObservabilitySpec struct {
	// otlpHttpEndpoint is the OTLP/HTTP base address of the collector (or
	// trace store) the platform sends its traces to, such as
	// http://cluster-traces-collector.observability.svc.cluster.local:4318.
	// Set, every API request is traced and the console relays its browser
	// spans there too (the control plane and the console add /v1/traces
	// themselves); unset, nothing is traced. Setting it is the switch: there
	// is no separate enabled flag to disagree with it.
	// +kubebuilder:validation:XValidation:rule="self.matches('^https?://[^/]+(/.*)?$') && !self.endsWith('/') && !self.contains('/v1/')",message="spec.observability.otlpHttpEndpoint is a collector's OTLP/HTTP base address, such as http://cluster-traces-collector.observability.svc.cluster.local:4318: http:// or https://, no trailing slash, and no /v1/ signal path (the platform adds /v1/traces itself)"
	// +optional
	OtlpHttpEndpoint string `json:"otlpHttpEndpoint,omitempty"`
}

// PlantonPlatformSpec defines the desired state of a self-hosted Planton deployment.
// A minimal spec requires only the version field; all other fields have sensible defaults.
// +kubebuilder:validation:XValidation:rule="!has(self.bootstrap) || !has(self.bootstrap.secretBackend) || self.bootstrap.secretBackend.type != 'platform' || !has(self.vault) || !has(self.vault.enabled) || self.vault.enabled",message="bootstrap.secretBackend type 'platform' stores secrets in the bundled vault, which spec.vault.enabled: false has opted out of; re-enable the vault or use type awsSecretsManager"
// +kubebuilder:validation:XValidation:rule="!has(self.remoteRunners) || !has(self.remoteRunners.enabled) || !self.remoteRunners.enabled || (has(self.ingress) && self.ingress.enabled)",message="remoteRunners.enabled admits runners outside the cluster through the front door, but with ingress disabled there is no front door a laptop could reach; set ingress.enabled: true with a gatewayRef, or leave remoteRunners off"
// +kubebuilder:validation:XValidation:rule="!has(self.database) || !has(self.database.postgresql) || !has(self.database.postgresql.backup) || (has(self.vault) && has(self.vault.enabled) && !self.vault.enabled) || (has(self.vault) && (has(self.vault.autoUnseal) || (has(self.vault.initSecretName) && size(self.vault.initSecretName) > 0)))",message="a backup carries the vault's data, but under the built-in seal the vault's keys live in a Secret that is deleted with the platform; set vault.initSecretName to a Secret you own (and keep a copy outside the cluster), or declare vault.autoUnseal so a restored vault opens from your cloud key"
// +kubebuilder:validation:XValidation:rule="!has(self.vault) || !has(self.vault.enabled) || self.vault.enabled || !has(self.database) || !has(self.database.postgresql) || (!has(self.database.postgresql.backup) && !has(self.database.postgresql.recoverFrom)) || (has(self.controlPlane) && has(self.controlPlane.secretsKeySecretName) && size(self.controlPlane.secretsKeySecretName) > 0)",message="with the vault off, the platform's secrets are sealed with its secrets key, which lives in a Secret deleted with the platform; to back up or restore the database, set controlPlane.secretsKeySecretName to a Secret you own (and keep a copy outside the cluster)"
type PlantonPlatformSpec struct {
	// version is the Planton platform release to deploy, as vMAJOR.MINOR.PATCH
	// (a pre-release suffix is allowed). The control plane, console, and runner
	// run this version as one coherent line; changing it is how the platform
	// upgrades. The operator refuses a release older than the oldest it runs
	// and says so in status (VersionSupported). To run a custom build, keep
	// version at a release and set image.tag on the component: the version
	// names the contract, the tag names the bytes.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:XValidation:rule="self.matches('^v[0-9]+\\\\.[0-9]+\\\\.[0-9]+(-[0-9A-Za-z.-]+)?(\\\\+[0-9A-Za-z.-]+)?$')",message="spec.version must name a Planton release as vMAJOR.MINOR.PATCH (a pre-release suffix is allowed); to run a custom build, keep version at a release and set image.tag on the component"
	Version string `json:"version"`

	// imageRegistry is the registry root the control plane, console, and
	// runner images are pulled from, as <imageRegistry>/<image> (the images are
	// control-plane, client-apps/web, and runner). Defaults to
	// ghcr.io/plantonhq/planton. Every release is also published, byte for
	// byte, to Google Artifact Registry at
	// us-central1-docker.pkg.dev/plantonhq/planton; set that here to pull from
	// Google, or name a mirror of your own. A component's image.repository, when
	// set, wins over this root.
	// +kubebuilder:validation:XValidation:rule="!self.endsWith('/') && !self.contains('://')",message="spec.imageRegistry is a registry root such as us-central1-docker.pkg.dev/plantonhq/planton: no scheme and no trailing slash"
	// +optional
	ImageRegistry string `json:"imageRegistry,omitempty"`

	// license delivers the deployment's license key -- inline or by Secret
	// reference (at most one). Without it, Planton runs in Community mode.
	// +optional
	License *LicenseSpec `json:"license,omitempty"`

	// email declares the mail provider this install sends through -- an SMTP
	// relay or a Resend account, the address it sends as, credentials by
	// Secret reference. Its presence is what turns email on: invitations are
	// emailed as well as linked, alerts reach people, and the sign-in page
	// offers "Forgot password?". Without it the install sends nothing and
	// says so wherever an email would have gone.
	// +optional
	Email *EmailSpec `json:"email,omitempty"`

	// github declares the GitHub hosts this install works with, the GitHub
	// App registered for the whole install on each (so every organization
	// connects in one click), and whether each host can deliver webhooks to
	// the install. Absent, the install offers github.com with "bring your own
	// App" and judges webhooks by the front door -- the right posture for an
	// adopter on github.com who has declared nothing.
	// +optional
	Github *GithubSpec `json:"github,omitempty"`

	// storage sets platform-wide storage defaults for every persistent
	// volume the operator creates: the StorageClass volumes are provisioned
	// from and one size applied across all of them. Component settings
	// (e.g. spec.database.postgresql.storageSize) override these per volume.
	// +optional
	Storage *StorageSpec `json:"storage,omitempty"`

	// database configures storage for the data-layer components
	// (PostgreSQL and Redis).
	// +optional
	Database *DatabaseSpec `json:"database,omitempty"`

	// ingress configures external access to the Planton web console and API.
	// When disabled, the platform is served by the built-in front-door gateway
	// over kubectl port-forward (see spec.gateway) -- sign-in included.
	// +optional
	Ingress *IngressSpec `json:"ingress,omitempty"`

	// gateway tunes the built-in front door that serves the platform when
	// ingress is disabled: one in-cluster proxy Service presenting the console,
	// the API, and sign-in on a single origin, reached with one kubectl
	// port-forward command (printed in the gateway component's status). Every
	// field is optional; the gateway deploys automatically whenever ingress is
	// off and retires when ingress takes over as the front door.
	// +optional
	Gateway *GatewaySpec `json:"gateway,omitempty"`

	// identity tunes the bundled identity server (Keycloak) that provides
	// browser sign-in. Identity is not a toggle: every install deploys it, so
	// "deploy Planton" always yields working multi-user sign-in -- through the
	// port-forward front door without ingress, or at the public hostname with
	// it. Every field is optional: a zero-config install gets a fully
	// provisioned identity server, and the console's first-run setup page
	// creates the first admin (adminEmail remains the GitOps override that
	// seeds one instead).
	// +optional
	Identity *IdentitySpec `json:"identity,omitempty"`

	// bootstrap seeds the first-boot workspace: a default organization with a
	// starter environment, and the admins who own it. The first declared admin
	// to sign in lands inside a ready workspace as its owner and the install's
	// platform operator -- no create-org ceremony. Every field is optional;
	// defaults produce an organization and environment both named "default",
	// with spec.identity.adminEmail as the sole admin.
	// +optional
	Bootstrap *BootstrapSpec `json:"bootstrap,omitempty"`

	// runner configures the in-cluster worker that executes IaC deployments.
	// Deployed by default so a fresh install can deploy real infrastructure
	// out of the box; every field is optional.
	// +optional
	Runner *RunnerSpec `json:"runner,omitempty"`

	// build configures the pipeline-build capability: Tekton on this cluster,
	// the runner's build worker and webhook, and the seeded build routing.
	// Enabled by default -- builds power Service Hub, and an install without
	// them is half a product; every field is optional.
	// +optional
	Build *BuildSpec `json:"build,omitempty"`

	// remoteRunners lets runners OUTSIDE this cluster -- a developer's laptop
	// deploying with the cloud sign-in already on it, an appliance in another
	// network -- pull deploy work from this install. Off by default; every
	// field is optional. The in-cluster runner is unaffected either way.
	// +optional
	RemoteRunners *RemoteRunnersSpec `json:"remoteRunners,omitempty"`

	// vault configures the bundled secrets manager (OpenBAO, the open-source
	// Vault fork). Deployed by default: it stores the organization's default
	// secrets (the platform secret backend), the credentials pasted into
	// other backends, and the OIDC issuer's signing key (keyless
	// connections). Every field is optional; a zero-config install gets an
	// initialized, unsealed vault with its engines mounted and the platform
	// secret backend seeded as the org default. Choosing a cloud secret
	// backend instead is a layered choice, not a reason to opt out.
	// The vault stores its data in the platform's own PostgreSQL, so
	// spec.database.postgresql.backup archives it with the records; what
	// opens the restored vault is declared here (autoUnseal, initSecretName).
	// +optional
	Vault *OpenBAOSpec `json:"vault,omitempty"`

	// temporal sizes the bundled workflow engine (Temporal) the control plane
	// runs its long work on: the frontend, history, matching, and worker
	// services, each on its own. Every platform runs it; every field is
	// optional.
	// +optional
	Temporal *TemporalSpec `json:"temporal,omitempty"`

	// openfga sizes the bundled policy engine (OpenFGA) that answers every
	// authorization check the control plane makes. Every platform runs it;
	// every field is optional.
	// +optional
	OpenFGA *OpenFGASpec `json:"openfga,omitempty"`

	// components toggles the optional platform capabilities that are disabled by
	// default to keep the minimal deployment footprint small. The policy engine
	// is not among them: every platform runs it, like its database.
	// +optional
	Components *ComponentsSpec `json:"components,omitempty"`

	// prerequisites controls how the operator deploys its own dependencies
	// (sub-operators like CloudNativePG). Defaults to auto-detection.
	// +optional
	Prerequisites *PrerequisitesSpec `json:"prerequisites,omitempty"`

	// controlPlane configures the Planton control plane monolith.
	// The control plane is always deployed. Image defaults to Planton's published
	// GHCR image tagged with spec.version.
	// +optional
	ControlPlane *ControlPlaneSpec `json:"controlPlane,omitempty"`

	// console configures the Planton web console (Next.js).
	// The console is always deployed. Image defaults to Planton's published
	// GHCR image tagged with spec.version.
	// +optional
	Console *ConsoleSpec `json:"console,omitempty"`

	// observability says where this install's traces go. Metrics need no
	// setting: the control plane and the runner always serve them, inside the
	// cluster only, on their Services' port named "metrics" (9464;
	// /actuator/prometheus on the control plane, /metrics on the runner), so a
	// Prometheus finds each with one monitor selecting
	// app.kubernetes.io/managed-by=planton-operator and its
	// app.kubernetes.io/name, which is also the monitor's jobLabel. Logs are
	// one JSON object per line on stdout, each carrying its trace_id.
	// +optional
	Observability *ObservabilitySpec `json:"observability,omitempty"`
}

// PrerequisitesSpec controls deployment of sub-operators that the Planton
// operator depends on. The default behavior ("auto") detects whether each
// sub-operator is already installed and deploys it only if missing.
type PrerequisitesSpec struct {
	// postgresOperator controls deployment of the CloudNativePG operator
	// (the engine behind the platform's PostgreSQL cluster).
	// "auto" (default): detect if installed, deploy if missing. A
	// CloudNativePG installed by any other means (Helm, GitOps) is detected
	// and respected automatically.
	// "skip": assume already installed, do not deploy.
	// +kubebuilder:default="auto"
	// +kubebuilder:validation:Enum=auto;skip
	// +optional
	PostgresOperator string `json:"postgresOperator,omitempty"`

	// tektonPipelines controls deployment of Tekton Pipelines (the build
	// engine behind spec.build).
	// "auto" (default): detect if installed, deploy if missing.
	// "skip": assume already installed, do not deploy. The operator still
	// points Tekton's CloudEvents sink at the runner webhook -- sink wiring
	// is the build capability's job regardless of who installed Tekton.
	// +kubebuilder:default="auto"
	// +kubebuilder:validation:Enum=auto;skip
	// +optional
	TektonPipelines string `json:"tektonPipelines,omitempty"`

	// postgresBackupPlugin controls deployment of the Barman Cloud plugin,
	// CloudNativePG's backup engine, which serves every PostgreSQL on the
	// cluster -- the platform's own database and any database deployed
	// through Planton.
	// "auto" (default): the operator installs the plugin whenever it
	// installed CloudNativePG itself and cert-manager is on the cluster (the
	// plugin needs it for the TLS between operator and plugin), or whenever
	// spec.database.postgresql.backup is declared. A cluster that cannot run
	// the plugin pays nothing for it; a plugin installed by any other means
	// is detected and respected.
	// "skip": assume already installed (or unwanted), do not deploy.
	// +kubebuilder:default="auto"
	// +kubebuilder:validation:Enum=auto;skip
	// +optional
	PostgresBackupPlugin string `json:"postgresBackupPlugin,omitempty"`
}

// LicenseSpec delivers the deployment's Planton license key. Without one,
// Planton runs as Community -- fully functional core, no licensed extras.
// The operator only delivers the key; the control plane verifies it and
// resolves what it grants (expiry never blocks running workloads).
// +kubebuilder:validation:XValidation:rule="!has(self.key) || !has(self.secretKeyRef)",message="set at most one of key or secretKeyRef"
type LicenseSpec struct {
	// key is the license key pasted verbatim (the compact signed token from
	// the purchase email). Convenient for a first install; prefer
	// secretKeyRef in GitOps trees so the key never lives in the CR.
	//
	// It is the one credential this resource may carry inline, so it is
	// marked as a password (schema-aware tools mask it) and the platform's
	// own console shows this declaration with the key replaced by
	// "<hidden>" (see HiddenFields). The rule below holds the license key's
	// own grammar (plk<format>.<key id>.<claims>.<signature>; surrounding
	// whitespace from a paste is fine, and blank still means Community), so a
	// read-only copy applied as it is -- "<hidden>" where the key was -- is
	// refused at admission instead of quietly running the platform as
	// Community.
	// +kubebuilder:validation:Format=password
	// +kubebuilder:validation:XValidation:rule="self.matches('^\\\\s*$') || self.matches('^\\\\s*plk[0-9]+\\\\.')",message="spec.license.key must be a Planton license key (plk1...); a copy of this declaration from the console reads <hidden> here: put the key back, or deliver it with secretKeyRef"
	// +optional
	Key string `json:"key,omitempty"`

	// secretKeyRef points at an entry in an existing Secret (same
	// namespace) holding the license key. Rotating the Secret's value
	// re-delivers the key on the next control-plane restart -- a renewal is
	// a Secret edit, never a reinstall.
	// +optional
	SecretKeyRef *SecretKeyRef `json:"secretKeyRef,omitempty"`
}

// EmailSpec declares the one mail provider every sender on the install uses:
// the control plane (invitations, alerts, license mail) and the identity
// server (password resets) both send through it, so one declaration is the
// whole configuration. Exactly one provider arm is set. The operator delivers
// the declaration and preflights every Secret it names; it never probes the
// relay itself (a relay probed every thirty seconds is somebody's intrusion
// alert). The control plane checks the connection on demand and reports each
// relay failure in the relay's own words.
// +kubebuilder:validation:XValidation:rule="has(self.smtp) != has(self.resend)",message="email declares exactly one provider: set spec.email.smtp for a relay or spec.email.resend for a Resend account, never both, never neither"
type EmailSpec struct {
	// from is the identity every email carries: the address the install
	// sends as and the display name beside it. The relay must permit sending
	// as this address (a mailbox's own address, or one it has Send As rights
	// to); SPF and DKIM for the domain are the domain owner's job.
	From EmailFromSpec `json:"from"`

	// replyTo is where a person's reply lands -- a help desk or a shared
	// mailbox -- when the sending address is a no-reply one. Unset, replies
	// go to from.address.
	// +optional
	ReplyTo string `json:"replyTo,omitempty"`

	// smtp sends through any SMTP relay: a workplace mail system (Exchange
	// Online, Google Workspace, an internal smart host) or a transactional
	// vendor's SMTP endpoint (SES, SendGrid, Postmark, Mailgun, Resend).
	// +optional
	SMTP *EmailSMTPSpec `json:"smtp,omitempty"`

	// resend sends through Resend's API with an API key.
	// +optional
	Resend *EmailResendSpec `json:"resend,omitempty"`
}

// EmailFromSpec is the sender identity on every email the install sends.
type EmailFromSpec struct {
	// address the install sends as, e.g. no-reply@planton.acme.com. Required
	// whenever email is declared: there is no default address, because a
	// default would name somebody else's domain.
	// +kubebuilder:validation:MinLength=1
	Address string `json:"address"`

	// name shown beside the address in mail clients.
	// +kubebuilder:default="Planton"
	// +optional
	Name string `json:"name,omitempty"`
}

// EmailSMTPSecurity is how the connection to the relay is protected.
// +kubebuilder:validation:Enum=starttls;tls;none
type EmailSMTPSecurity string

const (
	// EmailSMTPSecurityStartTLS connects in the clear and REQUIRES the
	// STARTTLS upgrade before anything else is sent; a relay that does not
	// offer it is a failed connection, never a silent fallback. The
	// submission default (port 587).
	EmailSMTPSecurityStartTLS EmailSMTPSecurity = "starttls"
	// EmailSMTPSecurityTLS opens a TLS connection from the first byte
	// (implicit TLS, port 465 on most relays).
	EmailSMTPSecurityTLS EmailSMTPSecurity = "tls"
	// EmailSMTPSecurityNone is plaintext end to end and never upgrades. For
	// an internal relay that admits this cluster's address without a
	// credential; credentials are refused on it.
	EmailSMTPSecurityNone EmailSMTPSecurity = "none"
)

// EmailSMTPSpec points the install at an SMTP relay. Three ways to be let in,
// matching how mail teams actually run relays: a username and password
// (kubernetes.io/basic-auth Secret), an OAuth2 app registration (Exchange
// Online, whose password submission Microsoft is retiring), or no credential
// at all (an internal smart host that allow-lists the cluster's egress).
// +kubebuilder:validation:XValidation:rule="!(has(self.credentialsSecretName) && size(self.credentialsSecretName) > 0 && has(self.oauth2))",message="smtp authenticates one way: set credentialsSecretName for a username and password, or oauth2 for a token, not both"
// +kubebuilder:validation:XValidation:rule="!has(self.security) || self.security != 'none' || (!(has(self.credentialsSecretName) && size(self.credentialsSecretName) > 0) && !has(self.oauth2))",message="security: none would send credentials in the clear; keep security at starttls or tls, or drop credentialsSecretName and oauth2 for a relay that admits this cluster's address without them"
type EmailSMTPSpec struct {
	// host of the relay, e.g. smtp.office365.com or smtp-relay.corp.acme.com.
	// +kubebuilder:validation:MinLength=1
	Host string `json:"host"`

	// port the relay listens on. 587 is the submission port most relays use
	// with STARTTLS; implicit-TLS relays (security: tls) usually listen on
	// 465; an internal plaintext relay on 25.
	// +kubebuilder:default=587
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +optional
	Port int32 `json:"port,omitempty"`

	// security protects the connection: starttls (required upgrade after
	// connect, the default), tls (implicit TLS from the first byte), or none
	// (plaintext, credential-free relays only).
	// +kubebuilder:default="starttls"
	// +optional
	Security EmailSMTPSecurity `json:"security,omitempty"`

	// credentialsSecretName names a kubernetes.io/basic-auth Secret in this
	// namespace whose username and password keys sign in to the relay:
	//
	//   kubectl -n <namespace> create secret generic planton-email \
	//     --type=kubernetes.io/basic-auth \
	//     --from-literal=username=... --from-literal=password=...
	//
	// Omit it for a relay that admits this cluster by network address. The
	// values are never inline and reach the control plane as mounted files,
	// so a rotated password is live on the next send with no restart.
	// +optional
	CredentialsSecretName string `json:"credentialsSecretName,omitempty"`

	// oauth2 signs in with a token from an OAuth2 client-credentials grant
	// (SASL XOAUTH2) instead of a password. Exchange Online: tokenUrl
	// https://login.microsoftonline.com/<tenant>/oauth2/v2.0/token, scope
	// https://outlook.office365.com/.default, the app registration's client
	// id and secret, and user = the mailbox the app may send as.
	// +optional
	OAuth2 *EmailSMTPOAuth2Spec `json:"oauth2,omitempty"`

	// caBundleSecretRef points at a PEM CA bundle for verifying the relay's
	// TLS certificate -- the private-CA case, the classic enterprise blocker.
	// Omit it when the relay's certificate chains to a public root.
	// +optional
	CABundleSecretRef *SecretKeyRef `json:"caBundleSecretRef,omitempty"`
}

// EmailSMTPOAuth2Spec is the client-credentials grant that yields the SMTP
// token: the same four facts the identity server needs, so one declaration
// powers both senders.
type EmailSMTPOAuth2Spec struct {
	// user is the mailbox the token sends as -- the account the app
	// registration has been permitted to use.
	// +kubebuilder:validation:MinLength=1
	User string `json:"user"`

	// tokenUrl is the provider's OAuth2 token endpoint.
	// +kubebuilder:validation:Pattern=`^https://`
	TokenURL string `json:"tokenUrl"`

	// scope requested for the token.
	// +kubebuilder:validation:MinLength=1
	Scope string `json:"scope"`

	// clientId of the app registration.
	// +kubebuilder:validation:MinLength=1
	ClientID string `json:"clientId"`

	// clientSecretRef points at the app registration's client secret.
	// Required by reference: the secret is never inline.
	ClientSecretRef SecretKeyRef `json:"clientSecretRef"`
}

// EmailResendSpec sends through Resend's HTTP API.
type EmailResendSpec struct {
	// apiKeySecretRef points at the Resend API key. Required by reference:
	// the key is never inline. Reaches the control plane as a mounted file,
	// so a rotated key is live on the next send with no restart.
	APIKeySecretRef SecretKeyRef `json:"apiKeySecretRef"`
}

// StorageSpec sets platform-wide storage defaults. Some backends make these
// essential in combination: a cluster whose only StorageClass is not marked
// default needs storageClassName, and backends enforcing large minimum volume
// sizes (e.g. NAS systems with an 800Gi floor) need size -- one block covers
// every volume instead of a per-component hunt.
//
// Resolution order for every volume: the component's own setting wins, then
// this block, then the component's documented default (with the cluster's
// default StorageClass when no class is named anywhere). Storage class and
// size are fixed when a volume is first created -- set them before
// installing; changing them afterward requires recreating the volume.
type StorageSpec struct {
	// storageClassName is the StorageClass every persistent volume is
	// provisioned from unless a component names its own. When empty, volumes
	// use the cluster's default StorageClass.
	// +optional
	StorageClassName string `json:"storageClassName,omitempty"`

	// size is applied to every persistent volume unless a component sets
	// its own storageSize.
	// +optional
	Size resource.Quantity `json:"size,omitempty"`
}

// DatabaseSpec configures storage for the data layer components.
// All sizes use Kubernetes resource.Quantity format (e.g., "10Gi", "500Mi").
type DatabaseSpec struct {
	// postgresql configures the platform's PostgreSQL cluster.
	// +optional
	PostgreSQL *PostgreSQLSpec `json:"postgresql,omitempty"`

	// redis configures storage for the redis-protocol cache instance. The
	// field keeps the protocol-role name every consumer speaks; the engine
	// serving it is Valkey (see the valkey resources for the rationale).
	// +optional
	Redis *RedisSpec `json:"redis,omitempty"`
}

// PostgreSQLSpec configures the platform's PostgreSQL cluster, deployed and
// managed by CloudNativePG (installed automatically as a prerequisite unless
// spec.prerequisites.postgresOperator is set to "skip"). One cluster hosts
// every platform database.
type PostgreSQLSpec struct {
	// storageSize is the persistent volume size per PostgreSQL instance.
	// Defaults to spec.storage.size, then 10Gi. (Defaults resolve in the
	// operator, not in this schema, so the platform-wide size can tell
	// "unset" apart from "chosen".) Sizes can grow after install by editing
	// this field; they can never shrink.
	// +optional
	StorageSize resource.Quantity `json:"storageSize,omitempty"`

	// storageClassName pins the PostgreSQL volumes to a StorageClass.
	// Defaults to spec.storage.storageClassName, then the cluster default.
	// +optional
	StorageClassName string `json:"storageClassName,omitempty"`

	// replicas is the number of PostgreSQL instances in the cluster: a
	// primary plus streaming-replication hot standbys with automated
	// failover. 1 (the default) is a single instance; raising it after
	// install grows the topology live.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// backup declares where the platform's own database is backed up and
	// how (see PostgreSQLBackupSpec). Absent means no backup: the database
	// lives on one volume in this cluster and nothing copies it anywhere.
	// The Backup column of `kubectl get plantonplatform` says which.
	// +optional
	Backup *PostgreSQLBackupSpec `json:"backup,omitempty"`

	// recoverFrom restores this platform's database from another platform's
	// archive instead of creating it empty (see PostgreSQLRecoverFromSpec).
	// Honored only when the database is first created.
	// +optional
	RecoverFrom *PostgreSQLRecoverFromSpec `json:"recoverFrom,omitempty"`

	// resources sizes each PostgreSQL instance's container. Defaults to
	// requests of 250m CPU and 512Mi memory with a 2Gi memory limit: one
	// instance serves every platform database (~520Mi resident live with the
	// control plane's pools open). A quantity you set wins; one you leave
	// unset keeps the default. A CPU limit is allowed, and the operator sets
	// none: a checkpoint or a vacuum is never throttled. Changing it restarts
	// the database. With one instance that is the only database, and the
	// platform is unavailable for about a minute; with replicas,
	// CloudNativePG restarts the standbys first and then switches over.
	// +optional
	Resources *ComponentResources `json:"resources,omitempty"`
}

// RedisSpec sizes the redis-protocol store (served by Valkey). One store
// carries two roles for the control plane: the cache (sessions, rate limits,
// coordination) and the live build-log stream a person may be tailing until
// the run archives it. Every field is optional; the defaults are the ones a
// working single-tenant install needs, in the vocabulary the KubernetesValkey
// catalog kind uses for the same knobs.
type RedisSpec struct {
	// storageSize is the persistent volume size for the store. Defaults to
	// spec.storage.size, then 1Gi. Read only while persistence is on.
	// +optional
	StorageSize resource.Quantity `json:"storageSize,omitempty"`

	// storageClassName pins the store's volume to a StorageClass. Defaults to
	// spec.storage.storageClassName, then the cluster default. Read only
	// while persistence is on.
	// +optional
	StorageClassName string `json:"storageClassName,omitempty"`

	// persistence keeps the dataset on a volume and replays it after a pod
	// restart (append-only file). Defaults to true: the store holds the live
	// build-log stream, and a restart mid-build must not blank the log a
	// person is tailing. What is persisted always fits, because maxMemory
	// bounds it under the container's memory limit -- a persisted store with
	// no ceiling reloads more than it may hold after a memory kill and never
	// comes back. Set false for a pure in-memory cache that starts empty.
	// +optional
	Persistence *bool `json:"persistence,omitempty"`

	// maxMemory is the dataset ceiling as a Valkey size ("768mb", "1gb").
	// Defaults to 768mb. Always below the container's memory limit: hitting
	// the limit is an OOM kill, hitting this is an eviction.
	// +kubebuilder:validation:Pattern=`^[0-9]+(b|kb|mb|gb|k|m|g)?$`
	// +optional
	MaxMemory string `json:"maxMemory,omitempty"`

	// maxMemoryPolicy is what happens at maxMemory. Defaults to allkeys-lru:
	// a finished run's log and a stale cache entry fall out first, the stream
	// being tailed is the hot set. noeviction fails writes instead (right for
	// a durable store, wrong for this one).
	// +kubebuilder:validation:Enum=noeviction;allkeys-lru;volatile-lru;allkeys-lfu;volatile-lfu;allkeys-random;volatile-random;volatile-ttl
	// +optional
	MaxMemoryPolicy string `json:"maxMemoryPolicy,omitempty"`

	// resources sizes the store's container. Defaults to requests of 100m CPU
	// and 256Mi memory with a 1Gi memory limit. maxMemory must stay below the
	// memory limit, and a pair that breaks that is refused: Valkey needs
	// headroom above its dataset for the append-only-file rewrite and client
	// buffers, and a dataset that reaches the limit is killed instead of
	// evicted. A quantity you set wins; one you leave unset keeps the
	// default. A CPU limit is allowed, and the operator sets none. Changing
	// it restarts the store: with persistence on it replays its dataset,
	// with persistence off it starts empty.
	// +optional
	Resources *ComponentResources `json:"resources,omitempty"`
}

// IngressSpec configures external access to Planton through the cluster's
// existing front door -- an Ingress controller, or a Gateway API Gateway. One
// hostname serves the web console, the API the browser calls, and sign-in
// (same origin -- no cross-site concerns, and auth callback URLs are derived
// from it rather than configured).
//
// The fields form a friction ladder -- each is one step up from the previous,
// and every step is a working deployment:
//
//	enabled: true                     -> a URL derived from the front door's
//	                                     public address (no DNS setup needed),
//	                                     plain HTTP
//	+ hostname                        -> your own hostname, plain HTTP
//	+ tls.secretName                  -> HTTPS with a cert you bring
//	+ tls.issuer                      -> HTTPS issued/renewed by cert-manager
//
// Which front door serves the platform is the one fork: ingressClassName (or
// the cluster's default IngressClass) renders an Ingress object; gatewayRef
// renders an HTTPRoute attached to the named Gateway. Both carry the same
// route table.
//
// +kubebuilder:validation:XValidation:rule="!has(self.tls) || (has(self.hostname) && self.hostname != \"\")",message="tls requires hostname: a certificate cannot be brought or issued for an auto-derived hostname"
// +kubebuilder:validation:XValidation:rule="!has(self.gatewayRef) || !has(self.ingressClassName) || self.ingressClassName == \"\"",message="gatewayRef and ingressClassName name two different front doors; set one -- gatewayRef attaches to a Gateway API Gateway, ingressClassName renders an Ingress"
// +kubebuilder:validation:XValidation:rule="!has(self.gatewayRef) || !has(self.tls) || !has(self.tls.secretName)",message="with gatewayRef the Gateway's HTTPS listener owns the certificate: attach to a listener that already serves the hostname, or set tls.issuer to have a certificate issued for the listener to reference"
// +kubebuilder:validation:XValidation:rule="!has(self.reachability) || self.reachability != \"public\" || self.enabled",message="reachability: public declares an address the internet reaches, but with enabled: false the platform is reached only through kubectl port-forward from the machine running it; set enabled: true, or leave reachability at auto"
type IngressSpec struct {
	// enabled controls whether a front-door route is created.
	// When false, use kubectl port-forward for access.
	// +kubebuilder:default=false
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// hostname is the domain Planton is served at (e.g., "planton.example.com").
	// When empty, the operator derives a hostname from the front door's
	// published address (an IP becomes a sslip.io magic-DNS name; a load
	// balancer DNS name is used directly) and reports it in status.consoleUrl.
	// The derived hostname is a zero-setup convenience for evaluation, not a
	// production endpoint.
	// +optional
	Hostname string `json:"hostname,omitempty"`

	// ingressClassName selects which ingress controller serves Planton.
	// When empty (and gatewayRef is unset), the cluster's default
	// IngressClass is used.
	// +optional
	IngressClassName string `json:"ingressClassName,omitempty"`

	// gatewayRef serves Planton through a Gateway API Gateway the cluster
	// already runs (Istio, Envoy Gateway, Cilium, a cloud Gateway) instead
	// of an Ingress controller: the operator attaches an HTTPRoute for the
	// hostname to that Gateway. The Gateway is the cluster team's object and
	// is never modified -- its listeners decide which hostnames are admitted,
	// which namespaces may attach routes, and how HTTPS is terminated; the
	// operator reads those facts and explains any mismatch in this
	// component's status.
	// +optional
	GatewayRef *GatewayParentRef `json:"gatewayRef,omitempty"`

	// annotations are added to the Ingress resource for controller-specific
	// behavior. They take precedence over the operator's own defaults.
	// Ignored with gatewayRef (the Gateway API expresses behavior in typed
	// fields, not annotations).
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`

	// tls enables HTTPS. When absent, Planton is served over plain HTTP and
	// the ingress component's status notes the connection is unencrypted --
	// except with gatewayRef, where the route attaches to whichever listener
	// matches the hostname and HTTPS is inferred from that listener.
	// +optional
	TLS *IngressTLSSpec `json:"tls,omitempty"`

	// reachability declares whether the public internet can reach this
	// front door. The operator cannot observe that from inside the cluster,
	// and the capabilities that need an inbound path from the internet --
	// keyless cloud connections, GitHub webhook delivery -- are offered only
	// where the door is public. "auto" (default) resolves from the door's
	// shape: a hostname served over HTTPS is public, anything else private.
	// Declare "private" for an HTTPS door only your network can reach
	// (split DNS, a corporate CA); declare "public" to affirm it. Only
	// "public" is refused on a disabled ingress -- a port-forward door is
	// never reached from the internet -- while "private" there is simply
	// true. A definition older than this field refuses the declaration
	// outright (server-side apply never prunes an unknown field), and the
	// refusal names the operator to upgrade.
	// +kubebuilder:default="auto"
	// +optional
	Reachability IngressReachability `json:"reachability,omitempty"`
}

// GatewayParentRef names the Gateway API Gateway an HTTPRoute attaches to.
type GatewayParentRef struct {
	// name of the Gateway.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// namespace of the Gateway. Defaults to the platform's own namespace.
	// A Gateway in another namespace must allow routes from this one
	// (spec.listeners[].allowedRoutes.namespaces).
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// sectionName pins the route to one named listener of the Gateway. When
	// empty, the route attaches to every listener whose hostname admits the
	// platform's hostname.
	// +optional
	SectionName string `json:"sectionName,omitempty"`
}

// IngressTLSSpec configures how the TLS certificate for the hostname is
// obtained. Exactly one of secretName (bring your own) or issuer
// (cert-manager) must be set.
//
// With gatewayRef, only issuer applies: the operator asks cert-manager for the
// certificate in the platform's namespace and grants the Gateway's namespace
// permission to reference the resulting Secret (a ReferenceGrant); the
// Gateway's HTTPS listener names that Secret in its certificateRefs. A
// certificate the listener already serves needs no tls block at all.
// +kubebuilder:validation:XValidation:rule="has(self.secretName) != has(self.issuer)",message="exactly one of secretName or issuer must be set"
type IngressTLSSpec struct {
	// secretName references an existing kubernetes.io/tls Secret in the same
	// namespace holding the certificate for the hostname.
	// +optional
	SecretName string `json:"secretName,omitempty"`

	// issuer references a cert-manager Issuer or ClusterIssuer that obtains
	// and renews the certificate automatically. Requires cert-manager to be
	// installed in the cluster.
	// +optional
	Issuer *CertManagerIssuerRef `json:"issuer,omitempty"`
}

// GatewaySpec tunes the built-in front-door gateway that serves the platform
// when ingress is disabled. The gateway mirrors the ingress path layout on one
// origin -- "/" to the console, the gRPC-Web API prefix to the control plane,
// "/idp" to the identity server -- so the two access modes are the same
// architecture at different addresses.
//
// The local port matters because sign-in bakes it into URLs: the identity
// server's advertised issuer and the console's auth callbacks are pinned to
// http://localhost:{localPort}, so the port-forward MUST map that exact local
// port (the gateway component's status prints the full command).
type GatewaySpec struct {
	// localPort is the localhost port the port-forward is expected to serve
	// the platform at. Change it only when the default clashes with something
	// already listening on your workstation.
	// +kubebuilder:default=8080
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +optional
	LocalPort *int32 `json:"localPort,omitempty"`

	// image overrides the default nginx container image the gateway runs.
	// +optional
	Image *ImageSpec `json:"image,omitempty"`

	// resources sizes the gateway's nginx container. Defaults to requests of
	// 50m CPU and 64Mi memory with a 256Mi memory limit: proxying one
	// platform's traffic is small and steady. A quantity you set wins; one
	// you leave unset keeps the default. A CPU limit is allowed, and the
	// operator sets none: a burst of console traffic is never throttled.
	// Changing it replaces the gateway's pod, which ends a running
	// port-forward; run the command again.
	// +optional
	Resources *ComponentResources `json:"resources,omitempty"`
}

// CertManagerIssuerRef identifies a cert-manager issuer.
type CertManagerIssuerRef struct {
	// name of the Issuer or ClusterIssuer.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// kind of the issuer resource.
	// +kubebuilder:default="Issuer"
	// +kubebuilder:validation:Enum=Issuer;ClusterIssuer
	// +optional
	Kind string `json:"kind,omitempty"`
}

// IdentitySpec tunes the bundled identity server. The operator deploys and
// fully provisions Keycloak on every install -- realm, OIDC client, and the
// first admin user are generated declaratively (credentials land in
// Kubernetes Secrets) -- so sign-in works with no external identity setup.
// These fields only adjust that provisioning; none are required.
type IdentitySpec struct {
	// image overrides the default Keycloak container image.
	// +optional
	Image *ImageSpec `json:"image,omitempty"`

	// realm is the Keycloak realm name that holds Planton's users and the
	// console's OIDC client.
	// +kubebuilder:default="planton"
	// +optional
	Realm string `json:"realm,omitempty"`

	// adminEmail is the GitOps override for the first admin: when set, a user
	// with this email is seeded into the realm, their generated one-time
	// password lands in the {crName}-identity-admin-user Secret, and first
	// sign-in forces a password change and asks for their name. When unset
	// (the default), NO user is seeded (there is deliberately no generic
	// pre-baked admin identity): the first person to open the console is
	// asked for THEIR email plus a setup code from the
	// {crName}-identity-setup-code Secret -- proof of cluster access -- and
	// the admin account is created from that, with admin privileges pinned to
	// the created account rather than to an email string.
	// +optional
	AdminEmail string `json:"adminEmail,omitempty"`

	// resources sizes the identity server's container and the one-time
	// recovery Job that runs the same image. Defaults to requests of 250m CPU
	// and 512Mi memory with a 1536Mi memory limit: a JVM plus the first-boot
	// realm import dies confusingly under less. A quantity you set wins; one
	// you leave unset keeps the default. A CPU limit is allowed, and the
	// operator sets none: the import is never throttled. Changing it
	// restarts the identity server -- one pod at a time, because two servers
	// importing one realm conflict -- so sign-in is unavailable until it is
	// back.
	// +optional
	Resources *ComponentResources `json:"resources,omitempty"`
}

// BootstrapSpec configures the config-driven first-boot seeds. The seeded
// records are created idempotently by the control plane on startup, keyed on
// their identity, so re-applying or editing the spec reconciles rather than
// duplicates.
type BootstrapSpec struct {
	// organization is the default organization every declared admin owns.
	// +optional
	Organization *BootstrapOrganizationSpec `json:"organization,omitempty"`

	// environment is the starter environment seeded inside the organization.
	// +optional
	Environment *BootstrapEnvironmentSpec `json:"environment,omitempty"`

	// admins are the emails granted organization ownership AND the install's
	// platform-operator role -- at boot when their account already exists, or
	// the moment they first sign in. Editing this list takes effect on the
	// next control-plane restart (declarative, never fire-once). Defaults to
	// [spec.identity.adminEmail] when that field is set.
	// +optional
	Admins []string `json:"admins,omitempty"`

	// secretBackend declares the organization's default secret backend,
	// seeded create-once at boot (a choice made later in the console is never
	// overwritten). Both declarable kinds are credential-free by construction:
	// "platform" stores secrets in the bundled vault (incompatible with
	// spec.vault.enabled: false); "awsSecretsManager" stores secrets in AWS
	// Secrets Manager, reached with the control plane pod's own cloud
	// identity (workload identity via
	// spec.controlPlane.serviceAccountAnnotations, instance profiles, or env
	// credentials) -- no key is ever typed or stored. Unset, the organization
	// gets the default the platform can serve: the bundled vault when it
	// runs, otherwise the platform's own database under its secrets key.
	// Every organization has one from its first moment: a state backend
	// records its encryption key there.
	// +optional
	SecretBackend *BootstrapSecretBackendSpec `json:"secretBackend,omitempty"`
}

// BootstrapSecretBackendSpec declares the seeded default secret backend.
//
// The rule uses size(...) > 0 rather than comparing against an empty
// single-quoted string literal: gofmt (Go 1.26+) rewrites two adjacent single
// quotes in comments into one typographic quote, which would silently corrupt
// the CEL expression.
// +kubebuilder:validation:XValidation:rule="self.type != 'awsSecretsManager' || (has(self.awsSecretsManager) && size(self.awsSecretsManager.region) > 0)",message="awsSecretsManager.region is required when type is awsSecretsManager"
type BootstrapSecretBackendSpec struct {
	// type selects the backend kind: "platform" (the bundled vault) or
	// "awsSecretsManager" (ambient-authenticated AWS Secrets Manager).
	// +kubebuilder:validation:Enum=platform;awsSecretsManager
	Type string `json:"type"`

	// awsSecretsManager configures the awsSecretsManager type.
	// +optional
	AwsSecretsManager *BootstrapAwsSecretsManagerSpec `json:"awsSecretsManager,omitempty"`
}

// BootstrapAwsSecretsManagerSpec configures the ambient AWS Secrets Manager
// default backend: where secrets live. Addressing, never credentials -- the
// control plane reaches Secrets Manager with its own runtime identity, and
// values are stored provider-native under AWS's own encryption at rest.
type BootstrapAwsSecretsManagerSpec struct {
	// region is the AWS region secrets are stored in (e.g. "ap-south-1").
	Region string `json:"region"`
}

// BootstrapOrganizationSpec names the seeded default organization.
type BootstrapOrganizationSpec struct {
	// slug is the organization's URL-safe identifier (also its id).
	// +kubebuilder:default="default"
	// +optional
	Slug string `json:"slug,omitempty"`

	// name is the organization's display name. Defaults to the slug.
	// +optional
	Name string `json:"name,omitempty"`
}

// BootstrapEnvironmentSpec names the seeded starter environment.
type BootstrapEnvironmentSpec struct {
	// slug is the environment's URL-safe identifier within the organization.
	// +kubebuilder:default="default"
	// +optional
	Slug string `json:"slug,omitempty"`

	// name is the environment's display name. Defaults to the slug.
	// +optional
	Name string `json:"name,omitempty"`
}

// ComponentsSpec toggles optional platform capabilities.
//
// The minimal footprint runs the essential core -- the data services, the
// policy engine, the identity server, the control plane, the console -- and
// serves the resource graph from the built-in Postgres provider. Each entry
// here is an opt-in upgrade to a heavier dedicated backend, off by default.
type ComponentsSpec struct {
	// graph configures Neo4j for relationship graph queries.
	// Disabled by default.
	// +optional
	Graph *Neo4jSpec `json:"graph,omitempty"`
}

// OpenBAOSpec configures the bundled secrets manager (OpenBAO). The vault
// keeps its data in the platform's PostgreSQL -- no volume of its own, so the
// database backup carries every secret with the records -- and the operator
// initializes it exactly one way: it calls /sys/init, writes the keys and the
// root token into the init Secret (initSecretName, or its own), unseals it
// with the shares (built-in seal) or lets the seal open it (autoUnseal), and
// sets up how the platform signs in: the operator through the vault's
// Kubernetes auth method as its own ServiceAccount, the control plane with a
// token the operator mints for it, keeps alive, and issues again after a
// restore. Nothing running signs in with the root token; it is the break-glass.
//
// A disabled vault takes nothing: a seal, a Secret name, or an identity on
// spec.vault.enabled: false is a contradiction the definition refuses.
// +kubebuilder:validation:XValidation:rule="!has(self.enabled) || self.enabled || (!has(self.autoUnseal) && (!has(self.initSecretName) || size(self.initSecretName) == 0) && (!has(self.serviceAccountAnnotations) || size(self.serviceAccountAnnotations) == 0))",message="vault.enabled: false opts out of the bundled secrets manager; remove autoUnseal, initSecretName, and serviceAccountAnnotations, or re-enable the vault"
type OpenBAOSpec struct {
	// enabled controls whether the bundled secrets manager is deployed.
	// Default true. Opting OUT is the deliberate act: the platform then keeps
	// its secrets in its own database, envelope-encrypted under a secrets key
	// the operator mints into a Secret (spec.controlPlane.secretsKeySecretName
	// names one you own), and keyless connections are not offered -- their
	// signing key lives in the vault. Turning it on or off on a running
	// platform strands the secrets stored on the side it leaves.
	// +kubebuilder:default=true
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// autoUnseal delegates the vault's master-key protection to a key in
	// the adopter's cloud (or a central OpenBao/Vault's transit engine), so
	// the vault unseals itself on every start -- including the start after a
	// restore, on a cluster that has never seen it. Unset, the vault uses the
	// built-in key shares and the operator unseals it with the shares it
	// wrote to the init Secret; a restore then needs that Secret present.
	// Exactly one seal arm is set, and its key and grants must exist BEFORE
	// the platform: the seal is checked at server start, not at init, so a
	// missing key or role crash-loops the vault before anything else can
	// happen.
	// +optional
	AutoUnseal *OpenBAOAutoUnsealSpec `json:"autoUnseal,omitempty"`

	// initSecretName names a Secret the ADOPTER owns, in the platform's
	// namespace, where the operator writes the vault's keys at
	// initialization: the unseal keys (recovery keys under autoUnseal) and
	// the root token. The operator creates it WITHOUT an owner reference and
	// never deletes it, so deleting the PlantonPlatform leaves it standing --
	// deleting the namespace does not, and a namespace the declaring resource
	// owns goes with that resource. On a restore the operator reads the
	// shares from it to unseal a built-in-seal vault, and under any seal it
	// is the vault's break-glass. It is the one object a lost cluster takes
	// with it that no archive brings back -- keep a copy outside the
	// cluster. Empty means the operator keeps the keys in a Secret it owns
	// ({platform}-openbao-init), deleted with the platform.
	// +optional
	InitSecretName string `json:"initSecretName,omitempty"`

	// serviceAccountAnnotations go on the ServiceAccount the vault's pods run
	// as (the operator names it "{platform}-openbao"). This is where a
	// keyless seal identity binds: EKS "eks.amazonaws.com/role-arn" for an
	// AWS KMS seal, AKS "azure.workload.identity/client-id" for a Key Vault
	// seal, GKE "iam.gke.io/gcp-service-account" for a Cloud KMS seal. The
	// identity only reaches the seal key; the runner's, the control plane's,
	// and the database backup's identities are their own.
	// +optional
	ServiceAccountAnnotations map[string]string `json:"serviceAccountAnnotations,omitempty"`

	// resources sizes the vault's container. Defaults to requests of 50m CPU
	// and 128Mi memory with a 512Mi memory limit: a single-tenant vault
	// serving one control plane is small and steady (~35Mi resident live). A
	// quantity you set wins; one you leave unset keeps the default. A CPU
	// limit is allowed, and the operator sets none. Changing it restarts the
	// vault, which comes back sealed; the operator unseals it again (from
	// the init Secret's shares, or the seal opens it), and secrets are
	// unavailable for the moments in between.
	// +optional
	Resources *ComponentResources `json:"resources,omitempty"`
}

// OpenBAOAutoUnsealSpec is the vault's seal: exactly one arm. Credentials
// follow the platform's discipline for every cloud credential -- keyless
// through the vault's ServiceAccount identity where the cloud allows, and
// otherwise a Secret the declaration names, never a value in the resource.
// The named Secret is keyed by the environment variable the seal wrapper
// reads, so the operator hands every key to the vault's process as the
// variable of the same name; nothing credential-bearing enters the vault's
// configuration.
// +kubebuilder:validation:XValidation:rule="[has(self.awsKms), has(self.gcpKms), has(self.azureKeyVault), has(self.transit)].filter(x, x).size() == 1",message="autoUnseal names exactly one seal: awsKms, gcpKms, azureKeyVault, or transit"
type OpenBAOAutoUnsealSpec struct {
	// +optional
	AwsKms *OpenBAOAwsKmsSealSpec `json:"awsKms,omitempty"`
	// +optional
	GcpKms *OpenBAOGcpKmsSealSpec `json:"gcpKms,omitempty"`
	// +optional
	AzureKeyVault *OpenBAOAzureKeyVaultSealSpec `json:"azureKeyVault,omitempty"`
	// +optional
	Transit *OpenBAOTransitSealSpec `json:"transit,omitempty"`
}

// OpenBAOAwsKmsSealSpec: an AWS KMS key. Natural on EKS with IRSA on the
// vault's ServiceAccount; static keys are the fallback.
type OpenBAOAwsKmsSealSpec struct {
	// region of the KMS key.
	// +kubebuilder:validation:MinLength=1
	Region string `json:"region"`

	// kmsKeyId is the key id, alias, or full ARN of a SYMMETRIC
	// encrypt/decrypt key.
	// +kubebuilder:validation:MinLength=1
	KmsKeyID string `json:"kmsKeyId"`

	// accessKeyId is the public half of a static key pair -- an identifier,
	// not a credential. Set only with credentialsSecretName; empty means the
	// vault's pods inherit an IAM role (IRSA, EKS Pod Identity, an instance
	// profile), the preferred posture.
	// +optional
	AccessKeyID string `json:"accessKeyId,omitempty"`

	// credentialsSecretName names a Secret in the platform's namespace with
	// key AWS_SECRET_ACCESS_KEY, the secret half of the static key pair.
	// Empty means keyless.
	// +optional
	CredentialsSecretName string `json:"credentialsSecretName,omitempty"`
}

// OpenBAOGcpKmsSealSpec: a Google Cloud KMS key. Keyless by construction --
// the vault's ServiceAccount carries the identity through GKE Workload
// Identity (serviceAccountAnnotations), or the node's ambient credentials
// apply. The identity needs TWO roles on the key: cryptoKeyEncrypterDecrypter
// to wrap on init and unwrap on every unseal, AND cloudkms.viewer for the
// key-existence check the server makes when it configures the seal at start;
// with only the first, the pod crash-loops on "Permission
// 'cloudkms.cryptoKeys.get' denied" and init never opens.
type OpenBAOGcpKmsSealSpec struct {
	// project that holds the key ring.
	// +kubebuilder:validation:MinLength=1
	Project string `json:"project"`

	// region of the key ring ("global", "us-central1", ...).
	// +kubebuilder:validation:MinLength=1
	Region string `json:"region"`

	// keyRing is the key ring's name.
	// +kubebuilder:validation:MinLength=1
	KeyRing string `json:"keyRing"`

	// cryptoKey is the symmetric encrypt/decrypt key that wraps the master
	// key.
	// +kubebuilder:validation:MinLength=1
	CryptoKey string `json:"cryptoKey"`
}

// OpenBAOAzureKeyVaultSealSpec: a key in an Azure Key Vault. Natural on AKS
// with Workload Identity or a managed identity on the vault's
// ServiceAccount; a service principal is the fallback.
type OpenBAOAzureKeyVaultSealSpec struct {
	// vaultName is the Key Vault (the vault, not the key).
	// +kubebuilder:validation:MinLength=1
	VaultName string `json:"vaultName"`

	// keyName is the key inside the vault.
	// +kubebuilder:validation:MinLength=1
	KeyName string `json:"keyName"`

	// tenantId is the Entra (Azure AD) tenant.
	// +kubebuilder:validation:MinLength=1
	TenantID string `json:"tenantId"`

	// clientId is a service principal's client id -- an identifier, not a
	// credential. Set only with credentialsSecretName; empty means the
	// vault's pods carry an Azure identity, the preferred posture.
	// +optional
	ClientID string `json:"clientId,omitempty"`

	// credentialsSecretName names a Secret in the platform's namespace with
	// key AZURE_CLIENT_SECRET, the service principal's secret. Empty means
	// keyless.
	// +optional
	CredentialsSecretName string `json:"credentialsSecretName,omitempty"`
}

// OpenBAOTransitSealSpec: the transit engine of a central OpenBao or Vault.
// The vault depends on the central instance being reachable and unsealed at
// every start; the engine must exist before this platform (the key may be
// born on the first encrypt), or the pod crash-loops on "Error configuring
// seal".
type OpenBAOTransitSealSpec struct {
	// address of the central instance ("https://bao.example.com:8200").
	// +kubebuilder:validation:MinLength=1
	Address string `json:"address"`

	// keyName is the transit key that wraps the master key.
	// +kubebuilder:validation:MinLength=1
	KeyName string `json:"keyName"`

	// mountPath is the transit engine's mount on the central instance.
	// +kubebuilder:default="transit/"
	// +optional
	MountPath string `json:"mountPath,omitempty"`

	// credentialsSecretName names a Secret in the platform's namespace with
	// key VAULT_TOKEN, a token authorized to encrypt and decrypt on the
	// transit key. Empty means the central instance is reached without one.
	// +optional
	CredentialsSecretName string `json:"credentialsSecretName,omitempty"`
}

// Neo4jSpec configures the Neo4j graph database deployment.
type Neo4jSpec struct {
	// enabled controls whether Neo4j is deployed.
	// +kubebuilder:default=false
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// storageSize is the persistent volume size for Neo4j data. Defaults to
	// spec.storage.size, then 10Gi.
	// +optional
	StorageSize resource.Quantity `json:"storageSize,omitempty"`

	// storageClassName pins the Neo4j data volume to a StorageClass.
	// Defaults to spec.storage.storageClassName, then the cluster default.
	// +optional
	StorageClassName string `json:"storageClassName,omitempty"`

	// resources sizes Neo4j's container. Defaults to requests of 1000m CPU
	// and 2Gi memory with a 2Gi memory limit, the chart's own size. Neo4j's
	// chart refuses requests under 500m CPU or 2Gi memory, and the operator
	// refuses them first, in its own words. A quantity you set wins; one you
	// leave unset keeps the default. A CPU limit is allowed, and the
	// operator sets none. Changing it restarts Neo4j, and graph queries fail
	// until it is back.
	// +optional
	Resources *ComponentResources `json:"resources,omitempty"`
}

// TemporalSpec sizes Temporal's four server services, each its own Deployment
// with its own load: history holds every running workflow's state and its
// caches, matching dispatches tasks, the frontend answers the control plane
// and the runner, and the worker runs Temporal's own system workflows. The
// web UI, the admin tools, and the one-shot schema Jobs keep one small fixed
// size: none of them carries the platform's load.
type TemporalSpec struct {
	// frontend defaults to requests of 50m CPU and 128Mi memory with a 512Mi
	// memory limit (~90Mi resident live).
	// +optional
	Frontend *TemporalServiceSpec `json:"frontend,omitempty"`

	// history defaults to requests of 100m CPU and 256Mi memory with a 1Gi
	// memory limit (~375Mi resident live): it holds the mutable state of
	// every running workflow, and its caches grow with them.
	// +optional
	History *TemporalServiceSpec `json:"history,omitempty"`

	// matching defaults to requests of 50m CPU and 128Mi memory with a 512Mi
	// memory limit (~145Mi resident live).
	// +optional
	Matching *TemporalServiceSpec `json:"matching,omitempty"`

	// worker defaults to requests of 50m CPU and 128Mi memory with a 512Mi
	// memory limit (~60Mi resident live).
	// +optional
	Worker *TemporalServiceSpec `json:"worker,omitempty"`
}

// TemporalServiceSpec sizes one Temporal service.
type TemporalServiceSpec struct {
	// resources sizes the service's container; its default is named on the
	// service. A quantity you set wins; one you leave unset keeps the
	// default. A CPU limit is allowed, and the operator sets none: a
	// workflow burst is never throttled. Changing it rolls that service's
	// pods; workflows pause while it restarts and resume where they were.
	// +optional
	Resources *ComponentResources `json:"resources,omitempty"`
}

// OpenFGASpec sizes the policy engine.
type OpenFGASpec struct {
	// resources sizes the OpenFGA server's container. Defaults to requests
	// of 50m CPU and 64Mi memory with a 256Mi memory limit: a Go server
	// answering one control plane's checks is small and steady (~30Mi
	// resident live). A quantity you set wins; one you leave unset keeps the
	// default. A CPU limit is allowed, and the operator sets none: a burst
	// of checks is never throttled. Changing it rolls the server, a new pod
	// ready before the old one stops.
	// +optional
	Resources *ComponentResources `json:"resources,omitempty"`
}

// PlantonPlatformStatus defines the observed state of a PlantonPlatform deployment.
type PlantonPlatformStatus struct {
	// phase is the high-level lifecycle phase of the entire deployment.
	// +optional
	Phase PlantonPhase `json:"phase,omitempty"`

	// version is the currently deployed Planton platform version.
	// +optional
	Version string `json:"version,omitempty"`

	// consoleUrl is the URL the web console is reachable at once ingress is
	// configured and admitted. The platform tells you your URL -- with an
	// auto-derived hostname this is where the derived address is published.
	// +optional
	ConsoleURL string `json:"consoleUrl,omitempty"`

	// reachability is what the operator concluded about whether the public
	// internet reaches the front door: "public" or "private", never "auto".
	// Published beside consoleUrl by the component that owns the door, so a
	// person who left spec.ingress.reachability at its default reads the
	// answer next to the address it is an answer about. Every internet-facing
	// posture the control plane advertises (the keyless identity issuer,
	// GitHub webhook delivery) derives from this one word.
	// +optional
	Reachability IngressReachability `json:"reachability,omitempty"`

	// license echoes how the license key is delivered to the control plane
	// (Community, InlineKey, or SecretRef) -- configuration echo like
	// version, feeding the kubectl column. Whether the key VERIFIES and
	// what it grants is the control plane's own answer, served by its
	// entitlements advertisement, never guessed here.
	// +optional
	License string `json:"license,omitempty"`

	// email echoes which provider arm spec.email declares (NotConfigured,
	// SMTP, or Resend) -- configuration echo like license, feeding the
	// kubectl column. Whether the relay ACCEPTS mail is the control plane's
	// own answer, checked on demand from its settings page, never guessed
	// here: the operator has no channel to the relay and must not probe it.
	// +optional
	Email string `json:"email,omitempty"`

	// github echoes the declared GitHub hosts and which carry an install App,
	// e.g. "github.example.com (App), github.com" -- configuration echo like
	// email, feeding the kubectl column. NotConfigured when spec.github is
	// absent. Whether GitHub accepts the App's credentials is the control
	// plane's answer at connection time, never guessed here.
	// +optional
	Github string `json:"github,omitempty"`

	// operatorVersion is the release of the operator reconciling this
	// platform (vX.Y.Z; a development build reports 0.0.0-dev) --
	// configuration echo like version, so anyone reading the platform,
	// including its own console, sees which operator runs it beside the
	// oldest one the declared release needs (requiredOperatorVersion).
	// +optional
	OperatorVersion string `json:"operatorVersion,omitempty"`

	// requiredOperatorVersion is the oldest operator release the declared
	// platform release says it needs, as its published image declares it;
	// empty when the release declares nothing or the registry could not be
	// read. When it names a release newer than the running operator, the
	// VersionSupported condition says so and nothing is rendered.
	// +optional
	RequiredOperatorVersion string `json:"requiredOperatorVersion,omitempty"`

	// backup is what the operator knows about the platform database's
	// backup (see BackupStatus): the one-word state the Backup column prints,
	// the server name a recovery copies, the recoverability point, and the
	// last base backup. Read from the database operator's own conditions.
	// +optional
	Backup *BackupStatus `json:"backup,omitempty"`

	// components reports the status of each individual component.
	// +optional
	Components ComponentStatuses `json:"components,omitempty"`

	// conditions represent the latest available observations of the deployment's state.
	// Condition types: Ready (all enabled components healthy), VersionSupported
	// (spec.version names a release this operator runs), ResourcesValid (every
	// component's sizing can be run), and BackupHealthy.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// ComponentStatuses holds the status of every managed component.
type ComponentStatuses struct {
	// +optional
	PostgreSQL *ComponentStatus `json:"postgresql,omitempty"`
	// +optional
	Redis *ComponentStatus `json:"redis,omitempty"`
	// +optional
	OpenFGA *ComponentStatus `json:"openFGA,omitempty"`
	// +optional
	Temporal *ComponentStatus `json:"temporal,omitempty"`
	// +optional
	OpenBAO *ComponentStatus `json:"openBao,omitempty"`
	// +optional
	Neo4j *ComponentStatus `json:"neo4j,omitempty"`
	// +optional
	ControlPlane *ComponentStatus `json:"controlPlane,omitempty"`
	// +optional
	Console *ComponentStatus `json:"console,omitempty"`
	// +optional
	Ingress *ComponentStatus `json:"ingress,omitempty"`
	// +optional
	Gateway *ComponentStatus `json:"gateway,omitempty"`
	// +optional
	Identity *ComponentStatus `json:"identity,omitempty"`
	// +optional
	Runner *ComponentStatus `json:"runner,omitempty"`
	// +optional
	Tekton *ComponentStatus `json:"tekton,omitempty"`
}

// ComponentStatus describes the observed state of an individual component:
// its phase, the one-word reason behind it, the object the reason is about,
// and the sentence a person acts on. A component that is stuck never says
// only "waiting" -- the reason and message name what is wrong and what to do.
type ComponentStatus struct {
	// phase is the lifecycle phase of this component.
	Phase ComponentPhase `json:"phase"`

	// reason is the one-word, machine-readable cause behind the phase (for
	// example ImagePullFailed, CrashLooping, VolumeUnprovisionable, Healthy).
	// Each reason has a row in the troubleshooting reference.
	// +optional
	Reason ComponentReason `json:"reason,omitempty"`

	// object names the Kubernetes object the reason is about -- the Pod whose
	// image cannot be pulled, the PersistentVolumeClaim that will not
	// provision -- so `kubectl describe` on it is the next step. Absent when
	// the reason is about the component as a whole.
	// +optional
	Object *ComponentObjectReference `json:"object,omitempty"`

	// message provides human-readable detail about the component's current
	// state: what was observed, what it most likely means, and the exact
	// next step.
	// +optional
	Message string `json:"message,omitempty"`

	// lastTransitionTime is when the phase, reason, or object last changed.
	// It does not move while the same condition persists.
	// +optional
	LastTransitionTime metav1.Time `json:"lastTransitionTime,omitempty"`

	// sizing is what each of this component's sized workloads runs with: the
	// operator's defaults merged with the resources field, one entry per
	// field. A field an older definition does not know is dropped at apply
	// without a word and never shows here, so this is where a size that did
	// not take is seen.
	// +optional
	Sizing []ComponentSizingStatus `json:"sizing,omitempty"`
}

// ComponentSizingStatus is the effective sizing of one workload.
type ComponentSizingStatus struct {
	// path is the spec field that sizes the workload.
	Path string `json:"path"`

	// requests in effect.
	// +optional
	Requests corev1.ResourceList `json:"requests,omitempty"`

	// limits in effect.
	// +optional
	Limits corev1.ResourceList `json:"limits,omitempty"`
}

// ComponentObjectReference names one Kubernetes object in the platform's own
// namespace (or a sub-operator's) by kind and name. A deliberately small
// shape: the kind and name are what a person types after `kubectl describe`.
type ComponentObjectReference struct {
	// kind is the object's kind (Pod, PersistentVolumeClaim, Deployment, Job).
	Kind string `json:"kind"`

	// name is the object's name.
	Name string `json:"name"`

	// namespace is set only when the object lives outside the platform's own
	// namespace (a sub-operator's controller, for example).
	// +optional
	Namespace string `json:"namespace,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`,description="Deployment lifecycle phase"
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.status.version`,description="Deployed platform version"
// +kubebuilder:printcolumn:name="Operator",type=string,JSONPath=`.status.operatorVersion`,description="Release of the operator reconciling the platform",priority=1
// +kubebuilder:printcolumn:name="URL",type=string,JSONPath=`.status.consoleUrl`,description="Web console URL once ingress is admitted"
// +kubebuilder:printcolumn:name="Reachability",type=string,JSONPath=`.status.reachability`,description="Whether the public internet reaches the front door, as the operator concluded"
// +kubebuilder:printcolumn:name="License",type=string,JSONPath=`.status.license`,description="License delivery mode (Community when none configured)"
// +kubebuilder:printcolumn:name="Email",type=string,JSONPath=`.status.email`,description="Email provider as declared (NotConfigured when spec.email is absent)"
// +kubebuilder:printcolumn:name="GitHub",type=string,JSONPath=`.status.github`,description="GitHub hosts as declared, with (App) where an install App is registered (NotConfigured when spec.github is absent)",priority=1
// +kubebuilder:printcolumn:name="Backup",type=string,JSONPath=`.status.backup.state`,description="Whether the platform's database is being saved: Healthy, Deploying, Failing, Unavailable, or NotConfigured"
// +kubebuilder:printcolumn:name="Message",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].message`,description="Why the platform is in its phase, in plain language"
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// PlantonPlatform is the Schema for deploying a complete Planton platform
// on any Kubernetes cluster. A single PlantonPlatform resource orchestrates
// the full stack: data layer, supporting services, and application layer.
type PlantonPlatform struct {
	metav1.TypeMeta `json:",inline"`

	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// +required
	Spec PlantonPlatformSpec `json:"spec"`

	// +optional
	Status PlantonPlatformStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// PlantonPlatformList contains a list of PlantonPlatform.
type PlantonPlatformList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []PlantonPlatform `json:"items"`
}

func init() {
	SchemeBuilder.Register(&PlantonPlatform{}, &PlantonPlatformList{})
}
