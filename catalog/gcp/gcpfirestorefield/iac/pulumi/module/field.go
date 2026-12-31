package module

import (
	"github.com/pkg/errors"
	gcpfirestorefieldv1alpha1 "github.com/plantonhq/planton/catalog/gcp/gcpfirestorefield/v1alpha1"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/firestore"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/projects"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// firestoreField writes one field's settings in a Firestore collection
// group. Firestore never creates or deletes a field: the provider's create
// and update both PATCH the field, and its delete PATCHes the index and
// TTL configuration back to empty (the field returns to its inherited
// indexes and loses its TTL policy). Documents are never touched.
func firestoreField(ctx *pulumi.Context, locals *Locals, gcpProvider *gcp.Provider) error {
	spec := locals.GcpFirestoreField.Spec

	// Enable the Firestore API -- field settings are managed through the
	// Firestore Admin API. disable_on_destroy stays false: resetting one
	// field must never disable the API for everything else in the project.
	firestoreApiArgs := &projects.ServiceArgs{
		Service:                  pulumi.String("firestore.googleapis.com"),
		DisableDependentServices: pulumi.BoolPtr(true),
		DisableOnDestroy:         pulumi.BoolPtr(false),
	}
	if spec.ProjectId.GetValue() != "" {
		firestoreApiArgs.Project = pulumi.String(spec.ProjectId.GetValue())
	}
	createdFirestoreApi, err := projects.NewService(ctx,
		"fsfld-firestore.googleapis.com", firestoreApiArgs, pulumi.Provider(gcpProvider))
	if err != nil {
		return errors.Wrap(err, "failed to enable firestore.googleapis.com api")
	}

	args := &firestore.FieldArgs{
		Collection: pulumi.String(spec.Collection),
		Field:      pulumi.String(spec.Field),
	}

	// Honor the spec contract: an empty project_id falls back to the
	// provider's default project, and an empty database to the provider's
	// own default, "(default)" (omit the args entirely).
	if spec.ProjectId.GetValue() != "" {
		args.Project = pulumi.StringPtr(spec.ProjectId.GetValue())
	}
	if spec.Database.GetValue() != "" {
		args.Database = pulumi.StringPtr(spec.Database.GetValue())
	}

	if indexConfig := fieldIndexConfig(spec.IndexConfig); indexConfig != nil {
		args.IndexConfig = indexConfig
	}
	if ttlConfig := fieldTtlConfig(spec.TtlConfig); ttlConfig != nil {
		args.TtlConfig = ttlConfig
	}

	// Client-side: return once Google accepts the PATCH instead of waiting
	// for the operation that applies it. False stays unset (the provider's
	// own default) so plans stay clean.
	if spec.SkipWait {
		args.SkipWait = pulumi.BoolPtr(true)
	}

	// Destroy-time guard: PREVENT fails the destroy; ABANDON unmanages the
	// field and leaves its settings live. Unset falls back to the provider
	// default (DELETE, which resets the settings).
	if spec.DeletionPolicy != "" {
		args.DeletionPolicy = pulumi.StringPtr(spec.DeletionPolicy)
	}

	createdField, err := firestore.NewField(ctx, "firestore-field", args,
		pulumi.Provider(gcpProvider),
		pulumi.DependsOn([]pulumi.Resource{createdFirestoreApi}),
		// The project, database, collection, field and TTL offset replace
		// the resource. A field's identity is its path, so the new
		// resource is the same Firestore field as the old one: created
		// first (Pulumi's default), the old resource's delete would then
		// reset the settings the new one just wrote. Deleting first resets,
		// then writes -- the order OpenTofu uses by default.
		pulumi.DeleteBeforeReplace(true),
	)
	if err != nil {
		return errors.Wrap(err, "failed to configure firestore field")
	}

	ctx.Export(OpName, createdField.Name)

	return nil
}

// fieldIndexConfig renders the spec's index_config. Unset returns nil, so
// the field keeps its inherited indexes. exempt renders an index_config with
// no indexes, the provider's (and the API's) spelling of "no single-field
// indexes"; exempt itself is the manifest's word and is never sent.
func fieldIndexConfig(indexConfig *gcpfirestorefieldv1alpha1.GcpFirestoreFieldIndexConfig) *firestore.FieldIndexConfigArgs {
	if indexConfig == nil {
		return nil
	}
	args := &firestore.FieldIndexConfigArgs{}
	if indexConfig.GetExempt() {
		return args
	}
	indexes := firestore.FieldIndexConfigIndexArray{}
	for _, index := range indexConfig.Indexes {
		indexArgs := &firestore.FieldIndexConfigIndexArgs{}
		if index.Order != "" {
			indexArgs.Order = pulumi.StringPtr(index.Order)
		}
		if index.ArrayConfig != "" {
			indexArgs.ArrayConfig = pulumi.StringPtr(index.ArrayConfig)
		}
		// Empty leaves the provider's default, COLLECTION.
		if index.QueryScope != "" {
			indexArgs.QueryScope = pulumi.StringPtr(index.QueryScope)
		}
		indexes = append(indexes, indexArgs)
	}
	args.Indexes = indexes
	return args
}

// fieldTtlConfig renders the spec's ttl_config. The block's presence is what
// turns TTL on at the provider, so nil (TTL off) is returned for an unset
// block and for enabled: false. An unset enabled means on: the spec defaults
// it to true, and an IaC input built straight from a manifest carries it
// unset.
func fieldTtlConfig(ttlConfig *gcpfirestorefieldv1alpha1.GcpFirestoreFieldTtlConfig) *firestore.FieldTtlConfigArgs {
	if ttlConfig == nil {
		return nil
	}
	if ttlConfig.Enabled != nil && !ttlConfig.GetEnabled() {
		return nil
	}
	args := &firestore.FieldTtlConfigArgs{}
	// Optional and computed at the provider: empty keeps whatever offset the
	// field already carries, so it is sent only when set.
	if ttlConfig.ExpirationOffset != "" {
		args.ExpirationOffset = pulumi.StringPtr(ttlConfig.ExpirationOffset)
	}
	return args
}
