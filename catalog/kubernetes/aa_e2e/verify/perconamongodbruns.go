package verify

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/pkg/errors"
)

// PsmdbRestoreVerifier proves a KubernetesMongodbRestore run. The run's
// object is named after the resource plus a hash of its spec, so it is found
// by the Planton resource-name label; its clusterName names the target, whose
// live spec gives the replica set and the system users Secret the proof logs
// in with. The proof itself is the cluster verifier's: the run reaches ready,
// the cluster returns to ready, and both markers the setup script seeded
// (one before the backup, one after) read back.
type PsmdbRestoreVerifier struct {
	Namespace    string
	ResourceName string
	NodeSpread   bool
}

func (v *PsmdbRestoreVerifier) VerifyExists(ctx context.Context, kubeconfig string) error {
	cluster, err := kubectlJSONPath(ctx, kubeconfig, v.Namespace, "psmdb-restore",
		"-l", "planton.ai/resource-name="+v.ResourceName, "{.items[0].spec.clusterName}")
	if err != nil || cluster == "" {
		return errors.Errorf("no PerconaServerMongoDBRestore labeled for %q in %q: %v", v.ResourceName, v.Namespace, err)
	}
	return v.clusterVerifier(ctx, kubeconfig, cluster).proveRestore(ctx, kubeconfig)
}

func (v *PsmdbRestoreVerifier) clusterVerifier(ctx context.Context, kubeconfig, cluster string) *PsmdbClusterVerifier {
	replset, _ := kubectlJSONPath(ctx, kubeconfig, v.Namespace, "psmdb/"+cluster, "{.spec.replsets[0].name}")
	users, _ := kubectlJSONPath(ctx, kubeconfig, v.Namespace, "psmdb/"+cluster, "{.spec.secrets.users}")
	if replset == "" {
		replset = "rs0"
	}
	return &PsmdbClusterVerifier{
		Namespace:       v.Namespace,
		ClusterName:     cluster,
		ReplsetName:     replset,
		UsersSecretName: users,
		NodeSpread:      v.NodeSpread,
	}
}

func (v *PsmdbRestoreVerifier) VerifyAbsent(ctx context.Context, kubeconfig string) error {
	name, _ := kubectlJSONPath(ctx, kubeconfig, v.Namespace, "psmdb-restore",
		"-l", "planton.ai/resource-name="+v.ResourceName, "{.items[*].metadata.name}")
	if strings.TrimSpace(name) != "" {
		return errors.Errorf("restore %q still exists in %q", name, v.Namespace)
	}
	return nil
}

// PsmdbClusterSyncVerifier proves a KubernetesMongodbClusterSync: the sync
// finishes its initial copy, the marker the setup script seeded in the source
// reads back on the target, and (the finalize act) the sync reaches
// finalized.
type PsmdbClusterSyncVerifier struct {
	Namespace string
	Name      string
	Finalized bool
}

// psmdbSyncMarker is the document the sync scenario's setup script wrote
// into the source.
const psmdbSyncMarker = "sync-marker"

func (v *PsmdbClusterSyncVerifier) VerifyExists(ctx context.Context, kubeconfig string) error {
	resource := "psmdb-clustersync/" + v.Name
	if v.Finalized {
		if err := kubectlWait(ctx, kubeconfig, "psmdb-clustersync", v.Name, v.Namespace,
			"jsonpath={.status.state}=finalized", 10*time.Minute); err != nil {
			return errors.Wrap(err, "the sync never reached finalized")
		}
		fmt.Printf("  [verify] cluster sync %q finalized\n", v.Name)
		return nil
	}

	deadline := time.Now().Add(15 * time.Minute)
	var last string
	for time.Now().Before(deadline) {
		state, err := kubectlJSONPath(ctx, kubeconfig, v.Namespace, resource,
			"{.status.state}={.status.initialSync.completed}={.status.error}")
		last = state
		if err == nil {
			parts := strings.SplitN(state, "=", 3)
			if parts[0] == "failed" {
				return errors.Errorf("cluster sync %q failed: %s", v.Name, state)
			}
			if len(parts) > 1 && parts[1] == "true" {
				break
			}
		}
		time.Sleep(10 * time.Second)
	}
	if !strings.Contains(last, "=true") {
		return errors.Errorf("cluster sync %q never finished its initial copy (last: %s)", v.Name, last)
	}

	target, err := kubectlJSONPath(ctx, kubeconfig, v.Namespace, resource, "{.spec.clusterName}")
	if err != nil {
		return err
	}
	cluster := (&PsmdbRestoreVerifier{Namespace: v.Namespace}).clusterVerifier(ctx, kubeconfig, target)
	user, password, err := cluster.adminCredentials(ctx, kubeconfig)
	if err != nil {
		return err
	}
	primary, err := cluster.currentPrimaryPod(ctx, kubeconfig, fmt.Sprintf("%s-%s-0", target, cluster.ReplsetName), user, password)
	if err != nil {
		return err
	}
	out, err := cluster.mongosh(ctx, kubeconfig, primary, user, password,
		fmt.Sprintf("print(db.getSiblingDB('e2e').sync_markers.countDocuments({_id: '%s'}));", psmdbSyncMarker))
	if err != nil {
		return err
	}
	fields := strings.Fields(strings.TrimSpace(out))
	if len(fields) == 0 || fields[len(fields)-1] != "1" {
		return errors.Errorf("the source's marker is missing on the target %q (got %q)", target, strings.TrimSpace(out))
	}
	fmt.Printf("  [verify] cluster sync %q copied the source's marker onto %q\n", v.Name, target)
	return nil
}

func (v *PsmdbClusterSyncVerifier) VerifyAbsent(ctx context.Context, kubeconfig string) error {
	return KubectlResourceAbsent(ctx, kubeconfig, "psmdb-clustersync", v.Name, v.Namespace)
}

// kubectlJSONPath reads a JSONPath from one object (or a list, with a label
// selector among args) in a namespace.
func kubectlJSONPath(ctx context.Context, kubeconfig, namespace, resource string, args ...string) (string, error) {
	path := args[len(args)-1]
	cmd := append([]string{"--kubeconfig", kubeconfig, "get", resource, "-n", namespace}, args[:len(args)-1]...)
	cmd = append(cmd, "-o", "jsonpath="+path)
	out, err := exec.CommandContext(ctx, "kubectl", cmd...).CombinedOutput()
	if err != nil {
		return "", errors.Errorf("kubectl get %s: %v: %s", resource, err, string(out))
	}
	return strings.TrimSpace(string(out)), nil
}

// manifestMode reads spec.mode from a scenario manifest ("" when unset).
func manifestMode(manifestPath string) string {
	mode, _ := manifestSpecMap(manifestPath)["mode"].(string)
	return mode
}
