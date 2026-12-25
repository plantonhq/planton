package importsettle

import (
	"crypto"
	"crypto/x509"
	"encoding/pem"
)

// keyMatchesCertificate confirms a private key (PEM, in the planned attribute
// named key) when its public half is the public key of the certificate the
// cloud returned (PEM, in the imported attribute named certificate; its first
// certificate block, the leaf, when it holds a chain). A public key has one
// private key, and the cloud checked the pair when the certificate was
// uploaded, so a match means the configured key is the one the cloud holds.
// A key or certificate that won't parse confirms nothing.
func keyMatchesCertificate(key, certificate string) func(planned, imported map[string]any) bool {
	return func(planned, imported map[string]any) bool {
		keyPEM, _ := planned[key].(string)
		certificatePEM, _ := imported[certificate].(string)
		if keyPEM == "" || certificatePEM == "" {
			return false
		}
		leaf := firstCertificate([]byte(certificatePEM))
		if leaf == nil {
			return false
		}
		public := publicKeyOf([]byte(keyPEM))
		if public == nil {
			return false
		}
		matcher, ok := leaf.PublicKey.(interface{ Equal(crypto.PublicKey) bool })
		return ok && matcher.Equal(public)
	}
}

// firstCertificate is the first CERTIFICATE block of a PEM document, parsed,
// or nil when there is none.
func firstCertificate(document []byte) *x509.Certificate {
	for {
		var block *pem.Block
		block, document = pem.Decode(document)
		if block == nil {
			return nil
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		parsed, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil
		}
		return parsed
	}
}

// publicKeyOf is the public half of the first private key in a PEM document,
// in any of the encodings a certificate's key ships in (PKCS #8, PKCS #1 for
// RSA, SEC 1 for EC), or nil when there is none.
func publicKeyOf(document []byte) crypto.PublicKey {
	for {
		var block *pem.Block
		block, document = pem.Decode(document)
		if block == nil {
			return nil
		}
		var signer crypto.Signer
		switch block.Type {
		case "PRIVATE KEY":
			parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
			if err != nil {
				return nil
			}
			signer, _ = parsed.(crypto.Signer)
		case "RSA PRIVATE KEY":
			parsed, err := x509.ParsePKCS1PrivateKey(block.Bytes)
			if err != nil {
				return nil
			}
			signer = parsed
		case "EC PRIVATE KEY":
			parsed, err := x509.ParseECPrivateKey(block.Bytes)
			if err != nil {
				return nil
			}
			signer = parsed
		default:
			continue
		}
		if signer == nil {
			return nil
		}
		return signer.Public()
	}
}
