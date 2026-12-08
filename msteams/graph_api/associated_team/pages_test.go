package associatedteam_test

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

func TestUnitAssociatedListsReadOnePage(t *testing.T) {
	t.Parallel()
	for _, current := range []bool{false, true} {
		path := "/beta/users/" + userID + "/teamwork/associatedTeams"
		if current {
			path = "/beta/me/teamwork/associatedTeams"
		}
		next := auth.GraphAudience + path + "?$skiptoken=next"
		run(t, testutil.Case{Name: path, Mode: auth.Delegated, Steps: []testutil.Exchange{wire(path, `{"value":[{"id":"team"}],"@odata.nextLink":"`+next+`"}`)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			if current {
				value, response, err := sdk.GraphAPI.AssociatedTeams.ListMine(ctx, client.PagingOptions{})
				if err == nil && (value == nil || len(value.Items) != 1 || value.NextLink != next) {
					t.Fatal("current-user page lost")
				}
				return testutil.Observation{Response: response, Err: err}
			}
			value, response, err := sdk.GraphAPI.AssociatedTeams.ListForUser(ctx, userID, client.PagingOptions{})
			if err == nil && (value == nil || len(value.Items) != 1 || value.NextLink != next) {
				t.Fatal("explicit-user page lost")
			}
			return testutil.Observation{Response: response, Err: err}
		}, Want: testutil.Expected{Status: 200}})
	}
}
