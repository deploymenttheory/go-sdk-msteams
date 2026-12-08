package team_test

import (
	"context"
	"fmt"
	"io"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
)

func ExampleSettings() {
	allowGiphy := false
	settings := team.Settings{FunSettings: &team.FunSettings{AllowGiphy: &allowGiphy}}
	fmt.Println(*settings.FunSettings.AllowGiphy, settings.MemberSettings == nil)
	// Output: false true
}

// Submission returns identifiers only. Read operation progress explicitly later.
func ExampleService_Create() {
	submit := func(ctx context.Context, sdk *msteams.Client, ownerID string) (*team.OperationReceipt, error) {
		receipt, _, err := sdk.GraphAPI.Teams.Create(ctx, team.CreateRequest{
			DisplayName: "SDK lab fixture", Members: []team.InitialMember{{UserID: ownerID, Owner: true}},
		})
		return receipt, err
	}
	_ = submit
}

func ExampleService_DeleteById() {
	deleteOwnedTeam := func(ctx context.Context, sdk *msteams.Client, ownedGroupID string) error {
		// Deletes the backing group and its associated resources. Establish
		// fixture ownership before invoking; a failed delete is not replayed.
		_, err := sdk.GraphAPI.Teams.DeleteById(ctx, ownedGroupID)
		return err
	}
	_ = deleteOwnedTeam
}

func ExampleService_UploadPicture() {
	upload := func(ctx context.Context, sdk *msteams.Client, groupID string, jpeg io.ReadCloser) error {
		// UploadPicture owns and closes jpeg, including validation failure.
		// Supply a valid JPEG; bytes are preserved without image conversion.
		_, err := sdk.GraphAPI.Teams.UploadPicture(ctx, groupID, jpeg)
		return err
	}
	_ = upload
}
