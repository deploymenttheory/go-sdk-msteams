package policyassignments_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
)

func ExampleService_CreateGroup() {
	use := func(ctx context.Context, sdk *msteams.Client, groupID string) error {
		service := sdk.TeamsAdminAPI.PolicyAssignments
		_, _, err := service.CreateGroup(ctx, groupID, "TeamsMeetingPolicy", resource.GroupSettings{PolicyName: policy.Set("LabMeetingPolicy"), Priority: policy.Set(int32(0))})
		if err != nil {
			return err
		}
		// Acceptance is independent of effective policy propagation.
		_, _, err = service.GetGroupById(ctx, groupID, "TeamsMeetingPolicy")
		if err != nil {
			return err
		}
		_, _, err = service.UpdateGroupById(ctx, groupID, "TeamsMeetingPolicy", resource.GroupSettings{Priority: policy.Set(int32(1))})
		if err != nil {
			return err
		}
		_, _, err = service.ListGroup(ctx, groupID)
		if err != nil {
			return err
		}
		_, _, err = service.DeleteGroupById(ctx, groupID, "TeamsMeetingPolicy")
		return err
	}
	_ = use // Compiling example; no tenant operation runs automatically.
}

func ExampleService_CreateBatch() {
	use := func(ctx context.Context, sdk *msteams.Client, users []string) error {
		service := sdk.TeamsAdminAPI.PolicyAssignments
		result, _, err := service.CreateBatch(ctx, resource.BatchCreateRequest{Identities: users, PolicyType: policy.Set("TeamsMeetingPolicy"), PolicyName: policy.Set("LabMeetingPolicy"), OperationName: "Lab assignment"})
		if err != nil {
			return err
		}
		if result.OperationID != nil && *result.OperationID != "" {
			status, _, err := service.GetBatchById(ctx, *result.OperationID)
			if err != nil {
				return err
			}
			_ = status.UserState // Inspect each user; one snapshot is not a wait.
		}
		return nil
	}
	_ = use
}

func ExampleService_ListOCEBatchStatusesAllRegions() {
	use := func(ctx context.Context, sdk *msteams.Client, targetTenant string) error {
		result, _, err := sdk.TeamsAdminAPI.PolicyAssignments.ListOCEBatchStatusesAllRegions(ctx, resource.OCEContext{TenantID: targetTenant})
		// A failing region does not erase successful results from other regions.
		for _, status := range result {
			_ = status.Region
			_ = status.UserState
		}
		return err
	}
	_ = use // Explicit read only; no OCE actions or eligibility changes.
}
