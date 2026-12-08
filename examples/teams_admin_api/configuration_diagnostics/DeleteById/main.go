// Run from the repository root: go run ./examples/teams_admin_api/configuration_diagnostics/DeleteById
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
	configType := "REPLACE_CONFIG_TYPE"
	id := "REPLACE_CONFIG_ID"
	response, callErr := sdk.TeamsAdminAPI.ConfigurationDiagnostics.DeleteById(ctx, configType, id)
	if response != nil {
		fmt.Printf("HTTP status: %d\n", response.StatusCode())
	}
	return callErr
}
