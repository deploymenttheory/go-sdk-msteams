package appinstallation_test

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	ai "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/app_installation"
)

func TestUnitCreateReadsBackOnlyAnEmptySuccess(t *testing.T) {
	t.Parallel()
	base := "https://graph.microsoft.com/v1.0/teams/owned-team/installedApps"
	for _, tc := range []struct {
		name, body string
		want       error
	}{{"resource", item, nil}, {"empty", "", nil}, {"malformed", "{", client.ErrDecode}} {
		t.Run(tc.name, func(t *testing.T) {
			steps := []testutil.Exchange{exchange("POST", base, `{"teamsApp@odata.bind":"https://graph.microsoft.com/v1.0/appCatalogs/teamsApps/`+catalogID+`"}`, 201, tc.body)}
			if tc.name == "empty" {
				steps = append(steps, exchange("GET", base+query(catalogID), "", 200, `{"value":[`+item+`]}`),
					exchange("GET", base+"/"+installedID+query(""), "", 200, item))
			}
			run(t, testutil.Case{Name: tc.name, Steps: steps, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.GraphAPI.AppInstallations.Create(ctx, ai.Target{TeamID: "owned-team"}, ai.CreateRequest{CatalogID: catalogID})
				if tc.name != "malformed" && (value == nil || value.ID != installedID || string(value.RawFields["future"]) != "false") {
					t.Fatal("native installation resource lost")
				}
				if tc.name == "malformed" && value != nil {
					t.Fatal("installation invented for empty or malformed response")
				}
				return testutil.Observation{Response: response, Err: err}
			}, Want: testutil.Expected{Status: 201, Error: tc.want}})
		})
	}
}

func TestUnitListDoesNotFollowNextLink(t *testing.T) {
	t.Parallel()
	base := "https://graph.microsoft.com/v1.0/teams/owned-team/installedApps"
	next := base + "?$skiptoken=next"
	run(t, testutil.Case{Name: "one-page", Steps: []testutil.Exchange{exchange("GET", base+query(""), "", 200, `{"value":[`+item+`],"@odata.nextLink":"`+next+`"}`)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		value, response, err := sdk.GraphAPI.AppInstallations.List(ctx, ai.Target{TeamID: "owned-team"}, ai.ListOptions{})
		if err == nil && (value == nil || len(value.Items) != 1 || value.NextLink != next) {
			t.Fatal("native page data lost")
		}
		return testutil.Observation{Response: response, Err: err}
	}, Want: testutil.Expected{Status: 200}})
}
