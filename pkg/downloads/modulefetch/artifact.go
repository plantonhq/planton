package modulefetch

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/pkg/errors"
)

// DownloadGzip downloads the gzipped artifact stored at sha256, decompresses
// it and writes it to destPath, executable, but only when the downloaded
// bytes hash to sha256.
//
// The compressed bytes are written to a temporary file and hashed on the way,
// and only bytes that match are decompressed. Checking first keeps the two
// failures apart: a broken transfer stays an ordinary error worth retrying,
// and bytes that arrived whole but are not the published ones are a
// *ChecksumMismatchError -- never a decompression error that hides what
// happened. The result is written beside destPath under a name of its own
// and renamed into place, so a crash, a cancellation, a mismatch or another
// download of the same bytes never leaves a partial or unverified file at
// destPath.
func (f *Fetcher) DownloadGzip(ctx context.Context, sha256 string, destPath string) error {
	start := time.Now()
	url := f.BlobURL(sha256)
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return errors.Wrapf(err, "failed to create %s", dir)
	}

	compressed, err := os.CreateTemp(dir, filepath.Base(destPath)+".*.gz.tmp")
	if err != nil {
		return errors.Wrapf(err, "failed to create a temporary file in %s", dir)
	}
	defer os.Remove(compressed.Name())
	defer compressed.Close()
	if err := f.fetchVerified(ctx, url, sha256, compressed); err != nil {
		return err
	}
	if _, err := compressed.Seek(0, io.SeekStart); err != nil {
		return errors.Wrap(err, "failed to reread the verified download")
	}

	gzReader, err := gzip.NewReader(compressed)
	if err != nil {
		return errors.Wrap(err, "failed to create gzip reader")
	}
	defer gzReader.Close()

	n, err := writeInto(destPath, gzReader)
	if err != nil {
		return err
	}
	f.logf("Downloaded module artifact %s (%d bytes, %s, sha256 verified)", url, n, time.Since(start).Round(time.Millisecond))
	return nil
}

// DownloadZip downloads the zip artifact stored at sha256 and extracts it to
// destDir, but only when the downloaded bytes hash to sha256. The zip is
// written to a temporary file first (extraction needs random access);
// nothing is extracted from bytes that do not match, and destDir is cleared
// before extracting, so a directory nobody could vouch for never mixes its
// files into the verified module.
func (f *Fetcher) DownloadZip(ctx context.Context, sha256 string, destDir string) error {
	start := time.Now()
	url := f.BlobURL(sha256)

	tmp, err := os.CreateTemp("", "planton-module-*.zip")
	if err != nil {
		return errors.Wrap(err, "failed to create a temporary file")
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if err := f.fetchVerified(ctx, url, sha256, tmp); err != nil {
		return err
	}

	if err := os.RemoveAll(destDir); err != nil {
		return errors.Wrapf(err, "failed to clear %s before extracting", destDir)
	}
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return errors.Wrapf(err, "failed to create %s", destDir)
	}
	if err := extractZip(tmp.Name(), destDir); err != nil {
		os.RemoveAll(destDir)
		return errors.Wrap(err, "failed to extract zip file")
	}
	f.logf("Downloaded and extracted module artifact %s (%s, sha256 verified)", url, time.Since(start).Round(time.Millisecond))
	return nil
}

// fetchVerified downloads url into dst and proves the bytes hash to want.
func (f *Fetcher) fetchVerified(ctx context.Context, url, want string, dst io.Writer) error {
	resp, err := f.get(ctx, url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	hasher := sha256.New()
	if _, err := io.Copy(io.MultiWriter(dst, hasher), resp.Body); err != nil {
		return errors.Wrapf(err, "failed to download %s", url)
	}
	if got := hex.EncodeToString(hasher.Sum(nil)); got != want {
		return &ChecksumMismatchError{URL: url, Published: want, Downloaded: got}
	}
	return nil
}

// writeInto writes r to destPath, executable, through a temporary file of its
// own beside it and a rename.
func writeInto(destPath string, r io.Reader) (int64, error) {
	out, err := os.CreateTemp(filepath.Dir(destPath), filepath.Base(destPath)+".*.tmp")
	if err != nil {
		return 0, errors.Wrapf(err, "failed to create a temporary file beside %s", destPath)
	}
	tmpPath := out.Name()
	n, copyErr := io.Copy(out, r)
	closeErr := out.Close()
	if copyErr == nil && closeErr == nil {
		closeErr = os.Chmod(tmpPath, 0755)
	}
	if copyErr != nil || closeErr != nil {
		os.Remove(tmpPath)
		if copyErr != nil {
			return 0, errors.Wrap(copyErr, "failed to extract gzip content")
		}
		return 0, errors.Wrap(closeErr, "failed to finalize the extracted file")
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		os.Remove(tmpPath)
		return 0, errors.Wrapf(err, "failed to move the extracted file to %s", destPath)
	}
	return n, nil
}
