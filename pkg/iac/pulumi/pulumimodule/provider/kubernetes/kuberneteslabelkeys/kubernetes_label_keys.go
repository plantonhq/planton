// Package kuberneteslabelkeys names the identity labels every Kubernetes
// module stamps on the objects it creates, each mirroring the manifest field
// it carries ("kubectl get pods -l planton.dev/id=<id>"). The workload
// renderer (pkg/kubernetes/workload) and the manifest projection
// (pkg/kubernetes/manifestprojection) use these constants; the OpenTofu
// modules spell the same keys as literals, held equal by
// hack/guards/ensure_cross_engine_tag_keys.sh.
package kuberneteslabelkeys

import (
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/labels/labelkeys"
)

const (
	// Organization carries metadata.org.
	Organization = labelkeys.Domain + "/org"
	// Environment carries metadata.env.
	Environment = labelkeys.Domain + "/env"
	// ResourceKind carries the catalog kind.
	ResourceKind = labelkeys.Domain + "/kind"
	// ResourceId carries metadata.id, the infra component's id.
	ResourceId = labelkeys.Domain + "/id"
	// ResourceName carries metadata.name; with "app" it is a workload's
	// selector, so it never changes for a running workload.
	ResourceName = labelkeys.Domain + "/name"
)
