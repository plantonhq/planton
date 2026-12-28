package importmap

import (
	"fmt"
	"strings"
)

// recordingSecretReader wraps a cluster Secret reader and remembers why each
// read failed, so a row whose ID needs a Secret the importer couldn't read
// says why instead of asking a person to type secret material.
type recordingSecretReader struct {
	inner    func(secretName, key string) (string, error)
	failures []string
}

// newRecordingSecretReader wraps inner, which may be nil when the importer
// can't reach the cluster.
func newRecordingSecretReader(inner func(secretName, key string) (string, error)) *recordingSecretReader {
	return &recordingSecretReader{inner: inner}
}

// read reads one key of a Secret, recording a failure in words.
func (r *recordingSecretReader) read(secretName, key string) (string, error) {
	if r.inner == nil {
		r.failures = append(r.failures, fmt.Sprintf("the Secret %s can't be reached from here", secretName))
		return "", fmt.Errorf("no cluster Secret reader")
	}
	value, err := r.inner(secretName, key)
	if err != nil {
		r.failures = append(r.failures, fmt.Sprintf("the Secret %s couldn't be read: %v", secretName, err))
		return "", err
	}
	if value == "" {
		r.failures = append(r.failures, fmt.Sprintf("the Secret %s holds no key %s", secretName, key))
	}
	return value, nil
}

// failureFor explains a row whose missing values include one read from a
// cluster Secret: such a value is never typed, so the row imports only by an
// ID given for it. Empty when no missing value is Secret-derived.
func (r *recordingSecretReader) failureFor(missing []string, secretNames map[string]bool) string {
	var secret []string
	for _, name := range missing {
		if secretNames[name] {
			secret = append(secret, name)
		}
	}
	if len(secret) == 0 {
		return ""
	}
	why := "the Secret couldn't be read"
	if len(r.failures) > 0 {
		why = r.failures[len(r.failures)-1]
	}
	return fmt.Sprintf("Its ID is built from %s, read from the cluster where it is deployed, and %s. "+
		"Secret material is never typed into an import: restore the Secret, then plan the import again.",
		strings.Join(secret, ", "), why)
}

// reset forgets the failures of the rows before, so each row explains only
// the reads its own resolution made.
func (r *recordingSecretReader) reset() {
	r.failures = nil
}
