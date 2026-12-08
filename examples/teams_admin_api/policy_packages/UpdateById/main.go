// Run from the repository root: go run ./examples/teams_admin_api/policy_packages/UpdateById
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_packages"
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
	// PUT replaces the named package. Supply every policy that should remain in it.
	request := resource.CustomPackageRequest{
		Description: new("Manual SDK policy package updated"),
		Policies:    []resource.PolicyPair{{PolicyType: new("TeamsMessagingPolicy"), PolicyName: new("ManualTest")}},
	}
	result, _, callErr := sdk.TeamsAdminAPI.PolicyPackages.UpdateById(ctx, "ManualTestPackage", request)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
