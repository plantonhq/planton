// The REFRESH-CLEAN phase: right after an apply, the cloud still matches what
// the engine recorded. A drift check reads exactly this -- a refresh compared
// with the state -- so a module whose provider fills in values after a create
// would read "Drifted" after every deploy nobody changed anything in. The
// phase judges the refresh by the rule the platform's drift check uses
// (pkg/iac/driftsettings): a value only the provider computes is never a
// setting. Then, when the harness can change a setting through the provider's
// own API (provider.OutOfBandChanger), it proves the rule hides nothing real:
// that change must read as drift, and an apply puts it back.
//
// It slots after VERIFY-RES (outputs and the deployed identity are known),
// armed per kind by the kind profile's assert_refresh_clean.

package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gruntwork-io/terratest/modules/logger"
	tt "github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/e2e/framework/provider"
	"github.com/plantonhq/planton/pkg/e2e/profile"
	"github.com/plantonhq/planton/pkg/iac/driftsettings"
	"github.com/plantonhq/planton/pkg/iac/tofu/providerschema"
	"github.com/pulumi/pulumi/sdk/v3/go/common/apitype"
)

// PhaseRefreshClean is the phase's name in lane reports.
const PhaseRefreshClean Phase = "REFRESH-CLEAN"

// refreshPlanFile is the phase's saved refresh-only plan, kept apart from any
// plan an apply reads.
const refreshPlanFile = "refresh-clean.tfplan"

// deployPlanFile is the ordinary plan the phase asks, only when a refresh
// changed a value the module leaves to the cloud, whether a deploy would keep
// it; it is never applied.
const deployPlanFile = "refresh-clean-deploy.tfplan"

// refreshCleanArmed reports whether the lane runs REFRESH-CLEAN: the entrypoint
// set it, or the kind's own E2E profile arms it (assert_refresh_clean), which
// every provider's lanes read here so no entrypoint has to plumb it.
func refreshCleanArmed(tc *provider.KindTestContext) bool {
	if tc.AssertRefreshClean {
		return true
	}
	kindProfile, err := profile.LoadKindProfile(tc.RepoRoot, tc.Provider, tc.Kind)
	if err != nil || kindProfile.GetSpec() == nil {
		return false
	}
	return kindProfile.GetSpec().GetAssertRefreshClean()
}

// runRefreshClean checks the refresh is clean, then, when the harness offers
// an out-of-band change, that the change reads as drift and an apply puts it
// back to a clean refresh.
func runRefreshClean(ctx context.Context, tc *provider.KindTestContext, harness provider.Harness) error {
	drifted, err := refreshDrift(tc)
	if err != nil {
		return err
	}
	if len(drifted) > 0 {
		return errors.Errorf("a refresh right after the apply reports settings nobody changed (a drift check would read Drifted after every deploy): %s",
			strings.Join(drifted, "; "))
	}
	changer, ok := harness.(provider.OutOfBandChanger)
	if !ok {
		return nil
	}
	setting, err := changer.ChangeOutOfBand(ctx, tc)
	if err != nil {
		return errors.Wrap(err, "changing a setting outside the engine")
	}
	if setting == "" {
		return nil
	}
	drifted, err = refreshDrift(tc)
	if err != nil {
		return err
	}
	if !namesSetting(drifted, setting) {
		return errors.Errorf("%s was changed through the provider's API but the refresh does not report it (reported: %v): the drift rule would hide a real change",
			setting, drifted)
	}
	if err := runDeploy(tc); err != nil {
		return errors.Wrapf(err, "applying again to put %s back", setting)
	}
	if drifted, err = refreshDrift(tc); err != nil {
		return err
	}
	if len(drifted) > 0 {
		return errors.Errorf("after putting %s back, the refresh still reports: %s", setting, strings.Join(drifted, "; "))
	}
	return nil
}

// namesSetting reports whether a finding names the setting, at its top or
// below it ("logpush", "observability.logs.enabled").
func namesSetting(drifted []string, setting string) bool {
	for _, finding := range drifted {
		_, path, _ := strings.Cut(finding, " ")
		if path == setting || strings.HasPrefix(path, setting+".") || strings.HasPrefix(path, setting+"[") {
			return true
		}
	}
	return false
}

// refreshDrift runs the engine's refresh without applying it and returns each
// changed setting as "<resource> <setting>", sorted.
func refreshDrift(tc *provider.KindTestContext) ([]string, error) {
	switch tc.Engine {
	case "terraform":
		return tofuRefreshDrift(tc)
	case "pulumi":
		return pulumiRefreshDrift(tc)
	default:
		return nil, errors.Errorf("unsupported engine: %s", tc.Engine)
	}
}

