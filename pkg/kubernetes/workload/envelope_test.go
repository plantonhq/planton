package workload

import (
	"testing"

	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	kubernetesdeploymentv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdeployment/v1alpha1"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func deploymentWith(pod *kubernetesv1.WorkloadPod, app *kubernetesv1.WorkloadContainer, sidecars ...*kubernetesv1.WorkloadContainer) *kubernetesdeploymentv1alpha1.KubernetesDeployment {
	return &kubernetesdeploymentv1alpha1.KubernetesDeployment{
		Metadata: meta("checkout"),
		Spec: &kubernetesdeploymentv1alpha1.KubernetesDeploymentSpec{
			Namespace: lit("shop"),
			Container: &kubernetesdeploymentv1alpha1.KubernetesDeploymentContainer{App: app, Sidecars: sidecars},
			Pod:       pod,
		},
	}
}

func renderPodSpec(t *testing.T, d *kubernetesdeploymentv1alpha1.KubernetesDeployment) map[string]any {
	t.Helper()
	obj, err := Render(d)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	return at(t, obj.Spec, "template", "spec").(map[string]any)
}

// The smallest workload: one app container, named "app", restarting Always,
// its env holding only the pod-identity pair.
func TestEnvelope_MinimalPod(t *testing.T) {
	spec := renderPodSpec(t, deploymentWith(nil, appContainer()))
	assertJSON(t, "pod spec", spec, `{
	  "restartPolicy": "Always",
	  "containers": [{"name": "app", "image": "nginx:1.27", "env": [`+identityEnv+`]}]
	}`)
}

