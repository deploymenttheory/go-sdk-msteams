package teamsupgradeconfiguration_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_upgrade_configuration"
)

const collection = "/Skype.Policy/configurations/TeamsUpgradeConfiguration"
const selected = collection + "/configuration/Global"
const set = "Set-CsTeamsUpgradeConfiguration"

func TestUnitAllSettingsPreserveNullFalseOpaqueAndForce(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{`{"DownloadTeams":false,"BlockLegacyAuthorization":false,"SfBMeetingJoinUx":"future-value"}`, `{"DownloadTeams":null,"BlockLegacyAuthorization":null,"SfBMeetingJoinUx":null}`, `{"SfBMeetingJoinUx":""}`} {
		var settings resource.Settings
		var body map[string]any
		if json.Unmarshal([]byte(raw), &settings) != nil || json.Unmarshal([]byte(raw), &body) != nil {
			t.Fatal("invalid source vector")
		}
		body["Identity"] = "Global"
		body["Force"] = "False"
		encoded, e := json.Marshal(body)
		if e != nil {
			t.Fatal(e)
		}
		run(t, testutil.Case{Name: "source-bindings", Steps: []testutil.Exchange{compiledWire("PATCH", selected, set, encoded, 503, "")}, Want: testutil.Expected{APIError: &client.APIError{Backend: client.TeamsAdmin, StatusCode: 503}}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			_, r, e := sdk.TeamsAdminAPI.TeamsUpgradeConfigurations.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: settings, Controls: policy.Controls{Force: new(false)}})
			return testutil.Observation{Response: r, Err: e}
		}})
	}
}
