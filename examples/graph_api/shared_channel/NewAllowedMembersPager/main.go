// Run from the repository root: go run ./examples/graph_api/shared_channel/NewAllowedMembersPager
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

	pager, err := sdk.GraphAPI.ChannelShares.NewAllowedMembersPager("REPLACE_TEAM_ID", "REPLACE_CHANNEL_ID", "REPLACE_SHARED_TEAM_ID", client.PagingOptions{MaxPages: 10, MaxItems: 1000})
	if err != nil {
		return err
	}
	page, _, callErr := pager.Next(ctx)
	result := page.Items
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
