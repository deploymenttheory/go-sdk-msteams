// Run from the repository root: go run ./examples/teams_admin_api/teams_messaging_policy/AssignTenantDefault
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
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

	policyName := "SDK-Manual-Example" // Changes the tenant-wide default.

	_, err = sdk.TeamsAdminAPI.TeamsMessagingPolicies.AssignTenantDefault(ctx, policyName, false)
	if err != nil {
		return err
	}
	fmt.Println("AssignTenantDefault completed; read back the resource to verify the change.")
	return nil
}
