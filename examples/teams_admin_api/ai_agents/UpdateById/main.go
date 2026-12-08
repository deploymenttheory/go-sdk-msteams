// Run from the repository root: go run ./examples/teams_admin_api/ai_agents/UpdateById
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/ai_agents"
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

	configurationID := "REPLACE_CONFIGURATION_ID"
	targetTagTemplateID := "REPLACE_TARGET_TAG_TEMPLATE_ID"
	// This replaces all fields. Preserve the current values you do not want changed.
	request := resource.AgentRequest{
		Name:                     "SDK manual example updated",
		AgentID:                  "REPLACE_PROVIDER_AGENT_ID",
		AgentType:                resource.AgentTypeMicrosoftCopilotStudio,
		AgentTargetTagTemplateID: &targetTagTemplateID, // nil clears an existing target.
	}
	result, _, callErr := sdk.TeamsAdminAPI.AIAgents.UpdateById(ctx, configurationID, request)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
