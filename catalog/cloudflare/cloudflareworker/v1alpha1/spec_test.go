package cloudflareworkerv1alpha1

import (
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
			in.Spec.Workflows = []*CloudflareWorkerWorkflowBinding{{Name: "WF", WorkflowName: "orders"}}
			in.Spec.Pipelines = []*CloudflareWorkerPipelineBinding{{Name: "PIPE", Pipeline: "events"}}
			in.Spec.JsonBindings = []*CloudflareWorkerJsonBinding{{Name: "CFG", Json: `{"a":1}`}}
			in.Spec.InheritBindings = []*CloudflareWorkerInheritBinding{{Name: "OLD", VersionId: "latest"}}
			in.Spec.DataBlobs = []*CloudflareWorkerBlobBinding{{Name: "DATA", Part: "data.bin"}}
			in.Spec.Files = map[string]*CloudflareWorkerFile{"data.bin": inlineFile("application/octet-stream", "AAEC")}
			in.Spec.Browsers = []*CloudflareWorkerNamedBinding{{Name: "BROWSER"}}
			in.Spec.AiSearch = []*CloudflareWorkerAiSearchBinding{{Name: "SEARCH", InstanceName: "docs"}}
			in.Spec.VpcNetworks = []*CloudflareWorkerVpcNetworkBinding{{Name: "NET", NetworkId: "cf1:network"}}
			in.Spec.TailConsumerBindings = []*CloudflareWorkerTailConsumerBinding{{Name: "TAIL", Service: ref("tail-worker")}}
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

		ginkgo.It("accepts a Durable Object retry policy, zero attempts included", func() {
			in := validWorker()
			in.Spec.DurableObjects = []*CloudflareWorkerDurableObjectBinding{
				{Name: "ROOMS", ClassName: "Room", Retry: &CloudflareWorkerDurableObjectRetry{MaxAttempts: proto.Int64(0)}},
				{Name: "CARTS", ClassName: "Cart", Retry: &CloudflareWorkerDurableObjectRetry{MaxAttempts: proto.Int64(10), TimeoutMs: proto.Int64(500)}},
			}
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("accepts both code update strategies", func() {
			for _, mode := range []string{"immediate", "deferred"} {
				in := validWorker()
				in.Spec.CodeUpdateStrategy = &CloudflareWorkerCodeUpdateStrategy{Mode: mode, MaxDelay: proto.Float64(0.5)}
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

		ginkgo.It("accepts a strict bindings_inherit, force, and an assets base_path", func() {
			in := validWorker()
			in.Spec.BindingsInherit = "strict"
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

		ginkgo.It("rejects Durable Object retry limits out of range", func() {
			for _, retry := range []*CloudflareWorkerDurableObjectRetry{
				{MaxAttempts: proto.Int64(11)},
				{MaxAttempts: proto.Int64(-1)},
				{TimeoutMs: proto.Int64(499)},
				{TimeoutMs: proto.Int64(60001)},
			} {
				in := validWorker()
				in.Spec.DurableObjects = []*CloudflareWorkerDurableObjectBinding{{Name: "ROOMS", ClassName: "Room", Retry: retry}}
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
				in.Spec.CodeUpdateStrategy = strategy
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

		ginkgo.It("rejects an unknown bindings_inherit and a base_path without a leading slash", func() {
			in := validWorker()
			in.Spec.BindingsInherit = "loose"
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
			in = validWorker()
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

		ginkgo.It("rejects a part named metadata", func() {
			in := validWorker()
			in.Spec.Files = map[string]*CloudflareWorkerFile{"metadata": inlineFile("application/json", "e30=")}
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

		ginkgo.It("rejects a part named script, or after body_part, on a service-worker script", func() {
			for _, part := range []string{"script", "worker.js"} {
				in := validWorker()
				in.Spec.BodyPart = "worker.js"
				in.Spec.Files = map[string]*CloudflareWorkerFile{part: inlineFile("text/plain", "aGk=")}
				gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil(), part)
			}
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

		ginkgo.It("rejects body_part set together with main_module", func() {
			in := validWorker()
			in.Spec.BodyPart = "worker.js"
			in.Spec.MainModule = "index.js"
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an invalid content_type", func() {
			in := validWorker()
			in.Spec.ContentType = "text/plain"
			gomega.Expect(protovalidate.Validate(in)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an invalid usage_model", func() {
			in := validWorker()
			in.Spec.UsageModel = "enterprise"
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
})

func inlineFile(contentType, contentBase64 string) *CloudflareWorkerFile {
	return &CloudflareWorkerFile{ContentType: contentType, Source: &CloudflareWorkerFile_ContentBase64{ContentBase64: contentBase64}}
}
