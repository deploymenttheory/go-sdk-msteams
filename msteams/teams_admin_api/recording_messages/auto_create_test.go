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
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/recording_messages"
)

func TestUnitRecordingDirectCreatePreservesResponse(t *testing.T) {
	t.Parallel()
	for _, status := range []int{200, 204, 403, 429, 503} {
		for _, malformed := range []bool{false, true} {
			if malformed && status != 200 {
				continue
			}
			reply := ""
			if status == 200 {
				reply = `{"Identity":"Global/` + relative + `","Id":"` + relative + `","Description":"returned"}`
			}
			if malformed {
				reply = "not-json"
			}
			steps := []testutil.Exchange{wire("POST", collection, "New-CsTeamsRecordingAndTranscriptionCustomMessage", json.RawMessage(`{"Identity":"Global/`+relative+`","Id":"`+relative+`"}`), status, reply)}
			if status == 204 {
				steps = append(steps, wire("GET", collection, "Get-CsTeamsRecordingAndTranscriptionCustomMessage", nil, 200, "["+authoredRecordingMessage+"]"),
					wire("GET", item, "Get-CsTeamsRecordingAndTranscriptionCustomMessage", nil, 200, authoredRecordingMessage))
			}
			run(t, testutil.Case{Name: fmt.Sprintf("create-%d-%t", status, malformed), Steps: steps, Want: testutil.Expected{Status: status}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.RecordingMessages.Create(ctx, "Global/"+relative, resource.CreateRequest{})
				if response == nil || response.StatusCode() != status {
					return testutil.Observation{Err: errors.New("response lost")}
				}
				if (status == 200 || status == 204) && !malformed {
					if err != nil || value == nil || value.Identity == nil || *value.Identity != "Global/"+relative {
						return testutil.Observation{Err: errors.New("typed resource lost")}
					}
				} else {
					if value != nil {
						return testutil.Observation{Err: errors.New("resource fabricated")}
					}
					if malformed && !errors.Is(err, client.ErrDecode) || status >= 400 && err == nil {
						return testutil.Observation{Err: errors.New("error contract changed")}
					}
				}
				return testutil.Observation{Response: response}
			}})
		}
	}
}
