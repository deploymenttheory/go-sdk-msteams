package applicationmeetingconfiguration_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	configuration "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/application_meeting_configuration"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

func ExampleService_UpdateById_global() {
	update := func(ctx context.Context, sdk *msteams.Client, appIDs []string) error {
		_, err := sdk.TeamsAdminAPI.ApplicationMeetingConfigurations.UpdateById(ctx, "Global", configuration.UpdateRequest{AppIDs: policy.Strings(appIDs...)})
		return err
	}
	_ = update
}

func ExampleService_GetById() {
	read := func(ctx context.Context, sdk *msteams.Client) (*configuration.Configuration, error) {
		value, _, err := sdk.TeamsAdminAPI.ApplicationMeetingConfigurations.GetById(ctx, "Global")
		return value, err
	}
	_ = read
}
