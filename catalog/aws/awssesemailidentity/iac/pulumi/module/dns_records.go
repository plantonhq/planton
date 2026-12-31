package module

import (
	"fmt"
	"strings"

	"github.com/pkg/errors"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/route53"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/sesv2"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// easyDkimTokenCount is how many tokens Easy DKIM always issues, one CNAME
// each; the records are keyed by position because the tokens themselves are
// known only after the identity is created.
const easyDkimTokenCount = 3

// mailFromSpf is the SPF record the SES console proposes for a custom MAIL
// FROM domain.
const mailFromSpf = "v=spf1 include:amazonses.com ~all"

// recordTtl is the TTL the SES console writes when it publishes an identity's
// records to Route53.
const recordTtl = 1800

// mailFromMx is the region's SES feedback endpoint, the MAIL FROM domain's MX
// host.
func mailFromMx(region string) string {
	return fmt.Sprintf("feedback-smtp.%s.amazonses.com", region)
}

// dnsRecords lists every record a domain identity needs, shaped key-for-key
// with the OpenTofu module's dns_records output: the Easy DKIM CNAMEs, and the
// MAIL FROM MX and SPF records when mail_from is set.
func dnsRecords(locals *Locals, identity *sesv2.EmailIdentity) pulumi.MapArrayOutput {
	spec := locals.AwsSesEmailIdentity.Spec
	domain := spec.EmailIdentity
	zone := dkimDomain(spec.Region)
	mailFromDomain := spec.GetMailFrom().GetMailFromDomain()
	easyDkim := locals.IsDomain && !locals.Byodkim

	return identity.DkimSigningAttributes.Tokens().ApplyT(func(tokens []string) []map[string]interface{} {
		records := make([]map[string]interface{}, 0, len(tokens)+2)
		if easyDkim {
			for _, token := range tokens {
				records = append(records, map[string]interface{}{
					"name": token + "._domainkey." + domain, "type": "CNAME", "value": token + "." + zone, "priority": 0,
				})
			}
		}
		if mailFromDomain != "" {
			records = append(records,
				map[string]interface{}{"name": mailFromDomain, "type": "MX", "value": mailFromMx(spec.Region), "priority": 10},
				map[string]interface{}{"name": mailFromDomain, "type": "TXT", "value": mailFromSpf, "priority": 0},
			)
		}
		return records
	}).(pulumi.MapArrayOutput)
}

// writeDnsRecords writes the identity's records into route53_hosted_zone_id,
// matching the OpenTofu module resource for resource: the three Easy DKIM
// CNAMEs and the MAIL FROM MX and SPF records. AllowOverwrite makes each an
// upsert, so a record left by an earlier deploy (or published by hand before
// the zone was named) is adopted rather than colliding. SES verifies the
// domain on its own afterwards; nothing waits for it.
func writeDnsRecords(ctx *pulumi.Context, locals *Locals, identity *sesv2.EmailIdentity, provider *aws.Provider) error {
	spec := locals.AwsSesEmailIdentity.Spec
	if !locals.WritesRecords {
		return nil
	}
	zoneId := pulumi.String(locals.Route53ZoneId)
	domain := spec.EmailIdentity
	opts := []pulumi.ResourceOption{pulumi.Provider(provider), pulumi.DependsOn([]pulumi.Resource{identity})}

	if !locals.Byodkim {
		zone := dkimDomain(spec.Region)
		tokens := identity.DkimSigningAttributes.Tokens()
		for position := 0; position < easyDkimTokenCount; position++ {
			token := tokens.Index(pulumi.Int(position))
			if _, err := route53.NewRecord(ctx, fmt.Sprintf("dkim-%d", position), &route53.RecordArgs{
				AllowOverwrite: pulumi.Bool(true),
				ZoneId:         zoneId,
				Name:           pulumi.Sprintf("%s._domainkey.%s", token, domain),
				Type:           pulumi.String("CNAME"),
				Ttl:            pulumi.Int(recordTtl),
				Records:        pulumi.StringArray{pulumi.Sprintf("%s.%s", token, zone)},
			}, opts...); err != nil {
				return errors.Wrapf(err, "failed to write dkim record %d", position)
			}
		}
	}

	mailFromDomain := spec.GetMailFrom().GetMailFromDomain()
	if mailFromDomain == "" {
		return nil
	}
	if _, err := route53.NewRecord(ctx, "mail-from-mx", &route53.RecordArgs{
		AllowOverwrite: pulumi.Bool(true),
		ZoneId:         zoneId,
		Name:           pulumi.String(mailFromDomain),
		Type:           pulumi.String("MX"),
		Ttl:            pulumi.Int(recordTtl),
		Records:        pulumi.StringArray{pulumi.String("10 " + mailFromMx(spec.Region))},
	}, opts...); err != nil {
		return errors.Wrap(err, "failed to write mail-from mx record")
	}
	if _, err := route53.NewRecord(ctx, "mail-from-spf", &route53.RecordArgs{
		AllowOverwrite: pulumi.Bool(true),
		ZoneId:         zoneId,
		Name:           pulumi.String(mailFromDomain),
		Type:           pulumi.String("TXT"),
		Ttl:            pulumi.Int(recordTtl),
		Records:        pulumi.StringArray{pulumi.String(mailFromSpf)},
	}, opts...); err != nil {
		return errors.Wrap(err, "failed to write mail-from spf record")
	}
	return nil
}

// isDomainIdentity says whether the identity string names a domain rather
// than an email address.
func isDomainIdentity(emailIdentity string) bool {
	return !strings.Contains(emailIdentity, "@")
}