// Every envelope field of the pod and its containers, translated.
func TestEnvelope_EveryTranslation(t *testing.T) {
	app := &kubernetesv1.WorkloadContainer{
		Image: &kubernetesv1.WorkloadContainerImage{Repo: "ghcr.io/acme/api", Tag: "1.2.3", Digest: "sha256:" + sixtyFourHex},
		Ports: []*kubernetesv1.WorkloadContainerPort{
			{Name: "http", ContainerPort: 8080, AppProtocol: "http", ServicePort: 80},
			{Name: "metrics", ContainerPort: 9090, Protocol: ptr("UDP"), HostPort: 9090, HostIp: "10.0.0.1"},
		},
		Env: &kubernetesv1.ContainerEnv{
			Variables: []*kubernetesv1.EnvVar{
				{Name: "MODE", Source: &kubernetesv1.EnvVar_Value{Value: "live"}},
				{Name: "UNRESOLVED", Source: &kubernetesv1.EnvVar_ValueFrom{}},
				{Name: "FROM_CM", Source: &kubernetesv1.EnvVar_ConfigMapKeyRef{ConfigMapKeyRef: &kubernetesv1.ConfigMapKeyRef{Name: "cfg", Key: "mode"}}},
				{Name: "NODE", Source: &kubernetesv1.EnvVar_FieldRef{FieldRef: &kubernetesv1.ObjectFieldRef{FieldPath: "spec.nodeName"}}},
				{Name: "MEM", Source: &kubernetesv1.EnvVar_ResourceFieldRef{ResourceFieldRef: &kubernetesv1.ResourceFieldRef{Resource: "limits.memory", Divisor: "1Mi"}}},
			},
			Secrets: []*kubernetesv1.SecretEnvVar{
				{Name: "DB_PASSWORD", Source: &kubernetesv1.SecretEnvVar_Value{Value: "s3cr3t"}},
				{Name: "TLS_KEY", Source: &kubernetesv1.SecretEnvVar_SecretRef{SecretRef: &kubernetesv1.KubernetesSecretKeyRef{Name: "tls", Key: "key"}}},
			},
			EnvFrom: []*kubernetesv1.EnvFromSource{
				{Prefix: "CFG_", Source: &kubernetesv1.EnvFromSource_ConfigMapRef{ConfigMapRef: &kubernetesv1.ConfigMapRef{Name: "cfg"}}},
				{Source: &kubernetesv1.EnvFromSource_SecretRef{SecretRef: &kubernetesv1.SecretRef{Name: "creds", Optional: true}}},
			},
		},
		VolumeMounts: []*kubernetesv1.VolumeMount{
			{Name: "config", MountPath: "/etc/app", ReadOnly: true, ConfigMap: &kubernetesv1.ConfigMapVolumeSource{Name: "cfg", Key: "app.yaml", DefaultMode: 0o444}},
			{Name: "cert", MountPath: "/etc/tls", Secret: &kubernetesv1.SecretVolumeSource{Name: "tls"}},
			{Name: "sock", MountPath: "/var/run/docker.sock", HostPath: &kubernetesv1.HostPathVolumeSource{Path: "/var/run/docker.sock", Type: "Socket"}},
			{Name: "scratch", MountPath: "/tmp", SubPath: "app", EmptyDir: &kubernetesv1.EmptyDirVolumeSource{Medium: "Memory", SizeLimit: "64Mi"}},
			{Name: "data", MountPath: "/data", Pvc: &kubernetesv1.PvcVolumeSource{ClaimName: "data", ReadOnly: true}},
			{Name: "vault-token", MountPath: "/var/run/vault", ServiceAccountToken: &kubernetesv1.ServiceAccountTokenVolumeSource{Audience: "vault", ExpirationSeconds: 3600}},
			{Name: "ca", MountPath: "/etc/ca", ClusterTrustBundle: &kubernetesv1.ClusterTrustBundleVolumeSource{Name: lit("cluster-ca")}},
			{Name: "id", MountPath: "/etc/id", PodCertificate: &kubernetesv1.PodCertificateVolumeSource{SignerName: "acme.io/signer", KeyType: "ED25519"}},
			{Name: "declared", MountPath: "/declared"},
		},
	}
	sidecar := &kubernetesv1.WorkloadContainer{
		Name:         "proxy",
		Image:        &kubernetesv1.WorkloadContainerImage{Repo: "envoy", Tag: "1.30"},
		VolumeMounts: []*kubernetesv1.VolumeMount{{Name: "scratch", MountPath: "/scratch", EmptyDir: &kubernetesv1.EmptyDirVolumeSource{}}},
	}
	pod := &kubernetesv1.WorkloadPod{
		ServiceAccount:   lit("checkout-identity"),
		ImagePullSecrets: []*foreignkeyv1.StringValueOrRef{lit("shared-pull"), lit("")},
		ImageRegistries:  []*kubernetesv1.WorkloadImageRegistry{{Server: "ghcr.io", Username: "bot", Password: "token"}},
		InitContainers: []*kubernetesv1.WorkloadContainer{{
			Name:  "migrate",
			Image: &kubernetesv1.WorkloadContainerImage{Repo: "ghcr.io/acme/migrate", Digest: "sha256:" + sixtyFourHex},
			Env:   &kubernetesv1.ContainerEnv{Secrets: []*kubernetesv1.SecretEnvVar{{Name: "DB_PASSWORD", Source: &kubernetesv1.SecretEnvVar_Value{Value: "s3cr3t"}}}},
		}},
		Labels:      map[string]string{"azure.workload.identity/use": "true", "app": "hijack"},
		Annotations: map[string]string{"prometheus.io/scrape": "true"},
		Volumes:     []*kubernetesv1.WorkloadVolume{{Name: "declared", EmptyDir: &kubernetesv1.KubernetesCoreV1ApiEmptyDirVolumeSource{}}},
	}
	obj, err := Render(deploymentWith(pod, app, sidecar))
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	assertJSONValues(t, "object", obj.Manifest())
	template := at(t, obj.Spec, "template").(map[string]any)

	assertJSON(t, "template metadata", template["metadata"], `{
	  "labels": {
	    "app": "checkout",
	    "azure.workload.identity/use": "true",
	    "planton.ai/resource": "true",
	    "planton.ai/name": "checkout",
	    "planton.ai/kind": "KubernetesDeployment",
	    "planton.ai/id": "k8sdpl-1",
	    "planton.ai/organization": "acme",
	    "planton.ai/environment": "prod"
	  },
	  "annotations": {"prometheus.io/scrape": "true"}
	}`)

	spec := template["spec"].(map[string]any)
	assertJSON(t, "serviceAccountName", spec["serviceAccountName"], `"checkout-identity"`)
	assertJSON(t, "imagePullSecrets", spec["imagePullSecrets"], `[{"name": "shared-pull"}, {"name": "checkout-image-pull"}]`)
	assertJSON(t, "app container", at(t, spec, "containers", 0), `{
	  "name": "app",
	  "image": "ghcr.io/acme/api:1.2.3@sha256:`+sixtyFourHex+`",
	  "ports": [
	    {"name": "http", "containerPort": 8080},
	    {"name": "metrics", "containerPort": 9090, "protocol": "UDP", "hostPort": 9090, "hostIP": "10.0.0.1"}
	  ],
	  "env": [`+identityEnv+`,
	    {"name": "MODE", "value": "live"},
	    {"name": "FROM_CM", "valueFrom": {"configMapKeyRef": {"name": "cfg", "key": "mode", "optional": false}}},
	    {"name": "NODE", "valueFrom": {"fieldRef": {"fieldPath": "spec.nodeName"}}},
	    {"name": "MEM", "valueFrom": {"resourceFieldRef": {"resource": "limits.memory", "divisor": "1Mi"}}},
	    {"name": "DB_PASSWORD", "valueFrom": {"secretKeyRef": {"name": "checkout-env-secrets", "key": "DB_PASSWORD"}}},
	    {"name": "TLS_KEY", "valueFrom": {"secretKeyRef": {"name": "tls", "key": "key", "optional": false}}}
	  ],
	  "envFrom": [
	    {"prefix": "CFG_", "configMapRef": {"name": "cfg", "optional": false}},
	    {"secretRef": {"name": "creds", "optional": true}}
	  ],
	  "volumeMounts": [
	    {"name": "config", "mountPath": "/etc/app", "readOnly": true},
	    {"name": "cert", "mountPath": "/etc/tls", "readOnly": false},
	    {"name": "sock", "mountPath": "/var/run/docker.sock", "readOnly": false},
	    {"name": "scratch", "mountPath": "/tmp", "readOnly": false, "subPath": "app"},
	    {"name": "data", "mountPath": "/data", "readOnly": false},
	    {"name": "vault-token", "mountPath": "/var/run/vault", "readOnly": false},
	    {"name": "ca", "mountPath": "/etc/ca", "readOnly": false},
	    {"name": "id", "mountPath": "/etc/id", "readOnly": false},
	    {"name": "declared", "mountPath": "/declared", "readOnly": false}
	  ]
	}`)
	assertJSON(t, "sidecar", at(t, spec, "containers", 1), `{
	  "name": "proxy", "image": "envoy:1.30", "env": [`+identityEnv+`],
	  "volumeMounts": [{"name": "scratch", "mountPath": "/scratch", "readOnly": false}]
	}`)
	assertJSON(t, "init containers", spec["initContainers"], `[{
	  "name": "migrate", "image": "ghcr.io/acme/migrate@sha256:`+sixtyFourHex+`",
	  "env": [`+identityEnv+`, {"name": "DB_PASSWORD", "valueFrom": {"secretKeyRef": {"name": "checkout-env-secrets", "key": "DB_PASSWORD"}}}]
	}]`)
	assertJSON(t, "volumes", spec["volumes"], `[
	  {"name": "config", "configMap": {"name": "cfg", "items": [{"key": "app.yaml", "path": "app.yaml"}], "defaultMode": 292}},
	  {"name": "cert", "secret": {"secretName": "tls"}},
	  {"name": "sock", "hostPath": {"path": "/var/run/docker.sock", "type": "Socket"}},
	  {"name": "scratch", "emptyDir": {"medium": "Memory", "sizeLimit": "64Mi"}},
	  {"name": "data", "persistentVolumeClaim": {"claimName": "data", "readOnly": true}},
	  {"name": "vault-token", "projected": {"sources": [{"serviceAccountToken": {"audience": "vault", "path": "token", "expirationSeconds": 3600}}]}},
	  {"name": "ca", "projected": {"sources": [{"clusterTrustBundle": {"name": "cluster-ca", "path": "ca.crt"}}]}},
	  {"name": "id", "projected": {"sources": [{"podCertificate": {"signerName": "acme.io/signer", "keyType": "ED25519", "credentialBundlePath": "credential-bundle.pem"}}]}},
	  {"name": "declared", "emptyDir": {}}
	]`)
	for _, envelope := range []string{"serviceAccount", "imageRegistries", "secretDelivery", "labels", "annotations"} {
		if _, ok := spec[envelope]; ok {
			t.Errorf("envelope key %q leaked into the pod spec", envelope)
		}
	}
}

