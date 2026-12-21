package catalogkindreflect

import (
	"github.com/plantonhq/planton/shared/catalogkind"
)

// RunOutcome returns where the kind's run outcome lives on the object it
// applies, or nil for a kind that declares a state rather than a run (every
// kind but a handful of operator-backed runs, such as one database backup).
// A runner that applies a declaring kind reads the object's status after the
// apply and reports the run's outcome as its own (CatalogKindMeta.run_outcome).
func RunOutcome(kind catalogkind.CatalogKind) *catalogkind.CatalogKindRunOutcome {
	meta, err := KindMeta(kind)
	if err != nil {
		return nil
	}
	return meta.GetRunOutcome()
}
