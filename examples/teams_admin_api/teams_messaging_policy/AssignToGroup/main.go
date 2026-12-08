// Run from the repository root: go run ./examples/teams_admin_api/teams_messaging_policy/AssignToGroup
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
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

	groupID := "REPLACE_GROUP_ID"
	policyName := "SDK-Manual-Example"
	priority := int32(1)

	assigned, _, callErr := sdk.TeamsAdminAPI.TeamsMessagingPolicies.AssignToGroup(ctx, groupID, policyName, &priority)
	var result any
	if assigned != nil {
		// Accepted group assignments may still be propagating.
		result = map[string]any{"operation_id": assigned.OperationID, "accepted": assigned.Accepted}
	}
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
