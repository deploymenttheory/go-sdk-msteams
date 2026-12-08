package teamsmeetingtemplatepermissionpolicy_test

import (
	"context"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_meeting_template_permission_policy"
)

func TestUnitHiddenTemplateRequestValidationPrecedesHTTP(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "hidden-template-validation", Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		service := sdk.TeamsAdminAPI.TeamsMeetingTemplatePermissionPolicies
		_, r, e := service.UpdateById(ctx, "fixture-policy", resource.UpdateRequest{Settings: resource.Settings{HiddenMeetingTemplates: policy.Null[[]*resource.HiddenTemplate]()}})
		if !errors.Is(e, resource.ErrInput) {
			t.Fatal("source DTO accepted a null array setting")
		}
		return testutil.Observation{Response: r}
	}})
}
