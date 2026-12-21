package workload

import (
	"fmt"
	"strings"
	"testing"

	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	kubernetescronjobv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetescronjob/v1alpha1"
	kubernetesdaemonsetv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdaemonset/v1alpha1"
	kubernetesdeploymentv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdeployment/v1alpha1"
	kubernetesflagdv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesflagd/v1alpha1"
	kubernetesjobv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesjob/v1alpha1"
	kubernetesstatefulsetv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesstatefulset/v1alpha1"
	"github.com/plantonhq/planton/shared"
	"github.com/plantonhq/planton/shared/catalogkind"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"google.golang.org/protobuf/proto"
)

// minimalManifests are one minimal manifest of every kind Render serves.
func minimalManifests() map[catalogkind.CatalogKind]proto.Message {
	md := &shared.CatalogObjectMetadata{Name: "w"}
	return map[catalogkind.CatalogKind]proto.Message{
		catalogkind.CatalogKind_KubernetesDeployment: &kubernetesdeploymentv1alpha1.KubernetesDeployment{Metadata: md, Spec: &kubernetesdeploymentv1alpha1.KubernetesDeploymentSpec{
			Namespace: lit("ns"), Container: &kubernetesdeploymentv1alpha1.KubernetesDeploymentContainer{App: appContainer()},
			Availability: &kubernetesdeploymentv1alpha1.KubernetesDeploymentAvailability{Replicas: ptr(int32(3))},
		}},
		catalogkind.CatalogKind_KubernetesStatefulSet: &kubernetesstatefulsetv1alpha1.KubernetesStatefulSet{Metadata: md, Spec: &kubernetesstatefulsetv1alpha1.KubernetesStatefulSetSpec{
			Namespace: lit("ns"), Container: &kubernetesstatefulsetv1alpha1.KubernetesStatefulSetContainer{App: appContainer()},
			Availability: &kubernetesstatefulsetv1alpha1.KubernetesStatefulSetAvailability{Replicas: ptr(int32(3))},
		}},
		catalogkind.CatalogKind_KubernetesDaemonSet: &kubernetesdaemonsetv1alpha1.KubernetesDaemonSet{Metadata: md, Spec: &kubernetesdaemonsetv1alpha1.KubernetesDaemonSetSpec{
			Namespace: lit("ns"), Container: &kubernetesdaemonsetv1alpha1.KubernetesDaemonSetContainer{App: appContainer()},
		}},
		catalogkind.CatalogKind_KubernetesJob: &kubernetesjobv1alpha1.KubernetesJob{Metadata: md, Spec: &kubernetesjobv1alpha1.KubernetesJobSpec{
			Namespace: lit("ns"), Container: &kubernetesjobv1alpha1.KubernetesJobContainer{App: appContainer()},
		}},
		catalogkind.CatalogKind_KubernetesCronJob: &kubernetescronjobv1alpha1.KubernetesCronJob{Metadata: md, Spec: &kubernetescronjobv1alpha1.KubernetesCronJobSpec{
			Namespace: lit("ns"), Schedule: "0 * * * *",
			JobTemplate: &kubernetescronjobv1alpha1.KubernetesCronJobJobTemplate{Container: &kubernetescronjobv1alpha1.KubernetesCronJobContainer{App: appContainer()}},
		}},
		catalogkind.CatalogKind_KubernetesFlagd: &kubernetesflagdv1alpha1.KubernetesFlagd{Metadata: md, Spec: &kubernetesflagdv1alpha1.KubernetesFlagdSpec{
			Namespace: lit("ns"), Availability: &kubernetesflagdv1alpha1.KubernetesFlagdAvailability{Replicas: ptr(int32(2))},
		}},
	}
}

