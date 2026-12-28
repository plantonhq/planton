package importmap

import (
	"strings"

	kindv1 "github.com/plantonhq/planton/iac/catalogkindimportmap/v1"
	providerv1 "github.com/plantonhq/planton/iac/providerimportcatalog/v1"
)

// RowState is what an import does with one planned resource.
type RowState int

const (
	// RowImports: every required value resolved, and the row imports by its ID.
	RowImports RowState = iota
	// RowNeedsValues: values the person reads in their cloud are still missing;
	// Entry.Needs names them and Plan.ValueRequests says where to find each.
	RowNeedsValues
	// RowRecreated: the provider ships no importer for the type, and its create
	// converges on what already exists (an upsert), so the first deploy after
	// the import writes it again in place. Nothing is asked.
	RowRecreated
	// RowGivesID: no recipe answers this row, so it imports only by an ID typed
	// for its address. Entry.Reason says why.
	RowGivesID
	// RowSecretUnreadable: the ID is built from a value in a cluster Secret
	// that couldn't be read. Secret material is never typed, so the row waits
	// until the Secret is back; Entry.Reason says which Secret and why.
	RowSecretUnreadable
	// RowCannotBeAdopted: the provider ships no importer and the cloud assigns
	// the ID at creation, so creating it again would make a second one beside
	// the survivor. An import of the component must not go ahead.
	RowCannotBeAdopted
)

// An Entry is the import plan's answer for one row.
type Entry struct {
	Row   Row
	State RowState
	// ID is the import ID, set for RowImports. When Hidden it is secret
	// material: use it for the import and never display, log or record it.
	ID string
	// Hidden reports that the ID was built from secret material (a value read
	// from a cluster Secret, or one the caller's IsSecret recognizes).
	Hidden bool
	// Needs names the required values still missing, for RowNeedsValues.
	Needs []string
	// Reason says why a row is RowRecreated, RowGivesID, RowSecretUnreadable
	// or RowCannotBeAdopted, in words a person reads.
	Reason string
	// Detail holds the words of what failed (a cluster's refusal), for a
	// person who opens the details; empty when there are none.
	Detail string
}

// A ValueRequest is one value a person reads in their cloud and gives by
// hand, named once however many rows need it.
type ValueRequest struct {
	Name string
	// WhereToFind is the recipe's guidance: the console page or the command
	// that shows the value.
	WhereToFind string
	// ArnFills reports that the resource's ARN carries the value, so one
	// pasted ARN answers it.
	ArnFills bool
}

// A Plan is how a component's planned resources are imported.
type Plan struct {
	Entries []Entry
	// ValueRequests are the distinct values RowNeedsValues entries wait on,
	// sorted by name.
	ValueRequests []ValueRequest
}

// Ready reports whether nothing blocks the import: no row still needs a
// value or waits on a Secret, and none cannot be adopted. A RowGivesID row
// still imports only with an ID given for its address.
func (p *Plan) Ready() bool {
	for _, entry := range p.Entries {
		switch entry.State {
		case RowNeedsValues, RowSecretUnreadable, RowCannotBeAdopted:
			return false
		}
	}
	return true
}

// PlanOptions tunes PlanImport.
type PlanOptions struct {
	// Engine selects the provider-row column rows are matched by.
	Engine Engine
	// IsSecret reports whether a resolved value is secret material the caller
	// holds (a resolved $secret/ reference in the spec). An ID built from one
	// is Hidden. May be nil.
	IsSecret func(value string) bool
}

