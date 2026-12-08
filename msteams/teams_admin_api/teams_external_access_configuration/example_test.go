package teamsexternalaccessconfiguration_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_external_access_configuration"
)

func ExampleService_GetById() {
	read := func(ctx context.Context, sdk *msteams.Client) (*resource.Configuration, error) {
		v, _, e := sdk.TeamsAdminAPI.TeamsExternalAccessConfigurations.GetById(ctx, "Global")
		return v, e
	}
	_ = read
}
func ExampleService_UpdateById() {
	update := func(ctx context.Context, sdk *msteams.Client) error {
		_, _, e := sdk.TeamsAdminAPI.TeamsExternalAccessConfigurations.UpdateById(ctx, "Global", resource.UpdateRequest{Fields: resource.Fields{BlockExternalUserAccess: policy.Null[bool]()}, BlockedUsers: policy.Strings()})
		return e
	}
	_ = update
}
