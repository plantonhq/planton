package verify

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	route53types "github.com/aws/aws-sdk-go-v2/service/route53/types"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	pkgerrors "github.com/pkg/errors"
)

// The identity's dns_records output is checked against SES and Route 53, so
// what a person publishes from it is what SES asks for:
//
//   - every DKIM CNAME targets the zone SES itself signs under
//     (GetEmailIdentity's SigningHostedZone), and carries one of SES's tokens.
//     The modules derive the zone from AWS's published regional table, which
//     this check keeps honest;
//   - when a public hosted zone in the account is authoritative for the
//     domain (the zone-publishing scenario names one through
//     route53_hosted_zone_id), every record is in it with the listed value
//     after deploy, and gone after destroy. With no such zone the records were
//     only listed, never written.

// VerifyExistsFromOutputs checks the identity exists and that its dns_records
// match SES and, where a zone holds them, Route 53.
func (v *sesEmailIdentityVerifier) VerifyExistsFromOutputs(ctx context.Context, cfg aws.Config, outputs map[string]interface{}, region string) error {
	identity := stringOutputMap(outputs, v.IDOutputKey())
	if err := v.VerifyExists(ctx, cfg, identity, region); err != nil {
		return err
	}
	records, err := sesDnsRecords(outputs)
	if err != nil {
		return pkgerrors.Wrapf(err, "awssesemailidentity %q dns_records", identity)
	}
	if err := sesDkimRecordsMatchSes(ctx, cfg, identity, region, records); err != nil {
		return err
	}
	zoneId, err := sesAuthoritativeZone(ctx, cfg, identity)
	if err != nil || zoneId == "" {
		return err
	}
	for _, record := range records {
		present, err := sesRecordInZone(ctx, cfg, zoneId, record)
		if err != nil {
			return pkgerrors.Wrapf(err, "awssesemailidentity %q: read %s %s", identity, record.recordType, record.name)
		}
		if !present {
			return pkgerrors.Errorf("awssesemailidentity %q: %s %s -> %q not written into zone %s", identity, record.recordType, record.name, record.route53Value(), zoneId)
		}
	}
	return nil
}

// VerifyAbsentFromOutputs checks the identity and every record it wrote are
// gone.
func (v *sesEmailIdentityVerifier) VerifyAbsentFromOutputs(ctx context.Context, cfg aws.Config, outputs map[string]interface{}, region string) error {
	identity := stringOutputMap(outputs, v.IDOutputKey())
	if err := v.VerifyAbsent(ctx, cfg, identity, region); err != nil {
		return err
	}
	records, err := sesDnsRecords(outputs)
	if err != nil {
		return pkgerrors.Wrapf(err, "awssesemailidentity %q dns_records", identity)
	}
	zoneId, err := sesAuthoritativeZone(ctx, cfg, identity)
	if err != nil || zoneId == "" {
		return err
	}
	for _, record := range records {
		present, err := sesRecordInZone(ctx, cfg, zoneId, record)
		if err != nil {
			return pkgerrors.Wrapf(err, "awssesemailidentity %q: read %s %s", identity, record.recordType, record.name)
		}
		if present {
			return pkgerrors.Errorf("awssesemailidentity %q: %s %s still in zone %s after destroy", identity, record.recordType, record.name, zoneId)
		}
	}
	return nil
}

// sesDnsRecord is one entry of the identity's dns_records output.
type sesDnsRecord struct {
	name       string
	recordType string
	value      string
	priority   int
}

// route53Value is the record's value as Route 53 stores it: an MX carries its
// priority, a TXT its quotes.
func (r sesDnsRecord) route53Value() string {
	switch r.recordType {
	case "MX":
		return fmt.Sprintf("%d %s", r.priority, r.value)
	case "TXT":
		return `"` + r.value + `"`
	default:
		return r.value
	}
}

func sesDnsRecords(outputs map[string]interface{}) ([]sesDnsRecord, error) {
	raw, _ := outputs["dns_records"].([]interface{})
	records := make([]sesDnsRecord, 0, len(raw))
	for position, entry := range raw {
		fields, ok := entry.(map[string]interface{})
		if !ok {
			return nil, pkgerrors.Errorf("entry %d is not an object", position)
		}
		record := sesDnsRecord{
			name:       fmt.Sprint(fields["name"]),
			recordType: fmt.Sprint(fields["type"]),
			value:      fmt.Sprint(fields["value"]),
		}
		switch priority := fields["priority"].(type) {
		case float64:
			record.priority = int(priority)
		case int:
			record.priority = priority
		}
		records = append(records, record)
	}
	return records, nil
}

