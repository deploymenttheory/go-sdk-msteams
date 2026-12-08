// Run from the repository root: go run ./examples/teams_admin_api/shifts_connections/Validate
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
	request := resource.ValidateRequest{
		Name: "Manual SDK workforce connection", ConnectorID: "REPLACE_CONNECTOR_ID", ConnectorSpecificSettings: config.ConnectorSettings,
	}
	response, callErr := sdk.TeamsAdminAPI.ShiftsConnections.Validate(ctx, request)
	if response != nil {
		fmt.Println(response.Status())
	}
	return callErr
}
