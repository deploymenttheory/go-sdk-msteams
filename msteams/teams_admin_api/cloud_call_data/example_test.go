package cloudcalldata_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	cloud "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/cloud_call_data"
)

func ExampleService_List() {
	read := func(ctx context.Context, sdk *msteams.Client) ([]*cloud.Connection, error) {
		values, _, err := sdk.TeamsAdminAPI.CloudCallData.List(ctx)
		return values, err // Tokens are credentials; do not log them.
	}
	_ = read
}

func ExampleService_Create() {
	create := func(ctx context.Context, sdk *msteams.Client) ([]*cloud.Connection, error) {
		values, _, err := sdk.TeamsAdminAPI.CloudCallData.Create(ctx)
		return values, err // Retain the complete server result; do not replay the POST.
	}
	_ = create
}
