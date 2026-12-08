// Run from the repository root: go run ./examples/teams_admin_api/mainline_attendants/CreateSpamDetectionTemplate
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/mainline_attendants"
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
	request := resource.CreateSpamDetectionTemplateRequest{
		Name: "Manual SDK spam detection", Description: "Disconnect detected spam", EnableSpamDetection: new(true),
		Action: new(resource.SpamActionDisconnectCall), InclusionScope: []string{}, ExclusionScope: []string{},
	}
	result, _, callErr := sdk.TeamsAdminAPI.MainlineAttendants.CreateSpamDetectionTemplate(ctx, request)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
