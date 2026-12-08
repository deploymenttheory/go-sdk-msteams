// Run from the repository root: go run ./examples/teams_admin_api/provisioning_diagnostics/SyncMsodsObjects
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/provisioning_diagnostics"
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
	request := resource.MsodsSyncRequest{TenantID: "REPLACE_TENANT_ID", ObjectClass: "User", ObjectIDs: []string{"REPLACE_OBJECT_ID"}, IsValidationRequest: new(true)}
	response, callErr := sdk.TeamsAdminAPI.ProvisioningDiagnostics.SyncMsodsObjects(ctx, request)
	if response != nil {
		fmt.Printf("HTTP status: %d\n", response.StatusCode())
	}
	return callErr
}
