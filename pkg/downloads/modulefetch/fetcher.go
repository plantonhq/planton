// Package modulefetch fetches a release's platform IaC modules the one way
// Planton trusts: read the release's module manifest for the engine, take the
// sha256 it lists for the artifact, download the bytes stored at that
// checksum, and keep them only if they hash to it.
//
// Every reader of released modules goes through here -- the planton CLI's
// Pulumi binaries and OpenTofu zips, and the platform's runner -- so a module
// is never run from bytes its release did not publish, and the URL grammar
// lives in exactly one place (package downloads). Callers keep their own
// words: the errors here are typed (NotFoundError, ChecksumMismatchError,
// InvalidManifestError, and modulemanifest.FormatError for a release from
// before module artifacts were stored by checksum), and each caller turns
// them into the sentence its person reads.
package modulefetch

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/plantonhq/planton/pkg/downloads"
	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
)

// Fetcher fetches module manifests and module artifacts. One Fetcher serves
// a process: it remembers every manifest it proved, because a published
// manifest never changes. The zero value is not usable; call New.
type Fetcher struct {
	// Client sends every request. New gives it timeouts sized for module
	// binaries of tens of megabytes.
	Client *http.Client
	// UserAgent names the caller to the downloads host.
	UserAgent string
	// Logf, when set, receives one line per download and retry.
	Logf func(format string, args ...any)
	// ManifestURL and BlobURL compose the download addresses; tests point
	// them at a local server.
	ManifestURL func(release string, engine modulemanifest.Engine) string
	BlobURL     func(sha256 string) string

	mu        sync.Mutex
	manifests map[manifestKey]*modulemanifest.Manifest
}

// manifestKey names one published manifest: a release's manifest for one
// engine.
type manifestKey struct {
	release string
	engine  modulemanifest.Engine
}

// New returns a Fetcher that names itself userAgent to the downloads host.
func New(userAgent string) *Fetcher {
	return &Fetcher{
		Client: &http.Client{
			// The overall timeout caps a whole download, so a hung connection
			// never blocks its caller for good.
			Timeout: 5 * time.Minute,
			Transport: &http.Transport{
				TLSHandshakeTimeout:   10 * time.Second,
				ResponseHeaderTimeout: 30 * time.Second,
				DialContext:           (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
			},
		},
		UserAgent:   userAgent,
		ManifestURL: downloads.BuildModuleManifestURL,
		BlobURL:     downloads.BuildModuleBlobURL,
		manifests:   map[manifestKey]*modulemanifest.Manifest{},
	}
}

func (f *Fetcher) logf(format string, args ...any) {
	if f.Logf != nil {
		f.Logf(format, args...)
	}
}
