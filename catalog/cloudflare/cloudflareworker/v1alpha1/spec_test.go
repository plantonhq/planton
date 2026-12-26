package cloudflareworkerv1alpha1

import (
	"errors"
	"strings"
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"google.golang.org/protobuf/proto"
)

const validAccountID = "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d"

func ref(v string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: v}}
}

func validWorker() *CloudflareWorker {
	return &CloudflareWorker{
		ApiVersion: "cloudflare.planton.dev/v1alpha1",
		Kind:       "CloudflareWorker",
		Metadata:   &shared.CatalogObjectMetadata{Name: "test-worker"},
		Spec: &CloudflareWorkerSpec{
			AccountId:  validAccountID,
			WorkerName: "test-worker",
			Source:     &CloudflareWorkerSpec_Content{Content: "export default { fetch() { return new Response('ok'); } }"},
		},
	}
}

func TestCloudflareWorkerSpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "CloudflareWorkerSpec Custom Validation Tests")
}

var _ = ginkgo.Describe("CloudflareWorkerSpec Custom Validation Tests", func() {
	ginkgo.Describe("When valid input is passed", func() {
		ginkgo.It("accepts a minimal inline-content worker", func() {
			gomega.Expect(protovalidate.Validate(validWorker())).To(gomega.BeNil())
		})

		ginkgo.It("accepts an r2_bundle source", func() {
			in := validWorker()
			in.Spec.Source = &CloudflareWorkerSpec_R2Bundle{R2Bundle: &CloudflareWorkerScriptBundle{Bucket: ref("builds"), Path: "worker.js"}}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts a pure static site (assets only, no script source)", func() {
			in := validWorker()
			in.Spec.Source = nil
			in.Spec.Assets = &CloudflareWorkerAssets{
				Source: &CloudflareWorkerAssets_Directory{Directory: "dist"},
				Config: &CloudflareWorkerAssetsConfig{NotFoundHandling: "single-page-application"},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts a full-stack worker (script + assets + binding)", func() {
			in := validWorker()
			in.Spec.Assets = &CloudflareWorkerAssets{
				Source:      &CloudflareWorkerAssets_Directory{Directory: "dist"},
				BindingName: "ASSETS",
				Config: &CloudflareWorkerAssetsConfig{
					HtmlHandling:        "auto-trailing-slash",
					NotFoundHandling:    "404-page",
					Headers:             "/*\n  X-Frame-Options: DENY",
					Redirects:           "/old /new 301",
					RunWorkerFirstRules: []string{"/api/*", "!/api/docs/*"},
				},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts a static site whose files come from an R2 folder", func() {
			in := validWorker()
			in.Spec.Source = nil
			in.Spec.Assets = &CloudflareWorkerAssets{
				Source: &CloudflareWorkerAssets_R2{R2: &CloudflareWorkerAssetsR2Source{Bucket: ref("site-builds"), Prefix: "builds/web/3f2a9c1"}},
				Config: &CloudflareWorkerAssetsConfig{NotFoundHandling: "single-page-application"},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts a full-stack worker whose script and assets both come from R2", func() {
			in := validWorker()
			in.Spec.Source = &CloudflareWorkerSpec_R2Bundle{R2Bundle: &CloudflareWorkerScriptBundle{Bucket: ref("builds"), Path: "web/3f2a9c1/worker.js"}}
			in.Spec.Assets = &CloudflareWorkerAssets{
				Source:      &CloudflareWorkerAssets_R2{R2: &CloudflareWorkerAssetsR2Source{Bucket: ref("builds"), Prefix: "web/3f2a9c1/assets/"}},
				BindingName: "ASSETS",
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts run_worker_first as a global switch", func() {
			in := validWorker()
			in.Spec.Assets = &CloudflareWorkerAssets{Source: &CloudflareWorkerAssets_Directory{Directory: "dist"}, Config: &CloudflareWorkerAssetsConfig{RunWorkerFirst: true}}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts targeted placement with one target of each form", func() {
			for _, target := range []*CloudflareWorkerPlacementTarget{
				{Region: "aws:us-east-1"},
				{Hostname: "api.example.com"},
				{Host: "db.example.com:5432"},
			} {
				in := validWorker()
				in.Spec.Placement = &CloudflareWorkerPlacement{Mode: "targeted", Target: target}
				gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
			}
		})

		ginkgo.It("accepts observability logs and traces", func() {
			in := validWorker()
			in.Spec.Observability = &CloudflareWorkerObservability{
				Enabled:          true,
				HeadSamplingRate: 0.5,
				Logs: &CloudflareWorkerObservabilityLogs{
					Enabled:          true,
					InvocationLogs:   true,
					Destinations:     []string{"otel"},
					HeadSamplingRate: 0.2,
					Persist:          proto.Bool(true),
				},
				Traces: &CloudflareWorkerObservabilityTraces{
					Enabled:           true,
					Destinations:      []string{"otel"},
					HeadSamplingRate:  0.1,
					Persist:           proto.Bool(true),
					PropagationPolicy: "accept",
				},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts a Durable Object migration plan", func() {
			in := validWorker()
			in.Spec.Migrations = &CloudflareWorkerMigrations{
				NewSqliteClasses: []string{"Counter"},
				NewTag:           "v1",
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts the new binding families", func() {
			in := validWorker()
			in.Spec.MtlsCertificates = []*CloudflareWorkerMtlsCertificateBinding{{Name: "CERT", CertificateId: "abc"}}
			in.Spec.DispatchNamespaces = []*CloudflareWorkerDispatchNamespaceBinding{{
				Name:      "DISPATCH",
				Namespace: "customers",
				Outbound: &CloudflareWorkerDispatchOutbound{
					Params: []string{"account"},
					Worker: &CloudflareWorkerDispatchOutboundWorker{Service: ref("outbound-worker")},
				},
			}}
			in.Spec.RateLimits = []*CloudflareWorkerRateLimitBinding{{
				Name:      "RL",
				Namespace: "rl-ns",
				Simple:    &CloudflareWorkerRateLimitSimple{Limit: 10, Period: 60},
			}}
			in.Spec.SendEmail = []*CloudflareWorkerSendEmailBinding{{Name: "EMAIL", DestinationAddress: "ops@example.com"}}
			in.Spec.SecretsStoreSecrets = []*CloudflareWorkerSecretsStoreBinding{{Name: "STORE", StoreId: "store-1", SecretName: "api-key"}}
			in.Spec.SecretKeys = []*CloudflareWorkerSecretKeyBinding{{Name: "KEY", Algorithm: `{"name":"HMAC","hash":"SHA-256"}`, Format: "raw", Usages: []string{"sign"}, KeyBase64: "YQ=="}}
			in.Spec.Workflows = []*CloudflareWorkerWorkflowBinding{{Name: "WF", WorkflowName: "orders", ClassName: "OrdersWorkflow", ScriptName: ref("orders-worker")}}
			in.Spec.Pipelines = []*CloudflareWorkerPipelineBinding{{Name: "PIPE", Pipeline: "events"}}
			in.Spec.JsonBindings = []*CloudflareWorkerJsonBinding{{Name: "CFG", Json: `{"a":1}`}}
			in.Spec.InheritBindings = []*CloudflareWorkerInheritBinding{{Name: "OLD", VersionId: "latest"}}
			in.Spec.DataBlobs = []*CloudflareWorkerBlobBinding{{Name: "DATA", Part: "data.bin"}}
			in.Spec.Files = map[string]*CloudflareWorkerFile{"data.bin": inlineFile("application/octet-stream", "AAEC")}
			in.Spec.Browsers = []*CloudflareWorkerNamedBinding{{Name: "BROWSER"}}
			in.Spec.AiSearch = []*CloudflareWorkerAiSearchBinding{{Name: "SEARCH", InstanceName: "docs"}}
			in.Spec.VpcNetworks = []*CloudflareWorkerVpcNetworkBinding{{Name: "NET", NetworkId: "cf1:network", Identity: "runtime-email-alpha"}}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts grouped bindings, routing, and schedules", func() {
			in := validWorker()
			in.Spec.Vars = map[string]string{"LOG_LEVEL": "info"}
			in.Spec.Secrets = []*CloudflareWorkerSecretBinding{{Name: "API_KEY", Value: ref("secret")}}
			in.Spec.KvNamespaces = []*CloudflareWorkerKvBinding{{Name: "CONFIG", NamespaceId: ref("0f1e2d3c4b5a69788796a5b4c3d2e1f0")}}
			in.Spec.D1Databases = []*CloudflareWorkerD1Binding{{Name: "DB", DatabaseId: ref("9a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d")}}
			in.Spec.R2Buckets = []*CloudflareWorkerR2Binding{{Name: "ASSETS", BucketName: ref("media"), Jurisdiction: "eu"}}
			in.Spec.Services = []*CloudflareWorkerServiceBinding{{Name: "AUTH", Service: ref("auth-worker"), Environment: "production", Entrypoint: "AuthEntrypoint"}}
			in.Spec.Queues = []*CloudflareWorkerQueueBinding{{Name: "ORDERS", QueueName: ref("orders-queue")}}
			in.Spec.WorkersDev = &CloudflareWorkerWorkersDev{Enabled: true}
			in.Spec.CustomDomains = []*CloudflareWorkerCustomDomain{{Hostname: "api.example.com", ZoneId: ref("023e105f4ecef8ad9ca31a8372d0c353")}}
			in.Spec.Routes = []*CloudflareWorkerRoute{{ZoneId: ref("023e105f4ecef8ad9ca31a8372d0c353"), Pattern: "api.example.com/*"}}
			in.Spec.Schedules = []string{"0 * * * *"}
			in.Spec.Observability = &CloudflareWorkerObservability{Enabled: true, HeadSamplingRate: 1}
			in.Spec.Placement = &CloudflareWorkerPlacement{Mode: "smart"}
			in.Spec.Limits = &CloudflareWorkerLimits{CpuMs: 50, Subrequests: 100}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})
	})

	ginkgo.Describe("When valid input for the newer settings is passed", func() {
		ginkgo.It("accepts the worker loader, messaging, artifacts, k2 and flagship bindings", func() {
			in := validWorker()
			in.Spec.WorkerLoaders = []*CloudflareWorkerNamedBinding{{Name: "LOADER"}}
			in.Spec.Messaging = []*CloudflareWorkerMessagingBinding{{Name: "MSG", Namespace: "orders"}}
			in.Spec.Artifacts = []*CloudflareWorkerArtifactsBinding{{Name: "ART", Namespace: "build.artifacts_v2"}}
			in.Spec.K2 = []*CloudflareWorkerK2Binding{{Name: "EVENTS", Stream: "stream-123"}}
			in.Spec.Flagship = []*CloudflareWorkerFlagshipBinding{{Name: "FLAGS", AppId: "app-123"}}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts an R2 binding in the US jurisdiction", func() {
			in := validWorker()
			in.Spec.R2Buckets = []*CloudflareWorkerR2Binding{{Name: "FILES", BucketName: ref("media"), Jurisdiction: "us"}}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts both code update strategies", func() {
			for _, mode := range []string{"immediate", "deferred"} {
				in := validWorker()
				in.Spec.Deployment = &CloudflareWorkerDeployment{CodeUpdateStrategy: &CloudflareWorkerCodeUpdateStrategy{Mode: mode, MaxDelay: proto.Float64(0.5)}}
				gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil(), mode)
			}
		})

		ginkgo.It("accepts observability agents, issues, query-string redaction and persist off", func() {
			in := validWorker()
			in.Spec.Observability = &CloudflareWorkerObservability{
				Enabled:           true,
				RedactQueryString: true,
				Logs:              &CloudflareWorkerObservabilityLogs{Enabled: true, InvocationLogs: true, Persist: proto.Bool(false)},
				Traces:            &CloudflareWorkerObservabilityTraces{Enabled: true, Persist: proto.Bool(false)},
				Agents:            &CloudflareWorkerObservabilityAgents{Enabled: true, HeadSamplingRate: 0.25, Persist: proto.Bool(false)},
				Issues:            &CloudflareWorkerObservabilityIssues{Enabled: proto.Bool(false)},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts a custom domain that routes only previews, or both", func() {
			in := validWorker()
			in.Spec.CustomDomains = []*CloudflareWorkerCustomDomain{
				{Hostname: "app.example.com", Enabled: proto.Bool(false), PreviewsEnabled: proto.Bool(true)},
				{Hostname: "api.example.com", Enabled: proto.Bool(true), PreviewsEnabled: proto.Bool(true)},
				{Hostname: "www.example.com", PreviewsEnabled: proto.Bool(false)},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts force and an assets base_path", func() {
			in := validWorker()
			in.Spec.Force = proto.Bool(true)
			in.Spec.Assets = &CloudflareWorkerAssets{
				Source: &CloudflareWorkerAssets_Directory{Directory: "dist"},
				Config: &CloudflareWorkerAssetsConfig{BasePath: "/docs/"},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts extra parts inline and from R2, named by blob and Wasm bindings", func() {
			in := validWorker()
			in.Spec.Files = map[string]*CloudflareWorkerFile{
				"lib/util.js": inlineFile("application/javascript+module", "ZXhwb3J0IGNvbnN0IHggPSAxOw=="),
				"add.wasm": {ContentType: "application/wasm", Source: &CloudflareWorkerFile_R2{R2: &CloudflareWorkerScriptBundle{
					Bucket: ref("builds"), Path: "api/add.wasm",
				}}},
				"greeting.txt": inlineFile("text/plain", "aGk="),
				"blob.bin":     inlineFile("application/octet-stream", "AA=="),
			}
			in.Spec.WasmModules = []*CloudflareWorkerBlobBinding{{Name: "ADD", Part: "add.wasm"}}
			in.Spec.TextBlobs = []*CloudflareWorkerBlobBinding{{Name: "GREETING", Part: "greeting.txt"}}
			in.Spec.DataBlobs = []*CloudflareWorkerBlobBinding{{Name: "BLOB", Part: "blob.bin"}}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts a part named index.js when another module is the main module", func() {
			in := validWorker()
			in.Spec.MainModule = "worker.js"
			in.Spec.Files = map[string]*CloudflareWorkerFile{"index.js": inlineFile("application/javascript+module", "")}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})
	})

	ginkgo.Describe("When invalid input for the newer settings is passed", func() {
		ginkgo.It("rejects a custom domain that routes neither its hostname nor previews", func() {
			for _, previews := range []*bool{nil, proto.Bool(false)} {
				in := validWorker()
				in.Spec.CustomDomains = []*CloudflareWorkerCustomDomain{{Hostname: "app.example.com", Enabled: proto.Bool(false), PreviewsEnabled: previews}}
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			}
		})

		ginkgo.It("rejects a code update strategy with no mode, an unknown mode, or a delay out of range", func() {
			for _, strategy := range []*CloudflareWorkerCodeUpdateStrategy{
				{},
				{Mode: "later"},
				{Mode: "deferred", MaxDelay: proto.Float64(86401)},
				{Mode: "deferred", MaxDelay: proto.Float64(-1)},
			} {
				in := validWorker()
				in.Spec.Deployment = &CloudflareWorkerDeployment{CodeUpdateStrategy: strategy}
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			}
		})

		ginkgo.It("rejects new bindings missing their target", func() {
			in := validWorker()
			in.Spec.Flagship = []*CloudflareWorkerFlagshipBinding{{Name: "FLAGS"}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			in = validWorker()
			in.Spec.K2 = []*CloudflareWorkerK2Binding{{Name: "EVENTS"}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			in = validWorker()
			in.Spec.Messaging = []*CloudflareWorkerMessagingBinding{{Name: "MSG"}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			in = validWorker()
			in.Spec.WorkerLoaders = []*CloudflareWorkerNamedBinding{{}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an Artifacts namespace Cloudflare cannot hold", func() {
			for _, namespace := range []string{"a", "-builds", "builds-", "has space", strings.Repeat("x", 64)} {
				in := validWorker()
				in.Spec.Artifacts = []*CloudflareWorkerArtifactsBinding{{Name: "ART", Namespace: namespace}}
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil(), namespace)
			}
		})

		ginkgo.It("rejects a base_path without a leading slash", func() {
			in := validWorker()
			in.Spec.Assets = &CloudflareWorkerAssets{
				Source: &CloudflareWorkerAssets_Directory{Directory: "dist"},
				Config: &CloudflareWorkerAssetsConfig{BasePath: "docs/"},
			}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an agents head_sampling_rate above 1", func() {
			in := validWorker()
			in.Spec.Observability = &CloudflareWorkerObservability{Enabled: true, Agents: &CloudflareWorkerObservabilityAgents{HeadSamplingRate: 1.5}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a part named after the main module, set or defaulted", func() {
			in := validWorker()
			in.Spec.Files = map[string]*CloudflareWorkerFile{"index.js": inlineFile("application/javascript+module", "")}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			in = validWorker()
			in.Spec.MainModule = "worker.js"
			in.Spec.Files = map[string]*CloudflareWorkerFile{"worker.js": inlineFile("application/javascript+module", "")}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a part with no source, no content type, malformed base64, or an empty name", func() {
			for _, files := range []map[string]*CloudflareWorkerFile{
				{"a.txt": {ContentType: "text/plain"}},
				{"a.txt": inlineFile("", "aGk=")},
				{"a.txt": inlineFile("text/plain", "not base64!")},
				{"": inlineFile("text/plain", "aGk=")},
				{"a.txt": {ContentType: "text/plain", Source: &CloudflareWorkerFile_R2{R2: &CloudflareWorkerScriptBundle{Bucket: ref("builds")}}}},
			} {
				in := validWorker()
				in.Spec.Files = files
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			}
		})

		ginkgo.It("rejects a blob or Wasm binding whose part is not uploaded", func() {
			in := validWorker()
			in.Spec.DataBlobs = []*CloudflareWorkerBlobBinding{{Name: "DATA", Part: "data.bin"}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			in = validWorker()
			in.Spec.TextBlobs = []*CloudflareWorkerBlobBinding{{Name: "TEXT", Part: "a.txt"}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			in = validWorker()
			in.Spec.WasmModules = []*CloudflareWorkerBlobBinding{{Name: "ADD", Part: "add.wasm"}}
			in.Spec.Files = map[string]*CloudflareWorkerFile{"other.wasm": inlineFile("application/wasm", "AGFzbQ==")}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})
	})

	ginkgo.Describe("When invalid input is passed", func() {
		ginkgo.It("rejects a worker with neither a script source nor assets", func() {
			in := validWorker()
			in.Spec.Source = nil
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an invalid assets html_handling", func() {
			in := validWorker()
			in.Spec.Assets = &CloudflareWorkerAssets{Source: &CloudflareWorkerAssets_Directory{Directory: "dist"}, Config: &CloudflareWorkerAssetsConfig{HtmlHandling: "sometimes"}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an invalid assets not_found_handling", func() {
			in := validWorker()
			in.Spec.Assets = &CloudflareWorkerAssets{Source: &CloudflareWorkerAssets_Directory{Directory: "dist"}, Config: &CloudflareWorkerAssetsConfig{NotFoundHandling: "redirect"}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects assets with no source, naming both choices", func() {
			in := validWorker()
			in.Spec.Assets = &CloudflareWorkerAssets{Config: &CloudflareWorkerAssetsConfig{RunWorkerFirst: true}}
			err := protovalidate.Validate(in)
			gomega.Expect(err).ToNot(gomega.BeNil())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("assets.directory"))
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("assets.r2"))
		})

		ginkgo.It("rejects an empty assets directory", func() {
			in := validWorker()
			in.Spec.Assets = &CloudflareWorkerAssets{Source: &CloudflareWorkerAssets_Directory{Directory: ""}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an assets r2 folder with no bucket", func() {
			in := validWorker()
			in.Spec.Assets = &CloudflareWorkerAssets{Source: &CloudflareWorkerAssets_R2{R2: &CloudflareWorkerAssetsR2Source{Prefix: "builds/web/"}}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an assets r2 folder with no prefix", func() {
			in := validWorker()
			in.Spec.Assets = &CloudflareWorkerAssets{Source: &CloudflareWorkerAssets_R2{R2: &CloudflareWorkerAssetsR2Source{Bucket: ref("site-builds")}}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects run_worker_first set together with run_worker_first_rules", func() {
			in := validWorker()
			in.Spec.Assets = &CloudflareWorkerAssets{
				Source: &CloudflareWorkerAssets_Directory{Directory: "dist"},
				Config: &CloudflareWorkerAssetsConfig{RunWorkerFirst: true, RunWorkerFirstRules: []string{"/api/*"}},
			}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a non-hex account_id", func() {
			in := validWorker()
			in.Spec.AccountId = "nope"
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a missing worker_name", func() {
			in := validWorker()
			in.Spec.WorkerName = ""
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a secret binding with no value", func() {
			in := validWorker()
			in.Spec.Secrets = []*CloudflareWorkerSecretBinding{{Name: "API_KEY"}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a kv binding with an empty namespace_id", func() {
			in := validWorker()
			in.Spec.KvNamespaces = []*CloudflareWorkerKvBinding{{Name: "CONFIG", NamespaceId: ref("")}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an invalid r2 binding jurisdiction", func() {
			in := validWorker()
			in.Spec.R2Buckets = []*CloudflareWorkerR2Binding{{Name: "ASSETS", BucketName: ref("media"), Jurisdiction: "mars"}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a head_sampling_rate above 1", func() {
			in := validWorker()
			in.Spec.Observability = &CloudflareWorkerObservability{Enabled: true, HeadSamplingRate: 2}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects targeted placement without a target, and a target without targeted placement", func() {
			for _, placement := range []*CloudflareWorkerPlacement{
				{Mode: "targeted"},
				{Mode: "smart", Target: &CloudflareWorkerPlacementTarget{Region: "aws:us-east-1"}},
			} {
				in := validWorker()
				in.Spec.Placement = placement
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			}
		})

		ginkgo.It("rejects a placement target naming zero or two backends, or a malformed one", func() {
			for _, target := range []*CloudflareWorkerPlacementTarget{
				{},
				{Region: "aws:us-east-1", Hostname: "api.example.com"},
				{Region: "us-east-1"},
				{Host: "db.example.com"},
			} {
				in := validWorker()
				in.Spec.Placement = &CloudflareWorkerPlacement{Mode: "targeted", Target: target}
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			}
		})

		ginkgo.It("rejects an invalid placement mode", func() {
			in := validWorker()
			in.Spec.Placement = &CloudflareWorkerPlacement{Mode: "random"}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a bad compatibility_date format", func() {
			in := validWorker()
			in.Spec.CompatibilityDate = "2024/01/01"
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an invalid content_type", func() {
			in := validWorker()
			in.Spec.ContentType = "text/plain"
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a secret_key with an invalid format", func() {
			in := validWorker()
			in.Spec.SecretKeys = []*CloudflareWorkerSecretKeyBinding{{Name: "KEY", Algorithm: "{}", Format: "pem"}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a vpc_network with both network_id and tunnel_id", func() {
			in := validWorker()
			in.Spec.VpcNetworks = []*CloudflareWorkerVpcNetworkBinding{{Name: "NET", NetworkId: "cf1:network", TunnelId: ref("tun-1")}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})
	})

	ginkgo.Describe("The declared deployment", func() {
		const earlier = "91ebe1bd-09dd-4d1d-a855-b2db81a0eb3d"
		const other = "0e0d00f1-9ead-4883-926f-b303366c5dd0"
		current := func(p float64) *CloudflareWorkerDeploymentVersion {
			return &CloudflareWorkerDeploymentVersion{Target: &CloudflareWorkerDeploymentVersion_Current{Current: true}, Percentage: p}
		}
		byID := func(id string, p float64) *CloudflareWorkerDeploymentVersion {
			return &CloudflareWorkerDeploymentVersion{Target: &CloudflareWorkerDeploymentVersion_VersionId{VersionId: id}, Percentage: p}
		}
		withDeployment := func(d *CloudflareWorkerDeployment) *CloudflareWorker {
			in := validWorker()
			in.Spec.Deployment = d
			return in
		}

		ginkgo.It("accepts the uploaded version alone, a 90/10 canary, a rollback, and an empty versions list", func() {
			for name, d := range map[string]*CloudflareWorkerDeployment{
				"current":  {Versions: []*CloudflareWorkerDeploymentVersion{current(100)}},
				"canary":   {Versions: []*CloudflareWorkerDeploymentVersion{byID(earlier, 90), current(10)}},
				"fraction": {Versions: []*CloudflareWorkerDeploymentVersion{byID(earlier, 99.5), current(0.5)}},
				"rollback": {Versions: []*CloudflareWorkerDeploymentVersion{byID(earlier, 100)}},
				"two old":  {Versions: []*CloudflareWorkerDeploymentVersion{byID(earlier, 50), byID(other, 50)}},
				"settings only": {
					Strategy:    proto.String("percentage"),
					Annotations: &CloudflareWorkerDeploymentAnnotations{WorkersMessage: "canary for the new reader"},
					Force:       proto.Bool(true),
				},
			} {
				gomega.Expect(protovalidate.Validate(withDeployment(d))).To(gomega.BeNil(), name)
			}
		})

		ginkgo.It("rejects shares that do not add up to 100", func() {
			for _, versions := range [][]*CloudflareWorkerDeploymentVersion{
				{current(90)},
				{byID(earlier, 90), current(20)},
				{byID(earlier, 50), current(49)},
			} {
				expectRule(withDeployment(&CloudflareWorkerDeployment{Versions: versions}), "deployment.percentages_total_100")
			}
		})

		ginkgo.It("rejects more than two versions", func() {
			in := withDeployment(&CloudflareWorkerDeployment{Versions: []*CloudflareWorkerDeploymentVersion{byID(earlier, 40), byID(other, 40), current(20)}})
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects two current entries and the same version twice", func() {
			expectRule(withDeployment(&CloudflareWorkerDeployment{Versions: []*CloudflareWorkerDeploymentVersion{current(50), current(50)}}), "deployment.one_current")
			expectRule(withDeployment(&CloudflareWorkerDeployment{Versions: []*CloudflareWorkerDeploymentVersion{byID(earlier, 50), byID(earlier, 50)}}), "deployment.distinct_versions")
		})

		ginkgo.It("rejects an entry naming no version, current false, a malformed id, or a share out of range", func() {
			for name, v := range map[string]*CloudflareWorkerDeploymentVersion{
				"no target":     {Percentage: 100},
				"current false": {Target: &CloudflareWorkerDeploymentVersion_Current{Current: false}, Percentage: 100},
				"not a uuid":    byID("v41", 100),
				"over 100":      byID(earlier, 100.5),
				"negative":      byID(earlier, -1),
			} {
				in := withDeployment(&CloudflareWorkerDeployment{Versions: []*CloudflareWorkerDeploymentVersion{v}})
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil(), name)
			}
		})

		ginkgo.It("rejects a strategy other than percentage", func() {
			expectRule(withDeployment(&CloudflareWorkerDeployment{Strategy: proto.String("weighted")}), "deployment.strategy_valid")
		})

		ginkgo.It("rejects a two-version split on a Worker with Durable Object migrations, and allows one version", func() {
			in := withDeployment(&CloudflareWorkerDeployment{Versions: []*CloudflareWorkerDeploymentVersion{byID(earlier, 90), current(10)}})
			in.Spec.Migrations = &CloudflareWorkerMigrations{NewSqliteClasses: []string{"Counter"}, NewTag: "v1"}
			expectRule(in, "spec.deployment_split_with_migrations")
			in.Spec.Deployment.Versions = []*CloudflareWorkerDeploymentVersion{current(100)}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})
	})

	ginkgo.Describe("The version's modules and exports", func() {
		ginkgo.It("rejects a module named _headers or _redirects while the assets config sets those rules", func() {
			for _, c := range []struct {
				name   string
				config *CloudflareWorkerAssetsConfig
				rule   string
			}{
				{"_headers", &CloudflareWorkerAssetsConfig{Headers: "/*\n  X-Frame-Options: DENY"}, "spec.files_headers_reserved"},
				{"_redirects", &CloudflareWorkerAssetsConfig{Redirects: "/a /b 301"}, "spec.files_redirects_reserved"},
			} {
				in := validWorker()
				in.Spec.Assets = &CloudflareWorkerAssets{Source: &CloudflareWorkerAssets_Directory{Directory: "dist"}, Config: c.config}
				in.Spec.Files = map[string]*CloudflareWorkerFile{c.name: inlineFile("text/plain", "aGk=")}
				expectRule(in, c.rule)
				in.Spec.Assets.Config = nil
				gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil(), c.name)
			}
		})

		ginkgo.It("accepts a module named metadata, which a versioned upload does not reserve", func() {
			in := validWorker()
			in.Spec.Files = map[string]*CloudflareWorkerFile{"metadata": inlineFile("application/json", "e30=")}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts live, renamed, transferred and container-backed exports", func() {
			in := validWorker()
			in.Spec.Containers = []*CloudflareWorkerContainer{{ClassName: "Sandbox"}}
			in.Spec.Exports = map[string]*CloudflareWorkerExport{
				"default":    {Type: "worker", Cache: &CloudflareWorkerExportCache{Enabled: true}},
				"Counter":    {Type: "durable-object", Storage: "sqlite", State: "created"},
				"OldCounter": {Type: "durable-object", State: "renamed", RenamedTo: "Counter"},
				"Gone":       {Type: "durable-object", State: "transferred", TransferredTo: "other-worker"},
				"Incoming":   {Type: "durable-object", State: "expecting-transfer", TransferFrom: "old-worker", Storage: "sqlite"},
				"Sandbox":    {Type: "durable-object", Storage: "sqlite", Container: "sandbox"},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("rejects an export state or storage Cloudflare does not take, and a tombstone without its target", func() {
			for rule, e := range map[string]*CloudflareWorkerExport{
				"export.state_valid":                           {Type: "durable-object", State: "archived"},
				"export.storage_valid":                         {Type: "durable-object", Storage: "postgres"},
				"export.renamed_to_with_renamed":               {Type: "durable-object", State: "renamed"},
				"export.transferred_to_with_transferred":       {Type: "durable-object", TransferredTo: "other-worker"},
				"export.transfer_from_with_expecting_transfer": {Type: "durable-object", State: "expecting-transfer"},
			} {
				in := validWorker()
				in.Spec.Exports = map[string]*CloudflareWorkerExport{"Counter": e}
				expectRule(in, rule)
			}
		})

		ginkgo.It("rejects exports and migrations together", func() {
			in := validWorker()
			in.Spec.Exports = map[string]*CloudflareWorkerExport{"Counter": {Type: "durable-object", Storage: "sqlite"}}
			in.Spec.Migrations = &CloudflareWorkerMigrations{NewSqliteClasses: []string{"Counter"}, NewTag: "v1"}
			expectRule(in, "spec.exports_xor_migrations")
		})

		ginkgo.It("rejects a container with no class and a duplicate tag or compatibility flag", func() {
			in := validWorker()
			in.Spec.Containers = []*CloudflareWorkerContainer{{}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			in = validWorker()
			in.Spec.Tags = []string{"team:a", "team:a"}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			in = validWorker()
			in.Spec.CompatibilityFlags = []string{"nodejs_compat", "nodejs_compat"}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a version tag longer than 100 bytes", func() {
			in := validWorker()
			in.Spec.Annotations = &CloudflareWorkerAnnotations{WorkersTag: strings.Repeat("r", 101)}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			in.Spec.Annotations.WorkersTag = "run-3"
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})
	})

	ginkgo.Describe("Bindings the version keeps and the bindings it gained", func() {
		ginkgo.It("accepts an inherited binding from the latest version, a named version, or renamed", func() {
			in := validWorker()
			in.Spec.InheritBindings = []*CloudflareWorkerInheritBinding{
				{Name: "API_TOKEN"},
				{Name: "DB_URL", VersionId: "latest"},
				{Name: "NEW_NAME", OldName: "OLD_NAME", VersionId: "91ebe1bd-09dd-4d1d-a855-b2db81a0eb3d"},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("rejects an inherited binding with no name or a version that is neither an id nor latest", func() {
			in := validWorker()
			in.Spec.InheritBindings = []*CloudflareWorkerInheritBinding{{}}
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			in = validWorker()
			in.Spec.InheritBindings = []*CloudflareWorkerInheritBinding{{Name: "API_TOKEN", VersionId: "v41"}}
			expectRule(in, "inherit_binding.version_id_valid")
		})

		ginkgo.It("rejects a Gateway identity on anything but the default network", func() {
			for _, net := range []*CloudflareWorkerVpcNetworkBinding{
				{Name: "NET", NetworkId: "cf1:vnet:0e0d00f1-9ead-4883-926f-b303366c5dd0", Identity: "runtime-email-alpha"},
				{Name: "NET", TunnelId: ref("tun-1"), Identity: "runtime-email-alpha"},
			} {
				in := validWorker()
				in.Spec.VpcNetworks = []*CloudflareWorkerVpcNetworkBinding{net}
				expectRule(in, "vpc_network.identity_needs_default_network")
			}
			in := validWorker()
			in.Spec.VpcNetworks = []*CloudflareWorkerVpcNetworkBinding{{Name: "NET", NetworkId: "cf1:network", Identity: "badge"}}
			expectRule(in, "vpc_network.identity_valid")
		})

		ginkgo.It("accepts the settings new Previews start from", func() {
			in := validWorker()
			in.Spec.PreviewsBaseConfig = &CloudflareWorkerPreviewsBaseConfig{
				CacheOptions:  &CloudflareWorkerCacheOptions{Enabled: true},
				Env:           map[string]*CloudflareWorkerPreviewsBaseConfigEnv{"CACHE": {Type: "kv_namespace"}},
				Limits:        &CloudflareWorkerLimits{CpuMs: 50},
				Logpush:       proto.Bool(false),
				Observability: &CloudflareWorkerObservability{Enabled: true, HeadSamplingRate: 0.5},
				Placement:     &CloudflareWorkerPlacement{Mode: "smart"},
				TailConsumers: []*CloudflareWorkerTailConsumer{{Service: ref("log-sink")}},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
			in.Spec.PreviewsBaseConfig.Env["CACHE"].Type = ""
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})
	})

})

func inlineFile(contentType, contentBase64 string) *CloudflareWorkerFile {
	return &CloudflareWorkerFile{ContentType: contentType, Source: &CloudflareWorkerFile_ContentBase64{ContentBase64: contentBase64}}
}

// expectRule asserts the worker is refused by the named validation rule.
func expectRule(in *CloudflareWorker, ruleID string) {
	ginkgo.GinkgoHelper()
	err := protovalidate.Validate(in)
	gomega.Expect(err).ToNot(gomega.BeNil(), ruleID)
	var verr *protovalidate.ValidationError
	gomega.Expect(errors.As(err, &verr)).To(gomega.BeTrue(), err.Error())
	var ids []string
	for _, v := range verr.Violations {
		ids = append(ids, v.Proto.GetRuleId())
	}
	gomega.Expect(ids).To(gomega.ContainElement(ruleID), err.Error())
}
