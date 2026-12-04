package teamscallparkpolicyacc

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// ConfigAPI group grants keep asynchronous202 acceptance distinct from an empty
// successful204 receipt. Persistence is independently read from PolicyAssignments.
func TestUnitCallParkNativeGroupGrantReceiptsThenIndependentAssignmentRead(t *testing.T) {
	t.Parallel()
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	assigned, err := os.ReadFile("testdata/group_assignment.json")
	if err != nil {
		t.Fatal(err)
	}
	const group = "00000000-0000-4000-8000-000000000020"
	const path = "/Skype.Policy/groupPolicyAssignments/" + group + "/policyTypes/TeamsCallParkPolicy"
	for _, status := range []int{202, 204} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			body := ""
			if status == 202 {
				body = `{"OperationId":"00000000-0000-4000-8000-000000000030"}`
			}
			grant := labkit.CleanupExchange("POST", path, status, body)
			grant.Request.JSON = json.RawMessage(`{"policyName":"fixture-policy-a","priority":1}`)
			grant.Request.Headers = http.Header{"Accept": {"application/json"}, "X-Ms-Cmdletname": {"Grant-CsTeamsCallParkPolicy"}, "X-Ms-Target-Uri": {"https://admin.example.invalid/"}, "Content-Type": {"application/json"}, "Mpacmdlet": nil}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: "native-configapi-receipt", Want: testutil.Expected{Status: 200}, Steps: []testutil.Exchange{
				labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), grant,
				labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)),
				labkit.CleanupExchange("GET", path, 200, string(assigned)),
			}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				rank := int32(1)
				receipt, response, err := sdk.TeamsAdminAPI.TeamsCallParkPolicies.AssignToGroup(ctx, group, "fixture-policy-a", &rank)
				if err != nil {
					return testutil.Observation{Err: err}
				}
				if receipt == nil {
					t.Fatal("native grant receipt missing")
				}
				if receipt.Accepted != (status == 202) || response == nil || response.StatusCode() != status {
					t.Error("native grant receipt acceptance differs")
				}
				if status == 202 && (receipt.OperationID != "00000000-0000-4000-8000-000000000030" || string(receipt.RawJSON) != body) {
					t.Error("native asynchronous receipt lost its actual payload")
				}
				if status == 204 && (receipt.OperationID != "" || receipt.RawJSON != nil) {
					t.Error("empty204 receipt invented completion metadata")
				}
				value, response, err := sdk.TeamsAdminAPI.PolicyAssignments.GetGroup(ctx, group, "TeamsCallParkPolicy")
				if err == nil && (value == nil || value.PolicyName == nil || *value.PolicyName != "fixture-policy-a" || value.Priority == nil || *value.Priority != 1) {
					t.Error("native grant independent persisted assignment differs")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("call park grant receipt contract differs: %v %+v", err, result.Differences())
			}
		})
	}
}

func TestUnitCallParkGroupFixtureRecoveryBindsOwnedPoliciesAndGuardsDeletion(t *testing.T) {
	const tenant = "00000000-0000-4000-8000-000000000001"
	const group = "00000000-0000-4000-8000-000000000020"
	const policyA = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-group-call-park-a"
	const policyB = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-group-call-park-b"
	fixture := []byte(`{"tenant_id":"` + tenant + `","group_id":"` + group + `","display_name":"go-sdk-msteams acceptance policy group","mail_nickname":"go-sdk-msteams-acceptance-policy","security_enabled":true,"mail_enabled":false,"role_assignable":false,"empty_membership_verified":true}`)
	path := filepath.Join(t.TempDir(), "group.json")
	if err := os.WriteFile(path, fixture, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE", path)
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/group_assignment.json")
	if err != nil {
		t.Fatal(err)
	}
	assigned := strings.ReplaceAll(string(raw), "fixture-policy-a", policyA)
	const base = "/Skype.Policy/groupPolicyAssignments/" + group + "/policyTypes"
	const selected = base + "/TeamsCallParkPolicy"
	snapshot := json.RawMessage(`{"before":[],"owned_policy_names":["` + policyA + `","` + policyB + `"]}`)
	for _, tc := range []struct {
		name      string
		protected bool
	}{{name: "restore-owned-assignment"}, {name: "policy-delete-blocked", protected: true}} {
		t.Run(tc.name, func(t *testing.T) {
			steps := []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", selected, 200, assigned)}
			var want error
			if tc.protected {
				want = lab.ErrUnresolved
			} else {
				steps = append(steps, labkit.CleanupExchange("DELETE", selected, 204, ""), labkit.CleanupExchange("GET", selected, 404, ""), labkit.CleanupExchange("GET", base, 200, `[]`))
			}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: steps, Want: testutil.Expected{Error: want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				handlers := FixtureRecoveryHandlers(t, sdk, tenant+"|fixture")
				if len(handlers) != 2 {
					t.Fatal("call park private recovery registration differs")
				}
				if tc.protected {
					return testutil.Observation{Err: handlers["group-call-park-policy"].Delete(ctx, lab.Entry{Fixture: policyA, ResourceID: policyA})}
				}
				return testutil.Observation{Err: handlers["call-park-group-assignment"].Restore(ctx, lab.Entry{ResourceID: group, Snapshot: snapshot})}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("call park group recovery differs: %v %+v", err, result.Differences())
			}
		})
	}
	// No configured fixture means no assignment recovery capability is registered.
	t.Setenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE", "")
	if len(FixtureRecoveryHandlers(t, nil, "")) != 0 {
		t.Fatal("unconfigured group recovery must remain unavailable")
	}
}
