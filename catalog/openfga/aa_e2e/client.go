package aa_e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/pkg/errors"
)

// Client calls an OpenFGA server's HTTP API with a pre-shared key. The modules under test create,
// change and destroy; the harness observes. Its writes exist for the out-of-band act, which
// deletes an object behind the engine's back.
type Client struct {
	baseURL string
	key     string
	http    *http.Client
}

// NewClient returns a client for the server at baseURL ("http://127.0.0.1:55001").
func NewClient(baseURL, key string) *Client {
	return &Client{baseURL: baseURL, key: key, http: &http.Client{Timeout: 30 * time.Second}}
}

// Get reads one object. A 404 is an honest "does not exist"; any other failure is an error
// carrying OpenFGA's message.
func (c *Client) Get(path string) (map[string]interface{}, bool, error) {
	status, body, err := c.do(http.MethodGet, path, nil)
	if err != nil {
		return nil, false, err
	}
	switch {
	case status == http.StatusNotFound:
		return nil, false, nil
	case status != http.StatusOK:
		return nil, false, errors.Errorf("GET %s answered %d: %s", path, status, errorMessage(body))
	}
	object := map[string]interface{}{}
	if err := json.Unmarshal(body, &object); err != nil {
		return nil, false, errors.Wrapf(err, "decoding the answer to GET %s", path)
	}
	return object, true, nil
}

// Post sends body as JSON and returns OpenFGA's decoded answer.
func (c *Client) Post(path string, body interface{}) (map[string]interface{}, error) {
	status, answer, err := c.do(http.MethodPost, path, body)
	if err != nil {
		return nil, err
	}
	// OpenFGA answers a create with 201 and a read or write with 200.
	if status != http.StatusOK && status != http.StatusCreated {
		return nil, errors.Errorf("POST %s answered %d: %s", path, status, errorMessage(answer))
	}
	object := map[string]interface{}{}
	if len(answer) > 0 {
		if err := json.Unmarshal(answer, &object); err != nil {
			return nil, errors.Wrapf(err, "decoding the answer to POST %s", path)
		}
	}
	return object, nil
}

// Delete removes one object; OpenFGA answers a delete with 204.
func (c *Client) Delete(path string) error {
	status, body, err := c.do(http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	if status != http.StatusNoContent && status != http.StatusOK {
		return errors.Errorf("DELETE %s answered %d: %s", path, status, errorMessage(body))
	}
	return nil
}

// VerifyConnectivity proves the key authenticates by listing one store.
func (c *Client) VerifyConnectivity() error {
	if _, _, err := c.Get("stores?page_size=1"); err != nil {
		return errors.Wrap(err, "the pre-shared key could not list the server's stores")
	}
	return nil
}

func (c *Client) do(method, path string, body interface{}) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.baseURL+"/"+path, reader)
	if err != nil {
		return 0, nil, errors.Wrapf(err, "building %s %s", method, path)
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, errors.Wrapf(err, "%s %s", method, path)
	}
	defer resp.Body.Close()
	answer, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, errors.Wrapf(err, "reading the answer to %s %s", method, path)
	}
	return resp.StatusCode, answer, nil
}

// waitHealthy polls the server's /healthz until it answers 200 or the context ends.
func waitHealthy(ctx context.Context, baseURL string) error {
	client := &http.Client{Timeout: 5 * time.Second}
	var last string
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/healthz", nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
			last = fmt.Sprintf("answered %d: %.200s", resp.StatusCode, body)
		} else {
			last = err.Error()
		}
		select {
		case <-ctx.Done():
			return errors.Errorf("OpenFGA at %s never became healthy (last: %s)", baseURL, last)
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// errorMessage extracts OpenFGA's {"code","message"} error body.
func errorMessage(body []byte) string {
	var envelope struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &envelope) == nil && envelope.Message != "" {
		if envelope.Code != "" {
			return envelope.Code + ": " + envelope.Message
		}
		return envelope.Message
	}
	return fmt.Sprintf("%.200s", body)
}
