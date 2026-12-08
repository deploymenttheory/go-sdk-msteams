// Run from the repository root: go run ./examples/graph_api/team/UpdateById
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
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
	allowGiphy := false
	settings := resource.Settings{FunSettings: &resource.FunSettings{AllowGiphy: &allowGiphy}}
	_, err = sdk.GraphAPI.Teams.UpdateById(ctx, teamID, settings)
	if err != nil {
		return err
	}
	fmt.Println("Team settings update accepted; use GetById to verify and restore the original value.")
	return nil
}
