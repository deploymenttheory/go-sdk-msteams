package teamscallingpolicy_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_calling_policy"
)

func TestUnitCallingPolicyCompiledGrantRetainsExplicitZeroAndSignedRankRequestDenials(t *testing.T) {
	t.Parallel()

	for _, rank := range []int32{0, -2147483648, 2147483647} {
		body, e := json.Marshal(map[string]any{"policyName": "Fixture", "priority": rank})
		if e != nil {
			t.Fatal(e)
		}
		run(t, testutil.Case{Want: testutil.Expected{Error: auth.ErrForbidden}, Name: fmt.Sprintf("group-rank-%d", rank), Steps: []testutil.Exchange{compiledWire("POST", "/Skype.Policy/groupPolicyAssignments/group%2Ffixture/policyTypes/TeamsCallingPolicy", "Grant-CsTeamsCallingPolicy", body, 403, "")}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			_, r, e := sdk.TeamsAdminAPI.TeamsCallingPolicies.AssignGroup(ctx, "group/fixture", new("Fixture"), rank)
			return testutil.Observation{Response: r, Err: e}
		}})
	}
}

func TestUnitUpdateByIdRetainsDirectResponse(t *testing.T) {
	t.Parallel()
	actual := readResponseFixture(t, "get_global.json")
	for _, tc := range []struct {
		name   string
		status int
		body   string
		failed bool
	}{
		{"policy", 200, string(actual), false},
		{"empty", 204, "", false},
		{"malformed", 200, "not-json", true},
		{"denied", 403, "", true},
		{"throttled", 429, "", true},
		{"unavailable", 503, "", true},
	} {
		run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{
			compiledWire("PATCH", item, setCommand, json.RawMessage(`{"Identity":"Global","Description":null}`), tc.status, tc.body),
		}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			value, response, err := sdk.TeamsAdminAPI.TeamsCallingPolicies.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{Description: policy.Null[string]()}})
			if (err != nil) != tc.failed || response == nil || response.StatusCode() != tc.status {
				t.Fatal("direct update lost its response or error")
			}
			if tc.name == "policy" {
				if value == nil || !bytes.Equal(bytes.TrimSpace(value.RawJSON), bytes.TrimSpace(actual)) {
					t.Fatal("actual policy body was not retained")
				}
			} else if value != nil {
				t.Fatal("update invented a policy body")
			}
			if tc.status >= 400 {
				var apiError *client.APIError
				if !errors.As(err, &apiError) || apiError.StatusCode != tc.status {
					t.Fatal("write failure lost its HTTP status")
				}
			} else if tc.failed && !errors.Is(err, client.ErrDecode) {
				t.Fatal("malformed policy lost its decode error")
			}
			return testutil.Observation{Response: response}
		}})
	}
}
