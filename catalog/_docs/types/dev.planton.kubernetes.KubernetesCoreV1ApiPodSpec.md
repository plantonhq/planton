# KubernetesCoreV1ApiPodSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodSpec` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodSpec is a description of a pod.

Faithful to upstream core/v1 PodSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `volumes` | [`[]KubernetesCoreV1ApiVolume`](dev.planton.kubernetes.KubernetesCoreV1ApiVolume.md) |  |  |  |
| `initContainers` | [`[]KubernetesCoreV1ApiContainer`](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md) |  |  |  |
| `containers` | [`[]KubernetesCoreV1ApiContainer`](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md) | yes |  |  |
| `ephemeralContainers` | [`[]KubernetesCoreV1ApiEphemeralContainer`](dev.planton.kubernetes.KubernetesCoreV1ApiEphemeralContainer.md) |  |  |  |
| `restartPolicy` | `string` |  |  |  |
| `terminationGracePeriodSeconds` | `int64` |  |  |  |
| `activeDeadlineSeconds` | `int64` |  |  |  |
| `dnsPolicy` | `string` |  |  |  |
| `nodeSelector` | `map<string, string>` |  |  |  |
| `serviceAccountName` | `string \| valueFrom` |  |  | KubernetesServiceAccount (`status.outputs.service_account_name`) |
| `serviceAccount` | `string` |  |  |  |
| `automountServiceAccountToken` | `bool` |  |  |  |
| `nodeName` | `string` |  |  |  |
| `hostNetwork` | `bool` |  |  |  |
| `hostPID` | `bool` |  |  |  |
| `hostIPC` | `bool` |  |  |  |
| `shareProcessNamespace` | `bool` |  |  |  |
| `securityContext` | [`KubernetesCoreV1ApiPodSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) |  |  |  |
| `imagePullSecrets` | [`[]KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |
| `hostname` | `string` |  |  |  |
| `subdomain` | `string` |  |  |  |
| `affinity` | [`KubernetesCoreV1ApiAffinity`](dev.planton.kubernetes.KubernetesCoreV1ApiAffinity.md) |  |  |  |
| `schedulerName` | `string` |  |  |  |
| `tolerations` | [`[]KubernetesCoreV1ApiToleration`](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) |  |  |  |
| `hostAliases` | [`[]KubernetesCoreV1ApiHostAlias`](dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md) |  |  |  |
| `priorityClassName` | `string \| valueFrom` |  |  | KubernetesPriorityClass (`status.outputs.priority_class_name`) |
| `priority` | `int32` |  |  |  |
| `dnsConfig` | [`KubernetesCoreV1ApiPodDNSConfig`](dev.planton.kubernetes.KubernetesCoreV1ApiPodDNSConfig.md) |  |  |  |
| `readinessGates` | [`[]KubernetesCoreV1ApiPodReadinessGate`](dev.planton.kubernetes.KubernetesCoreV1ApiPodReadinessGate.md) |  |  |  |
| `runtimeClassName` | `string` |  |  |  |
| `enableServiceLinks` | `bool` |  |  |  |
| `preemptionPolicy` | `string` |  |  |  |
| `overhead` | `map<string, string>` |  |  |  |
| `topologySpreadConstraints` | [`[]KubernetesCoreV1ApiTopologySpreadConstraint`](dev.planton.kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint.md) |  |  |  |
| `setHostnameAsFQDN` | `bool` |  |  |  |
| `os` | [`KubernetesCoreV1ApiPodOS`](dev.planton.kubernetes.KubernetesCoreV1ApiPodOS.md) |  |  |  |
| `hostUsers` | `bool` |  |  |  |
| `schedulingGates` | [`[]KubernetesCoreV1ApiPodSchedulingGate`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSchedulingGate.md) |  |  |  |
| `resourceClaims` | [`[]KubernetesCoreV1ApiPodResourceClaim`](dev.planton.kubernetes.KubernetesCoreV1ApiPodResourceClaim.md) |  |  |  |
| `resources` | [`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `hostnameOverride` | `string` |  |  |  |
| `schedulingGroup` | [`KubernetesCoreV1ApiPodSchedulingGroup`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSchedulingGroup.md) |  |  |  |
| `evictionResponders` | [`[]KubernetesCoreV1ApiEvictionResponder`](dev.planton.kubernetes.KubernetesCoreV1ApiEvictionResponder.md) |  |  |  |

## Field Details

### volumes

[`[]KubernetesCoreV1ApiVolume`](dev.planton.kubernetes.KubernetesCoreV1ApiVolume.md)

List of volumes that can be mounted by containers belonging to the pod.
More info: https://kubernetes.io/docs/concepts/storage/volumes

Its fields are described once, on the [[]KubernetesCoreV1ApiVolume](dev.planton.kubernetes.KubernetesCoreV1ApiVolume.md) page.

- rule: Set at most one of awsElasticBlockStore, azureDisk, azureFile, cephfs, cinder, configMap, csi, downwardAPI, emptyDir, ephemeral, fc, flexVolume, flocker, gcePersistentDisk, gitRepo, glusterfs, hostPath, image, iscsi, nfs, persistentVolumeClaim, photonPersistentDisk, portworxVolume, projected, quobyte, rbd, scaleIO, secret, storageos, vsphereVolume

### initContainers

[`[]KubernetesCoreV1ApiContainer`](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md)

List of initialization containers belonging to the pod. Init containers are
executed in order prior to containers being started. If any init container
fails, the pod is considered to have failed and is handled according to its
restartPolicy. The name for an init container or normal container must be
unique among all containers. Init containers may not have Lifecycle
actions, Readiness probes, Liveness probes, or Startup probes. The
resourceRequirements of an init container are taken into account during
scheduling by finding the highest request/limit for each resource type, and
then using the max of that value or the sum of the normal containers.
Limits are applied to init containers in a similar fashion. Init containers
cannot currently be added or removed. Cannot be updated. More info:
https://kubernetes.io/docs/concepts/workloads/pods/init-containers/

Its fields are described once, on the [[]KubernetesCoreV1ApiContainer](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md) page.

### containers

[`[]KubernetesCoreV1ApiContainer`](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md) · required

List of containers belonging to the pod. Containers cannot currently be
added or removed. There must be at least one container in a Pod. Cannot be
updated.

Its fields are described once, on the [[]KubernetesCoreV1ApiContainer](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md) page.

- rule: {"repeated":{"minItems":"1"}}

### ephemeralContainers

[`[]KubernetesCoreV1ApiEphemeralContainer`](dev.planton.kubernetes.KubernetesCoreV1ApiEphemeralContainer.md)

List of ephemeral containers run in this pod. Ephemeral containers may be
run in an existing pod to perform user-initiated actions such as debugging.
This list cannot be specified when creating a pod, and it cannot be
modified by updating the pod spec. In order to add an ephemeral container
to an existing pod, use the pod's ephemeralcontainers subresource.

Its fields are described once, on the [[]KubernetesCoreV1ApiEphemeralContainer](dev.planton.kubernetes.KubernetesCoreV1ApiEphemeralContainer.md) page.

### restartPolicy

`string` · optional (explicit presence)

Restart policy for all containers within the pod. One of Always, OnFailure,
Never. In some contexts, only a subset of those values may be permitted.
Default to Always. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#restart-policy

- rule: {"string":{"in":["Always","OnFailure","Never"]}}

### terminationGracePeriodSeconds

`int64` · optional (explicit presence)

Optional duration in seconds the pod needs to terminate gracefully. May be
decreased in delete request. Value must be non-negative integer. The value
zero indicates stop immediately via the kill signal (no opportunity to shut
down). If this value is nil, the default grace period will be used instead.
The grace period is the duration in seconds after the processes running in
the pod are sent a termination signal and the time when the processes are
forcibly halted with a kill signal. Set this value longer than the expected
cleanup time for your process. Defaults to 30 seconds.

### activeDeadlineSeconds

`int64` · optional (explicit presence)

Optional duration in seconds the pod may be active on the node relative to
StartTime before the system will actively try to mark it failed and kill
associated containers. Value must be a positive integer.

### dnsPolicy

`string` · optional (explicit presence)

Set DNS policy for the pod. Defaults to "ClusterFirst". Valid values are
'ClusterFirstWithHostNet', 'ClusterFirst', 'Default' or 'None'. DNS
parameters given in DNSConfig will be merged with the policy selected with
DNSPolicy. To have DNS options set along with hostNetwork, you have to
specify DNS policy explicitly to 'ClusterFirstWithHostNet'.

- rule: {"string":{"in":["ClusterFirstWithHostNet","ClusterFirst","Default","None"]}}

### nodeSelector

`map<string, string>`

`nodeSelector` is a selector which must be true for the pod to fit on a
node. Selector which must match a node's labels for the pod to be scheduled
on that node. More info:
https://kubernetes.io/docs/concepts/configuration/assign-pod-node/

### serviceAccountName

`string | valueFrom`

`serviceAccountName` is the name of the ServiceAccount to use to run this
pod. More info:
https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/

Defaults to a KubernetesServiceAccount reference (its service_account_name
output); pass the literal name with `value:` for one Planton does not
manage.

- references: KubernetesServiceAccount (`status.outputs.service_account_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}}

