package directoryuser_test

import (
	"context"
	"net/url"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	directoryuser "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/directory_user"
)

func TestUnitDirectoryListAndExplicitAggregation(t *testing.T) {
	t.Parallel()
	for _, all := range []bool{false, true} {
		path := "/beta/users?" + url.Values{"$select": {"id,displayName"}, "$filter": {"accountEnabled eq true"}, "$top": {"100"}}.Encode()
		next := auth.GraphAudience + "/beta/users?$skiptoken=next"
		steps := []testutil.Exchange{wire(auth.GraphAudience, path, 200, `{"value":[{"id":"`+userID+`","displayName":null,"future":false}],"@odata.nextLink":"`+next+`"}`)}
		if all {
			steps = append(steps, wire(auth.GraphAudience, "/beta/users?$skiptoken=next", 200, `{"value":[{"id":"`+otherID+`"}]}`))
		}
		runCase(t, testutil.Case{Name: "directory-pages", Steps: steps, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			options := directoryuser.ListOptions{Version: "beta", Select: []string{"id", "displayName"}, Filter: "accountEnabled eq true", Top: 100}
			if all {
				value, err := sdk.GraphAPI.DirectoryUsers.ListAll(ctx, options, client.PagingOptions{})
				if err == nil && len(value.Items) != 2 {
					t.Fatal("explicit traversal lost resources")
				}
				return testutil.Observation{Response: value.Response, Err: err}
			}
			value, response, err := sdk.GraphAPI.DirectoryUsers.List(ctx, options)
			if err == nil && (value == nil || len(value.Items) != 1 || value.NextLink != next || string(value.Items[0].RawFields["future"]) != "false") {
				t.Fatal("native directory page lost")
			}
			return testutil.Observation{Response: response, Err: err}
		}, Want: testutil.Expected{Status: 200}})
	}
}
