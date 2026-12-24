package runner

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tt "github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/e2e/framework/provider"
	"github.com/plantonhq/planton/pkg/iac/iacinput/iacinputproviderconfig"
	"github.com/plantonhq/planton/pkg/iac/iacinput/providerenvvars"
)

// IdentityAnnotation makes a scenario deploy as an identity the harness
// creates for it rather than the harness's own administrative credentials.
// The value is provider-interpreted (see provider.IdentityProvisioner); the
// Kubernetes harness accepts "declared" and
// "declared-minus:<apiGroup>/<resource>:<verb>,<verb>". The identity applies
// to the kind under test only: its fixture chain deploys as the
// harness does, because the fixtures are the lane's stage, not its subject.
const IdentityAnnotation = "planton.dev/e2e-identity"

// PhaseIdentity is the phase that creates the lane's identity, after the
// fixtures and SETUP (the identity may need to exist in a fixture-created
// namespace) and before VALIDATE (the binding reads it).
const PhaseIdentity Phase = "IDENTITY"

// provisionIdentity resolves the annotation, requires the harness capability,
// and records the provider configuration on the context so every manifest
// binding uses it. secondAct is the scenario's prepared second act, or empty:
// the harness receives it on the context (provider.SecondActManifestPathKey)
// so the one identity that deploys both acts holds what each uses. The
// returned cleanup is a no-op when the scenario declares no identity.
func provisionIdentity(ctx context.Context, tc *provider.KindTestContext, harness provider.Harness, secondAct string) (func(), error) {
	spec, err := ManifestAnnotation(tc.ManifestPath, IdentityAnnotation)
	if err != nil {
		return func() {}, nil
	}
	if spec = proveIdentitySpec(spec); spec == "" {
		return func() {}, nil
	}
	if secondAct != "" {
		ctx = context.WithValue(ctx, provider.SecondActManifestPathKey{}, secondAct)
	}
	provisioner, ok := harness.(provider.IdentityProvisioner)
	if !ok {
		return func() {}, errors.Errorf("scenario declares %s: %q but the %s harness does not implement provider.IdentityProvisioner",
			IdentityAnnotation, spec, tc.Provider)
	}
	lanef(tc.T, "  [identity] deploying as %q", spec)
	path, cleanup, err := provisioner.ProvisionIdentity(ctx, tc, spec)
	if err != nil {
		return func() {}, errors.Wrapf(err, "provisioning the lane's identity (%s)", spec)
	}
	tc.IdentityProviderConfig = path
	return cleanup, nil
}

// laneProviderConfig is the provider configuration a manifest binding uses:
// the lane's identity when the scenario declared one, else the kind's
// opt-in fixture (or none, the harness's ambient posture).
func laneProviderConfig(tc *provider.KindTestContext, manifestPath string) (*iacinputproviderconfig.ProviderConfig, error) {
	if tc.IdentityProviderConfig == "" {
		return LoadProviderConfigFixture(tc.ModuleDir, manifestPath)
	}
	detected, err := LoadProviderConfigFixture(tc.ModuleDir, manifestPath)
	if err != nil {
		return nil, err
	}
	config := &iacinputproviderconfig.ProviderConfig{Path: tc.IdentityProviderConfig}
	if detected != nil {
		config.Provider = detected.Provider
		return config, nil
	}
	detection, err := detectProvider(manifestPath)
	if err != nil {
		return nil, err
	}
	config.Provider = detection
	return config, nil
}

// laneEngineEnv is the lane identity's credential as environment variables,
// for the Pulumi calls that deploy, re-plan and destroy the kind under test.
// The identity's provider configuration already reaches the program through
// the iac-input, and the modules build their providers from it; this closes
// the one path it does not cover. A Pulumi program inherits the test
// process's environment, so a resource or lookup that rides the default
// provider would otherwise authenticate as the harness's own administrative
// credential and the lane would prove nothing. The variables are the ones the
// Terraform arm already receives (BuildTerraformInput derives them from the
// same iac-input), so both engines see the same single identity. Empty when
// the scenario declares no identity: the lane keeps the harness's posture.
func laneEngineEnv(tc *provider.KindTestContext) ([]string, error) {
	if tc.IdentityProviderConfig == "" {
		return nil, nil
	}
	iacInput, err := os.ReadFile(tc.IacInputFilePath)
	if err != nil {
		return nil, errors.Wrap(err, "reading the lane's iac-input to derive its identity's credential environment")
	}
	vars, err := providerenvvars.GetEnvVarsWithOptions(string(iacInput), providerenvvars.Options{
		FileCacheLoc: filepath.Dir(tc.IacInputFilePath),
		Engine:       providerenvvars.EngineReadsEnvironment,
	})
	if err != nil {
		return nil, errors.Wrap(err, "deriving the lane identity's credential environment")
	}
	env := make([]string, 0, len(vars))
	for name, value := range vars {
		env = append(env, name+"="+value)
	}
	sort.Strings(env)
	return env, nil
}

// Bounds on retrying a deploy refused for a permission the lane's identity
// holds (provider.GrantPropagationJudge): measured on Discovery Engine,
// Dialogflow and Cloud Deploy, whose caches lagged a minute past the
// identity's own acceptance.
var (
	propagationRetryInterval = 60 * time.Second
	propagationRetryBudget   = 6 * time.Minute
)

