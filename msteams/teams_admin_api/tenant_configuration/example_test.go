package tenantconfiguration_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	config "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/tenant_configuration"
)

// This compiles a caller-owned workflow without contacting a tenant in go test.
func ExampleService_GetById() {
	read := func(ctx context.Context, sdk *msteams.Client) (*config.Configuration, error) {
		value, _, err := sdk.TeamsAdminAPI.TenantConfigurations.GetById(ctx, "Global")
		return value, err
	}
	_ = read
}

// The caller must explicitly authorize a tenant-wide setting change. The
// closure is not invoked during go test; HTTP acceptance is not persistence.
