// Run from the repository root: go run ./examples/teams_admin_api/targeting_hierarchy_v1/ImportCSV
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/targeting_hierarchy"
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

	body, err := os.Open("REPLACE_HIERARCHY.csv")
	if err != nil {
		return err
	}
	// The SDK takes ownership of body and closes it, including on errors.
	result, _, callErr := sdk.TeamsAdminAPI.TargetingHierarchy.NativeV1().ImportCSV(ctx, resource.CSV{Filename: "hierarchy.csv", Body: body, MaxBytes: 16 << 20})
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
