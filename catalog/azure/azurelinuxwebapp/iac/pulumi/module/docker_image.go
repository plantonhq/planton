package module

import (
	"regexp"
	"strings"
)

// dockerHubRegistryURL is the registry App Service pulls a reference that
// names no host from.
const dockerHubRegistryURL = "https://index.docker.io"

var trailingTag = regexp.MustCompile(`:[^:/]+$`)

// dockerImage is a container image reference split the way App Service takes
// it: the registry URL, and the image name with its tag -- or, when the
// reference carries a digest, with the digest, which is what runs.
type dockerImage struct {
	RegistryURL string
	ImageName   string
}

// splitDockerImage splits one image reference (host/path:tag,
// host/path@digest, or both). A first segment that is not a host -- no dot,
// no port, not localhost -- makes it a Docker Hub image. The OpenTofu module
// derives the same two values in locals.tf.
func splitDockerImage(reference string) dockerImage {
	named, digest, _ := strings.Cut(reference, "@")
	registryURL, path := dockerHubRegistryURL, named
	if first, rest, found := strings.Cut(named, "/"); found && isRegistryHost(first) {
		registryURL, path = "https://"+first, rest
	}
	if digest != "" {
		return dockerImage{RegistryURL: registryURL, ImageName: trailingTag.ReplaceAllString(path, "") + "@" + digest}
	}
	return dockerImage{RegistryURL: registryURL, ImageName: path}
}

// isRegistryHost reports whether a reference's first segment names a
// registry host, as Docker reads it.
func isRegistryHost(segment string) bool {
	return strings.ContainsAny(segment, ".:") || segment == "localhost"
}
