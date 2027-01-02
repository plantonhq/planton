package packagepublish

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime"
	"github.com/pkg/errors"
)

// sitesAPIVersion is the Microsoft.Web API version the reads use.
const sitesAPIVersion = "2024-04-01"

// armScope is the audience Azure's deployment endpoint (the app's scm host)
// accepts, the same as Azure Resource Manager's.
const armScope = "https://management.azure.com/.default"

// deploymentRecord is what Azure says about one deployment.
type deploymentRecord struct {
	Status     int    `json:"status"`
	StatusText string `json:"status_text"`
	Complete   bool   `json:"complete"`
	Active     bool   `json:"active"`
	Deployer   string `json:"deployer"`
	LogURL     string `json:"log_url"`
}

// azureClients is the reads and the one write a Flex publish makes. The SDK
// pipeline satisfies it through armClients; tests substitute recorded answers.
type azureClients interface {
	// ActiveDeployer is the deployer of the app's active deployment, empty
	// when it has none.
	ActiveDeployer(ctx context.Context, siteID string) (string, error)
	// ScmHost is the app's deployment host (<app>.scm.azurewebsites.net).
	ScmHost(ctx context.Context, siteID string) (string, error)
	// Publish posts the zip to OneDeploy and returns the deployment's status URL.
	Publish(ctx context.Context, scmHost string, zip io.Reader, size int64, deployer string) (string, error)
	// Deployment reads one deployment's record.
	Deployment(ctx context.Context, statusURL string) (deploymentRecord, error)
	// DeploymentLog is a deployment's log messages.
	DeploymentLog(ctx context.Context, logURL string) ([]string, error)
}

type armClients struct {
	pipeline   runtime.Pipeline
	credential azcore.TokenCredential
	http       *http.Client
}

func newAzureClients(signIn AzureSignIn) (azureClients, error) {
	credential, err := signIn.credential()
	if err != nil {
		return nil, err
	}
	client, err := arm.NewClient("planton-package-publish", "v1.0.0", credential, nil)
	if err != nil {
		return nil, err
	}
	return armClients{pipeline: client.Pipeline(), credential: credential, http: http.DefaultClient}, nil
}

func (c armClients) armGet(ctx context.Context, path string, out any) error {
	request, err := runtime.NewRequest(ctx, http.MethodGet,
		"https://management.azure.com"+path+"?api-version="+sitesAPIVersion)
	if err != nil {
		return err
	}
	response, err := c.pipeline.Do(request)
	if err != nil {
		return err
	}
	if !runtime.HasStatusCode(response, http.StatusOK) {
		return runtime.NewResponseError(response)
	}
	body, err := runtime.Payload(response)
	if err != nil {
		return err
	}
	return firstJSONValue(body, out)
}

// firstJSONValue decodes the first JSON value in body and ignores what follows:
// Azure answers a site's deployments list with the JSON and then an HTML error
// page in the same body, so a strict decode refuses an answer that holds
// everything asked for.
func firstJSONValue(body []byte, out any) error {
	return json.NewDecoder(bytes.NewReader(body)).Decode(out)
}

func (c armClients) ActiveDeployer(ctx context.Context, siteID string) (string, error) {
	var body struct {
		Value []struct {
			Properties deploymentRecord `json:"properties"`
		} `json:"value"`
	}
	if err := c.armGet(ctx, siteID+"/deployments", &body); err != nil {
		return "", err
	}
	for _, deployment := range body.Value {
		if deployment.Properties.Active {
			return deployment.Properties.Deployer, nil
		}
	}
	return "", nil
}

func (c armClients) ScmHost(ctx context.Context, siteID string) (string, error) {
	var body struct {
		Properties struct {
			EnabledHostNames []string `json:"enabledHostNames"`
		} `json:"properties"`
	}
	if err := c.armGet(ctx, siteID, &body); err != nil {
		return "", err
	}
	for _, host := range body.Properties.EnabledHostNames {
		if strings.Contains(host, ".scm.") {
			return host, nil
		}
	}
	return "", errors.New("Azure lists no deployment (scm) host for the app")
}

// scmDo sends one request to the app's deployment host with an Entra token:
// the host accepts Azure Resource Manager's audience, so no basic-auth
// publishing credential is needed.
func (c armClients) scmDo(ctx context.Context, method, target string, body io.Reader, size int64) (*http.Response, error) {
	token, err := c.credential.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{armScope}})
	if err != nil {
		return nil, errors.Wrap(err, "failed to get a token for Azure's deployment endpoint")
	}
	request, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+token.Token)
	if body != nil {
		request.Header.Set("Content-Type", "application/zip")
		request.ContentLength = size
	}
	return c.http.Do(request)
}

func (c armClients) Publish(ctx context.Context, scmHost string, zip io.Reader, size int64, deployer string) (string, error) {
	target := fmt.Sprintf("https://%s/api/publish?RemoteBuild=false&Deployer=%s", scmHost, url.QueryEscape(deployer))
	response, err := c.scmDo(ctx, http.MethodPost, target, zip, size)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted && response.StatusCode != http.StatusOK {
		text, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return "", errors.Errorf("%s: %s", response.Status, strings.TrimSpace(string(text)))
	}
	location := response.Header.Get("Location")
	if location == "" {
		return "", errors.New("Azure accepted the package but named no deployment to follow")
	}
	return location, nil
}

func (c armClients) Deployment(ctx context.Context, statusURL string) (deploymentRecord, error) {
	var record deploymentRecord
	response, err := c.scmDo(ctx, http.MethodGet, statusURL, nil, 0)
	if err != nil {
		return record, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return record, errors.Errorf("reading the deployment: %s", response.Status)
	}
	return record, json.NewDecoder(response.Body).Decode(&record)
}

func (c armClients) DeploymentLog(ctx context.Context, logURL string) ([]string, error) {
	if logURL == "" {
		return nil, nil
	}
	response, err := c.scmDo(ctx, http.MethodGet, logURL, nil, 0)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	var entries []struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(response.Body).Decode(&entries); err != nil {
		return nil, err
	}
	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
		if message := strings.TrimSpace(entry.Message); message != "" {
			lines = append(lines, message)
		}
	}
	return lines, nil
}
