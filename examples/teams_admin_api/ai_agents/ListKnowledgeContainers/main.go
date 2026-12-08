// Run from the repository root: go run ./examples/teams_admin_api/ai_agents/ListKnowledgeContainers
// Requires delegated authentication; the client-secret configuration cannot make this call succeed.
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

	// MCPS requires delegated authentication in the commercial cloud.
	// The shared client-secret file loader cannot supply that mode; this call is expected to fail.
	request := resource.KnowledgeRequest{ThreadID: "REPLACE_MEETING_THREAD_ID"}
	result, _, callErr := sdk.TeamsAdminAPI.AIAgents.ListKnowledgeContainers(ctx, request)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