### serviceAccount

`string`

`serviceAccount` is a deprecated alias for ServiceAccountName. Deprecated:
Use serviceAccountName instead.

### automountServiceAccountToken

`bool` · optional (explicit presence)

`automountServiceAccountToken` indicates whether a service account token
should be automatically mounted.

### nodeName

`string`

`nodeName` indicates in which node this pod is scheduled. If empty, this
pod is a candidate for scheduling by the scheduler defined in
schedulerName. Once this field is set, the kubelet for this node becomes
responsible for the lifecycle of this pod. This field should not be used to
express a desire for the pod to be scheduled on a specific node.
https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/#nodename

### hostNetwork

`bool`

Host networking requested for this pod. Use the host's network namespace.
When using HostNetwork you should specify ports so the scheduler is aware.
When `hostNetwork` is true, specified `hostPort` fields in port definitions
must match `containerPort`, and unspecified `hostPort` fields in port
definitions are defaulted to match `containerPort`. Default to false.

### hostPID

`bool`

Use the host's pid namespace. Optional: Default to false.

### hostIPC

`bool`

Use the host's ipc namespace. Optional: Default to false.

### shareProcessNamespace

`bool` · optional (explicit presence)

Share a single process namespace between all of the containers in a pod.
When this is set containers will be able to view and signal processes from
other containers in the same pod, and the first process in each container
will not be assigned PID 1. HostPID and ShareProcessNamespace cannot both
be set. Optional: Default to false.

