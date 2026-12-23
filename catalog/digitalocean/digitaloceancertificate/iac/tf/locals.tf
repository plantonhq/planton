locals {
  # The certificate_source branch fully determines DigitalOcean's `type`
  # argument -- there is no separate type field to keep consistent.
  is_lets_encrypt = var.spec.lets_encrypt != null
  is_custom       = var.spec.custom != null

  cert_type = local.is_lets_encrypt ? "lets_encrypt" : "custom"

  # DigitalOcean adds the DNS zone's own name to every Let's Encrypt
  # certificate it issues: ask for www.example.com and the certificate also
  # covers example.com. `domains` is create-only and reports the full list
  # back, so asking for less than DigitalOcean issues replaces the certificate
  # on every later apply. The module therefore asks for exactly what it will
  # get: each requested name, plus the zone it lives in. The most specific
  # zone wins (apps.example.com over example.com) when the account manages
  # both. Names compare in lowercase, the form DigitalOcean keeps.
  # The Pulumi module makes the same choice.
  requested_domains = local.is_lets_encrypt ? distinct([for d in var.spec.lets_encrypt.domains : lower(d)]) : []
  account_zones     = local.is_lets_encrypt ? [for z in data.digitalocean_domains.account[0].domains : lower(z.name)] : []

  zones_by_domain = {
    for d in local.requested_domains : d => [
      for z in local.account_zones : z if endswith(".${trimprefix(d, "*.")}", ".${z}")
    ]
  }
  certificate_zones = [
    for zones in values(local.zones_by_domain) : [
      for z in zones : z if length(z) == max([for candidate in zones : length(candidate)]...)
    ][0] if length(zones) > 0
  ]

  certificate_domains = distinct(concat(local.requested_domains, local.certificate_zones))
}
