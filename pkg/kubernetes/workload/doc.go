// Package workload renders the one built-in Kubernetes object a workload kind
// applies (a Deployment, StatefulSet, DaemonSet, Job or CronJob, and flagd's
// Deployment) as Kubernetes JSON, the same way for every engine.
//
// One renderer, both engines. Render takes a resolved manifest and returns
// the Object; Object.Manifest is the whole object. Pulumi applies it as an
// apiextensions.CustomResource whose apiVersion and kind are the built-in
// type's, so its type token is the typed resource's
// (kubernetes:apps/v1:Deployment) and a stack created with the typed
// resource updates in place. For OpenTofu the proto-to-tfvars converter
// writes it into the tfvars as `workload_object` and the module applies it
// verbatim. Neither engine builds the object itself, so they cannot
// disagree; the kind registry's kubernetes_workload_object names the
// apiVersion and kind, and Render refuses to return any other.
//
// Envelope and exact. A workload's pod (WorkloadPod) and containers
// (WorkloadContainer) hold two kinds of field. The exact fields are
// Kubernetes' own PodSpec and Container fields, typed with the exact core/v1
// library (catalog/kubernetes/core_v1_api.proto): specprojection writes them
// in Kubernetes JSON, and they reach the object with no code here, so a field
// added to the protos is rendered the day it is added. The envelope is where
// Planton composes things, and is translated here:
//   - service_account (a reference) becomes serviceAccountName;
//   - image_pull_secrets (references) and image_registries (logins the module
//     turns into the <workload>-image-pull Secret) become imagePullSecrets;
//   - the app container (first, named "app" unless the spec names it) and the
//     sidecars become containers, and init_containers initContainers, each
//     with its image as repo[:tag][@digest];
//   - a container's ports keep their Kubernetes fields and drop the
//     Service-facing ones (appProtocol, servicePort);
//   - env becomes env and envFrom: the HOSTNAME (pod IP) and K8S_POD_ID (pod
//     name) variables first, then the variables and secrets in order, a
//     literal or remote secret read from the workload's env Secret
//     (EnvSecretName), whose name follows secret_delivery;
//   - a volume mount's source becomes a pod volume (one per name, the first
//     declaration winning), and pod.volumes are appended after them;
//   - pod.labels and pod.annotations land on the pod template, the workload's
//     own labels winning over a user label of the same key, so a user label
//     can never change what the selector matches.
//
// The kind's own fields (rollout strategy, claim templates, Job and CronJob
// fields) are rendered per kind in kinds.go; the restart policy is Always for
// the long-running kinds and the Job kinds' own field (Never unless set).
//
// Never spec.replicas. The object carries no replica count. The live size has
// one owner (the module, the kind's autoscaler, or an external one), and an
// apply must never move it when the module is not that owner: Pulumi adds the
// count with pkg/iac/pulumi/pulumimodule/provider/kubernetes/workloadreplicas,
// which ignores later changes when another controller owns it, and OpenTofu
// sizes the workload with a resource of its own beside the object.
//
// The objects a module creates beside the workload are named and filled here
// too (EnvSecretName, ImagePullSecretName, CollectLiteralEnvSecrets,
// EnvExternalSecretSpec, ImagePullSecretData, Labels, SelectorLabels), so both
// engines create the Secrets the pod reads under the names the pod reads.
//
// The package imports no IaC engine.
package workload