// Every kind the registry marks with a kubernetes_workload_object renders,
// as exactly the apiVersion and kind the registry names, and no other kind
// claims one Render does not serve. The object never carries replicas.
func TestRender_EveryRegistryWorkloadObject(t *testing.T) {
	manifests := minimalManifests()
	for number := range catalogkind.CatalogKind_name {
		kind := catalogkind.CatalogKind(number)
		want := WorkloadObjectOf(kind)
		manifest, served := manifests[kind]
		if want == nil {
			if served {
				t.Errorf("%s renders a workload object, but the registry names none", kind)
			}
			continue
		}
		if !served {
			t.Errorf("%s sets kubernetes_workload_object %s %s, which Render does not serve", kind, want.GetApiVersion(), want.GetKind())
			continue
		}
		obj, err := Render(manifest)
		if err != nil {
			t.Errorf("%s: %v", kind, err)
			continue
		}
		if obj.APIVersion != want.GetApiVersion() || obj.Kind != want.GetKind() {
			t.Errorf("%s renders %s %s, registry names %s %s", kind, obj.APIVersion, obj.Kind, want.GetApiVersion(), want.GetKind())
		}
		if _, ok := obj.Spec["replicas"]; ok {
			t.Errorf("%s: the object carries spec.replicas; the size is owned outside the object", kind)
		}
		m := obj.Manifest()
		assertJSONValues(t, kind.String(), m)
		if m["apiVersion"] != want.GetApiVersion() || m["kind"] != want.GetKind() || at(t, m, "metadata", "namespace") != "ns" {
			t.Errorf("%s: Manifest() = %v", kind, m)
		}
	}
}

func TestRender_RefusesAnotherMessage(t *testing.T) {
	if _, err := Render(&shared.CatalogObjectMetadata{}); err == nil || !strings.Contains(err.Error(), "does not render a workload object") {
		t.Errorf("got %v", err)
	}
}

func TestManifest_TheWholeObject(t *testing.T) {
	obj := &Object{APIVersion: "apps/v1", Kind: "Deployment", Name: "w", Namespace: "ns",
		Labels: map[string]string{"app": "w"}, Spec: map[string]any{"paused": true}}
	assertJSON(t, "manifest", obj.Manifest(), `{"apiVersion": "apps/v1", "kind": "Deployment",
	  "metadata": {"name": "w", "namespace": "ns", "labels": {"app": "w"}}, "spec": {"paused": true}}`)
	obj.Annotations = map[string]string{"a": "b"}
	assertJSON(t, "annotations", at(t, obj.Manifest(), "metadata", "annotations"), `{"a": "b"}`)
}

// specWithoutTemplate drops the pod template, which the envelope tests cover.
func specWithoutTemplate(t *testing.T, obj *Object, err error) map[string]any {
	t.Helper()
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	out := map[string]any{}
	for k, v := range obj.Spec {
		if k != "template" && k != "jobTemplate" {
			out[k] = v
		}
	}
	return out
}

func TestDeployment_Spec(t *testing.T) {
	d := deploymentWith(nil, appContainer())
	d.Spec.Version = ptr("review-42")
	d.Spec.Availability = &kubernetesdeploymentv1alpha1.KubernetesDeploymentAvailability{
		Replicas:                ptr(int32(4)),
		Strategy:                &kubernetesdeploymentv1alpha1.KubernetesDeploymentStrategy{MaxUnavailable: "0", MaxSurge: "25%"},
		MinReadySeconds:         ptr(int32(10)),
		RevisionHistoryLimit:    ptr(int32(5)),
		ProgressDeadlineSeconds: ptr(int32(600)),
		Paused:                  true,
	}
	obj, err := Render(d)
	assertJSON(t, "spec", specWithoutTemplate(t, obj, err), `{
	  "selector": {"matchLabels": {"app": "checkout", "planton.ai/name": "checkout"}},
	  "strategy": {"type": "RollingUpdate", "rollingUpdate": {"maxUnavailable": 0, "maxSurge": "25%"}},
	  "minReadySeconds": 10, "revisionHistoryLimit": 5, "progressDeadlineSeconds": 600, "paused": true
	}`)
	if obj.Labels[LabelVersion] != "review-42" || at(t, obj.Spec, "template", "metadata", "labels", "version") != "review-42" {
		t.Errorf("the track labels the Deployment and its pods: %v", obj.Labels)
	}
	if obj.Namespace != "shop" || obj.Name != "checkout" || obj.Annotations != nil {
		t.Errorf("identity: %+v", obj)
	}

	d.Spec.Availability.Strategy = &kubernetesdeploymentv1alpha1.KubernetesDeploymentStrategy{Type: "Recreate", MaxSurge: "1"}
	obj, err = Render(d)
	assertJSON(t, "Recreate carries no rollingUpdate", specWithoutTemplate(t, obj, err)["strategy"], `{"type": "Recreate"}`)
}

