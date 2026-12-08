// Run from the repository root: go run ./examples/teams_admin_api/custom_app_settings/Update
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/custom_app_settings"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	authConfig, err := msteams.LoadAuthConfigFromFile("examples/config.local.json")
	if err != nil {
		return err
	}
	sdk, err := msteams.NewClient(authConfig)
	if err != nil {
		return err
	}
	defer func() { _ = sdk.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	enabled := false
	// PUT replaces the supplied settings document; edit all fields you intend to retain.
	response, callErr := sdk.TeamsAdminAPI.CustomAppSettings.Update(ctx, resource.UpdateRequest{IsSideloadedAppsInteractionEnabled: &enabled, AppSettingsList: []resource.AppSettingUpdate{}})
	if response != nil {
		fmt.Println("HTTP", response.StatusCode())
	}
	return callErr
}
