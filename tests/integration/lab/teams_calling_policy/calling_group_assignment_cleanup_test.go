package teamscallingpolicyacc

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

const callingGroupCleanupFixture = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-group-calling-a"

func TestUnitGroupRecoveryKeepsPoliciesUntilAssignmentIsAbsent(t *testing.T) {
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
	steps := []testutil.Exchange{
		labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", http.StatusOK, string(discovery)),
		labkit.CleanupExchange("GET", "/Skype.Policy/groupPolicyAssignments/"+group+"/policyTypes/TeamsCallingPolicy", http.StatusOK, string(assigned)),
	}
	result, err := testutil.Run(t.Context(), testutil.Case{
		Name:  "group-policy-cleanup-dependency",
		Steps: steps,
		Want:  testutil.Expected{Error: lab.ErrUnresolved},
		Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			handler := groupOwnedPolicyCleanup{callingPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallingPolicies}, groupAssignmentCleanup{sdk, group}}
			return testutil.Observation{Err: handler.Delete(ctx, lab.Entry{Fixture: callingGroupCleanupFixture, ResourceID: callingGroupCleanupFixture})}
		},
	})
	if err != nil || !result.Passed() {
		t.Fatalf("policy deletion did not respect group restoration: %v %+v", err, result.Differences())
	}
}

func TestUnitGroupRestorationDeletesOnlyJournaledPolicyAssignments(t *testing.T) {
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
	const policyA = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-group-calling-a"
	const policyB = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-group-calling-b"
	const path = "/Skype.Policy/groupPolicyAssignments/" + group + "/policyTypes/TeamsCallingPolicy"
	snapshot := json.RawMessage(`{"before":[],"owned_policy_names":["` + policyA + `","` + policyB + `"]}`)
	for _, tc := range []struct {
		name       string
		policyName string
		snapshot   json.RawMessage
		status     int
		remove     bool
		want       error
	}{
		{name: "owned-first", policyName: policyA, remove: true},
		{name: "owned-second", policyName: "Tag:" + policyB, remove: true},
		{name: "foreign-policy", policyName: "unrelated-policy", want: lab.ErrUnresolved},
		{name: "legacy-present", policyName: policyA, snapshot: json.RawMessage(`[]`), want: lab.ErrUnresolved},
		{name: "legacy-absent", snapshot: json.RawMessage(`[]`), status: 404},
		{name: "other-run", policyName: "msteams-sdk-bbbbbbbbbbbbbbbbbbbbbbbbbb-group-calling-a", want: lab.ErrUnresolved},
		{name: "denied-read", status: 403, want: auth.ErrForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status := tc.status
			if status == 0 {
				status = 200
			}
			body := strings.ReplaceAll(string(assigned), "fixture-policy-a", tc.policyName)
			steps := []testutil.Exchange{
				labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)),
				labkit.CleanupExchange("GET", path, status, body),
			}
			if tc.remove {
				steps = append(steps,
					labkit.CleanupExchange("DELETE", path, 204, ""),
					labkit.CleanupExchange("GET", path, 404, ""),
					labkit.CleanupExchange("GET", "/Skype.Policy/groupPolicyAssignments/"+group+"/policyTypes", 200, `[]`))
			}
			if status == 404 {
				steps = append(steps,
					labkit.CleanupExchange("GET", path, 404, ""),
					labkit.CleanupExchange("GET", "/Skype.Policy/groupPolicyAssignments/"+group+"/policyTypes", 200, `[]`))
			}
			original := tc.snapshot
			if original == nil {
				original = snapshot
			}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: steps, Want: testutil.Expected{Error: tc.want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				return testutil.Observation{Err: (groupAssignmentCleanup{sdk, group}).Restore(ctx, lab.Entry{ResourceID: group, Snapshot: original})}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("group recovery failed to enforce journaled ownership: %v %+v", err, result.Differences())
			}
		})
	}
}

func TestUnitGroupRecoverySnapshotRejectsUnrelatedPolicyNames(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{
		`null`, `{}`, `{"before":null,"owned_policy_names":[]}`,
		`{"before":[],"owned_policy_names":["foreign-a","foreign-b"]}`,
		`{"before":[],"owned_policy_names":["msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-group-calling-a","msteams-sdk-bbbbbbbbbbbbbbbbbbbbbbbbbb-group-calling-b"]}`,
		`{"before":[],"owned_policy_names":[],"extra":true}`,
		`[] {}`,
	} {
		if _, err := groupRestorePolicies([]byte(raw)); err == nil {
			t.Fatal("unverifiable policy ownership accepted")
		}
	}
	if names, err := groupRestorePolicies([]byte("[]")); err != nil || len(names) != 0 {
		t.Fatal("legacy empty snapshot must remain readable for absence confirmation")
	}
}

// A native compiled grant can acknowledge with no Policy model. Its request
// remains the public rank/policyName protocol, and persistence is read separately.
func TestUnitCallingNativeGroupGrantAcceptsEmptyReceiptThenReadsAssignment(t *testing.T) {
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
	const path = "/Skype.Policy/groupPolicyAssignments/" + group + "/policyTypes/TeamsCallingPolicy"
	for _, status := range []int{202, 204} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			grant := labkit.CleanupExchange("POST", path, status, "")
			grant.Request.JSON = json.RawMessage(`{"policyName":"fixture-policy-a","priority":1}`)
			grant.Request.Headers = http.Header{"Mpacmdlet": {"true"}, "X-Ms-Cmdletname": {"Grant-CsTeamsCallingPolicy"}, "Content-Type": {"application/json; charset=utf-8"}}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: "native-empty-receipt", Want: testutil.Expected{Status: 200}, Steps: []testutil.Exchange{
				grant, labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)),
				labkit.CleanupExchange("GET", path, 200, string(assigned)),
			}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				name := "fixture-policy-a"
				model, response, err := sdk.TeamsAdminAPI.TeamsCallingPolicies.AssignGroup(ctx, group, &name, 1)
				if err != nil {
					return testutil.Observation{Err: err}
				}
				if model != nil || response == nil || response.StatusCode() != status {
					t.Error("empty native receipt invented a Policy or lost HTTP status")
				}
				assignment, response, err := sdk.TeamsAdminAPI.PolicyAssignments.GetGroup(ctx, group, "TeamsCallingPolicy")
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