// tofuRefreshDrift plans refresh-only, reads the saved plan's resource_drift
// and judges each update with the providers' schema.
func tofuRefreshDrift(tc *provider.KindTestContext) ([]string, error) {
	opts, ok := tc.TerraformOpts.(*tt.Options)
	if !ok || opts == nil {
		return nil, errors.New("terraform options not initialized (runValidate must run first)")
	}
	planPath := filepath.Join(opts.TerraformDir, refreshPlanFile)
	if _, err := tt.RunTerraformCommandE(tc.T, opts, tt.FormatArgs(opts, "plan", "-refresh-only", "-input=false", "-out="+planPath)...); err != nil {
		return nil, errors.Wrap(err, "refresh-only plan failed")
	}
	// The plan and the schema are read, never logged: the schema alone is tens
	// of megabytes for a module that also loads AWS.
	quiet := *opts
	quiet.Logger = logger.Discard
	planJSON, err := tt.RunTerraformCommandAndGetStdoutE(tc.T, &quiet, "show", "-json", planPath)
	if err != nil {
		return nil, errors.Wrap(err, "reading the refresh-only plan failed")
	}
	schemaJSON, err := tt.RunTerraformCommandAndGetStdoutE(tc.T, &quiet, "providers", "schema", "-json")
	if err != nil {
		return nil, errors.Wrap(err, "reading the providers' schema failed")
	}
	schemas, err := providerschema.Decode([]byte(schemaJSON))
	if err != nil {
		return nil, err
	}
	ignored, err := driftsettings.TofuIgnoredChanges(opts.TerraformDir)
	if err != nil {
		return nil, err
	}
	askDeploy := func() (map[string]driftsettings.Planned, error) {
		deployPath := filepath.Join(opts.TerraformDir, deployPlanFile)
		if _, err := tt.RunTerraformCommandE(tc.T, opts, tt.FormatArgs(opts, "plan", "-input=false", "-out="+deployPath)...); err != nil {
			return nil, errors.Wrap(err, "the plan that asks what a deploy keeps failed")
		}
		deployJSON, err := tt.RunTerraformCommandAndGetStdoutE(tc.T, &quiet, "show", "-json", deployPath)
		if err != nil {
			return nil, errors.Wrap(err, "reading the plan that asks what a deploy keeps failed")
		}
		return driftsettings.PlannedChanges([]byte(deployJSON))
	}
	return judgeTofuRefresh([]byte(planJSON), schemas, ignored, askDeploy)
}

// judgeTofuRefresh names each setting a refresh-only plan's resource_drift
// changed, after leaving out the values only each provider computes, the
// settings the module declares it never reconciles (lifecycle.ignore_changes),
// and the values the module leaves to the cloud that a deploy would keep
// (driftsettings.PruneKeptByDeploy). askDeploy runs the ordinary plan that
// answers the last, once, and only when a change touches such a value.
func judgeTofuRefresh(planJSON []byte, schemas *providerschema.Schemas, ignored map[string][]string, askDeploy func() (map[string]driftsettings.Planned, error)) ([]string, error) {
	var plan struct {
		ResourceDrift []struct {
			Address      string `json:"address"`
			Mode         string `json:"mode"`
			Type         string `json:"type"`
			ProviderName string `json:"provider_name"`
			Change       struct {
				Actions []string    `json:"actions"`
				Before  interface{} `json:"before"`
				After   interface{} `json:"after"`
			} `json:"change"`
		} `json:"resource_drift"`
	}
	decoder := json.NewDecoder(strings.NewReader(string(planJSON)))
	decoder.UseNumber()
	if err := decoder.Decode(&plan); err != nil {
		return nil, errors.Wrap(err, "failed to read the refresh-only plan")
	}
	var drifted []string
	var planned map[string]driftsettings.Planned
	for _, resource := range plan.ResourceDrift {
		if resource.Mode == "data" {
			continue
		}
		if contains(resource.Change.Actions, "delete") {
			drifted = append(drifted, resource.Address+" (deleted)")
			continue
		}
		var block *providerschema.Block
		if p := schemas.Provider(resource.ProviderName); p != nil {
			b, err := p.Resource(resource.Type)
			if err != nil {
				return nil, err
			}
			block = b
		}
		skip := ignored[driftsettings.ResourceKey(resource.Address)]
		before := driftsettings.DropIgnored(driftsettings.PruneComputed(resource.Change.Before, block), skip)
		after := driftsettings.DropIgnored(driftsettings.PruneComputed(resource.Change.After, block), skip)
		if driftsettings.TouchesLeftToTheCloud(before, after, block) {
			if planned == nil {
				asked, err := askDeploy()
				if err != nil {
					return nil, err
				}
				planned = asked
			}
			before, after = driftsettings.PruneKeptByDeploy(before, after, planned[resource.Address], block)
		}
		for _, key := range changedKeys(before, after) {
			drifted = append(drifted, resource.Address+" "+key)
		}
	}
	sort.Strings(drifted)
	return drifted, nil
}

