// Package stagedassets places a catalog kind's files that live in object storage
// on the deploy machine before the IaC engine runs.
//
// Some provider arguments take a local folder and upload what is in it: a
// Cloudflare Worker's static assets are read from assets.directory by the
// provider itself, during plan (to hash the asset manifest) and apply (to upload
// the files). A build that ran somewhere else (a CI job) cannot hand the engine
// a folder on the deploy machine, so the kind lets the spec name an object
// storage folder instead (CloudflareWorker spec.assets.r2), and this package
// downloads that folder into DirName inside the engine's working directory
// before the engine starts. Both modules then hand the provider ModuleDirectory,
// a path relative to the working directory, so the stored value is the same
// string on every plan and apply and only a change in the files themselves
// plans an assets change.
//
// Staging is called from the engines' shared entry points
// (tofumodule.RunOperation for OpenTofu and Terraform, pulumistack.Run for
// Pulumi), so every deploy path that reaches them stages. A destroy needs no
// files and stages nothing.
package stagedassets

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/pkg/errors"
	cloudflareworkerv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflareworker/v1alpha1"
	"google.golang.org/protobuf/proto"
)

// DirName is the folder, inside the engine's working directory, that holds the
// staged files. Both CloudflareWorker modules name the same folder: the
// OpenTofu module's assets_directory local (iac/tf/locals.tf) as a literal,
// the Pulumi module through ModuleDirectory.
const DirName = ".planton-assets"

// ModuleDirectory is the path a module hands the provider for staged files:
// relative to the engine's working directory, so it never varies between runs.
const ModuleDirectory = "./" + DirName

// downloadConcurrency bounds the parallel object reads of one staging run.
const downloadConcurrency = 8

// R2Credentials is the R2 key pair (and optional endpoint override) the engines
// already carry for a Cloudflare connection: provider_config.r2 for Pulumi,
// TF_VAR_r2_* for OpenTofu. An empty pair defers to the storage client's own
// credential chain, exactly as both Worker modules do for r2_bundle.
type R2Credentials struct {
	AccessKeyID     string
	SecretAccessKey string
	// Endpoint overrides the account's default R2 S3 endpoint
	// (https://<account_id>.r2.cloudflarestorage.com) when set.
	Endpoint string
}

// Request is one staging run.
type Request struct {
	// Target is the catalog object the engine deploys (the kind's API resource).
	Target proto.Message
	// WorkDir is the directory the engine runs in (the module directory).
	WorkDir string
	// Destroy marks an operation that only deletes: the folder is created
	// empty, so the engine finds the path the spec names, and nothing is
	// downloaded (a deletion never needs the files, and a build's files may
	// have expired from the bucket).
	Destroy bool
	// R2 is the connection's R2 key pair.
	R2 R2Credentials
}

// ObjectStore lists and reads the objects of an S3-compatible bucket.
type ObjectStore interface {
	// ListKeys returns the key of every object under prefix in bucket.
	ListKeys(ctx context.Context, bucket, prefix string) ([]string, error)
	// Open returns the body of one object.
	Open(ctx context.Context, bucket, key string) (io.ReadCloser, error)
}

// StoreOpener connects to the R2 S3 API of an account with a key pair.
type StoreOpener func(ctx context.Context, accountID string, creds R2Credentials) (ObjectStore, error)

// Stage places the object-storage files the target's spec names into
// <WorkDir>/DirName. For a destroy it creates that folder empty. It does
// nothing for a kind that names no such files, or for a spec that reads its
// files from a local directory.
func Stage(ctx context.Context, req Request) error {
	return stage(ctx, req, openR2Store)
}

