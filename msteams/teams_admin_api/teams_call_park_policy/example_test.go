package teamscallparkpolicy_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_call_park_policy"
	"github.com/go-resty/resty/v2"
)

// Supply an authenticated service and record the original assignment first.
// Accepted distinguishes HTTP202 from an empty HTTP204; neither replaces
// independent PolicyAssignments.GetGroup/ListGroup read-back and restoration.
func ExampleService_AssignToGroup() {
	grant := func(ctx context.Context, service *resource.Service, groupID, policyName string) (*resource.GroupAssignment, *resty.Response, error) {
		rank := int32(1)
		return service.AssignToGroup(ctx, groupID, policyName, &rank)
	}
	_ = grant
}

func ExampleService_Create() {
	var sdk *msteams.Client
	if sdk == nil {
		return
	}
	_, _, _ = sdk.TeamsAdminAPI.TeamsCallParkPolicies.Create(context.Background(), resource.CreateRequest{Identity: "Tag:Fixture", Settings: resource.Settings{Description: new(""), AllowCallPark: new(false), ParkTimeoutSeconds: new(int64(120)), PickupRangeStart: new(int64(100)), PickupRangeEnd: new(int64(199))}})
}
func ExampleService_UpdateById() {
	var sdk *msteams.Client
	if sdk == nil {
		return
	}
	// Bound zero stays present; omitted fields do not acquire defaults.
	_, _ = sdk.TeamsAdminAPI.TeamsCallParkPolicies.UpdateById(context.Background(), "Global", resource.Settings{ParkTimeoutSeconds: new(int64(0))})
}
