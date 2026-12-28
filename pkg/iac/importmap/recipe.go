package importmap

import (
	"sort"

	kindv1 "github.com/plantonhq/planton/iac/catalogkindimportmap/v1"
	providerv1 "github.com/plantonhq/planton/iac/providerimportcatalog/v1"
)

// NewRecipe joins a kind's import map with the provider rows it fills into
// the one message an import reads (PlanImport): the map, the rows, every
// value name a person may give, and the names read from a cluster Secret,
// which a person never types. The catalog bundle ships one per kind, built
// from the rows of the resource types the kind's module declares.
func NewRecipe(kindMap *kindv1.CatalogKindImportMap, rows []*providerv1.ResourceTypeImportId) *kindv1.CatalogKindImportRecipe {
	recipe := &kindv1.CatalogKindImportRecipe{
		Map:           kindMap.GetSpec(),
		ResourceTypes: rows,
		ValueNames:    declaredValueNames(kindMap),
	}
	for name := range SecretDerivedNames(kindMap) {
		recipe.SecretDerivedNames = append(recipe.SecretDerivedNames, name)
	}
	sort.Strings(recipe.SecretDerivedNames)
	return recipe
}

// declaredValueNames lists every value name a map declares, once, sorted.
func declaredValueNames(kindMap *kindv1.CatalogKindImportMap) []string {
	seen := map[string]bool{}
	var names []string
	for _, value := range kindMap.GetSpec().GetValues() {
		if !seen[value.GetName()] {
			seen[value.GetName()] = true
			names = append(names, value.GetName())
		}
	}
	sort.Strings(names)
	return names
}
