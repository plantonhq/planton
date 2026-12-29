package failure

import (
	"fmt"
	"regexp"
	"strings"
)

// CloudObstacle is the structured half of a cloud stopping a deploy for a
// reason that is not a missing permission: a quota used up, a size or zone the
// cloud can't give, a name it already holds, something still using what is
// being deleted, or the cloud not having finished. Explain fills it beside the
// three-part text, and the runner carries it onto the infra job, where the
// platform words the way out for the resource that met it.
type CloudObstacle struct {
	// Cloud is the provider that answered: aws, gcp, azure, or empty when the
	// wording is the engine's own and names no cloud (an "already exists" any
	// provider can print).
	Cloud string
	Kind  ObstacleKind
	// Resource is what the cloud named: the quota (CPUS, Total Regional
	// Cores), the size or zone it can't give, the identifier of what already
	// exists (the ID an import takes), or what refuses to be deleted.
	Resource string
	// Location is the region or zone the cloud named; empty when it named
	// none.
	Location string
	// Answer is the cloud's own words the obstacle was read from, as the
	// engine printed them.
	Answer string
}

// ObstacleKind says what stopped the deploy.
type ObstacleKind string

const (
	// ObstacleQuota: an account or project quota is used up.
	ObstacleQuota ObstacleKind = "quota"
	// ObstacleCapacity: the cloud can't give this size or zone here (a zone
	// the region doesn't offer, a size out of stock).
	ObstacleCapacity ObstacleKind = "capacity"
	// ObstacleNameTaken: what the deploy creates already exists under that
	// name, left from an earlier attempt or made outside the deploy.
	ObstacleNameTaken ObstacleKind = "name_taken"
	// ObstacleInUse: what the deploy deletes is still used by something
	// outside it (a load balancer or network interface a workload made).
	ObstacleInUse ObstacleKind = "in_use"
	// ObstacleNotReady: the cloud hadn't finished (it answered not found for
	// what it had just made, another operation held the resource, or it was
	// throttling the account).
	ObstacleNotReady ObstacleKind = "not_ready"
)

// signatureCloudObstacle is the fragment of every obstacle's observation
// Explain looks for before speaking.
const signatureCloudObstacle = "stopped the deploy"

