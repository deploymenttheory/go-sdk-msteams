// Run from the repository root: go run ./examples/teams_admin_api/teams_feedback_policy/AssignToUser
package main

import (
	"context"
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

	userID := "REPLACE_USER_ID_OR_UPN"
	name := "SDK-Manual-Example"
	_, callErr := sdk.TeamsAdminAPI.TeamsFeedbackPolicies.AssignToUser(ctx, userID, name)
	if callErr != nil {
		return callErr
	}
	fmt.Println("AssignToUser completed; read back the assignment to verify the change.")
	return nil
}
