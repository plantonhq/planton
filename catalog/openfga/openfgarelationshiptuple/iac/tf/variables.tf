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
  description = "OpenFgaRelationshipTuple specification"
  type = object({
    # store_id is the unique identifier of the OpenFGA store this tuple belongs to.
    #
    # This can be either:
    # - A direct value: {value: "01HXYZ..."}
    # - A reference to an OpenFgaStore: {value_from: {name: "my-store"}}
    #
    # When using references, the store ID is automatically resolved from the
    # OpenFgaStore's status.outputs.id field.
    #
    # Note: The store_id is immutable - changing it requires replacing the tuple.
    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    store_id = string

    # authorization_model_id is the unique identifier of the authorization model this tuple
    # is associated with.
    #
    # This can be either:
    # - A direct value: {value: "01HXYZ..."}
    # - A reference to an OpenFgaAuthorizationModel: {value_from: {name: "my-model"}}
    #
    # When using references, the model ID is automatically resolved from the
    # OpenFgaAuthorizationModel's status.outputs.id field.
    #
    # This field is optional. If not specified, the tuple will be associated with the
    # latest authorization model in the store at the time of creation.
    #
    # When specified, the tuple is validated against this specific model version. This is
    # useful for ensuring tuples are compatible with a known model version in production.
    #
    # Note: The authorization_model_id is immutable - changing it requires replacing the tuple.
    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    authorization_model_id = optional(string, "")

    # user is the subject of the relationship tuple - who is being granted access.
    #
    # The user is specified as a structured object with:
    # - type: The user type defined in the authorization model (e.g., "user", "group")
    # - id: The user identifier (e.g., "anne", "engineering", "*" for wildcard)
    # - relation: Optional, for usersets (e.g., "member" to create "group:engineering#member")
    #
    # The IaC module combines these into the OpenFGA format:
    # - Without relation: "type:id" (e.g., "user:anne")
    # - With relation: "type:id#relation" (e.g., "group:engineering#member")
    #
    # Note: The user is immutable - changing it requires replacing the tuple.
    user = object({
      # type is the user type as defined in the authorization model.
      #
      # This must match a type defined in the authorization model that is allowed
      # as a subject for the target relation.
      #
      # Examples: "user", "group", "team", "service", "application"
      type = string

      # id is the unique identifier of the user.
      #
      # This can be either:
      # - A direct value: {value: "anne"}
      # - A reference to another resource: {value_from: {name: "my-resource"}}
      #
      # When using references, the ID is automatically resolved from the referenced
      # resource's field (default: metadata.id).
      #
      # Use {value: "*"} for wildcard access (all users of this type).
      #
      # Examples: {value: "anne"}, {value: "1234"}, {value: "*"}, {value_from: {name: "my-user"}}
      # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
      id = string

      # relation is optional, used to create usersets (type:id#relation format).
      #
      # When specified, the user represents "all entities that have this relation
      # to the specified object". For example, "all members of the engineering group".
      #
      # When omitted, the user is a direct reference to "type:id".
      # When specified, the user becomes "type:id#relation".
      #
      # Examples: "member", "admin", "owner"
      relation = optional(string, "")
    })

    # relation is the relationship type between the user and object.
    #
    # The relation must be defined in the authorization model for the object type.
    # Common relations include: viewer, editor, owner, member, admin, parent.
    #
    # Note: The relation is immutable - changing it requires replacing the tuple.
    #
    # Examples: "viewer", "editor", "owner", "member", "admin"
    relation = string

    # object is the resource the user is being granted access to.
    #
    # The object is specified as a structured object with:
    # - type: The object type defined in the authorization model (e.g., "document", "folder")
    # - id: The object identifier (e.g., "budget-2024", "reports")
    #
    # The IaC module combines these into the OpenFGA format: "type:id"
    # (e.g., "document:budget-2024")
    #
    # Note: The object is immutable - changing it requires replacing the tuple.
    object = object({
      # type is the object type as defined in the authorization model.
      #
      # This must match a type defined in the authorization model.
      #
      # Examples: "document", "folder", "project", "organization", "team"
      type = string

      # id is the unique identifier of the object.
      #
      # This can be either:
      # - A direct value: {value: "budget-2024"}
      # - A reference to another resource: {value_from: {name: "my-resource"}}
      #
      # When using references, the ID is automatically resolved from the referenced
      # resource's field (default: metadata.id).
      #
      # Examples: {value: "budget-2024"}, {value: "reports"}, {value_from: {name: "my-project"}}
      # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
      id = string
    })

    # condition optionally specifies a condition that must be satisfied for this tuple
    # to be considered during access checks.
    #
    # Conditions enable dynamic access control based on runtime context. The condition
    # must be defined in the authorization model, and the context must provide values
    # for the condition's required parameters.
    #
    # This field is optional. If not specified, the tuple is always considered.
    condition = optional(object({
      # name is the name of the condition as defined in the authorization model.
      #
      # The condition must be declared in the authorization model's conditions section
      # before it can be used in tuples.
      #
      # Example: "in_allowed_ip_range", "during_business_hours"
      name = string

      # context_json is the partial context provided with the tuple, in JSON format.
      #
      # This context is merged with the context provided at check time. The combined
      # context is then evaluated against the condition defined in the authorization model.
      #
      # The JSON must be a valid object with keys matching the condition's expected parameters.
      #
      # Example: {"allowed_ips": ["192.168.1.0/24", "10.0.0.0/8"]}
      context_json = optional(string, "")
    }))
  })
}