func TestStatefulSet_Spec(t *testing.T) {
	s := &kubernetesstatefulsetv1alpha1.KubernetesStatefulSet{Metadata: &shared.CatalogObjectMetadata{Name: "db"}, Spec: &kubernetesstatefulsetv1alpha1.KubernetesStatefulSetSpec{
		Namespace: lit("data"),
		Container: &kubernetesstatefulsetv1alpha1.KubernetesStatefulSetContainer{App: appContainer()},
		VolumeClaimTemplates: []*kubernetesstatefulsetv1alpha1.KubernetesStatefulSetVolumeClaimTemplate{{
			Metadata: &kubernetesstatefulsetv1alpha1.KubernetesStatefulSetVolumeClaimTemplateMetadata{
				Name: "data", Labels: map[string]string{"backup": "daily"}, Annotations: map[string]string{"snapshot": "hourly"},
			},
			Spec: &kubernetesv1.KubernetesCoreV1ApiPersistentVolumeClaimSpec{
				AccessModes:      []string{"ReadWriteOnce"},
				StorageClassName: lit("fast-ssd"),
				Resources:        &kubernetesv1.KubernetesCoreV1ApiVolumeResourceRequirements{Requests: map[string]string{"storage": "20Gi"}},
			},
		}},
		UpdateStrategy:      &kubernetesstatefulsetv1alpha1.KubernetesStatefulSetUpdateStrategy{Partition: ptr(int32(2)), MaxUnavailable: "1"},
		PodManagementPolicy: "Parallel",
		PvcRetentionPolicy:  &kubernetesstatefulsetv1alpha1.KubernetesStatefulSetPvcRetentionPolicy{WhenDeleted: "Retain", WhenScaled: "Delete"},
		Ordinals:            &kubernetesstatefulsetv1alpha1.KubernetesStatefulSetOrdinals{Start: ptr(int32(1))},
		Availability:        &kubernetesstatefulsetv1alpha1.KubernetesStatefulSetAvailability{Replicas: ptr(int32(3)), MinReadySeconds: ptr(int32(5)), RevisionHistoryLimit: ptr(int32(2))},
	}}
	obj, err := Render(s)
	assertJSON(t, "spec", specWithoutTemplate(t, obj, err), `{
	  "selector": {"matchLabels": {"app": "db", "planton.ai/name": "db"}},
	  "serviceName": "db",
	  "updateStrategy": {"type": "RollingUpdate", "rollingUpdate": {"partition": 2, "maxUnavailable": 1}},
	  "volumeClaimTemplates": [{
	    "metadata": {"name": "data", "annotations": {"snapshot": "hourly"}, "labels": {
	      "backup": "daily", "app": "db", "planton.ai/resource": "true", "planton.ai/name": "db", "planton.ai/kind": "KubernetesStatefulSet"}},
	    "spec": {"accessModes": ["ReadWriteOnce"], "storageClassName": "fast-ssd", "resources": {"requests": {"storage": "20Gi"}}}
	  }],
	  "podManagementPolicy": "Parallel",
	  "persistentVolumeClaimRetentionPolicy": {"whenDeleted": "Retain", "whenScaled": "Delete"},
	  "ordinals": {"start": 1},
	  "minReadySeconds": 5, "revisionHistoryLimit": 2
	}`)
	assertJSON(t, "restartPolicy", at(t, obj.Spec, "template", "spec", "restartPolicy"), `"Always"`)
}

