package teamstenantabuseconfiguration_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_tenant_abuse_configuration"
)

func ExampleService_GetById() {
	read := func(ctx context.Context, sdk *msteams.Client) (*resource.Configuration, error) {
		v, _, e := sdk.TeamsAdminAPI.TeamsTenantAbuseConfigurations.GetById(ctx, "Global")
		return v, e
	}
	_ = read
}
