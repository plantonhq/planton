# OpenFGA Relationship Tuple

Deploy OpenFGA relationship tuples declaratively through Planton.

## Overview

A **relationship tuple** in OpenFGA is the fundamental unit of authorization data. It represents a relationship between a user (or userset) and an object through a specific relation. When combined with an authorization model, tuples determine whether access is granted.

Each tuple consists of:

- **User**: Who is being granted access (e.g., `user:anne`, `group:engineering#member`)
- **Relation**: The type of access (e.g., `viewer`, `editor`, `owner`)
- **Object**: What is being accessed (e.g., `document:budget-2024`, `folder:reports`)
- **Condition** (optional): Dynamic rules evaluated at check time

## Important Notes

**OpenTofu or Terraform**: OpenFGA only has a Terraform provider, so this kind runs on OpenTofu or Terraform. Set `planton.dev/provisioner: tofu` (or `terraform`) on the manifest, or leave it unset and the CLI asks between the two; Pulumi is refused before anything runs.

**Immutable Tuples**: Relationship tuples are immutable. Changing any field (user, relation, object, or condition) results in the old tuple being deleted and a new one being created.

## Quick Start

### 1. Deploy Prerequisites First

Relationship tuples require an existing store and authorization model:

```yaml
# 1. Create a store
apiVersion: openfga.planton.dev/v1alpha1
kind: OpenFgaStore
metadata:
  name: my-store
spec:
  name: my-authorization-store

# 2. Create an authorization model
apiVersion: openfga.planton.dev/v1alpha1
kind: OpenFgaAuthorizationModel
metadata:
  name: my-model
spec:
  storeId:
    value: "01HXYZ..."  # From store deployment
  modelJson: |
    {
      "schema_version": "1.1",
      "type_definitions": [
        {"type": "user", "relations": {}},
        {"type": "document", "relations": {"viewer": {"this": {}}}}
      ]
    }
```

### 2. Create Relationship Tuple

```yaml
apiVersion: openfga.planton.dev/v1alpha1
kind: OpenFgaRelationshipTuple
metadata:
  name: anne-views-budget
  org: my-org
  env: production
spec:
  storeId:
    value: "01HXYZ..."  # From store deployment
  user:
    type: user
    id:
      value: anne
  relation: "viewer"
  object:
    type: document
    id:
      value: budget-2024
```

### 3. Deploy with CLI

```bash
# Create credentials file
cat > openfga-creds.yaml << EOF
apiUrl: http://localhost:8080
apiToken: your-api-token
EOF

# Deploy using Terraform/Tofu (required - no Pulumi provider)
planton apply --manifest relationship-tuple.yaml \
  --openfga-provider-config openfga-creds.yaml \
  --provisioner tofu
```

## Spec Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `storeId` | value or reference | Yes | The ID of the OpenFGA store |
| `authorizationModelId` | value or reference | No | The ID of the authorization model (uses latest if not specified) |
| `user` | object | Yes | The subject being granted access: `type`, `id` (value or reference) and an optional `relation` |
| `relation` | string | Yes | The relationship type |
| `object` | object | Yes | The resource being accessed: `type` and `id` (value or reference) |
| `condition` | object | No | Optional condition for dynamic access |

### Condition Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | Yes | Name of the condition (must be defined in the model) |
| `contextJson` | string | No | Partial context in JSON format |

## Outputs

| Output | Description |
|--------|-------------|
| `user` | The user of the relationship tuple |
| `relation` | The relation of the relationship tuple |
| `object` | The object of the relationship tuple |

## User Format

The module joins `type`, `id` and `relation` into the form OpenFGA stores, which is also what the outputs show:

| Format | Description | Example |
|--------|-------------|---------|
| `type:id` | Specific user | `user:anne`, `user:1234` |
| `type:id#relation` | Userset (all users with a relation) | `group:engineering#member` |
| `type:*` | Wildcard (all users of type) | `user:*` |

## Examples

### Basic User Access

Grant a user viewer access to a document:

```yaml
spec:
  storeId:
    value: "01HXYZ..."
  user:
    type: user
    id:
      value: anne
  relation: "viewer"
  object:
    type: document
    id:
      value: budget-2024
```

### Group Access

Grant all members of a group access:

```yaml
spec:
  storeId:
    value: "01HXYZ..."
  user:
    type: group
    id:
      value: engineering
    relation: member
  relation: "editor"
  object:
    type: project
    id:
      value: acme-corp
```

### Public Access

Grant all users access (wildcard):

```yaml
spec:
  storeId:
    value: "01HXYZ..."
  user:
    type: user
    id:
      value: "*"
  relation: "viewer"
  object:
    type: document
    id:
      value: public-announcement
```

### Conditional Access

Grant access with a condition:

```yaml
spec:
  storeId:
    value: "01HXYZ..."
  user:
    type: user
    id:
      value: anne
  relation: "viewer"
  object:
    type: document
    id:
      value: sensitive-report
  condition:
    name: "in_allowed_ip_range"
    contextJson: |
      {"allowed_ips": ["192.168.1.0/24", "10.0.0.0/8"]}
```

## References

- [Terraform Provider Documentation](https://registry.terraform.io/providers/openfga/openfga/latest/docs/resources/relationship_tuple)
- [OpenFGA Concepts: Relationship Tuples](https://openfga.dev/docs/concepts#what-is-a-relationship-tuple)
- [OpenFGA Conditions](https://openfga.dev/docs/modeling/conditions)
- [OpenFGA Modeling Guide](https://openfga.dev/docs/modeling)

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
