// Package verify checks that GCP resources created by an E2E scenario exist
// after DEPLOY and are gone after DESTROY. Each kind has its own verifier
// because GCP verification is service-specific (iam serviceAccounts.get for a
// service account, cloudresourcemanager getIamPolicy for a grant, ...). All
// verifiers run against the same ambient ADC chain the deploy used, so a
// verification failure reflects real cloud state.
//
// Unlike providers whose resources carry one opaque id, GCP identifiers are
// frequently compound (an IAM grant is a project+role+member tuple), so
// verifiers receive the component's full string-ified outputs.
package verify

import (
	"context"
	"net/http"

	"github.com/pkg/errors"
	"google.golang.org/api/alloydb/v1"
	apikeys "google.golang.org/api/apikeys/v2"
	artifactregistry "google.golang.org/api/artifactregistry/v1"
	"google.golang.org/api/bigquery/v2"
	bigtableadmin "google.golang.org/api/bigtableadmin/v2"
	billingbudgets "google.golang.org/api/billingbudgets/v1"
	certificatemanager "google.golang.org/api/certificatemanager/v1"
	cloudbuild "google.golang.org/api/cloudbuild/v1"
	cloudbuildv2 "google.golang.org/api/cloudbuild/v2"
	clouddeploy "google.golang.org/api/clouddeploy/v1"
	cloudfunctions "google.golang.org/api/cloudfunctions/v2"
	cloudidentity "google.golang.org/api/cloudidentity/v1"
	cloudkms "google.golang.org/api/cloudkms/v1"
	"google.golang.org/api/cloudresourcemanager/v1"
	crmv3 "google.golang.org/api/cloudresourcemanager/v3"
	cloudscheduler "google.golang.org/api/cloudscheduler/v1"
	cloudtasks "google.golang.org/api/cloudtasks/v2"
	composer "google.golang.org/api/composer/v1"
	"google.golang.org/api/compute/v1"
	"google.golang.org/api/container/v1"
	dataproc "google.golang.org/api/dataproc/v1"
	"google.golang.org/api/dns/v1"
	eventarc "google.golang.org/api/eventarc/v1"
	firebase "google.golang.org/api/firebase/v1beta1"
	firestore "google.golang.org/api/firestore/v1"
	gkehub "google.golang.org/api/gkehub/v1"
	"google.golang.org/api/iam/v1"
	iamv2 "google.golang.org/api/iam/v2"
	identitytoolkit "google.golang.org/api/identitytoolkit/v2"
	logging "google.golang.org/api/logging/v2"
	monitoringv1 "google.golang.org/api/monitoring/v1"
	monitoring "google.golang.org/api/monitoring/v3"
	"google.golang.org/api/networkconnectivity/v1"
	orgpolicy "google.golang.org/api/orgpolicy/v2"
	pubsub "google.golang.org/api/pubsub/v1"
	"google.golang.org/api/redis/v1"
	run "google.golang.org/api/run/v2"
	secretmanager "google.golang.org/api/secretmanager/v1"
	"google.golang.org/api/spanner/v1"
	"google.golang.org/api/sqladmin/v1"
	"google.golang.org/api/storage/v1"
	"google.golang.org/api/vpcaccess/v1"
	workflows "google.golang.org/api/workflows/v1"
)