// Through external-secrets, a container's literal and remote secrets are read
// from <workload>-env-external, the Secret the operator writes.
func TestEnvelope_ExternalSecretDeliveryReadsTheOperatorsSecret(t *testing.T) {
	app := appContainer()
	app.Env = &kubernetesv1.ContainerEnv{Secrets: []*kubernetesv1.SecretEnvVar{
		{Name: "API_KEY", Source: &kubernetesv1.SecretEnvVar_RemoteRef{RemoteRef: &kubernetesv1.SecretEnvRemoteRef{Key: "kv/api"}}},
	}}
	spec := renderPodSpec(t, deploymentWith(externalPod(), app))
	assertJSON(t, "remote secret", at(t, spec, "containers", 0, "env", 2),
		`{"name": "API_KEY", "valueFrom": {"secretKeyRef": {"name": "checkout-env-external", "key": "API_KEY"}}}`)
}

// A field Kubernetes added to the PodSpec or Container reaches the object
// through the exact library with no change here: scheduling gates, pod-level
// resources, a native sidecar (an init container restarting Always), a probe,
// a 64-bit security-context field and any volume source of pod.volumes.
func TestExact_FieldsFlowWithoutRendererChanges(t *testing.T) {
	app := appContainer()
	app.LivenessProbe = &kubernetesv1.KubernetesCoreV1ApiProbe{
		HttpGet:       &kubernetesv1.KubernetesCoreV1ApiHTTPGetAction{Path: "/healthz", Port: "8080"},
		PeriodSeconds: 10,
	}
	app.ImagePullPolicy = ptr("IfNotPresent")
	app.Command = []string{"/api"}
	app.Resources = &kubernetesv1.KubernetesCoreV1ApiResourceRequirements{Requests: map[string]string{"cpu": "100m"}}
	pod := &kubernetesv1.WorkloadPod{
		SchedulingGates:               []*kubernetesv1.KubernetesCoreV1ApiPodSchedulingGate{{Name: "acme.io/quota"}},
		Resources:                     &kubernetesv1.KubernetesCoreV1ApiResourceRequirements{Limits: map[string]string{"memory": "1Gi"}},
		SecurityContext:               &kubernetesv1.KubernetesCoreV1ApiPodSecurityContext{FsGroup: ptr(int64(2000)), SupplementalGroups: []int64{3000}},
		Tolerations:                   []*kubernetesv1.KubernetesCoreV1ApiToleration{{Key: "dedicated", Operator: ptr("Exists"), TolerationSeconds: ptr(int64(60))}},
		NodeSelector:                  map[string]string{"tier": "general"},
		PriorityClassName:             lit("critical"),
		HostPid:                       true,
		TerminationGracePeriodSeconds: ptr(int64(45)),
		InitContainers: []*kubernetesv1.WorkloadContainer{{
			Name: "log-shipper", Image: &kubernetesv1.WorkloadContainerImage{Repo: "fluent-bit", Tag: "3"}, RestartPolicy: ptr("Always"),
		}},
		Volumes: []*kubernetesv1.WorkloadVolume{{
			Name: "cache", Nfs: &kubernetesv1.KubernetesCoreV1ApiNFSVolumeSource{Server: "nfs.acme.internal", Path: "/cache"},
		}, {
			Name: "scratch", Ephemeral: &kubernetesv1.WorkloadEphemeralVolumeSource{VolumeClaimTemplate: &kubernetesv1.WorkloadVolumeClaimTemplate{
				Metadata: &kubernetesv1.WorkloadVolumeClaimTemplateMetadata{Labels: map[string]string{"cost-center": "search"}, Annotations: map[string]string{"backup": "skip"}},
				Spec:     &kubernetesv1.KubernetesCoreV1ApiPersistentVolumeClaimSpec{AccessModes: []string{"ReadWriteOnce"}},
			}},
		}},
	}
	spec := renderPodSpec(t, deploymentWith(pod, app))
	assertJSON(t, "schedulingGates", spec["schedulingGates"], `[{"name": "acme.io/quota"}]`)
	assertJSON(t, "pod resources", spec["resources"], `{"limits": {"memory": "1Gi"}}`)
	assertJSON(t, "securityContext", spec["securityContext"], `{"fsGroup": 2000, "supplementalGroups": [3000]}`)
	assertJSON(t, "tolerations", spec["tolerations"], `[{"key": "dedicated", "operator": "Exists", "tolerationSeconds": 60}]`)
	assertJSON(t, "nodeSelector", spec["nodeSelector"], `{"tier": "general"}`)
	assertJSON(t, "priorityClassName", spec["priorityClassName"], `"critical"`)
	assertJSON(t, "hostPID", spec["hostPID"], `true`)
	assertJSON(t, "terminationGracePeriodSeconds", spec["terminationGracePeriodSeconds"], `45`)
	assertJSON(t, "native sidecar", at(t, spec, "initContainers", 0, "restartPolicy"), `"Always"`)
	assertJSON(t, "volumes", spec["volumes"], `[
	  {"name": "cache", "nfs": {"server": "nfs.acme.internal", "path": "/cache"}},
	  {"name": "scratch", "ephemeral": {"volumeClaimTemplate": {
	    "metadata": {"labels": {"cost-center": "search"}, "annotations": {"backup": "skip"}},
	    "spec": {"accessModes": ["ReadWriteOnce"]}}}}
	]`)
	container := at(t, spec, "containers", 0).(map[string]any)
	assertJSON(t, "probe", container["livenessProbe"], `{"httpGet": {"path": "/healthz", "port": 8080}, "periodSeconds": 10}`)
	assertJSON(t, "imagePullPolicy", container["imagePullPolicy"], `"IfNotPresent"`)
	assertJSON(t, "command", container["command"], `["/api"]`)
	assertJSON(t, "container resources", container["resources"], `{"requests": {"cpu": "100m"}}`)
}

const sixtyFourHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// A mount's own VolumeMount fields and an env file's key reach the container
// under Kubernetes' keys; a mount that sets none of them carries none.
func TestEnvelope_MountFieldsAndEnvFileKeys(t *testing.T) {
	app := appContainer()
	app.VolumeMounts = []*kubernetesv1.VolumeMount{
		{
			Name: "plugins", MountPath: "/plugins", ReadOnly: true, SubPathExpr: "$(POD_NAME)",
			MountPropagation: ptr("None"), RecursiveReadOnly: ptr("IfPossible"), BindMountOptions: []string{"noexec", "nosuid"},
			EmptyDir: &kubernetesv1.EmptyDirVolumeSource{},
		},
		{Name: "plain", MountPath: "/plain", EmptyDir: &kubernetesv1.EmptyDirVolumeSource{}},
	}
	app.Env = &kubernetesv1.ContainerEnv{Variables: []*kubernetesv1.EnvVar{
		{Name: "CACHE_DIR", Source: &kubernetesv1.EnvVar_FileKeyRef{FileKeyRef: &kubernetesv1.KubernetesCoreV1ApiFileKeySelector{
			VolumeName: "plugins", Path: "app.env", Key: "CACHE_DIR", Optional: ptr(true),
		}}},
	}}
	container := at(t, renderPodSpec(t, deploymentWith(nil, app)), "containers", 0)
	assertJSON(t, "volume mounts", at(t, container, "volumeMounts"), `[
	  {"name": "plugins", "mountPath": "/plugins", "readOnly": true, "subPathExpr": "$(POD_NAME)",
	   "mountPropagation": "None", "recursiveReadOnly": "IfPossible", "bindMountOptions": ["noexec", "nosuid"]},
	  {"name": "plain", "mountPath": "/plain", "readOnly": false}
	]`)
	assertJSON(t, "env", at(t, container, "env"), `[`+identityEnv+`,
	  {"name": "CACHE_DIR", "valueFrom": {"fileKeyRef": {"volumeName": "plugins", "path": "app.env", "key": "CACHE_DIR", "optional": true}}}
	]`)
}
