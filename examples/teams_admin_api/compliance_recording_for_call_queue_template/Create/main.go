// Run from the repository root: go run ./examples/teams_admin_api/compliance_recording_for_call_queue_template/Create
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/call_templates"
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
	result, _, callErr := sdk.TeamsAdminAPI.CallTemplates.ComplianceRecording.Create(ctx, &resource.ComplianceRecordingTemplate{
		Name:                      new("Manual SDK template"),
		Description:               new("Manual API test"),
		BotID:                     new("REPLACE_BOT_ID"),
		RequiredDuringCall:        new(true),
		RequiredBeforeCall:        new(true),
		ConcurrentInvitationCount: new(int32(1)),
	})
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
