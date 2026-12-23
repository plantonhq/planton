# OpenFgaAuthorizationModel Main Resources
# This file creates the OpenFGA authorization model resource.
#
# An authorization model defines the types, relations, and access rules for
# fine-grained authorization within an OpenFGA store.
#
# Note: Authorization models are immutable. Changing the model will
# create a new model (new ID) rather than updating the existing one.
#
# Reference: https://registry.terraform.io/providers/openfga/openfga/latest/docs/resources/authorization_model

# Both formats go through the provider's own converter, which writes the JSON
# the way OpenFGA returns it (with its empty defaults). Sent as typed, a model
# in JSON would differ from what comes back, and since a model can't be edited,
# every plan would replace it (measured live).
data "openfga_authorization_model_document" "this" {
  dsl  = var.spec.model_dsl != "" ? var.spec.model_dsl : null
  json = var.spec.model_json != "" ? var.spec.model_json : null
}

resource "openfga_authorization_model" "this" {
  store_id   = var.spec.store_id
  model_json = data.openfga_authorization_model_document.this.result
}
