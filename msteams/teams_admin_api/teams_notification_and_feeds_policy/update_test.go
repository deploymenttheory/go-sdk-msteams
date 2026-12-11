package teamsnotificationandfeedspolicy_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_notification_and_feeds_policy"
)

func TestUnitUpdateReturnsResourceAndResponseWithoutRead(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, body  string
		decodeError bool
	}{
		{"resource", string(readResponseFixture(t, "update_readback.json")), false},
		{"malformed", "{", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{
				compiledWire("PATCH", selected, "Set-CsTeamsNotificationAndFeedsPolicy", json.RawMessage(`{"Identity":"Tag:fixture-policy","Description":"SDK lab non-default updated description"}`), 200, tc.body),
			}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.TeamsNotificationAndFeedsPolicies.UpdateById(ctx, "Tag:fixture-policy", resource.UpdateRequest{Settings: resource.Settings{Description: policy.Set("SDK lab non-default updated description")}})
				if response == nil || response.StatusCode() != 200 || string(response.Bytes()) != tc.body {
					t.Fatal("update lost its HTTP response")
				}
				if tc.decodeError {
					if value != nil || !errors.Is(err, client.ErrDecode) {
						t.Fatal("malformed update response did not return a decode error")
					}
				} else if err != nil || value == nil || value.Description == nil || *value.Description != "SDK lab non-default updated description" {
					t.Fatal("update did not return the server policy")
				}
				return testutil.Observation{Response: response}
			}})
		})
	}
}

func TestUnitUpdateRequiresSettingsBeforeHTTP(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "empty-update", Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		force := true
		for _, request := range []resource.UpdateRequest{{}, {Controls: policy.Controls{Force: &force}}} {
			value, response, err := sdk.TeamsAdminAPI.TeamsNotificationAndFeedsPolicies.UpdateById(ctx, "Global", request)
			if value != nil || response != nil || !errors.Is(err, resource.ErrInput) {
				t.Fatal("empty update should fail before HTTP")
			}
		}
		return testutil.Observation{}
	}})
}
