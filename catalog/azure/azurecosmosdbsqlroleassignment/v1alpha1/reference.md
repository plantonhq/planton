# AzureCosmosdbSqlRoleAssignment

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `azure.planton.dev/v1alpha1`

**AzureCosmosdbSqlRoleAssignmentSpec** defines the configuration for
creating a Cosmos DB SQL (NoSQL) API role assignment: the grant of a
Cosmos data-plane role to a Microsoft Entra principal at a scope inside
one Cosmos DB account.

Cosmos DB carries its own RBAC system, separate from ARM RBAC. An ARM
role assignment (kind AzureRoleAssignment, even Owner) governs MANAGING
the account -- it grants no ability to read or write the documents
inside it. This assignment is how an Entra identity -- a workload's
managed identity, a CI principal, an operator -- gets data access. With
the account's local (key) authentication disabled, these grants are the
ONLY way clients connect: the fully keyless posture.

The three coordinates of every grant:
- **role_definition_id**: WHAT is permitted. A built-in role by its
  well-known ID -- Data Reader `{account-id}/sqlRoleDefinitions/00000000-0000-0000-0000-000000000001`,
  Data Contributor `{account-id}/sqlRoleDefinitions/00000000-0000-0000-0000-000000000002`
  -- or a custom AzureCosmosdbSqlRoleDefinition by reference.
- **principal_id**: WHO receives it (the Entra OBJECT ID of a managed
  identity, service principal, user, or group).
- **scope**: WHERE it applies -- the whole account, one database, or
  one container. Permissions inherit downward.

Assignments are per-account: the scope and the role definition must
both live inside the account this assignment targets (Azure rejects
mismatches at apply). The role binding is updatable in place; every
other coordinate replaces the assignment -- the grant record model.

## Example

```yaml
apiVersion: azure.planton.dev/v1alpha1
kind: AzureCosmosdbSqlRoleAssignment
metadata:
  name: test-cosmos-sql-role-assignment
spec:
  cosmosdbAccountId:
    value: /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/test-rg/providers/Microsoft.DocumentDB/databaseAccounts/planton-hack-cosmos
  # The built-in Data Contributor's well-known ID composed on the
  # account -- exercises the built-in-by-literal path (custom roles
  # reference an AzureCosmosdbSqlRoleDefinition instead).
  roleDefinitionId:
    value: /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/test-rg/providers/Microsoft.DocumentDB/databaseAccounts/planton-hack-cosmos/sqlRoleDefinitions/00000000-0000-0000-0000-000000000002
  principalId:
    value: c3b2a190-8f7e-4d6c-b5a4-93d2c1b0a987
  # Exercises the container-scoped grant shape (least privilege).
  scope:
    value: /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/test-rg/providers/Microsoft.DocumentDB/databaseAccounts/planton-hack-cosmos/dbs/app-data/colls/orders
  # Exercises the pinned-GUID seam.
  name: 7c1de3f8-5a4b-4c2d-9e8f-1a2b3c4d5e6f
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.cosmosdbAccountId` | `string \| valueFrom` | yes |  | AzureCosmosdbAccount (`status.outputs.cosmosdb_account_id`) |
| `spec.roleDefinitionId` | `string \| valueFrom` | yes |  | AzureCosmosdbSqlRoleDefinition (`status.outputs.role_definition_id`) |
| `spec.principalId` | `string \| valueFrom` | yes |  | AzureUserAssignedIdentity (`status.outputs.principal_id`) |
| `spec.scope` | `string \| valueFrom` | yes |  | AzureCosmosdbAccount (`status.outputs.cosmosdb_account_id`) |
| `spec.name` | `string` |  |  |  |

## Field Details

### spec.cosmosdbAccountId

`string | valueFrom` · required

The Cosmos DB account the role assignment lives in, by ARM ID.
References an AzureCosmosdbAccount's cosmosdb_account_id output so the
account and its grants compose in one manifest set. The account must
be a GLOBAL_DOCUMENT_DB (SQL API) account. Fixed at creation.

