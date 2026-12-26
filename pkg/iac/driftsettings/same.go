package driftsettings

import "reflect"

// SameSetting reports whether two values of a setting read the same to a person: an absent value,
// null, an empty map and an empty list all mean nothing is set, and an object holding only unset
// values is unset too. A provider records a map or list the module left empty one way when it
// applies and reads it back another -- the Kubernetes provider writes null and reads {} -- so
// comparing the forms themselves would report every untouched resource as changed. A list keeps
// its length: [{}] is one block, present, where [] is none.
func SameSetting(a, b interface{}) bool {
	aUnset, bUnset := IsUnset(a), IsUnset(b)
	if aUnset || bUnset {
		return aUnset && bUnset
	}
	aMap, aIsMap := a.(map[string]interface{})
	bMap, bIsMap := b.(map[string]interface{})
	if aIsMap && bIsMap {
		for k, v := range aMap {
			if !SameSetting(v, bMap[k]) {
				return false
			}
		}
		for k, v := range bMap {
			if _, ok := aMap[k]; !ok && !IsUnset(v) {
				return false
			}
		}
		return true
	}
	aList, aIsList := a.([]interface{})
	bList, bIsList := b.([]interface{})
	if aIsList && bIsList {
		if len(aList) != len(bList) {
			return false
		}
		for i := range aList {
			if !SameSetting(aList[i], bList[i]) {
				return false
			}
		}
		return true
	}
	return reflect.DeepEqual(a, b)
}

// IsUnset reports whether v sets nothing: absent or null, an empty list, or an object whose every
// value is unset.
func IsUnset(v interface{}) bool {
	switch value := v.(type) {
	case nil:
		return true
	case []interface{}:
		return len(value) == 0
	case map[string]interface{}:
		for _, child := range value {
			if !IsUnset(child) {
				return false
			}
		}
		return true
	}
	return false
}
