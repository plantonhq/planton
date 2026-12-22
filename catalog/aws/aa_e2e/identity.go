package aa_e2e

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/pkg/errors"

	"github.com/plantonhq/planton/e2e/framework/provider"
	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
	"github.com/plantonhq/planton/pkg/failure"
	"github.com/plantonhq/planton/pkg/iac/permissions"
)

// The AWS declared identity: an IAM user holding exactly the statements of
// the kind's iac/permissions.yaml the scenario turns on (provider
// DeclaredGroups), as customer managed policies, with one access key the
// lane deploys, updates and destroys with. A user rather than an assumed
// role, because a role assumed by another role's session lives at most an
// hour and a lane can run longer. Statements that reach AWS Organizations
// are refused before anything is created: they are granted only in the
// organization's management account, which the test account is not.
const (
	identityDeclared = "declared"
	// laneIdentityPrefix names every lane identity, so a killed run's
	// leftovers are found and removed (CleanLaneIdentities).
	laneIdentityPrefix = "pe2e-"
	// managedPolicyLimit is AWS's size limit for one managed policy
	// document, in characters, whitespace excluded.
	managedPolicyLimit = 6144
	// policiesPerUser is AWS's default limit on managed policies attached
	// to one user.
	policiesPerUser = 10
)

// ProvisionIdentity implements provider.IdentityProvisioner.
func (h *Harness) ProvisionIdentity(ctx context.Context, tc *provider.KindTestContext, spec string) (string, func(), error) {
	if spec != identityDeclared {
		return "", nil, errors.Errorf("unknown AWS identity %q (supported: %q)", spec, identityDeclared)
	}
	manifest, err := permissions.Load(tc.RepoRoot, "aws", tc.Kind)
	if err != nil {
		return "", nil, err
	}
	groups, err := provider.DeclaredGroups(ctx, tc)
	if err != nil {
		return "", nil, err
	}
	documents, err := declaredPolicyDocuments(manifest, groups)
	if err != nil {
		return "", nil, err
	}

	name := laneIdentityName(tc)
	client := iam.NewFromConfig(h.cfg)
	cleanup := func() { removeLaneUser(context.Background(), client, name) }
	if _, err := client.CreateUser(ctx, &iam.CreateUserInput{UserName: aws.String(name)}); err != nil {
		return "", nil, errors.Wrapf(err, "creating the lane user %s", name)
	}
	ident, err := sts.NewFromConfig(h.cfg).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		cleanup()
		return "", nil, errors.Wrap(err, "reading the test account")
	}
	for i, document := range documents {
		policyName := fmt.Sprintf("%s-%d", name, i)
		created, err := client.CreatePolicy(ctx, &iam.CreatePolicyInput{PolicyName: aws.String(policyName), PolicyDocument: aws.String(document)})
		if err != nil {
			cleanup()
			return "", nil, errors.Wrapf(err, "creating the lane policy %s", policyName)
		}
		if _, err := client.AttachUserPolicy(ctx, &iam.AttachUserPolicyInput{UserName: aws.String(name), PolicyArn: created.Policy.Arn}); err != nil {
			cleanup()
			return "", nil, errors.Wrapf(err, "attaching %s to %s", policyName, name)
		}
	}
	key, err := client.CreateAccessKey(ctx, &iam.CreateAccessKeyInput{UserName: aws.String(name)})
	if err != nil {
		cleanup()
		return "", nil, errors.Wrapf(err, "creating the lane user's access key")
	}
	accessKeyID, secret := aws.ToString(key.AccessKey.AccessKeyId), aws.ToString(key.AccessKey.SecretAccessKey)
	if err := awaitAccessKey(ctx, h.cfg.Region, accessKeyID, secret); err != nil {
		cleanup()
		return "", nil, err
	}
	path, err := writeProviderConfig(map[string]string{
		"accountId":       aws.ToString(ident.Account),
		"accessKeyId":     accessKeyID,
		"secretAccessKey": secret,
	})
	if err != nil {
		cleanup()
		return "", nil, err
	}
	h.grants.Record(tc, groups)
	return path, func() { os.RemoveAll(filepath.Dir(path)); cleanup() }, nil
}

// HeldPermissionRefused implements provider.GrantPropagationJudge: IAM
// spreads a new policy to every service within seconds, rarely a minute, so
// a refusal of an action the lane's identity was granted is retried.
func (h *Harness) HeldPermissionRefused(tc *provider.KindTestContext, deployErr error) (string, bool) {
	for _, f := range failure.Explain(deployErr.Error()) {
		if f.Refusal == nil || f.Refusal.Permission == "" {
			continue
		}
		return f.Refusal.Permission, h.grants.Holds(tc, f.Refusal.Permission)
	}
	return "", false
}

