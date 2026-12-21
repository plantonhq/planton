package workload

import (
	"github.com/pkg/errors"
	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/iac/specprojection"
)

// containerEnvelopeKeys are the WorkloadContainer fields Planton translates;
// every other field is Kubernetes' own Container field and passes through.
var containerEnvelopeKeys = []string{"name", "image", "ports", "env", "volumeMounts"}

// ImageReference writes a workload image as Kubernetes reads it:
// repo[:tag][@digest]. With a digest Kubernetes pulls exactly that build and
// the tag stays as its readable name.
func ImageReference(image *kubernetesv1.WorkloadContainerImage) string {
	ref := image.GetRepo()
	if tag := image.GetTag(); tag != "" {
		ref += ":" + tag
	}
	if digest := image.GetDigest(); digest != "" {
		ref += "@" + digest
	}
	return ref
}

// renderContainer writes one WorkloadContainer as a Kubernetes Container.
// defaultName names it when the spec does not (the app container's "app");
// envSecretName is the Secret its literal and remote secrets are read from.
func renderContainer(c *kubernetesv1.WorkloadContainer, defaultName, envSecretName string) (map[string]any, error) {
	out, err := specprojection.Project(c, specprojection.JSONKeys)
	if err != nil {
		return nil, errors.Wrap(err, "project container")
	}
	for _, key := range containerEnvelopeKeys {
		delete(out, key)
	}

	name := c.GetName()
	if name == "" {
		name = defaultName
	}
	out["name"] = name
	out["image"] = ImageReference(c.GetImage())
	if out["env"], err = envVars(c.GetEnv(), envSecretName); err != nil {
		return nil, err
	}
	if envFrom := envFromSources(c.GetEnv()); len(envFrom) > 0 {
		out["envFrom"] = envFrom
	}
	if len(c.GetPorts()) > 0 {
		ports := make([]any, 0, len(c.GetPorts()))
		for _, p := range c.GetPorts() {
			port := map[string]any{"name": p.GetName(), "containerPort": int(p.GetContainerPort())}
			// Kubernetes defaults the protocol to TCP; only an explicit one is
			// written, so the object matches what the API server stores.
			if p.GetProtocol() != "" {
				port["protocol"] = p.GetProtocol()
			}
			if p.GetHostPort() > 0 {
				port["hostPort"] = int(p.GetHostPort())
			}
			if p.GetHostIp() != "" {
				port["hostIP"] = p.GetHostIp()
			}
			ports = append(ports, port)
		}
		out["ports"] = ports
	}
	if len(c.GetVolumeMounts()) > 0 {
		mounts := make([]any, 0, len(c.GetVolumeMounts()))
		for _, vm := range c.GetVolumeMounts() {
			mounts = append(mounts, volumeMount(vm))
		}
		out["volumeMounts"] = mounts
	}
	return out, nil
}

// volumeMount writes one mount as a Kubernetes VolumeMount: its own fields
// under Kubernetes' keys, without the source, which becomes a pod volume
// (mountVolumes).
func volumeMount(vm *kubernetesv1.VolumeMount) map[string]any {
	mount := map[string]any{"name": vm.GetName(), "mountPath": vm.GetMountPath(), "readOnly": vm.GetReadOnly()}
	if vm.GetSubPath() != "" {
		mount["subPath"] = vm.GetSubPath()
	}
	if vm.GetSubPathExpr() != "" {
		mount["subPathExpr"] = vm.GetSubPathExpr()
	}
	if vm.MountPropagation != nil {
		mount["mountPropagation"] = vm.GetMountPropagation()
	}
	if vm.RecursiveReadOnly != nil {
		mount["recursiveReadOnly"] = vm.GetRecursiveReadOnly()
	}
	if len(vm.GetBindMountOptions()) > 0 {
		mount["bindMountOptions"] = stringsAny(vm.GetBindMountOptions())
	}
	return mount
}

// envVars writes a container's environment: the pod-identity variables
// first (HOSTNAME is the pod IP, K8S_POD_ID the pod name), then the declared
// variables and secrets in list order. A literal or remote secret is read
// from the workload's env Secret under its own name; a secretRef reads the
// Secret it names. A valueFrom the platform has not resolved is left out.
func envVars(env *kubernetesv1.ContainerEnv, envSecretName string) ([]any, error) {
	identity := []any{
		map[string]any{"name": "HOSTNAME", "valueFrom": map[string]any{
			"fieldRef": map[string]any{"fieldPath": "status.podIP"},
		}},
		map[string]any{"name": "K8S_POD_ID", "valueFrom": map[string]any{
			"fieldRef": map[string]any{"apiVersion": "v1", "fieldPath": "metadata.name"},
		}},
	}
	declared, err := declaredEnvVars(env, envSecretName)
	if err != nil {
		return nil, err
	}
	return append(identity, declared...), nil
}

