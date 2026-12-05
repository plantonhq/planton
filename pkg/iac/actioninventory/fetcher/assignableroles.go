package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/plantonhq/planton/pkg/iac/actioninventory"
)

// The roles a connection may let Planton assign (the authored list at
// catalog/_permissions/assignable-roles.yaml) are snapshotted whole, by the
// arm of the cloud they belong to, so the conformance gate can prove from the
// cloud's own published contents that none of them grants access or acts as
// another identity. Each read refuses a role whose cloud-side name disagrees
// with the list's: an id pointing at a different role than the sentence
// describes is the mistake the snapshot exists to catch.

// assignableRoles reads the authored list's roles for one provider.
func assignableRoles(repoRoot, provider string) ([]listedRole, error) {
	list, err := actioninventory.LoadAssignableRoles(repoRoot)
	if err != nil {
		return nil, err
	}
	var roles []listedRole
	for _, role := range actioninventory.AssignableRolesByProvider(list)[provider] {
		roles = append(roles, listedRole{name: role.GetName(), id: role.GetId()})
	}
	return roles, nil
}

type listedRole struct {
	name string
	id   string
}

// gcpAssignableRoles reads every listed GCP predefined role's title and full
// permission list through IAM's roles.get -- the same read the predefined
// roles manifests name in a custom role's place use, kept whole here. The
// title is the role's name as Google's console shows it to a person ("Logs
// Writer"), so it is what the list's name must match, the way Azure's
// roleName and AWS's policy name are.
func gcpAssignableRoles(repoRoot string, client *http.Client, token string) ([]actioninventory.AssignableRoleContents, error) {
	roles, err := assignableRoles(repoRoot, "gcp")
	if err != nil {
		return nil, err
	}
	today := time.Now().UTC().Format("2006-01-02")
	var contents []actioninventory.AssignableRoleContents
	for _, role := range roles {
		title, permissions, err := predefinedRole(client, token, role.id)
		if err != nil {
			return nil, fmt.Errorf("assignable role %s: %w", role.id, err)
		}
		if title != role.name {
			return nil, fmt.Errorf("predefined role %s is titled %q in GCP, but the list calls it %q", role.id, title, role.name)
		}
		if len(permissions) == 0 {
			return nil, fmt.Errorf("assignable role %s holds no permissions -- refusing to snapshot an empty role", role.id)
		}
		contents = append(contents, actioninventory.AssignableRoleContents{
			ID:          role.id,
			Name:        title,
			SourceURL:   predefinedRoleURL + role.id,
			RetrievedOn: today,
			Actions:     sortedUnique(permissions),
		})
	}
	return contents, nil
}

// azureRoleDefinitionURL reads one built-in role definition by its GUID at
// the tenant root, where every built-in role is defined.
const azureRoleDefinitionURL = "https://management.azure.com/providers/Microsoft.Authorization/roleDefinitions/%s?api-version=2022-04-01"

// azureAssignableRoles reads every listed Azure built-in role definition
// through ARM with the operator's Azure CLI token.
func azureAssignableRoles(repoRoot string, client *http.Client, token string) ([]actioninventory.AssignableRoleContents, error) {
	roles, err := assignableRoles(repoRoot, "azure")
	if err != nil {
		return nil, err
	}
	today := time.Now().UTC().Format("2006-01-02")
	var contents []actioninventory.AssignableRoleContents
	for _, role := range roles {
		sourceURL := fmt.Sprintf(azureRoleDefinitionURL, role.id)
		request, err := http.NewRequest(http.MethodGet, sourceURL, nil)
		if err != nil {
			return nil, err
		}
		request.Header.Set("Authorization", "Bearer "+token)
		response, err := client.Do(request)
		if err != nil {
			return nil, err
		}
		var doc struct {
			Properties struct {
				RoleName    string `json:"roleName"`
				Type        string `json:"type"`
				Permissions []struct {
					Actions        []string `json:"actions"`
					NotActions     []string `json:"notActions"`
					DataActions    []string `json:"dataActions"`
					NotDataActions []string `json:"notDataActions"`
				} `json:"permissions"`
			} `json:"properties"`
		}
		decodeErr := json.NewDecoder(response.Body).Decode(&doc)
		response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("GET %s: %s -- the listed role %q does not exist", sourceURL, response.Status, role.name)
		}
		if decodeErr != nil {
			return nil, fmt.Errorf("GET %s: decoding: %w", sourceURL, decodeErr)
		}
		properties := doc.Properties
		if properties.RoleName != role.name {
			return nil, fmt.Errorf("role definition %s is %q in Azure, but the list calls it %q", role.id, properties.RoleName, role.name)
		}
		if properties.Type != "BuiltInRole" {
			return nil, fmt.Errorf("role definition %s (%s) is a %s -- only built-in roles are assignable", role.id, role.name, properties.Type)
		}
		// Azure unions a role's permission blocks, each block's notActions
		// subtracting from its own actions only; flattening several blocks
		// would let one block's exclusion hide another's grant, so a role
		// with more than one is refused rather than approximated.
		if len(properties.Permissions) != 1 {
			return nil, fmt.Errorf("role definition %s (%s) has %d permission blocks -- the proof reads exactly one", role.id, role.name, len(properties.Permissions))
		}
		block := properties.Permissions[0]
		contents = append(contents, actioninventory.AssignableRoleContents{
			ID:             role.id,
			Name:           properties.RoleName,
			SourceURL:      sourceURL,
			RetrievedOn:    today,
			Actions:        sortedUnique(block.Actions),
			NotActions:     sortedUnique(block.NotActions),
			DataActions:    sortedUnique(block.DataActions),
			NotDataActions: sortedUnique(block.NotDataActions),
		})
	}
	return contents, nil
}

