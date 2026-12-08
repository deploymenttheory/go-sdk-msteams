// Run from the repository root: go run ./examples/graph_api/team/UploadPicture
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

	teamID := "REPLACE_TEAM_ID"               // Use only a dedicated test team.
	picturePath := "REPLACE_PICTURE_PATH.jpg" // Original JPEG bytes, at most four MB.
	picture, err := os.Open(picturePath)
	if err != nil {
		return err
	}
	// UploadPicture takes ownership and closes picture, including validation failure.
	_, err = sdk.GraphAPI.Teams.UploadPicture(ctx, teamID, picture)
	if err != nil {
		return err
	}
	fmt.Println("Picture upload accepted; verify the team/group photo in Teams administration.")
	return nil
}