var (
	// Azure: Code="QuotaExceeded" Message="Operation could not be completed as it results in exceeding approved Total Regional Cores quota. Location: eastus2, Current Limit: 10, ..."
	azureQuotaPattern = regexp.MustCompile(`exceeding approved ([\w ]+?) quota(?:\.\s*(?:Additional details - )?Location:\s*([a-z0-9]+))?`)
	// AKS: Code="ErrCode_InsufficientVCPUQuota" Message="Insufficient regional vcpu quota left for location eastus2. left regional vcpu quota 4, requested quota 12"
	azureVcpuQuotaPattern = regexp.MustCompile(`Insufficient (regional vcpu) quota left for location ([a-z0-9]+)`)
	azureQuotaCodePattern = regexp.MustCompile(`\bQuotaExceeded\b|InsufficientVCPUQuota`)
	// AWS: VcpuLimitExceeded: You have requested more vCPU capacity than your current vCPU limit of 32 allows ...
	// AddressLimitExceeded: The maximum number of addresses has been reached.
	// ServiceQuotaExceededException, NatGatewayLimitExceeded, VpcLimitExceeded ...
	// RequestLimitExceeded is AWS throttling, read as not ready below.
	awsQuotaPattern = regexp.MustCompile(`\b((?:\w*LimitExceeded\w*)|ServiceQuotaExceededException)\b:?\s*([^\n]{0,160})`)
	// Google: Error 403: Quota 'CPUS' exceeded.  Limit: 24.0 in region us-central1., quotaExceeded
	gcpQuotaPattern     = regexp.MustCompile(`Quota '([\w-]+)' exceeded\.?\s*Limit: [\d.]+ in (?:region|zone) ([\w-]+)`)
	gcpQuotaCodePattern = regexp.MustCompile(`\bquotaExceeded\b|\bQUOTA_EXCEEDED\b`)

	// AKS: The zone(s) '2' for resource 'agentpool' is not supported. The supported zones for location 'eastus2' are '1,3,4'
	azureZonePattern = regexp.MustCompile(`zone\(s\) '([^']+)'[^.]{0,120}\. The supported zones for location '([a-z0-9]+)' are '([^']*)'`)
	// Azure: Code="SkuNotAvailable" Message="The requested VM size for resource 'Following SKUs have failed for Capacity Restrictions: Standard_D4s_v5' is currently not available in location 'eastus2'."
	azureSkuPattern     = regexp.MustCompile(`SkuNotAvailable`)
	azureSkuNamePattern = regexp.MustCompile(`\b(Standard_[A-Za-z0-9_]+)\b`)
	azureLocationQuoted = regexp.MustCompile(`location '([a-z0-9]+)'`)
	// AWS: InsufficientInstanceCapacity: We currently do not have sufficient m6i.large capacity in the Availability Zone you requested (us-east-1e).
	awsInstanceCapacityPattern = regexp.MustCompile(`InsufficientInstanceCapacity\b(?:[^\n]{0,80}?sufficient ([\w.]+) capacity[^\n]{0,80}?\(([\w-]+)\))?`)
	// EKS: UnsupportedAvailabilityZoneException: Cannot create cluster 'x' because us-east-1e, the targeted availability zone, does not currently have sufficient capacity to support the cluster.
	awsUnsupportedZonePattern = regexp.MustCompile(`UnsupportedAvailabilityZoneException\b(?:[^\n]{0,120}?because ([\w-]+), the targeted availability zone)?`)
	// Google: The zone 'projects/p/zones/us-central1-a' does not have enough resources available to fulfill the request. ... ZONE_RESOURCE_POOL_EXHAUSTED
	gcpStockoutPattern = regexp.MustCompile(`ZONE_RESOURCE_POOL_EXHAUSTED(?:_WITH_DETAILS)?|GCE_STOCKOUT|does not have enough resources available to fulfill the request`)
	gcpZonePattern     = regexp.MustCompile(`zones/([a-z0-9-]+)`)

	// AWS: DependencyViolation: The vpc 'vpc-0a1b' has dependencies and cannot be deleted.
	// AWS: deleting EC2 Subnet (subnet-0a1b): operation error EC2: DeleteSubnet, ... DependencyViolation: The subnet 'subnet-0a1b' has dependencies and cannot be deleted.
	// EKS: deleting EKS Node Group (eks1:general): ... ResourceInUseException: ...
	awsInUsePattern    = regexp.MustCompile(`\bDependencyViolation\b|deleting [^():\n]+ \([^()\n]+\):[^\n]{0,300}?ResourceInUseException`)
	awsQuotedIDPattern = regexp.MustCompile(`The \w+ '([\w-]+)' has dependencies`)
	// Google: The network resource 'projects/p/global/networks/n' is already being used by 'projects/p/global/firewalls/f', resourceInUseByAnotherResource
	gcpInUsePattern = regexp.MustCompile(`resource '([^']+)' is already being used by '([^']+)'|\bresourceInUseByAnotherResource\b`)
	// Azure: Code="InUseSubnetCannotBeDeleted" Message="Subnet nodes is in use by /subscriptions/.../networkInterfaces/... and cannot be deleted."
	azureInUsePattern = regexp.MustCompile(`\bInUse\w*CannotBeDeleted\b|\bis in use by\b`)

	// Every engine and provider: BucketAlreadyOwnedByYou, EntityAlreadyExists, RepositoryAlreadyExistsException,
	// Error 409: Already exists: ..., A resource with the ID "/subscriptions/..." already exists.
	nameTakenPattern = regexp.MustCompile(`\b\w*AlreadyExists\w*\b|\bBucketAlreadyOwnedByYou\b|(?i:already exists)`)
	// What already exists, tried in order: OpenTofu's AWS create errors read `creating <Thing> (<id>): <Code>`;
	// azurerm says `A resource with the ID "<id>" already exists`; other diagnostics quote the name before "already exists".
	nameTakenIDPatterns = []*regexp.Regexp{
		regexp.MustCompile(`creating [^():]+ \(([^()]+)\):`),
		regexp.MustCompile(`(?i)with the ID ["']?([A-Za-z0-9._/:-]+)["']?`),
		regexp.MustCompile(`(?i)["']([A-Za-z0-9._/:-]+)["'][^"']{0,40}already exists`),
	}

	// azurerm reading back what it just created: Error: retrieving Public I P Address (...): unexpected status 404 (404 Not Found) with error: ResourceNotFound: ...
	azureReadBackPattern = regexp.MustCompile(`retrieving [^\n]{0,300}?(?:unexpected status 404|ResourceNotFound)`)
	// Azure: AnotherOperationInProgress: Another operation on this or dependent resource is in progress.
	azureBusyPattern = regexp.MustCompile(`\bAnotherOperationInProgress\b|\bOperationNotAllowed\b[^\n]{0,120}?in progress`)
	// Throttling, as each cloud names it.
	throttledPattern = regexp.MustCompile(`\b(?:ThrottlingException|Throttling|RequestLimitExceeded|TooManyRequestsException|rateLimitExceeded|TooManyRequests)\b`)
)

