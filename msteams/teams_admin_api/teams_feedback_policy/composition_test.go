package teamsfeedbackpolicy_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

func TestUnitFeedbackPolicyInterleavesProtocolsWithoutHeaderLeakageOnDeniedWrites(t *testing.T) {
	t.Parallel()
	before := readResponseFixture(t, "get_global.json")
	for _, mode := range []auth.Mode{auth.Application, auth.Delegated} {
		run(t, testutil.Case{Name: "interleaved-" + string(mode), Mode: mode, Steps: []testutil.Exchange{compiledWire("GET", item, getCommand, nil, 200, string(before)), discovery(t), modernWire("PATCH", "/Skype.Policy/users/fixture%2Fuser/policies/TeamsFeedbackPolicy", json.RawMessage(`{"policyName":"Fixture"}`), 403, ""), compiledWire("GET", item, getCommand, nil, 200, string(before)), modernWire("PATCH", "/Skype.Policy/tenants/policies/TeamsFeedbackPolicy", json.RawMessage(`{"policyName":"Fixture","forceSwitchPresent":false}`), 403, ""), compiledWire("DELETE", item, deleteCommand, json.RawMessage(`{"Identity":"Global"}`), 403, "")}, Want: testutil.Expected{Error: auth.ErrForbidden}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			s := sdk.TeamsAdminAPI.TeamsFeedbackPolicies
			if _, _, e := s.GetById(ctx, "Global"); e != nil {
				t.Fatal("real Global read failed before modern write")
			}
			if _, e := s.AssignToUser(ctx, "fixture/user", "Fixture"); !errors.Is(e, auth.ErrForbidden) {
				t.Fatal("user denial was not preserved")
			}
			if _, _, e := s.GetById(ctx, "Global"); e != nil {
				t.Fatal("modern denial changed compiled read headers")
			}
			if _, e := s.AssignTenantDefault(ctx, "Fixture", false); !errors.Is(e, auth.ErrForbidden) {
				t.Fatal("tenant-default denial was not preserved")
			}
			_, r, e := s.DeleteById(ctx, "Global", policy.Controls{})
			return testutil.Observation{Response: r, Err: e}
		}})
	}
}
