package teamsremotelogcollectiondevice_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

const (
	origin = "https://api.interfaces.records.teams.microsoft.com"

	collection = "/Skype.Policy/configurations/TeamsRemoteLogCollectionDevice"
	probe      = "00000000-0000-4000-8000-000000000001"
	probeUser  = "00000000-0000-4000-8000-000000000002"
	selected   = collection + "/configuration/Global/" + probe
	expiry     = "2026-11-26T00:00:00Z"
	getCmd     = "Get-CsTeamsRemoteLogCollectionDevice"
	newCmd     = "New-CsTeamsRemoteLogCollectionDevice"
	setCmd     = "Set-CsTeamsRemoteLogCollectionDevice"
	removeCmd  = "Remove-CsTeamsRemoteLogCollectionDevice"
)

func wire(method, path, command string, body json.RawMessage, status int, reply []byte) testutil.Exchange {
	h := http.Header{}
	h.Set("MPACmdlet", "true")
	h.Set("X-MS-CmdletName", command)
	h[http.CanonicalHeaderKey("X-MS-Target-Uri")] = nil
	if body != nil {
		h.Set("Content-Type", "application/json; charset=utf-8")
	}
	contentType := "application/json; charset=utf-8"
	if status >= 400 {
		contentType = "text/plain; charset=utf-8"
	}
	return testutil.Exchange{Request: testutil.WireRequest{Method: method, URL: origin + path, Audience: auth.TeamsAdminAudience, Headers: h, JSON: body},
		Reply: testutil.Reply{Status: status, Headers: http.Header{"Content-Type": {contentType}}, Body: reply}}
}

func run(t *testing.T, c testutil.Case) {
	t.Helper()

	result, err := testutil.Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Passed() {
		t.Fatalf("remote log collection device contract %s differed: %+v", c.Name, result.Differences())
	}
}

func TestUnitDeviceListFilterMatchesIdentityLocally(t *testing.T) {
	t.Parallel()
	reply := []byte(`[{"Identity":"Global/` + probe + `","Id":"` + probe + `"},{"Identity":"Global/` + probeUser + `","Id":"` + probeUser + `"}]`)
	run(t, testutil.Case{Name: "filter",
		Steps: []testutil.Exchange{wire("GET", collection, getCmd, nil, 200, reply)}, Want: testutil.Expected{Status: 200, Body: reply},
		Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			values, response, err := sdk.TeamsAdminAPI.TeamsRemoteLogCollectionDevices.ListFiltered(ctx, "*-000000000001")
			if err != nil || len(values) != 1 || *values[0].ID != probe {
				t.Fatal("local filter result differs")
			}
			return testutil.Observation{Response: response, Err: err}
		}})
}
