package module

import (
	"github.com/plantonhq/planton/catalog/kubernetes"
	kubernetesplantonplatformv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesplantonplatform/v1alpha1"
)

// platformSpecBody renders the typed spec into the PlantonPlatform CR's
// spec — a plain nested map, because the CR is applied UNTYPED (see
// main.go). Keys render ONLY when the manifest declared them, so the
// operator's own defaulting stays authoritative for everything unset —
// the same posture as the `planton` Helm chart's verbatim
// pass-through. This function must stay in byte lockstep with the
// Terraform module's locals.platform_spec.
//
// Three-state optionals (the default-true toggles, the defaulted
// scalars) render exactly when the proto field is PRESENT — an explicit
// `enabled: true` is faithfully forwarded even though it matches the
// CRD default, because presence is the user's deliberate statement.
func platformSpecBody(locals *Locals) map[string]interface{} {
	spec := locals.Spec

	out := map[string]interface{}{
		// Required by the CRD and by this spec — the one field every
		// platform declares.
		"version": spec.GetVersion(),
	}

	// ---- image registry --------------------------------------------------------
	// Renders only when set, so a manifest that never names a registry keeps
	// rendering a CR an older operator definition accepts.
	if spec.GetImageRegistry() != "" {
		out["imageRegistry"] = spec.GetImageRegistry()
	}

	// ---- license ---------------------------------------------------------------
	if l := spec.GetLicense(); l != nil {
		license := map[string]interface{}{}
		if l.GetKey() != "" {
			license["key"] = l.GetKey()
		}
		if ref := l.GetSecretKeyRef(); ref != nil {
			license["secretKeyRef"] = map[string]interface{}{
				"name": ref.GetName(),
				"key":  ref.GetKey(),
			}
		}
		if len(license) > 0 {
			out["license"] = license
		}
	}

	// ---- storage ---------------------------------------------------------------
	if s := spec.GetStorage(); s != nil {
		storage := map[string]interface{}{}
		if s.GetStorageClassName() != "" {
			storage["storageClassName"] = s.GetStorageClassName()
		}
		if s.GetSize() != "" {
			storage["size"] = s.GetSize()
		}
		if len(storage) > 0 {
			out["storage"] = storage
		}
	}

	// ---- database --------------------------------------------------------------
	if d := spec.GetDatabase(); d != nil {
		database := map[string]interface{}{}
		if pg := d.GetPostgresql(); pg != nil {
			postgresql := map[string]interface{}{}
			if pg.Replicas != nil {
				postgresql["replicas"] = int(pg.GetReplicas())
			}
			if pg.GetStorageSize() != "" {
				postgresql["storageSize"] = pg.GetStorageSize()
			}
			if pg.GetStorageClassName() != "" {
				postgresql["storageClassName"] = pg.GetStorageClassName()
			}
			if b := pg.GetBackup(); b != nil {
				backup := map[string]interface{}{
					"objectStore": objectStoreBody(b.GetObjectStore(),
						locals.BackupCredentialsSecretName, locals.BackupEndpointCaSecretName),
				}
				if b.RetentionPolicy != nil && b.GetRetentionPolicy() != "" {
					backup["retentionPolicy"] = b.GetRetentionPolicy()
				}
				if b.Schedule != nil && b.GetSchedule() != "" {
					backup["schedule"] = b.GetSchedule()
				}
				if len(b.GetServiceAccountAnnotations()) > 0 {
					backup["serviceAccountAnnotations"] = stringMapToInterface(b.GetServiceAccountAnnotations())
				}
				postgresql["backup"] = backup
			}
			if r := pg.GetRecoverFrom(); r != nil {
				recoverFrom := map[string]interface{}{
					"objectStore": objectStoreBody(r.GetObjectStore(),
						locals.RecoveryCredentialsSecretName, locals.RecoveryEndpointCaSecretName),
					"serverName": r.GetServerName(),
				}
				if r.GetTargetTime() != "" {
					recoverFrom["targetTime"] = r.GetTargetTime()
				}
				postgresql["recoverFrom"] = recoverFrom
			}
			if res := resourcesMap(pg.GetResources()); res != nil {
				postgresql["resources"] = res
			}
			if len(postgresql) > 0 {
				database["postgresql"] = postgresql
			}
		}
		if r := d.GetRedis(); r != nil {
			redis := map[string]interface{}{}
			if r.GetStorageSize() != "" {
				redis["storageSize"] = r.GetStorageSize()
			}
			if r.GetStorageClassName() != "" {
				redis["storageClassName"] = r.GetStorageClassName()
			}
			if r.GetMaxMemory() != "" {
				redis["maxMemory"] = r.GetMaxMemory()
			}
			if res := resourcesMap(r.GetResources()); res != nil {
				redis["resources"] = res
			}
			if len(redis) > 0 {
				database["redis"] = redis
			}
		}
		if len(database) > 0 {
			out["database"] = database
		}
	}

	// ---- ingress ---------------------------------------------------------------
	if i := spec.GetIngress(); i != nil {
		ingress := map[string]interface{}{}
		if i.GetEnabled() {
			ingress["enabled"] = true
		}
		if i.GetHostname() != "" {
			ingress["hostname"] = i.GetHostname()
		}
		if i.GetIngressClassName() != "" {
			ingress["ingressClassName"] = i.GetIngressClassName()
		}
		// The Gateway API front door: the fork's other arm (the CRD refuses
		// it beside ingressClassName). Rendered only when the manifest named
		// a Gateway; the operator reads the Gateway's listeners for
		// everything else. name and namespace are KubernetesGateway foreign
		// keys -- resolved to their literal values before the module runs --
		// and the PlantonPlatform resource takes the plain strings.
		if g := i.GetGatewayRef(); g != nil {
			gatewayRef := map[string]interface{}{
				"name": g.GetName().GetValue(),
			}
			if ns := g.GetNamespace().GetValue(); ns != "" {
				gatewayRef["namespace"] = ns
			}
			if g.GetSectionName() != "" {
				gatewayRef["sectionName"] = g.GetSectionName()
			}
			ingress["gatewayRef"] = gatewayRef
		}
		if len(i.GetAnnotations()) > 0 {
			ingress["annotations"] = stringMapToInterface(i.GetAnnotations())
		}
		if t := i.GetTls(); t != nil {
			tls := map[string]interface{}{}
			if t.GetSecretName() != "" {
				tls["secretName"] = t.GetSecretName()
			}
			if iss := t.GetIssuer(); iss != nil {
				issuer := map[string]interface{}{
					"name": iss.GetName(),
				}
				if iss.Kind != nil && iss.GetKind() != "" {
					issuer["kind"] = iss.GetKind()
				}
				tls["issuer"] = issuer
			}
			ingress["tls"] = tls
		}
		// The reachability declaration renders on presence, like every
		// defaulted three-state string: an omitted value is left to the
		// CRD's own default (auto) rather than spelled out here, so a
		// manifest that never mentions reachability produces the same CR
		// before and after the field existed.
		if i.Reachability != nil && i.GetReachability() != "" {
			ingress["reachability"] = i.GetReachability()
		}
		if len(ingress) > 0 {
			out["ingress"] = ingress
		}
	}

	// ---- gateway ---------------------------------------------------------------
	if g := spec.GetGateway(); g != nil {
		gateway := map[string]interface{}{}
		if g.LocalPort != nil {
			gateway["localPort"] = int(g.GetLocalPort())
		}
		if res := resourcesMap(g.GetResources()); res != nil {
			gateway["resources"] = res
		}
		if len(gateway) > 0 {
			out["gateway"] = gateway
		}
	}

	// ---- identity --------------------------------------------------------------
	if id := spec.GetIdentity(); id != nil {
		identity := map[string]interface{}{}
		if id.Realm != nil && id.GetRealm() != "" {
			identity["realm"] = id.GetRealm()
		}
		if id.GetAdminEmail() != "" {
			identity["adminEmail"] = id.GetAdminEmail()
		}
		if res := resourcesMap(id.GetResources()); res != nil {
			identity["resources"] = res
		}
		if len(identity) > 0 {
			out["identity"] = identity
		}
	}

	// ---- bootstrap -------------------------------------------------------------
	if b := spec.GetBootstrap(); b != nil {
		bootstrap := map[string]interface{}{}
		if org := b.GetOrganization(); org != nil {
			organization := map[string]interface{}{}
			if org.Slug != nil && org.GetSlug() != "" {
				organization["slug"] = org.GetSlug()
			}
			if org.GetName() != "" {
				organization["name"] = org.GetName()
			}
			if len(organization) > 0 {
				bootstrap["organization"] = organization
			}
		}
		if env := b.GetEnvironment(); env != nil {
			environment := map[string]interface{}{}
			if env.Slug != nil && env.GetSlug() != "" {
				environment["slug"] = env.GetSlug()
			}
			if env.GetName() != "" {
				environment["name"] = env.GetName()
			}
			if len(environment) > 0 {
				bootstrap["environment"] = environment
			}
		}
		if len(b.GetAdmins()) > 0 {
			admins := make([]interface{}, 0, len(b.GetAdmins()))
			for _, a := range b.GetAdmins() {
				admins = append(admins, a)
			}
			bootstrap["admins"] = admins
		}
		if sb := b.GetSecretBackend(); sb != nil {
			secretBackend := map[string]interface{}{
				"type": sb.GetType(),
			}
			if aws := sb.GetAwsSecretsManager(); aws != nil {
				secretBackend["awsSecretsManager"] = map[string]interface{}{
					"region": aws.GetRegion(),
				}
			}
			bootstrap["secretBackend"] = secretBackend
		}
		if len(bootstrap) > 0 {
			out["bootstrap"] = bootstrap
		}
	}

	// ---- runner ----------------------------------------------------------------
	if r := spec.GetRunner(); r != nil {
		runner := map[string]interface{}{}
		if r.Enabled != nil {
			runner["enabled"] = r.GetEnabled()
		}
		if r.GetStorageSize() != "" {
			runner["storageSize"] = r.GetStorageSize()
		}
		if r.GetStorageClassName() != "" {
			runner["storageClassName"] = r.GetStorageClassName()
		}
		if len(r.GetServiceAccountAnnotations()) > 0 {
			runner["serviceAccountAnnotations"] = stringMapToInterface(r.GetServiceAccountAnnotations())
		}
		if r.GetCloudCredentialsSecretName() != "" {
			runner["cloudCredentialsSecretName"] = r.GetCloudCredentialsSecretName()
		}
		if img := imageMap(r.GetImage()); img != nil {
			runner["image"] = img
		}
		if res := resourcesMap(r.GetResources()); res != nil {
			runner["resources"] = res
		}
		if len(runner) > 0 {
			out["runner"] = runner
		}
	}

	// ---- build -----------------------------------------------------------------
	// Renders on presence: a manifest that names neither field produces the
	// operator's defaults (builds on, scheduled anywhere).
	if b := spec.GetBuild(); b != nil {
		build := map[string]interface{}{}
		if b.Enabled != nil {
			build["enabled"] = b.GetEnabled()
		}
		if scheduling := buildSchedulingMap(b.GetScheduling()); len(scheduling) > 0 {
			build["scheduling"] = scheduling
		}
		if b.GetAllowPrivilegedSteps() {
			build["allowPrivilegedSteps"] = true
		}
		if size := b.GetLargestSize(); size != "" {
			build["largestSize"] = size
		}
		if len(build) > 0 {
			out["build"] = build
		}
	}

	// ---- remote runners --------------------------------------------------------
	// Renders on presence, like build: a manifest that never mentions remote
	// runners produces the same CR as before the field existed (the operator's
	// default is off).
	if rr := spec.GetRemoteRunners(); rr != nil && rr.Enabled != nil {
		out["remoteRunners"] = map[string]interface{}{
			"enabled": rr.GetEnabled(),
		}
	}

	// ---- email -----------------------------------------------------------------
	// One declaration for both senders. The two provider arms render only
	// when declared (the spec's CEL already holds exactly one); defaulted
	// scalars (port, security, from.name) render on presence only, so an
	// omitted value is left to the CRD's own default. Credentials are Secret
	// names and Secret key references — never values.
	if e := spec.GetEmail(); e != nil {
		email := map[string]interface{}{}
		if from := e.GetFrom(); from != nil {
			fromBody := map[string]interface{}{}
			if from.GetAddress() != "" {
				fromBody["address"] = from.GetAddress()
			}
			if from.Name != nil && from.GetName() != "" {
				fromBody["name"] = from.GetName()
			}
			if len(fromBody) > 0 {
				email["from"] = fromBody
			}
		}
		if e.GetReplyTo() != "" {
			email["replyTo"] = e.GetReplyTo()
		}
		if s := e.GetSmtp(); s != nil {
			smtp := map[string]interface{}{
				"host": s.GetHost(),
			}
			if s.Port != nil {
				smtp["port"] = int(s.GetPort())
			}
			if s.Security != nil && s.GetSecurity() != "" {
				smtp["security"] = s.GetSecurity()
			}
			if s.GetCredentialsSecretName() != "" {
				smtp["credentialsSecretName"] = s.GetCredentialsSecretName()
			}
			if o := s.GetOauth2(); o != nil {
				smtp["oauth2"] = map[string]interface{}{
					"user":            o.GetUser(),
					"tokenUrl":        o.GetTokenUrl(),
					"scope":           o.GetScope(),
					"clientId":        o.GetClientId(),
					"clientSecretRef": secretKeyRefMap(o.GetClientSecretRef()),
				}
			}
			if ref := s.GetCaBundleSecretRef(); ref != nil {
				smtp["caBundleSecretRef"] = secretKeyRefMap(ref)
			}
			email["smtp"] = smtp
		}
		if r := e.GetResend(); r != nil {
			email["resend"] = map[string]interface{}{
				"apiKeySecretRef": secretKeyRefMap(r.GetApiKeySecretRef()),
			}
		}
		if len(email) > 0 {
			out["email"] = email
		}
	}

	// ---- github ----------------------------------------------------------------
	// Hosts render in declaration order (the wizard's order). The webhook
	// posture renders on presence only, so an omitted one is left to the
	// CRD's own default (auto). An App's key, webhook secret and client
	// secret are Secret key references, never values.
	if g := spec.GetGithub(); g != nil {
		github := map[string]interface{}{}
		if len(g.GetHosts()) > 0 {
			hosts := make([]interface{}, 0, len(g.GetHosts()))
			for _, h := range g.GetHosts() {
				host := map[string]interface{}{"host": h.GetHost()}
				if a := h.GetApp(); a != nil {
					app := map[string]interface{}{
						"clientId":            a.GetClientId(),
						"privateKeySecretRef": secretKeyRefMap(a.GetPrivateKeySecretRef()),
					}
					if ref := a.GetWebhookSecretRef(); ref != nil {
						app["webhookSecretRef"] = secretKeyRefMap(ref)
					}
					if ref := a.GetClientSecretRef(); ref != nil {
						app["clientSecretRef"] = secretKeyRefMap(ref)
					}
					host["app"] = app
				}
				if h.Webhooks != nil && h.GetWebhooks() != "" {
					host["webhooks"] = h.GetWebhooks()
				}
				hosts = append(hosts, host)
			}
			github["hosts"] = hosts
		}
		if g.GetHostLogin() {
			github["hostLogin"] = true
		}
		if len(github) > 0 {
			out["github"] = github
		}
	}

	// ---- vault -----------------------------------------------------------------
	// The seal follows the object-store discipline: the spec declares a
	// credential VALUE, the CR names the Secret this module materialized for
	// it (seal_secret.go), and a keyless arm names none. The identity map is
	// the merged one — the GCP arm's declared workload identity plus every
	// explicit annotation — so the operator sees one map, never two sources.
	if v := spec.GetVault(); v != nil {
		vault := map[string]interface{}{}
		if v.Enabled != nil {
			vault["enabled"] = v.GetEnabled()
		}
		if seal := v.GetAutoUnseal(); seal != nil {
			vault["autoUnseal"] = autoUnsealBody(seal, locals.SealCredentialsSecretName)
		}
		if v.GetInitSecretName() != "" {
			vault["initSecretName"] = v.GetInitSecretName()
		}
		if annotations := vaultServiceAccountAnnotations(v); annotations != nil {
			vault["serviceAccountAnnotations"] = stringMapToInterface(annotations)
		}
		if res := resourcesMap(v.GetResources()); res != nil {
			vault["resources"] = res
		}
		if len(vault) > 0 {
			out["vault"] = vault
		}
	}

	// ---- components ------------------------------------------------------------
	if c := spec.GetComponents(); c != nil {
		components := map[string]interface{}{}
		if g := c.GetGraph(); g != nil {
			graph := map[string]interface{}{}
			if g.GetEnabled() {
				graph["enabled"] = true
			}
			if g.GetStorageSize() != "" {
				graph["storageSize"] = g.GetStorageSize()
			}
			if g.GetStorageClassName() != "" {
				graph["storageClassName"] = g.GetStorageClassName()
			}
			if res := resourcesMap(g.GetResources()); res != nil {
				graph["resources"] = res
			}
			if len(graph) > 0 {
				components["graph"] = graph
			}
		}
		if len(components) > 0 {
			out["components"] = components
		}
	}

	// ---- prerequisites ---------------------------------------------------------
	if p := spec.GetPrerequisites(); p != nil {
		prerequisites := map[string]interface{}{}
		if p.PostgresOperator != nil && p.GetPostgresOperator() != "" {
			prerequisites["postgresOperator"] = p.GetPostgresOperator()
		}
		if p.TektonPipelines != nil && p.GetTektonPipelines() != "" {
			prerequisites["tektonPipelines"] = p.GetTektonPipelines()
		}
		if p.PostgresBackupPlugin != nil && p.GetPostgresBackupPlugin() != "" {
			prerequisites["postgresBackupPlugin"] = p.GetPostgresBackupPlugin()
		}
		if len(prerequisites) > 0 {
			out["prerequisites"] = prerequisites
		}
	}

	// ---- controlPlane / console --------------------------------------------------
	if cp := spec.GetControlPlane(); cp != nil {
		controlPlane := map[string]interface{}{}
		if img := imageMap(cp.GetImage()); img != nil {
			controlPlane["image"] = img
		}
		if cp.Replicas != nil {
			controlPlane["replicas"] = int(cp.GetReplicas())
		}
		if cp.GetExternalConfigSecretName() != "" {
			controlPlane["externalConfigSecretName"] = cp.GetExternalConfigSecretName()
		}
		if len(cp.GetServiceAccountAnnotations()) > 0 {
			controlPlane["serviceAccountAnnotations"] = stringMapToInterface(cp.GetServiceAccountAnnotations())
		}
		if cp.GetIacModulesVersion() != "" {
			controlPlane["iacModulesVersion"] = cp.GetIacModulesVersion()
		}
		if cp.GetSecretsKeySecretName() != "" {
			controlPlane["secretsKeySecretName"] = cp.GetSecretsKeySecretName()
		}
		if res := resourcesMap(cp.GetResources()); res != nil {
			controlPlane["resources"] = res
		}
		if len(controlPlane) > 0 {
			out["controlPlane"] = controlPlane
		}
	}
	if co := spec.GetConsole(); co != nil {
		console := map[string]interface{}{}
		if img := imageMap(co.GetImage()); img != nil {
			console["image"] = img
		}
		if co.Replicas != nil {
			console["replicas"] = int(co.GetReplicas())
		}
		if co.GetExternalConfigSecretName() != "" {
			console["externalConfigSecretName"] = co.GetExternalConfigSecretName()
		}
		if res := resourcesMap(co.GetResources()); res != nil {
			console["resources"] = res
		}
		if len(console) > 0 {
			out["console"] = console
		}
	}

	// ---- temporal / openfga ------------------------------------------------------
	if t := spec.GetTemporal(); t != nil {
		temporal := map[string]interface{}{}
		for name, svc := range map[string]*kubernetesplantonplatformv1alpha1.KubernetesPlantonPlatformTemporalService{
			"frontend": t.GetFrontend(), "history": t.GetHistory(), "matching": t.GetMatching(), "worker": t.GetWorker(),
		} {
			if res := resourcesMap(svc.GetResources()); res != nil {
				temporal[name] = map[string]interface{}{"resources": res}
			}
		}
		if len(temporal) > 0 {
			out["temporal"] = temporal
		}
	}
	if f := spec.GetOpenfga(); f != nil {
		if res := resourcesMap(f.GetResources()); res != nil {
			out["openfga"] = map[string]interface{}{"resources": res}
		}
	}

	// ---- observability -----------------------------------------------------------
	// The trace store's address, resolved from its reference before the module
	// runs. Renders only when set, so a manifest that traces nothing keeps
	// rendering a CR an older operator definition accepts.
	if endpoint := spec.GetObservability().GetOtlpHttpEndpoint().GetValue(); endpoint != "" {
		out["observability"] = map[string]interface{}{"otlpHttpEndpoint": endpoint}
	}

	return out
}

