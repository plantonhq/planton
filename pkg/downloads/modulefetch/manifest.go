package modulefetch

import (
	"context"
	"io"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
)

// maxManifestBytes bounds a manifest read. A release lists about a thousand
// modules per engine with a handful of checksums each, under a megabyte.
const maxManifestBytes = 32 << 20

// Manifest returns the release's module manifest for engine, proved whole,
// fetched once per Fetcher.
//
// A 404 is a *NotFoundError and is never remembered: an engine's manifest is
// published once that engine's modules are stored, so it may appear minutes
// later. A manifest in another format is a *modulemanifest.FormatError; one
// that is not whole, or describes another release or engine, is an
// *InvalidManifestError. Any other failure is an ordinary error worth trying
// again.
func (f *Fetcher) Manifest(ctx context.Context, release string, engine modulemanifest.Engine) (*modulemanifest.Manifest, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := manifestKey{release: release, engine: engine}
	if cached, ok := f.manifests[key]; ok {
		return cached, nil
	}

	resp, err := f.get(ctx, f.ManifestURL(release, engine))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxManifestBytes))
	if err != nil {
		return nil, errors.Wrapf(err, "failed to read the %s module manifest of %s", engine, release)
	}

	manifest, err := parseFor(data, release, engine)
	if err != nil {
		return nil, err
	}
	f.manifests[key] = manifest
	return manifest, nil
}

// parseFor proves a manifest and that it is the one asked for.
func parseFor(data []byte, release string, engine modulemanifest.Engine) (*modulemanifest.Manifest, error) {
	manifest, err := modulemanifest.Parse(data)
	var format *modulemanifest.FormatError
	if errors.As(err, &format) {
		return nil, format
	}
	if err == nil && manifest.ReleaseTag != release {
		err = errors.Errorf("it describes release %s", manifest.ReleaseTag)
	}
	if err == nil && manifest.Engine != engine {
		err = errors.Errorf("it describes the %s modules", manifest.Engine)
	}
	if err != nil {
		return nil, &InvalidManifestError{Release: release, Engine: engine, Err: err}
	}
	return manifest, nil
}
