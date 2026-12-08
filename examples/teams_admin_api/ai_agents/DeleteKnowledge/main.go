// Run from the repository root: go run ./examples/teams_admin_api/ai_agents/DeleteKnowledge
// Permanently deletes AI-generated knowledge; delegated authentication is required.
package main

import (
	"context"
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

	// Permanent deletion, with no undo. MCPS requires delegated authentication.
	// This example's client-secret credentials cannot make the MCPS call succeed.
	request := resource.KnowledgeRequest{ThreadID: "REPLACE_MEETING_THREAD_ID"}
	response, callErr := sdk.TeamsAdminAPI.AIAgents.DeleteKnowledge(ctx, request)
	if response != nil {
		fmt.Printf("HTTP status: %d\n", response.StatusCode())
	}
	return callErr
}
