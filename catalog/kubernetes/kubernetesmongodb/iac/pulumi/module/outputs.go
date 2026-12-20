package module

import (
	"fmt"

	kubernetesmongodbv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesmongodb/v1alpha1"
)

// Output names, KubernetesMongodbOutputs' fields.
const (
	OpNamespace           = "namespace"
	OpClusterName         = "cluster_name"
	OpService             = "service"
	OpKubeEndpoint        = "kube_endpoint"
	OpReplicaSet          = "replica_set"
	OpPortForwardCommand  = "port_forward_command"
	OpAdminPasswordSecret = "admin_password_secret"
	OpConnectionURI       = "connection_uri"
)

const (
	// DefaultFinalizer is written when the manifest names no finalizer:
	// members are deleted in order, primary last, and the volumes are kept.
	DefaultFinalizer = "percona.com/delete-psmdb-pods-in-order"
	// AdminPasswordKey is the database-admin password's key in the system
	// users Secret (its username is MONGODB_DATABASE_ADMIN_USER).
	AdminPasswordKey = "MONGODB_DATABASE_ADMIN_PASSWORD"
	// ReadyState is the cluster's status.state once every member is up.
	ReadyState = "ready"
	// ReadyTimeoutSeconds bounds the await: three members on an autoscaled
	// cluster take minutes each, and the provider's ten-minute default is too
	// tight for a first start.
	ReadyTimeoutSeconds = "1800"
	mongoPort           = 27017
	defaultDNSSuffix    = "svc.cluster.local"
)

// AwaitsReady reports whether the apply waits for the cluster to report
// ready. A paused cluster reports `paused` and an unmanaged one is
// configured elsewhere; neither ever reports ready.
func AwaitsReady(spec *kubernetesmongodbv1alpha1.KubernetesMongodbSpec) bool {
	return !spec.GetPause() && !spec.GetUnmanaged()
}

// ClusterConnection is how clients reach the cluster, derived from the spec
// and the operator's naming contract: every object it creates is named
// after metadata.name.
type ClusterConnection struct {
	Namespace          string
	ClusterName        string
	Service            string
	KubeEndpoint       string
	ReplicaSet         string
	PortForwardCommand string
	UsersSecretName    string
	ConnectionURI      string
}

// Connection derives the cluster's connection outputs. The Terraform module
// derives the same values in locals.tf.
func Connection(target *kubernetesmongodbv1alpha1.KubernetesMongodb) ClusterConnection {
	spec := target.GetSpec()
	name := target.GetMetadata().GetName()
	namespace := spec.GetNamespace().GetValue()

	sharded := spec.GetSharding().GetEnabled()
	firstReplicaSet := ""
	if replsets := spec.GetReplsets(); len(replsets) > 0 {
		firstReplicaSet = replsets[0].GetName()
	}

	service := fmt.Sprintf("%s-%s", name, firstReplicaSet)
	replicaSet := firstReplicaSet
	port := int32(mongoPort)
	if sharded {
		service = name + "-mongos"
		replicaSet = ""
		if p := spec.GetSharding().GetMongos().GetPort(); p != 0 {
			port = p
		}
	}

	suffix := spec.GetClusterServiceDnsSuffix()
	if suffix == "" {
		suffix = defaultDNSSuffix
	}
	endpoint := fmt.Sprintf("%s.%s.%s:%d", service, namespace, suffix, port)

	uri := "mongodb://" + endpoint
	if replicaSet != "" {
		uri += "/?replicaSet=" + replicaSet
	}

	usersSecret := spec.GetSecrets().GetUsers().GetValue()
	if usersSecret == "" {
		usersSecret = name + "-secrets"
	}

	return ClusterConnection{
		Namespace:          namespace,
		ClusterName:        name,
		Service:            service,
		KubeEndpoint:       endpoint,
		ReplicaSet:         replicaSet,
		PortForwardCommand: fmt.Sprintf("kubectl port-forward svc/%s -n %s %d:%d", service, namespace, mongoPort, port),
		UsersSecretName:    usersSecret,
		ConnectionURI:      uri,
	}
}
