package providerparity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNamespaceDeleteWaitFindings(t *testing.T) {
	root := t.TempDir()
	tf := filepath.Join(root, "catalog", "kubernetes", "kubernetesexample", "iac", "tf")
	pulumi := filepath.Join(root, "catalog", "kubernetes", "kubernetesexample", "iac", "pulumi", "module")
	for _, dir := range []string{tf, pulumi} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(tf, "main.tf"), `
resource "kubernetes_namespace_v1" "bare" {
  metadata { name = "a" }
}
resource "kubernetes_namespace_v1" "short" {
  metadata { name = "b" }
  timeouts { delete = "5m" }
}
resource "kubernetes_namespace_v1" "waits" {
  metadata { name = "c" }
  timeouts { delete = "45m" }
}
`)
	write(filepath.Join(pulumi, "namespace.go"), `package module

import (
	kubernetescorev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	servicebus "example.com/azure/servicebus"
)

func namespaces(ctx *pulumi.Context) {
	kubernetescorev1.NewNamespace(ctx, "bare", nil)
	kubernetescorev1.NewNamespace(ctx, "waits", nil, pulumi.Timeouts(&pulumi.CustomTimeouts{Delete: "45m"}))
	servicebus.NewNamespace(ctx, "not-kubernetes", nil)
}
`)
	findings, err := NamespaceDeleteWaitFindings(root)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(findings, "\n")
	if len(findings) != 3 {
		t.Fatalf("got %d findings, want 3 (two OpenTofu, one Pulumi):\n%s", len(findings), joined)
	}
	for _, want := range []string{"kubernetes_namespace_v1.bare", "kubernetes_namespace_v1.short", "namespace.go:10: NewNamespace"} {
		if !strings.Contains(joined, want) {
			t.Errorf("no finding names %q:\n%s", want, joined)
		}
	}
}

// TestEveryCatalogNamespaceWaitsOutItsCloud holds the real catalog to the rule:
// every Kubernetes namespace a module creates, on both engines, waits up to
// NamespaceDeleteWait for its delete.
func TestEveryCatalogNamespaceWaitsOutItsCloud(t *testing.T) {
	findings, err := NamespaceDeleteWaitFindings(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) > 0 {
		t.Fatalf("%d Kubernetes namespaces give up on their delete before %s:\n%s", len(findings), NamespaceDeleteWait, strings.Join(findings, "\n"))
	}
}
