package teamscallingpolicyacc

import (
	"encoding/json"
	"regexp"
	"strings"

	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

type callingUserFixture struct {
	TenantID      string `json:"tenant_id"`
	UserID        string `json:"user_id"`
	PrincipalName string `json:"user_principal_name"`
	DisplayName   string `json:"display_name"`
}

func (callingUserFixture) String() string   { return "callingUserFixture{redacted}" }
func (callingUserFixture) GoString() string { return "callingUserFixture{redacted}" }

var callingUserPrincipal = regexp.MustCompile(`^go-sdk-msteams-acceptance@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// The baseline uses the existing dedicated fixture only; it does not resolve or
// provision directory users, qualify licences, or authorize any assignment write.
func decodeCallingUserFixture(raw []byte, binding string) (callingUserFixture, error) {
	var fixture callingUserFixture
	tenant, identity, bound := strings.Cut(binding, "|")
	if !bound || identity == "" || !labkit.DirectoryID.MatchString(tenant) || !callingRequiredObject(raw, &fixture, "tenant_id", "user_id", "user_principal_name", "display_name") || !strings.EqualFold(fixture.TenantID, tenant) || !labkit.DirectoryID.MatchString(fixture.UserID) || !callingUserPrincipal.MatchString(fixture.PrincipalName) || fixture.DisplayName != "go-sdk-msteams acceptance user" {
		return callingUserFixture{}, labkit.ErrOracle
	}
	return fixture, nil
}

// Require every oracle property while preserving explicit null and empty values.
// The SDK RawFields remain private; future SDK fields are not rejected here.
func callingRequiredObject(raw []byte, value any, names ...string) bool {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) != len(names) {
		return false
	}
	for _, name := range names {
		if _, ok := fields[name]; !ok {
			return false
		}
	}
	return json.Unmarshal(raw, value) == nil
}

type callingUserSource struct {
	PolicyName     *string `json:"policy_name"`
	PolicyType     *string `json:"policy_type"`
	AssignmentType *string `json:"assignment_type"`
	Reference      *string `json:"reference"`
}

func (v *callingUserSource) UnmarshalJSON(raw []byte) error {
	type plain callingUserSource
	var value plain
	if !callingRequiredObject(raw, &value, "policy_name", "policy_type", "assignment_type", "reference") {
		return labkit.ErrOracle
	}
	*v = callingUserSource(value)
	return nil
}

type callingUserPolicy struct {
	PolicyType *string             `json:"policy_type"`
	PolicyName *string             `json:"policy_name"`
	Sources    []callingUserSource `json:"sources"`
}

func (v *callingUserPolicy) UnmarshalJSON(raw []byte) error {
	type plain callingUserPolicy
	var value plain
	if !callingRequiredObject(raw, &value, "policy_type", "policy_name", "sources") || value.PolicyType == nil || *value.PolicyType != "TeamsCallingPolicy" {
		return labkit.ErrOracle
	}
	*v = callingUserPolicy(value)
	return nil
}

func callingHasFields(fields map[string]json.RawMessage, names ...string) bool {
	for _, name := range names {
		found := false
		for key := range fields {
			if strings.EqualFold(key, name) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
func projectCallingUserBaseline(values []*assignments.EffectivePolicy) ([]callingUserPolicy, error) {
	if values == nil {
		return nil, labkit.ErrOracle
	}
	result := make([]callingUserPolicy, 0, len(values))
	for _, value := range values {
		if value == nil || !callingHasFields(value.RawFields, "policyType", "policyName", "policySource") || value.PolicyType == nil || *value.PolicyType != "TeamsCallingPolicy" {
			return nil, labkit.ErrOracle
		}
		item := callingUserPolicy{PolicyType: value.PolicyType, PolicyName: value.PolicyName}
		if value.PolicySource != nil {
			item.Sources = make([]callingUserSource, 0, len(value.PolicySource))
		}
		for _, source := range value.PolicySource {
			if source == nil || !callingHasFields(source.RawFields, "policyName", "assignmentType") {
				return nil, labkit.ErrOracle
			}
			item.Sources = append(item.Sources, callingUserSource{source.PolicyName, source.PolicyType, source.AssignmentType, source.Reference})
		}
		result = append(result, item)
	}
	return result, nil
}
