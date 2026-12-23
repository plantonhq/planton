variable "metadata" {
  description = "Catalog object metadata"
  type = object({
    name        = string
    id          = optional(string, "")
    org         = optional(string, "")
    env         = optional(string, "")
    labels      = optional(map(string), {})
    annotations = optional(map(string), {})
    tags        = optional(list(string), [])
  })
}

variable "spec" {
  description = "OpenFgaAuthorizationModel specification"
  type = object({
    # store_id is the unique identifier of the OpenFGA store where this model will be created.
    #
    # This can be either:
    # - A direct value: {value: "01HXYZ..."}
    # - A reference to an OpenFgaStore: {value_from: {name: "my-store"}}
    #
    # When using references, the store ID is automatically resolved from the
    # OpenFgaStore's status.outputs.id field.
    #
    # Note: The store_id is immutable - changing it requires replacing the model.
    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    store_id = string

    # model_dsl is the authorization model definition in DSL format (recommended).
    #
    # The DSL format is more human-readable than JSON and is the preferred format
    # in OpenFGA documentation. The Terraform module automatically converts DSL to JSON
    # using the openfga_authorization_model_document data source.
    #
    # Exactly one of model_dsl or model_json must be specified.
    #
    # Example:
    # model
    #   schema 1.1
    #
    # type user
    #
    # type document
    #   relations
    #     define viewer: [user]
    #     define editor: [user]
    #     define owner: [user]
    #
    # Reference: https://openfga.dev/docs/configuration-language
    model_dsl = optional(string, "")

    # model_json is the authorization model definition in JSON format.
    #
    # Use this if you prefer JSON over DSL, or if you're migrating from existing JSON models.
    # The JSON must conform to the OpenFGA authorization model schema and include:
    # - schema_version: The schema version (e.g., "1.1")
    # - type_definitions: Array of type definitions with name, relations, and metadata
    # - conditions (optional): Map of conditions for dynamic access decisions
    #
    # Exactly one of model_dsl or model_json must be specified.
    #
    # Note: The model is immutable - changing it requires replacing the model (new ID).
    #
    # Example:
    # {
    #   "schema_version": "1.1",
    #   "type_definitions": [
    #     {
    #       "type": "user",
    #       "relations": {}
    #     },
    #     {
    #       "type": "document",
    #       "relations": {
    #         "viewer": {"this": {}},
    #         "editor": {"this": {}},
    #         "owner": {"this": {}}
    #       },
    #       "metadata": {
    #         "relations": {
    #           "viewer": {"directly_related_user_types": [{"type": "user"}]},
    #           "editor": {"directly_related_user_types": [{"type": "user"}]},
    #           "owner": {"directly_related_user_types": [{"type": "user"}]}
    #         }
    #       }
    #     }
    #   ]
    # }
    model_json = optional(string, "")
  })
}
