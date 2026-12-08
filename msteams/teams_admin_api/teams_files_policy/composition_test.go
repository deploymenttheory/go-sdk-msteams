package teamsfilespolicy_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

func TestUnitFilesPolicyCompiledGrantRetainsExplicitZeroAndSignedRank(t *testing.T) {
	t.Parallel()
	for _, rank := range []int32{0, -2147483648, 2147483647} {
		body, err := json.Marshal(map[string]any{"policyName": "Fixture", "priority": rank})
		if err != nil {
			t.Fatal(err)
		}
		run(t, testutil.Case{Name: fmt.Sprintf("group-rank-%d", rank), Steps: []testutil.Exchange{compiledWire("POST", "/Skype.Policy/groupPolicyAssignments/group%2Ffixture/policyTypes/TeamsFilesPolicy", grantCommand, body, 400, "")}, Want: testutil.Expected{APIError: &client.APIError{Backend: client.TeamsAdmin, StatusCode: 400}}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			_, response, err := sdk.TeamsAdminAPI.TeamsFilesPolicies.AssignGroup(ctx, "group/fixture", new("Fixture"), rank)
			return testutil.Observation{Response: response, Err: err}
		}})
	}
}
