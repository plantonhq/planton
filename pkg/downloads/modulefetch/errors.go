package modulefetch

import (
	"errors"
	"fmt"

	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
)

// NotFoundError is a request the downloads host answered 404: nothing is
// published at the URL. For a manifest it means the release has not
// published that engine's modules (yet, or ever); for an artifact a manifest
// lists, it means the release is broken.
type NotFoundError struct {
	URL string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("download failed with HTTP 404: nothing is published at %s", e.URL)
}

// ChecksumMismatchError is a download that arrived whole but whose bytes are
// not the bytes the release published. Nothing was written from them.
type ChecksumMismatchError struct {
	URL, Published, Downloaded string
}

func (e *ChecksumMismatchError) Error() string {
	return fmt.Sprintf("%s: downloaded sha256 %s, published %s", e.URL, e.Downloaded, e.Published)
}

// InvalidManifestError is a manifest that answered but can't be trusted: it
// is not whole, or it describes another release or engine. A manifest in
// another format is not one of these; it is a *modulemanifest.FormatError.
type InvalidManifestError struct {
	Release string
	Engine  modulemanifest.Engine
	Err     error
}

func (e *InvalidManifestError) Error() string {
	return fmt.Sprintf("the %s module manifest of %s can't be trusted: %v", e.Engine, e.Release, e.Err)
}

func (e *InvalidManifestError) Unwrap() error { return e.Err }

// IsNotFound reports whether err is, or wraps, a *NotFoundError.
func IsNotFound(err error) bool {
	var notFound *NotFoundError
	return errors.As(err, &notFound)
}

// IsChecksumMismatch reports whether err is, or wraps, a *ChecksumMismatchError.
func IsChecksumMismatch(err error) bool {
	var mismatch *ChecksumMismatchError
	return errors.As(err, &mismatch)
}

// IsOlderFormat reports whether err is, or wraps, a manifest written before
// module artifacts were stored by checksum: a whole, genuine release whose
// modules this reader does not fetch.
func IsOlderFormat(err error) bool {
	var format *modulemanifest.FormatError
	return errors.As(err, &format) && format.Older()
}
