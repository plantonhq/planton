# OpenFgaRelationshipTuple Local Values
# This file computes local values from the input variables.

locals {
  # Unset uses the store's latest model; the provider wants null for that, not
  # an empty string.
  authorization_model_id = var.spec.authorization_model_id != "" ? var.spec.authorization_model_id : null

  # Construct the user string from structured input:
  # - Without relation: "type:id" (e.g., "user:anne")
  # - With relation: "type:id#relation" (e.g., "group:engineering#member")
  user = (
    var.spec.user.relation != ""
    ? "${var.spec.user.type}:${var.spec.user.id}#${var.spec.user.relation}"
    : "${var.spec.user.type}:${var.spec.user.id}"
  )

  # The relation field (direct pass-through)
  relation = var.spec.relation

  # Construct the object string from structured input: "type:id"
  object = "${var.spec.object.type}:${var.spec.object.id}"

  # The condition, when the spec names one. Without partial context the module
  # sends an empty object: the provider refuses an empty string, and fails after
  # the create when sent null, because it reads back something else (measured
  # live).
  condition = var.spec.condition == null ? null : {
    name         = var.spec.condition.name
    context_json = var.spec.condition.context_json != "" ? var.spec.condition.context_json : "{}"
  }
}