// PlanImport works out how each planned resource of one kind is imported:
// the ID it imports by, the values a person must still give (each with where
// to find it), or why it imports another way. It is the one place import IDs
// are resolved: a platform's import, its plan and the catalog's proof of every
// recipe all run it.
//
// base carries what every row shares (the name, the spec, outputs, ARN parts,
// connection facts, the person's values, a cluster Secret reader); each row
// adds its own address key, index and logical name. Values a person typed for
// a name the recipe reads from a cluster Secret are never used: secret
// material is read where the module deploys or not at all.
func PlanImport(recipe *kindv1.CatalogKindImportRecipe, rows []Row, base ResolveContext, opts PlanOptions) *Plan {
	kindMap := &kindv1.CatalogKindImportMap{Spec: recipe.GetMap()}
	secretNames := SecretDerivedNames(kindMap)
	base.Supplied = withoutSecretNames(base.Supplied, secretNames)
	reader := newRecordingSecretReader(base.ReadClusterSecret)
	base.ReadClusterSecret = reader.read
	byType := rowsByType(recipe.GetResourceTypes(), opts.Engine)

	plan := &Plan{}
	needed := map[string]bool{}
	for _, row := range rows {
		entry := planRow(kindMap, byType[row.Type], row, base, secretNames, reader, opts)
		for _, name := range entry.Needs {
			needed[name] = true
		}
		plan.Entries = append(plan.Entries, entry)
	}
	plan.ValueRequests = valueRequests(kindMap, needed)
	return plan
}

// planRow answers one row.
func planRow(
	kindMap *kindv1.CatalogKindImportMap,
	resourceType *providerv1.ResourceTypeImportId,
	row Row,
	base ResolveContext,
	secretNames map[string]bool,
	reader *recordingSecretReader,
	opts PlanOptions,
) Entry {
	entry := Entry{Row: row}
	switch {
	case resourceType == nil:
		entry.State = RowGivesID
		entry.Reason = "Planton can't work out this resource's ID. Give the ID the provider shows for it."
		return entry
	case resourceType.GetNotImportableUpstreamReason() != "" && resourceType.GetCloudAssignsId():
		entry.State = RowCannotBeAdopted
		entry.Reason = strings.TrimSpace(resourceType.GetNotImportableUpstreamReason())
		return entry
	case resourceType.GetNotImportableUpstreamReason() != "":
		entry.State = RowRecreated
		entry.Reason = strings.TrimSpace(resourceType.GetNotImportableUpstreamReason())
		return entry
	}

	idFormat := resourceType.GetIdFormat()
	rctx := base
	rctx.AddressKey = row.AddressKey
	rctx.AddressIndex = row.AddressIndex
	rctx.HasAddressIndex = row.HasAddressIndex
	rctx.LogicalName = row.LogicalName
	reader.reset()
	resolved, unresolved := ResolveValues(kindMap, Placeholders(idFormat), rctx)

	if missing := requiredOnly(idFormat, unresolved); len(missing) > 0 {
		if reason, detail := reader.failureFor(missing, secretNames); reason != "" {
			entry.State = RowSecretUnreadable
			entry.Reason = reason
			entry.Detail = detail
			return entry
		}
		entry.State = RowNeedsValues
		entry.Needs = missing
		return entry
	}
	id, err := RenderID(idFormat, resolved)
	if err != nil {
		// RequiredPlaceholders and RenderID read the same template, so every
		// required value is present here; a failure would be a template the
		// conformance guard should have refused.
		entry.State = RowGivesID
		entry.Reason = "Planton can't work out this resource's ID. Give the ID the provider shows for it."
		entry.Detail = err.Error()
		return entry
	}
	entry.State = RowImports
	entry.ID = id
	entry.Hidden = hidesSecret(resolved, secretNames, opts.IsSecret)
	return entry
}

// rowsByType indexes a recipe's provider rows by the engine's type column.
func rowsByType(rows []*providerv1.ResourceTypeImportId, engine Engine) map[string]*providerv1.ResourceTypeImportId {
	byType := make(map[string]*providerv1.ResourceTypeImportId, len(rows))
	for _, row := range rows {
		key := row.GetTerraformType()
		if engine == EnginePulumi {
			key = row.GetPulumiType()
		}
		if key != "" {
			byType[key] = row
		}
	}
	return byType
}

// requiredOnly keeps the unresolved names the ID cannot do without.
func requiredOnly(idFormat string, unresolved []string) []string {
	required := map[string]bool{}
	for _, name := range RequiredPlaceholders(idFormat) {
		required[name] = true
	}
	var missing []string
	for _, name := range unresolved {
		if required[name] {
			missing = append(missing, name)
		}
	}
	return missing
}
