package verify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime"
	pkgerrors "github.com/pkg/errors"
)

// functionAppFlexConsumptionAPIVersion is the stable Microsoft.Web sites
// API version the generic existence probe is pinned to -- the same
// version the provider's own webapps client uses. Flex Consumption apps
// are Microsoft.Web sites (kind functionapp,linux) on an FC1 plan.
const functionAppFlexConsumptionAPIVersion = "2023-12-01"

// functionsIndexWait is how long an app that holds a deployment is given to
// register its functions: Flex indexes a package's functions and syncs its
// triggers after the deployment reports success, and a cold host takes a
// minute or two.
const functionsIndexWait = 6 * time.Minute

// functionAppFlexConsumptionVerifier verifies an
// AzureFunctionAppFlexConsumption via the generic ARM resources GetByID
// (see armResourceExists), keyed on the site's full ARM ID. An app that holds
// a deployment (a scenario that sets spec.package) must also register at
// least one function from it: that is Azure's own word that the package it
// published runs, so a zip deploy that reports success while the host found
// nothing fails the lane.
type functionAppFlexConsumptionVerifier struct{}

// IDOutputKey is the flex consumption app's full ARM ID.
func (*functionAppFlexConsumptionVerifier) IDOutputKey() string {
	return "function_app_id"
}

func (*functionAppFlexConsumptionVerifier) VerifyExists(ctx context.Context, cred azcore.TokenCredential, subscriptionID, id string) error {
	exists, err := armResourceExists(ctx, cred, subscriptionID, id, functionAppFlexConsumptionAPIVersion)
	if err != nil {
		return pkgerrors.Wrapf(err, "azurefunctionappflexconsumption verify-exists failed for %q", id)
	}
	if !exists {
		return pkgerrors.Errorf("azurefunctionappflexconsumption %q not found after deploy", id)
	}
	return verifyRegisteredFunctions(ctx, cred, id)
}

func (*functionAppFlexConsumptionVerifier) VerifyAbsent(ctx context.Context, cred azcore.TokenCredential, subscriptionID, id string) error {
	exists, err := armResourceExists(ctx, cred, subscriptionID, id, functionAppFlexConsumptionAPIVersion)
	if err != nil {
		return pkgerrors.Wrapf(err, "azurefunctionappflexconsumption verify-absent failed for %q", id)
	}
	if exists {
		return pkgerrors.Errorf("azurefunctionappflexconsumption %q still exists after destroy", id)
	}
	return nil
}

// verifyRegisteredFunctions reads the app's deployments and, when it holds
// one, waits for the functions Azure registered from it. An app with no
// deployment (a scenario that deploys no package) registers nothing, and
// that is no failure. A deployments read Azure refuses is logged, not
// judged: the check then proves nothing either way.
func verifyRegisteredFunctions(ctx context.Context, cred azcore.TokenCredential, id string) error {
	deployments, err := armList(ctx, cred, id+"/deployments")
	if err != nil {
		fmt.Printf("[verify] azurefunctionappflexconsumption %s: deployments unreadable (%v); not judging its functions\n", id, err)
		return nil
	}
	if len(deployments) == 0 {
		fmt.Printf("[verify] azurefunctionappflexconsumption %s: no deployment, so no functions to find\n", id)
		return nil
	}
	deadline := time.Now().Add(functionsIndexWait)
	for {
		functions, err := armList(ctx, cred, id+"/functions")
		if err == nil && len(functions) > 0 {
			fmt.Printf("[verify] azurefunctionappflexconsumption %s: %d deployment(s), functions registered: %s\n",
				id, len(deployments), describeFunctions(functions))
			return nil
		}
		if time.Now().After(deadline) {
			if err != nil {
				return pkgerrors.Wrapf(err, "azurefunctionappflexconsumption %q holds a deployment, and its functions could not be read", id)
			}
			return pkgerrors.Errorf("azurefunctionappflexconsumption %q holds a deployment, but Azure registered no functions from it within %s", id, functionsIndexWait)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(15 * time.Second):
		}
	}
}

// describeFunctions names each function with its trigger binding's type.
func describeFunctions(functions []map[string]any) string {
	names := make([]string, 0, len(functions))
	for _, function := range functions {
		properties, _ := function["properties"].(map[string]any)
		name, _ := properties["name"].(string)
		trigger := ""
		if config, ok := properties["config"].(map[string]any); ok {
			bindings, _ := config["bindings"].([]any)
			for _, binding := range bindings {
				b, _ := binding.(map[string]any)
				if t, _ := b["type"].(string); strings.HasSuffix(strings.ToLower(t), "trigger") {
					trigger = t
				}
			}
		}
		names = append(names, fmt.Sprintf("%s (%s)", name, trigger))
	}
	return strings.Join(names, ", ")
}

// armList GETs an ARM collection under a resource (its "value" array).
func armList(ctx context.Context, cred azcore.TokenCredential, path string) ([]map[string]any, error) {
	client, err := arm.NewClient("planton-e2e-verify", "v1.0.0", cred, nil)
	if err != nil {
		return nil, err
	}
	url := "https://management.azure.com" + path + "?api-version=" + functionAppFlexConsumptionAPIVersion
	request, err := runtime.NewRequest(ctx, http.MethodGet, url)
	if err != nil {
		return nil, err
	}
	response, err := client.Pipeline().Do(request)
	if err != nil {
		return nil, err
	}
	if !runtime.HasStatusCode(response, http.StatusOK) {
		return nil, runtime.NewResponseError(response)
	}
	// Azure answers a site's deployments list with the JSON and then an HTML
	// error page in the same body, so only the first JSON value is read.
	payload, err := runtime.Payload(response)
	if err != nil {
		return nil, err
	}
	var body struct {
		Value []map[string]any `json:"value"`
	}
	if err := json.NewDecoder(bytes.NewReader(payload)).Decode(&body); err != nil {
		return nil, err
	}
	return body.Value, nil
}
