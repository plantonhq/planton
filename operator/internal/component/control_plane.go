package component

import (
	"context"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	v1 "github.com/plantonhq/planton/operator/api/v1"
	"github.com/plantonhq/planton/operator/internal/resources"
)

// ControlPlane deploys the Planton control plane monolith as a Kubernetes
// Deployment with all internal connections wired to the operator-managed data
// layer and supporting services.
type ControlPlane struct{ Base }

func (cp *ControlPlane) Name() string { return "controlplane" }

func (cp *ControlPlane) Dependencies(planton *v1.PlantonPlatform) []string {
	// The identity dependency is unconditional because sign-in is: the
	// control plane boots as an OIDC relying party and performs EAGER issuer
	// discovery at startup -- the identity server must be serving before the
	// JVM comes up, or the Spring context fails and the pod crash-loops
	// through no fault of its own.
	// The policy engine is unconditional because authorization is: every
	// request the control plane serves is answered by OpenFGA, and its store
	// id reaches the pod through the openfga component's bootstrap ConfigMap
	// (ConfigMapKeyRef) -- the pod literally cannot start before that exists,
	// so the dependency makes the wait an explained status instead of a
	// CreateContainerConfigError.
	deps := []string{"postgresql", "redis", "temporal", "identity", "openfga"}
	// With the vault component enabled, the control plane's VAULT_TOKEN is a
	// SecretKeyRef into the token Secret the openbao component mints -- same
	// tie as the FGA ConfigMap above: depend on it so the wait is an
	// explained status, and so the vault is initialized, unsealed,
	// engine-mounted, and the token minted before the first Java consumer
	// dials it.
	if isVaultEnabled(planton) {
		deps = append(deps, "openbao")
	}
	return deps
}

func (cp *ControlPlane) IsEnabled(_ *v1.PlantonPlatform) bool { return true }

