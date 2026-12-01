package module

import (
	"strconv"
	"strings"

	awslblistenerrulev1alpha1 "github.com/plantonhq/planton/catalog/aws/awslblistenerrule/v1alpha1"
)

// routeAddress is where a plain browser GET reaches the rule, or "" when no
// such address exists. An address that does not reach the rule is never
// returned: a wrong address served on an output is worse than none, because
// everything downstream (a health check, a dashboard link, a deployment's
// "where does it answer") trusts it.
//
// The Terraform module composes the same value in locals.tf (route_url);
// the two must stay rule-for-rule identical, and route_address_test.go is
// the table both are checked against.
func routeAddress(
	conditions []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition,
	listenerProtocol string,
	listenerPort int,
	loadBalancerDnsName string,
) string {
	var scheme string
	var defaultPort int
	switch strings.ToUpper(listenerProtocol) {
	case "HTTP":
		scheme, defaultPort = "http", 80
	case "HTTPS":
		scheme, defaultPort = "https", 443
	default:
		return ""
	}

	var hostHeader *awslblistenerrulev1alpha1.AwsLbListenerRuleHostHeaderCondition
	var pathPattern *awslblistenerrulev1alpha1.AwsLbListenerRulePathPatternCondition
	for _, condition := range conditions {
		switch {
		case condition.GetHostHeader() != nil:
			if hostHeader == nil {
				hostHeader = condition.GetHostHeader()
			}
		case condition.GetPathPattern() != nil:
			if pathPattern == nil {
				pathPattern = condition.GetPathPattern()
			}
		default:
			// A header, method, query-string or source-IP condition: a plain
			// GET cannot be counted on to satisfy it.
			return ""
		}
	}

	host := loadBalancerDnsName
	if hostHeader != nil {
		host = firstLiteral(hostHeader.GetValues())
	} else if scheme == "https" {
		// No certificate covers the load balancer's AWS-assigned name.
		host = ""
	}
	if host == "" {
		return ""
	}

	path := ""
	if pathPattern != nil {
		var ok bool
		if path, ok = literalPathPrefix(pathPattern.GetValues()); !ok {
			return ""
		}
	}

	address := scheme + "://" + host
	if listenerPort != 0 && listenerPort != defaultPort {
		address += ":" + strconv.Itoa(listenerPort)
	}
	return address + path
}

// firstLiteral is the first value with no wildcard, or "" when every value
// is a pattern ("*" spans any characters, "?" exactly one).
func firstLiteral(values []string) string {
	for _, value := range values {
		if value != "" && !strings.ContainsAny(value, "*?") {
			return value
		}
	}
	return ""
}

// literalPathPrefix reads the first path pattern as an address path. A
// literal path, or a literal prefix followed only by "*", is reachable at
// that prefix ("*" also matches nothing); a root path writes no path at all.
// Anything else ("?" needs exactly one character, "/static/*.css" needs a
// suffix, a regex-only condition has no value) has no address: ok is false.
func literalPathPrefix(values []string) (path string, ok bool) {
	if len(values) == 0 {
		return "", false
	}
	pattern := values[0]
	cut := strings.IndexAny(pattern, "*?")
	prefix, rest := pattern, ""
	if cut >= 0 {
		prefix, rest = pattern[:cut], pattern[cut:]
	}
	if strings.Trim(rest, "*") != "" {
		return "", false
	}
	if prefix != "" && !strings.HasPrefix(prefix, "/") {
		return "", false
	}
	if prefix == "" || prefix == "/" {
		return "", true
	}
	return prefix, true
}
