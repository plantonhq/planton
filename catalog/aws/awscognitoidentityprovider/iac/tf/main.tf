# Cognito identity provider -- a SAML/OIDC/social IdP federated into a user
# pool. The referenced pool ID arrives pre-resolved as a plain string.
#
# AWS adds values of its own to provider_details and reports them back, so each
# one has to be ignored or every plan proposes removing it. Which ones differ by
# type, and ignore_changes cannot depend on a value, so there are two resources
# and exactly one is created. The split matters: OIDC has spec fields for the
# very endpoints AWS fills in for the social types, and ignoring them there
# would hide a real edit.
#
# An ignored value is still sent back on the next real edit. AWS recomputes it
# from what changed (checked 2026-12-23 with new SAML metadata and a new
# Facebook version), so the old value never sticks.

# Google, Facebook, Login with Amazon, Sign in with Apple. AWS fills in the
# provider's own endpoints; the spec has no field for any of them.
resource "aws_cognito_identity_provider" "social" {
  count = local.is_social ? 1 : 0

  user_pool_id = var.spec.user_pool_id

  # Both are the IdP's AWS identity within its pool (ForceNew): app clients
  # list provider_name in supported_identity_providers.
  provider_name = var.spec.provider_name
  provider_type = var.spec.provider_type

  provider_details = local.provider_details

  attribute_mapping = local.attribute_mapping

  idp_identifiers = length(var.spec.idp_identifiers) > 0 ? var.spec.idp_identifiers : null

  lifecycle {
    ignore_changes = [
      provider_details["attributes_url"],
      provider_details["attributes_url_add_attributes"],
      provider_details["authorize_url"],
      provider_details["oidc_issuer"],
      provider_details["token_request_method"],
      provider_details["token_url"],
    ]
  }
}

# OIDC and SAML. AWS derives the ignored values from the SAML metadata; for OIDC
# it adds nothing the module does not send.
resource "aws_cognito_identity_provider" "federated" {
  count = local.is_social ? 0 : 1

  user_pool_id = var.spec.user_pool_id

  # Both are the IdP's AWS identity within its pool (ForceNew): app clients
  # list provider_name in supported_identity_providers.
  provider_name = var.spec.provider_name
  provider_type = var.spec.provider_type

  provider_details = local.provider_details

  attribute_mapping = local.attribute_mapping

  idp_identifiers = length(var.spec.idp_identifiers) > 0 ? var.spec.idp_identifiers : null

  lifecycle {
    ignore_changes = [
      provider_details["ActiveEncryptionCertificate"],
      provider_details["SLORedirectBindingURI"],
      provider_details["SSORedirectBindingURI"],
    ]
  }
}
