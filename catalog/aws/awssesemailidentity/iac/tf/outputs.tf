output "identity_arn" {
  description = "The ARN of the email identity -- the resource identity policies and IAM statements scope to."
  value       = aws_sesv2_email_identity.this.arn
}

output "email_identity" {
  description = "The identity string (domain or email address) -- the join key for composing DNS record names."
  value       = aws_sesv2_email_identity.this.email_identity
}

output "identity_type" {
  description = "The identity type AWS classified this as: DOMAIN or EMAIL_ADDRESS."
  value       = aws_sesv2_email_identity.this.identity_type
}

output "verification_status" {
  description = "The identity's verification status as SES reported it at the last deploy (PENDING until DNS/mailbox verification completes, then SUCCESS). A snapshot: read the identity live for its current state."
  value       = aws_sesv2_email_identity.this.verification_status
}

output "dkim_tokens" {
  description = "Easy DKIM's three tokens; each becomes the CNAME listed in dns_records. Empty for BYODKIM and email-address identities."
  value       = try(aws_sesv2_email_identity.this.dkim_signing_attributes[0].tokens, [])
}

output "dns_records" {
  description = "Every DNS record the identity needs: the Easy DKIM CNAMEs, and the MAIL FROM MX and SPF TXT records when mail_from is set. Written into route53_hosted_zone_id when it is set; otherwise publish them in your DNS."
  value       = local.dns_records
}
