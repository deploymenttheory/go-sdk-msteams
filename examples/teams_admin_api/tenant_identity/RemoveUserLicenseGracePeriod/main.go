// Run from the repository root: go run ./examples/teams_admin_api/tenant_identity/RemoveUserLicenseGracePeriod
// Licensing-impacting and irreversible; use only an intended test user/capability.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/tenant_identity"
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

	// This ends the user's license grace period immediately and cannot be undone.
	identity := "REPLACE_USER_ID_OR_UPN"
	action := "Remove"
	request := resource.GracePeriodRemoval{Action: &action, Capabilities: []string{"REPLACE_CAPABILITY"}}
	response, callErr := sdk.TeamsAdminAPI.TenantIdentity.RemoveUserLicenseGracePeriod(ctx, identity, request)
	if response != nil {
		fmt.Printf("HTTP status: %d\n", response.StatusCode())
	}
	return callErr
}
