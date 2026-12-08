// Run from the repository root: go run ./examples/teams_admin_api/schedules/UpdateById
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/schedules"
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
	// PUT sends the complete desired schedule and its date ranges.
	result, _, callErr := sdk.TeamsAdminAPI.Schedules.UpdateById(ctx, "REPLACE_RESOURCE_ID", &resource.Schedule{
		Name:          new("Manual SDK holiday"),
		Type:          new("Fixed"),
		FixedSchedule: &resource.FixedSchedule{DateTimeRanges: []resource.DateTimeRange{{Start: "2027-01-01T00:00:00", End: "2027-01-02T00:00:00"}}},
	})
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