// awsGetPolicyVersionURL is the IAM API read the AWS CLI's get-policy-version
// makes, recorded as each role's source.
const awsGetPolicyVersionURL = "https://iam.amazonaws.com/?Action=GetPolicyVersion&PolicyArn=%s&VersionId=%s"

// awsAssignableRoles reads every listed AWS managed policy's default
// version through the operator's own AWS CLI credential (AWS_PROFILE or the
// default chain). Unlike the service reference the rest of the AWS arm
// reads, IAM serves policy documents only to a signed-in caller; any account
// answers, because AWS managed policies are the same in every account.
func awsAssignableRoles(repoRoot string) ([]actioninventory.AssignableRoleContents, error) {
	roles, err := assignableRoles(repoRoot, "aws")
	if err != nil {
		return nil, err
	}
	today := time.Now().UTC().Format("2006-01-02")
	var contents []actioninventory.AssignableRoleContents
	for _, role := range roles {
		var policy struct {
			Policy struct {
				PolicyName       string `json:"PolicyName"`
				DefaultVersionId string `json:"DefaultVersionId"`
			} `json:"Policy"`
		}
		if err := awsCLI(&policy, "iam", "get-policy", "--policy-arn", role.id); err != nil {
			return nil, fmt.Errorf("assignable role %s: %w", role.id, err)
		}
		if policy.Policy.PolicyName != role.name {
			return nil, fmt.Errorf("managed policy %s is %q in AWS, but the list calls it %q", role.id, policy.Policy.PolicyName, role.name)
		}
		version := policy.Policy.DefaultVersionId
		var policyVersion struct {
			PolicyVersion struct {
				Document awsPolicyDocument `json:"Document"`
			} `json:"PolicyVersion"`
		}
		if err := awsCLI(&policyVersion, "iam", "get-policy-version", "--policy-arn", role.id, "--version-id", version); err != nil {
			return nil, fmt.Errorf("assignable role %s %s: %w", role.id, version, err)
		}
		actions, err := policyVersion.PolicyVersion.Document.allowedActions()
		if err != nil {
			return nil, fmt.Errorf("managed policy %s %s: %w", role.id, version, err)
		}
		contents = append(contents, actioninventory.AssignableRoleContents{
			ID:          role.id,
			Name:        role.name,
			SourceURL:   fmt.Sprintf(awsGetPolicyVersionURL, url.QueryEscape(role.id), version),
			Version:     version,
			RetrievedOn: today,
			Actions:     actions,
		})
	}
	return contents, nil
}

// awsPolicyDocument is an IAM policy document's statements; Action,
// NotAction and Effect are all the proof reads.
type awsPolicyDocument struct {
	Statement awsStatements `json:"Statement"`
}

type awsStatement struct {
	Effect    string        `json:"Effect"`
	Action    stringOrSlice `json:"Action"`
	NotAction stringOrSlice `json:"NotAction"`
}

// allowedActions returns the actions the document's Allow statements name.
// Deny statements only take access away, so the proof ignores them; an
// Allow statement written with NotAction grants every action it does not
// name, which no list of names can describe, so it is refused.
func (d awsPolicyDocument) allowedActions() ([]string, error) {
	var actions []string
	for i, statement := range d.Statement {
		if statement.Effect != "Allow" {
			continue
		}
		if len(statement.NotAction) > 0 {
			return nil, fmt.Errorf("statement %d allows every action except %v -- a policy granting by exclusion cannot be proven safe", i, []string(statement.NotAction))
		}
		actions = append(actions, statement.Action...)
	}
	if len(actions) == 0 {
		return nil, fmt.Errorf("the policy allows nothing -- refusing to snapshot an empty role")
	}
	return sortedUnique(actions), nil
}

// awsStatements accepts a policy's Statement as one object or a list.
type awsStatements []awsStatement

func (s *awsStatements) UnmarshalJSON(raw []byte) error {
	if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && trimmed[0] == '{' {
		var one awsStatement
		if err := json.Unmarshal(trimmed, &one); err != nil {
			return err
		}
		*s = awsStatements{one}
		return nil
	}
	var many []awsStatement
	if err := json.Unmarshal(raw, &many); err != nil {
		return err
	}
	*s = many
	return nil
}

// stringOrSlice accepts an IAM element written as one string or a list.
type stringOrSlice []string

func (s *stringOrSlice) UnmarshalJSON(raw []byte) error {
	var one string
	if err := json.Unmarshal(raw, &one); err == nil {
		*s = stringOrSlice{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(raw, &many); err != nil {
		return err
	}
	*s = many
	return nil
}

// awsCLI runs one read-only AWS CLI call and decodes its JSON output. The
// CLI owns credential resolution (AWS_PROFILE, SSO, the default chain);
// a missing or expired credential is a hard error naming the way in.
func awsCLI(out any, args ...string) error {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("aws", append(args, "--output", "json")...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("`aws %s` failed (AWS managed policy documents need a signed-in AWS CLI: set AWS_PROFILE to any account's read-only profile, or run `aws sso login`): %v: %s",
			strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	if err := json.Unmarshal(stdout.Bytes(), out); err != nil {
		return fmt.Errorf("`aws %s`: decoding: %w", strings.Join(args, " "), err)
	}
	return nil
}

func sortedUnique(values []string) []string {
	set := map[string]bool{}
	for _, value := range values {
		set[value] = true
	}
	return sortedKeys(set)
}
