package verify

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/e2e/framework/provider"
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
	// RolledBack proves an in-place restore by reference to a
	// KubernetesMongodbBackup (the by-backup-reference scenario) instead of
	// the seeded markers.
	RolledBack bool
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
		RolledBack:      v.RolledBack,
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

// PsmdbBackupVerifier proves a KubernetesMongodbBackup. The backup's object
// is named exactly as the resource. The apply does not wait for the backup,
// so the proof does: the object reaches ready with a destination in storage.
// A second act proves how a change lands: a changed spec replaces the object
// (a new UID under the same name, a new backup taken), a change to the
// finalizers alone keeps it (the same UID). After the destroy, the cluster's
// own Percona Backup for MongoDB says whether the data stayed in storage:
// every backup kept without percona.com/delete-backup, none with it.
type PsmdbBackupVerifier struct {
	Namespace    string
	Name         string
	ManifestPath string
}

// psmdbBackupActs remembers each backup's first act (its UID and spec) for
// the second act's proof, and its cluster for the proof after the destroy,
// across the phases of one lane.
var psmdbBackupActs sync.Map

type psmdbBackupAct struct {
	uid     string
	cluster string
	spec    map[string]interface{}
}

func (v *PsmdbBackupVerifier) key() string { return v.Namespace + "/" + v.Name }

func (v *PsmdbBackupVerifier) VerifyExists(ctx context.Context, kubeconfig string) error {
	resource := "psmdb-backup/" + v.Name
	if err := v.waitReady(ctx, kubeconfig, resource); err != nil {
		return err
	}
	destination, _ := kubectlJSONPath(ctx, kubeconfig, v.Namespace, resource, "{.status.destination}")
	if destination == "" {
		return errors.Errorf("backup %q is ready with no destination", v.Name)
	}
	uid, err := kubectlJSONPath(ctx, kubeconfig, v.Namespace, resource, "{.metadata.uid}")
	if err != nil {
		return err
	}
	cluster, err := kubectlJSONPath(ctx, kubeconfig, v.Namespace, resource, "{.spec.clusterName}")
	if err != nil {
		return err
	}
	fmt.Printf("  [verify] backup %q ready at %s\n", v.Name, destination)

	spec := backupSpecWithoutEnvelope(manifestSpecMap(v.ManifestPath))
	firstActPath, _ := ctx.Value(provider.FirstActManifestPathKey{}).(string)
	if firstActPath == "" {
		psmdbBackupActs.Store(v.key(), psmdbBackupAct{uid: uid, cluster: cluster, spec: spec})
		return nil
	}
	stored, ok := psmdbBackupActs.Load(v.key())
	if !ok {
		return errors.Errorf("backup %q: the first act's object was never recorded", v.Name)
	}
	first := stored.(psmdbBackupAct)
	replaced := !reflect.DeepEqual(first.spec, spec)
	switch {
	case replaced && uid == first.uid:
		return errors.Errorf("backup %q: its spec changed but the object was kept (uid %s); the operator never re-reads a backup's spec, so the change was never taken", v.Name, uid)
	case !replaced && uid != first.uid:
		return errors.Errorf("backup %q: only its finalizers changed but the object was replaced (uid %s -> %s), which takes a new backup and, with the delete finalizer, deletes the old one's data", v.Name, first.uid, uid)
	case replaced:
		fmt.Printf("  [verify] backup %q replaced by a new backup under the same name (spec changed)\n", v.Name)
	default:
		fmt.Printf("  [verify] backup %q kept in place (only its finalizers changed)\n", v.Name)
	}
	psmdbBackupActs.Store(v.key(), psmdbBackupAct{uid: uid, cluster: cluster, spec: spec})
	return nil
}

func (v *PsmdbBackupVerifier) VerifyAbsent(ctx context.Context, kubeconfig string) error {
	if err := KubectlResourceAbsent(ctx, kubeconfig, "psmdb-backup", v.Name, v.Namespace); err != nil {
		return err
	}
	stored, ok := psmdbBackupActs.Load(v.key())
	if !ok {
		// The backup never reached ready in this lane, so there is no data to
		// account for.
		return nil
	}
	cluster := stored.(psmdbBackupAct).cluster
	deletes := false
	if finalizers, ok := manifestSpecMap(v.ManifestPath)["finalizers"].([]interface{}); ok {
		for _, f := range finalizers {
			if f == "percona.com/delete-backup" {
				deletes = true
			}
		}
	}
	replset, _ := kubectlJSONPath(ctx, kubeconfig, v.Namespace, "psmdb/"+cluster, "{.spec.replsets[0].name}")
	if replset == "" {
		replset = "rs0"
	}
	pod := fmt.Sprintf("%s-%s-0", cluster, replset)
	out, err := exec.CommandContext(ctx, "kubectl", "--kubeconfig", kubeconfig, "exec", pod, "-n", v.Namespace,
		"-c", "backup-agent", "--", "pbm", "list", "--out=json").CombinedOutput()
	if err != nil {
		return errors.Errorf("pbm list in %s: %v: %s", pod, err, string(out))
	}
	var listing struct {
		Snapshots []struct {
			Name string `json:"name"`
		} `json:"snapshots"`
	}
	if err := json.Unmarshal(out, &listing); err != nil {
		return errors.Errorf("pbm list in %s did not answer JSON: %v: %s", pod, err, string(out))
	}
	switch {
	case deletes && len(listing.Snapshots) > 0:
		return errors.Errorf("backup %q carried percona.com/delete-backup, yet storage still holds %d backup(s)", v.Name, len(listing.Snapshots))
	case !deletes && len(listing.Snapshots) == 0:
		return errors.Errorf("backup %q carried no delete finalizer, yet its data is gone from storage", v.Name)
	case deletes:
		fmt.Printf("  [verify] backup %q deleted from storage with the resource\n", v.Name)
	default:
		fmt.Printf("  [verify] backup %q destroyed; its data stays in storage (%d backup(s))\n", v.Name, len(listing.Snapshots))
	}
	psmdbBackupActs.Delete(v.key())
	return nil
}

// waitReady waits for the backup to reach ready, failing at once when the
// operator reports it errored or canceled.
func (v *PsmdbBackupVerifier) waitReady(ctx context.Context, kubeconfig, resource string) error {
	deadline := time.Now().Add(10 * time.Minute)
	var last string
	for time.Now().Before(deadline) {
		state, err := kubectlJSONPath(ctx, kubeconfig, v.Namespace, resource, "{.status.state}")
		last = state
		if err == nil {
			switch state {
			case "ready":
				return nil
			case "error", "canceled":
				reason, _ := kubectlJSONPath(ctx, kubeconfig, v.Namespace, resource, "{.status.error}")
				return errors.Errorf("backup %q is %s: %s", v.Name, state, reason)
			}
		}
		time.Sleep(10 * time.Second)
	}
	return errors.Errorf("backup %q never reached ready (last state %q)", v.Name, last)
}

// backupSpecWithoutEnvelope is a backup manifest's spec minus what never
// reaches the custom resource's spec (the namespace and the finalizers).
func backupSpecWithoutEnvelope(spec map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	for k, v := range spec {
		if k != "namespace" && k != "finalizers" {
			out[k] = v
		}
	}
	return out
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
