package teamusermanagement_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	management "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_user_management"
	"github.com/go-resty/resty/v2"
)

// This example is compile-only. Membership can have succeeded before ownership fails.
func ExampleService_Add() {
	ensureOwner := func(ctx context.Context, sdk *msteams.Client, groupID, userID string) (management.ChangeResult, *resty.Response, error) {
		return sdk.GraphAPI.TeamUserManagement.Add(ctx, groupID, userID, management.ChangeOptions{Role: management.Owner})
	}
	_ = ensureOwner
}

// demoteOwner removes only the owner reference and leaves membership intact.
func ExampleService_Remove() {
	demoteOwner := func(ctx context.Context, sdk *msteams.Client, groupID, userID string) (management.ChangeResult, *resty.Response, error) {
		return sdk.GraphAPI.TeamUserManagement.Remove(ctx, groupID, userID, management.ChangeOptions{Role: management.Owner})
	}
	_ = demoteOwner
}
