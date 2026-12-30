// The R2 bucket verifier. A bucket is found by its name, as every Cloudflare
// kind is found by its identity; what makes it R2's own verifier is that a
// deploy is proven by what Cloudflare holds for the settings the provider
// can't be trusted to read back:
//
//   - The creation_date output must name the live bucket: a bucket made again
//     under the same name gets a new creation date, so an output that lags
//     the live bucket means the stack recorded a bucket that no longer exists.
//   - The Public Development URL (r2.dev) must be on exactly when the manifest
//     under test says publicAccess: true. The provider never reads this
//     setting back, so state alone can't prove "off" took.
//   - Cloudflare must hold exactly as many bucket lock rules as the manifest
//     declares: none when it declares none, so a rule removed from the spec
//     is proven cleared.
//
// Every live scenario creates its bucket in the default jurisdiction, so the
// reads need no cf-r2-jurisdiction header.
package verify

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"github.com/pkg/errors"
	"sigs.k8s.io/yaml"

	"github.com/plantonhq/planton/e2e/framework/provider"
)

type r2BucketVerifier struct {
	apiPathVerifier
}

func (v *r2BucketVerifier) VerifyExists(ctx context.Context, api API, outputs map[string]string) error {
	if err := v.apiPathVerifier.VerifyExists(ctx, api, outputs); err != nil {
		return err
	}
	bucketPath := "accounts/" + api.AccountID() + "/r2/buckets/" + outputs["bucket_name"]
	if err := verifyR2CreationDate(ctx, api, bucketPath, outputs); err != nil {
		return err
	}
	manifestPath, _ := ctx.Value(provider.ManifestPathKey{}).(string)
	if manifestPath == "" {
		return nil
	}
	want, err := declaredR2Settings(manifestPath)
	if err != nil {
		return err
	}
	if err := verifyR2PublicDevelopmentURL(ctx, api, bucketPath, outputs["bucket_name"], want.publicAccess); err != nil {
		return err
	}
	return verifyR2LockRules(ctx, api, bucketPath, outputs["bucket_name"], want.lockRules)
}

// verifyR2CreationDate holds the creation_date output to the live bucket's,
// compared as instants: Cloudflare writes milliseconds, and a value carried
// through another format may not.
func verifyR2CreationDate(ctx context.Context, api API, bucketPath string, outputs map[string]string) error {
	recorded := outputs["creation_date"]
	if recorded == "" {
		return errors.New("cloudflarer2bucket outputs carry no creation_date")
	}
	raw, err := api.GetResult(ctx, bucketPath)
	if err != nil {
		return errors.Wrap(err, "cloudflarer2bucket: reading the bucket")
	}
	var bucket struct {
		CreationDate string `json:"creation_date"`
	}
	if err := json.Unmarshal(raw, &bucket); err != nil {
		return errors.Wrapf(err, "cloudflarer2bucket: GET %s returned an unparseable bucket", bucketPath)
	}
	same, err := sameInstant(recorded, bucket.CreationDate)
	if err != nil {
		return errors.Wrap(err, "cloudflarer2bucket: comparing creation dates")
	}
	if !same {
		return errors.Errorf("cloudflarer2bucket %s: the creation_date output is %s, the live bucket was made %s",
			outputs["bucket_name"], recorded, bucket.CreationDate)
	}
	return nil
}

func sameInstant(a, b string) (bool, error) {
	ta, err := time.Parse(time.RFC3339Nano, a)
	if err != nil {
		return false, errors.Wrapf(err, "parsing %q", a)
	}
	tb, err := time.Parse(time.RFC3339Nano, b)
	if err != nil {
		return false, errors.Wrapf(err, "parsing %q", b)
	}
	return ta.Equal(tb), nil
}

func verifyR2PublicDevelopmentURL(ctx context.Context, api API, bucketPath, bucket string, want bool) error {
	raw, err := api.GetResult(ctx, bucketPath+"/domains/managed")
	if err != nil {
		return errors.Wrap(err, "cloudflarer2bucket: reading the Public Development URL")
	}
	var managed struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(raw, &managed); err != nil {
		return errors.Wrap(err, "cloudflarer2bucket: unparseable Public Development URL")
	}
	if managed.Enabled != want {
		return errors.Errorf("cloudflarer2bucket %s: Cloudflare holds the Public Development URL enabled=%t, the manifest declares publicAccess %t",
			bucket, managed.Enabled, want)
	}
	return nil
}

func verifyR2LockRules(ctx context.Context, api API, bucketPath, bucket string, want int) error {
	raw, err := api.GetResult(ctx, bucketPath+"/lock")
	if err != nil {
		return errors.Wrap(err, "cloudflarer2bucket: reading the bucket lock rules")
	}
	var lock struct {
		Rules []json.RawMessage `json:"rules"`
	}
	if err := json.Unmarshal(raw, &lock); err != nil {
		return errors.Wrap(err, "cloudflarer2bucket: unparseable bucket lock rules")
	}
	if len(lock.Rules) != want {
		return errors.Errorf("cloudflarer2bucket %s: Cloudflare holds %d bucket lock rules, the manifest declares %d",
			bucket, len(lock.Rules), want)
	}
	return nil
}

// r2SettingsWant is what the manifest under test declares about the settings
// this verifier reads live.
type r2SettingsWant struct {
	publicAccess bool
	lockRules    int
}

func declaredR2Settings(manifestPath string) (r2SettingsWant, error) {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return r2SettingsWant{}, errors.Wrapf(err, "cloudflarer2bucket: reading the manifest %s", manifestPath)
	}
	var manifest struct {
		Spec struct {
			PublicAccess bool `json:"publicAccess"`
			Lock         *struct {
				Rules []json.RawMessage `json:"rules"`
			} `json:"lock"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal(raw, &manifest); err != nil {
		return r2SettingsWant{}, errors.Wrapf(err, "cloudflarer2bucket: parsing the manifest %s", manifestPath)
	}
	want := r2SettingsWant{publicAccess: manifest.Spec.PublicAccess}
	if manifest.Spec.Lock != nil {
		want.lockRules = len(manifest.Spec.Lock.Rules)
	}
	return want, nil
}
