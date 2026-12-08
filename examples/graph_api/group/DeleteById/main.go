// Run from the repository root: go run ./examples/graph_api/group/DeleteById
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

	groupID := "REPLACE_GROUP_ID" // Use only a dedicated test group.
	// This also deletes associated group resources, including any team.
	_, err = sdk.GraphAPI.Groups.DeleteByID(ctx, groupID)
	if err != nil {
		return err
	}
	fmt.Println("Group deletion accepted; verify absence with GetById.")
	return nil
}
