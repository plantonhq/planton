package envsecrets

import (
	"sort"
	"strings"

	"github.com/pkg/errors"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/secretmanager"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Read is a Secret Manager secret the author owns that a variable reads by
// name (a value_from_secret with grant_runtime_access set), so the module
// grants the runtime identity read access to it. Unlike a stored secret, the
// module never holds its value: the workload reads it from Secret Manager
// when an instance starts.
type Read struct {
	// Project is the secret's project; empty means the resource's own
	// project as the placement names it (or the provider's default).
	Project string
	// SecretID is the secret's short id.
	SecretID string
}

// Reads turns the secret names variables read into the grants they need:
// one per secret, however many variables name it, so removing one variable
// never takes another's access away. A full name
// (projects/<project>/secrets/<id>) keeps its project; a short name lives in
// the placement's project. Sorted, so a plan's resource order is stable.
func Reads(placement Placement, secrets []string) []Read {
	seen := map[Read]bool{}
	var reads []Read
	for _, secret := range secrets {
		read := Read{Project: placement.Project, SecretID: secret}
		if parts := strings.Split(secret, "/"); len(parts) == 4 && parts[0] == "projects" && parts[2] == "secrets" {
			read = Read{Project: parts[1], SecretID: parts[3]}
		}
		if !seen[read] {
			seen[read] = true
			reads = append(reads, read)
		}
	}
	sort.Slice(reads, func(i, j int) bool {
		if reads[i].Project != reads[j].Project {
			return reads[i].Project < reads[j].Project
		}
		return reads[i].SecretID < reads[j].SecretID
	})
	return reads
}

// ReadResourceName is the Pulumi name of one read grant: the kind leads, as
// the stored secrets' API resource does, so two kinds' grants never share a
// name.
func ReadResourceName(placement Placement, read Read) string {
	if read.Project == "" {
		return placement.Kind + "-read-" + read.SecretID
	}
	return placement.Kind + "-read-" + read.Project + "-" + read.SecretID
}

// GrantReads grants the runtime identity roles/secretmanager.secretAccessor
// on each secret the variables read by name, one IAM member per secret, and
// returns the grants the workload must be created after (Cloud Run checks
// its identity's access to every secret a revision reads when it creates
// the revision). Destroying the resource removes the members.
func GrantReads(ctx *pulumi.Context, placement Placement, secrets []string, provider pulumi.ProviderResource) ([]pulumi.Resource, error) {
	reads := Reads(placement, secrets)
	if len(reads) == 0 {
		return nil, nil
	}
	member, err := runtimeMember(ctx, placement, provider)
	if err != nil {
		return nil, err
	}
	var grants []pulumi.Resource
	for _, read := range reads {
		args := &secretmanager.SecretIamMemberArgs{
			SecretId: pulumi.String(read.SecretID),
			Role:     pulumi.String("roles/secretmanager.secretAccessor"),
			Member:   pulumi.String(member),
		}
		if read.Project != "" {
			args.Project = pulumi.String(read.Project)
		}
		grant, err := secretmanager.NewSecretIamMember(ctx, ReadResourceName(placement, read), args, pulumi.Provider(provider))
		if err != nil {
			return nil, errors.Wrapf(err, "failed to grant the runtime identity read access to Secret Manager secret %s", read.SecretID)
		}
		grants = append(grants, grant)
	}
	return grants, nil
}
