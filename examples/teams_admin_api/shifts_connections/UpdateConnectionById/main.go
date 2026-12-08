// Run from the repository root: go run ./examples/teams_admin_api/shifts_connections/UpdateConnectionById
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/shifts_connections"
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
	result, response, callErr := sdk.TeamsAdminAPI.ShiftsConnections.UpdateConnectionById(ctx, "REPLACE_RESOURCE_ID", resource.ConnectionUpdate{Name: new("Manual SDK workforce connection"), IfMatch: new("REPLACE_ETAG")})
	if response != nil {
		fmt.Println(response.Status())
	}
	if result != nil && result.ID != nil {
		fmt.Println(*result.ID)
	}
	return callErr
}
