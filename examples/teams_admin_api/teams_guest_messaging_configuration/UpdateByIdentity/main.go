// Run from the repository root: go run ./examples/teams_admin_api/teams_guest_messaging_configuration/UpdateByIdentity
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

	identity := "Global"
	allowMemes := false // Record the original value before changing this tenant-wide setting.
	request := resource.UpdateRequest{AllowMemes: &allowMemes}

	_, err = sdk.TeamsAdminAPI.TeamsGuestMessagingConfigurations.UpdateByIdentity(ctx, identity, request)
	if err != nil {
		return err
	}
	fmt.Println("UpdateByIdentity accepted; use GetByIdentity to verify, then restore the original value.")
	return nil
}
