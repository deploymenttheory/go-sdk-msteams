package privacyconfiguration_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/privacy_configuration"
)

func ExampleService_UpdateById() {

	var sdk *msteams.Client
	if sdk == nil {
		return
	}
	_, _, _ = sdk.TeamsAdminAPI.PrivacyConfigurations.UpdateById(context.Background(), "Global", resource.UpdateRequest{Settings: resource.Settings{EnablePrivacyMode: policy.Set(false), PublishLocationDataDefault: policy.Null[bool]()}})
}

func ExampleService_UpdateById_direct() {
	var sdk *msteams.Client
	if sdk == nil {
		return
	}

	result, _, err := sdk.TeamsAdminAPI.PrivacyConfigurations.UpdateById(context.Background(), "Global", resource.UpdateRequest{Settings: resource.Settings{AutoInitiateContacts: policy.Set(false)}})
	_, _ = result, err
}
