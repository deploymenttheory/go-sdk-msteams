// Run from the repository root: go run ./examples/graph_api/channel/UpdateById
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/channel"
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

	teamID := "REPLACE_TEAM_ID"       // Use a dedicated test team.
	channelID := "REPLACE_CHANNEL_ID" // Copy the opaque ID returned by List.
	description := "Updated by the SDK example"
	request := resource.UpdateRequest{Description: &description}

	_, err = sdk.GraphAPI.Channels.UpdateById(ctx, teamID, channelID, request)
	if err != nil {
		return err
	}
	fmt.Println("UpdateById completed; read back the resource to verify the change.")
	return nil
}