func (cp *ControlPlane) Reconcile(ctx context.Context, c client.Client, _ *runtime.Scheme, planton *v1.PlantonPlatform) (Result, error) {
	log := logf.FromContext(ctx).WithValues("component", cp.Name())
	ownerRef := cp.OwnerReferenceFor(planton)

	cfg := cp.buildConfig(planton, ownerRef)

	// The vault token the Deployment projects is minted by the openbao
	// component, which this one depends on -- so the Secret exists by the
	// time this runs, and its accessor goes on the pod template: a token
	// re-issued after a restore is a new string the running pod would never
	// see, and the changed accessor is what rolls it.
	if cfg.Vault != nil {
		accessor, found, err := readVaultTokenAccessor(ctx, c, planton)
		if err != nil {
			return Result{}, err
		}
		if !found {
			return Result{
				Ready:   false,
				Reason:  v1.ComponentReasonWaitingForDependency,
				Object:  &v1.ComponentObjectReference{Kind: "Secret", Name: resources.OpenBAOTokenSecretName(planton.Name)},
				Message: fmt.Sprintf("Waiting for the vault component to mint the control plane's token into Secret %s", resources.OpenBAOTokenSecretName(planton.Name)),
			}, nil
		}
		cfg.Vault.TokenAccessor = accessor
	}

	// Every Secret spec.email names must exist with its keys BEFORE the
	// Deployment projects them, or the pod sits in FailedMount with no reason
	// anyone can read. A finding is reported as this component's message and
	// the pod is rendered as if no email were declared: the platform keeps
	// running, invitations stay links, and the person reads exactly which
	// Secret to create. The 30-second requeue picks it up when it appears.
	emailPreflight, err := preflightEmailSecrets(ctx, c, planton)
	if err != nil {
		return Result{}, fmt.Errorf("preflighting email Secrets: %w", err)
	}
	if emailPreflight != "" {
		cfg.Email = nil
	}

	// The GitHub declaration follows the same discipline: every App Secret
	// is preflighted, a host whose App cannot be honored keeps its place with
	// the reason beside it, and the facts ConfigMap the control plane mounts
	// is written every pass so a corrected declaration is live without a
	// pod roll.
	doorPublic := false
	if posture, resolved := frontDoorPosture(planton); resolved {
		doorPublic = posture.Public()
	}
	githubBinding, githubRefusal, err := resolveGithub(ctx, c, planton, doorPublic)
	if err != nil {
		return Result{}, fmt.Errorf("preflighting GitHub App Secrets: %w", err)
	}
	cfg.Github = githubBinding
	facts, err := resources.GithubFactsConfigMap(planton.Name, planton.Namespace,
		resources.GithubFactsFrom(githubBinding, doorPublic), ownerRef)
	if err != nil {
		return Result{}, err
	}
	if err := cp.ApplyTypedObject(ctx, c, facts); err != nil {
		return Result{}, fmt.Errorf("applying GitHub facts ConfigMap: %w", err)
	}

	if cfg.Identity == nil {
		// Unreachable in a healthy pass (the identity dependency implies a
		// resolved front-door URL), but a Deployment without the identity arm
		// must never be rendered -- there is no unauthenticated arm to fall
		// back to.
		return Result{Ready: false, Message: "Waiting for the front-door URL before wiring sign-in"}, nil
	}

	// The Deployment about to be rendered references the CloudOps auth token
	// by Secret name (the direct-dial bearer both sides hold) -- mint it
	// first, or the pod sits in CreateContainerConfigError. The runner
	// component reconciles AFTER this one (it depends on controlplane), so
	// it cannot be the one to break the tie.
	if cfg.Runner != nil {
		if _, err := EnsureCloudOpsToken(ctx, c, planton.Name, planton.Namespace, ownerRef); err != nil {
			return Result{}, fmt.Errorf("ensuring runner CloudOps token: %w", err)
		}
	}

	// The Deployment references the secrets key by Secret name when the vault
	// is off; mint it first, for the same reason as the CloudOps token.
	if cfg.SecretsKey != nil {
		if err := ensureSecretsKey(ctx, c, planton, ownerRef); err != nil {
			return Result{}, fmt.Errorf("ensuring the platform's secrets key: %w", err)
		}
	}

	// The dedicated ServiceAccount exists on every install (annotation-free by
	// default) so granting the platform a cloud identity later is a pure spec
	// edit -- the pod already runs as it.
	if err := cp.ApplyTypedObject(ctx, c, resources.ControlPlaneServiceAccount(cfg)); err != nil {
		return Result{}, fmt.Errorf("applying ControlPlane ServiceAccount: %w", err)
	}

	// The installation's read grant: the control plane reads its own
	// PlantonPlatform to answer its console's Installation page. On every
	// install, before the Deployment, so the first page load never meets a
	// refusal the operator was about to fix.
	if err := cp.ApplyTypedObject(ctx, c, resources.ControlPlaneInstallationReadRole(cfg)); err != nil {
		return Result{}, fmt.Errorf("applying ControlPlane installation read Role: %w", err)
	}
	if err := cp.ApplyTypedObject(ctx, c, resources.ControlPlaneInstallationReadRoleBinding(cfg)); err != nil {
		return Result{}, fmt.Errorf("applying ControlPlane installation read RoleBinding: %w", err)
	}

	// The badge-verification grant precedes the Deployment: the control
	// plane's kubernetes-auth arm probes its own TokenReview permission at
	// boot and fails startup without it, so applying the grant after the pod
	// starts would be a crash-loop by construction. Applied whenever the
	// runner is enabled (the badge arm's activation follows the runner env).
	if cfg.Runner != nil {
		if err := cp.ApplyTypedObject(ctx, c, resources.ControlPlaneTokenReviewerClusterRole(cfg)); err != nil {
			return Result{}, fmt.Errorf("applying ControlPlane token-reviewer ClusterRole: %w", err)
		}
		if err := cp.ApplyTypedObject(ctx, c, resources.ControlPlaneTokenReviewerClusterRoleBinding(cfg)); err != nil {
			return Result{}, fmt.Errorf("applying ControlPlane token-reviewer ClusterRoleBinding: %w", err)
		}
	}

	deploy := resources.ControlPlaneDeployment(cfg)
	if err := cp.ApplyTypedObject(ctx, c, deploy); err != nil {
		return Result{}, fmt.Errorf("applying ControlPlane Deployment: %w", err)
	}

	svc := resources.ControlPlaneService(planton.Name, planton.Namespace, ownerRef)
	if err := cp.ApplyTypedObject(ctx, c, svc); err != nil {
		return Result{}, fmt.Errorf("applying ControlPlane Service: %w", err)
	}

	deployName := resources.ControlPlaneDeploymentName(planton.Name)
	ready, err := cp.IsDeploymentReady(ctx, c, deployName, planton.Namespace)
	if err != nil {
		return Result{}, fmt.Errorf("checking ControlPlane readiness: %w", err)
	}
	workload := DeploymentRef(deployName).Sized(resources.SizingControlPlane)
	if !ready {
		log.Info("ControlPlane not ready")
		return cp.NotReady(ctx, c, planton.Namespace, workload, "Waiting for ControlPlane Deployment"), nil
	}

	// A healthy pod under a declaration that could not be honored is not
	// Ready: "Ready" means what the manifest declared is what runs.
	if emailPreflight != "" {
		log.Info("ControlPlane running without the declared email", "reason", emailPreflight)
		return Refused(emailPreflight), nil
	}
	if githubRefusal != "" {
		log.Info("ControlPlane running without a declared GitHub App", "reason", githubRefusal)
		return Refused(githubRefusal), nil
	}

	log.Info("ControlPlane ready")
	return cp.Ready(ctx, c, planton.Namespace, "ControlPlane healthy", workload), nil
}

