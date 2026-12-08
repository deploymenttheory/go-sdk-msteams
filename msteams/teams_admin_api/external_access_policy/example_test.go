package externalaccesspolicy_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/external_access_policy"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

func ExampleService_GetById() {
	read := func(ctx context.Context, sdk *msteams.Client) (*resource.Policy, error) {
		v, _, e := sdk.TeamsAdminAPI.ExternalAccessPolicies.GetById(ctx, "Global")
		return v, e
	}
	_ = read
}
func ExampleService_UpdateById() {
	update := func(ctx context.Context, sdk *msteams.Client) error {
		_, _, e := sdk.TeamsAdminAPI.ExternalAccessPolicies.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{Fields: resource.Fields{EnableFederationAccess: policy.Set(false)}}})
		return e
	}
	_ = update
}
