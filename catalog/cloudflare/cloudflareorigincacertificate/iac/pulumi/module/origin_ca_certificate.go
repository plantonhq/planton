package module

import (
	"sort"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/origincacertificate"
	"github.com/pulumi/pulumi-tls/sdk/v4/go/tls"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// originCaCertificate issues a Cloudflare Origin CA certificate. When the spec
// omits a CSR, the module generates a private key (keyed to request_type) and a
// CSR for the requested hostnames, then exports the generated key as a sensitive
// output. When a CSR is supplied, the user's key never leaves their control and
// the private_key output is empty. Defaults are coalesced here so a standalone
// module run matches the control-plane middleware byte-for-byte.
func originCaCertificate(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) error {
	spec := locals.CloudflareOriginCaCertificate.Spec

	requestType := spec.GetRequestType()
	if requestType == "" {
		requestType = "origin-rsa"
	}
	requestedValidity := spec.GetRequestedValidity()
	if requestedValidity == 0 {
		requestedValidity = 5475
	}

	// Cloudflare stores the certificate's hostnames LEXICOGRAPHICALLY SORTED
	// ("*.sub.zone" sorts before "sub.zone" -- measured live 2026-08-28 by
	// creating with a scrambled order and reading back). hostnames is a
	// replace-forcing attribute the provider refreshes, so sending them in
	// any other order makes every refresh-inclusive plan propose a
	// destructive replace forever. Sorting here keeps plans converged
	// regardless of the order the manifest lists them in (mirrors the
	// Terraform module's sort()).
	sortedHostnames := append([]string(nil), spec.Hostnames...)
	sort.Strings(sortedHostnames)
	hostnames := make(pulumi.StringArray, 0, len(sortedHostnames))
	for _, h := range sortedHostnames {
		hostnames = append(hostnames, pulumi.String(h))
	}

	var csrPem pulumi.StringInput
	var generatedPrivateKey *tls.PrivateKey

	if spec.Csr != "" {
		csrPem = pulumi.String(spec.Csr)
	} else {
		keyArgs := &tls.PrivateKeyArgs{}
		if requestType == "origin-ecc" {
			keyArgs.Algorithm = pulumi.String("ECDSA")
			keyArgs.EcdsaCurve = pulumi.String("P256")
		} else {
			keyArgs.Algorithm = pulumi.String("RSA")
			keyArgs.RsaBits = pulumi.Int(2048)
		}

		key, err := tls.NewPrivateKey(ctx, "origin-key", keyArgs)
		if err != nil {
			return errors.Wrap(err, "failed to generate origin private key")
		}
		generatedPrivateKey = key

		csr, err := tls.NewCertRequest(ctx, "origin-csr", &tls.CertRequestArgs{
			PrivateKeyPem: key.PrivateKeyPem,
			Subject: &tls.CertRequestSubjectArgs{
				CommonName: pulumi.String(spec.Hostnames[0]),
			},
			DnsNames: hostnames,
		})
		if err != nil {
			return errors.Wrap(err, "failed to generate origin CSR")
		}
		csrPem = csr.CertRequestPem
	}

	certArgs := &origincacertificate.OriginCaCertificateArgs{
		Csr:               csrPem,
		Hostnames:         hostnames,
		RequestType:       pulumi.String(requestType),
		RequestedValidity: pulumi.Float64Ptr(float64(requestedValidity)),
	}
	// Only a keyless certificate names a zone (spec validation pairs them).
	if zoneId := spec.GetZoneId().GetValue(); zoneId != "" {
		certArgs.ZoneId = pulumi.StringPtr(zoneId)
	}

	created, err := origincacertificate.NewOriginCaCertificate(
		ctx,
		"origin-ca-certificate",
		certArgs,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return errors.Wrap(err, "failed to create cloudflare origin ca certificate")
	}

	ctx.Export(OpCertificateId, created.ID())
	ctx.Export(OpCertificate, created.Certificate)
	ctx.Export(OpExpiresOn, created.ExpiresOn)
	if generatedPrivateKey != nil {
		ctx.Export(OpPrivateKey, pulumi.ToSecret(generatedPrivateKey.PrivateKeyPem))
	} else {
		ctx.Export(OpPrivateKey, pulumi.ToSecret(pulumi.String("")))
	}

	return nil
}
