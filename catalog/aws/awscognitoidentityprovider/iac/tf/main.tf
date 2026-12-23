# Cognito identity provider -- a SAML/OIDC/social IdP federated into a user
# pool. The referenced pool ID arrives pre-resolved as a plain string.
#
# AWS adds values of its own to provider_details and reports them back, so each
# one has to be ignored or every plan proposes removing it. Which ones differ by
# type, and ignore_changes cannot depend on a value, so there are three resources
# and exactly one is created. The split matters: OIDC has spec fields for the
# very endpoints AWS fills in for the social types, and ignoring them there
# would hide a real edit; and only Apple has a key AWS never reports.
#
# An ignored value is still sent back on the next real edit. AWS recomputes it
# from what changed (checked 2026-12-23 with new SAML metadata and a new
# Facebook version), so the old value never sticks.

# Google, Facebook, Login with Amazon. AWS fills in the provider's own
# endpoints; the spec has no field for any of them.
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

# Sign in with Apple. AWS never reports the private key back, so every plan would
# offer to add it again. The provider therefore ignores the key, and this tracker
# carries its fingerprint instead: a new key replaces the provider. Any other
# edit is an update that leaves the key out, and AWS keeps the one it holds
# (checked live 2026-12-23: an update without the team ID is refused, one without
# the key is not).
#
# Replacing the provider takes it off every app client that lists it, and
# creating it again does not put it back (checked live 2026-12-23), so those
# clients have to be deployed again after a key change.
#
# The tracker holds nothing in AWS and has no import of its own. OpenTofu
# replaces the provider when the tracker is missing from state as well as when it
# changes, so an import must create it before the next plan. An import through
# Planton does; by hand, run
# `tofu apply -target='terraform_data.apple_private_key[0]'`.
resource "terraform_data" "apple_private_key" {
  count = local.is_apple ? 1 : 0

  input = sha256(var.spec.sign_in_with_apple.private_key)
}

resource "aws_cognito_identity_provider" "apple" {
  count = local.is_apple ? 1 : 0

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
      provider_details["private_key"],
      provider_details["attributes_url"],
      provider_details["attributes_url_add_attributes"],
      provider_details["authorize_url"],
      provider_details["oidc_issuer"],
      provider_details["token_request_method"],
      provider_details["token_url"],
    ]
    replace_triggered_by = [terraform_data.apple_private_key]
  }
}

# OIDC and SAML. AWS derives the ignored values from the SAML metadata; for OIDC
# it adds nothing the module does not send.
resource "aws_cognito_identity_provider" "federated" {
  count = local.is_federated ? 1 : 0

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
