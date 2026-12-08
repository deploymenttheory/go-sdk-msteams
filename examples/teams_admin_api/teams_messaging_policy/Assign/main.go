// Run from the repository root: go run ./examples/teams_admin_api/teams_messaging_policy/Assign
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_messaging_policy"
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

	assignment := resource.Assignment{User: &resource.UserAssignment{Identity: "REPLACE_USER_ID_OR_UPN", PolicyName: "SDK-Manual-Example"}}

	assigned, _, callErr := sdk.TeamsAdminAPI.TeamsMessagingPolicies.Assign(ctx, assignment)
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
