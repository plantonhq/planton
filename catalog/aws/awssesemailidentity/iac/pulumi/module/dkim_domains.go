package module

// dkimDomainsByRegion is the DKIM hosted zone SES signs with, by region: the
// target of every Easy DKIM CNAME ("<token>._domainkey.<domain>" ->
// "<token>.<zone>").
//
// Neither the AWS provider nor Pulumi exposes SES's own SigningHostedZone, so
// the zone comes from AWS's published table, "DKIM domains" in
// https://docs.aws.amazon.com/general/latest/gr/ses.html#ses_dkim_domains:
// the regions below have a zone of their own and every other region signs
// under defaultDkimDomain. The e2e lane checks the zone this module derives
// against GetEmailIdentity's live SigningHostedZone. The OpenTofu module holds
// the same table (iac/tf/dkim_domains.tf); TestDkimDomainsMatchTheTofuModule
// keeps the two equal.
var dkimDomainsByRegion = map[string]string{
	"af-south-1":     "dkim.af-south-1.amazonses.com",
	"ap-east-2":      "dkim.ap-east-2.amazonses.com",
	"ap-northeast-3": "dkim.ap-northeast-3.amazonses.com",
	"ap-south-2":     "dkim.ap-south-2.amazonses.com",
	"ap-southeast-3": "dkim.ap-southeast-3.amazonses.com",
	"ap-southeast-4": "dkim.ap-southeast-4.amazonses.com",
	"ap-southeast-5": "dkim.ap-southeast-5.amazonses.com",
	"ap-southeast-6": "dkim.ap-southeast-6.amazonses.com",
	"ap-southeast-7": "dkim.ap-southeast-7.amazonses.com",
	"ca-west-1":      "dkim.ca-west-1.amazonses.com",
	"eu-central-2":   "dkim.eu-central-2.amazonses.com",
	"eu-south-1":     "dkim.eu-south-1.amazonses.com",
	"eu-south-2":     "dkim.eu-south-2.amazonses.com",
	"il-central-1":   "dkim.il-central-1.amazonses.com",
	"me-central-1":   "dkim.me-central-1.amazonses.com",
	"mx-central-1":   "dkim.mx-central-1.amazonses.com",
	"us-gov-east-1":  "dkim.us-gov-east-1.amazonses.com",
}

// defaultDkimDomain is the zone every region not in dkimDomainsByRegion signs
// under.
const defaultDkimDomain = "dkim.amazonses.com"

// dkimDomain is the DKIM hosted zone of the region.
func dkimDomain(region string) string {
	if domain, ok := dkimDomainsByRegion[region]; ok {
		return domain
	}
	return defaultDkimDomain
}