// resourcesMap renders a component's sizing, only the quantities that are
// set: the operator merges each declared quantity over its own measured
// default, so an unset one must stay absent rather than arrive empty. Nil
// when nothing is set, so the key is left out entirely.
func resourcesMap(r *kubernetes.ContainerResources) map[string]interface{} {
	half := func(cm *kubernetes.CpuMemory) map[string]interface{} {
		out := map[string]interface{}{}
		if cm.GetCpu() != "" {
			out["cpu"] = cm.GetCpu()
		}
		if cm.GetMemory() != "" {
			out["memory"] = cm.GetMemory()
		}
		return out
	}
	out := map[string]interface{}{}
	if requests := half(r.GetRequests()); len(requests) > 0 {
		out["requests"] = requests
	}
	if limits := half(r.GetLimits()); len(limits) > 0 {
		out["limits"] = limits
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// buildSchedulingMap renders the nodes build pods may use in the CR's
// vocabulary: a node selector and Kubernetes tolerations, each left out when
// empty.
func buildSchedulingMap(s *kubernetesplantonplatformv1alpha1.KubernetesPlantonPlatformBuildScheduling) map[string]interface{} {
	out := map[string]interface{}{}
	if s == nil {
		return out
	}
	if selector := s.GetNodeSelector(); len(selector) > 0 {
		nodeSelector := make(map[string]interface{}, len(selector))
		for k, v := range selector {
			nodeSelector[k] = v
		}
		out["nodeSelector"] = nodeSelector
	}
	if tolerations := s.GetTolerations(); len(tolerations) > 0 {
		list := make([]interface{}, 0, len(tolerations))
		for _, t := range tolerations {
			tol := map[string]interface{}{}
			if t.GetKey() != "" {
				tol["key"] = t.GetKey()
			}
			if t.GetOperator() != "" {
				tol["operator"] = t.GetOperator()
			}
			if t.GetValue() != "" {
				tol["value"] = t.GetValue()
			}
			if t.GetEffect() != "" {
				tol["effect"] = t.GetEffect()
			}
			if t.TolerationSeconds != nil {
				tol["tolerationSeconds"] = t.GetTolerationSeconds()
			}
			list = append(list, tol)
		}
		out["tolerations"] = list
	}
	return out
}

// imageMap renders an image override, only the halves that are set.
func imageMap(img *kubernetesplantonplatformv1alpha1.KubernetesPlantonPlatformImage) map[string]interface{} {
	if img == nil {
		return nil
	}
	out := map[string]interface{}{}
	if img.GetRepository() != "" {
		out["repository"] = img.GetRepository()
	}
	if img.GetTag() != "" {
		out["tag"] = img.GetTag()
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// objectStoreBody renders a backup or recovery store as the CR's objectStore:
// the destination path and exactly one backend arm, in the operator's
// vocabulary. The spec declares credential VALUES; the CR names the Secret
// this module materialized for them (object_store_secrets.go), and names
// none for a keyless posture so the operator reads the pods' cloud identity
// instead. R2 always names one — R2 has no keyless posture — and passes
// account and jurisdiction through: composing the S3 endpoint from them is
// the operator's job, so there is exactly one host table in the product.
// An arm with nothing to say (keyless gcs) still renders as an empty
// object: its presence is what selects the backend.
func objectStoreBody(store *kubernetesplantonplatformv1alpha1.KubernetesPlantonPlatformObjectStore,
	credentialsSecretName, endpointCaSecretName string) map[string]interface{} {
	out := map[string]interface{}{
		"destinationPath": store.GetDestinationPath(),
	}
	switch {
	case store.GetS3() != nil:
		s3 := store.GetS3()
		body := map[string]interface{}{}
		if s3.GetEndpointUrl() != "" {
			body["endpointURL"] = s3.GetEndpointUrl()
		}
		if s3.GetRegion() != "" {
			body["region"] = s3.GetRegion()
		}
		if s3.GetAccessKeys() != nil {
			body["credentialsSecretName"] = credentialsSecretName
		}
		if s3.GetEndpointCaPem() != "" {
			body["endpointCASecretRef"] = map[string]interface{}{
				"name": endpointCaSecretName,
				"key":  vars.EndpointCaSecretKey,
			}
		}
		out["s3"] = body
	case store.GetGcs() != nil:
		body := map[string]interface{}{}
		if store.GetGcs().GetServiceAccountKeyJson() != "" {
			body["credentialsSecretName"] = credentialsSecretName
		}
		out["gcs"] = body
	case store.GetAzureBlob() != nil:
		body := map[string]interface{}{
			"storageAccount": store.GetAzureBlob().GetStorageAccount(),
		}
		if store.GetAzureBlob().GetConnectionString() != "" {
			body["credentialsSecretName"] = credentialsSecretName
		}
		out["azureBlob"] = body
	case store.GetR2() != nil:
		r2 := store.GetR2()
		body := map[string]interface{}{
			"accountId":             r2.GetAccountId().GetValue(),
			"credentialsSecretName": credentialsSecretName,
		}
		if r2.GetJurisdiction().GetValue() != "" {
			body["jurisdiction"] = r2.GetJurisdiction().GetValue()
		}
		out["r2"] = body
	}
	return out
}

// autoUnsealBody renders the vault's seal as the CR's autoUnseal: exactly one
// arm, in the operator's vocabulary. Identifiers pass through (a KMS key, a
// ring, a Key Vault name, a transit address — and the public halves of a
// credential pair: an access key id, a client id); credential VALUES do not.
// An arm that declares one has credentialsSecretName set to the Secret this
// module materialized, keyed by the environment-variable name the seal
// wrapper reads (seal_secret.go); a keyless arm names no Secret. The GCP arm
// is keyless by construction and its workload identity rides the
// ServiceAccount annotations, not this body. mountPath renders on presence
// only, like every defaulted scalar, so the operator's own default stands.
func autoUnsealBody(seal *kubernetesplantonplatformv1alpha1.KubernetesPlantonPlatformVaultAutoUnseal,
	credentialsSecretName string) map[string]interface{} {
	out := map[string]interface{}{}
	switch {
	case seal.GetAwsKms() != nil:
		aws := seal.GetAwsKms()
		body := map[string]interface{}{
			"region":   aws.GetRegion(),
			"kmsKeyId": aws.GetKmsKeyId(),
		}
		if aws.GetAccessKeyId() != "" {
			body["accessKeyId"] = aws.GetAccessKeyId()
		}
		if aws.GetSecretAccessKey() != "" {
			body["credentialsSecretName"] = credentialsSecretName
		}
		out["awsKms"] = body
	case seal.GetGcpKms() != nil:
		gcp := seal.GetGcpKms()
		out["gcpKms"] = map[string]interface{}{
			"project":   gcp.GetProject().GetValue(),
			"region":    gcp.GetRegion(),
			"keyRing":   gcp.GetKeyRing().GetValue(),
			"cryptoKey": gcp.GetCryptoKey().GetValue(),
		}
	case seal.GetAzureKeyVault() != nil:
		azure := seal.GetAzureKeyVault()
		body := map[string]interface{}{
			"vaultName": azure.GetVaultName(),
			"keyName":   azure.GetKeyName(),
			"tenantId":  azure.GetTenantId(),
		}
		if azure.GetClientId() != "" {
			body["clientId"] = azure.GetClientId()
		}
		if azure.GetClientSecret() != "" {
			body["credentialsSecretName"] = credentialsSecretName
		}
		out["azureKeyVault"] = body
	case seal.GetTransit() != nil:
		transit := seal.GetTransit()
		body := map[string]interface{}{
			"address": transit.GetAddress(),
			"keyName": transit.GetKeyName(),
		}
		if transit.MountPath != nil && transit.GetMountPath() != "" {
			body["mountPath"] = transit.GetMountPath()
		}
		if transit.GetToken() != "" {
			body["credentialsSecretName"] = credentialsSecretName
		}
		out["transit"] = body
	}
	return out
}

// secretKeyRefMap renders a by-reference credential as the CR's
// {name, key} pair. Nil in, nil out, so a caller can assign it under an
// optional key without a presence check of its own; the required references
// (the OAuth2 client secret, the Resend API key) are held non-nil by the
// spec's validation before this runs.
func secretKeyRefMap(ref *kubernetesplantonplatformv1alpha1.KubernetesPlantonPlatformSecretKeyRef) map[string]interface{} {
	if ref == nil {
		return nil
	}
	return map[string]interface{}{
		"name": ref.GetName(),
		"key":  ref.GetKey(),
	}
}

// stringMapToInterface converts a map[string]string into the
// map[string]interface{} the untyped CR body expects.
func stringMapToInterface(in map[string]string) map[string]interface{} {
	out := make(map[string]interface{}, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
