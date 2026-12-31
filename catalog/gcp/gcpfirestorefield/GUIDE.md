# GcpFirestoreField Guide

The judgment this guide protects: a field is not a resource Firestore creates. It always exists, and this component only owns its settings. Destroy resets them; it never removes anything, and it never touches a document. Treat the component as "who decides how this field is indexed and when its documents expire".

## When to use it (and when not)

Declare one for every field whose settings differ from Firestore's automatic indexes: the collection group's TTL field, a field exempt from indexing, a field that needs a collection-group single-field index, or the `*` wildcard that changes a collection group's defaults. One component per field: settings are keyed by the field's path, so two components naming the same collection and field fight over one object.

Multi-field queries need composite indexes, which are `GcpFirestoreIndex`, not this kind. On an Enterprise-edition database, single-field indexes are `GcpFirestoreIndex` components too; TTL stays here on every edition.

## TTL is a retention policy, not a timer

- Deletion is typically within 24 hours after expiry. A query reads an expired document until it is gone, so a workload that must never see one filters on the timestamp.
- The collection group has one TTL field. Choose the field the application already writes as an absolute expiry, or use `expirationOffset` on a creation timestamp.
- TTL deletes bill as ordinary document deletes on the database.
- A clone or restore does not carry the policy. After a restore into a new database, declare the component again against it, or nothing expires there.

## The settings the manifest spells out

Two settings are spelled by absence on the wire, and the spec gives each a word so a manifest is never an empty block that could mean anything:

- `indexConfig: {exempt: true}` is the API's index configuration with no indexes. A declared `indexConfig` must say `exempt: true` or list indexes; leaving it out keeps the inherited indexes.
- `ttlConfig` turns TTL on; `enabled: false` keeps the block in the manifest while turning TTL off.

## Conventions and gotchas

- Changing the project, database, collection, field, or the TTL offset replaces the component: the provider resets the old settings, then writes the new ones. Because the replacement is the same Firestore field, both modules replace delete-first; a create-first replacement would let the reset undo the new settings.
- The TTL offset is optional and computed at the provider: once an offset is live, removing it from the manifest keeps it. Clear it by applying with `enabled: false`, then turning TTL back on without an offset.
- The provider holds `indexes` as a set, so a repeated entry would vanish; the spec refuses one (an empty `queryScope` counts as `COLLECTION`).
- The `*` field cannot carry a TTL policy; the spec refuses it before deploy.

## On the diagram

Each component renders as its own node hanging off the database. The set of field nodes is the reviewable inventory of a database's retention policies and index exemptions, settings that are otherwise visible only by opening each collection group in the console.

## Pairs well with

- `GcpFirestoreDatabase`: the `database` reference resolves its `database_name` output.
- `GcpFirestoreIndex`: the composite index a query on an exempt field needs.
- `GcpFirestoreBackupSchedule`: the database's protection layer, the other half of a data-lifecycle posture beside TTL.

## Parity accounting

Built for 100% parity with `google_firestore_field` at hashicorp/google 8.7.0 (Pulumi `gcp.firestore.Field`, pulumi-gcp v9). Every argument maps to a spec field; `project` is spelled `project_id`. `ttl_config.enabled` and `index_config.exempt` are the spec's own words, recorded in `iac/provider-parity.yaml` (`exempt` is manifest-only and never forwarded). The module's `google_project_service` is internal plumbing.
