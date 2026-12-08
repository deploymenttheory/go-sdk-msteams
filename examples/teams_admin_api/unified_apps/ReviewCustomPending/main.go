// Run from the repository root: go run ./examples/teams_admin_api/unified_apps/ReviewCustomPending
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/unified_apps"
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

	// Explicit pending-list/details/review workflow. Use ReviewCustomPendingById when the ETag is already known.
	response, callErr := sdk.TeamsAdminAPI.UnifiedApps.ReviewCustomPending(ctx, "REPLACE_PENDING_APP_ID", resource.ReviewPublished)
	if response != nil {
		fmt.Println("HTTP", response.StatusCode())
	}
	return callErr
}
