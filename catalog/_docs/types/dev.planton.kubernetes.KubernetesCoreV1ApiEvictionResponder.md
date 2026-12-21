# KubernetesCoreV1ApiEvictionResponder

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiEvictionResponder` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiEvictionResponder allows you to specify the responder
reacting to an Eviction. Responders should observe and communicate through
the Eviction Resource API to help with the graceful eviction of a target
(e.g. termination of a pod).

Faithful to upstream core/v1 EvictionResponder.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `priority` | `int32` | yes |  |  |

## Field Details

### name

`string` · required

name allows you to identify the responder responding to the Eviction.

It must be a valid domain-prefixed key (such as "acme.io/foo"). Domain
names *.k8s.io and *.kubernetes.io are reserved. This field must be unique
for each responder. This field is required.

- rule: {"string":{"minLen":"1"}}

### priority

`int32` · required · optional (explicit presence)

priority for this responder. Higher priorities are selected first by the
evictionrequest-controller. If there are responders with the same priority,
the responder whose domain name comes first in the alphabetical higher
domain order, will be picked. This means that the top domain labels are
compared alphabetically first, followed by the lower domain labels. The key
is compared last.

The responder that is the managing controller of the pod should set the
value of this field to 10000 to allow both for preemption or fallback
registration by other responders.

The minimum value is 0 and the maximum value is 100000. The interval 0-999
is reserved for responders with *.k8s.io suffix. This field is required.

- rule: {"required":true}

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
