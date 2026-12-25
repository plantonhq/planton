package importsettle

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // a thumbprint is a SHA-1
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"strings"
	"testing"
	"time"

	"software.sslmate.com/src/go-pkcs12"
)

const certificateAddress = "azurerm_container_app_environment_certificate.main"

// certificate makes a key and a certificate for it, signed by parent (or by
// itself when parent is nil).
func certificate(t *testing.T, name string, parent *x509.Certificate, parentKey *ecdsa.PrivateKey, ca bool) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(time.Now().UnixNano()),
		Subject:               pkix.Name{CommonName: name},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  ca,
		BasicConstraintsValid: true,
	}
	signer, signerKey := template, key
	if parent != nil {
		signer, signerKey = parent, parentKey
	}
	der, err := x509.CreateCertificate(rand.Reader, template, signer, &key.PublicKey, signerKey)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return parsed, key
}

func thumbprint(c *x509.Certificate) string {
	sum := sha1.Sum(c.Raw) //nolint:gosec // a thumbprint is a SHA-1
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

// imported is the state an import of the certificate leaves: Azure's
// thumbprint, and no file or password (null, or the empty string a typed
// provider may write).
func imported(thumb string, blob string) []byte {
	return []byte(`{"version":4,"resources":[{"mode":"managed","type":"azurerm_container_app_environment_certificate","name":"main",` +
		`"instances":[{"attributes":{"id":"c","thumbprint":"` + thumb + `","certificate_blob_base64":` + blob + `,"certificate_password":null}}]}]}`)
}

func planned(pfx []byte, password string) map[string]map[string]any {
	return map[string]map[string]any{certificateAddress: {
		"certificate_blob_base64": base64.StdEncoding.EncodeToString(pfx),
		"certificate_password":    password,
	}}
}

func TestTheSameCertificateIsRecordedWhateverItsEncoding(t *testing.T) {
	ca, caKey := certificate(t, "test ca", nil, nil, true)
	leaf, leafKey := certificate(t, "app.example.com", ca, caKey, false)
	for name, tc := range map[string]struct {
		encoder  *pkcs12.Encoder
		password string
		thumb    string
		blob     string
	}{
		"legacy RC2, as the e2e scenario's file": {pkcs12.LegacyRC2, "pw", thumbprint(leaf), "null"},
		"OpenSSL 3's AES":                        {pkcs12.Modern, "pw", thumbprint(leaf), "null"},
		"a lower-case thumbprint":                {pkcs12.Modern, "pw", strings.ToLower(thumbprint(leaf)), "null"},
		"an empty string for the unread file":    {pkcs12.Modern, "pw", thumbprint(leaf), `""`},
		"a passwordless file":                    {pkcs12.Passwordless, "", thumbprint(leaf), "null"},
	} {
		t.Run(name, func(t *testing.T) {
			pfx, err := tc.encoder.Encode(leafKey, leaf, []*x509.Certificate{ca}, tc.password)
			if err != nil {
				t.Fatal(err)
			}
			got, settled, err := Settle(imported(tc.thumb, tc.blob), []string{certificateAddress}, planned(pfx, tc.password))
			if err != nil {
				t.Fatal(err)
			}
			if len(settled) != 2 || settled[0].Shape != ConfirmedValue {
				t.Fatalf("settled %v", settled)
			}
			var state map[string]any
			if err := json.Unmarshal(got, &state); err != nil {
				t.Fatal(err)
			}
			attributes := state["resources"].([]any)[0].(map[string]any)["instances"].([]any)[0].(map[string]any)["attributes"].(map[string]any)
			if attributes["certificate_blob_base64"] != base64.StdEncoding.EncodeToString(pfx) || attributes["certificate_password"] != tc.password {
				t.Fatalf("the file and password were not recorded: %v", attributes)
			}
			for _, word := range Attributes(settled) {
				if strings.Contains(word, tc.password+"\"") || strings.Contains(word, "MII") {
					t.Fatalf("a log word carries a value: %s", word)
				}
			}
		})
	}
}

func TestAnotherCertificateIsNeverRecorded(t *testing.T) {
	live, _ := certificate(t, "the one in Azure", nil, nil, false)
	other, otherKey := certificate(t, "app.example.com", nil, nil, false)
	pfx, err := pkcs12.Modern.Encode(otherKey, other, nil, "pw")
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		document []byte
		planned  map[string]map[string]any
	}{
		"a different certificate": {imported(thumbprint(live), "null"), planned(pfx, "pw")},
		"the wrong password":      {imported(thumbprint(other), "null"), planned(pfx, "not it")},
		"a file that isn't one":   {imported(thumbprint(other), "null"), map[string]map[string]any{certificateAddress: {"certificate_blob_base64": "bm90IGEgcGZ4", "certificate_password": "pw"}}},
		"no planned values":       {imported(thumbprint(other), "null"), nil},
		"no thumbprint":           {imported("", "null"), planned(pfx, "pw")},
		"a file already recorded": {imported(thumbprint(other), `"kept"`), planned(pfx, "pw")},
	} {
		t.Run(name, func(t *testing.T) {
			got, settled, err := Settle(tc.document, []string{certificateAddress}, tc.planned)
			if err != nil {
				t.Fatal(err)
			}
			if settled != nil || string(got) != string(tc.document) {
				t.Fatalf("settled %v:\n%s", settled, got)
			}
		})
	}
}
