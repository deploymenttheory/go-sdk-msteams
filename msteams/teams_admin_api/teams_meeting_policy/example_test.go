package teamsmeetingpolicy_test

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_meeting_policy"
	"github.com/go-resty/resty/v2"
)

// Supply an authenticated service and snapshot the original group assignment.
// Inspect the initiating receipt separately from persisted configuration:
// HTTP202 acceptance is distinct from a valid empty HTTP204 acknowledgement.
func ExampleService_AssignToGroup() {
	grant := func(ctx context.Context, service *resource.Service, groupID, policyName string) (*resource.GroupAssignment, *resty.Response, error) {
		rank := int32(1)
		return service.AssignToGroup(ctx, groupID, policyName, &rank)
	}
	_ = grant
}

func ExampleSettings() {
	input := resource.Settings{AllowIPVideo: policy.Set(false), Description: policy.Null[string]()}
	fmt.Println(input.AllowIPVideo.IsSet(), input.Description.IsNull())
	// Output: true true
}
