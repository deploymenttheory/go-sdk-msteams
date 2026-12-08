// Run from the repository root: go run ./examples/teams_admin_api/teams_app_permission_policy/UpdateById
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_permission_policy"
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

	id := "Tag:SDK-Manual-Example"
	// Selected lists replace the complete list; edit these values before running.
	request := resource.UpdateRequest{Settings: resource.Settings{Description: policy.Set("Manual SDK example"), DefaultCatalogAppsType: policy.Set("AllowedAppList"), DefaultCatalogApps: policy.Set([]*resource.CatalogApp{resource.NewCatalogApp("REPLACE_APP_ID")})}}
	result, _, callErr := sdk.TeamsAdminAPI.TeamsAppPermissionPolicies.UpdateById(ctx, id, request)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
