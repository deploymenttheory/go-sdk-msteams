// Run from the repository root: go run ./examples/teams_admin_api/targeting_hierarchy_v2/GetById
package main

import (
	"context"
	"encoding/json"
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

	value, response, callErr := sdk.TeamsAdminAPI.TargetingHierarchy.NativeV2().GetById(ctx)
	if response != nil {
		fmt.Println("HTTP", response.StatusCode())
	}
	if callErr != nil {
		return callErr
	}
	return json.NewEncoder(os.Stdout).Encode(value)
}
