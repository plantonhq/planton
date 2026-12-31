# Domain with Easy DKIM

Verifies a sending domain with AWS-managed DKIM keys. The `dns_records`
output lists the three DKIM CNAMEs to publish, or set `route53HostedZoneId`
and the identity writes them itself.

## When to Use

- Production sending from any address at a domain you control
- The common path: Easy DKIM with a 2048-bit key (AWS default)

## What It Configures

- **`emailIdentity: example.com`** — the domain being verified (this is the AWS id)
- **Easy DKIM** via `nextSigningKeyLength: RSA_2048_BIT`

## What to Customize

- Replace `example.com` and `<aws-region>`
- Set `route53HostedZoneId` to the domain's Route 53 zone, or publish the three `dns_records` CNAMEs in your DNS, to complete verification
