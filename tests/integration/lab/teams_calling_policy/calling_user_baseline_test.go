package teamscallingpolicyacc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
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
			if source == nil || !callingHasFields(source.RawFields, "policyName", "policyType", "assignmentType", "reference") {
				return nil, labkit.ErrOracle
			}
			item.Sources = append(item.Sources, callingUserSource{source.PolicyName, source.PolicyType, source.AssignmentType, source.Reference})
		}
		result = append(result, item)
	}
	return result, nil
}
func decodeCallingUserBaselineOracle(raw []byte, fixture callingUserFixture) ([]callingUserPolicy, error) {
	if len(raw) > labkit.MaxOracleBytes || !labkit.DirectoryID.MatchString(fixture.TenantID) || !labkit.DirectoryID.MatchString(fixture.UserID) {
		return nil, labkit.ErrOracle
	}
	var report struct {
		Success  bool                `json:"success"`
		Tenant   string              `json:"tenant_id"`
		User     string              `json:"user_id"`
		Policies []callingUserPolicy `json:"policies"`
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&report) != nil || d.Decode(new(any)) != io.EOF || !report.Success || !strings.EqualFold(report.Tenant, fixture.TenantID) || !strings.EqualFold(report.User, fixture.UserID) || report.Policies == nil {
		return nil, labkit.ErrOracle
	}
	return report.Policies, nil
}

func callingUserBaselineOracle(t *testing.T, ctx context.Context, fixture callingUserFixture) []callingUserPolicy {
	t.Helper()
	input, err := json.Marshal(map[string]string{"tenant_id": fixture.TenantID, "user_id": fixture.UserID})
	if err != nil {
		t.Fatal("invalid calling user baseline selector")
	}
	defer clear(input)
	cmd := labkit.OracleCommand(ctx, "read-user-calling-assignment.ps1")
	cmd.WaitDelay = time.Second
	for _, key := range []string{"PATH", "HOME", "TMPDIR", "TMP", "TEMP", "LANG", "DOTNET_ROOT", "SystemRoot", "WINDIR", "PSModuleAnalysisCachePath", "MSTEAMS_LAB_AUTH_METHOD", "MSTEAMS_LAB_MODULE_PATH", "MSTEAMS_LAB_IDENTITY_FILE", "MSTEAMS_LAB_USER_FIXTURE_FILE"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	cmd.Env = append(cmd.Env, "MSTEAMS_LAB_READ_ONLY=1", "MSTEAMS_LAB_POWERSHELL_ORACLE=1")
	var output labkit.OracleBuffer
	defer func() { clear(output.Data) }()
	cmd.Stdin = bytes.NewReader(input)
	cmd.Stdout = &output
	cmd.Stderr = io.Discard
	if cmd.Run() != nil || output.Exceeded {
		t.Fatal("pinned calling user baseline read failed")
	}
	policies, err := decodeCallingUserBaselineOracle(output.Data, fixture)
	if err != nil {
		t.Fatal("pinned calling user baseline binding or projection differs")
	}
	return policies
}

type callingUserBaselineRowShape struct {
	NameState   string `json:"name_state"`
	SourceState string `json:"source_state"`
	SourceCount int    `json:"source_count"`
	Direct      bool   `json:"direct"`
	Group       bool   `json:"group"`
	Other       bool   `json:"other"`
}

func callingUserBaselineShape(values []callingUserPolicy) ([]byte, error) {
	if values == nil || len(values) > 8 {
		return nil, labkit.ErrOracle
	}
	shape := struct {
		SchemaVersion  int                           `json:"schema_version"`
		PolicyRowCount int                           `json:"policy_row_count"`
		Rows           []callingUserBaselineRowShape `json:"rows"`
	}{1, len(values), make([]callingUserBaselineRowShape, 0, len(values))}
	total := 0
	for _, value := range values {
		if len(value.Sources) > 64 {
			return nil, labkit.ErrOracle
		}
		total += len(value.Sources)
		if total > 128 {
			return nil, labkit.ErrOracle
		}
		row := callingUserBaselineRowShape{NameState: "null", SourceState: "null", SourceCount: len(value.Sources)}
		if value.PolicyName != nil {
			row.NameState = "empty"
			if *value.PolicyName != "" {
				row.NameState = "nonempty"
			}
		}
		if value.Sources != nil {
			row.SourceState = "array"
		}
		for _, source := range value.Sources {
			if source.AssignmentType == nil {
				row.Other = true
				continue
			}
			switch *source.AssignmentType {
			case "Direct":
				row.Direct = true
			case "Group":
				row.Group = true
			default:
				row.Other = true
			}
		}
		shape.Rows = append(shape.Rows, row)
	}
	raw, err := json.Marshal(shape)
	if err != nil || len(raw) > 4096 {
		return nil, labkit.ErrOracle
	}
	return raw, nil
}

// TestAccCallingPolicyUserAssignmentBaseline reads the dedicated user's effective
// calling assignment and source projection only. Empty output is not interpreted
// as a direct Global grant, and no restoration or writer is enabled by this test.
func TestAccCallingPolicyUserAssignmentBaseline(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid lab configuration")
	}
	if err := cfg.Require(lab.ReadOnly); errors.Is(err, lab.ErrDisabled) {
		t.Skip("calling user baseline requires explicit read-only opt-in")
	} else if err != nil {
		t.Fatal("invalid calling user baseline enablement")
	}
	if !labkit.OracleEnabled(t) {
		t.Fatal("calling user baseline requires the pinned PowerShell oracle")
	}
	sdk, binding, _ := labkit.SDKClient(t)
	raw, err := labkit.PrivateFile(os.Getenv("MSTEAMS_LAB_USER_FIXTURE_FILE"))
	if err != nil {
		t.Fatal("explicit private calling user fixture is required")
	}
	defer clear(raw)
	fixture, err := decodeCallingUserFixture(raw, binding)
	if err != nil {
		t.Fatal("calling user fixture ownership or tenant binding differs")
	}
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	values, response, err := sdk.TeamsAdminAPI.PolicyAssignments.GetUser(ctx, fixture.UserID, "TeamsCallingPolicy")
	if err != nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("calling user baseline read failed")
	}
	projection, err := projectCallingUserBaseline(values)
	if err != nil {
		t.Fatal("calling user baseline projection is incomplete")
	}
	oracle := callingUserBaselineOracle(t, ctx, fixture)
	if !reflect.DeepEqual(projection, oracle) {
		t.Fatal("SDK and PowerShell calling user baseline projections differ")
	}
	shape, err := callingUserBaselineShape(projection)
	if err != nil {
		t.Fatal("calling user baseline shape exceeds its fixed bounds")
	}
	t.Logf("calling user baseline shape: %s", shape)
	t.Log("calling user assignment baseline read: passed")
	t.Log("PowerShell 8.1.0 / Go calling user assignment baseline parity: passed")
}
