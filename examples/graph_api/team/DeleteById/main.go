// Run from the repository root: go run ./examples/graph_api/team/DeleteById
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

	teamID := "REPLACE_TEAM_ID" // Use only a dedicated test team.
	// Deletes the backing Microsoft 365 group and associated resources, not just the team.
	_, err = sdk.GraphAPI.Teams.DeleteById(ctx, teamID)
	if err != nil {
		return err
	}
	fmt.Println("Team/group deletion accepted; verify absence before considering cleanup complete.")
	return nil
}