// deployWhileGrantsPropagate runs an engine step (a deploy, the second plan,
// a drift plan, a recovery or a destroy) and, when the harness judges its
// failure a refusal of a permission the lane's identity holds, or of its
// sign-in still spreading, waits and runs it again until it succeeds, fails
// another way, or the budget is spent.
// Lanes without a declared identity, and harnesses without the capability,
// deploy once.
func deployWhileGrantsPropagate(tc *provider.KindTestContext, harness provider.Harness, deploy func() error) error {
	judge, ok := harness.(provider.GrantPropagationJudge)
	err := deploy()
	if err == nil || !ok || tc.IdentityProviderConfig == "" {
		return err
	}
	deadline := time.Now().Add(propagationRetryBudget)
	for attempt := 1; err != nil && time.Now().Before(deadline); attempt++ {
		permission, held := judge.HeldPermissionRefused(tc, err)
		if !held {
			return err
		}
		lanef(tc.T, "  [identity] refused %s, which the lane's identity holds: the grant is still propagating; running the step again in %s (retry %d)",
			refusedWhat(permission), propagationRetryInterval, attempt)
		time.Sleep(propagationRetryInterval)
		if untainted, untaintErr := untaintAfterRefusedRead(tc); untaintErr != nil {
			return errors.Wrapf(err, "and keeping what the refused deploy created failed: %v", untaintErr)
		} else if len(untainted) > 0 {
			lanef(tc.T, "  [identity] kept %s: created before the refused read, so the retry reads it rather than replacing it",
				strings.Join(untainted, ", "))
		}
		err = deploy()
	}
	return err
}

// untaintAfterRefusedRead keeps what a refused deploy already created. The
// provider creates the object, then reads it back; when the read is refused
// for a grant still propagating, Terraform marks the new object tainted, and
// the retry would destroy and create it again. Some objects can never be
// created again under the same name (a Private CA certificate template's id
// is held after delete), and none needs it: the object is the lane's own and
// whole, so the retry untaints it and reads it with the grant in place.
// Pulumi records such an object with its error and updates it on the next
// run, so only Terraform lanes untaint.
func untaintAfterRefusedRead(tc *provider.KindTestContext) ([]string, error) {
	if tc.Engine != "terraform" {
		return nil, nil
	}
	opts, ok := tc.TerraformOpts.(*tt.Options)
	if !ok || opts == nil {
		return nil, nil
	}
	state, err := tt.RunTerraformCommandAndGetStdoutE(tc.T, opts, "show", "-json")
	if err != nil {
		return nil, errors.Wrap(err, "reading the state")
	}
	addresses, err := taintedAddresses([]byte(state))
	if err != nil {
		return nil, err
	}
	for _, address := range addresses {
		if _, err := tt.RunTerraformCommandE(tc.T, opts, "untaint", address); err != nil {
			return nil, errors.Wrapf(err, "untainting %s", address)
		}
	}
	return addresses, nil
}

// taintedAddresses lists the tainted resources in `show -json` state, child
// modules included.
func taintedAddresses(showJSON []byte) ([]string, error) {
	type module struct {
		Resources []struct {
			Address string `json:"address"`
			Tainted bool   `json:"tainted"`
		} `json:"resources"`
		ChildModules []json.RawMessage `json:"child_modules"`
	}
	var state struct {
		Values *struct {
			RootModule json.RawMessage `json:"root_module"`
		} `json:"values"`
	}
	if err := json.Unmarshal(showJSON, &state); err != nil {
		return nil, errors.Wrap(err, "parsing the state")
	}
	if state.Values == nil {
		return nil, nil
	}
	var addresses []string
	pending := []json.RawMessage{state.Values.RootModule}
	for len(pending) > 0 {
		var m module
		if err := json.Unmarshal(pending[0], &m); err != nil {
			return nil, errors.Wrap(err, "parsing a state module")
		}
		pending = append(pending[1:], m.ChildModules...)
		for _, resource := range m.Resources {
			if resource.Tainted {
				addresses = append(addresses, resource.Address)
			}
		}
	}
	return addresses, nil
}

// refusedWhat names a refusal for the lane's log: its permission, or, for a
// refusal the harness judged as propagation without one (a sign-in secret
// not yet everywhere), that.
func refusedWhat(permission string) string {
	if permission == "" {
		return "a sign-in or permission"
	}
	return permission
}

// importWhileGrantsPropagate runs the import round-trip and, like
// deployWhileGrantsPropagate, runs it again when its failure is one the
// harness judges as the lane's identity still propagating: the round-trip
// asks the cloud for tokens and reads of its own, and a server that has not
// yet received the lane's new credential refuses them minutes after the
// deploy succeeded. The deployed state is put back before each retry.
func importWhileGrantsPropagate(tc *provider.KindTestContext, harness provider.Harness) ([]string, int, error) {
	attributes, imported, err := runImportRoundTrip(tc)
	judge, ok := harness.(provider.GrantPropagationJudge)
	if err == nil || !ok || tc.IdentityProviderConfig == "" {
		return attributes, imported, err
	}
	deadline := time.Now().Add(propagationRetryBudget)
	for attempt := 1; err != nil && time.Now().Before(deadline); attempt++ {
		var unreadable *importInputsUnreadableError
		var notAdoptable *notAdoptableError
		if errors.As(err, &unreadable) || errors.As(err, &notAdoptable) {
			return attributes, imported, err
		}
		permission, held := judge.HeldPermissionRefused(tc, err)
		if !held {
			return attributes, imported, err
		}
		lanef(tc.T, "  [identity] the import was refused %s, which the lane's identity holds: importing again in %s (retry %d)",
			refusedWhat(permission), propagationRetryInterval, attempt)
		if restoreErr := restoreRoundTripState(tc); restoreErr != nil {
			return attributes, imported, errors.Wrapf(err, "and putting the deployed state back for a retry failed: %v", restoreErr)
		}
		time.Sleep(propagationRetryInterval)
		attributes, imported, err = runImportRoundTrip(tc)
	}
	return attributes, imported, err
}
