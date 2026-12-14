// Run from the repository root: go run ./examples/teams_admin_api/configuration_diagnostics/Create
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/configuration_diagnostics"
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
	request := resource.ConfigurationRequest{Identity: "REPLACE_CONFIG_ID", Settings: map[string]any{"REPLACE_PROPERTY": "REPLACE_VALUE"}}
	value, response, callErr := sdk.TeamsAdminAPI.ConfigurationDiagnostics.Create(ctx, configType, request, nil)
	if response != nil {
		fmt.Printf("HTTP status: %d\n", response.StatusCode())
	}
	if callErr != nil {
		return callErr
	}
	return json.NewEncoder(os.Stdout).Encode(value)
}
