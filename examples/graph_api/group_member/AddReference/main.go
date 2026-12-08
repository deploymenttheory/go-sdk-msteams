// Run from the repository root: go run ./examples/graph_api/group_member/AddReference
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/group_relationship"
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

	response, callErr := sdk.GraphAPI.GroupMembers.AddReference(ctx, "REPLACE_GROUP_ID", resource.Reference{ID: resource.DirectoryObjectID("REPLACE_USER_ID")})
	if response != nil {
		fmt.Println("HTTP", response.StatusCode())
	}
	return callErr
}
