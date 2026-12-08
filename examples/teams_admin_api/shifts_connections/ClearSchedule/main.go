// Run from the repository root: go run ./examples/teams_admin_api/shifts_connections/ClearSchedule
package main

import (
	"context"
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
	start := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 1)
	response, callErr := sdk.TeamsAdminAPI.ShiftsConnections.ClearSchedule(ctx, resource.ClearScheduleRequest{TeamID: "REPLACE_TEAM_ID", EntityTypes: []string{"shift"}, StartDate: &start, EndDate: &end})
	if response != nil {
		fmt.Println(response.Status())
	}
	return callErr
}
