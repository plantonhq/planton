package workload

import (
	"strconv"
	"strings"

	"github.com/pkg/errors"
	kubernetescronjobv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetescronjob/v1alpha1"
	kubernetesdaemonsetv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdaemonset/v1alpha1"
	kubernetesdeploymentv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdeployment/v1alpha1"
	kubernetesjobv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesjob/v1alpha1"
	kubernetesstatefulsetv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesstatefulset/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/specprojection"
	"github.com/plantonhq/planton/shared/catalogkind"
	"google.golang.org/protobuf/proto"
)

// DeploymentLabels are a KubernetesDeployment's labels: Labels plus its
// track (spec.version) when set.
func DeploymentLabels(m *kubernetesdeploymentv1alpha1.KubernetesDeployment) map[string]string {
	labels := Labels(catalogkind.CatalogKind_KubernetesDeployment.String(), m.GetMetadata())
	if v := m.GetSpec().GetVersion(); v != "" {
		labels[LabelVersion] = v
	}
	return labels
}

func renderDeployment(m *kubernetesdeploymentv1alpha1.KubernetesDeployment) (*Object, error) {
	name := m.GetMetadata().GetName()
	spec := m.GetSpec()
	labels := DeploymentLabels(m)
	template, err := renderPodTemplate(podTemplateInput{
		workloadName:  name,
		pod:           spec.GetPod(),
		app:           spec.GetContainer().GetApp(),
		sidecars:      spec.GetContainer().GetSidecars(),
		labels:        labels,
		restartPolicy: restartAlways,
	})
	if err != nil {
		return nil, err
	}
	out := map[string]any{
		"selector": matchLabels(SelectorLabels(name)),
		"template": template,
	}
	if a := spec.GetAvailability(); a != nil {
		if s := a.GetStrategy(); s != nil {
			out["strategy"] = rolloutStrategy(s.GetType(), map[string]any{
				"maxUnavailable": intOrString(s.GetMaxUnavailable()),
				"maxSurge":       intOrString(s.GetMaxSurge()),
			})
		}
		setInt32(out, "minReadySeconds", a.MinReadySeconds)
		setInt32(out, "revisionHistoryLimit", a.RevisionHistoryLimit)
		setInt32(out, "progressDeadlineSeconds", a.ProgressDeadlineSeconds)
		if a.GetPaused() {
			out["paused"] = true
		}
	}
	return &Object{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Name:       name,
		Namespace:  spec.GetNamespace().GetValue(),
		Labels:     labels,
		Spec:       out,
	}, nil
}

func renderStatefulSet(m *kubernetesstatefulsetv1alpha1.KubernetesStatefulSet) (*Object, error) {
	name := m.GetMetadata().GetName()
	spec := m.GetSpec()
	labels := Labels(catalogkind.CatalogKind_KubernetesStatefulSet.String(), m.GetMetadata())
	template, err := renderPodTemplate(podTemplateInput{
		workloadName:  name,
		pod:           spec.GetPod(),
		app:           spec.GetContainer().GetApp(),
		sidecars:      spec.GetContainer().GetSidecars(),
		labels:        labels,
		restartPolicy: restartAlways,
	})
	if err != nil {
		return nil, err
	}
	out := map[string]any{
		"selector": matchLabels(SelectorLabels(name)),
		"template": template,
		// The governing Service, the source of each replica's stable DNS
		// name; the module creates it under the resource's name.
		"serviceName": name,
	}
	if s := spec.GetUpdateStrategy(); s != nil {
		rolling := map[string]any{"maxUnavailable": intOrString(s.GetMaxUnavailable())}
		if s.Partition != nil {
			rolling["partition"] = int(s.GetPartition())
		}
		out["updateStrategy"] = rolloutStrategy(s.GetType(), rolling)
	}
	if templates := spec.GetVolumeClaimTemplates(); len(templates) > 0 {
		claims := make([]any, 0, len(templates))
		for _, t := range templates {
			claimSpec, err := specprojection.Project(t.GetSpec(), specprojection.JSONKeys)
			if err != nil {
				return nil, errors.Wrapf(err, "project volume claim template %s", t.GetMetadata().GetName())
			}
			metadata := map[string]any{
				"name":   t.GetMetadata().GetName(),
				"labels": podLabels(labels, t.GetMetadata().GetLabels()),
			}
			if a := t.GetMetadata().GetAnnotations(); len(a) > 0 {
				metadata["annotations"] = stringMapAny(a)
			}
			claims = append(claims, map[string]any{"metadata": metadata, "spec": claimSpec})
		}
		out["volumeClaimTemplates"] = claims
	}
	if p := spec.GetPodManagementPolicy(); p != "" {
		out["podManagementPolicy"] = p
	}
	if r := spec.GetPvcRetentionPolicy(); r != nil {
		retention := map[string]any{}
		if r.GetWhenDeleted() != "" {
			retention["whenDeleted"] = r.GetWhenDeleted()
		}
		if r.GetWhenScaled() != "" {
			retention["whenScaled"] = r.GetWhenScaled()
		}
		out["persistentVolumeClaimRetentionPolicy"] = retention
	}
	if o := spec.GetOrdinals(); o != nil && o.Start != nil {
		out["ordinals"] = map[string]any{"start": int(o.GetStart())}
	}
	if a := spec.GetAvailability(); a != nil {
		setInt32(out, "minReadySeconds", a.MinReadySeconds)
		setInt32(out, "revisionHistoryLimit", a.RevisionHistoryLimit)
	}
	return &Object{
		APIVersion: "apps/v1",
		Kind:       "StatefulSet",
		Name:       name,
		Namespace:  spec.GetNamespace().GetValue(),
		Labels:     labels,
		Spec:       out,
	}, nil
}

