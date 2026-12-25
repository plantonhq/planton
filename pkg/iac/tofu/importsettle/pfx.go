package importsettle

import (
	"crypto/sha1" //nolint:gosec // a certificate's thumbprint is its SHA-1, by definition; nothing is protected by it
	"encoding/base64"
	"encoding/hex"
	"strings"

	"software.sslmate.com/src/go-pkcs12"
)

// pfxMatchesThumbprint confirms a PKCS #12 file (base64, in the attribute
// named blob, opened with the one named password) when the SHA-1 of its leaf
// certificate, the one its private key belongs to, equals the hex thumbprint
// the cloud returned in the attribute named thumbprint. Case is ignored, since
// clouds print it either way. A file that won't open confirms nothing.
func pfxMatchesThumbprint(blob, password, thumbprint string) func(planned, imported map[string]any) bool {
	return func(planned, imported map[string]any) bool {
		encoded, _ := planned[blob].(string)
		secret, _ := planned[password].(string)
		want, _ := imported[thumbprint].(string)
		if encoded == "" || want == "" {
			return false
		}
		data, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return false
		}
		_, leaf, _, err := pkcs12.DecodeChain(data, secret)
		if err != nil || leaf == nil {
			return false
		}
		sum := sha1.Sum(leaf.Raw) //nolint:gosec // see the import above
		return strings.EqualFold(hex.EncodeToString(sum[:]), want)
	}
}
