package teamsapppermissionpolicy_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_permission_policy"
)

func ExampleNewCatalogApp() { app := resource.NewCatalogApp("future-catalog-id"); _ = app }
func ExampleService_UpdateById() {
	var sdk *msteams.Client
	if sdk == nil {
		return
	}
	// Supply a complete replacement for the selected list.
	_, _, _ = sdk.TeamsAdminAPI.TeamsAppPermissionPolicies.UpdateById(context.Background(), "Tag:Fixture", resource.UpdateRequest{Settings: resource.Settings{Description: policy.Set(""), DefaultCatalogApps: policy.Set([]*resource.CatalogApp{resource.NewCatalogApp("future-catalog-id")})}})
}
func ExampleService_AssignUser() {
	var sdk *msteams.Client
	if sdk == nil {
		return
	}
	// Nil and empty policy names have distinct wire representations.
	_, _, _ = sdk.TeamsAdminAPI.TeamsAppPermissionPolicies.AssignUser(context.Background(), "user@example.invalid", new("Fixture"))
}
