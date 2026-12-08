// Run from the repository root: go run ./examples/graph_api/team_member/DeleteById
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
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

	teamID := "REPLACE_TEAM_ID"                                    // Use a dedicated test team.
	membershipID := resource.MembershipID("REPLACE_MEMBERSHIP_ID") // Not the Entra user ID.

	_, err = sdk.GraphAPI.TeamMembers.DeleteByID(ctx, teamID, membershipID)
	if err != nil {
		return err
	}
	fmt.Println("DeleteByID completed; read back the resource to verify the change.")
	return nil
}
