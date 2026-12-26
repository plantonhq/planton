// Package gcplabelkeys names the identity labels every Google Cloud module writes on the
// resources it creates. Google Cloud refuses "/" in a key, so each key is the
// normalized form planton_dev_<field> (labelkeys.NormalizedPrefix), each
// mirroring the manifest field it carries. The OpenTofu modules spell the
// same keys as literals in iac/tf/locals.tf; hack/guards hold both engines to
// one set.
package gcplabelkeys

import (
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/labels/labelkeys"
)

const (
	// Organization carries metadata.org.
	Organization = labelkeys.NormalizedPrefix + "org"
	// Environment carries metadata.env.
	Environment = labelkeys.NormalizedPrefix + "env"
	// ResourceKind carries the catalog kind.
	ResourceKind = labelkeys.NormalizedPrefix + "kind"
	// ResourceId carries metadata.id, the infra component's id.
	ResourceId = labelkeys.NormalizedPrefix + "id"
	// ResourceName carries metadata.name.
	ResourceName = labelkeys.NormalizedPrefix + "name"
)