func sesDkimRecordsMatchSes(ctx context.Context, cfg aws.Config, identity, region string, records []sesDnsRecord) error {
	client := sesv2.NewFromConfig(cfg, func(o *sesv2.Options) {
		if region != "" {
			o.Region = region
		}
	})
	got, err := client.GetEmailIdentity(ctx, &sesv2.GetEmailIdentityInput{EmailIdentity: aws.String(identity)})
	if err != nil {
		return pkgerrors.Wrapf(err, "awssesemailidentity %q: read its DKIM attributes", identity)
	}
	if got.DkimAttributes == nil || got.DkimAttributes.SigningAttributesOrigin != "AWS_SES" {
		return nil
	}
	zone := aws.ToString(got.DkimAttributes.SigningHostedZone)
	tokens := map[string]bool{}
	for _, token := range got.DkimAttributes.Tokens {
		tokens[token] = true
	}
	dkim := 0
	for _, record := range records {
		if record.recordType != "CNAME" {
			continue
		}
		dkim++
		token := strings.TrimSuffix(record.name, "._domainkey."+identity)
		if !tokens[token] {
			return pkgerrors.Errorf("awssesemailidentity %q: DKIM record %s names no token SES issued", identity, record.name)
		}
		if want := token + "." + zone; record.value != want {
			return pkgerrors.Errorf("awssesemailidentity %q: DKIM record %s targets %q, SES signs under %q (want %q)", identity, record.name, record.value, zone, want)
		}
	}
	if dkim != len(tokens) {
		return pkgerrors.Errorf("awssesemailidentity %q: %d DKIM records listed, SES issued %d tokens", identity, dkim, len(tokens))
	}
	return nil
}

// sesAuthoritativeZone is the public hosted zone in the account whose name is
// the longest suffix of the domain, or empty when there is none.
func sesAuthoritativeZone(ctx context.Context, cfg aws.Config, domain string) (string, error) {
	client := route53.NewFromConfig(cfg)
	labels := strings.Split(strings.TrimSuffix(strings.ToLower(domain), "."), ".")
	for start := 0; start < len(labels)-1; start++ {
		name := strings.Join(labels[start:], ".") + "."
		out, err := client.ListHostedZonesByName(ctx, &route53.ListHostedZonesByNameInput{
			DNSName:  aws.String(name),
			MaxItems: aws.Int32(10),
		})
		if err != nil {
			return "", pkgerrors.Wrapf(err, "list hosted zones named %s", name)
		}
		for _, zone := range out.HostedZones {
			private := zone.Config != nil && zone.Config.PrivateZone
			if strings.ToLower(aws.ToString(zone.Name)) == name && !private {
				return strings.TrimPrefix(aws.ToString(zone.Id), "/hostedzone/"), nil
			}
		}
	}
	return "", nil
}

func sesRecordInZone(ctx context.Context, cfg aws.Config, zoneId string, record sesDnsRecord) (bool, error) {
	client := route53.NewFromConfig(cfg)
	out, err := client.ListResourceRecordSets(ctx, &route53.ListResourceRecordSetsInput{
		HostedZoneId:    aws.String(zoneId),
		StartRecordName: aws.String(record.name),
		StartRecordType: route53types.RRType(record.recordType),
		MaxItems:        aws.Int32(5),
	})
	if err != nil {
		var noZone *route53types.NoSuchHostedZone
		if errors.As(err, &noZone) {
			return false, nil
		}
		return false, err
	}
	want := strings.TrimSuffix(strings.ToLower(record.name), ".")
	for _, rrset := range out.ResourceRecordSets {
		if strings.TrimSuffix(strings.ToLower(aws.ToString(rrset.Name)), ".") != want || string(rrset.Type) != record.recordType {
			continue
		}
		for _, value := range rrset.ResourceRecords {
			if strings.EqualFold(strings.TrimSuffix(aws.ToString(value.Value), "."), record.route53Value()) {
				return true, nil
			}
		}
	}
	return false, nil
}