func stage(ctx context.Context, req Request, open StoreOpener) error {
	worker, ok := req.Target.(*cloudflareworkerv1alpha1.CloudflareWorker)
	if !ok {
		return nil
	}
	source := worker.GetSpec().GetAssets().GetR2()
	if source == nil {
		return nil
	}
	if req.Destroy {
		dir := filepath.Join(req.WorkDir, DirName)
		if err := os.RemoveAll(dir); err != nil {
			return errors.Wrapf(err, "failed to clear %s", dir)
		}
		return errors.Wrapf(os.MkdirAll(dir, 0o755), "failed to create %s", dir)
	}

	bucket := source.GetBucket().GetValue()
	if bucket == "" {
		return errors.New("spec.assets.r2.bucket has no value: give the bucket name, " +
			"or deploy through a lane that resolves its reference to a CloudflareR2Bucket")
	}
	prefix := folderPrefix(source.GetPrefix())

	store, err := open(ctx, worker.GetSpec().GetAccountId(), req.R2)
	if err != nil {
		return errors.Wrapf(err, "failed to connect to R2 to read the Worker's static assets from r2://%s/%s", bucket, prefix)
	}
	return download(ctx, store, bucket, prefix, filepath.Join(req.WorkDir, DirName))
}

// folderPrefix reads a prefix as a folder: no leading "/", one trailing "/",
// so "site/v1" never matches the objects of "site/v1-old/".
func folderPrefix(prefix string) string {
	prefix = strings.TrimLeft(prefix, "/")
	if prefix == "" {
		return ""
	}
	return strings.TrimRight(prefix, "/") + "/"
}

// download replaces dir with the objects under prefix, each at its key relative
// to prefix.
func download(ctx context.Context, store ObjectStore, bucket, prefix, dir string) error {
	keys, err := store.ListKeys(ctx, bucket, prefix)
	if err != nil {
		return errors.Wrapf(err, "failed to list the Worker's static assets under r2://%s/%s", bucket, prefix)
	}

	type file struct{ key, dest string }
	var files []file
	for _, key := range keys {
		rel := strings.TrimPrefix(key, prefix)
		// A key ending in "/" is a folder marker some upload tools write; it holds no file.
		if rel == "" || strings.HasSuffix(rel, "/") {
			continue
		}
		clean := path.Clean(rel)
		if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
			return errors.Errorf("the R2 object r2://%s/%s cannot be staged: its key leaves the folder r2://%s/%s", bucket, key, bucket, prefix)
		}
		files = append(files, file{key: key, dest: filepath.Join(dir, filepath.FromSlash(clean))})
	}
	if len(files) == 0 {
		return errors.Errorf("the R2 folder r2://%s/%s holds no objects, so the Worker has no static assets to upload: "+
			"upload the site's built files under that prefix, or point spec.assets.r2.prefix at the folder that holds them "+
			"(a build that a lifecycle rule expired must be built and uploaded again)", bucket, prefix)
	}

	// The folder is cleared first: a file the previous build had and this one
	// does not must not be uploaded again.
	if err := os.RemoveAll(dir); err != nil {
		return errors.Wrapf(err, "failed to clear %s", dir)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return errors.Wrapf(err, "failed to create %s", dir)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	work := make(chan file)
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)
	for i := 0; i < downloadConcurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range work {
				if err := downloadOne(ctx, store, bucket, f.key, f.dest); err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
						cancel()
					}
					mu.Unlock()
				}
			}
		}()
	}
	for _, f := range files {
		if ctx.Err() != nil {
			break
		}
		work <- f
	}
	close(work)
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}

	fmt.Printf("staged %d static-asset files from r2://%s/%s into %s\n", len(files), bucket, prefix, dir)
	return nil
}

func downloadOne(ctx context.Context, store ObjectStore, bucket, key, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return errors.Wrapf(err, "failed to create the folder for %s", dest)
	}
	body, err := store.Open(ctx, bucket, key)
	if err != nil {
		return errors.Wrapf(err, "failed to read r2://%s/%s", bucket, key)
	}
	defer body.Close()

	out, err := os.Create(dest)
	if err != nil {
		return errors.Wrapf(err, "failed to create %s", dest)
	}
	if _, err := io.Copy(out, body); err != nil {
		_ = out.Close()
		return errors.Wrapf(err, "failed to download r2://%s/%s", bucket, key)
	}
	return errors.Wrapf(out.Close(), "failed to write %s", dest)
}