// CloudObstacleMet is the three-part explanation of an obstacle: what the
// cloud said, what it means, and the next step, for any engine's output.
func CloudObstacleMet(o *CloudObstacle, cloudName, raw string) *Failure {
	where := ""
	if o.Location != "" {
		where = " in " + o.Location
	}
	o.Answer = raw
	observed := fmt.Sprintf("%s %s (%s answered: %s)", cloudName, signatureCloudObstacle, cloudName, raw)
	switch o.Kind {
	case ObstacleQuota:
		quota := nonEmpty(quotaName(o.Cloud, o.Resource), "compute")
		return &Failure{Observed: observed, Obstacle: o,
			Meaning:  fmt.Sprintf("the account's %s quota%s is used up, so the cloud won't make what the deploy asked for", quota, where),
			NextStep: fmt.Sprintf("ask %s for a higher %s quota%s, or ask for less (a smaller size or fewer nodes), then apply again", cloudName, quota, where)}
	case ObstacleCapacity:
		return &Failure{Observed: observed, Obstacle: o,
			Meaning:  fmt.Sprintf("%s can't give %s%s right now", cloudName, o.Resource, where),
			NextStep: "choose a size or zone the region offers, then apply again; a zone the region doesn't offer never becomes available by waiting"}
	case ObstacleNameTaken:
		what := "what the deploy creates"
		if o.Resource != "" {
			what = resourceName(o.Resource)
		}
		return &Failure{Observed: observed, Obstacle: o,
			Meaning:  fmt.Sprintf("%s already exists, left from an earlier attempt or made outside this deploy, so creating it again is refused", what),
			NextStep: "if it is this deploy's own, import it into the state instead of creating it; otherwise delete it in the cloud or choose another name, then apply again"}
	case ObstacleInUse:
		return &Failure{Observed: observed, Obstacle: o,
			Meaning:  fmt.Sprintf("%s is still used by something the deploy didn't make (often a load balancer or network interface a workload created), so the cloud won't delete it", nonEmpty(resourceName(o.Resource), "what the deploy deletes")),
			NextStep: "remove what still uses it (the cloud's answer names it), then run the delete again"}
	}
	return &Failure{Observed: observed, Obstacle: o,
		Meaning:  fmt.Sprintf("%s hadn't finished with the resource when the deploy asked (it was still making it, another operation held it, or it was throttling the account)", cloudName),
		NextStep: "wait a few minutes and apply again; if what it made is missing from the state, import it"}
}

func nonEmpty(s, otherwise string) string {
	if s == "" {
		return otherwise
	}
	return s
}

