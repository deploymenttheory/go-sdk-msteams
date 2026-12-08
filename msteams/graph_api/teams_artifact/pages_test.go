package teamsartifact_test

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	ta "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/teams_artifact"
)

func TestUnitDirectChildrenNeverDescendIntoFolders(t *testing.T) {
	t.Parallel()
	for _, all := range []bool{false, true} {
		path := children("drives/"+drive, "root")
		next := path + "?$skiptoken=next"
		steps := []testutil.Exchange{get(path, 200, `{"value":[`+folder("child-folder", "Child")+`],"@odata.nextLink":"`+next+`"}`)}
		if all {
			steps = append(steps, get(next, 200, `{"value":[{"id":"second"}]}`))
		}
		run(t, testutil.Case{Name: "direct-children", Steps: steps, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			target := ta.DriveTarget{DriveID: drive}
			if all {
				value, err := sdk.GraphAPI.TeamsArtifacts.ListChildrenAll(ctx, target, "root", client.PagingOptions{})
				if err == nil && len(value.Items) != 2 {
					t.Fatal("explicit continuation not collected")
				}
				return testutil.Observation{Response: value.Response, Err: err}
			}
			value, response, err := sdk.GraphAPI.TeamsArtifacts.ListChildren(ctx, target, "root")
			if err == nil && (value == nil || len(value.Items) != 1 || value.NextLink != next) {
				t.Fatal("one page lost")
			}
			return testutil.Observation{Response: response, Err: err}
		}, Want: testutil.Expected{Status: 200}})
	}
}
