package teamscallingpolicyacc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

const baselineTenant = "00000000-0000-4000-8000-000000000001"
const baselineUser = "00000000-0000-4000-8000-000000000010"

func baselineFixture() callingUserFixture {
	return callingUserFixture{TenantID: baselineTenant, UserID: baselineUser, PrincipalName: "go-sdk-msteams-acceptance@example.invalid", DisplayName: "go-sdk-msteams acceptance user"}
}

func TestUnitCallingUserBaselineFixtureRequiresEveryBoundField(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(baselineFixture())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, from, to string }{
		{name: "valid"}, {name: "wrong-tenant", from: baselineTenant, to: baselineUser},
		{name: "invalid-user", from: baselineUser, to: "not-a-user"}, {name: "wrong-principal", from: "go-sdk-msteams-acceptance@", to: "unowned@"},
		{name: "wrong-display", from: "go-sdk-msteams acceptance user", to: "unowned"},
		{name: "missing-display", from: `,"display_name":"go-sdk-msteams acceptance user"`, to: ""},
		{name: "wrong-type", from: `"user_id":"` + baselineUser + `"`, to: `"user_id":42`},
		{name: "null-tenant", from: `"tenant_id":"` + baselineTenant + `"`, to: `"tenant_id":null`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := string(raw)
			if tc.from != "" {
				input = strings.ReplaceAll(input, tc.from, tc.to)
			}
			fixture, err := decodeCallingUserFixture([]byte(input), baselineTenant+"|bound")
			if tc.name != "valid" {
				if !errors.Is(err, labkit.ErrOracle) {
					t.Fatal("unqualified calling user fixture accepted")
				}
				return
			}
			if err != nil || fixture.UserID != baselineUser {
				t.Fatal("bound calling user fixture differs")
			}
			for _, format := range []string{"%v", "%+v", "%#v"} {
				if strings.Contains(fmt.Sprintf(format, fixture), baselineUser) {
					t.Fatal("fixture formatting disclosed private user")
				}
			}
		})
	}
	for _, binding := range []string{"", baselineTenant, baselineTenant + "|", baselineUser + "|bound"} {
		if _, err := decodeCallingUserFixture(raw, binding); !errors.Is(err, labkit.ErrOracle) {
			t.Fatal("unbound fixture accepted")
		}
	}
	if _, err := decodeCallingUserFixture(append(raw, []byte(" {}")...), baselineTenant+"|bound"); !errors.Is(err, labkit.ErrOracle) {
		t.Fatal("trailing fixture JSON accepted")
	}
}

func TestUnitCallingUserBaselinePreservesNullableOrderedSourceProjection(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/user_baseline_synthetic.json")
	if err != nil {
		t.Fatal(err)
	}
	var values []*assignments.EffectivePolicy
	if err := json.Unmarshal(raw, &values); err != nil {
		t.Fatal(err)
	}
	projection, err := projectCallingUserBaseline(values)
	if err != nil || len(projection) != 1 || len(projection[0].Sources) != 2 {
		t.Fatal("ordered baseline projection differs")
	}
	first, second := projection[0].Sources[0], projection[0].Sources[1]
	if first.AssignmentType == nil || *first.AssignmentType != "Direct" || first.Reference != nil || second.AssignmentType == nil || *second.AssignmentType != "Group" || second.Reference == nil || *second.Reference != "" {
		t.Fatal("source order or null/empty distinctions changed")
	}
	if _, ok := values[0].RawFields["futureField"]; !ok {
		t.Fatal("private SDK future snapshot lost")
	}
	report, err := json.Marshal(map[string]any{"success": true, "tenant_id": baselineTenant, "user_id": baselineUser, "policies": projection})
	if err != nil {
		t.Fatal(err)
	}
	actual, err := decodeCallingUserBaselineOracle(report, baselineFixture())
	if err != nil || !reflect.DeepEqual(projection, actual) {
		t.Fatal("complete source projection did not round-trip")
	}
	for _, shape := range []string{`null`, `[]`} {
		raw := []byte(`[{"policyType":"TeamsCallingPolicy","policyName":null,"policySource":` + shape + `}]`)
		var values []*assignments.EffectivePolicy
		if err := json.Unmarshal(raw, &values); err != nil {
			t.Fatal(err)
		}
		projected, err := projectCallingUserBaseline(values)
		if err != nil {
			t.Fatal("nullable source shape rejected")
		}
		if (projected[0].Sources == nil) != (shape == `null`) {
			t.Fatal("null and empty source arrays collapsed")
		}
	}
}

func TestUnitCallingUserBaselineRejectsIncompleteSDKProjectionAndWrongTypes(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{`null`, `[null]`, `[{}]`,
		`[{"policyType":"OtherPolicy","policyName":null,"policySource":[]}]`,
		`[{"policyType":"TeamsCallingPolicy","policyName":null}]`,
		`[{"policyType":"TeamsCallingPolicy","policySource":[]}]`,
		`[{"policyType":"TeamsCallingPolicy","policyName":null,"policySource":[null]}]`,
		`[{"policyType":"TeamsCallingPolicy","policyName":null,"policySource":[{}]}]`,
	} {
		var values []*assignments.EffectivePolicy
		if json.Unmarshal([]byte(raw), &values) == nil {
			if _, err := projectCallingUserBaseline(values); !errors.Is(err, labkit.ErrOracle) {
				t.Fatal("incomplete SDK projection accepted")
			}
		}
	}
	for _, raw := range []string{
		`[{"policyType":"TeamsCallingPolicy","policyName":true,"policySource":[]}]`,
		`[{"policyType":"TeamsCallingPolicy","policyName":null,"policySource":[{"policyName":null,"policyType":null,"assignmentType":7,"reference":null}]}]`,
	} {
		var values []*assignments.EffectivePolicy
		if json.Unmarshal([]byte(raw), &values) == nil {
			t.Fatal("wrong SDK known field type accepted")
		}
	}
}