### securityContext

[`KubernetesCoreV1ApiPodSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md)

`securityContext` holds pod-level security attributes and common container
settings. Optional: Defaults to empty.  See type description for default
values of each field.

Its fields are described once, on the [KubernetesCoreV1ApiPodSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) page.

### imagePullSecrets

[`[]KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

`imagePullSecrets` is an optional list of references to secrets in the same
namespace to use for pulling any of the images used by this PodSpec. If
specified, these secrets will be passed to individual puller
implementations for them to use. More info:
https://kubernetes.io/docs/concepts/containers/images#specifying-imagepullsecrets-on-a-pod

Its fields are described once, on the [[]KubernetesCoreV1ApiLocalObjectReference](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

### hostname

`string`

Specifies the hostname of the Pod If not specified, the pod's hostname will
be set to a system-defined value.

### subdomain

`string`

If specified, the fully qualified Pod hostname will be
"<hostname>.<subdomain>.<pod namespace>.svc.<cluster domain>". If not
specified, the pod will not have a domainname at all.

### affinity

[`KubernetesCoreV1ApiAffinity`](dev.planton.kubernetes.KubernetesCoreV1ApiAffinity.md)

If specified, the pod's scheduling constraints.

Its fields are described once, on the [KubernetesCoreV1ApiAffinity](dev.planton.kubernetes.KubernetesCoreV1ApiAffinity.md) page.

### schedulerName

`string`

If specified, the pod will be dispatched by specified scheduler. If not
specified, the pod will be dispatched by default scheduler.

### tolerations

[`[]KubernetesCoreV1ApiToleration`](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md)

If specified, the pod's tolerations.

Its fields are described once, on the [[]KubernetesCoreV1ApiToleration](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) page.

- rule: A toleration with operator Exists matches any value, so it takes no value

### hostAliases

[`[]KubernetesCoreV1ApiHostAlias`](dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md)

`hostAliases` is an optional list of hosts and IPs that will be injected
into the pod's hosts file if specified.

Its fields are described once, on the [[]KubernetesCoreV1ApiHostAlias](dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md) page.

### priorityClassName

`string | valueFrom`

If specified, indicates the pod's priority. "system-node-critical" and
"system-cluster-critical" are two special keywords which indicate the
highest priorities with the former being the highest priority. Any other
name must be defined by creating a PriorityClass object with that name. If
not specified, the pod priority will be default or zero if there is no
default.

Defaults to a KubernetesPriorityClass reference (its priority_class_name
output); pass the literal name with `value:` for one Planton does not
manage.

- references: KubernetesPriorityClass (`status.outputs.priority_class_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesPriorityClass, name: <that resource's name>, fieldPath: status.outputs.priority_class_name}}

### priority

`int32` · optional (explicit presence)

The priority value. Various system components use this field to find the
priority of the pod. When Priority Admission Controller is enabled, it
prevents users from setting this field. The admission controller populates
this field from PriorityClassName. The higher the value, the higher the
priority.

### dnsConfig

[`KubernetesCoreV1ApiPodDNSConfig`](dev.planton.kubernetes.KubernetesCoreV1ApiPodDNSConfig.md)

Specifies the DNS parameters of a pod. Parameters specified here will be
merged to the generated DNS configuration based on DNSPolicy.

Its fields are described once, on the [KubernetesCoreV1ApiPodDNSConfig](dev.planton.kubernetes.KubernetesCoreV1ApiPodDNSConfig.md) page.

### readinessGates

[`[]KubernetesCoreV1ApiPodReadinessGate`](dev.planton.kubernetes.KubernetesCoreV1ApiPodReadinessGate.md)

If specified, all readiness gates will be evaluated for pod readiness. A
pod is ready when all its containers are ready AND all conditions specified
in the readiness gates have status equal to "True" More info:
https://git.k8s.io/enhancements/keps/sig-network/580-pod-readiness-gates

Its fields are described once, on the [[]KubernetesCoreV1ApiPodReadinessGate](dev.planton.kubernetes.KubernetesCoreV1ApiPodReadinessGate.md) page.

### runtimeClassName

`string` · optional (explicit presence)

`runtimeClassName` refers to a RuntimeClass object in the node.k8s.io
group, which should be used to run this pod.  If no RuntimeClass resource
matches the named class, the pod will not be run. If unset or empty, the
"legacy" RuntimeClass will be used, which is an implicit class with an
empty definition that uses the default runtime handler. More info:
https://git.k8s.io/enhancements/keps/sig-node/585-runtime-class

### enableServiceLinks

`bool` · optional (explicit presence)

`enableServiceLinks` indicates whether information about services should be
injected into pod's environment variables, matching the syntax of Docker
links. Optional: Defaults to true.

### preemptionPolicy

`string` · optional (explicit presence)

`preemptionPolicy` is the Policy for preempting pods with lower priority.
One of Never, PreemptLowerPriority. When Priority Admission Controller is
enabled, it prevents users from setting this field. The admission
controller populates this field from PriorityClassName. Defaults to
PreemptLowerPriority if unset.

- rule: {"string":{"in":["PreemptLowerPriority","Never"]}}

### overhead

`map<string, string>`

`overhead` represents the resource overhead associated with running a pod
for a given RuntimeClass. This field will be autopopulated at admission
time by the RuntimeClass admission controller. If the RuntimeClass
admission controller is enabled, overhead must not be set in Pod create
requests. The RuntimeClass admission controller will reject Pod create
requests which have the overhead already set. If RuntimeClass is configured
and selected in the PodSpec, Overhead will be set to the value defined in
the corresponding RuntimeClass, otherwise it will remain unset and treated
as zero. More info:
https://git.k8s.io/enhancements/keps/sig-node/688-pod-overhead/README.md

- rule: {"map":{"values":{"string":{"pattern":"^(\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))(([KMGTPE]i)|[numkMGTPE]|([eE](\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))))?$"}}}}

### topologySpreadConstraints

[`[]KubernetesCoreV1ApiTopologySpreadConstraint`](dev.planton.kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint.md)

`topologySpreadConstraints` describes how a group of pods ought to spread
across topology domains. Scheduler will schedule pods in a way which abides
by the constraints. All topologySpreadConstraints are ANDed.

Its fields are described once, on the [[]KubernetesCoreV1ApiTopologySpreadConstraint](dev.planton.kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint.md) page.

### setHostnameAsFQDN

`bool` · optional (explicit presence)

If true the pod's hostname will be configured as the pod's FQDN, rather
than the leaf name (the default). In Linux containers, this means setting
the FQDN in the hostname field of the kernel (the nodename field of struct
utsname). In Windows containers, this means setting the registry value of
hostname for the registry key
HKEY_LOCAL_MACHINE\\SYSTEM\\CurrentControlSet\\Services\\Tcpip\\Parameters
to FQDN. If a pod does not have FQDN, this has no effect. Default to false.

### os

[`KubernetesCoreV1ApiPodOS`](dev.planton.kubernetes.KubernetesCoreV1ApiPodOS.md)

Specifies the OS of the containers in the pod. Some pod and container
fields are restricted if this is set.

If the OS field is set to linux, the following fields must be unset:
-securityContext.windowsOptions.

If the OS field is set to windows, following fields must be unset: -
spec.hostPID - spec.hostIPC - spec.hostUsers - spec.resources -
spec.securityContext.appArmorProfile - spec.securityContext.seLinuxOptions
- spec.securityContext.seccompProfile - spec.securityContext.fsGroup -
spec.securityContext.fsGroupChangePolicy - spec.securityContext.sysctls -
spec.shareProcessNamespace - spec.securityContext.runAsUser -
spec.securityContext.runAsGroup - spec.securityContext.supplementalGroups -
spec.securityContext.supplementalGroupsPolicy -
spec.containers[*].securityContext.appArmorProfile -
spec.containers[*].securityContext.seLinuxOptions -
spec.containers[*].securityContext.seccompProfile -
spec.containers[*].securityContext.capabilities -
spec.containers[*].securityContext.readOnlyRootFilesystem -
spec.containers[*].securityContext.privileged -
spec.containers[*].securityContext.allowPrivilegeEscalation -
spec.containers[*].securityContext.procMount -
spec.containers[*].securityContext.runAsUser -
spec.containers[*].securityContext.runAsGroup.

Its fields are described once, on the [KubernetesCoreV1ApiPodOS](dev.planton.kubernetes.KubernetesCoreV1ApiPodOS.md) page.

### hostUsers

`bool` · optional (explicit presence)

Use the host's user namespace. Optional: Default to true. If set to true or
not present, the pod will be run in the host user namespace, useful for
when the pod needs a feature only available to the host user namespace,
such as loading a kernel module with CAP_SYS_MODULE. When set to false, a
new userns is created for the pod. Setting false is useful for mitigating
container breakout vulnerabilities even allowing users to run their
containers as root without actually having root privileges on the host.

### schedulingGates

[`[]KubernetesCoreV1ApiPodSchedulingGate`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSchedulingGate.md)

`schedulingGates` is an opaque list of values that if specified will block
scheduling the pod. If schedulingGates is not empty, the pod will stay in
the SchedulingGated state and the scheduler will not attempt to schedule
the pod.

SchedulingGates can only be set at pod creation time, and be removed only
afterwards.

Its fields are described once, on the [[]KubernetesCoreV1ApiPodSchedulingGate](dev.planton.kubernetes.KubernetesCoreV1ApiPodSchedulingGate.md) page.

### resourceClaims

[`[]KubernetesCoreV1ApiPodResourceClaim`](dev.planton.kubernetes.KubernetesCoreV1ApiPodResourceClaim.md)

`resourceClaims` defines which ResourceClaims must be allocated and
reserved before the Pod is allowed to start. The resources will be made
available to those containers which consume them by name.

This is a stable field but requires that the DynamicResourceAllocation
feature gate is enabled.

This field is immutable.

Its fields are described once, on the [[]KubernetesCoreV1ApiPodResourceClaim](dev.planton.kubernetes.KubernetesCoreV1ApiPodResourceClaim.md) page.

### resources

[`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

`resources` is the total amount of CPU and Memory resources required by all
containers in the pod. It supports specifying Requests and Limits for
"cpu", "memory" and "hugepages-" resource names only. ResourceClaims are
not supported.

This field enables fine-grained control over resource allocation for the
entire pod, allowing resource sharing among containers in a pod.

This is an alpha field and requires enabling the PodLevelResources feature
gate.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### hostnameOverride

`string` · optional (explicit presence)

`hostnameOverride` specifies an explicit override for the pod's hostname as
perceived by the pod. This field only specifies the pod's hostname and does
not affect its DNS records. When this field is set to a non-empty string: -
It takes precedence over the values set in `hostname` and `subdomain`. -
The Pod's hostname will be set to this value. - `setHostnameAsFQDN` must be
nil or set to false. - `hostNetwork` must be set to false.

This field must be a valid DNS subdomain as defined in RFC 1123 and contain
at most 64 characters.

Requires the HostnameOverride feature gate on the cluster; a cluster
without it drops this field from the pod.

### schedulingGroup

[`KubernetesCoreV1ApiPodSchedulingGroup`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSchedulingGroup.md)

`schedulingGroup` provides a reference to the immediate scheduling runtime
grouping object that this Pod belongs to. This field is used by the
scheduler to identify the group and apply the correct group scheduling
policies. The association with a group also impacts other lifecycle aspects
of a Pod that are relevant in a wider context of scheduling like
preemption, resource attachment, etc. If not specified, the Pod is treated
as a single unit in all of these aspects. The group object referenced by
this field may not exist at the time the Pod is created. This field is
immutable, but a group object with the same name may be recreated with
different policies. Doing this during pod scheduling may result in the
placement not conforming to the expected policies.

Requires the GenericWorkload feature gate on the cluster; a cluster without
it drops this field from the pod.

Its fields are described once, on the [KubernetesCoreV1ApiPodSchedulingGroup](dev.planton.kubernetes.KubernetesCoreV1ApiPodSchedulingGroup.md) page.

### evictionResponders

[`[]KubernetesCoreV1ApiEvictionResponder`](dev.planton.kubernetes.KubernetesCoreV1ApiEvictionResponder.md)

evictionResponders reference responders that react to Evictions based on
EvictionRequests. Responders should observe and communicate through the
Eviction Resource API to help with the graceful termination of a pod. The
responders are selected sequentially, according to their specified
priority.

Responders should periodically report on an eviction progress by updating
the .status.responders[].heartbeatTime field of the Eviction object. If
this field is not updated within the heartbeat deadline defined by the
Eviction API (currently 20 minutes), the eviction is passed over to the
next responder with a lower priority. If there is no other responder, the
last default imperative-eviction.k8s.io/evictor responder with a priority
of 100 will evict the pod using the imperative Eviction API
(pods/<name>/eviction subresource).

The maximum length of the responders list is 10. Responders are not
supported when the pod is part of a PodGroup (.spec.schedulingGroup is
set). This field can only be set on creation and is immutable afterwards.

Requires the EvictionRequestAPI feature gate on the cluster; a cluster
without it drops this field from the pod.

Its fields are described once, on the [[]KubernetesCoreV1ApiEvictionResponder](dev.planton.kubernetes.KubernetesCoreV1ApiEvictionResponder.md) page.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
