package teamschannelspolicy_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_channels_policy"
)

func TestUnitChannelsPolicyInterleavesProtocolsWithoutHeaderLeakageOnDeniedWrites(t *testing.T) {
	t.Parallel()
	before := readResponseFixture(t, "get_global.json")
	for _, mode := range []auth.Mode{auth.Application, auth.Delegated} {
		run(t, testutil.Case{Name: "interleaved-" + string(mode), Mode: mode, Steps: []testutil.Exchange{compiledWire("GET", item, getCommand, nil, 200, string(before)), discovery(t), modernWire("PATCH", "/Skype.Policy/users/fixture%2Fuser/policies/TeamsChannelsPolicy", json.RawMessage(`{"policyName":"Fixture"}`), 403, ""), compiledWire("GET", item, getCommand, nil, 200, string(before)), modernWire("PATCH", "/Skype.Policy/tenants/policies/TeamsChannelsPolicy", json.RawMessage(`{"policyName":"Fixture","forceSwitchPresent":false}`), 403, ""), compiledWire("DELETE", item, deleteCommand, json.RawMessage(`{"Identity":"Global"}`), 403, "")}, Want: testutil.Expected{Error: auth.ErrForbidden}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			s := sdk.TeamsAdminAPI.TeamsChannelsPolicies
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
			value, response, err := sdk.TeamsAdminAPI.TeamsChannelsPolicies.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{Description: policy.Null[string]()}})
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
