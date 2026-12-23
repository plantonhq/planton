package module

import "strings"

// policyTime rewrites a stored access policy's time the way Azure returns it,
// with seven decimal places ("2026-07-01T00:00:00.0000000Z"). The provider
// compares these times as text, so any other spelling of the same moment would
// show as a change on every plan. The spec's rule guarantees UTC with an
// optional fraction; anything else passes through for Azure to judge. The
// Terraform module's policy_times local is the same rule in HCL.
func policyTime(value string) string {
	const seconds = len("2006-01-02T15:04:05")
	if len(value) <= seconds || !strings.HasSuffix(value, "Z") {
		return value
	}
	fraction := strings.TrimPrefix(value[seconds:len(value)-1], ".") + "0000000"
	return value[:seconds] + "." + fraction[:7] + "Z"
}
