package workload

import (
	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
)

// mountVolumes derives the pod's volumes from every container's mounts (app,
// sidecars and init containers, in that order; each argument is one
// container's mounts), one volume per name: two containers mounting the same
// name share one volume, which is how containers share an emptyDir. The first
// declaration of a name wins. A mount with no source names a volume declared
// elsewhere (a StatefulSet's claim template, or an entry of pod.volumes) and
// adds none.
func mountVolumes(mountsPerContainer ...[]*kubernetesv1.VolumeMount) []any {
	volumes := []any{}
	seen := map[string]bool{}
	for _, mounts := range mountsPerContainer {
		for _, vm := range mounts {
			if seen[vm.GetName()] {
				continue
			}
			source, body := mountVolumeSource(vm)
			if source == "" {
				continue
			}
			seen[vm.GetName()] = true
			volumes = append(volumes, map[string]any{"name": vm.GetName(), source: body})
		}
	}
	return volumes
}

// mountVolumeSource returns the volume source a mount declares, as its
// Kubernetes key and body, or "" when the mount declares none.
func mountVolumeSource(vm *kubernetesv1.VolumeMount) (string, map[string]any) {
	switch {
	case vm.GetConfigMap() != nil:
		cm := vm.GetConfigMap()
		body := map[string]any{"name": cm.GetName()}
		if cm.GetKey() != "" {
			body["items"] = []any{keyToPath(cm.GetKey(), cm.GetPath())}
		}
		if cm.GetDefaultMode() > 0 {
			body["defaultMode"] = int(cm.GetDefaultMode())
		}
		return "configMap", body
	case vm.GetSecret() != nil:
		s := vm.GetSecret()
		body := map[string]any{"secretName": s.GetName()}
		if s.GetKey() != "" {
			body["items"] = []any{keyToPath(s.GetKey(), s.GetPath())}
		}
		if s.GetDefaultMode() > 0 {
			body["defaultMode"] = int(s.GetDefaultMode())
		}
		return "secret", body
	case vm.GetHostPath() != nil:
		body := map[string]any{"path": vm.GetHostPath().GetPath()}
		if vm.GetHostPath().GetType() != "" {
			body["type"] = vm.GetHostPath().GetType()
		}
		return "hostPath", body
	case vm.GetEmptyDir() != nil:
		body := map[string]any{}
		if vm.GetEmptyDir().GetMedium() != "" {
			body["medium"] = vm.GetEmptyDir().GetMedium()
		}
		if vm.GetEmptyDir().GetSizeLimit() != "" {
			body["sizeLimit"] = vm.GetEmptyDir().GetSizeLimit()
		}
		return "emptyDir", body
	case vm.GetPvc() != nil:
		return "persistentVolumeClaim", map[string]any{"claimName": vm.GetPvc().GetClaimName(), "readOnly": vm.GetPvc().GetReadOnly()}
	case vm.GetServiceAccountToken() != nil:
		// A kubelet-rotated, audience-bound token rides the projected volume.
		t := vm.GetServiceAccountToken()
		path := t.GetPath()
		if path == "" {
			path = "token"
		}
		token := map[string]any{"audience": t.GetAudience(), "path": path}
		if t.GetExpirationSeconds() > 0 {
			token["expirationSeconds"] = int(t.GetExpirationSeconds())
		}
		return "projected", projected("serviceAccountToken", token)
	case vm.GetClusterTrustBundle() != nil:
		return "projected", projected("clusterTrustBundle", ClusterTrustBundleProjection(vm.GetClusterTrustBundle()))
	case vm.GetPodCertificate() != nil:
		return "projected", projected("podCertificate", PodCertificateProjection(vm.GetPodCertificate()))
	}
	return "", nil
}

// keyToPath mounts one key, at its own name unless a path is given.
func keyToPath(key, path string) map[string]any {
	if path == "" {
		path = key
	}
	return map[string]any{"key": key, "path": path}
}

func projected(source string, body map[string]any) map[string]any {
	return map[string]any{"sources": []any{map[string]any{source: body}}}
}