func (cp *ControlPlane) buildConfig(planton *v1.PlantonPlatform, ownerRef *metav1.OwnerReference) resources.ControlPlaneConfig {
	cfg := resources.ControlPlaneConfig{
		CRName:     planton.Name,
		Resources:  resources.EffectiveFor(resources.SizingControlPlane, &planton.Spec),
		Namespace:  planton.Namespace,
		Version:    planton.Spec.Version,
		OwnerRef:   ownerRef,
		Replicas:   1,
		PostgreSQL: resources.PostgreSQLConnection(planton.Name, planton.Namespace),
		Redis:      resources.RedisConnection(planton.Name, planton.Namespace),
		Temporal:   resources.TemporalConnection(planton.Name, planton.Namespace),
	}

	if planton.Spec.ControlPlane != nil {
		if planton.Spec.ControlPlane.Replicas != nil {
			cfg.Replicas = *planton.Spec.ControlPlane.Replicas
		}
		if planton.Spec.ControlPlane.Image != nil {
			cfg.ImageRepository = planton.Spec.ControlPlane.Image.Repository
			cfg.ImageTag = planton.Spec.ControlPlane.Image.Tag
		}
		cfg.ExternalConfigSecretName = planton.Spec.ControlPlane.ExternalConfigSecretName
		cfg.IacModulesVersion = planton.Spec.ControlPlane.IacModulesVersion
		cfg.ServiceAccountAnnotations = planton.Spec.ControlPlane.ServiceAccountAnnotations
	}
	cfg.TracesEndpoint = tracesEndpoint(planton)

	// The platform vault is present or absent -- never a placeholder. Enabled:
	// the real OpenBAO address + the control plane's own token by Secret
	// reference (the accessor that rolls the pod is read from that Secret in
	// Reconcile). Disabled: an explicit PLANTON_VAULT_ENABLED=false (the Java
	// side treats missing VAULT_ADDR withOUT that opt-out as a loud boot
	// failure, protecting the hosted deployment shape from silently losing
	// its vault).
	if isVaultEnabled(planton) {
		conn := resources.OpenBAOConnection(planton.Name, planton.Namespace)
		cfg.Vault = &resources.VaultBinding{
			APIAddr:         conn.APIAddr,
			TokenSecretName: conn.TokenSecretName,
			TokenKey:        conn.TokenKey,
		}
	} else {
		// With the vault off, the platform keeps its secrets in its own
		// database under the secrets key (ensured in Reconcile before the
		// Deployment references it).
		cfg.SecretsKey = &resources.SecretsKeyBinding{SecretName: secretsKeySecretName(planton)}
	}

	cfg.SecretBackend = declaredSecretBackend(planton)
	cfg.License = effectiveLicense(planton)
	cfg.Email = effectiveEmail(planton)

	cfg.OpenFGA = resources.OpenFGAConnection(planton.Name, planton.Namespace)

	if isNeo4jEnabled(planton) {
		conn := resources.Neo4jConnection(planton.Name, planton.Namespace)
		cfg.Neo4j = &conn
	}

	if isRunnerEnabled(planton) {
		cfg.Runner = &resources.RunnerBinding{
			CloudOpsSecretName: resources.RunnerCloudOpsSecretName(planton.Name),
			DirectDialHost:     resources.RunnerServiceFQDN(planton.Name, planton.Namespace),
			BuildEnabled:       isBuildEffective(planton),
		}
	}

	// The control plane always runs as an OIDC relying party against the
	// bundled identity server -- there is no unauthenticated arm. The
	// front-door URL is always known by the time this executes: the
	// controlplane component depends on identity, which does not report Ready
	// until the URL has resolved (and the gateway URL is deterministic).
	if publicURL, resolved := frontDoorURL(planton); resolved && publicURL != "" {
		realm := identityRealm(planton)
		cfg.Identity = &resources.IdentityBinding{
			IssuerURL: resources.IdentityIssuerURL(publicURL, realm),
			// Split horizon: everything the control plane FETCHES from the
			// issuer (discovery, JWKS, token, userinfo) goes to the identity
			// Service in-cluster, while token validation stays pinned to the
			// advertised issuer above. Removes the "cluster must hairpin its
			// own public hostname" requirement -- and in gateway mode the
			// advertised localhost URL is not in-cluster-reachable at all.
			InternalIssuerURL:     resources.IdentityInternalIssuerURL(planton.Name, planton.Namespace, realm),
			Hostname:              publicHostname(publicURL),
			UsersClientSecretName: resources.IdentityUsersClientSecretName(planton.Name),
			Bootstrap:             effectiveBootstrap(planton),
		}
		// First-run setup mode keys on exactly spec.identity.adminEmail being
		// unset -- NOT on "no admins declared": spec.bootstrap.admins may name
		// people without seeding anyone a sign-in account, and those declared
		// admins coexist with setup (the first visitor creates the first
		// sign-in-able account; declared admins get their grants whenever
		// they later sign in). The identity component generates the code
		// Secret before this Deployment renders (controlplane depends on
		// identity), so the reference never dangles.
		if identityAdminEmail(planton) == "" {
			cfg.Identity.SetupCodeSecretName = resources.IdentitySetupCodeSecretName(planton.Name)
			cfg.Identity.SetupCodeHint = resources.IdentitySetupCodeHint(planton.Name, planton.Namespace)
		}

		// Object storage rides the same front door: the platform's Postgres
		// is the store, and the control plane's relay endpoint serves the
		// transfer URLs -- public ones on the advertised URL (same origin as
		// the console), runner-facing ones on the in-cluster Service.
		cfg.Storage = &resources.StorageBinding{
			RelayPublicBaseURL:   publicURL,
			RelayInternalBaseURL: resources.ControlPlaneBrowserAPIInternalOrigin(planton.Name, planton.Namespace),
		}

		// The front door is the keyless identity issuer, and every posture
		// that needs an inbound path from the internet derives from the ONE
		// posture computed for it -- never from a hand-set literal. The
		// posture resolves exactly when the URL does (same inputs), so it is
		// always known here.
		posture, _ := frontDoorPosture(planton)
		cfg.WebIdentity = &resources.WebIdentityBinding{
			IssuerURL:    posture.URL,
			Offered:      posture.KeylessOffered(),
			ClosedReason: posture.KeylessClosedReason(),
		}
		cfg.GithubWebhooks = &resources.GithubWebhooksBinding{
			Reachable:   posture.Public(),
			ReceiverURL: resources.GithubWebhookReceiverURL(publicURL),
		}
		cfg.Console = &resources.ConsoleBinding{URL: posture.URL}

		// Remote runners ride the same door: when the install opened them and
		// this door carries native gRPC, runners are advertised the door's
		// gRPC endpoint, where the control plane serves both their API calls
		// and their work calls. A door that cannot carry it leaves the binding
		// nil -- the control plane then refuses remote enrollment with the
		// reason, and the ingress status names the door.
		if remoteRunnersCarried(planton) {
			cfg.RemoteRunners = &resources.RemoteRunnersBinding{
				PlantonAPIEndpoint: resources.GRPCEndpoint(publicURL),
			}
		}
	}

	cfg.ImageRepository = resources.ImageRepository(cfg.ImageRepository, planton.Spec.ImageRegistry, resources.ControlPlaneImageSlug)
	return cfg
}

