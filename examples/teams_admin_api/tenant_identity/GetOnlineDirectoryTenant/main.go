// Run from the repository root: go run ./examples/teams_admin_api/tenant_identity/GetOnlineDirectoryTenant
// Deprecated: demonstrates the SDK's local error, not a remote tenant read.
package main

import (
	"context"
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

	// This deprecated method always returns its local deprecation error, without HTTP I/O.
	return sdk.TeamsAdminAPI.TenantIdentity.GetOnlineDirectoryTenant(ctx)
}