func TestUnitCallingUserBaselineOracleRejectsForeignOrIncompleteReports(t *testing.T) {
	t.Parallel()
	valid := `{"success":true,"tenant_id":"` + baselineTenant + `","user_id":"` + baselineUser + `","policies":[{"policy_type":"TeamsCallingPolicy","policy_name":null,"sources":[]}]}`
	for _, raw := range []string{
		strings.ReplaceAll(valid, baselineTenant, baselineUser), strings.ReplaceAll(valid, baselineUser, baselineTenant),
		strings.Replace(valid, `"policy_name":null,`, "", 1), strings.Replace(valid, `"sources":[]`, `"sources":42`, 1),
		strings.Replace(valid, `"sources":[]`, `"sources":[{}]`, 1), strings.Replace(valid, `"sources":[]`, `"sources":[null]`, 1),
		strings.Replace(valid, `"sources":[]`, `"sources":[{"policy_name":null,"policy_type":null,"assignment_type":true,"reference":null}]`, 1),
		strings.Replace(valid, `"policy_type":"TeamsCallingPolicy"`, `"policy_type":null`, 1),
		strings.Replace(valid, `"success":true`, `"success":false`, 1), valid + ` {}`,
		`{"success":true,"tenant_id":"` + baselineTenant + `","user_id":"` + baselineUser + `","policies":null}`,
	} {
		if _, err := decodeCallingUserBaselineOracle([]byte(raw), baselineFixture()); !errors.Is(err, labkit.ErrOracle) {
			t.Fatal("foreign/incomplete oracle projection accepted")
		}
	}
	if _, err := decodeCallingUserBaselineOracle([]byte(valid), baselineFixture()); err != nil {
		t.Fatal("valid nullable oracle projection rejected")
	}
}

func TestUnitCallingUserBaselineUsesOnlyBoundTypedRead(t *testing.T) {
	t.Parallel()
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/user_baseline_synthetic.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := testutil.Run(t.Context(), testutil.Case{Name: "calling-user-read-only-baseline", Steps: []testutil.Exchange{
		labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)),
		labkit.CleanupExchange("GET", "/Skype.User/users/"+baselineUser+"/policies?policyType=TeamsCallingPolicy", 200, string(raw)),
	}, Want: testutil.Expected{Status: 200}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		values, response, err := sdk.TeamsAdminAPI.PolicyAssignments.GetUser(ctx, baselineUser, "TeamsCallingPolicy")
		if err == nil {
			if _, err := projectCallingUserBaseline(values); err != nil {
				t.Fatal("typed SDK baseline did not retain complete source projection")
			}
		}
		return testutil.Observation{Response: response, Err: err}
	}})
	if err != nil || !result.Passed() {
		t.Fatalf("calling user baseline read contract differs: %v %+v", err, result.Differences())
	}
}

func TestUnitCallingUserBaselineShapePublishesOnlyBoundedStatesAndSourceFlags(t *testing.T) {
	t.Parallel()
	name, reference, kind := "private-policy-name", "private-source-reference", "future-private-source-type"
	value := callingUserPolicy{PolicyName: &name, Sources: []callingUserSource{{PolicyName: &name, Reference: &reference, AssignmentType: new("Direct")}, {AssignmentType: new("Group")}, {AssignmentType: &kind}}}
	raw, err := callingUserBaselineShape([]callingUserPolicy{value})
	if err != nil || strings.Contains(string(raw), name) || strings.Contains(string(raw), reference) || strings.Contains(string(raw), kind) {
		t.Fatal("baseline shape disclosed a private source value")
	}
	var shape struct {
		SchemaVersion  int                           `json:"schema_version"`
		PolicyRowCount int                           `json:"policy_row_count"`
		Rows           []callingUserBaselineRowShape `json:"rows"`
	}
	if json.Unmarshal(raw, &shape) != nil || shape.SchemaVersion != 1 || shape.PolicyRowCount != 1 || len(shape.Rows) != 1 || shape.Rows[0].NameState != "nonempty" || shape.Rows[0].SourceState != "array" || shape.Rows[0].SourceCount != 3 || !shape.Rows[0].Direct || !shape.Rows[0].Group || !shape.Rows[0].Other {
		t.Fatal("safe baseline shape differs")
	}
	for _, invalid := range [][]callingUserPolicy{nil, make([]callingUserPolicy, 9), {{Sources: make([]callingUserSource, 65)}}, {{Sources: make([]callingUserSource, 64)}, {Sources: make([]callingUserSource, 64)}, {Sources: make([]callingUserSource, 1)}}} {
		if _, err := callingUserBaselineShape(invalid); !errors.Is(err, labkit.ErrOracle) {
			t.Fatal("unbounded baseline shape accepted")
		}
	}
	raw, err = callingUserBaselineShape([]callingUserPolicy{{PolicyName: nil, Sources: nil}, {PolicyName: new(""), Sources: []callingUserSource{}}})
	if err != nil || json.Unmarshal(raw, &shape) != nil || shape.Rows[0].NameState != "null" || shape.Rows[0].SourceState != "null" || shape.Rows[1].NameState != "empty" || shape.Rows[1].SourceState != "array" {
		t.Fatal("sanitized shape collapsed null and empty states")
	}
}
