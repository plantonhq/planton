// Package awstagkeys names the identity tags every AWS module writes on the
// resources it creates: Name (AWS's own display tag) and Planton's
// planton.dev/* keys, each mirroring the manifest field it carries. The
// OpenTofu modules spell the same keys as literals in iac/tf/locals.tf;
// hack/guards/ensure_cross_engine_tag_keys.sh holds both engines to one set.
package awstagkeys

import (
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/labels/labelkeys"
)

const (
	// Name is AWS's own display tag, set to metadata.name.
	Name = "Name"
	// Organization carries metadata.org.
	Organization = labelkeys.Domain + "/org"
	// Environment carries metadata.env.
	Environment = labelkeys.Domain + "/env"
	// ResourceKind carries the catalog kind.
	ResourceKind = labelkeys.Domain + "/kind"
	// ResourceId carries metadata.id, the infra component's id; it is the
	// cost tag Planton switches on in an AWS bill.
	ResourceId = labelkeys.Domain + "/id"
)
