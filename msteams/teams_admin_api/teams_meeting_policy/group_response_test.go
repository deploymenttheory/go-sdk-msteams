package teamsmeetingpolicy_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

// Tenant run 47426328243 at 2513e59 acknowledged the native grant with an
// empty204 receipt. Configured state was established by independent group reads.
func TestUnitGroupGrantUsesAcceptanceReceipt(t *testing.T) {
	t.Parallel()
	const group = "00000000-0000-4000-8000-000000000020"
	raw := readResponseFixture(t, "assign_group_204.body")
	discovery, err := os.ReadFile("../internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	grant := compiledWire("POST", "/Skype.Policy/groupPolicyAssignments/"+group+"/policyTypes/TeamsMeetingPolicy", "Grant-CsTeamsMeetingPolicy", json.RawMessage(`{"policyName":"fixture-policy-a","priority":1}`), 204, string(raw))
	grant.Request.Headers = http.Header{"Accept": {"application/json"}, "X-MS-CmdletName": {"Grant-CsTeamsMeetingPolicy"}, "X-MS-Target-Uri": {"https://admin.example.invalid/"}, http.CanonicalHeaderKey("MPACmdlet"): nil}
	grant.Reply.Headers = http.Header{"Content-Type": {"application/json"}}
	run(t, testutil.Case{Name: "native-group-actual-receipt", Steps: []testutil.Exchange{
		{Request: testutil.WireRequest{Method: "GET", URL: origin + "/Teams.Tenant/serviceDiscovery", Audience: auth.TeamsAdminAudience, Headers: http.Header{"Accept": {"application/json"}}}, Reply: testutil.Reply{Status: 200, Headers: http.Header{"Content-Type": {"application/json"}}, Body: discovery}},
		grant,
	}, Want: testutil.Expected{Status: 204, Body: raw}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		rank := int32(1)
		value, response, err := sdk.TeamsAdminAPI.TeamsMeetingPolicies.AssignToGroup(ctx, group, "fixture-policy-a", &rank)
		if err == nil && (value == nil || value.Accepted || value.OperationID != "" || value.RawJSON != nil || response == nil || response.StatusCode() != 204) {
			t.Error("native204 receipt invented asynchronous acceptance or operation data")
		}
		return testutil.Observation{Response: response, Err: err}
	}})
}
