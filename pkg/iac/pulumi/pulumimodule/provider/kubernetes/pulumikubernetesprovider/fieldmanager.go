package pulumikubernetesprovider

import (
	"context"
	"strings"
	"sync"

	"github.com/pkg/errors"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// FieldManager is the name Kubernetes records, in every object's
// managedFields, as the owner of each field a catalog module applies itself.
// It is the same on both engines: the OpenTofu modules set it on every
// kubectl_manifest. One name, distinct from kubectl's default, keeps a
// person's own `kubectl apply --server-side` a separate owner: their partial
// apply can't silently release a field Planton set, and Planton's next apply
// reports a conflict instead of silently taking theirs back. Narrower owners
// sit beside it where a module splits a field off (planton-replicas,
// planton-rollout on OpenTofu). The provider creates an object (without
// upsert) client-side under its fixed "pulumi-kubernetes", and hands those
// fields to this manager on the object's first update.
const FieldManager = "planton"

// patchFieldManagerAnnotation is how pulumi-kubernetes takes a server-side
// apply field manager per resource; without it the provider names each
// resource's manager at random (pulumi-kubernetes-<suffix>). There is no
// provider-wide setting, so a stack transform sets it on every resource.
const patchFieldManagerAnnotation = "pulumi.com/patchFieldManager"

// helmReleaseType is the one Kubernetes resource that applies nothing itself:
// Helm applies the chart's objects, and Helm stays their owner.
const helmReleaseType = "kubernetes:helm.sh/v3:Release"

// registered holds the programs whose transform is in place. A module builds
// its providers through the functions in this package, often several per
// program, and each registers the transform at most once.
var registered sync.Map

// registerFieldManager makes every Kubernetes resource the program creates
// from here on apply under FieldManager. A provider is built before any
// resource that uses it, so registering here reaches every resource a
// catalog module applies.
func registerFieldManager(ctx *pulumi.Context) error {
	if _, loaded := registered.LoadOrStore(ctx, struct{}{}); loaded {
		return nil
	}
	if err := ctx.RegisterResourceTransform(fieldManagerTransform); err != nil {
		registered.Delete(ctx)
		return errors.Wrap(err, "failed to register the Kubernetes field manager transform")
	}
	return nil
}

// fieldManagerTransform sets the field-manager annotation on a Kubernetes
// custom resource (one the provider applies), leaving components (a chart,
// a YAML group: their children are transformed one by one), Helm releases,
// non-Kubernetes resources and a resource that already names its manager
// untouched.
func fieldManagerTransform(_ context.Context, args *pulumi.ResourceTransformArgs) *pulumi.ResourceTransformResult {
	if !args.Custom || !strings.HasPrefix(args.Type, "kubernetes:") || args.Type == helmReleaseType {
		return nil
	}
	props, ok := withFieldManager(args.Props)
	if !ok {
		return nil
	}
	return &pulumi.ResourceTransformResult{Props: props, Opts: args.Opts}
}

// withFieldManager returns props with metadata.annotations carrying the
// field-manager annotation, copying only the maps it changes. It reports
// false when the props have no metadata it can read as a map, or when the
// annotation is already set.
func withFieldManager(props pulumi.Map) (pulumi.Map, bool) {
	metadata, ok := props["metadata"].(pulumi.Map)
	if !ok {
		if props["metadata"] != nil {
			return nil, false
		}
		metadata = pulumi.Map{}
	}
	annotations, ok := metadata["annotations"].(pulumi.Map)
	if !ok {
		if metadata["annotations"] != nil {
			return nil, false
		}
		annotations = pulumi.Map{}
	}
	if _, set := annotations[patchFieldManagerAnnotation]; set {
		return nil, false
	}

	nextAnnotations := make(pulumi.Map, len(annotations)+1)
	for k, v := range annotations {
		nextAnnotations[k] = v
	}
	nextAnnotations[patchFieldManagerAnnotation] = pulumi.String(FieldManager)

	nextMetadata := make(pulumi.Map, len(metadata)+1)
	for k, v := range metadata {
		nextMetadata[k] = v
	}
	nextMetadata["annotations"] = nextAnnotations

	next := make(pulumi.Map, len(props))
	for k, v := range props {
		next[k] = v
	}
	next["metadata"] = nextMetadata
	return next, true
}