func renderDaemonSet(m *kubernetesdaemonsetv1alpha1.KubernetesDaemonSet) (*Object, error) {
	name := m.GetMetadata().GetName()
	spec := m.GetSpec()
	labels := Labels(catalogkind.CatalogKind_KubernetesDaemonSet.String(), m.GetMetadata())
	template, err := renderPodTemplate(podTemplateInput{
		workloadName:  name,
		pod:           spec.GetPod(),
		app:           spec.GetContainer().GetApp(),
		sidecars:      spec.GetContainer().GetSidecars(),
		labels:        labels,
		restartPolicy: restartAlways,
	})
	if err != nil {
		return nil, err
	}
	out := map[string]any{
		"selector": matchLabels(SelectorLabels(name)),
		"template": template,
	}
	if s := spec.GetUpdateStrategy(); s != nil {
		out["updateStrategy"] = rolloutStrategy(s.GetType(), map[string]any{
			"maxUnavailable": intOrString(s.GetMaxUnavailable()),
			"maxSurge":       intOrString(s.GetMaxSurge()),
		})
	}
	setInt32(out, "minReadySeconds", spec.MinReadySeconds)
	setInt32(out, "revisionHistoryLimit", spec.RevisionHistoryLimit)
	return &Object{
		APIVersion: "apps/v1",
		Kind:       "DaemonSet",
		Name:       name,
		Namespace:  spec.GetNamespace().GetValue(),
		Labels:     labels,
		Spec:       out,
	}, nil
}

// jobEnvelopeKeys are the keys of a Job kind's spec (or a CronJob's
// job_template) that are Planton's envelope, not JobSpec fields: the
// namespace, the containers, the pod, the restart policy, which belongs to the
// pod template, and a job template's labels and annotations, which belong to
// its metadata. Every other key IS a JobSpec field under Kubernetes'
// own key and is taken from the spec's projection as it is, so a field the
// proto gains reaches the object with no change here.
var jobEnvelopeKeys = map[string]bool{
	"namespace": true, "createNamespace": true, "container": true, "pod": true, "restartPolicy": true,
	"labels": true, "annotations": true,
}

// renderJobSpec writes a JobSpec from the message holding the Job fields
// (KubernetesJobSpec or KubernetesCronJobJobTemplate) and its pod template.
// No selector: the Job controller generates its own unique one.
func renderJobSpec(fields proto.Message, template map[string]any) (map[string]any, error) {
	projected, err := specprojection.Project(fields, specprojection.JSONKeys)
	if err != nil {
		return nil, errors.Wrap(err, "project the job fields")
	}
	out := map[string]any{"template": template}
	for key, v := range projected {
		if !jobEnvelopeKeys[key] {
			out[key] = v
		}
	}
	// A pod-condition pattern's status is required by Kubernetes; the spec
	// documents "True" as its default.
	if policy, ok := out["podFailurePolicy"].(map[string]any); ok {
		rules, _ := policy["rules"].([]any)
		for _, rule := range rules {
			conditions, _ := rule.(map[string]any)["onPodConditions"].([]any)
			for _, c := range conditions {
				if condition, ok := c.(map[string]any); ok {
					if _, set := condition["status"]; !set {
						condition["status"] = "True"
					}
				}
			}
		}
	}
	return out, nil
}

// jobRestartPolicy defaults a Job pod's restart policy to Never: one pod per
// attempt, so a failed pod stays for inspection, and podFailurePolicy
// requires it.
func jobRestartPolicy(policy string) string {
	if policy == "" {
		return restartNever
	}
	return policy
}

