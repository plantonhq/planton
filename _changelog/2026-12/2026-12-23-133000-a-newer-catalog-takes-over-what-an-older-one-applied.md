# A newer catalog takes over what an older one applied

**Area:** the Kubernetes kinds' OpenTofu modules
**Who it is for:** anyone whose Kubernetes resources were deployed by v0.6.98 or earlier

v0.6.99 gave every module one writer's name, `planton`. Older versions had written as `kubectl`, and Kubernetes refuses to let one writer change another's fields unless it is told to. So the first change after an upgrade failed: `Apply failed with 2 conflicts: conflicts with "kubectl": .spec.parentRefs, .spec.rules`.

- **67 `kubectl_manifest` blocks in 60 kinds now set `force_conflicts = true`**, as the other 44 already did. The module declares the whole object, so it owns the whole object.
- **The module generator writes it, and `TestEveryCatalogKubectlManifestAppliesAsPlanton` refuses a block without it.** A waiter that owns no field (`planton-rollout`) is exempt.
- **Proven** with a server-side dry run against a live HTTPRoute an older version applied: refused without the setting, accepted with it.

**Not covered:** a Deployment an older version created through OpenTofu keeps its old pod selector, which Kubernetes never lets anyone change. It has to be replaced once. A field the older version wrote and a newer declaration drops stays on the object, still owned by `kubectl`.
