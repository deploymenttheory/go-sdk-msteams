package teamsappsetuppolicy_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_setup_policy"
	"github.com/go-resty/resty/v2"
)

// Supply an authenticated service and retain the original group assignment
// before writing. An empty HTTP acknowledgement can have a nil Policy; use
// PolicyAssignments.GetGroup and ListGroup to verify persisted configuration.
func ExampleService_AssignGroup() {
	grant := func(ctx context.Context, service *resource.Service, groupID, policyName string) (*resource.Policy, *resty.Response, error) {
		return service.AssignGroup(ctx, groupID, &policyName, 1)
	}
	_ = grant
}

func ExampleNewApp() { app := resource.NewApp("future-app-id"); _ = app }
func ExampleService_UpdateByIdentity() {
	var sdk *msteams.Client
	if sdk == nil {
		return
	}
	// Explicit read/edit/PATCH retains the read snapshot on submission failure.
	_, _, _ = sdk.TeamsAdminAPI.TeamsAppSetupPolicies.UpdateByIdentity(context.Background(), "Tag:Fixture", resource.UpdateRequest{ScalarSettings: resource.ScalarSettings{Description: policy.Set("")}, PinnedAppBarApps: resource.ChangePins([]*resource.PinnedApp{resource.NewPinnedApp("future-app-id", 9007199254740993)}, nil)})
}
func ExampleService_AssignUser() {
	var sdk *msteams.Client
	if sdk == nil {
		return
	}
	// Nil and empty policy names have distinct wire representations.
	_, _, _ = sdk.TeamsAdminAPI.TeamsAppSetupPolicies.AssignUser(context.Background(), "user@example.invalid", new("Fixture"))
}
