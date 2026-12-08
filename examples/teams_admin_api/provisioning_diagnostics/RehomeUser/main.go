// Run from the repository root: go run ./examples/teams_admin_api/provisioning_diagnostics/RehomeUser
package main

import (
	"context"
	"encoding/json"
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
	userID := "REPLACE_USER_ID"
	body := json.RawMessage(`{"REPLACE_PROPERTY":"REPLACE_VALUE"}`)
	response, callErr := sdk.TeamsAdminAPI.ProvisioningDiagnostics.RehomeUser(ctx, userID, body)
	if response != nil {
		fmt.Printf("HTTP status: %d\n", response.StatusCode())
	}
	return callErr
}