// declaredPolicyDocuments packs the held statements into as few managed
// policy documents as AWS's size limit allows.
func declaredPolicyDocuments(manifest *permissionsv1.CatalogKindPermissions, groups []permissions.Group) ([]string, error) {
	held := map[string]bool{}
	for _, g := range groups {
		held[g.Key] = true
	}
	type statement struct {
		Sid      string   `json:"Sid"`
		Effect   string   `json:"Effect"`
		Action   []string `json:"Action"`
		Resource []string `json:"Resource"`
	}
	var documents []string
	var batch []statement
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		body, err := json.Marshal(map[string]interface{}{"Version": "2012-10-17", "Statement": batch})
		if err != nil {
			return err
		}
		documents = append(documents, string(body))
		batch = nil
		return nil
	}
	for _, s := range manifest.GetSpec().GetAws().GetStatements() {
		if !held[s.GetSid()] {
			continue
		}
		if s.GetReach() == permissionsv1.PermissionReach_organization {
			return nil, errors.Errorf("statement %s reaches AWS Organizations, which grants only in the organization's management account; this kind cannot be proven from the test account", s.GetSid())
		}
		next := statement{Sid: s.GetSid(), Effect: "Allow", Action: s.GetActions(), Resource: s.GetResources()}
		candidate, _ := json.Marshal(map[string]interface{}{"Version": "2012-10-17", "Statement": append(append([]statement{}, batch...), next)})
		if len(candidate) > managedPolicyLimit && len(batch) > 0 {
			if err := flush(); err != nil {
				return nil, err
			}
		}
		batch = append(batch, next)
	}
	if err := flush(); err != nil {
		return nil, err
	}
	if len(documents) > policiesPerUser {
		return nil, errors.Errorf("the held statements need %d managed policies, past AWS's %d per user", len(documents), policiesPerUser)
	}
	return documents, nil
}

// laneIdentityName is one lane's user name: the prefix and a hash of the
// lane, within IAM's 64-character limit.
func laneIdentityName(tc *provider.KindTestContext) string {
	sum := sha256.Sum256([]byte(tc.RunID + "/" + tc.Kind + "/" + tc.ManifestPath + "/" + tc.Engine))
	return laneIdentityPrefix + hex.EncodeToString(sum[:])[:16]
}

// awaitAccessKey waits until AWS accepts the new key: IAM makes a key usable
// within seconds, and a deploy started sooner fails on its first call.
func awaitAccessKey(ctx context.Context, region, accessKeyID, secret string) error {
	cfg := aws.Config{Region: region, Credentials: credentials.NewStaticCredentialsProvider(accessKeyID, secret, "")}
	deadline := time.Now().Add(2 * time.Minute)
	for {
		_, err := sts.NewFromConfig(cfg).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
		if err == nil {
			// IAM spreads the attached policies a little after the key.
			time.Sleep(15 * time.Second)
			return nil
		}
		if time.Now().After(deadline) {
			return errors.Wrap(err, "the lane user's access key was never accepted")
		}
		time.Sleep(5 * time.Second)
	}
}

func writeProviderConfig(values map[string]string) (string, error) {
	dir, err := os.MkdirTemp("", "planton-e2e-aws-identity-")
	if err != nil {
		return "", errors.Wrap(err, "creating a directory for the lane identity's provider configuration")
	}
	body, err := json.Marshal(values)
	if err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	path := filepath.Join(dir, "provider-config.yaml")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		os.RemoveAll(dir)
		return "", errors.Wrap(err, "writing the lane identity's provider configuration")
	}
	return path, nil
}

// removeLaneUser deletes a lane user and everything hanging off it: its keys,
// its attached policies (detached, then deleted), the user.
func removeLaneUser(ctx context.Context, client *iam.Client, name string) {
	if keys, err := client.ListAccessKeys(ctx, &iam.ListAccessKeysInput{UserName: aws.String(name)}); err == nil {
		for _, k := range keys.AccessKeyMetadata {
			_, _ = client.DeleteAccessKey(ctx, &iam.DeleteAccessKeyInput{UserName: aws.String(name), AccessKeyId: k.AccessKeyId})
		}
	}
	if attached, err := client.ListAttachedUserPolicies(ctx, &iam.ListAttachedUserPoliciesInput{UserName: aws.String(name)}); err == nil {
		for _, p := range attached.AttachedPolicies {
			_, _ = client.DetachUserPolicy(ctx, &iam.DetachUserPolicyInput{UserName: aws.String(name), PolicyArn: p.PolicyArn})
			_, _ = client.DeletePolicy(ctx, &iam.DeletePolicyInput{PolicyArn: p.PolicyArn})
		}
	}
	_, _ = client.DeleteUser(ctx, &iam.DeleteUserInput{UserName: aws.String(name)})
}

// laneIdentityMaxAge is how long a lane's identity can legitimately live: a
// prove run's whole go test timeout is 10 hours. Only older identities are
// leftovers, since several test processes (a prover, a compile check, a
// second session) can share one account at once.
const laneIdentityMaxAge = 12 * time.Hour

// leftover reports whether an identity created at the given time is older
// than any live lane could be. An unknown time is never a leftover.
func leftover(created *time.Time, now time.Time) bool {
	return created != nil && now.Sub(*created) > laneIdentityMaxAge
}

// CleanLaneIdentities removes the lane users killed runs left: those older
// than laneIdentityMaxAge, by the user's CreateDate. A younger one may belong
// to a lane another test process is running now.
func (h *Harness) CleanLaneIdentities(ctx context.Context) error {
	client := iam.NewFromConfig(h.cfg)
	var names []string
	now := time.Now()
	paginator := iam.NewListUsersPaginator(client, &iam.ListUsersInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return errors.Wrap(err, "listing IAM users for lane leftovers")
		}
		for _, u := range page.Users {
			if strings.HasPrefix(aws.ToString(u.UserName), laneIdentityPrefix) && leftover(u.CreateDate, now) {
				names = append(names, aws.ToString(u.UserName))
			}
		}
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Printf("  [aws] removing lane identity %s left by an earlier run\n", name)
		removeLaneUser(ctx, client, name)
	}
	return nil
}
