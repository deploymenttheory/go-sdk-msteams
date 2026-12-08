// Run from the repository root: go run ./examples/graph_api/team_member/NewPager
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
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_member"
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

	teamID := "REPLACE_TEAM_ID" // Use a dedicated test team.

	pager, err := sdk.GraphAPI.TeamMembers.NewPager(teamID, resource.ListOptions{}, client.PagingOptions{MaxPages: 10, MaxItems: 1000})
	if err != nil {
		return err
	}
	items := 0
	for {
		page, ok, err := pager.Next(ctx)
		if err != nil {
			return err
		} // Previously printed pages remain partial results.
		if !ok {
			break
		}
		items += len(page.Items)
		if items > 1000 {
			return client.ErrItemLimit
		}
		out, err := json.MarshalIndent(page.Items, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(out))
	}
	return nil
}
