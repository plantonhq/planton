// Package labelkeys holds the one domain every key Planton stamps lives
// under, and the two spellings the clouds accept.
//
// Kubernetes labels and AWS tags take the domain as a prefix
// ("planton.dev/id"). Google Cloud labels, Azure tags and DigitalOcean tags
// refuse "/" (Google and DigitalOcean also refuse "."; Azure DNS refuses any
// special character in a tag name), so there the key is the normalized form
// "planton_dev_id": letters, digits and underscores only, the one spelling
// every one of those clouds accepts, and the exact form Prometheus gives
// "planton.dev/id". Each provider's key package
// (provider/<cloud>/<cloud>{tag,label}keys) builds its keys from these two
// constants; the OpenTofu modules spell the same keys as literals, held equal
// by hack/guards/ensure_cross_engine_tag_keys.sh.
package labelkeys

const (
	// Domain is the prefix of every key Planton stamps where the cloud takes
	// a "/" in a key: Kubernetes labels and annotations, AWS tags.
	Domain = "planton.dev"
	// NormalizedPrefix is the prefix where the cloud refuses "/": Google
	// Cloud labels, Azure tags, DigitalOcean tags.
	NormalizedPrefix = "planton_dev_"
)