// Services carries the resolved test project and the shared API clients every
// verifier probes through.
type Services struct {
	// Project is the resolved E2E test project id (exported as GOOGLE_PROJECT
	// for the IaC subprocesses); the fallback when outputs omit a project.
	Project             string
	Crm                 *cloudresourcemanager.Service
	Iam                 *iam.Service
	Compute             *compute.Service
	Storage             *storage.Service
	SqlAdmin            *sqladmin.Service
	Redis               *redis.Service
	Container           *container.Service
	Run                 *run.Service
	AlloyDB             *alloydb.Service
	DNS                 *dns.Service
	Spanner             *spanner.Service
	BigQuery            *bigquery.Service
	VpcAccess           *vpcaccess.Service
	Functions           *cloudfunctions.Service
	NetworkConnectivity *networkconnectivity.Service
	BigtableAdmin       *bigtableadmin.Service
	Firestore           *firestore.Service
	Dataproc            *dataproc.Service
	Composer            *composer.Service
	PubSub              *pubsub.Service
	CloudKms            *cloudkms.Service
	CloudTasks          *cloudtasks.Service
	CloudScheduler      *cloudscheduler.Service
	ArtifactRegistry    *artifactregistry.Service
	CertificateManager  *certificatemanager.Service
	Monitoring          *monitoring.Service
	// MonitoringDashboards is the Monitoring API's v1 surface — a
	// DIFFERENT API version from the v3 client above; dashboards are only
	// served there.
	MonitoringDashboards *monitoringv1.Service
	SecretManager        *secretmanager.Service
	Logging              *logging.Service
	IdentityToolkit      *identitytoolkit.Service
	IamV2                *iamv2.Service
	Workflows            *workflows.Service
	Eventarc             *eventarc.Service
	// Firebase is the Firebase Management API (firebase.googleapis.com,
	// served at v1beta1 -- the only version Google publishes); ApiKeys the
	// API Keys API. Both ride the pinned google.golang.org/api line.
	Firebase *firebase.Service
	ApiKeys  *apikeys.Service
	// CrmV3 is the Resource Manager API's v3 surface -- a DIFFERENT API
	// version from the v1 client above; folders and the tag family (keys,
	// values, bindings) are served there. OrgPolicy is the Organization
	// Policy API (policies and custom constraints).
	CrmV3     *crmv3.Service
	OrgPolicy *orgpolicy.Service
	// BillingBudgets is the Cloud Billing Budget API (budgets live on the
	// billing account, not in a project); CloudIdentity is the Cloud
	// Identity API (groups and memberships under a customer). Both ride the
	// pinned google.golang.org/api line.
	BillingBudgets *billingbudgets.Service
	CloudIdentity  *cloudidentity.Service
	// GkeHub is the Fleet API (GKE Hub): fleets, fleet features, scopes
	// with their namespaces and role bindings, memberships, and membership
	// bindings.
	GkeHub *gkehub.Service
	// CloudBuild is the Cloud Build API v1 (triggers and worker pools);
	// CloudBuildV2 its v2 surface (repository connections and the
	// repositories linked through them); CloudDeploy the Cloud Deploy API
	// (delivery pipelines with their automations, targets, deploy policies,
	// and custom target types).
	CloudBuild   *cloudbuild.Service
	CloudBuildV2 *cloudbuildv2.Service
	CloudDeploy  *clouddeploy.Service

	// RestClient is an ADC-authenticated HTTP client for GCP services whose
	// typed Go client is not yet in the pinned google.golang.org/api line
	// (e.g. the Memorystore for Valkey API). Verifiers use it for plain
	// REST GET probes only.
	RestClient *http.Client
}

// Verifier checks a single component's GCP resource for existence/absence.
type Verifier interface {
	// IDOutputKey is the output key carrying the primary identifier —
	// used to confirm the deploy produced a verifiable handle.
	IDOutputKey() string
	// VerifyExists returns an error unless the resource exists.
	VerifyExists(ctx context.Context, svc *Services, outputs map[string]string) error
	// VerifyAbsent returns an error unless the resource is gone.
	VerifyAbsent(ctx context.Context, svc *Services, outputs map[string]string) error
}

// DeployFailureVerifier is the optional capability a verifier implements when
// its kind's scenario EXPECTS the deploy to fail (the framework's
// expected-deploy-failure lane, for substrates that gate resource creation on
// workload health — Cloud Run gates service creation on first-revision
// readiness). Outputs do not exist when this runs: identity arrives as
// the manifest-derived service name and region. Implementations must classify
// the engine's error, assert the partially-created resource's state with the
// provider's own APIs, and pin the workload's failure cause from its logs —
// never merely tolerate "some failure".
type DeployFailureVerifier interface {
	VerifyExpectedDeployFailure(ctx context.Context, svc *Services, serviceName, region, expectation string, deployErr error) error
}

