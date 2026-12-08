package teamscallingpolicyacc

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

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
				assignment, response, err := sdk.TeamsAdminAPI.PolicyAssignments.GetGroupById(ctx, group, "TeamsCallingPolicy")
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
