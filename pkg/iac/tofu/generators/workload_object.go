package generators

import (
	"sync"

	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/shared/catalogkind"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// WorkloadObjectVariable is the top-level variable that carries a
// workload-object kind's rendered object into its OpenTofu module.
//
// A kind whose CatalogKindMeta sets kubernetes_workload_object (the five
// workload kinds, flagd) does not describe its Deployment, StatefulSet,
// DaemonSet, Job or CronJob in HCL: pkg/kubernetes/workload renders the whole
// object from the spec, the same renderer the kind's Pulumi module applies.
// RenderTFVars writes it into the tfvars under this name, ProtoToVariablesTF
// declares it (`any`, required, so a runner too old to render it fails
// loudly instead of applying an empty object), and the module applies it
// verbatim with kubectl_manifest. One renderer, so the engines cannot drift.
const WorkloadObjectVariable = "workload_object"

// workloadObjectOf returns the built-in workload object the manifest's kind
// renders, or nil for every other kind. Like the projection flag, it lives on
// the kind enum's CatalogKindMeta. The kind is found from the message's type,
// not its kind field, so an empty instance (the variables generator's input)
// resolves too.
func workloadObjectOf(msg proto.Message) *catalogkind.KubernetesWorkloadObject {
	kind, ok := kindsByMessage()[msg.ProtoReflect().Descriptor().FullName()]
	if !ok {
		return nil
	}
	meta, err := catalogkindreflect.KindMeta(kind)
	if err != nil {
		return nil
	}
	return meta.GetKubernetesWorkloadObject()
}

// kindsByMessage indexes every registered kind by its manifest message.
var kindsByMessage = sync.OnceValue(func() map[protoreflect.FullName]catalogkind.CatalogKind {
	index := map[protoreflect.FullName]catalogkind.CatalogKind{}
	for _, kind := range catalogkindreflect.KindsList() {
		if msg, err := catalogkindreflect.NewInstance(kind); err == nil {
			index[msg.ProtoReflect().Descriptor().FullName()] = kind
		}
	}
	return index
})