- references: AzureCosmosdbAccount (`status.outputs.cosmosdb_account_id`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: AzureCosmosdbAccount, name: <that resource's name>, fieldPath: status.outputs.cosmosdb_account_id}}

### spec.roleDefinitionId

`string | valueFrom` · required

The fully-scoped resource ID of the role definition to bind. Defaults
to referencing an AzureCosmosdbSqlRoleDefinition's role_definition_id
output -- the custom-role composition. For the built-in roles (which
exist in every account, no definition resource needed), pass the
well-known ID as a literal composed on the account's ARM ID:
  roleDefinitionId:
    value: /subscriptions/{sub}/resourceGroups/{rg}/providers/Microsoft.DocumentDB/databaseAccounts/{account}/sqlRoleDefinitions/00000000-0000-0000-0000-000000000002
Rebinding to a different definition is an in-place update -- the one
mutable coordinate of the grant.

- references: AzureCosmosdbSqlRoleDefinition (`status.outputs.role_definition_id`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: AzureCosmosdbSqlRoleDefinition, name: <that resource's name>, fieldPath: status.outputs.role_definition_id}}

### spec.principalId

`string | valueFrom` · required

The Microsoft Entra object ID of the principal receiving the role.
This is the OBJECT ID (also called principal ID) -- not the
application (client) ID. Confusing the two is the most common grant
mistake: the assignment succeeds with a client ID but grants nothing,
because no directory object has that object ID.

Defaults to referencing an AzureUserAssignedIdentity's principal_id
output -- the dominant composition (grant a workload's managed
identity access to its data). For users, groups, or externally
managed service principals, pass the object ID as a literal value.
Fixed at creation.

- references: AzureUserAssignedIdentity (`status.outputs.principal_id`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: AzureUserAssignedIdentity, name: <that resource's name>, fieldPath: status.outputs.principal_id}}

### spec.scope

`string | valueFrom` · required

The data-plane path the grant applies at. Three shapes, all inside
the account this assignment targets:
- The whole account: the account's ARM ID (the default reference).
- One database:  `{account-id}/dbs/{database-name}`
- One container: `{account-id}/dbs/{database-name}/colls/{container-name}`

Permissions inherit downward -- an account-scoped grant covers every
database and container. Prefer the narrowest scope that satisfies the
use case (least privilege): grant on the one container an app touches,
not the account. The scope must sit at or below one of the role
definition's assignable_scopes.

Defaults to referencing an AzureCosmosdbAccount's ARM ID. Database- or
container-level scopes are literal values composed on the account ID
(references cannot append path suffixes), e.g.:
  scope:
    value: /subscriptions/{sub}/resourceGroups/{rg}/providers/Microsoft.DocumentDB/databaseAccounts/{account}/dbs/app-data/colls/orders
Fixed at creation.

- references: AzureCosmosdbAccount (`status.outputs.cosmosdb_account_id`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: AzureCosmosdbAccount, name: <that resource's name>, fieldPath: status.outputs.cosmosdb_account_id}}

### spec.name

`string`

A stable UUID for the assignment's ARM resource name. Cosmos
identifies a role assignment by a GUID; when omitted (recommended), one
is chosen at the first deploy and kept on every deploy after. Pin it only when an
externally-defined GUID must be preserved, e.g. recreating an
assignment that other tooling references by its full ARM ID. Changing
a pinned GUID replaces the assignment.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"uuid":true}}

## Outputs

Reference an output from another manifest as `valueFrom: {kind: AzureCosmosdbSqlRoleAssignment, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.role_assignment_id` | `string` | The fully-scoped Azure Resource Manager ID of the role assignment. Format: /subscriptions/{sub}/resourceGroups/{rg}/providers/Microsoft.DocumentDB/databaseAccounts/{account}/sqlRoleAssignments/{guid} |
| `status.outputs.role_assignment_guid` | `string` | The assignment's GUID resource name -- either the pinned spec.name or the GUID generated at deploy time. |
| `status.outputs.cosmosdb_account_name` | `string` | The name of the Cosmos DB account the assignment lives in, parsed from the resolved account ID -- saves consumers a second reference when they need the account/grant pair. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.cosmosdbAccountId` | AzureCosmosdbAccount | `status.outputs.cosmosdb_account_id` |
| `spec.roleDefinitionId` | AzureCosmosdbSqlRoleDefinition | `status.outputs.role_definition_id` |
| `spec.principalId` | AzureUserAssignedIdentity | `status.outputs.principal_id` |
| `spec.scope` | AzureCosmosdbAccount | `status.outputs.cosmosdb_account_id` |

## See Also

- [Overview](../README.md)
