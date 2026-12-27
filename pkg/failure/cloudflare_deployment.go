package failure

import (
	"regexp"
	"strings"
)

// DeploymentRefusal is a cloud refusing to deploy a version it holds, for a
// reason the person can choose to go past: Cloudflare refuses to serve a
// Worker version older than a change to one of its secrets, unless the
// deployment is forced.
type DeploymentRefusal struct {
	// Cloud is the provider that refused: cloudflare.
	Cloud string
	// Code is the refusal, in the cloud's own number (10220).
	Code string
	// Names are what changed, as the cloud named them: the secrets.
	Names []string
}

// CloudflareSecretChangedCode is Cloudflare's refusal to deploy a Worker
// version older than a secret change.
const CloudflareSecretChangedCode = "10220"

const signatureCloudflareSecretChanged = "refused to deploy a Worker version older than a secret change"

var (
	// {"code":10220,"message":"A secret has changed since this version was active. If you are sure this is ok,
	// add a ?force=true query parameter to allow the rollback. The following secrets have changed: SECRET, SECRET_TWO"}
	cloudflareSecretChangedPattern = regexp.MustCompile(`A secret has changed since this version was active[^"]*?The following secrets have changed: ([A-Za-z0-9_]+(?:, ?[A-Za-z0-9_]+)*)`)
	cloudflareSecretChangedCode    = regexp.MustCompile(`"code":\s?10220|\(10220\)|\b10220\b`)
)

// explainCloudflareSecretChanged reads Cloudflare's refusal to deploy a Worker
// version older than a secret change, from either engine's output.
func explainCloudflareSecretChanged(text string) *Failure {
	match := cloudflareSecretChangedPattern.FindStringSubmatch(text)
	if match == nil || !cloudflareSecretChangedCode.MatchString(text) {
		return nil
	}
	var names []string
	for _, name := range strings.Split(match[1], ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	list := strings.Join(names, ", ")
	return &Failure{
		Observed: "Cloudflare " + signatureCloudflareSecretChanged + ": " + list + " changed since that version served",
		Meaning: "the version would run with today's value of " + list + ", not the one it was written for; Cloudflare asks " +
			"for that to be a choice",
		NextStep: "roll back to a version made after the change, or roll back anyway (deployment.force), which serves that " +
			"version with today's secrets",
		Deployment: &DeploymentRefusal{Cloud: "cloudflare", Code: CloudflareSecretChangedCode, Names: names},
	}
}
