locals {
  # Resource-identity tags follow the catalog convention. Tags land on
  # the identity itself; the mail-from/feedback/policy satellites are
  # sub-resources keyed by the identity and carry no tags of their own.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsSesEmailIdentity"
    "planton.dev/id"   = var.metadata.id
  }

  # The DKIM block is emitted only when the manifest configures signing --
  # an absent block accepts AWS's Easy DKIM default (2048-bit key) without
  # materializing signing attributes into the resource.
  dkim = var.spec.dkim_signing

  # BYODKIM is selected by the key/selector pair (spec-level CEL keeps the
  # pair consistent and exclusive with next_signing_key_length). The key
  # carries the contract default "" when absent -- a plain != ""
  # comparison, never coalesce(x, ""), which errors when empty.
  byodkim = local.dkim != null ? local.dkim.domain_signing_private_key != "" : false

  # Identity policies are keyed by name so each maps to its own AWS
  # sub-resource and entries add/remove independently.
  policies = { for p in coalesce(var.spec.policies, []) : p.name => p }

  # A domain identity's DNS records. Easy DKIM's three tokens are computed
  # at create, so the DKIM CNAMEs are keyed by position (Easy DKIM always
  # issues exactly three). BYODKIM publishes its own selector record and
  # an email-address identity has none, so neither gets DKIM records here.
  is_domain      = !strcontains(var.spec.email_identity, "@")
  easy_dkim      = local.is_domain && !local.byodkim
  dkim_tokens    = try(aws_sesv2_email_identity.this.dkim_signing_attributes[0].tokens, [])
  route53_zone   = var.spec.route53_hosted_zone_id
  writes_records = local.route53_zone != "" && local.is_domain

  # The MAIL FROM domain's MX (the region's SES feedback endpoint) and SPF
  # records, exactly as the SES console proposes them.
  mail_from_domain = var.spec.mail_from != null ? var.spec.mail_from.mail_from_domain : ""
  mail_from_mx     = "feedback-smtp.${var.spec.region}.amazonses.com"
  mail_from_spf    = "v=spf1 include:amazonses.com ~all"

  dns_records = concat(
    local.easy_dkim ? [
      for token in local.dkim_tokens : {
        name     = "${token}._domainkey.${var.spec.email_identity}"
        type     = "CNAME"
        value    = "${token}.${local.dkim_domain}"
        priority = 0
      }
    ] : [],
    local.mail_from_domain != "" ? [
      { name = local.mail_from_domain, type = "MX", value = local.mail_from_mx, priority = 10 },
      { name = local.mail_from_domain, type = "TXT", value = local.mail_from_spf, priority = 0 },
    ] : [],
  )
}
