package teamseventspolicy_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

func TestUnitEventsPolicyCompiledGrantRetainsExplicitZeroAndSignedRankRequestDenials(t *testing.T) {
	t.Parallel()

	for _, rank := range []int32{0, -2147483648, 2147483647} {
		body, e := json.Marshal(map[string]any{"policyName": "Fixture", "priority": rank})
		if e != nil {
			t.Fatal(e)
		}
		run(t, testutil.Case{Want: testutil.Expected{Error: auth.ErrForbidden}, Name: fmt.Sprintf("group-rank-%d", rank), Steps: []testutil.Exchange{compiledWire("POST", "/Skype.Policy/groupPolicyAssignments/group%2Ffixture/policyTypes/TeamsEventsPolicy", "Grant-CsTeamsEventsPolicy", body, 403, "")}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			_, r, e := sdk.TeamsAdminAPI.TeamsEventsPolicies.AssignGroup(ctx, "group/fixture", new("Fixture"), rank)
			return testutil.Observation{Response: r, Err: e}
		}})
	}
}