func explainQuota(text string) *Failure {
	if m := azureQuotaPattern.FindStringSubmatch(text); m != nil {
		return CloudObstacleMet(&CloudObstacle{Cloud: "azure", Kind: ObstacleQuota, Resource: m[1], Location: m[2]}, "Azure", m[0])
	}
	if m := azureVcpuQuotaPattern.FindStringSubmatch(text); m != nil {
		return CloudObstacleMet(&CloudObstacle{Cloud: "azure", Kind: ObstacleQuota, Resource: m[1], Location: m[2]}, "Azure", m[0])
	}
	if raw := azureQuotaCodePattern.FindString(text); raw != "" {
		return CloudObstacleMet(&CloudObstacle{Cloud: "azure", Kind: ObstacleQuota, Location: firstSubmatch(azureLocationQuoted, text)}, "Azure", raw)
	}
	if m := gcpQuotaPattern.FindStringSubmatch(text); m != nil {
		return CloudObstacleMet(&CloudObstacle{Cloud: "gcp", Kind: ObstacleQuota, Resource: m[1], Location: m[2]}, "Google Cloud", m[0])
	}
	if raw := gcpQuotaCodePattern.FindString(text); raw != "" {
		return CloudObstacleMet(&CloudObstacle{Cloud: "gcp", Kind: ObstacleQuota}, "Google Cloud", raw)
	}
	for _, m := range awsQuotaPattern.FindAllStringSubmatch(text, -1) {
		if m[1] == "RequestLimitExceeded" {
			continue
		}
		return CloudObstacleMet(&CloudObstacle{Cloud: "aws", Kind: ObstacleQuota, Resource: strings.TrimSuffix(m[1], "Exception")}, "AWS", strings.TrimSpace(m[0]))
	}
	return nil
}

func explainCapacity(text string) *Failure {
	if m := azureZonePattern.FindStringSubmatch(text); m != nil {
		return CloudObstacleMet(&CloudObstacle{Cloud: "azure", Kind: ObstacleCapacity, Resource: "zone " + m[1], Location: m[2]}, "Azure", m[0])
	}
	if loc := azureSkuPattern.FindStringIndex(text); loc != nil {
		near := window(text, loc[0], loc[1], 400)
		return CloudObstacleMet(&CloudObstacle{Cloud: "azure", Kind: ObstacleCapacity, Resource: firstSubmatch(azureSkuNamePattern, near),
			Location: firstSubmatch(azureLocationQuoted, near)}, "Azure", near)
	}
	if m := awsInstanceCapacityPattern.FindStringSubmatch(text); m != nil {
		return CloudObstacleMet(&CloudObstacle{Cloud: "aws", Kind: ObstacleCapacity, Resource: m[1], Location: m[2]}, "AWS", m[0])
	}
	if m := awsUnsupportedZonePattern.FindStringSubmatch(text); m != nil {
		resource := ""
		if m[1] != "" {
			resource = "zone " + m[1]
		}
		return CloudObstacleMet(&CloudObstacle{Cloud: "aws", Kind: ObstacleCapacity, Resource: resource, Location: m[1]}, "AWS", m[0])
	}
	if loc := gcpStockoutPattern.FindStringIndex(text); loc != nil {
		near := window(text, loc[0], loc[1], 400)
		return CloudObstacleMet(&CloudObstacle{Cloud: "gcp", Kind: ObstacleCapacity, Location: firstSubmatch(gcpZonePattern, near)}, "Google Cloud", text[loc[0]:loc[1]])
	}
	return nil
}

