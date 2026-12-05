package cloudcalldata_test

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
)

func TestUnitCloudCallDataCreateDoesNotTreatDiscoveryAsAcceptance(t *testing.T) {
	t.Parallel()
	// This deliberately incomplete discovery response is synthetic. It exercises
	// routing failure before any CloudCallDataConnection POST can be sent.
	missingEndpoint, err := os.ReadFile("testdata/discovery_missing_endpoint.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		status int
		body   []byte
		want   error
	}{
		{name: "missing-endpoint", status: 200, body: missingEndpoint, want: configapi.ErrDiscovery},
		{name: "malformed-json", status: 200, body: []byte(`{"Endpoints":`), want: client.ErrDecode},
		{name: "denied-discovery", status: 403, body: []byte(`{"code":"Forbidden"}`), want: auth.ErrForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{{
				Request: testutil.WireRequest{Method: http.MethodGet, URL: configOrigin + "/Teams.Tenant/serviceDiscovery", Audience: auth.TeamsAdminAudience},
				Reply:   testutil.Reply{Status: tc.status, Headers: http.Header{"Content-Type": {"application/json"}}, Body: tc.body},
			}}, Want: testutil.Expected{Status: tc.status, Body: tc.body, Error: tc.want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				result, response, err := sdk.TeamsAdminAPI.CloudCallData.CreateWithResult(ctx)
				if result == nil || !result.CreateInvoked || result.HTTPAccepted || result.Returned != nil || response == nil || result.Response != response || response.Request == nil || response.Request.Method != http.MethodGet {
					t.Fatal("pre-create discovery outcome was mislabeled as an accepted mutation or its receipt was lost")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
		})
	}
}
