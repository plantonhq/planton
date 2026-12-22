package aa_e2e

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/plantonhq/planton/e2e/framework/provider"
)

// envSmoke runs TestSmoke_RealServer, which starts a real OpenFGA server in Docker.
const envSmoke = "PLANTON_OPENFGA_HARNESS_SMOKE"

// TestSmoke_RealServer proves the harness against a real server, with no engine: Setup starts
// the container and exports the key, objects are written over the API as the modules would, and
// every verifier reads them; Teardown removes the container.
func TestSmoke_RealServer(t *testing.T) {
	if os.Getenv(envSmoke) != "1" {
		t.Skipf("set %s=1 to start a real OpenFGA server in Docker", envSmoke)
	}
	t.Setenv(envAPIURL, "")
	t.Setenv(envAPIToken, "")
	ctx := context.Background()
	suffix, err := newKey()
	if err != nil {
		t.Fatal(err)
	}
	h := NewHarness("smoke-" + suffix[:8])
	if err := h.Setup(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := h.Teardown(ctx); err != nil {
			t.Error(err)
		}
		if out, _ := docker(ctx, "ps", "-a", "--filter", "name="+containerName(h.runID), "-q"); strings.TrimSpace(out) != "" {
			t.Errorf("Teardown left container %s", out)
		}
	})
	if os.Getenv(envAPIURL) != h.apiURL || os.Getenv(envAPIToken) != h.key {
		t.Fatal("Setup must export the server's address and key")
	}
	if err := NewClient(h.apiURL, "wrong").VerifyConnectivity(); err == nil {
		t.Fatal("the server must refuse any other key")
	}

	store, err := h.client.Post("stores", map[string]interface{}{"name": "smoke"})
	if err != nil {
		t.Fatal(err)
	}
	storeID, _ := store["id"].(string)
	model, err := h.client.Post("stores/"+storeID+"/authorization-models", map[string]interface{}{
		"schema_version": "1.1",
		"type_definitions": []interface{}{
			map[string]interface{}{"type": "user"},
			map[string]interface{}{
				"type":      "document",
				"relations": map[string]interface{}{"viewer": map[string]interface{}{"this": map[string]interface{}{}}},
				"metadata": map[string]interface{}{"relations": map[string]interface{}{
					"viewer": map[string]interface{}{"directly_related_user_types": []interface{}{map[string]interface{}{"type": "user"}}},
				}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	modelID, _ := model["authorization_model_id"].(string)
	tuple := map[string]interface{}{"user": "user:anne", "relation": "viewer", "object": "document:budget"}
	if _, err := h.client.Post("stores/"+storeID+"/write", map[string]interface{}{
		"writes": map[string]interface{}{"tuple_keys": []interface{}{tuple}}, "authorization_model_id": modelID,
	}); err != nil {
		t.Fatal(err)
	}
	t.Logf("store %s, model %s", storeID, modelID)

	withStore := "spec:\n  storeId:\n    value: " + storeID + "\n"
	storeCtx := manifestContext(t, "store.yaml", "spec:\n  name: smoke\n")
	modelCtx := manifestContext(t, "model.yaml", withStore)
	tupleCtx := manifestContext(t, "tuple.yaml", withStore)
	if err := h.VerifyDeployed(storeCtx, "openfgastore", map[string]interface{}{"id": storeID}); err != nil {
		t.Fatal(err)
	}
	if err := h.VerifyDeployed(modelCtx, "openfgaauthorizationmodel", map[string]interface{}{"id": modelID}); err != nil {
		t.Fatal(err)
	}
	if err := h.VerifyDeployed(tupleCtx, "openfgarelationshiptuple", tuple); err != nil {
		t.Fatal(err)
	}
	if err := h.VerifyDeployed(tupleCtx, "openfgarelationshiptuple", map[string]interface{}{"user": "user:bob", "relation": "viewer", "object": "document:budget"}); err == nil {
		t.Error("a tuple never written must not be found")
	}
	// The negative check replaced the tuple the harness remembers; read the
	// real one again, as the model's is below.
	if err := h.VerifyDeployed(tupleCtx, "openfgarelationshiptuple", tuple); err != nil {
		t.Fatal(err)
	}
	if err := h.VerifyDeployed(modelCtx, "openfgaauthorizationmodel", map[string]interface{}{"id": "01ARZ3NDEKTSV4RRFFQ69G5FAV"}); err == nil {
		t.Error("a model never written must not be found")
	}
	if err := h.VerifyDeployed(modelCtx, "openfgaauthorizationmodel", map[string]interface{}{"id": modelID}); err != nil {
		t.Fatal(err)
	}

	// Destroy truths, reached the way the modules' destroys reach them.
	if err := h.DeleteOutOfBand(tupleCtx, &provider.KindTestContext{Kind: "openfgarelationshiptuple"}); err != nil {
		t.Fatal(err)
	}
	if err := h.VerifyDestroyed(tupleCtx, "openfgarelationshiptuple"); err != nil {
		t.Error(err)
	}
	if err := h.VerifyDestroyed(modelCtx, "openfgaauthorizationmodel"); err != nil {
		t.Error(err)
	}
	if err := h.VerifyDestroyed(storeCtx, "openfgastore"); err == nil {
		t.Error("a live store must fail its destroy check")
	}
	if err := h.DeleteOutOfBand(storeCtx, &provider.KindTestContext{Kind: "openfgastore"}); err != nil {
		t.Fatal(err)
	}
	if err := h.VerifyDestroyed(storeCtx, "openfgastore"); err != nil {
		t.Error(err)
	}
}
