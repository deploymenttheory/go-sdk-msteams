package teamsrecordingrolloutpolicy_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_recording_roll_out_policy"
)

func TestUnitUpdateReturnsServerResourceAndRetainsDecodeResponse(t *testing.T) {
	t.Parallel()
	// Synthetic responses cover server resource/decode behavior, not live persistence.
	for _, reply := range []string{`{"Identity":"Tag:server-identity","MeetingRecordingOwnership":"","FutureField":{"enabled":false}}`, `{"Identity":`} {
		want := testutil.Expected{Status: 200, Body: []byte(reply)}
		malformed := reply == `{"Identity":`
		if malformed {
			want.Error = client.ErrDecode
		} else {
			want.JSON = json.RawMessage(reply)
		}
		step := compiledWire("PATCH", collection+"/configuration/Tag%3Afixture-policy", "Set-CsTeamsRecordingRollOutPolicy", json.RawMessage(`{"Identity":"Tag:fixture-policy","MeetingRecordingOwnership":""}`), 200, reply)
		step.Reply.Headers.Set("Content-Type", "application/json")
		run(t, testutil.Case{Name: "single-patch", Steps: []testutil.Exchange{step}, Want: want, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			value, response, err := sdk.TeamsAdminAPI.TeamsRecordingRollOutPolicies.UpdateById(ctx, "Tag:fixture-policy", resource.UpdateRequest{Settings: resource.Settings{MeetingRecordingOwnership: policy.Set("")}})
			if malformed && value != nil {
				t.Fatal("decode failure returned a fabricated resource")
			}
			if !malformed && (value == nil || value.Identity == nil || *value.Identity != "Tag:server-identity" || value.RawFields["FutureField"] == nil) {
				t.Fatal("PATCH did not return the server resource")
			}
			return testutil.Observation{Value: value, Response: response, Err: err}
		}})
	}
}
