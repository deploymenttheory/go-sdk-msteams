// Run from the repository root: go run ./examples/teams_admin_api/auto_attendants/DraftCallHandlingAssociation
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/auto_attendants"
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
	result, _, callErr := sdk.TeamsAdminAPI.AutoAttendants.DraftCallHandlingAssociation(ctx, resource.CallHandlingAssociation{
		Type:       new(resource.AssociationHoliday),
		ScheduleID: new("REPLACE_SCHEDULE_ID"),
		CallFlowID: new("REPLACE_CALL_FLOW_ID"),
		Enabled:    new(true),
	})
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
