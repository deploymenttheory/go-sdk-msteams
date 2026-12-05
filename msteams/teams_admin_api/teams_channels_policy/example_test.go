package teamschannelspolicy_test

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_channels_policy"
	"github.com/go-resty/resty/v2"
)

func ExampleSettings() {
	input := resource.Settings{AllowPrivateChannelCreation: policy.Set(false), AllowCreatePrivateChannel: policy.Set("FutureMode"), Description: policy.Null[string]()}
	fmt.Println(input.AllowPrivateChannelCreation.IsSet(), input.AllowCreatePrivateChannel.IsSet(), input.Description.IsNull(), input.AllowSharedChannelCreation.IsSet())
	// Output: true true true false
}

// AssignToGroup returns the actual generated202/204 receipt. Neither Accepted
// nor an optional opaque operation ID proves persisted assignment or propagation.
func ExampleService_AssignToGroup() {
	assign := func(ctx context.Context, sdk *msteams.Client, groupID, name string) (*resource.GroupAssignment, *resty.Response, error) {
		rank := int32(1)
		return sdk.TeamsAdminAPI.TeamsChannelsPolicies.AssignToGroup(ctx, groupID, name, &rank)
	}
	_ = assign
}
