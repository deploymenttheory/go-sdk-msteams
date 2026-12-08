// Run from the repository root: go run ./examples/graph_api/shared_channel_management/UnshareWithTeam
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

	response, callErr := sdk.GraphAPI.SharedChannelManagement.UnshareWithTeam(ctx, "REPLACE_TEAM_ID", "REPLACE_CHANNEL_ID", "REPLACE_SHARED_TEAM_ID")
	if response != nil {
		fmt.Println("HTTP", response.StatusCode())
	}
	return callErr
}
