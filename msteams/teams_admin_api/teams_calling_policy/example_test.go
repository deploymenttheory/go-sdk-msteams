package teamscallingpolicy_test

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_calling_policy"
	"github.com/go-resty/resty/v2"
)

// Supply an authenticated service and journal the original direct assignment
// before granting. The returned policy may be nil for an empty acknowledgement;
// retain the HTTP receipt and confirm state with PolicyAssignments.GetUser.
func ExampleService_AssignUser() {
	grant := func(ctx context.Context, service *resource.Service, userID, policyName string) (*resource.Policy, *resty.Response, error) {
		return service.AssignUser(ctx, userID, &policyName)
	}
	_ = grant
}

// Nil sends an explicit null policy name. Use this restoration only when the
// original direct assignment was independently verified empty and the current
// direct assignment is still the policy owned by this workflow.
func ExampleService_AssignUser_clear() {
	clearOwned := func(ctx context.Context, service *resource.Service, userID string) (*resource.Policy, *resty.Response, error) {
		return service.AssignUser(ctx, userID, nil)
	}
	_ = clearOwned
}

// The explicit rank is part of the native compiled request. Snapshot the group
// assignment before writing and independently read it back before restoration.
func ExampleService_AssignGroup() {
	grant := func(ctx context.Context, service *resource.Service, groupID, policyName string) (*resource.Policy, *resty.Response, error) {
		return service.AssignGroup(ctx, groupID, &policyName, 1)
	}
	_ = grant
}

func ExampleSettings() {
	input := resource.Settings{AllowPrivateCalling: policy.Set(false), CallingSpendUserLimit: policy.Set(int64(0)), CallRecordingExpirationDays: policy.Set(int64(120)), Description: policy.Null[string]()}
	fmt.Println(input.AllowPrivateCalling.IsSet(), input.Description.IsNull(), input.Copilot.IsSet())
	// Output: true true false
}
