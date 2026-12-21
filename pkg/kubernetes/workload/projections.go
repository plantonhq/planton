package workload

import (
	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
)

// ClusterTrustBundleProjection renders a clusterTrustBundle volume projection
// in Kubernetes JSON: the bundle by name or by signer (and label selector),
// written to "ca.crt" unless the source names a path. Kinds that write a pod
// spec into Helm values or a custom resource use it too, so a mount means the
// same thing wherever it is declared.
func ClusterTrustBundleProjection(source *kubernetesv1.ClusterTrustBundleVolumeSource) map[string]any {
	path := source.GetPath()
	if path == "" {
		path = "ca.crt"
	}
	body := map[string]any{"path": path}
	if name := source.GetName().GetValue(); name != "" {
		body["name"] = name
	}
	if source.GetSignerName() != "" {
		body["signerName"] = source.GetSignerName()
	}
	if selector := source.GetLabelSelector(); selector != nil {
		labelSelector := map[string]any{}
		if len(selector.GetMatchLabels()) > 0 {
			labelSelector["matchLabels"] = stringMapAny(selector.GetMatchLabels())
		}
		if len(selector.GetMatchExpressions()) > 0 {
			expressions := make([]any, 0, len(selector.GetMatchExpressions()))
			for _, e := range selector.GetMatchExpressions() {
				expression := map[string]any{"key": e.GetKey(), "operator": e.GetOperator()}
				if len(e.GetValues()) > 0 {
					expression["values"] = stringsAny(e.GetValues())
				}
				expressions = append(expressions, expression)
			}
			labelSelector["matchExpressions"] = expressions
		}
		body["labelSelector"] = labelSelector
	}
	if source.GetOptional() {
		body["optional"] = true
	}
	return body
}

// PodCertificateProjection renders a podCertificate volume projection in
// Kubernetes JSON: a kubelet-generated key and the certificate a signer issued
// for it, written to "credential-bundle.pem" unless the source names its own
// key and chain paths.
func PodCertificateProjection(source *kubernetesv1.PodCertificateVolumeSource) map[string]any {
	body := map[string]any{
		"signerName": source.GetSignerName(),
		"keyType":    source.GetKeyType(),
	}
	bundlePath := source.GetCredentialBundlePath()
	if bundlePath == "" && source.GetKeyPath() == "" {
		bundlePath = "credential-bundle.pem"
	}
	if bundlePath != "" {
		body["credentialBundlePath"] = bundlePath
	}
	if source.GetKeyPath() != "" {
		body["keyPath"] = source.GetKeyPath()
		body["certificateChainPath"] = source.GetCertificateChainPath()
	}
	if source.MaxExpirationSeconds != nil {
		body["maxExpirationSeconds"] = int(source.GetMaxExpirationSeconds())
	}
	if len(source.GetUserAnnotations()) > 0 {
		body["userAnnotations"] = stringMapAny(source.GetUserAnnotations())
	}
	return body
}

func stringMapAny(m map[string]string) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func stringsAny(values []string) []any {
	out := make([]any, 0, len(values))
	for _, v := range values {
		out = append(out, v)
	}
	return out
}
