// Run from the repository root: go run ./examples/teams_admin_api/call_queues/UpdateById
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/call_queues"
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
	// PUT replaces the queue. Supply the complete desired settings and agent lists.
	settings := resource.Settings{
		Name: new("Manual SDK queue"), LanguageID: new("en-US"), Users: new([]string{"REPLACE_AGENT_OBJECT_ID"}),
		UseDefaultMusicOnHold: new(true), AgentAlertTime: new(int32(20)), AllowOptOut: new(true), ConferenceMode: new(true),
		RoutingMethod: new(resource.RoutingAttendant), PresenceAwareRouting: new(false),
		OverflowThreshold: new(int32(50)), OverflowAction: new(resource.OverflowDisconnectWithBusy),
		TimeoutThreshold: new(int32(120)), TimeoutAction: new(resource.TimeoutDisconnect), NoAgentAction: new(resource.NoAgentQueue),
	}
	result, _, callErr := sdk.TeamsAdminAPI.CallQueues.UpdateById(ctx, "REPLACE_RESOURCE_ID", settings, nil)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
