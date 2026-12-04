package onlinevoicemailpolicy_test

import (
	"context"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/online_voicemail_policy"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

func ExampleService_Create() {
	create := func(ctx context.Context, sdk *msteams.Client, identity string) error {
		length, err := resource.TimeSpanFromDuration(90 * time.Second)
		if err != nil {
			return err
		}
		_, _, err = sdk.TeamsAdminAPI.OnlineVoicemailPolicies.Create(ctx, resource.CreateRequest{Identity: identity, Settings: resource.Settings{MaximumRecordingLength: policy.Set(length), EnableTranscription: policy.Set(false)}})
		return err
	}
	_ = create
}

func ExampleService_UpdateByIdentity() {
	update := func(ctx context.Context, sdk *msteams.Client, identity string) error {
		_, _, err := sdk.TeamsAdminAPI.OnlineVoicemailPolicies.UpdateByIdentity(ctx, identity, resource.UpdateRequest{Settings: resource.Settings{MaximumRecordingLength: policy.Null[resource.TimeSpan]()}})
		return err
	}
	_ = update
}

func ExampleService_AssignGroup() {
	assign := func(ctx context.Context, sdk *msteams.Client, groupID, name string) (*resource.AssignmentResult, error) {
		rank := int32(1)
		result, _, err := sdk.TeamsAdminAPI.OnlineVoicemailPolicies.AssignGroup(ctx, groupID, policy.Set(name), &rank)

		return result, err
	}
	_ = assign
}

// An accepted group submission does not establish persisted configuration or
// member propagation. Only inspect an actual returned operation ID; keep status
// strings open and independently read the group assignment before restoration.
func ExampleService_GetAssignmentOperation() {
	inspect := func(ctx context.Context, sdk *msteams.Client, submission *resource.AssignmentResult) (*resource.AssignmentStatus, error) {
		if submission == nil || submission.OperationID == nil || *submission.OperationID == "" {
			return nil, nil
		}
		status, _, err := sdk.TeamsAdminAPI.OnlineVoicemailPolicies.GetAssignmentOperation(ctx, *submission.OperationID)
		return status, err
	}
	_ = inspect
}