func TestDaemonSet_Spec(t *testing.T) {
	d := &kubernetesdaemonsetv1alpha1.KubernetesDaemonSet{Metadata: &shared.CatalogObjectMetadata{Name: "agent"}, Spec: &kubernetesdaemonsetv1alpha1.KubernetesDaemonSetSpec{
		Namespace:            lit("ops"),
		Container:            &kubernetesdaemonsetv1alpha1.KubernetesDaemonSetContainer{App: appContainer()},
		UpdateStrategy:       &kubernetesdaemonsetv1alpha1.KubernetesDaemonSetUpdateStrategy{MaxUnavailable: "10%"},
		MinReadySeconds:      ptr(int32(3)),
		RevisionHistoryLimit: ptr(int32(4)),
	}}
	obj, err := Render(d)
	assertJSON(t, "spec", specWithoutTemplate(t, obj, err), `{
	  "selector": {"matchLabels": {"app": "agent", "planton.ai/name": "agent"}},
	  "updateStrategy": {"type": "RollingUpdate", "rollingUpdate": {"maxUnavailable": "10%"}},
	  "minReadySeconds": 3, "revisionHistoryLimit": 4
	}`)
}

func TestJob_Spec(t *testing.T) {
	j := &kubernetesjobv1alpha1.KubernetesJob{Metadata: &shared.CatalogObjectMetadata{Name: "migrate"}, Spec: &kubernetesjobv1alpha1.KubernetesJobSpec{
		Namespace:               lit("ops"),
		Container:               &kubernetesjobv1alpha1.KubernetesJobContainer{App: appContainer()},
		Parallelism:             ptr(int32(2)),
		Completions:             ptr(int32(4)),
		CompletionMode:          ptr("Indexed"),
		BackoffLimit:            ptr(int32(1)),
		BackoffLimitPerIndex:    ptr(uint32(2)),
		MaxFailedIndexes:        ptr(uint32(1)),
		ActiveDeadlineSeconds:   ptr(int64(600)),
		TtlSecondsAfterFinished: ptr(int32(3600)),
		Suspend:                 true,
		PodFailurePolicy: &kubernetesjobv1alpha1.KubernetesJobPodFailurePolicy{Rules: []*kubernetesjobv1alpha1.KubernetesJobPodFailurePolicyRule{
			{Action: "FailJob", OnExitCodes: &kubernetesjobv1alpha1.KubernetesJobPodFailurePolicyOnExitCodes{ContainerName: "app", Operator: "In", Values: []int32{42}}},
			{Action: "Ignore", OnPodConditions: []*kubernetesjobv1alpha1.KubernetesJobPodFailurePolicyOnPodCondition{{Type: "DisruptionTarget"}}},
		}},
		SuccessPolicy:        &kubernetesjobv1alpha1.KubernetesJobSuccessPolicy{Rules: []*kubernetesjobv1alpha1.KubernetesJobSuccessPolicyRule{{SucceededIndexes: "0-1", SucceededCount: ptr(int32(1))}}},
		ManagedBy:            ptr("kueue.x-k8s.io/multikueue"),
		PodReplacementPolicy: ptr("Failed"),
		Scheduling: &kubernetesjobv1alpha1.KubernetesJobSchedulingConfiguration{
			SchedulingPolicy: &kubernetesjobv1alpha1.KubernetesJobPodGroupSchedulingPolicy{Gang: &kubernetesjobv1alpha1.KubernetesJobPodGroupGangSchedulingPolicy{MinCount: ptr(int32(4))}},
		},
	}}
	obj, err := Render(j)
	assertJSON(t, "spec", specWithoutTemplate(t, obj, err), `{
	  "parallelism": 2, "completions": 4, "completionMode": "Indexed", "backoffLimit": 1,
	  "backoffLimitPerIndex": 2, "maxFailedIndexes": 1, "activeDeadlineSeconds": 600,
	  "ttlSecondsAfterFinished": 3600, "suspend": true,
	  "podFailurePolicy": {"rules": [
	    {"action": "FailJob", "onExitCodes": {"containerName": "app", "operator": "In", "values": [42]}},
	    {"action": "Ignore", "onPodConditions": [{"type": "DisruptionTarget", "status": "True"}]}
	  ]},
	  "successPolicy": {"rules": [{"succeededIndexes": "0-1", "succeededCount": 1}]},
	  "managedBy": "kueue.x-k8s.io/multikueue", "podReplacementPolicy": "Failed",
	  "scheduling": {"schedulingPolicy": {"gang": {"minCount": 4}}}
	}`)
	if _, ok := obj.Spec["selector"]; ok {
		t.Error("a Job carries no selector: the Job controller generates its own")
	}
	assertJSON(t, "restartPolicy defaults to Never", at(t, obj.Spec, "template", "spec", "restartPolicy"), `"Never"`)
	j.Spec.RestartPolicy = ptr("OnFailure")
	obj, _ = Render(j)
	assertJSON(t, "restartPolicy as set", at(t, obj.Spec, "template", "spec", "restartPolicy"), `"OnFailure"`)
}