// declaredEnvVars writes the variables and secrets a container's env
// declares, in list order, with no pod-identity variables: the form a kind
// uses whose software composes its own environment (KubernetesFlagd).
func declaredEnvVars(env *kubernetesv1.ContainerEnv, envSecretName string) ([]any, error) {
	vars := []any{}
	for _, v := range env.GetVariables() {
		entry := map[string]any{"name": v.GetName()}
		switch src := v.GetSource().(type) {
		case *kubernetesv1.EnvVar_Value:
			entry["value"] = src.Value
		case *kubernetesv1.EnvVar_ConfigMapKeyRef:
			entry["valueFrom"] = map[string]any{"configMapKeyRef": map[string]any{
				"name": src.ConfigMapKeyRef.GetName(), "key": src.ConfigMapKeyRef.GetKey(), "optional": src.ConfigMapKeyRef.GetOptional(),
			}}
		case *kubernetesv1.EnvVar_FieldRef:
			fieldRef := map[string]any{"fieldPath": src.FieldRef.GetFieldPath()}
			if src.FieldRef.GetApiVersion() != "" {
				fieldRef["apiVersion"] = src.FieldRef.GetApiVersion()
			}
			entry["valueFrom"] = map[string]any{"fieldRef": fieldRef}
		case *kubernetesv1.EnvVar_ResourceFieldRef:
			resourceFieldRef := map[string]any{"resource": src.ResourceFieldRef.GetResource()}
			if src.ResourceFieldRef.GetContainerName() != "" {
				resourceFieldRef["containerName"] = src.ResourceFieldRef.GetContainerName()
			}
			if src.ResourceFieldRef.GetDivisor() != "" {
				resourceFieldRef["divisor"] = src.ResourceFieldRef.GetDivisor()
			}
			entry["valueFrom"] = map[string]any{"resourceFieldRef": resourceFieldRef}
		case *kubernetesv1.EnvVar_FileKeyRef:
			fileKeyRef, err := specprojection.Project(src.FileKeyRef, specprojection.JSONKeys)
			if err != nil {
				return nil, errors.Wrapf(err, "project env %s fileKeyRef", v.GetName())
			}
			entry["valueFrom"] = map[string]any{"fileKeyRef": fileKeyRef}
		default:
			// valueFrom: the platform resolves it to a value before any module
			// runs; one still unresolved is left out rather than guessed.
			continue
		}
		vars = append(vars, entry)
	}
	for _, s := range env.GetSecrets() {
		var ref map[string]any
		switch src := s.GetSource().(type) {
		case *kubernetesv1.SecretEnvVar_SecretRef:
			ref = map[string]any{"name": src.SecretRef.GetName(), "key": src.SecretRef.GetKey(), "optional": src.SecretRef.GetOptional()}
		case *kubernetesv1.SecretEnvVar_Value:
			if src.Value == "" {
				continue
			}
			ref = map[string]any{"name": envSecretName, "key": s.GetName()}
		case *kubernetesv1.SecretEnvVar_RemoteRef:
			// The External Secrets Operator syncs it into the env Secret under
			// the env name.
			ref = map[string]any{"name": envSecretName, "key": s.GetName()}
		default:
			continue
		}
		vars = append(vars, map[string]any{"name": s.GetName(), "valueFrom": map[string]any{"secretKeyRef": ref}})
	}
	return vars, nil
}

// envFromSources writes a container's envFrom: whole ConfigMaps and Secrets,
// each with its optional prefix.
func envFromSources(env *kubernetesv1.ContainerEnv) []any {
	var out []any
	for _, e := range env.GetEnvFrom() {
		entry := map[string]any{}
		if e.GetPrefix() != "" {
			entry["prefix"] = e.GetPrefix()
		}
		switch src := e.GetSource().(type) {
		case *kubernetesv1.EnvFromSource_ConfigMapRef:
			entry["configMapRef"] = map[string]any{"name": src.ConfigMapRef.GetName(), "optional": src.ConfigMapRef.GetOptional()}
		case *kubernetesv1.EnvFromSource_SecretRef:
			entry["secretRef"] = map[string]any{"name": src.SecretRef.GetName(), "optional": src.SecretRef.GetOptional()}
		default:
			continue
		}
		out = append(out, entry)
	}
	return out
}
