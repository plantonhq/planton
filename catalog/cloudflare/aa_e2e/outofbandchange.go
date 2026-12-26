package aa_e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/e2e/framework/provider"
)

// outOfBandChanges are the settings the REFRESH-CLEAN phase changes through
// Cloudflare's API, per kind: one setting each scenario declares, changed the
// way a person would in the dashboard. A kind with none here gets only the
// clean-refresh half of the phase.
var outOfBandChanges = map[string]func(ctx context.Context, c *Client, outputs map[string]string) (string, error){
	"cloudflareworker": flipWorkerLogpush,
}

// ChangeOutOfBand implements provider.OutOfBandChanger.
func (h *Harness) ChangeOutOfBand(ctx context.Context, tc *provider.KindTestContext) (string, error) {
	change, ok := outOfBandChanges[tc.Kind]
	if !ok {
		return "", nil
	}
	return change(ctx, h.client, stringifyOutputs(tc.Outputs))
}

// flipWorkerLogpush turns a Worker's Logpush the other way (the kind always
// declares it, default off), through the Worker's own edit call.
func flipWorkerLogpush(ctx context.Context, c *Client, outputs map[string]string) (string, error) {
	workerID := outputs["worker_id"]
	if workerID == "" {
		return "", errors.New("no worker_id in the outputs")
	}
	path := fmt.Sprintf("accounts/%s/workers/workers/%s", c.AccountID(), workerID)
	raw, err := c.GetResult(ctx, path)
	if err != nil {
		return "", err
	}
	var worker struct {
		Logpush bool `json:"logpush"`
	}
	if err := json.Unmarshal(raw, &worker); err != nil {
		return "", errors.Wrap(err, "reading the Worker's logpush")
	}
	if err := c.Patch(ctx, path, map[string]interface{}{"logpush": !worker.Logpush}); err != nil {
		return "", err
	}
	return "logpush", nil
}

// Patch sends one authenticated PATCH with a JSON body and requires a 200.
// Only the out-of-band acts write; verification only reads.
func (c *Client) Patch(ctx context.Context, path string, body interface{}) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return errors.Wrapf(err, "encoding the PATCH body for %s", path)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, fmt.Sprintf("%s/%s", apiBaseURL, path), bytes.NewReader(payload))
	if err != nil {
		return errors.Wrapf(err, "failed to build request for %s", path)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return errors.Wrapf(err, "PATCH %s failed", path)
	}
	defer resp.Body.Close()
	answer, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return errors.Errorf("PATCH %s returned %d: %s", path, resp.StatusCode, answer)
	}
	return nil
}
