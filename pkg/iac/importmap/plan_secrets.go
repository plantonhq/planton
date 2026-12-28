package importmap

import (
	"errors"
	"fmt"
)

// ErrSecretNotFound is what a cluster Secret reader wraps when the Secret or
// its key isn't there, so a row can say "isn't there" without reading the
// cluster's words.
var ErrSecretNotFound = errors.New("the Secret or its key isn't there")

// secretReadFailure is one failed read: the Secret named, and why in words.
type secretReadFailure struct {
	secret string
	why    string
	detail string
}

// recordingSecretReader wraps a cluster Secret reader and remembers why each
// read failed, so a row whose ID needs a Secret the importer couldn't read
// says why instead of asking a person to type secret material.
type recordingSecretReader struct {
	inner    func(secretName, key string) (string, error)
	failures []secretReadFailure
}

// newRecordingSecretReader wraps inner, which may be nil when the importer
// can't reach the cluster.
func newRecordingSecretReader(inner func(secretName, key string) (string, error)) *recordingSecretReader {
	return &recordingSecretReader{inner: inner}
}

// read reads one key of a Secret, recording a failure in words.
func (r *recordingSecretReader) read(secretName, key string) (string, error) {
	if r.inner == nil {
		r.failures = append(r.failures, secretReadFailure{secret: secretName, why: "can't be reached from where this import runs"})
		return "", errors.New("no cluster Secret reader")
	}
	value, err := r.inner(secretName, key)
	switch {
	case errors.Is(err, ErrSecretNotFound):
		r.failures = append(r.failures, secretReadFailure{secret: secretName, why: "isn't there", detail: err.Error()})
		return "", err
	case err != nil:
		r.failures = append(r.failures, secretReadFailure{secret: secretName, why: "couldn't be read", detail: err.Error()})
		return "", err
	case value == "":
		r.failures = append(r.failures, secretReadFailure{secret: secretName, why: fmt.Sprintf("holds no key %s", key)})
	}
	return value, nil
}

// failureFor explains a row whose missing values include one read from a
// cluster Secret: such a value is never typed, so the row waits until the
// Secret can be read. It returns the reason in words and the cluster's own
// words as the detail; both empty when no missing value is Secret-derived.
func (r *recordingSecretReader) failureFor(missing []string, secretNames map[string]bool) (reason, detail string) {
	secretDerived := false
	for _, name := range missing {
		if secretNames[name] {
			secretDerived = true
		}
	}
	if !secretDerived {
		return "", ""
	}
	failure := secretReadFailure{secret: "its Secret", why: "couldn't be read"}
	if len(r.failures) > 0 {
		failure = r.failures[len(r.failures)-1]
	}
	return fmt.Sprintf("Its ID is read from the cluster, from the Secret %s, which %s. Restore it, then check again.",
		failure.secret, failure.why), failure.detail
}

// reset forgets the failures of the rows before, so each row explains only
// the reads its own resolution made.
func (r *recordingSecretReader) reset() {
	r.failures = nil
}
