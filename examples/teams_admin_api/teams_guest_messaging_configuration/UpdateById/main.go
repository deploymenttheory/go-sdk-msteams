// Run from the repository root: go run ./examples/teams_admin_api/teams_guest_messaging_configuration/UpdateById
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_guest_messaging_configuration"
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
	id := "Global"
	request := resource.UpdateRequest{AllowUserEditMessage: new(false)}
	response, callErr := sdk.TeamsAdminAPI.TeamsGuestMessagingConfigurations.UpdateById(ctx, id, request)
	if response != nil {
		fmt.Printf("HTTP status: %d\n", response.StatusCode())
	}
	return callErr
}
