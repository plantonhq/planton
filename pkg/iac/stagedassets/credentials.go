package stagedassets

import (
	"context"
	"strings"

	"github.com/pkg/errors"
	cloudflareworkerv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflareworker/v1alpha1"
	"github.com/plantonhq/planton/pkg/protobufyaml"
	"google.golang.org/protobuf/encoding/protojson"
	"gopkg.in/yaml.v3"
)

// The variables the OpenTofu engine receives the connection's R2 pair through:
// emitted by pkg/iac/iacinput/providerenvvars (loadCloudflareEnvVars) and
// declared by the Worker module's iac/tf/credentials.tf.
const (
	envR2AccessKeyID     = "TF_VAR_r2_access_key_id"
	envR2SecretAccessKey = "TF_VAR_r2_secret_access_key"
	envR2Endpoint        = "TF_VAR_r2_endpoint"
)

// R2FromEnv reads the R2 pair from an engine environment in KEY=VALUE form, the
// way the OpenTofu engine will see it: when a name repeats, the last value
// wins, as it does for a process started with that environment.
func R2FromEnv(env []string) R2Credentials {
	var creds R2Credentials
	for _, kv := range env {
		key, value, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		switch key {
		case envR2AccessKeyID:
			creds.AccessKeyID = value
		case envR2SecretAccessKey:
			creds.SecretAccessKey = value
		case envR2Endpoint:
			creds.Endpoint = value
		}
	}
	return creds
}

// workerKind is the kind name an IaC input's target carries for a Worker.
var workerKind = string((&cloudflareworkerv1alpha1.CloudflareWorker{}).ProtoReflect().Descriptor().Name())

// StageIacInput stages the files an IaC input's target names, reading the R2
// pair from the input's provider_config, the way the Pulumi program receives
// both. An input whose target is a kind with nothing to stage is not decoded
// past its kind.
func StageIacInput(ctx context.Context, iacInputYaml []byte, workDir string, destroy bool) error {
	return stageIacInput(ctx, iacInputYaml, workDir, destroy, openR2Store)
}

func stageIacInput(ctx context.Context, iacInputYaml []byte, workDir string, destroy bool, open StoreOpener) error {
	var head struct {
		Target struct {
			Kind string `yaml:"kind"`
		} `yaml:"target"`
	}
	if err := yaml.Unmarshal(iacInputYaml, &head); err != nil {
		return errors.Wrap(err, "failed to read the IaC input's target kind")
	}
	if head.Target.Kind != workerKind {
		return nil
	}

	jsonBytes, err := protobufyaml.YAMLToJSON(iacInputYaml)
	if err != nil {
		return errors.Wrap(err, "failed to convert the IaC input to JSON")
	}
	input := new(cloudflareworkerv1alpha1.CloudflareWorkerIacInput)
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(jsonBytes, input); err != nil {
		return errors.Wrap(err, "failed to read the IaC input")
	}

	r2 := input.GetProviderConfig().GetR2()
	return stage(ctx, Request{
		Target:  input.GetTarget(),
		WorkDir: workDir,
		Destroy: destroy,
		R2: R2Credentials{
			AccessKeyID:     r2.GetAccessKeyId(),
			SecretAccessKey: r2.GetSecretAccessKey(),
			Endpoint:        r2.GetEndpoint(),
		},
	}, open)
}