// effectiveBootstrap resolves spec.bootstrap into concrete seed values.
// Defaulting lives HERE, not only in CRD markers: kubebuilder defaults apply
// solely when the parent struct is present (a nil spec.bootstrap gets
// nothing), and the admins default is cross-field ([spec.identity.adminEmail])
// which CRD markers cannot express at all.
func effectiveBootstrap(planton *v1.PlantonPlatform) resources.BootstrapBinding {
	binding := resources.BootstrapBinding{
		OrgSlug: "default",
		EnvSlug: "default",
	}

	bootstrap := planton.Spec.Bootstrap
	if bootstrap != nil {
		if bootstrap.Organization != nil && bootstrap.Organization.Slug != "" {
			binding.OrgSlug = bootstrap.Organization.Slug
		}
		if bootstrap.Organization != nil {
			binding.OrgName = bootstrap.Organization.Name
		}
		if bootstrap.Environment != nil && bootstrap.Environment.Slug != "" {
			binding.EnvSlug = bootstrap.Environment.Slug
		}
		if bootstrap.Environment != nil {
			binding.EnvName = bootstrap.Environment.Name
		}
		binding.Admins = bootstrap.Admins
	}

	// Display names default to the slug -- one identifier, no ceremony.
	if binding.OrgName == "" {
		binding.OrgName = binding.OrgSlug
	}
	if binding.EnvName == "" {
		binding.EnvName = binding.EnvSlug
	}

	// The declared identity admin IS the default bootstrap admin: naming one
	// person twice to get a working install would be pure friction.
	if len(binding.Admins) == 0 {
		if adminEmail := identityAdminEmail(planton); adminEmail != "" {
			binding.Admins = []string{adminEmail}
		}
	}

	return binding
}