// changedKeys are the top-level settings whose values differ.
func changedKeys(before, after interface{}) []string {
	b, _ := before.(map[string]interface{})
	a, _ := after.(map[string]interface{})
	keys := map[string]bool{}
	for k := range b {
		keys[k] = true
	}
	for k := range a {
		keys[k] = true
	}
	var changed []string
	for k := range keys {
		if !driftsettings.SameSetting(b[k], a[k]) {
			changed = append(changed, k)
		}
	}
	sort.Strings(changed)
	return changed
}

// pulumiRefreshDrift previews a refresh, streaming its engine events, and
// judges each refreshed resource by the Pulumi half of the rule.
func pulumiRefreshDrift(tc *provider.KindTestContext) ([]string, error) {
	laneEnv, err := laneEngineEnv(tc)
	if err != nil {
		return nil, err
	}
	laneEnv = append(laneEnv, "PULUMI_ENABLE_STREAMING_JSON_PREVIEW=true")
	args := []string{"refresh", "--stack", tc.StackName, "--preview-only", "--non-interactive", "--json", "--run-program"}
	result, err := runPulumi(tc.ModuleDir, tc.BackendURL, tc.IacInputFilePath, "", args, laneEnv...)
	if err != nil {
		return nil, errors.Wrap(err, "pulumi refresh preview failed")
	}
	exported, err := runPulumi(tc.ModuleDir, tc.BackendURL, "", "", []string{"stack", "export", "--stack", tc.StackName}, laneEnv...)
	if err != nil {
		return nil, errors.Wrap(err, "pulumi stack export failed")
	}
	ignored, err := pulumiIgnoredChanges(exported.Stdout)
	if err != nil {
		return nil, err
	}
	return judgePulumiRefresh(result.Stdout, ignored)
}

// pulumiIgnoredChanges is each resource's ignoreChanges option, by URN, as the
// stack's state keeps it.
func pulumiIgnoredChanges(export string) (map[string][]string, error) {
	var state struct {
		Deployment struct {
			Resources []struct {
				URN           string   `json:"urn"`
				IgnoreChanges []string `json:"ignoreChanges"`
			} `json:"resources"`
		} `json:"deployment"`
	}
	if err := json.Unmarshal([]byte(export), &state); err != nil {
		return nil, errors.Wrap(err, "failed to read the stack's state")
	}
	ignored := map[string][]string{}
	for _, r := range state.Deployment.Resources {
		if len(r.IgnoreChanges) > 0 {
			ignored[r.URN] = r.IgnoreChanges
		}
	}
	return ignored, nil
}

// judgePulumiRefresh names each setting a refresh preview's events show
// changed on a custom resource (never the stack, a component or a provider),
// leaving out the paths the resource's ignoreChanges covers.
func judgePulumiRefresh(events string, ignored map[string][]string) ([]string, error) {
	var drifted []string
	scanner := bufio.NewScanner(strings.NewReader(events))
	scanner.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var event apitype.EngineEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			return nil, errors.Wrap(err, "failed to read a refresh preview event")
		}
		outputs := event.ResOutputsEvent
		if outputs == nil {
			continue
		}
		m := outputs.Metadata
		if m.Old == nil || !m.Old.Custom || strings.HasPrefix(m.Type, "pulumi:providers:") {
			continue
		}
		switch m.Op {
		case apitype.OpDelete:
			drifted = append(drifted, m.URN+" (deleted)")
		case apitype.OpUpdate:
			if m.New == nil {
				continue
			}
			recorded := driftsettings.PulumiState{Inputs: m.Old.Inputs, Outputs: m.Old.Outputs}
			refreshed := driftsettings.PulumiState{Inputs: m.New.Inputs, Outputs: m.New.Outputs}
			var detailed []string
			for path := range m.DetailedDiff {
				detailed = append(detailed, path)
			}
			paths := driftsettings.PulumiDropIgnored(driftsettings.PulumiDiffPaths(detailed, m.Diffs), ignored[m.URN])
			for _, path := range driftsettings.PulumiSettingPaths(paths, recorded, refreshed) {
				applied, inCloud := driftsettings.PulumiValues(path, recorded, refreshed)
				if driftsettings.IsPulumiSecret(applied) || driftsettings.IsPulumiSecret(inCloud) || !driftsettings.SameSetting(applied, inCloud) {
					drifted = append(drifted, fmt.Sprintf("%s %s", m.URN, path))
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, errors.Wrap(err, "failed to read the refresh preview's events")
	}
	sort.Strings(drifted)
	return drifted, nil
}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}
