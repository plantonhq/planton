package importsettle

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"reflect"
	"testing"
	"time"
)

// selfSigned is a PEM certificate for key, signed by itself.
func selfSigned(t *testing.T, key crypto.Signer) string {
	t.Helper()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: "origin.example.com"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func pkcs8(t *testing.T, key crypto.Signer) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func rsaKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func ecKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestAKeyIsConfirmedByTheCertificateItBelongsTo(t *testing.T) {
	rsaPair, ecPair := rsaKey(t), ecKey(t)
	_, edPair, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ecSEC1, err := x509.MarshalECPrivateKey(ecPair)
	if err != nil {
		t.Fatal(err)
	}
	other := ecKey(t)
	for name, tc := range map[string]struct {
		key, certificate string
		want             bool
	}{
		"RSA in PKCS #1": {string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsaPair)})), selfSigned(t, rsaPair), true},
		"RSA in PKCS #8": {pkcs8(t, rsaPair), selfSigned(t, rsaPair), true},
		"EC in SEC 1":    {string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: ecSEC1})), selfSigned(t, ecPair), true},
		"EC in PKCS #8":  {pkcs8(t, ecPair), selfSigned(t, ecPair), true},
		"Ed25519":        {pkcs8(t, edPair), selfSigned(t, edPair), true},
		// A chain names its leaf first, and the leaf is the certificate the
		// key belongs to.
		"the leaf of a chain":           {pkcs8(t, ecPair), selfSigned(t, ecPair) + selfSigned(t, other), true},
		"another key":                   {pkcs8(t, other), selfSigned(t, ecPair), false},
		"a key behind a chain's issuer": {pkcs8(t, other), selfSigned(t, ecPair) + selfSigned(t, other), false},
		"no key":                        {"", selfSigned(t, ecPair), false},
		"no certificate":                {pkcs8(t, ecPair), "", false},
		"a key that isn't one":          {"-----BEGIN PRIVATE KEY-----\nbm90IGEga2V5\n-----END PRIVATE KEY-----\n", selfSigned(t, ecPair), false},
		"a certificate that isn't one":  {pkcs8(t, ecPair), "-----BEGIN CERTIFICATE-----\nbm90IGEgY2VydA==\n-----END CERTIFICATE-----\n", false},
		"text that isn't PEM":           {"not pem", "not pem", false},
	} {
		t.Run(name, func(t *testing.T) {
			got := keyMatchesCertificate("private_key", "certificate")(
				map[string]any{"private_key": tc.key}, map[string]any{"certificate": tc.certificate})
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// certificateState is the state an import of a certificate leaves: the
// certificate the cloud returned, and no key.
func certificateState(t *testing.T, resourceType, certificatePEM string) []byte {
	t.Helper()
	attributes, err := json.Marshal(map[string]any{"id": "c", "certificate": certificatePEM, "private_key": nil})
	if err != nil {
		t.Fatal(err)
	}
	return []byte(`{"version":4,"resources":[{"mode":"managed","type":"` + resourceType + `","name":"this",` +
		`"instances":[{"index_key":0,"attributes":` + string(attributes) + `}]}]}`)
}

func TestAnImportRecordsTheKeyOfTheCertificateTheCloudReturned(t *testing.T) {
	key := ecKey(t)
	certificatePEM := selfSigned(t, key)
	for _, resourceType := range []string{
		"google_compute_ssl_certificate",
		"google_compute_region_ssl_certificate",
		"cloudflare_authenticated_origin_pulls_certificate",
		"cloudflare_authenticated_origin_pulls_hostname_certificate",
	} {
		t.Run(resourceType, func(t *testing.T) {
			address := resourceType + ".this[0]"
			for name, tc := range map[string]struct {
				key  string
				want []Settled
			}{
				"its own key": {pkcs8(t, key), []Settled{{Attribute: address + ".private_key", Shape: ConfirmedValue}}},
				"another key": {pkcs8(t, ecKey(t)), nil},
			} {
				t.Run(name, func(t *testing.T) {
					planned := map[string]map[string]any{address: {"certificate": certificatePEM, "private_key": tc.key}}
					out, settled, err := Settle(certificateState(t, resourceType, certificatePEM), []string{address}, planned)
					if err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(settled, tc.want) {
						t.Fatalf("settled %v, want %v", settled, tc.want)
					}
					if tc.want != nil {
						var state struct {
							Resources []struct {
								Instances []struct {
									Attributes map[string]any `json:"attributes"`
								} `json:"instances"`
							} `json:"resources"`
						}
						if err := json.Unmarshal(out, &state); err != nil {
							t.Fatal(err)
						}
						if got := state.Resources[0].Instances[0].Attributes["private_key"]; got != tc.key {
							t.Fatalf("recorded %v, want the configured key", got)
						}
					}
				})
			}
		})
	}
}
