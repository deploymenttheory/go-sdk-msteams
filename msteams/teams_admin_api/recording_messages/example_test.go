package recordingmessages_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/recording_messages"
)

func ExampleNewLocalization() {
	localization, _ := resource.NewLocalization(resource.LocalizationInput{Language: "en-US", InitiatorImplicit: new("Recording is starting.")})
	_ = localization
}
func ExampleService_Create() {
	var sdk *msteams.Client
	if sdk == nil {
		return
	}
	localization, _ := resource.NewLocalization(resource.LocalizationInput{Language: "en-US", InitiatorImplicit: new("Recording is starting.")})

	result, _, err := sdk.TeamsAdminAPI.RecordingMessages.Create(context.Background(), "Global/00000000-0000-4000-8000-000000000031", resource.CreateRequest{Settings: resource.Settings{Localizations: policy.Set([]*resource.Localization{localization})}})
	_, _ = result, err
}
func ExampleService_UpdateById() {
	var sdk *msteams.Client
	if sdk == nil {
		return
	}
	localization, _ := resource.NewLocalization(resource.LocalizationInput{Language: "en-US", InitiatorImplicit: new("Recording is starting.")})

	_, _, _ = sdk.TeamsAdminAPI.RecordingMessages.UpdateById(context.Background(), "Global/"+"00000000-0000-4000-8000-000000000031", resource.UpdateRequest{Settings: resource.Settings{Localizations: policy.Set([]*resource.Localization{localization})}})
}
