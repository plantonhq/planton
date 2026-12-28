package importmap

import (
	"sort"
	"strings"

	kindv1 "github.com/plantonhq/planton/iac/catalogkindimportmap/v1"
)

// hidesSecret reports whether any value the ID was built from is secret.
func hidesSecret(resolved map[string]string, secretNames map[string]bool, isSecret func(string) bool) bool {
	for name, value := range resolved {
		if secretNames[name] {
			return true
		}
		if isSecret != nil && isSecret(value) {
			return true
		}
	}
	return false
}

// withoutSecretNames drops values typed for names the recipe reads from a
// cluster Secret.
func withoutSecretNames(supplied map[string]string, secretNames map[string]bool) map[string]string {
	if len(supplied) == 0 {
		return supplied
	}
	kept := make(map[string]string, len(supplied))
	for name, value := range supplied {
		if !secretNames[name] {
			kept[name] = value
		}
	}
	return kept
}

// valueRequests turns the names some row needs into requests, each with the
// guidance of its unscoped declaration (or the first scoped one, for a name
// only scoped declarations carry).
func valueRequests(kindMap *kindv1.CatalogKindImportMap, needed map[string]bool) []ValueRequest {
	declarations := map[string]*kindv1.ImportValue{}
	for _, value := range kindMap.GetSpec().GetValues() {
		existing, seen := declarations[value.GetName()]
		if !seen || (existing.GetTofuResourceName() != "" && value.GetTofuResourceName() == "") {
			declarations[value.GetName()] = value
		}
	}
	requests := make([]ValueRequest, 0, len(needed))
	for name := range needed {
		declaration := declarations[name]
		requests = append(requests, ValueRequest{
			Name:        name,
			WhereToFind: strings.TrimSpace(declaration.GetWhereToFind()),
			ArnFills:    readsArnPart(declaration),
		})
	}
	sort.Slice(requests, func(i, j int) bool { return requests[i].Name < requests[j].Name })
	return requests
}

// readsArnPart reports whether a declaration can take its value from an ARN.
func readsArnPart(value *kindv1.ImportValue) bool {
	for _, derivation := range value.GetDerivations() {
		if _, ok := derivation.GetSource().(*kindv1.ImportValueDerivation_FromArnPart); ok {
			return true
		}
	}
	return false
}