func renderJob(m *kubernetesjobv1alpha1.KubernetesJob) (*Object, error) {
	name := m.GetMetadata().GetName()
	spec := m.GetSpec()
	labels := Labels(catalogkind.CatalogKind_KubernetesJob.String(), m.GetMetadata())
	template, err := renderPodTemplate(podTemplateInput{
		workloadName:  name,
		pod:           spec.GetPod(),
		app:           spec.GetContainer().GetApp(),
		sidecars:      spec.GetContainer().GetSidecars(),
		labels:        labels,
		restartPolicy: jobRestartPolicy(spec.GetRestartPolicy()),
	})
	if err != nil {
		return nil, err
	}
	out, err := renderJobSpec(spec, template)
	if err != nil {
		return nil, err
	}
	return &Object{
		APIVersion: "batch/v1",
		Kind:       "Job",
		Name:       name,
		Namespace:  spec.GetNamespace().GetValue(),
		Labels:     labels,
		Spec:       out,
	}, nil
}

// cronJobEnvelopeKeys are the keys of a CronJob kind's spec that are not
// CronJobSpec fields taken as they are: the namespace, and the job template
// and concurrency policy, which are rendered apart (the policy has a
// default of its own). Every other key is a CronJobSpec field under
// Kubernetes' own key.
var cronJobEnvelopeKeys = map[string]bool{
	"namespace": true, "createNamespace": true, "jobTemplate": true, "concurrencyPolicy": true,
}

func renderCronJob(m *kubernetescronjobv1alpha1.KubernetesCronJob) (*Object, error) {
	name := m.GetMetadata().GetName()
	spec := m.GetSpec()
	jobTemplate := spec.GetJobTemplate()
	labels := Labels(catalogkind.CatalogKind_KubernetesCronJob.String(), m.GetMetadata())
	template, err := renderPodTemplate(podTemplateInput{
		workloadName:  name,
		pod:           jobTemplate.GetPod(),
		app:           jobTemplate.GetContainer().GetApp(),
		sidecars:      jobTemplate.GetContainer().GetSidecars(),
		labels:        labels,
		restartPolicy: jobRestartPolicy(jobTemplate.GetRestartPolicy()),
	})
	if err != nil {
		return nil, err
	}
	jobSpec, err := renderJobSpec(jobTemplate, template)
	if err != nil {
		return nil, err
	}
	projected, err := specprojection.Project(spec, specprojection.JSONKeys)
	if err != nil {
		return nil, errors.Wrap(err, "project the cron job spec")
	}
	// Each run's Job carries the workload's labels over the template's own,
	// like a pod template's.
	jobMetadata := map[string]any{"labels": podLabels(labels, jobTemplate.GetLabels())}
	if annotations := jobTemplate.GetAnnotations(); len(annotations) > 0 {
		jobMetadata["annotations"] = stringMapAny(annotations)
	}
	out := map[string]any{
		"jobTemplate": map[string]any{
			"metadata": jobMetadata,
			"spec":     jobSpec,
		},
	}
	for key, v := range projected {
		if !cronJobEnvelopeKeys[key] {
			out[key] = v
		}
	}
	// Forbid, not Kubernetes' Allow: overlapping runs (two backups writing
	// one target, two migrations racing) are the classic scheduled-workload
	// incident, so the spec documents Forbid as the default.
	concurrency := spec.GetConcurrencyPolicy()
	if concurrency == "" {
		concurrency = "Forbid"
	}
	out["concurrencyPolicy"] = concurrency
	return &Object{
		APIVersion: "batch/v1",
		Kind:       "CronJob",
		Name:       name,
		Namespace:  spec.GetNamespace().GetValue(),
		Labels:     labels,
		Spec:       out,
	}, nil
}

func matchLabels(labels map[string]string) map[string]any {
	return map[string]any{"matchLabels": stringMapAny(labels)}
}

// rolloutStrategy writes a Deployment's strategy or a StatefulSet's or
// DaemonSet's updateStrategy: its type (RollingUpdate when unset), and the
// rollingUpdate block holding whichever of rolling's values are set. Any
// other type carries no rollingUpdate block, which the API server refuses
// beside it.
func rolloutStrategy(strategyType string, rolling map[string]any) map[string]any {
	if strategyType == "" {
		strategyType = "RollingUpdate"
	}
	out := map[string]any{"type": strategyType}
	if strategyType != "RollingUpdate" {
		return out
	}
	set := map[string]any{}
	for k, v := range rolling {
		if v != nil {
			set[k] = v
		}
	}
	if len(set) > 0 {
		out["rollingUpdate"] = set
	}
	return out
}

// intOrString writes a Kubernetes IntOrString: a whole number as a number,
// anything else (a percentage) as a string, and nothing for "".
func intOrString(value string) any {
	if value == "" {
		return nil
	}
	if !strings.HasSuffix(value, "%") {
		if n, err := strconv.Atoi(value); err == nil {
			return n
		}
	}
	return value
}

func setInt32(out map[string]any, key string, value *int32) {
	if value != nil {
		out[key] = int(*value)
	}
}
