// Package driftsettings is the rule a drift check reads a refresh by: which of a resource's values
// are settings, and when a setting's two values read the same. A drift check compares what Planton
// recorded at its last apply with what the cloud holds now; a value only the provider computes (a
// timestamp, a resource version, a machine's running state) is never a setting, so it is never
// "changed outside Planton" -- no configuration could have set it, and no apply could put it back.
//
// Each engine applies the rule in its own terms:
//
//   - OpenTofu: the provider's schema (package providerschema) marks an attribute computed and
//     neither optional nor required; PruneComputed removes those from a value before it is
//     compared, at every depth, so a block that went from unset to set reads by its settable
//     children only.
//   - Pulumi: a bridged provider extracts a resource's inputs by the same schema, so a value only
//     the provider computes is in no inputs. PulumiSettingPaths keeps the changed paths the
//     recorded or refreshed inputs hold, and PulumiValues reads each side's value.
//
// A setting the module itself declares it never reconciles -- OpenTofu's lifecycle.ignore_changes,
// Pulumi's ignoreChanges, for a value sent once at create and never read back -- is not drift
// either (TofuIgnoredChanges, DropIgnored, PulumiDropIgnored).
//
// A value the module leaves to the cloud -- an attribute the provider marks optional and computed,
// which the module leaves unset, so the provider keeps whatever the cloud holds -- is not drift when
// a deploy would keep the cloud's value: a VM's ephemeral address, released when the VM stops, is
// one. An ordinary plan of the same input answers it, asked only when a change touches such a
// value (TouchesLeftToTheCloud, PlannedChanges, PruneKeptByDeploy). A value a deploy would change
// stays drift, and so does every deleted resource.
//
// Two readers apply it: the platform's drift check, which reports each changed setting, and the
// catalog's e2e harness, whose REFRESH-CLEAN phase proves a refresh right after an apply finds
// nothing. Neither keeps a rule of its own.
package driftsettings
