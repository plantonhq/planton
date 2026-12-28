# CatalogKindProofRecord

What live runs proved about one kind, written by the prover to `catalog/<provider>/<kind>/e2e/proof.yaml` and never by hand.

A proof says that an identity holding exactly the kind's `iac/permissions.yaml` (nothing more) deployed and destroyed the kind on one engine, against one module digest; whether a second act updated it, and how (`update_act`: changed in place, replaced, updated without being observed, or not at all); and whether the resource then imported the way someone adopting it would. It is the output of a run; the kind's `e2e/profile.yaml` is the run's input.

## Who reads it

- **The catalog bundle** (`pkg/catalogbundle`) computes each kind's verdict from it: verified, verified for its default shape, stale, or not verified with the reason. Every reader of the catalog (MCP, `planton explain`, the console, the deploy plan) shows that verdict.
- **The prover** (`make e2e-prove`) writes it after a passing run, beside flipping the proven groups' `provenance` in `iac/permissions.yaml`.

## What makes a proof stale

A proof names the module digest it ran (`pkg/downloads/modulefiles`, the same digest a release's module manifest records). When the module's bytes move, from a module change or a provider pin moving its lock file, the verdict reads stale until the next run. A permission removed from the manifest after the proof also makes it stale; a permission added never does, since what was enough stays enough.
