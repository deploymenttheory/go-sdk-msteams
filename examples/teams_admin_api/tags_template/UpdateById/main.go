// Run from the repository root: go run ./examples/teams_admin_api/tags_template/UpdateById
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/call_templates"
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
	// PUT replaces this template. Include all desired settings and list entries.
	result, _, callErr := sdk.TeamsAdminAPI.CallTemplates.Tags.UpdateById(ctx, "REPLACE_RESOURCE_ID", &resource.TagsTemplate{
		Name:        new("Manual SDK template"),
		Description: new("Manual API test"),
		Tags:        []resource.Tag{{TagName: new("Support"), TagDetails: &resource.TagTarget{ID: new("REPLACE_USER_ID"), Type: new("User")}}},
	})
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