// verifiers maps a kind name to its verifier. New GCP kinds register
// here as they are forged.
var verifiers = map[string]Verifier{
	"gcpserviceaccount":                      &serviceAccountVerifier{},
	"gcpiamcustomrole":                       &iamCustomRoleVerifier{},
	"gcpprojectiammember":                    &projectIamMemberVerifier{},
	"gcpworkloadidentitypool":                &workloadIdentityPoolVerifier{},
	"gcpworkloadidentitypoolprovider":        &workloadIdentityPoolProviderVerifier{},
	"gcpcomputemig":                          &computeMigVerifier{},
	"gcphealthcheck":                         &healthCheckVerifier{},
	"gcpbackendbucket":                       &backendBucketVerifier{},
	"gcpbackendservice":                      &backendServiceVerifier{},
	"gcpregionnetworkendpointgroup":          &regionNetworkEndpointGroupVerifier{},
	"gcpurlmap":                              &urlMapVerifier{},
	"gcpmanagedsslcertificate":               &managedSslCertificateVerifier{},
	"gcpsubnetwork":                          &subnetworkVerifier{},
	"gcpvpcnetwork":                          &vpcVerifier{},
	"gcpgcsbucket":                           &gcsBucketVerifier{},
	"gcpartifactregistryrepo":                &artifactRegistryRepoVerifier{},
	"gcptargethttpproxy":                     &targetHttpProxyVerifier{},
	"gcptargethttpsproxy":                    &targetHttpsProxyVerifier{},
	"gcpglobalforwardingrule":                &globalForwardingRuleVerifier{},
	"gcpglobaladdress":                       &globalAddressVerifier{},
	"gcpsslpolicy":                           &sslPolicyVerifier{},
	"gcpsslcertificate":                      &sslCertificateVerifier{},
	"gcpservicenetworkingconnection":         &serviceNetworkingConnectionVerifier{},
	"gcpaddress":                             &addressVerifier{},
	"gcpcloudsql":                            &cloudSqlInstanceVerifier{},
	"gcpcloudsqldatabase":                    &cloudSqlDatabaseVerifier{},
	"gcpcloudsqluser":                        &cloudSqlUserVerifier{},
	"gcpredisinstance":                       &redisInstanceVerifier{},
	"gcprouternat":                           &routerNatVerifier{},
	"gcpgkecluster":                          &gkeClusterVerifier{},
	"gcpgkenodepool":                         &gkeNodePoolVerifier{},
	"gcpcloudrun":                            &cloudRunVerifier{},
	"gcpcloudrundomainmapping":               &cloudRunDomainMappingVerifier{},
	"gcpplantonrunner":                       &plantonRunnerVerifier{},
	"gcpalloydbcluster":                      &alloydbClusterVerifier{},
	"gcpalloydbinstance":                     &alloydbInstanceVerifier{},
	"gcpalloydbuser":                         &alloydbUserVerifier{},
	"gcpdnszone":                             &dnsZoneVerifier{},
	"gcpcloudrunjob":                         &cloudRunJobVerifier{},
	"gcpspannerinstance":                     &spannerInstanceVerifier{},
	"gcpspannerdatabase":                     &spannerDatabaseVerifier{},
	"gcpspannerbackupschedule":               &spannerBackupScheduleVerifier{},
	"gcpbigquerydataset":                     &bigQueryDatasetVerifier{},
	"gcpbigquerytable":                       &bigQueryTableVerifier{},
	"gcpserverlessvpcconnector":              &serverlessVpcConnectorVerifier{},
	"gcpcloudfunction":                       &cloudFunctionVerifier{},
	"gcpserviceconnectionpolicy":             &serviceConnectionPolicyVerifier{},
	"gcpmemorystoreinstance":                 &memorystoreInstanceVerifier{},
	"gcprediscluster":                        &redisClusterVerifier{},
	"gcpredisclusterendpointset":             &redisClusterEndpointSetVerifier{},
	"gcpcloudrunworkerpool":                  &cloudRunWorkerPoolVerifier{},
	"gcpvertexairagengineconfig":             &vertexAiRagEngineConfigVerifier{},
	"gcpvectorsearchcollection":              &vectorSearchCollectionVerifier{},
	"gcpvertexaisearchdataconnector":         &vertexAiSearchDataConnectorVerifier{},
	"gcpvertexaisearchdatastore":             &vertexAiSearchDataStoreVerifier{},
	"gcpvertexaisearchengine":                &vertexAiSearchEngineVerifier{},
	"gcpvertexaifeaturegroup":                &vertexAiFeatureGroupVerifier{},
	"gcpvertexaifeatureonlinestore":          &vertexAiFeatureOnlineStoreVerifier{},
	"gcpvertexaidataset":                     &vertexAiDatasetVerifier{},
	"gcpvertexaitensorboard":                 &vertexAiTensorboardVerifier{},
	"gcpvertexaipersistentresource":          &vertexAiPersistentResourceVerifier{},
	"gcpvertexaimodelgardendeployment":       &vertexAiModelGardenDeploymentVerifier{},
	"gcpvertexaiagentengine":                 &vertexAiAgentEngineVerifier{},
	"gcpmodelarmortemplate":                  &modelArmorTemplateVerifier{},
	"gcpmodelarmorfloorsetting":              &modelArmorFloorSettingVerifier{},
	"gcpdocumentaiprocessor":                 &documentAiProcessorVerifier{},
	"gcpcolabruntimetemplate":                &colabRuntimeTemplateVerifier{},
	"gcpcolabruntime":                        &colabRuntimeVerifier{},
	"gcpcolabschedule":                       &colabScheduleVerifier{},
	"gcptpuvm":                               &tpuVmVerifier{},
	"gcptpuqueuedresource":                   &tpuQueuedResourceVerifier{},
	"gcpdialogflowcxagent":                   &dialogflowCxAgentVerifier{},
	"gcpdialogflowcxsecuritysettings":        &dialogflowCxSecuritySettingsVerifier{},
	"gcpmanagedkafkacluster":                 &managedKafkaClusterVerifier{},
	"gcpmanagedkafkatopic":                   &managedKafkaTopicVerifier{},
	"gcpmanagedkafkaacl":                     &managedKafkaAclVerifier{},
	"gcpmanagedkafkaconnectcluster":          &managedKafkaConnectClusterVerifier{},
	"gcpmanagedkafkaconnector":               &managedKafkaConnectorVerifier{},
	"gcpbigqueryconnection":                  &bigQueryConnectionVerifier{},
	"gcpbigqueryreservation":                 &bigQueryReservationVerifier{},
	"gcpbigquerycapacitycommitment":          &bigQueryCapacityCommitmentVerifier{},
	"gcpbigqueryreservationgroup":            &bigQueryReservationGroupVerifier{},
	"gcpdatastreamprivateconnection":         &datastreamPrivateConnectionVerifier{},
	"gcpdatastreamconnectionprofile":         &datastreamConnectionProfileVerifier{},
	"gcpdatastreamstream":                    &datastreamStreamVerifier{},
	"gcpprivatecapool":                       &privatecaPoolVerifier{},
	"gcpprivatecacertificateauthority":       &privatecaAuthorityVerifier{},
	"gcpprivatecacertificatetemplate":        &privatecaTemplateVerifier{},
	"gcpprivatecacertificate":                &privatecaCertificateVerifier{},
	"gcpkmsautokeyconfig":                    &kmsAutokeyConfigVerifier{},
	"gcpkmskeyhandle":                        &kmsKeyHandleVerifier{},
	"gcpsccnotificationconfig":               &sccNotificationConfigVerifier{},
	"gcpsccmuteconfig":                       &sccMuteConfigVerifier{},
	"gcpsccbigqueryexport":                   &sccBigQueryExportVerifier{},
	"gcpbinaryauthorizationpolicy":           &binaryAuthorizationPolicyVerifier{},
	"gcpbinaryauthorizationattestor":         &binaryAuthorizationAttestorVerifier{},
	"gcpfirestoredatabase":                   &firestoreDatabaseVerifier{},
	"gcpfirestorebackupschedule":             &firestoreBackupScheduleVerifier{},
	"gcpfirestoreindex":                      &firestoreIndexVerifier{},
	"gcpfirestorefield":                      &firestoreFieldVerifier{},
	"gcpbigtableinstance":                    &bigtableInstanceVerifier{},
	"gcpbigtabletable":                       &bigtableTableVerifier{},
	"gcpfirewallrule":                        &firewallRuleVerifier{},
	"gcpdataproccluster":                     &dataprocClusterVerifier{},
	"gcpdataprocautoscalingpolicy":           &dataprocAutoscalingPolicyVerifier{},
	"gcpcloudcomposerenvironment":            &composerEnvironmentVerifier{},
	"gcpcloudcomposeruserworkloadssecret":    &composerUserWorkloadsSecretVerifier{},
	"gcpcloudcomposeruserworkloadsconfigmap": &composerUserWorkloadsConfigMapVerifier{},
	"gcppubsubschema":                        &pubSubSchemaVerifier{},
	"gcppubsubtopic":                         &pubSubTopicVerifier{},
	"gcppubsubsubscription":                  &pubSubSubscriptionVerifier{},
	"gcpkmskeyring":                          &kmsKeyRingVerifier{},
	"gcpkmskey":                              &kmsKeyVerifier{},
	"gcpkmskeyiammember":                     &kmsKeyIamMemberVerifier{},
	"gcppubsubtopiciammember":                &pubSubTopicIamMemberVerifier{},
	"gcpgcsbucketiammember":                  &gcsBucketIamMemberVerifier{},
	"gcpserviceaccountiammember":             &serviceAccountIamMemberVerifier{},
	"gcpcloudtasksqueue":                     &cloudTasksQueueVerifier{},
	"gcpcloudschedulerjob":                   &cloudSchedulerJobVerifier{},
	"gcpvertexaiendpoint":                    &vertexAiEndpointVerifier{},
	"gcpvertexaiindex":                       &vertexAiIndexVerifier{},
	"gcpvertexaiindexendpoint":               &vertexAiIndexEndpointVerifier{},
	"gcpvertexaideployedindex":               &vertexAiDeployedIndexVerifier{},
	"gcpvertexainotebook":                    &vertexAiNotebookVerifier{},
	"gcpcomputeinstance":                     &computeInstanceVerifier{},
	"gcpcomputedisk":                         &computeDiskVerifier{},
	"gcpfilestoreinstance":                   &filestoreInstanceVerifier{},
	"gcpdnsrecord":                           &dnsRecordVerifier{},
	"gcpgkeworkloadidentitybinding":          &gkeWorkloadIdentityBindingVerifier{},
	"gcpcloudarmorpolicy":                    &cloudArmorPolicyVerifier{},
	"gcpcertmanagerdnsauthorization":         &certManagerDnsAuthorizationVerifier{},
	"gcpcertmanagertrustconfig":              &certManagerTrustConfigVerifier{},
	"gcpcertmanagerissuanceconfig":           &certManagerIssuanceConfigVerifier{},
	"gcpcertmanagercert":                     &certManagerCertVerifier{},
	"gcpproject":                             &projectVerifier{},
	"gcpmonitoringnotificationchannel":       &monitoringNotificationChannelVerifier{},
	"gcpmonitoringalertpolicy":               &monitoringAlertPolicyVerifier{},
	"gcpmonitoringuptimecheck":               &monitoringUptimeCheckVerifier{},
	"gcpmonitoringdashboard":                 &monitoringDashboardVerifier{},
	"gcpmonitoringslo":                       &monitoringSloVerifier{},
	"gcploggingsink":                         &loggingSinkVerifier{},
	"gcplogbucket":                           &logBucketVerifier{},
	"gcplogmetric":                           &logMetricVerifier{},
	"gcpsecretmanagersecret":                 &secretManagerSecretVerifier{},
	"gcpidentityplatformconfig":              &identityPlatformConfigVerifier{},
	"gcpidentityplatformtenant":              &identityPlatformTenantVerifier{},
	"gcpiamoauthclient":                      &iamOauthClientVerifier{},
	"gcpiamdenypolicy":                       &iamDenyPolicyVerifier{},
	"gcpworkflow":                            &workflowVerifier{},
	"gcpeventarctrigger":                     &eventarcTriggerVerifier{},
	"gcpeventarcmessagebus":                  &eventarcMessageBusVerifier{},
	"gcpcertificatemap":                      &certificateMapVerifier{},
	"gcpapikey":                              &apiKeyVerifier{},
	"gcpfolder":                              &folderVerifier{},
	"gcporgpolicy":                           &orgPolicyVerifier{},
	"gcporgpolicycustomconstraint":           &orgPolicyCustomConstraintVerifier{},
	"gcptagkey":                              &tagKeyVerifier{},
	"gcptagvalue":                            &tagValueVerifier{},
	"gcptagbinding":                          &tagBindingVerifier{},
	"gcpsharedvpchost":                       &sharedVpcHostVerifier{},
	"gcpsharedvpcserviceproject":             &sharedVpcServiceProjectVerifier{},
	"gcpvpcpeering":                          &vpcPeeringVerifier{},
	"gcphavpngateway":                        &haVpnGatewayVerifier{},
	"gcphavpnconnection":                     &haVpnConnectionVerifier{},
	"gcphierarchicalfirewallpolicy":          &hierarchicalFirewallPolicyVerifier{},
	"gcpnetworkfirewallpolicy":               &networkFirewallPolicyVerifier{},
	"gcppscserviceattachment":                &pscServiceAttachmentVerifier{},
	"gcpnetworkendpointgroup":                &networkEndpointGroupVerifier{},
	"gcpbillingbudget":                       &billingBudgetVerifier{},
	"gcpcloudidentitygroup":                  &cloudIdentityGroupVerifier{},
	"gcpfirebaseproject":                     &firebaseProjectVerifier{},
	"gcpfirebaseandroidapp":                  &firebaseAndroidAppVerifier{},
	"gcpfirebaseappleapp":                    &firebaseAppleAppVerifier{},
	"gcpfirebasewebapp":                      &firebaseWebAppVerifier{},
	"gcpgkefleet":                            &gkeFleetVerifier{},
	"gcpgkefleetfeature":                     &gkeFleetFeatureVerifier{},
	"gcpgkefleetscope":                       &gkeFleetScopeVerifier{},
	"gcpgkefleetmembership":                  &gkeFleetMembershipVerifier{},
	"gcpcloudbuildworkerpool":                &cloudBuildWorkerPoolVerifier{},
	"gcpcloudbuildconnection":                &cloudBuildConnectionVerifier{},
	"gcpcloudbuildrepository":                &cloudBuildRepositoryVerifier{},
	"gcpcloudbuildtrigger":                   &cloudBuildTriggerVerifier{},
	"gcpdeliverypipeline":                    &cloudDeployDeliveryPipelineVerifier{},
	"gcpdeploytarget":                        &cloudDeployTargetVerifier{},
	"gcpdeploypolicy":                        &cloudDeployPolicyVerifier{},
	"gcpdeploycustomtargettype":              &cloudDeployCustomTargetTypeVerifier{},
	"gcpcomputeimage":                        &computeImageVerifier{},
}

// GetVerifier returns the verifier for a kind, or an error if none is registered.
func GetVerifier(kind string) (Verifier, error) {
	v, ok := verifiers[kind]
	if !ok {
		return nil, errors.Errorf("no GCP verifier registered for kind %q", kind)
	}
	return v, nil
}
