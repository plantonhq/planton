package provider

import (
	"context"
	"os"
	"sync"

	"github.com/pkg/errors"
	"sigs.k8s.io/yaml"

	"github.com/plantonhq/planton/pkg/iac/permissions"
)

// DeclaredGroups is what a lane's declared identity holds: the kind's
// permission manifest, narrowed to the groups the scenario's acts turn on (the
// first act, plus its second act when the context carries one). Every
// harness's IdentityProvisioner grants exactly these, and the prover records
// them as the groups a passing run held.
func DeclaredGroups(ctx context.Context, tc *KindTestContext) ([]permissions.Group, error) {
	manifest, err := permissions.Load(tc.RepoRoot, tc.Provider, tc.Kind)
	if err != nil {
		return nil, errors.Wrap(err, "the declared identity is built from the kind's permission manifest")
	}
	acts := []string{tc.ManifestPath}
	if secondAct, ok := ctx.Value(SecondActManifestPathKey{}).(string); ok && secondAct != "" {
		acts = append(acts, secondAct)
	}
	specs, err := ActSpecs(acts)
	if err != nil {
		return nil, err
	}
	return permissions.HeldGroups(manifest, specs), nil
}

// ActSpecs reads each act's spec as plain data, for the permission
// conditions to test.
func ActSpecs(paths []string) ([]map[string]interface{}, error) {
	specs := make([]map[string]interface{}, 0, len(paths))
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, errors.Wrap(err, "reading the scenario manifest")
		}
		var act struct {
			Spec map[string]interface{} `json:"spec"`
		}
		if err := yaml.Unmarshal(raw, &act); err != nil {
			return nil, errors.Wrapf(err, "parsing the scenario manifest %s", path)
		}
		specs = append(specs, act.Spec)
	}
	return specs, nil
}

// LaneGrants remembers, per lane, the permissions its declared identity was
// granted, so a harness's GrantPropagationJudge can tell a refusal of a
// granted permission (still spreading through the cloud) from a missing one.
// The zero value is ready to use; it is safe for concurrent lanes.
type LaneGrants struct {
	mu   sync.Mutex
	held map[string]map[string]bool
}

// Record notes the groups a lane's identity holds.
func (l *LaneGrants) Record(tc *KindTestContext, groups []permissions.Group) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held == nil {
		l.held = map[string]map[string]bool{}
	}
	set := map[string]bool{}
	for _, g := range groups {
		for _, p := range g.Permissions {
			set[p] = true
		}
	}
	l.held[laneKey(tc)] = set
}

// Holds reports whether a lane's identity was granted the permission.
func (l *LaneGrants) Holds(tc *KindTestContext, permission string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.held[laneKey(tc)][permission]
}

func laneKey(tc *KindTestContext) string {
	return tc.RunID + "/" + tc.Kind + "/" + tc.ManifestPath + "/" + tc.Engine
}
