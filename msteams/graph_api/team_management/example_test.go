package teammanagement_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	management "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_management"
)

func ExampleService_Create() {
	create := func(ctx context.Context, sdk *msteams.Client) error {
		nickname := "manual-fixture"
		result, _, err := sdk.GraphAPI.TeamManagement.Create(ctx, management.CreateRequest{DisplayName: "Manual Fixture", MailNickname: &nickname, Owner: "REPLACE_OWNER_ID"})
		_ = result // The actual group remains available if teamification fails.
		return err
	}
	_ = create // Compiles without executing live API calls.
}
