package module

import (
	kubernetesprovider "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/kubernetes/workload"
)

// The renderers below turn the spec's Kubernetes messages into the plain maps
// the chart's values expect (the chart passes resources, nodeSelector,
// tolerations, affinity, topology spread constraints, host aliases, DNS
// config and both security contexts straight through with toYaml). The
// exact core/v1 types are written as Kubernetes writes them (specprojection);
// the rest have an exact twin in the Terraform module's locals.tf.

// resourceList renders a resource list (resource name to quantity) as the
// chart's map, or nil when empty.
func resourceList(list map[string]string) map[string]interface{} {
	if len(list) == 0 {
		return nil
	}
	out := make(map[string]interface{}, len(list))
	for name, quantity := range list {
		out[name] = quantity
	}
	return out
}

// volumeBody renders one shared-VolumeMount entry's VOLUME half (the pod
// volume source). Exactly one source block per entry (spec-documented);
// single-key config_map/secret entries project just that key via items.
func volumeBody(v *kubernetesprovider.VolumeMount) map[string]interface{} {
	volume := map[string]interface{}{"name": v.GetName()}
	switch {
	case v.GetConfigMap() != nil:
		cm := map[string]interface{}{"name": v.GetConfigMap().GetName()}
		if v.GetConfigMap().GetDefaultMode() != 0 {
			cm["defaultMode"] = int(v.GetConfigMap().GetDefaultMode())
		}
		if v.GetConfigMap().GetKey() != "" {
			path := v.GetConfigMap().GetPath()
			if path == "" {
				path = v.GetConfigMap().GetKey()
			}
			cm["items"] = []interface{}{map[string]interface{}{"key": v.GetConfigMap().GetKey(), "path": path}}
		}
		volume["configMap"] = cm
	case v.GetSecret() != nil:
		secret := map[string]interface{}{"secretName": v.GetSecret().GetName()}
		if v.GetSecret().GetDefaultMode() != 0 {
			secret["defaultMode"] = int(v.GetSecret().GetDefaultMode())
		}
		if v.GetSecret().GetKey() != "" {
			path := v.GetSecret().GetPath()
			if path == "" {
				path = v.GetSecret().GetKey()
			}
			secret["items"] = []interface{}{map[string]interface{}{"key": v.GetSecret().GetKey(), "path": path}}
		}
		volume["secret"] = secret
	case v.GetHostPath() != nil:
		hostPath := map[string]interface{}{"path": v.GetHostPath().GetPath()}
		setString(hostPath, "type", v.GetHostPath().GetType())
		volume["hostPath"] = hostPath
	case v.GetEmptyDir() != nil:
		emptyDir := map[string]interface{}{}
		setString(emptyDir, "medium", v.GetEmptyDir().GetMedium())
		setString(emptyDir, "sizeLimit", v.GetEmptyDir().GetSizeLimit())
		volume["emptyDir"] = emptyDir
	case v.GetPvc() != nil:
		pvc := map[string]interface{}{"claimName": v.GetPvc().GetClaimName()}
		setTrue(pvc, "readOnly", v.GetPvc().GetReadOnly())
		volume["persistentVolumeClaim"] = pvc
	case v.GetServiceAccountToken() != nil:
		// Kubelet-rotated, audience-bound ServiceAccount tokens ride the
		// "projected" volume type in the Kubernetes API.
		path := v.GetServiceAccountToken().GetPath()
		if path == "" {
			path = "token"
		}
		token := map[string]interface{}{"audience": v.GetServiceAccountToken().GetAudience(), "path": path}
		if v.GetServiceAccountToken().GetExpirationSeconds() > 0 {
			token["expirationSeconds"] = int(v.GetServiceAccountToken().GetExpirationSeconds())
		}
		volume["projected"] = map[string]interface{}{
			"sources": []interface{}{map[string]interface{}{"serviceAccountToken": token}},
		}
	case v.GetClusterTrustBundle() != nil:
		volume["projected"] = map[string]interface{}{
			"sources": []interface{}{map[string]interface{}{"clusterTrustBundle": workload.ClusterTrustBundleProjection(v.GetClusterTrustBundle())}},
		}
	case v.GetPodCertificate() != nil:
		volume["projected"] = map[string]interface{}{
			"sources": []interface{}{map[string]interface{}{"podCertificate": workload.PodCertificateProjection(v.GetPodCertificate())}},
		}
	}
	return volume
}

// volumeMountBody renders one shared-VolumeMount entry's MOUNT half.
func volumeMountBody(v *kubernetesprovider.VolumeMount) map[string]interface{} {
	mount := map[string]interface{}{"name": v.GetName(), "mountPath": v.GetMountPath()}
	setTrue(mount, "readOnly", v.GetReadOnly())
	setString(mount, "subPath", v.GetSubPath())
	setString(mount, "subPathExpr", v.GetSubPathExpr())
	setString(mount, "mountPropagation", v.GetMountPropagation())
	setString(mount, "recursiveReadOnly", v.GetRecursiveReadOnly())
	if opts := v.GetBindMountOptions(); len(opts) > 0 {
		mount["bindMountOptions"] = opts
	}
	return mount
}

// intOrString renders an integer-looking string as a number (a
// PodDisruptionBudget or rollout bound "1"), anything else verbatim ("50%").
func intOrString(s string) interface{} {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return s
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func setString(m map[string]interface{}, key, value string) {
	if value != "" {
		m[key] = value
	}
}

func setTrue(m map[string]interface{}, key string, value bool) {
	if value {
		m[key] = true
	}
}

func setInt(m map[string]interface{}, key string, value *int32) {
	if value != nil {
		m[key] = int(*value)
	}
}

func stringMap(m map[string]string) map[string]interface{} {
	out := make(map[string]interface{}, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func stringSlice(s []string) []interface{} {
	out := make([]interface{}, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}
