package aa_e2e

import (
	"os"

	"github.com/pkg/errors"
	"sigs.k8s.io/yaml"
)

// declaredStoreID reads spec.storeId.value from the manifest a lane applied, after the runner
// resolved its references: a model and a tuple export no store id, so the store they live in is
// the one the manifest names. Scenarios spell fields in camelCase or snake_case; both are read.
// An empty path, or a manifest with no store, gives "".
func declaredStoreID(manifestPath string) (string, error) {
	if manifestPath == "" {
		return "", nil
	}
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return "", errors.Wrap(err, "reading the applied manifest")
	}
	var manifest struct {
		Spec map[string]interface{} `json:"spec"`
	}
	if err := yaml.Unmarshal(raw, &manifest); err != nil {
		return "", errors.Wrapf(err, "parsing the applied manifest %s", manifestPath)
	}
	ref, _ := manifest.Spec["storeId"].(map[string]interface{})
	if ref == nil {
		ref, _ = manifest.Spec["store_id"].(map[string]interface{})
	}
	if ref == nil {
		return "", nil
	}
	if value, _ := ref["value"].(string); value != "" {
		return value, nil
	}
	if ref["valueFrom"] != nil || ref["value_from"] != nil {
		return "", errors.Errorf("%s: spec.storeId is still a reference; the runner resolves it only when the scenario deploys its store as a prerequisite", manifestPath)
	}
	return "", nil
}
