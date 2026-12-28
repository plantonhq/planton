package importmap

import "strings"

// ArnParts reads an AWS ARN a person pasted into the parts from_arn_part
// derivations name: "resource_id" and "resource_name" (the bare identifier,
// "vpc-0abc" or "my-bucket"), "account_id", "region" and "arn" (the whole ARN,
// for types whose import ID is the ARN itself). It reports false for anything
// that is not a structurally valid ARN.
//
// Format: arn:partition:service:region:account-id:resource, where resource is
// a bare id (arn:aws:s3:::my-bucket), type/id (…:vpc/vpc-0abc) or type:id
// (…:function:my-fn). The first separator splits the type from the id; any
// later one stays in the id (IAM paths, an ECS cluster/service pair).
func ArnParts(arn string) (map[string]string, bool) {
	trimmed := strings.TrimSpace(arn)
	segments := strings.SplitN(trimmed, ":", 6)
	if len(segments) < 6 || segments[0] != "arn" || segments[1] == "" || segments[2] == "" || segments[5] == "" {
		return nil, false
	}
	region, accountID, resource := segments[3], segments[4], segments[5]
	resourceID := resource
	colon, slash := strings.Index(resource, ":"), strings.Index(resource, "/")
	switch {
	case colon >= 0 && (slash < 0 || colon < slash):
		resourceID = resource[colon+1:]
	case slash >= 0:
		resourceID = resource[slash+1:]
	}
	if resourceID == "" {
		return nil, false
	}
	return map[string]string{
		"resource_id":   resourceID,
		"resource_name": resourceID,
		"account_id":    accountID,
		"region":        region,
		"arn":           trimmed,
	}, true
}

// MergeArnParts lays a pasted ARN's parts over the account-level parts an
// importer already knows (account_id and region from the identity it runs
// as): what the person pasted names the resource, and wins.
func MergeArnParts(account, pasted map[string]string) map[string]string {
	if len(account) == 0 && len(pasted) == 0 {
		return nil
	}
	merged := make(map[string]string, len(account)+len(pasted))
	for key, value := range account {
		if value != "" {
			merged[key] = value
		}
	}
	for key, value := range pasted {
		if value != "" {
			merged[key] = value
		}
	}
	return merged
}
