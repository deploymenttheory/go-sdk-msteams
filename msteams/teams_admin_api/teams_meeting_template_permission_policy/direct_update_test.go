package teamsmeetingtemplatepermissionpolicy_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_meeting_template_permission_policy"
)

func TestUnitDirectUpdateRetainsResponse(t *testing.T) {
	t.Parallel()
	actual, err := os.ReadFile("testdata/get_global.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]json.RawMessage
	if json.Unmarshal(actual, &expected) != nil {
		t.Fatal("invalid actual policy fixture")
	}
	for _, tc := range []struct {
		name   string
		status int
		body   string
		failed bool
	}{
		{"policy", 200, string(actual), false}, {"empty", 204, "", false}, {"malformed", 200, "not-json", true},
		{"denied", 403, "", true}, {"throttled", 429, "", true}, {"unavailable", 503, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{
				compiledWire("PATCH", "/Skype.Policy/configurations/TeamsMeetingTemplatePermissionPolicy/configuration/Global", "Set-CsTeamsMeetingTemplatePermissionPolicy", json.RawMessage(`{"Identity":"Global","Description":null}`), tc.status, tc.body),
			}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.TeamsMeetingTemplatePermissionPolicies.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{ScalarSettings: resource.ScalarSettings{Description: policy.Null[string]()}}})
				if (err != nil) != tc.failed || response == nil || response.StatusCode() != tc.status {
					t.Fatal("update lost response or error")
				}
				if tc.name == "policy" {
					if value == nil || !reflect.DeepEqual(value.RawFields, expected) {
						t.Fatal("actual returned policy was lost")
					}
				} else if value != nil {
					t.Fatal("response invented a resource")
				}
				if tc.status >= 400 {
					var api *client.APIError
					if !errors.As(err, &api) || api.StatusCode != tc.status {
						t.Fatal("HTTP error status lost")
					}
				} else if tc.failed && !errors.Is(err, client.ErrDecode) {
					t.Fatal("decode error lost")
				}
				return testutil.Observation{Response: response}
			}})
		})
	}
}
