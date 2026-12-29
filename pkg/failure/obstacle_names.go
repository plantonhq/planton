package failure

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// What a cloud obstacle names, in the words the cloud's own console uses. CloudObstacle.Resource
// keeps the cloud's machine string as it came (an AWS error code, a Compute Engine quota metric, an
// Azure resource ID), because that is what an import or a quota request takes; the explanation says
// it as a person finds it on the cloud's quota page or in its portal: AWS's AddressLimitExceeded is
// the "Elastic IP addresses" quota in Service Quotas, Google's CPUS is "CPUs", an Azure ID ending in
// resourceGroups/initech-prod-rg is "Resource Group initech-prod-rg". A string the table doesn't
// know is said as it came, never guessed at.
//
// Planton's control plane words the same obstacles on a cluster's failure
// (planton-platform's CloudObstacleNames.java); the two tables name the same quotas.

// awsQuotaNames are AWS's quota error codes, as Service Quotas names the quota each one hits.
var awsQuotaNames = map[string]string{
	"AddressLimitExceeded":         "Elastic IP addresses",
	"VcpuLimitExceeded":            "On-Demand instance vCPUs",
	"NatGatewayLimitExceeded":      "NAT gateways per Availability Zone",
	"VpcLimitExceeded":             "VPCs per Region",
	"InternetGatewayLimitExceeded": "Internet gateways per Region",
}

// gcpQuotaNames are Compute Engine's quota metrics, as the console's Quotas page names them.
var gcpQuotaNames = map[string]string{
	"CPUS":             "CPUs",
	"CPUS_ALL_REGIONS": "CPUs (all regions)",
	"IN_USE_ADDRESSES": "In-use IP addresses",
	"STATIC_ADDRESSES": "Static IP addresses",
	"SSD_TOTAL_GB":     "Persistent Disk SSD (GB)",
	"DISKS_TOTAL_GB":   "Persistent Disk Standard (GB)",
	"INSTANCES":        "VM instances",
	"NETWORKS":         "Networks",
	"FIREWALLS":        "Firewall rules",
	"ROUTERS":          "Cloud Routers",
}

var (
	// A machine family's CPUs, such as N2_CPUS: "N2 CPUs".
	gcpFamilyCpus = regexp.MustCompile(`^([A-Z0-9]+)_CPUS$`)
	// A resource path's last type and name: Azure's /resourceGroups/rg, Google's /networks/n.
	typedPath = regexp.MustCompile(`(?:^|/)([a-zA-Z]+)/([^/]+)$`)
)

// quotaName is the quota a cloud said is used up, as its quota page names it: "Elastic IP
// addresses", "CPUs", "Total Regional vCPUs"; the cloud's own string when the table doesn't know it.
func quotaName(cloud, named string) string {
	switch cloud {
	case "aws":
		if name, ok := awsQuotaNames[named]; ok {
			return name
		}
	case "gcp":
		if name, ok := gcpQuotaNames[named]; ok {
			return name
		}
		if m := gcpFamilyCpus.FindStringSubmatch(named); m != nil {
			return m[1] + " CPUs"
		}
	case "azure":
		// Azure's portal counts cores as vCPUs.
		if strings.EqualFold(named, "regional vcpu") {
			return "Total Regional vCPUs"
		}
		if base, ok := strings.CutSuffix(named, " Cores"); ok {
			return base + " vCPUs"
		}
	}
	return named
}

// resourceName is what the cloud already holds or still uses, by its kind and name when the cloud
// wrote a resource path ("Resource Group initech-prod-rg", "Network gke1"); as it came otherwise.
func resourceName(named string) string {
	m := typedPath.FindStringSubmatch(named)
	if m == nil || !strings.Contains(named, "/") {
		return named
	}
	return fmt.Sprintf("%s %s", kindWords(m[1]), m[2])
}

// kindWords is a path's plural type in words: resourceGroups is "Resource Group", publicIPAddresses
// "Public IP Address".
func kindWords(plural string) string {
	singular := plural
	switch {
	case strings.HasSuffix(plural, "sses"), strings.HasSuffix(plural, "xes"):
		singular = plural[:len(plural)-2]
	case strings.HasSuffix(plural, "ies"):
		singular = plural[:len(plural)-3] + "y"
	case strings.HasSuffix(plural, "s"):
		singular = plural[:len(plural)-1]
	}
	var words []string
	runes := []rune(singular)
	start := 0
	for i := 1; i < len(runes); i++ {
		lowerToUpper := unicode.IsLower(runes[i-1]) && unicode.IsUpper(runes[i])
		acronymEnds := i+1 < len(runes) && unicode.IsUpper(runes[i-1]) && unicode.IsUpper(runes[i]) && unicode.IsLower(runes[i+1])
		if lowerToUpper || acronymEnds {
			words = append(words, string(runes[start:i]))
			start = i
		}
	}
	words = append(words, string(runes[start:]))
	for i, word := range words {
		if word != strings.ToUpper(word) {
			r := []rune(word)
			r[0] = unicode.ToUpper(r[0])
			words[i] = string(r)
		}
	}
	return strings.Join(words, " ")
}
