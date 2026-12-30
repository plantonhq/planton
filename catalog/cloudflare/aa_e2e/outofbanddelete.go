package aa_e2e

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/e2e/framework/provider"
)

// outOfBandDeletes are the objects the OUT-OF-BAND-DELETE act deletes
// through Cloudflare's API, per kind, the way a person deleting it in the
// dashboard would. A scenario that declares the act for a kind with none here
// fails loudly.
var outOfBandDeletes = map[string]func(ctx context.Context, c *Client, outputs map[string]string) error{
	"cloudflarer2bucket": deleteR2Bucket,
}

// DeleteOutOfBand implements provider.OutOfBandDeleter.
func (h *Harness) DeleteOutOfBand(ctx context.Context, tc *provider.KindTestContext) error {
	del, ok := outOfBandDeletes[tc.Kind]
	if !ok {
		return errors.Errorf("the Cloudflare harness can't delete a %s out of band", tc.Kind)
	}
	return del(ctx, h.client, stringifyOutputs(tc.Outputs))
}

// r2RecreationBlock is how long R2 refuses a bucket of the same name after a
// delete (code 10073, measured as one minute), plus a margin.
const r2RecreationBlock = 65 * time.Second

// deleteR2Bucket deletes an empty bucket (no scenario writes an object),
// confirms it reads back absent, then waits out R2's same-name recreation
// block, so the recovery apply meets a bucket it can make again.
func deleteR2Bucket(ctx context.Context, c *Client, outputs map[string]string) error {
	bucket := outputs["bucket_name"]
	if bucket == "" {
		return errors.New("no bucket_name in the outputs")
	}
	path := fmt.Sprintf("accounts/%s/r2/buckets/%s", c.AccountID(), bucket)
	if err := c.send(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return errors.Wrapf(err, "deleting R2 bucket %s", bucket)
	}
	exists, err := c.ResourceExists(ctx, path)
	if err != nil {
		return errors.Wrapf(err, "reading R2 bucket %s back after the delete", bucket)
	}
	if exists {
		return errors.Errorf("R2 bucket %s still reads back after its delete", bucket)
	}
	select {
	case <-time.After(r2RecreationBlock):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
