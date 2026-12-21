package module

import (
	"fmt"

	kubernetesflagdv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesflagd/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/flagdconfig"
	"github.com/plantonhq/planton/pkg/kubernetes/workload"
)

// Locals holds computed values derived from the IaC input. Every resolution
// has an exact twin in the Terraform module's locals.tf.
type Locals struct {
	Spec *kubernetesflagdv1alpha1.KubernetesFlagdSpec

	// Labels: the Planton governance labels, stamped on every object.
	Labels map[string]string

	// SelectorLabels select the flagd pods (Deployment, Service, PDB and
	// self-spreading topology constraints).
	SelectorLabels map[string]string

	// Object is flagd's Deployment as pkg/kubernetes/workload renders it.
	Object *workload.Object

	Name      string
	Namespace string

	ServiceAccountName   string
	CreateServiceAccount bool

	Port           int
	ManagementPort int
	SyncPort       int
	OfrepPort      int

	Config *flagdconfig.Config

	SourcesSecretName  string
	FlagReaderName     string
	ServiceMonitorName string

	// EnvSecretName is the Secret the containers' env.secrets read from, and
	// ImagePullSecretName/Data the login pod.image_registries declares, the
	// same Secrets a KubernetesDeployment's module writes.
	EnvSecretName       string
	ImagePullSecretName string
	ImagePullSecretData map[string]string

	EvaluationEndpoint string
	SyncEndpoint       string
	OfrepEndpoint      string
	ManagementEndpoint string
	PortForwardCommand string
}

func initializeLocals(iacInput *kubernetesflagdv1alpha1.KubernetesFlagdIacInput) (*Locals, error) {
	target := iacInput.Target
	spec := target.Spec
	name := target.Metadata.Name
	namespace := spec.Namespace.GetValue()

	// flagd's Deployment, rendered once for both engines (pkg/kubernetes/workload);
	// every other object this module creates carries its labels.
	object, err := workload.Render(target)
	if err != nil {
		return nil, err
	}
	cfg, err := flagdconfig.Build(spec, namespace)
	if err != nil {
		return nil, err
	}
	port, managementPort, syncPort, ofrepPort := flagdconfig.Ports(spec)

	imagePullSecretData, err := workload.ImagePullSecretData(spec.GetPod())
	if err != nil {
		return nil, err
	}

	serviceAccountName := flagdconfig.ServiceAccountName(name, spec)
	host := fmt.Sprintf("%s.%s.svc.cluster.local", name, namespace)
	return &Locals{
		Spec:                 spec,
		Object:               object,
		Labels:               object.Labels,
		SelectorLabels:       flagdconfig.SelectorLabels(name),
		Name:                 name,
		Namespace:            namespace,
		ServiceAccountName:   serviceAccountName,
		CreateServiceAccount: spec.GetPod().GetServiceAccount().GetValue() == "",
		Port:                 port,
		ManagementPort:       managementPort,
		SyncPort:             syncPort,
		OfrepPort:            ofrepPort,
		Config:               cfg,
		SourcesSecretName:    flagdconfig.SourcesSecretName(name),
		FlagReaderName:       name + flagdconfig.FlagReaderSuffix,
		ServiceMonitorName:   name + flagdconfig.ServiceMonitorSuffix,
		EnvSecretName:        workload.EnvSecretName(name, spec.GetPod()),
		ImagePullSecretName:  workload.ImagePullSecretName(name),
		ImagePullSecretData:  imagePullSecretData,
		EvaluationEndpoint:   fmt.Sprintf("%s:%d", host, port),
		SyncEndpoint:         fmt.Sprintf("%s:%d", host, syncPort),
		OfrepEndpoint:        fmt.Sprintf("http://%s:%d", host, ofrepPort),
		ManagementEndpoint:   fmt.Sprintf("http://%s:%d", host, managementPort),
		PortForwardCommand:   fmt.Sprintf("kubectl port-forward -n %s svc/%s %d:%d", namespace, name, ofrepPort, ofrepPort),
	}, nil
}
