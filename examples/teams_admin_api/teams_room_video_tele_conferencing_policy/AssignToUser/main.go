// Run from the repository root: go run ./examples/teams_admin_api/teams_room_video_tele_conferencing_policy/AssignToUser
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

	userID := "REPLACE_USER_ID_OR_UPN"
	policyName := "SDK-Manual-Example"
	response, callErr := sdk.TeamsAdminAPI.TeamsRoomVideoTeleConferencingPolicies.AssignToUser(ctx, userID, policyName)
	result := map[string]any{}
	if response != nil {
		result["status"] = response.StatusCode()
	}
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
