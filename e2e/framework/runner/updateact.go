package runner

import (
	"encoding/json"
	"path/filepath"

	"github.com/gruntwork-io/terratest/modules/logger"
	tt "github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/e2e/framework/provider"
)

// The update acts a lane reports, as the proof record names them
// (qa/catalogkindproofrecord/v1 EngineProof.UpdateAct). A lane with no second
// act reports none; a lane whose second act ran but whose plan could not be
// read reports updated, never a guess.
const (
	UpdateActInPlace  = "in_place"
	UpdateActReplaced = "replaced"
	UpdateActUpdated  = "updated"
	UpdateActNone     = "none"
)

// upgradePlanFile is the second act's saved plan, read only to learn what the
// update does; the deploy that follows plans again and applies.
const upgradePlanFile = "upgrade-act.tfplan"

// observeUpdateAct plans the second act before it is applied and says what the
// engine will do to the deployed resource. Prove mode runs OpenTofu only; the
// other engine's lanes report updated.
func observeUpdateAct(tc *provider.KindTestContext) (string, error) {
	if tc.Engine != "terraform" {
		return UpdateActUpdated, nil
	}
	opts, ok := tc.TerraformOpts.(*tt.Options)
	if !ok || opts == nil {
		return UpdateActUpdated, errors.New("terraform options not initialized (runValidate must run first)")
	}
	planPath := filepath.Join(opts.TerraformDir, upgradePlanFile)
	if _, err := tt.RunTerraformCommandE(tc.T, opts, tt.FormatArgs(opts, "plan", "-input=false", "-out="+planPath)...); err != nil {
		return UpdateActUpdated, errors.Wrap(err, "planning the second act failed")
	}
	quiet := *opts
	quiet.Logger = logger.Discard
	planJSON, err := tt.RunTerraformCommandAndGetStdoutE(tc.T, &quiet, "show", "-json", planPath)
	if err != nil {
		return UpdateActUpdated, errors.Wrap(err, "reading the second act's plan failed")
	}
	return updateActOfPlan([]byte(planJSON))
}

// updateActOfPlan reads a saved plan's resource_changes: any resource deleted
// and re-created makes the act replaced; otherwise any create, update or
// delete makes it in_place (the kind changed and kept what it had); a plan of
// no-ops and reads changed nothing.
func updateActOfPlan(planJSON []byte) (string, error) {
	var plan struct {
		ResourceChanges []struct {
			Change struct {
				Actions []string `json:"actions"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(planJSON, &plan); err != nil {
		return UpdateActUpdated, errors.Wrap(err, "decoding the second act's plan")
	}
	act := UpdateActNone
	for _, rc := range plan.ResourceChanges {
		actions := map[string]bool{}
		for _, a := range rc.Change.Actions {
			actions[a] = true
		}
		switch {
		case actions["delete"] && actions["create"]:
			return UpdateActReplaced, nil
		case actions["create"] || actions["update"] || actions["delete"]:
			act = UpdateActInPlace
		}
	}
	return act, nil
}

// StrongestUpdateAct is the act a proof over several scenarios records: in
// place, then replaced, then updated, then none. An empty act (a lane result
// written before acts were recorded) is unknown and ranks below none, so the
// caller can tell it apart.
func StrongestUpdateAct(acts ...string) string {
	rank := map[string]int{UpdateActInPlace: 4, UpdateActReplaced: 3, UpdateActUpdated: 2, UpdateActNone: 1}
	best := ""
	for _, a := range acts {
		if rank[a] > rank[best] {
			best = a
		}
	}
	return best
}
