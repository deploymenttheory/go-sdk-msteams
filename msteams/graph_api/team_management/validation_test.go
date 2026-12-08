package teammanagement_test

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/group"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
	management "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_management"
)

func TestUnitManagementInvalidCreationDoesNotAcquireCredentials(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"name", "alias", "description", "classification", "template", "class-visibility", "visibility"} {
		runCase(t, testutil.Case{Name: name, Want: testutil.Expected{Error: client.ErrRequest}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			input := creationRequest()
			empty := ""
			visibility := group.Visibility("unknown")
			switch name {
			case "name":
				input.DisplayName = " "
			case "alias":
				input.MailNickname = &empty
			case "description":
				input.Description = &empty
			case "classification":
				input.Classification = &empty
			case "template":
				input.Template = "unknown"
			case "class-visibility":
				input.Template = management.EducationClass
				visibility = group.Private
				input.Visibility = &visibility
			case "visibility":
				input.Visibility = &visibility
			}
			_, response, err := sdk.GraphAPI.TeamManagement.Create(ctx, input)
			return testutil.Observation{Response: response, Err: err}
		}})
	}
}

func TestUnitManagementCancellationAndInvalidArchiveOptionAreLocal(t *testing.T) {
	t.Parallel()
	runCase(t, testutil.Case{Name: "cancelled", Want: testutil.Expected{Error: context.Canceled}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		_, response, err := sdk.GraphAPI.TeamManagement.GetById(cancelled, groupID)
		return testutil.Observation{Response: response, Err: err}
	}})
	runCase(t, testutil.Case{Name: "invalid-unarchive-option", Want: testutil.Expected{Error: management.ErrUnarchiveOption}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		enabled := false
		_, response, err := sdk.GraphAPI.TeamManagement.SetArchivedState(ctx, groupID, false, team.ArchiveOptions{ShouldSetSpoSiteReadOnlyForMembers: &enabled})
		return testutil.Observation{Response: response, Err: err}
	}})
}
