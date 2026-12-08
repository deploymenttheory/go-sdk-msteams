// Run from the repository root: go run ./examples/teams_admin_api/shifts_connections/ReplaceInstanceById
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
	// PUT sends the complete desired synchronization instance.
	result, _, callErr := sdk.TeamsAdminAPI.ShiftsConnections.ReplaceInstanceById(ctx, "REPLACE_RESOURCE_ID", resource.InstanceUpdate{IfMatch: "REPLACE_ETAG", InstanceRequest: resource.InstanceRequest{
		ConnectionID:         new("REPLACE_CONNECTION_ID"),
		Name:                 new("Manual SDK workforce sync"),
		State:                new("Active"),
		ConnectorAdminEmails: []string{"admin@contoso.com"},
		DesignatedActorID:    new("REPLACE_ACTOR_ID"),
		SyncFrequencyInMin:   new(int32(15)),
		SyncScenarios:        &resource.SyncScenarios{Shift: new("TwoWay")},
	}})
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
