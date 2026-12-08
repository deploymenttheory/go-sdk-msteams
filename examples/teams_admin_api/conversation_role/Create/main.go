// Run from the repository root: go run ./examples/teams_admin_api/conversation_role/Create
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/conversation_role"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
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
	roleID := "REPLACE_ROLE_GUID"
	id := "Global/" + roleID
	request := resource.CreateRequest{Settings: resource.Settings{ID: policy.Set(roleID), Permissions: policy.Set(&resource.PermissionSettings{Chat: &resource.ChatPermissionsValues{SendMessage: new(false)}, Calling: &resource.CallingPermissionsValues{SendAudio: new(false)}}), Name: policy.Set("Manual SDK role")}}
	result, _, callErr := sdk.TeamsAdminAPI.ConversationRoles.Create(ctx, id, request)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
