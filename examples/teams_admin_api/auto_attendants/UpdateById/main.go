// Run from the repository root: go run ./examples/teams_admin_api/auto_attendants/UpdateById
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
	// PUT replaces the attendant. Supply every setting and list you want to retain.
	settings := resource.Settings{
		Name: new("Manual SDK attendant"), LanguageID: new("en-US"), TimeZoneID: new("UTC"),
		DefaultCallFlow: &resource.CallFlow{
			Name:      new("Default call flow"),
			Greetings: []resource.Prompt{{ActiveType: new(resource.PromptTextToSpeech), TextToSpeechPrompt: new("Thank you for calling.")}},
			Menu: &resource.Menu{
				Name:        new("Default menu"),
				MenuOptions: []resource.MenuOption{{Action: new(resource.ActionDisconnectCall), DtmfResponse: new(resource.DtmfAutomatic)}},
			},
		},
		VoiceResponseEnabled: new(false), CallFlows: new([]resource.CallFlow{}),
		Schedules: new([]json.RawMessage{}), CallHandlingAssociations: new([]resource.CallHandlingAssociation{}),
	}
	result, _, callErr := sdk.TeamsAdminAPI.AutoAttendants.UpdateById(ctx, "REPLACE_RESOURCE_ID", settings)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
