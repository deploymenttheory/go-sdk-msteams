// Run from the repository root: go run ./examples/teams_admin_api/auto_attendants/ListAll
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/auto_attendants"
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
	result, callErr := sdk.TeamsAdminAPI.AutoAttendants.ListAll(ctx, &resource.ListOptions{First: new(int32(25))}, client.PagingOptions{MaxPages: 20, MaxItems: 500})
	out, err := json.MarshalIndent(result.Items, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
