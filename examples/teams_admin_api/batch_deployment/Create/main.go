// Run from the repository root: go run ./examples/teams_admin_api/batch_deployment/Create
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/batch_deployment"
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

	teams, err := os.Open("examples/Teams.csv")
	if err != nil {
		return err
	}
	defer func() { _ = teams.Close() }()
	users, err := os.Open("examples/Users.csv")
	if err != nil {
		return err
	}
	defer func() { _ = users.Close() }()
	archive, err := resource.BuildArchive(ctx, teams, users, resource.ArchiveOptions{MaxInputBytes: 10 << 20, MaxArchiveBytes: 10 << 20})
	if err != nil {
		return err
	}
	result, _, callErr := sdk.TeamsAdminAPI.BatchDeployments.Create(ctx, resource.CreateRequest{Archive: archive, UsersToNotify: "REPLACE_WITH_EMAIL"})
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