func TestCronJob_Spec(t *testing.T) {
	c := &kubernetescronjobv1alpha1.KubernetesCronJob{Metadata: &shared.CatalogObjectMetadata{Name: "backup"}, Spec: &kubernetescronjobv1alpha1.KubernetesCronJobSpec{
		Namespace:                  lit("ops"),
		Schedule:                   "0 3 * * *",
		TimeZone:                   ptr("Etc/UTC"),
		StartingDeadlineSeconds:    ptr(int64(300)),
		Suspend:                    true,
		SuccessfulJobsHistoryLimit: ptr(int32(1)),
		FailedJobsHistoryLimit:     ptr(int32(2)),
		JobTemplate: &kubernetescronjobv1alpha1.KubernetesCronJobJobTemplate{
			Container:    &kubernetescronjobv1alpha1.KubernetesCronJobContainer{App: appContainer()},
			BackoffLimit: ptr(int32(0)),
			ManagedBy:    ptr("acme.io/controller"),
		},
	}}
	obj, err := Render(c)
	assertJSON(t, "spec", specWithoutTemplate(t, obj, err), `{
	  "schedule": "0 3 * * *", "timeZone": "Etc/UTC", "startingDeadlineSeconds": 300,
	  "concurrencyPolicy": "Forbid", "suspend": true,
	  "successfulJobsHistoryLimit": 1, "failedJobsHistoryLimit": 2
	}`)
	jobTemplate := obj.Spec["jobTemplate"].(map[string]any)
	assertJSON(t, "job labels", at(t, jobTemplate, "metadata", "labels"), `{
	  "app": "backup", "planton.ai/resource": "true", "planton.ai/name": "backup", "planton.ai/kind": "KubernetesCronJob"}`)
	jobSpec := jobTemplate["spec"].(map[string]any)
	assertJSON(t, "job fields", map[string]any{"backoffLimit": jobSpec["backoffLimit"], "managedBy": jobSpec["managedBy"]},
		`{"backoffLimit": 0, "managedBy": "acme.io/controller"}`)
	assertJSON(t, "restartPolicy", at(t, jobSpec, "template", "spec", "restartPolicy"), `"Never"`)

	c.Spec.ConcurrencyPolicy = ptr("Replace")
	obj, _ = Render(c)
	assertJSON(t, "concurrencyPolicy as set", obj.Spec["concurrencyPolicy"], `"Replace"`)
}