func explainInUse(text string) *Failure {
	if loc := awsInUsePattern.FindStringIndex(text); loc != nil {
		near := window(text, loc[0], loc[1], 300)
		resource := firstSubmatch(awsQuotedIDPattern, near)
		if resource == "" {
			resource = firstSubmatch(regexp.MustCompile(`deleting [^():]+ \(([^()]+)\):`), near)
		}
		return CloudObstacleMet(&CloudObstacle{Cloud: "aws", Kind: ObstacleInUse, Resource: resource}, "AWS", text[loc[0]:loc[1]])
	}
	if m := gcpInUsePattern.FindStringSubmatch(text); m != nil {
		return CloudObstacleMet(&CloudObstacle{Cloud: "gcp", Kind: ObstacleInUse, Resource: m[1]}, "Google Cloud", m[0])
	}
	if loc := azureInUsePattern.FindStringIndex(text); loc != nil {
		return CloudObstacleMet(&CloudObstacle{Cloud: "azure", Kind: ObstacleInUse}, "Azure", window(text, loc[0], loc[1], 200))
	}
	return nil
}

// explainNameTaken reads "already exists" in any provider's words. It stays
// silent where the output reads as something still in use (AWS's
// ResourceInUseException says both), so a delete is never told to import.
func explainNameTaken(text string) *Failure {
	if awsInUsePattern.MatchString(text) {
		return nil
	}
	loc := nameTakenPattern.FindStringIndex(text)
	if loc == nil {
		return nil
	}
	line := lineAround(text, loc[0], loc[1])
	resource := ""
	for _, pattern := range nameTakenIDPatterns {
		if m := pattern.FindStringSubmatch(line); m != nil && m[1] != "" {
			resource = m[1]
			break
		}
	}
	return CloudObstacleMet(&CloudObstacle{Cloud: cloudOf(line), Kind: ObstacleNameTaken, Resource: resource}, cloudNameOf(line), line)
}

func explainNotReady(text string) *Failure {
	if raw := azureReadBackPattern.FindString(text); raw != "" {
		return CloudObstacleMet(&CloudObstacle{Cloud: "azure", Kind: ObstacleNotReady}, "Azure", raw)
	}
	if raw := azureBusyPattern.FindString(text); raw != "" {
		return CloudObstacleMet(&CloudObstacle{Cloud: "azure", Kind: ObstacleNotReady}, "Azure", raw)
	}
	if raw := throttledPattern.FindString(text); raw != "" {
		return CloudObstacleMet(&CloudObstacle{Kind: ObstacleNotReady}, "The cloud", raw)
	}
	return nil
}

// cloudOf names the cloud an engine line comes from, by the provider's own
// marks; empty when the line carries none.
func cloudOf(line string) string {
	switch {
	case strings.Contains(line, "/subscriptions/") || strings.Contains(line, "azurerm"):
		return "azure"
	case strings.Contains(line, "googleapis.com") || strings.Contains(line, "projects/") || strings.Contains(line, "alreadyExists"):
		return "gcp"
	case strings.Contains(line, "operation error ") || strings.Contains(line, "arn:aws:") || regexp.MustCompile(`\b\w+AlreadyExists(?:Exception)?:`).MatchString(line):
		return "aws"
	}
	return ""
}

func cloudNameOf(line string) string {
	switch cloudOf(line) {
	case "azure":
		return "Azure"
	case "gcp":
		return "Google Cloud"
	case "aws":
		return "AWS"
	}
	return "The cloud"
}

func firstSubmatch(pattern *regexp.Regexp, text string) string {
	if m := pattern.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

// window is the text around a match, at most radius characters each side.
func window(text string, start, end, radius int) string {
	from, to := start-radius, end+radius
	if from < 0 {
		from = 0
	}
	if to > len(text) {
		to = len(text)
	}
	return text[from:to]
}

// lineAround is the diagnostic a match sits in: from the last "Error:" (or
// the start) before it to the next "Error:" (or the end) after it, so an ID
// is read from the same diagnostic and never from a neighbour.
func lineAround(text string, start, end int) string {
	from := strings.LastIndex(text[:start], "Error:")
	if from < 0 {
		from = 0
	}
	to := strings.Index(text[end:], "Error:")
	if to < 0 {
		return strings.TrimSpace(text[from:])
	}
	return strings.TrimSpace(text[from : end+to])
}
