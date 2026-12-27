locals {
  # Identity tags -- the same keys and values the Pulumi module writes.
  # planton_dev_kind is the CatalogKind enum name lowercased, spelled as
  # that exact literal; planton_dev_id is added (id_tag below) only when the
  # resource has an id, never with the name as a stand-in.
  base_tags = {
    "planton_dev_kind" = "azurekeyvaultcertificate"
    "planton_dev_name" = var.metadata.name
  }

  org_tag = (
    var.metadata.org != null && var.metadata.org != ""
  ) ? { "planton_dev_org" = var.metadata.org } : {}

  env_tag = (
    var.metadata.env != null && var.metadata.env != ""
  ) ? { "planton_dev_env" = var.metadata.env } : {}

  id_tag = (
    var.metadata.id != null && var.metadata.id != ""
  ) ? { "planton_dev_id" = var.metadata.id } : {}

  # The user's spec tags first, then Planton's identity tags over them: the
  # identity keys always win, since Planton finds and attributes the
  # resource by them. Every other key (cost center, owner) is the user's.
  final_tags = merge(var.spec.tags, local.base_tags, local.org_tag, local.env_tag, local.id_tag)

  # The spec enums arrive as FULL proto value names (the tfvars wire format
  # never strips prefixes); each map below is the complete verbatim
  # vocabulary, translated to the exact strings Azure's certificate API
  # expects (which is case-sensitive about all of them -- note the
  # lowerCamel key-usage extensions vs the UpperCamel action types).
  key_type_map = {
    "RSA"     = "RSA"
    "RSA_HSM" = "RSA-HSM"
    "EC"      = "EC"
    "EC_HSM"  = "EC-HSM"
    "OCT"     = "oct"
  }

  curve_map = {
    "P_256"  = "P-256"
    "P_256K" = "P-256K"
    "P_384"  = "P-384"
    "P_521"  = "P-521"
  }

  action_type_map = {
    "AUTO_RENEW"     = "AutoRenew"
    "EMAIL_CONTACTS" = "EmailContacts"
  }

  # The secret face's media type: what consumers reading the certificate's
  # secret get back.
  content_type_map = {
    "PKCS12" = "application/x-pkcs12"
    "PEM"    = "application/x-pem-file"
  }

  key_usage_map = {
    "CRL_SIGN"          = "cRLSign"
    "DATA_ENCIPHERMENT" = "dataEncipherment"
    "DECIPHER_ONLY"     = "decipherOnly"
    "DIGITAL_SIGNATURE" = "digitalSignature"
    "ENCIPHER_ONLY"     = "encipherOnly"
    "KEY_AGREEMENT"     = "keyAgreement"
    "KEY_CERT_SIGN"     = "keyCertSign"
    "KEY_ENCIPHERMENT"  = "keyEncipherment"
    "NON_REPUDIATION"   = "nonRepudiation"
  }
}
