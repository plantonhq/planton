package module

import (
	"strconv"
	"strings"

	"github.com/pkg/errors"
)

// mergeMaps deep-merges b over a with Helm's `-f` semantics: nested maps
// merge recursively with b winning per key; everything else (scalars,
// lists) is replaced by b's value.
func mergeMaps(a, b map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(a))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		if bChild, ok := v.(map[string]interface{}); ok {
			if aChild, ok := out[k].(map[string]interface{}); ok {
				out[k] = mergeMaps(aChild, bChild)
				continue
			}
		}
		out[k] = v
	}
	return out
}

// stringMapToInterface converts a map[string]string into the
// map[string]interface{} YAML rendering expects.
func stringMapToInterface(in map[string]string) map[string]interface{} {
	out := make(map[string]interface{}, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// chartVersionAtLeast reports whether version (an exact "x.y.z" semver)
// is at least min. Twin of the Terraform module's lifecycle precondition —
// HCL has no semver function, so both sides hand-compare the three parts.
func chartVersionAtLeast(version, min string) (bool, error) {
	v, err := semverParts(version)
	if err != nil {
		return false, err
	}
	m, err := semverParts(min)
	if err != nil {
		return false, err
	}
	for i := 0; i < 3; i++ {
		if v[i] != m[i] {
			return v[i] > m[i], nil
		}
	}
	return true, nil
}

// semverParts splits an exact "x.y.z" version into its numeric parts.
func semverParts(version string) ([3]int, error) {
	var out [3]int
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return out, errors.Errorf("expected an exact x.y.z semver, got %q", version)
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return out, errors.Wrapf(err, "non-numeric semver part %q in %q", p, version)
		}
		out[i] = n
	}
	return out, nil
}
