package teamsappsetuppolicyacc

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

// A native compiled grant can acknowledge with no Policy model. Its request
// remains the public rank/policyName protocol, and persistence is read separately.
func TestUnitAppSetupNativeGroupGrantAcceptsEmptyReceiptThenReadsAssignment(t *testing.T) {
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
	const path = "/Skype.Policy/groupPolicyAssignments/" + group + "/policyTypes/TeamsAppSetupPolicy"
	for _, status := range []int{202, 204} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			grant := labkit.CleanupExchange("POST", path, status, "")
			grant.Request.JSON = json.RawMessage(`{"policyName":"fixture-policy-a","priority":1}`)
			grant.Request.Headers = http.Header{"Mpacmdlet": {"true"}, "X-Ms-Cmdletname": {"Grant-CsTeamsAppSetupPolicy"}, "Content-Type": {"application/json; charset=utf-8"}}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: "native-empty-receipt", Want: testutil.Expected{Status: 200}, Steps: []testutil.Exchange{
				grant, labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)),
				labkit.CleanupExchange("GET", path, 200, string(assigned)),
			}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				name := "fixture-policy-a"
				model, response, err := sdk.TeamsAdminAPI.TeamsAppSetupPolicies.AssignGroup(ctx, group, &name, 1)
				if err != nil {
					return testutil.Observation{Err: err}
				}
				if model != nil || response == nil || response.StatusCode() != status {
					t.Error("empty native receipt invented a Policy or lost HTTP status")
				}
				assignment, response, err := sdk.TeamsAdminAPI.PolicyAssignments.GetGroupById(ctx, group, "TeamsAppSetupPolicy")
				if err == nil && (assignment == nil || assignment.PolicyName == nil || *assignment.PolicyName != name || assignment.Priority == nil || *assignment.Priority != 1) {
					t.Error("native grant independent assignment projection differs")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("native grant contract differs: %v %+v", err, result.Differences())
			}
		})
	}
}

func TestUnitAppSetupGroupFixtureRecoveryBindsOwnedPoliciesAndGuardsDeletion(t *testing.T) {
	const tenant = "00000000-0000-4000-8000-000000000001"
	const group = "00000000-0000-4000-8000-000000000020"
	const policyA = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-group-app-setup-a"
	const policyB = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-group-app-setup-b"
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
	const selected = base + "/TeamsAppSetupPolicy"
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
					t.Fatal("app setup private recovery registration differs")
				}
				if tc.protected {
					return testutil.Observation{Err: handlers["group-app-setup-policy"].Delete(ctx, lab.Entry{Fixture: policyA, ResourceID: policyA})}
				}
				return testutil.Observation{Err: handlers["app-setup-group-assignment"].Restore(ctx, lab.Entry{ResourceID: group, Snapshot: snapshot})}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("app setup group recovery differs: %v %+v", err, result.Differences())
			}
		})
	}
	// No configured fixture means no assignment recovery capability is registered.
	t.Setenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE", "")
	if len(FixtureRecoveryHandlers(t, nil, "")) != 0 {
		t.Fatal("unconfigured group recovery must remain unavailable")
	}
}