// A job template's own labels and annotations land on each run's Job, under
// the workload's labels, and its suspend is the Job's: the CronJob's suspend
// stays the schedule's.
func TestCronJob_JobTemplateMetadataAndSuspend(t *testing.T) {
	c := &kubernetescronjobv1alpha1.KubernetesCronJob{Metadata: &shared.CatalogObjectMetadata{Name: "backup"}, Spec: &kubernetescronjobv1alpha1.KubernetesCronJobSpec{
		Namespace: lit("ops"),
		Schedule:  "0 3 * * *",
		JobTemplate: &kubernetescronjobv1alpha1.KubernetesCronJobJobTemplate{
			Container:   &kubernetescronjobv1alpha1.KubernetesCronJobContainer{App: appContainer()},
			Suspend:     true,
			Labels:      map[string]string{"kueue.x-k8s.io/queue-name": "batch", "app": "hijack"},
			Annotations: map[string]string{"acme.io/owner": "ops"},
		},
	}}
	obj, err := Render(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := obj.Spec["suspend"]; ok {
		t.Error("the job template's suspend is the Job's, never the CronJob's")
	}
	assertJSON(t, "job metadata", at(t, obj.Spec, "jobTemplate", "metadata"), `{
	  "labels": {"app": "backup", "kueue.x-k8s.io/queue-name": "batch", "planton.ai/resource": "true",
	    "planton.ai/name": "backup", "planton.ai/kind": "KubernetesCronJob"},
	  "annotations": {"acme.io/owner": "ops"}
	}`)
	jobSpec := at(t, obj.Spec, "jobTemplate", "spec").(map[string]any)
	assertJSON(t, "job suspend", jobSpec["suspend"], `true`)
	for _, key := range []string{"labels", "annotations"} {
		if _, ok := jobSpec[key]; ok {
			t.Errorf("%s is the job template's metadata, never a JobSpec key", key)
		}
	}
}

func TestFlagd_Deployment(t *testing.T) {
	f := &kubernetesflagdv1alpha1.KubernetesFlagd{Metadata: &shared.CatalogObjectMetadata{Name: "flags", Org: "acme"}, Spec: &kubernetesflagdv1alpha1.KubernetesFlagdSpec{
		Namespace: lit("flags"),
		Container: &kubernetesflagdv1alpha1.KubernetesFlagdContainer{
			Image:           &kubernetesflagdv1alpha1.KubernetesFlagdImage{Fips: true},
			ImagePullPolicy: ptr("Always"),
			Resources:       &kubernetesv1.KubernetesCoreV1ApiResourceRequirements{Limits: map[string]string{"cpu": "500m", "memory": "256Mi", "ephemeral-storage": "1Gi"}},
			Env: &kubernetesv1.ContainerEnv{
				Variables: []*kubernetesv1.EnvVar{
					{Name: "AWS_REGION", Source: &kubernetesv1.EnvVar_Value{Value: "us-east-1"}},
					{Name: "REGION_FROM_CM", Source: &kubernetesv1.EnvVar_ConfigMapKeyRef{ConfigMapKeyRef: &kubernetesv1.ConfigMapKeyRef{Name: "region", Key: "name"}}},
				},
				Secrets: []*kubernetesv1.SecretEnvVar{{Name: "TOKEN", Source: &kubernetesv1.SecretEnvVar_SecretRef{SecretRef: &kubernetesv1.KubernetesSecretKeyRef{Name: "tok", Key: "t"}}}},
			},
			VolumeMounts:    []*kubernetesv1.VolumeMount{{Name: "scratch", MountPath: "/tmp/scratch", EmptyDir: &kubernetesv1.EmptyDirVolumeSource{}}},
			SecurityContext: &kubernetesv1.KubernetesCoreV1ApiSecurityContext{ReadOnlyRootFilesystem: ptr(true)},
			StartupProbe:    &kubernetesv1.KubernetesCoreV1ApiProbe{FailureThreshold: 30},
		},
		Pod: &kubernetesv1.WorkloadPod{
			ServiceAccount:    lit("flag-reader"),
			ImagePullSecrets:  []*foreignkeyv1.StringValueOrRef{lit("pull")},
			Labels:            map[string]string{"team": "platform", "app.kubernetes.io/name": "hijack"},
			Annotations:       map[string]string{"sidecar.istio.io/inject": "false"},
			SecurityContext:   &kubernetesv1.KubernetesCoreV1ApiPodSecurityContext{RunAsNonRoot: ptr(true), FsGroup: ptr(int64(65532))},
			NodeSelector:      map[string]string{"pool": "system"},
			Tolerations:       []*kubernetesv1.KubernetesCoreV1ApiToleration{{Key: "system", Operator: ptr("Exists")}},
			PriorityClassName: lit("platform-critical"),
			Volumes:           []*kubernetesv1.WorkloadVolume{{Name: "extra", EmptyDir: &kubernetesv1.KubernetesCoreV1ApiEmptyDirVolumeSource{}}},
			InitContainers: []*kubernetesv1.WorkloadContainer{{
				Name: "wait", Image: &kubernetesv1.WorkloadContainerImage{Repo: "busybox", Tag: "1.37"},
			}},
		},
		Availability: &kubernetesflagdv1alpha1.KubernetesFlagdAvailability{
			Replicas:        ptr(int32(3)),
			Strategy:        &kubernetesflagdv1alpha1.KubernetesFlagdStrategy{MaxUnavailable: "0", MaxSurge: "25%"},
			MinReadySeconds: ptr(int32(10)),
		},
		Sources: []*kubernetesflagdv1alpha1.KubernetesFlagdSource{{Kind: &kubernetesflagdv1alpha1.KubernetesFlagdSource_ConfigMap{
			ConfigMap: &kubernetesflagdv1alpha1.KubernetesFlagdConfigMapSource{ConfigMapName: lit("release-flags"), Key: lit("flags.json")},
		}}},
		Server: &kubernetesflagdv1alpha1.KubernetesFlagdServer{TlsSecretName: "flagd-tls"},
	}}
	obj, err := Render(f)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONValues(t, "flagd", obj.Manifest())
	if _, ok := obj.Labels["app"]; ok || obj.Labels[LabelResourceKind] != "KubernetesFlagd" {
		t.Errorf("flagd's labels: %v", obj.Labels)
	}
	assertJSON(t, "selector", obj.Spec["selector"], `{"matchLabels": {"app.kubernetes.io/name": "flagd", "app.kubernetes.io/instance": "flags"}}`)
	assertJSON(t, "strategy", obj.Spec["strategy"], `{"type": "RollingUpdate", "rollingUpdate": {"maxUnavailable": 0, "maxSurge": "25%"}}`)
	assertJSON(t, "minReadySeconds", obj.Spec["minReadySeconds"], `10`)
	if _, ok := obj.Spec["replicas"]; ok {
		t.Error("the object never carries replicas: the module applies the size beside it")
	}
	podMeta := at(t, obj.Spec, "template", "metadata").(map[string]any)
	assertJSON(t, "pod labels", podMeta["labels"], `{
	  "team": "platform", "app.kubernetes.io/name": "flagd", "app.kubernetes.io/instance": "flags",
	  "planton.ai/resource": "true", "planton.ai/name": "flags", "planton.ai/kind": "KubernetesFlagd", "planton.ai/organization": "acme"}`)
	if a := podMeta["annotations"].(map[string]any); a["sidecar.istio.io/inject"] != "false" || len(a["checksum/sources"].(string)) != 64 {
		t.Errorf("pod annotations: %v", a)
	}
	spec := at(t, obj.Spec, "template", "spec").(map[string]any)
	container := at(t, spec, "containers", 0).(map[string]any)
	delete(container, "args")
	assertJSON(t, "container", container, `{
	  "name": "flagd", "image": "ghcr.io/open-feature/flagd:v0.17.0-fips", "imagePullPolicy": "Always",
	  "env": [
	    {"name": "FLAGD_SOURCES", "valueFrom": {"secretKeyRef": {"name": "flags-sources", "key": "sources"}}},
	    {"name": "AWS_REGION", "value": "us-east-1"},
	    {"name": "REGION_FROM_CM", "valueFrom": {"configMapKeyRef": {"name": "region", "key": "name", "optional": false}}},
	    {"name": "TOKEN", "valueFrom": {"secretKeyRef": {"name": "tok", "key": "t", "optional": false}}}
	  ],
	  "ports": [
	    {"name": "evaluation", "containerPort": 8013}, {"name": "management", "containerPort": 8014},
	    {"name": "sync", "containerPort": 8015}, {"name": "ofrep", "containerPort": 8016}
	  ],
	  "livenessProbe": {"httpGet": {"path": "/healthz", "port": "management"}, "initialDelaySeconds": 5, "periodSeconds": 10},
	  "readinessProbe": {"httpGet": {"path": "/readyz", "port": "management"}, "initialDelaySeconds": 5, "periodSeconds": 5},
	  "startupProbe": {"failureThreshold": 30},
	  "volumeMounts": [
	    {"name": "source-0", "mountPath": "/etc/flagd/sources/0", "readOnly": true},
	    {"name": "server-tls", "mountPath": "/etc/flagd/tls", "readOnly": true},
	    {"name": "scratch", "mountPath": "/tmp/scratch", "readOnly": false}
	  ],
	  "resources": {"limits": {"cpu": "500m", "memory": "256Mi", "ephemeral-storage": "1Gi"}},
	  "securityContext": {"readOnlyRootFilesystem": true}
	}`)
	delete(spec, "containers")
	delete(spec, "initContainers")
	assertJSON(t, "pod spec", spec, `{
	  "serviceAccountName": "flag-reader", "restartPolicy": "Always",
	  "nodeSelector": {"pool": "system"}, "tolerations": [{"key": "system", "operator": "Exists"}],
	  "priorityClassName": "platform-critical",
	  "securityContext": {"runAsNonRoot": true, "fsGroup": 65532},
	  "volumes": [
	    {"name": "scratch", "emptyDir": {}},
	    {"name": "source-0", "configMap": {"name": "release-flags"}},
	    {"name": "server-tls", "secret": {"secretName": "flagd-tls"}},
	    {"name": "extra", "emptyDir": {}}
	  ],
	  "imagePullSecrets": [{"name": "pull"}]
	}`)
}

// With no container settings, flagd runs Planton's pinned image under the
// sizing its spec declares, as its own ServiceAccount.
func TestFlagd_Defaults(t *testing.T) {
	f := &kubernetesflagdv1alpha1.KubernetesFlagd{Metadata: &shared.CatalogObjectMetadata{Name: "flags"}, Spec: &kubernetesflagdv1alpha1.KubernetesFlagdSpec{
		Namespace: lit("flags"),
		Sources: []*kubernetesflagdv1alpha1.KubernetesFlagdSource{{Kind: &kubernetesflagdv1alpha1.KubernetesFlagdSource_ConfigMap{
			ConfigMap: &kubernetesflagdv1alpha1.KubernetesFlagdConfigMapSource{ConfigMapName: lit("release-flags")},
		}}},
	}}
	obj, err := Render(f)
	if err != nil {
		t.Fatal(err)
	}
	spec := at(t, obj.Spec, "template", "spec").(map[string]any)
	assertJSON(t, "serviceAccountName", spec["serviceAccountName"], `"flags"`)
	container := at(t, spec, "containers", 0).(map[string]any)
	assertJSON(t, "image", container["image"], `"ghcr.io/open-feature/flagd:v0.17.0"`)
	assertJSON(t, "resources", container["resources"], `{"requests": {"cpu": "50m", "memory": "64Mi"}, "limits": {"cpu": "500m", "memory": "256Mi"}}`)
	if _, ok := container["imagePullPolicy"]; ok {
		t.Error("an unset pull policy is Kubernetes' default, never written")
	}
}

// flagd's env Secret gathers the literal secrets of its own container and of
// the pod's init containers, as a workload kind's does.
func TestFlagd_EnvSecrets(t *testing.T) {
	spec := &kubernetesflagdv1alpha1.KubernetesFlagdSpec{
		Container: &kubernetesflagdv1alpha1.KubernetesFlagdContainer{Env: &kubernetesv1.ContainerEnv{
			Secrets: []*kubernetesv1.SecretEnvVar{{Name: "AWS_SECRET_ACCESS_KEY", Source: &kubernetesv1.SecretEnvVar_Value{Value: "k"}}},
		}},
		Pod: &kubernetesv1.WorkloadPod{InitContainers: []*kubernetesv1.WorkloadContainer{{
			Name: "seed", Env: &kubernetesv1.ContainerEnv{Secrets: []*kubernetesv1.SecretEnvVar{{Name: "SEED_TOKEN", Source: &kubernetesv1.SecretEnvVar_Value{Value: "s"}}}},
		}}},
	}
	got := CollectFlagdLiteralEnvSecrets(spec)
	if len(got) != 2 || got["AWS_SECRET_ACCESS_KEY"] != "k" || got["SEED_TOKEN"] != "s" {
		t.Errorf("flagd env secrets: %v", got)
	}
	if got := CollectFlagdLiteralEnvSecrets(&kubernetesflagdv1alpha1.KubernetesFlagdSpec{}); len(got) != 0 {
		t.Errorf("a spec with no container declares no secret: %v", got)
	}
}

// assertJSONValues holds the whole object to JSON values, the only ones the
// tfvars writer accepts.
func assertJSONValues(t *testing.T, where string, v any) {
	t.Helper()
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			assertJSONValues(t, where+"."+k, e)
		}
	case []any:
		for i, e := range x {
			assertJSONValues(t, fmt.Sprintf("%s[%d]", where, i), e)
		}
	case string, float64, bool, nil:
	default:
		t.Errorf("%s holds %T, not a JSON value", where, v)
	}
}
