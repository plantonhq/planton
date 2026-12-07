package module

import (
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// valuesOf flattens resolved references to their literal values (the
// orchestrator resolves every value_from before the module runs).
func valuesOf(refs []*foreignkeyv1.StringValueOrRef) pulumi.StringArray {
	values := make(pulumi.StringArray, 0, len(refs))
	for _, ref := range refs {
		values = append(values, pulumi.String(ref.GetValue()))
	}
	return values
}

func stringOr(value *string, fallback string) string {
	if value != nil {
		return *value
	}
	return fallback
}

func int32Or(value *int32, fallback int32) int32 {
	if value != nil {
		return *value
	}
	return fallback
}
