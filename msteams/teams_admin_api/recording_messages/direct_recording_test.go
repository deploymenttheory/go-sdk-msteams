package recordingmessages_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/recording_messages"
)

// Each case expects exactly one PATCH, including rejection and decode failure.
func TestUnitRecordingDirectUpdatePreservesResponse(t *testing.T) {
	t.Parallel()
	for _, status := range []int{200, 204, 403, 429, 503} {
		for _, malformed := range []bool{false, true} {
			if malformed && status != 200 {
				continue
			}
			reply := ""
			if status == 200 {
				raw, _ := json.Marshal(map[string]any{"Identity": "Global/" + relative, "Future": false})
				reply = string(raw)
			}
			if malformed {
				reply = "not-json"
			}
			run(t, testutil.Case{Name: fmt.Sprintf("update-%d-%t", status, malformed), Steps: []testutil.Exchange{wire("PATCH", item, "Set-CsTeamsRecordingAndTranscriptionCustomMessage", json.RawMessage(`{"Identity":"Global/`+relative+`","Description":null}`), status, reply)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.RecordingMessages.UpdateById(ctx, "Global/"+relative, resource.UpdateRequest{Settings: resource.Settings{Description: policy.Null[string]()}})
				if response == nil || response.StatusCode() != status {
					return testutil.Observation{Err: errors.New("response lost")}
				}
				if status == 200 && !malformed {
					if err != nil || value == nil || value.Identity == nil || *value.Identity != "Global/"+relative || string(value.RawFields["Future"]) != "false" {
						return testutil.Observation{Err: errors.New("actual typed response lost")}
					}
				} else {
					if value != nil {
						return testutil.Observation{Err: errors.New("resource fabricated")}
					}
					if malformed && !errors.Is(err, client.ErrDecode) || status >= 400 && err == nil || status == 204 && err != nil {
						return testutil.Observation{Err: errors.New("error contract changed")}
					}
				}
				return testutil.Observation{Response: response}
			}})
		}
	}
}
