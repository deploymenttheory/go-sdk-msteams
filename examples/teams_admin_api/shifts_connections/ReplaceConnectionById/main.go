// Run from the repository root: go run ./examples/teams_admin_api/shifts_connections/ReplaceConnectionById
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/shifts_connections"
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
	configData, err := os.ReadFile("examples/config.local.json")
	if err != nil {
		return err
	}
	var config struct {
		ConnectorSettings resource.Settings `json:"shifts_connector_settings"`
	}
	if err := json.Unmarshal(configData, &config); err != nil {
		return err
	}
	if len(config.ConnectorSettings) == 0 {
		return fmt.Errorf("set shifts_connector_settings in examples/config.local.json")
	}
	// PUT replaces the connection. Retain its connector, state, settings and ETag explicitly.
	request := resource.ConnectionUpdate{Name: new("Manual SDK workforce connection"), ConnectorID: new("REPLACE_CONNECTOR_ID"),
		State: new("Active"), IfMatch: new("REPLACE_ETAG"), ConnectorSpecificSettings: config.ConnectorSettings}

	result, response, callErr := sdk.TeamsAdminAPI.ShiftsConnections.ReplaceConnectionById(ctx, "REPLACE_RESOURCE_ID", request)
	if response != nil {
		fmt.Println(response.Status())
	}
	if result != nil && result.ID != nil {
		fmt.Println(*result.ID)
	}
	return callErr
}