// declaredSecretBackend passes on the bootstrap organization's declared
// default secret backend, or nil. With nothing declared the control plane
// seeds the default it can serve -- the platform vault when it runs, the
// built-in local backend under the secrets key when it does not -- so that
// rule lives in one place, beside the one every later organization follows.
func declaredSecretBackend(planton *v1.PlantonPlatform) *resources.SecretBackendBinding {
	if planton.Spec.Bootstrap == nil || planton.Spec.Bootstrap.SecretBackend == nil {
		return nil
	}
	declared := planton.Spec.Bootstrap.SecretBackend
	switch declared.Type {
	case "awsSecretsManager":
		// CRD CEL guarantees the block + its region when the type is declared.
		return &resources.SecretBackendBinding{
			Type:      "aws-secrets-manager",
			AwsRegion: declared.AwsSecretsManager.Region,
		}
	default: // "platform" (the CRD enum admits nothing else)
		return &resources.SecretBackendBinding{Type: "platform"}
	}
}

// effectiveLicense resolves spec.license into the delivery binding. The CRD's
// CEL rule guarantees at most one of key/secretKeyRef; a declared-but-empty
// block (or a blank key) renders nothing, exactly like an absent one --
// Community is the honest default, never an empty env var. Verification is
// deliberately NOT here: the control plane owns it and answers with typed
// outcomes, so a bad key fails with a precise message there.
func effectiveLicense(planton *v1.PlantonPlatform) *resources.LicenseBinding {
	l := planton.Spec.License
	if l == nil {
		return nil
	}
	if l.SecretKeyRef != nil {
		return &resources.LicenseBinding{
			SecretName: l.SecretKeyRef.Name,
			SecretKey:  l.SecretKeyRef.Key,
		}
	}
	if key := strings.TrimSpace(l.Key); key != "" {
		return &resources.LicenseBinding{Key: key}
	}
	return nil
}

// isVaultEnabled defaults to true: the bundled secrets manager is integral
// (secret storage, credential store, OIDC signing key), so absence of
// spec.vault means it runs. Must agree with OpenBAO.IsEnabled (openbao.go) and
// isOpenBAOEnabled (status package), or the control-plane wiring, the
// reconciler, and the status slot disagree about the component's existence.
func isVaultEnabled(p *v1.PlantonPlatform) bool {
	return p.Spec.Vault == nil || p.Spec.Vault.Enabled == nil || *p.Spec.Vault.Enabled
}

// publicHostname strips the scheme from a public URL for config fields that
// want a bare hostname.
func publicHostname(publicURL string) string {
	host := strings.TrimPrefix(publicURL, "https://")
	return strings.TrimPrefix(host, "http://")
}

func isNeo4jEnabled(p *v1.PlantonPlatform) bool {
	return p.Spec.Components != nil && p.Spec.Components.Graph != nil && p.Spec.Components.Graph.Enabled
}
