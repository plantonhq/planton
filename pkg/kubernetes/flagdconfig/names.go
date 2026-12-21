package flagdconfig

import (
	kubernetesflagdv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesflagd/v1alpha1"
)

// flagd's defaults, used when the platform's defaulting did not run; they
// match the spec's own defaults.
const (
	DefaultImageRepository = "ghcr.io/open-feature/flagd"
	DefaultImageTag        = "v0.17.0"
	DefaultPort            = 8013
	DefaultManagementPort  = 8014
	DefaultSyncPort        = 8015
	DefaultOfrepPort       = 8016
)

// Mount roots inside the flagd container.
const (
	SourcesMountRoot   = "/etc/flagd/sources"
	GrpcCaMountRoot    = "/etc/flagd/grpc-ca"
	ServerTlsMountPath = "/etc/flagd/tls"
	OtelCaMountPath    = "/etc/flagd/otel-ca"
	OtelTlsMountPath   = "/etc/flagd/otel-tls"
)

// Suffixes of the objects named after the resource.
const (
	SourcesSecretSuffix  = "-sources"
	FlagReaderSuffix     = "-flag-reader"
	ServiceMonitorSuffix = "-metrics"
)

// SourcesSecretKey is the data key of the sources Secret flagd reads
// FLAGD_SOURCES from.
const SourcesSecretKey = "sources"

// SourcesSecretName names the Secret holding flagd's sources.
func SourcesSecretName(name string) string { return name + SourcesSecretSuffix }

// ServiceAccountName is the ServiceAccount flagd runs as: an existing one the
// spec names, or the one the module creates under the resource's name.
func ServiceAccountName(name string, spec *kubernetesflagdv1alpha1.KubernetesFlagdSpec) string {
	if existing := spec.GetPod().GetServiceAccount().GetValue(); existing != "" {
		return existing
	}
	return name
}

// Image is flagd's image reference: the spec's repository and tag (or the
// defaults), with the "-fips" build's suffix when the spec asks for it.
func Image(spec *kubernetesflagdv1alpha1.KubernetesFlagdSpec) string {
	repository := spec.GetContainer().GetImage().GetRepository()
	if repository == "" {
		repository = DefaultImageRepository
	}
	tag := spec.GetContainer().GetImage().GetTag()
	if tag == "" {
		tag = DefaultImageTag
	}
	if spec.GetContainer().GetImage().GetFips() {
		tag += "-fips"
	}
	return repository + ":" + tag
}

// SelectorLabels select flagd's pods: the Deployment, the Service, the
// PodDisruptionBudget and the ServiceMonitor all use exactly this set.
func SelectorLabels(name string) map[string]string {
	return map[string]string{
		"app.kubernetes.io/name":     "flagd",
		"app.kubernetes.io/instance": name,
	}
}
